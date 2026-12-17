package dispatch

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TouchHoldFrames is the number of frames, counted from the touch-down frame
// as 0, a held touch waits before its press is delivered at the touch-down
// point. It is deliberately fixed (about 120 ms at 60 fps), exported for the
// same reason as TouchSlop: resting this long delivers an ordinary left press,
// and resting LongPressFrames is a long-press (see touch_longpress.go).
const TouchHoldFrames = 7

// scrollerRef pairs a Scroller with the widget that implements it, so the
// classifier can map the touch-down point into that widget's coordinate space.
type scrollerRef struct {
	w core.Widget
	s core.Scroller
}

// touchPanState is the dispatcher's per-touch swipe classifier and pan state.
//
// **invariant:** held and panning are never both true; held is true from a
// touch-down that found a scroller on either axis until the press is
// delivered, cancelled or turned into a pan; panning is true only for a touch
// that became a pan and never had a press delivered.
// **invariant:** when panning, scroller is non-nil and scrollWidget names the
// widget implementing it; recent holds the last recentCount frame deltas of
// the pan in order, with a still frame recording (0, 0).
type touchPanState struct {
	held    bool
	panning bool
	frame   int
	down    render.ScreenPoint
	last    render.ScreenPoint

	scrollX scrollerRef
	scrollY scrollerRef

	scroller     core.Scroller
	scrollWidget core.Widget
	horizontal   bool
	locked       bool

	recent      [5]render.Point
	recentCount int
	cancelled   bool

	// swallowed marks a touch that stopped a fling: held, it never delivers a
	// press; if it passes slop along an axis with a scroller it pans as usual.
	swallowed bool
	// inert marks a swallowed touch that has no pan to become (it found no
	// scroller, or passed slop along an axis without one). It suppresses every
	// event of that touch until the touch lifts or is cancelled.
	inert bool
}

// beginTouchClassifier decides whether a primary touch that just went down is
// held until classified, replacing any previous classifier/pan state. It
// returns false when the press should be delivered in the touch-down frame:
// the point is in a scrollbar (so the thumb-drag path still works), or neither
// axis has a Scroller able to move from the touch point.
func (d *Dispatcher) beginTouchClassifier(root core.Widget, down render.ScreenPoint) bool {
	tp := &d.touchPan
	*tp = touchPanState{}
	target := d.capturedOrHitTest(root, down)
	for w := target; w != nil; w = w.Parent() {
		if sh, ok := w.(core.ScrollbarHit); ok && sh.InScrollbar(cursorInWidgetSpace(w, down)) {
			return false
		}
	}
	for w := target; w != nil; w = w.Parent() {
		s, ok := w.(core.Scroller)
		if !ok {
			continue
		}
		at := cursorInWidgetSpace(w, down)
		if tp.scrollX.w == nil && (s.CanScroll(at, 1, 0) || s.CanScroll(at, -1, 0)) {
			tp.scrollX = scrollerRef{w: w, s: s}
		}
		if tp.scrollY.w == nil && (s.CanScroll(at, 0, 1) || s.CanScroll(at, 0, -1)) {
			tp.scrollY = scrollerRef{w: w, s: s}
		}
		if tp.scrollX.w != nil && tp.scrollY.w != nil {
			break
		}
	}
	if tp.scrollX.w == nil && tp.scrollY.w == nil {
		return false
	}
	tp.down = down
	tp.last = down
	tp.held = true
	return true
}

// stepTouchClassifier advances a held or panning touch by one frame. It
// delivers anything the classifier decides to deliver itself and rewrites pf's
// touch flags so the normal dispatch path does not duplicate or leak a
// suppressed move or release.
func (d *Dispatcher) stepTouchClassifier(root core.Widget, pf *pointerFrame, mods core.Modifiers, when time.Time) {
	tp := &d.touchPan
	cur := pf.cursor
	if tp.inert {
		if pf.touchRelease {
			tp.inert = false
		}
		pf.touchMove = false
		return
	}
	if tp.held {
		tp.frame++
		// 1. Lift: a tap delivers the held press at the touch-down point, then
		// the release and click at the last position. A swallowed touch
		// delivers nothing.
		if pf.touchRelease && !pf.touchCancel {
			tp.held = false
			if !tp.swallowed {
				d.deliverHeldPress(root, cur, mods, when, false)
				d.handleMouseUpKind(root, core.MouseButtonLeft, pf.releasePos, mods, when, core.PointerTouch)
			}
			pf.touchMove = false
			return
		}
		// 2. Cancel: nothing is delivered and the touch ends.
		if pf.touchRelease && pf.touchCancel {
			tp.held = false
			pf.touchMove = false
			return
		}
		// 3. Slop passed.
		dx := cur.X - tp.down.X
		dy := cur.Y - tp.down.Y
		ax, ay := absInt(dx), absInt(dy)
		if max(ax, ay) > touchSlopPx() {
			horizontal := ax >= ay
			chosen := tp.scrollX
			if !horizontal {
				chosen = tp.scrollY
			}
			if chosen.w == nil {
				// The dominant axis has no scroller: deliver the held press
				// and continue as a pointer drag. A swallowed touch delivers
				// nothing and stays inert for its whole life.
				tp.held = false
				if tp.swallowed {
					tp.inert = true
					pf.touchMove = false
					return
				}
				d.deliverHeldPress(root, cur, mods, when, true)
				pf.touchMove = false
				return
			}
			tp.held = false
			tp.panning = true
			tp.swallowed = false
			tp.horizontal = horizontal
			tp.scroller = chosen.s
			tp.scrollWidget = chosen.w
			tp.locked = !tp.canScrollOtherAxis(chosen, horizontal)
			tp.last = cur
			delta := render.Point{X: dx, Y: dy}
			tp.record(delta)
			d.applyPanDelta(delta)
			pf.touchMove = false
			return
		}
		// 4. Held long enough without passing slop. A swallowed touch delivers
		// nothing but stays held so a later move past slop can still pan.
		if tp.frame >= TouchHoldFrames {
			if tp.swallowed {
				pf.touchMove = false
				return
			}
			tp.held = false
			d.deliverHeldPress(root, cur, mods, when, true)
			pf.touchMove = false
			return
		}
		pf.touchMove = false
		return
	}
	if tp.panning {
		if pf.touchRelease {
			// A lift or cancel ends the pan where it is: no press, no click.
			// A lift starts momentum from the pan's recorded deltas; a cancel
			// starts no fling.
			tp.panning = false
			tp.swallowed = false
			if pf.touchCancel {
				tp.cancelled = true
			} else {
				vx, vy := tp.flingVelocity()
				d.startFling(vx, vy, tp.scrollChain())
			}
			pf.touchMove = false
			return
		}
		var delta render.Point
		if pf.touchMove {
			delta = render.Point{X: cur.X - tp.last.X, Y: cur.Y - tp.last.Y}
			tp.last = cur
		}
		tp.record(delta)
		if delta.X != 0 || delta.Y != 0 {
			d.applyPanDelta(delta)
		}
		pf.touchMove = false
	}
}

// deliverHeldPress delivers the held left press at the touch-down point and,
// when move is true and the finger has moved, follows it in the same frame
// with an OnMouseMove to cur as a pointer drag.
func (d *Dispatcher) deliverHeldPress(root core.Widget, cur render.ScreenPoint, mods core.Modifiers, when time.Time, move bool) {
	down := d.touchPan.down
	d.handleMouseDownKind(root, core.MouseButtonLeft, down, mods, when, core.PointerTouch)
	if move && cur != down {
		d.lastCursor = down
		d.cursorValid = true
		d.dispatchMouseMoveKind(root, cur, when, core.PointerTouch)
	}
}

// canScrollOtherAxis reports whether chosen can scroll at the touch-down point
// on the axis other than its dominant pan axis. If it cannot, the pan is
// locked to the dominant axis and the other component is dropped.
func (tp *touchPanState) canScrollOtherAxis(chosen scrollerRef, horizontal bool) bool {
	at := cursorInWidgetSpace(chosen.w, tp.down)
	if horizontal {
		return chosen.s.CanScroll(at, 0, 1) || chosen.s.CanScroll(at, 0, -1)
	}
	return chosen.s.CanScroll(at, 1, 0) || chosen.s.CanScroll(at, -1, 0)
}

// record appends a frame delta to the pan's rolling window of the last five.
func (tp *touchPanState) record(delta render.Point) {
	if tp.recentCount < len(tp.recent) {
		tp.recent[tp.recentCount] = delta
		tp.recentCount++
		return
	}
	copy(tp.recent[:], tp.recent[1:])
	tp.recent[len(tp.recent)-1] = delta
}

// applyPanDelta applies one frame's finger delta to the chosen scroller with
// the axis lock and outward chaining the wheel uses.
func (d *Dispatcher) applyPanDelta(delta render.Point) {
	// Content follows the finger: a finger moving down by d asks for offset -d.
	d.touchPan.scrollChain().apply(-delta.X, -delta.Y)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
