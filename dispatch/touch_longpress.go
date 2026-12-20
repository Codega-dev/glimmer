package dispatch

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// LongPressFrames is the number of frames, counted from the touch-down frame
// as 0, a resting finger must be held before it becomes a long-press (about
// 500 ms at 60 fps). It is deliberately fixed and exported, like TouchSlop and
// TouchHoldFrames, so other packages' tests can script it.
const LongPressFrames = 30

// popupStack is the optional interface over an attached PopupLayer that lets a
// long-press record the popup stack depth it opened at and close only the
// popups above it when the finger moves. Implemented by the popup package's
// layer.
type popupStack interface {
	Depth() int
	DismissAbove(n int)
}

// longPressState is the dispatcher's per-touch long-press bookkeeping. It is
// reset on every primary touchPress.
//
// **invariant:** fired is true at most once per touch; prevented, once true,
// holds for the rest of that touch.
type longPressState struct {
	active         bool
	frame          int
	down           render.ScreenPoint
	prevented      bool
	pressDelivered bool
	fired          bool
	firedAt        render.ScreenPoint
	haveDepth      bool
	depth          int
	dismissed      bool
}

// stepLongPress advances the long-press state for one touch-driven frame.
// touchDown is true on the primary touch's press frame (even when the swipe
// classifier holds that press).
func (d *Dispatcher) stepLongPress(root core.Widget, pf *pointerFrame, touchDown bool, mods core.Modifiers, when time.Time) {
	lp := &d.longPress
	cur := pf.cursor
	if touchDown {
		*lp = longPressState{
			active:    true,
			down:      cur,
			prevented: pf.otherTouchDown,
		}
		d.longPressSuppressClick = false
	} else {
		if !lp.active {
			return
		}
		if !d.pointer.primaryDown {
			// A lift or cancel ends tracking for this touch.
			if pf.touchRelease {
				lp.active = false
			}
			return
		}
		lp.frame++
	}

	// Any second finger, slop passed at any point (even if the finger came
	// back), a pan, a swallowed or inert touch, or a cancel prevents the
	// long-press for the rest of this touch.
	if pf.otherTouchDown {
		lp.prevented = true
	}
	if max(absInt(cur.X-lp.down.X), absInt(cur.Y-lp.down.Y)) > touchSlopPx() {
		lp.prevented = true
	}
	if pf.touchCancel || d.touchPan.panning || d.touchPan.swallowed || d.touchPan.inert {
		lp.prevented = true
	}

	if !lp.fired {
		if lp.frame == LongPressFrames && lp.pressDelivered && !lp.prevented &&
			!(d.dragLayer != nil && d.dragLayer.Active()) &&
			!(d.resizeLayer != nil && d.resizeLayer.Active()) {
			d.fireLongPress(root, pf, mods, when)
		}
		return
	}

	// After a long-press, the first move past slop from where the finger was
	// at the long-press closes any popup opened above the recorded depth.
	if !lp.dismissed && max(absInt(cur.X-lp.firedAt.X), absInt(cur.Y-lp.firedAt.Y)) > touchSlopPx() {
		if ps, ok := d.popupLayer.(popupStack); ok && lp.haveDepth {
			ps.DismissAbove(lp.depth)
		}
		lp.dismissed = true
	}
}

// fireLongPress delivers a long-press at the touch-down target: it records the
// popup stack depth, bubbles OnContextMenu exactly as a right-button release
// does, and when unhandled calls the nearest OnLongPress handler from the
// target upward (and no other).
func (d *Dispatcher) fireLongPress(root core.Widget, pf *pointerFrame, mods core.Modifiers, when time.Time) {
	lp := &d.longPress
	lp.fired = true
	lp.firedAt = pf.cursor
	d.longPressSuppressClick = true

	if ps, ok := d.popupLayer.(popupStack); ok {
		lp.depth = ps.Depth()
		lp.haveDepth = true
	}

	target := d.capturedOrHitTest(root, lp.down)
	captureFloor := d.Captured()
	cur := pf.cursor
	ev := &core.MouseEvent{
		ID:        core.NextEventID(),
		Pos:       render.Point(cur),
		ScreenPos: render.Point(cur),
		Button:    core.MouseButtonRight,
		Modifiers: mods,
		Pointer:   core.PointerTouch,
		When:      when,
	}
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnContextMenu; cb != nil {
			ev.Pos = cursorInWidgetSpace(w, cur)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) {
			break
		}
	}
	if ev.Handled {
		return
	}

	lpEv := &core.MouseEvent{
		ID:        core.NextEventID(),
		Pos:       render.Point(cur),
		ScreenPos: render.Point(cur),
		Button:    core.MouseButtonRight,
		Modifiers: mods,
		Pointer:   core.PointerTouch,
		When:      when,
	}
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnLongPress; cb != nil {
			lpEv.Pos = cursorInWidgetSpace(w, cur)
			cb(lpEv)
			break
		}
		if stopBubbleAtCapture(captureFloor, w) {
			break
		}
	}
}
