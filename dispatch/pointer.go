package dispatch

import (
	"math"
	"sort"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TouchSlop is the maximum movement, in logical pixels, a finger may make
// before it has passed slop, measured as Chebyshev distance from its touch-down
// point. It is a deliberately fixed hit-slop value
// (docs/kb/theme-and-tokens.md "Deliberate exceptions"), scaled by
// render.UIScale() through touchSlopPx.
const TouchSlop = 8

// touchSlopPx resolves TouchSlop into physical pixels the same way clickRadius
// resolves doubleClickRadius.
func touchSlopPx() int {
	scaled := int(math.Round(TouchSlop * render.UIScale()))
	if scaled < TouchSlop {
		return TouchSlop
	}
	return scaled
}

// touchPointer holds the dispatcher's touch-pointer state: the previous
// frame's touch set, the primary touch, its last position, the mouse position
// at touch start, the mouse buttons whose presses must be ignored, and
// whether hover is lost.
//
// **invariant:** primaryDown is true only while primaryID names the primary
// touch; ignored holds every non-primary touch for its whole life, never
// outliving the touch it names; ignoredBtns holds only mouse buttons whose
// press was suppressed and clears on that button's release; hoverLost is
// true from the frame touchPress is set until the frame mouseReacquired is
// set.
type touchPointer struct {
	prev            map[int]bool
	ignored         map[int]bool
	primaryID       int
	primaryDown     bool
	lastPos         render.ScreenPoint
	mouseAtStart    render.ScreenPoint
	mousePosIgnored bool
	hoverLost       bool
	ignoredBtns     [3]bool
	pinch           pinchState
}

// pointerFrame is one frame's resolved pointer state, the bridge between the
// touch state machine and the dispatcher's event routing.
type pointerFrame struct {
	kind            core.PointerKind
	cursor          render.ScreenPoint
	present         bool
	rawMouse        render.ScreenPoint
	touchDriven     bool
	touchPress      bool
	touchMove       bool
	touchRelease    bool
	touchCancel     bool
	otherTouchDown  bool
	releasePos      render.ScreenPoint
	mouseReacquired bool
	suppressMouse   bool
	mouseDownMask   core.MouseButtonMask
	mouseUpMask     core.MouseButtonMask
	droppedReleases core.MouseButtonMask
	dragging        bool // before the moves of this frame

	secondTouchDown bool
	secondTouchID   int
	secondTouchPos  render.ScreenPoint
	pinchActive     bool
	pinchSuppressed bool
	pinchEvent      bool
	pinchCenter     render.ScreenPoint
	pinchScale      float64
	pinchPan        render.Point
	pinchAllUp      bool
}

// resolveFrame advances the touch-pointer state for one frame and returns the
// pointer events the dispatcher should deliver. Rules apply in order: the
// primary touch's lift or cancel first, then new touches, then moves.
func (p *touchPointer) resolveFrame(rawMouse render.ScreenPoint, touches []core.Touch) pointerFrame {
	if p.prev == nil {
		p.prev = map[int]bool{}
	}
	if p.ignored == nil {
		p.ignored = map[int]bool{}
	}
	wasSuppressing := p.pinch.suppressing

	cur := make(map[int]core.Touch, len(touches))
	ids := make([]int, 0, len(touches))
	for _, t := range touches {
		cur[t.ID] = t
		ids = append(ids, t.ID)
	}
	sort.Ints(ids)

	var rawDown, rawPressed, rawReleased [3]bool
	for i, b := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle} {
		rawDown[i] = input.IsMouseButtonPressed(b)
		rawPressed[i] = input.IsMouseButtonJustPressed(b)
		rawReleased[i] = input.IsMouseButtonJustReleased(b)
	}

	pf := pointerFrame{rawMouse: rawMouse, kind: core.PointerMouse}

	// 1. The primary touch's lift (missing this frame) or cancel comes first.
	if p.primaryDown {
		t, present := cur[p.primaryID]
		switch {
		case !present:
			p.primaryDown = false
			pf.touchRelease = true
			pf.releasePos = p.lastPos
			pf.touchDriven = true
			pf.kind = core.PointerTouch
		case t.Cancelled:
			p.primaryDown = false
			p.lastPos = render.ScreenPoint{X: t.X, Y: t.Y}
			pf.touchRelease = true
			pf.touchCancel = true
			pf.releasePos = p.lastPos
			pf.touchDriven = true
			pf.kind = core.PointerTouch
		}
	}

	// Forget ignored touches that lifted or were cancelled.
	for id := range p.ignored {
		t, ok := cur[id]
		if !ok || t.Cancelled {
			delete(p.ignored, id)
		}
	}

	// 2. New touches. A touch becomes primary only when no other live touch is
	// down and no mouse button is held; among simultaneous new touches the
	// lowest ID wins. Every other touch is ignored for its whole life.
	var newIDs []int
	existingDown := false
	for _, id := range ids {
		t := cur[id]
		if t.Cancelled {
			continue
		}
		if p.prev[id] {
			existingDown = true
		} else {
			newIDs = append(newIDs, id)
		}
	}
	mouseHeld := rawDown[0] || rawDown[1] || rawDown[2]
	if len(newIDs) > 0 {
		if !existingDown && !p.primaryDown && !mouseHeld && !p.pinch.active && !wasSuppressing {
			pid := newIDs[0]
			t := cur[pid]
			p.primaryID = pid
			p.primaryDown = true
			p.lastPos = render.ScreenPoint{X: t.X, Y: t.Y}
			p.mouseAtStart = rawMouse
			p.mousePosIgnored = false
			if !p.hoverLost {
				p.hoverLost = true
				core.MarkFrameDirty()
			}
			pf.touchPress = true
			pf.touchDriven = true
			pf.kind = core.PointerTouch
			for _, id := range newIDs[1:] {
				p.ignored[id] = true
				pf.otherTouchDown = true
			}
		} else {
			for _, id := range newIDs {
				p.ignored[id] = true
				if p.primaryDown {
					pf.otherTouchDown = true
				}
			}
			// Exactly one other touch went down while the primary is down:
			// a candidate second finger for a pinch.
			if p.primaryDown && len(newIDs) == 1 && !p.pinch.active && !wasSuppressing {
				id := newIDs[0]
				t := cur[id]
				pf.secondTouchDown = true
				pf.secondTouchID = id
				pf.secondTouchPos = render.ScreenPoint{X: t.X, Y: t.Y}
			}
		}
	}

	// 3. Primary-down moves (or the new primary's press position).
	if p.primaryDown {
		t := cur[p.primaryID]
		pos := render.ScreenPoint{X: t.X, Y: t.Y}
		if !pf.touchPress && pos != p.lastPos {
			p.lastPos = pos
			pf.touchMove = true
		}
		pf.cursor = p.lastPos
		pf.present = true
		pf.touchDriven = true
		pf.kind = core.PointerTouch
	} else if pf.touchDriven {
		pf.cursor = pf.releasePos
		pf.present = false
	}

	// After a lift or cancel the pointer is gone until the mouse moves away
	// from where it sat when the touch began.
	primaryReleased := pf.touchRelease
	if primaryReleased && !p.primaryDown {
		p.mousePosIgnored = true
	}
	p.resolvePinch(cur, &pf)

	// 4. Resolve mouse-driven or pointer-gone frames.
	if !pf.touchDriven {
		if p.mousePosIgnored && rawMouse != p.mouseAtStart {
			p.mousePosIgnored = false
			pf.mouseReacquired = true
			if p.hoverLost {
				p.hoverLost = false
				core.MarkFrameDirty()
			}
		}
		if p.mousePosIgnored {
			pf.present = false
			pf.cursor = p.lastPos
			pf.kind = core.PointerMouse
		} else {
			pf.present = true
			pf.cursor = rawMouse
			pf.kind = core.PointerMouse
		}
	}

	// 5. Mouse buttons: ignored while a touch drives the pointer or while the
	// pointer is gone; any press swallowed here also swallows its release.
	pf.suppressMouse = pf.touchDriven || p.primaryDown || p.mousePosIgnored
	for i := range rawDown {
		if pf.suppressMouse {
			if rawPressed[i] {
				p.ignoredBtns[i] = true
			}
			if rawReleased[i] {
				if p.ignoredBtns[i] {
					p.ignoredBtns[i] = false
				} else {
					pf.droppedReleases |= core.MouseButtonMask(1) << uint(i)
				}
			}
			continue
		}
		if rawPressed[i] && !p.ignoredBtns[i] {
			pf.mouseDownMask |= core.MouseButtonMask(1) << uint(i)
		}
		if rawReleased[i] {
			if p.ignoredBtns[i] {
				p.ignoredBtns[i] = false
			} else {
				pf.mouseUpMask |= core.MouseButtonMask(1) << uint(i)
			}
		}
	}

	nextPrev := make(map[int]bool, len(cur))
	for id, t := range cur {
		if !t.Cancelled {
			nextPrev[id] = true
		}
	}
	p.prev = nextPrev

	return pf
}

// PointerPosition reports the current pointer position in window coordinates:
// the primary touch while one is down, the last touch position while the mouse
// position is ignored after a lift or cancel, and the mouse otherwise.
func (d *Dispatcher) PointerPosition() (int, int) {
	if d == nil {
		return input.CursorPosition()
	}
	if d.pointer.primaryDown {
		return d.pointer.lastPos.X, d.pointer.lastPos.Y
	}
	mx, my := input.CursorPosition()
	if d.pointer.mousePosIgnored && mx == d.pointer.mouseAtStart.X && my == d.pointer.mouseAtStart.Y {
		return d.pointer.lastPos.X, d.pointer.lastPos.Y
	}
	return mx, my
}

// HoverAvailable reports whether the last pointer this dispatcher saw can
// hover: false from the frame a touch becomes primary until the mouse
// position moves away from its touch-start value. See core.HoverAvailable.
func (d *Dispatcher) HoverAvailable() bool {
	if d == nil {
		return true
	}
	return !d.pointer.hoverLost
}

// init routes core.HoverAvailable through the active dispatcher rather than a
// package global, so a test that installs a fresh one starts with hover
// available and leaves no state behind; with no dispatcher active the answer
// is true.
func init() {
	core.HoverReporter = func() bool { return ActiveDispatcher().HoverAvailable() }
	core.AccessHiddenHook = func(w core.Widget) {
		d := ActiveDispatcher()
		if d != nil {
			d.dropFocusForHidden(w)
			d.closePopupsForHidden(w)
		}
	}
}

// handleTouchCancel ends a primary touch the browser cancelled: releases a
// captured press without synthesizing a click, aborts an active drag instead
// of dropping it, finishes an active resize, and never records the press for
// double-click pairing.
func (d *Dispatcher) handleTouchCancel(root core.Widget, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	btn := core.MouseButtonLeft
	downTarget := d.downTargets[btn]
	d.downTargets[btn] = nil
	d.downPointer[btn] = core.PointerMouse

	if d.resizeLayer != nil && d.resizeLayer.Active() {
		d.resizeLayer.Finish()
	}
	if d.dragLayer != nil && d.dragLayer.Active() {
		d.dragLayer.Cancel()
	}

	d.deliverCancelledMouseUp(root, btn, downTarget, core.PointerTouch, cursor, mods, when)
}

// deliverCancelledMouseUp ends a press without synthesizing a click or
// double-click: it delivers a Canceled OnMouseUp for btn to downTarget (falling
// back to the widget under cursor), bubbling from the press target until
// handled, the capture floor, or an overlay stop. It is shared by
// handleTouchCancel and dropped mouse releases.
func (d *Dispatcher) deliverCancelledMouseUp(root core.Widget, btn core.MouseButton, downTarget core.Widget, pointer core.PointerKind, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	defer d.endPress()
	upTarget := d.capturedOrHitTest(root, cursor)
	captureFloor := d.Captured()
	overlayStop := d.overlayStopSet()
	releaseTarget := downTarget
	if releaseTarget == nil {
		releaseTarget = upTarget
	}
	if captureFloor != nil && releaseTarget != nil {
		reachesCapturer := false
		for w := releaseTarget; w != nil; w = w.Parent() {
			if w == captureFloor {
				reachesCapturer = true
				break
			}
		}
		if !reachesCapturer {
			releaseTarget = captureFloor
		}
	}
	if releaseTarget == nil {
		return
	}
	ev := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, Canceled: true, When: when}
	for w := releaseTarget; w != nil; w = w.Parent() {
		if cb := w.Base().OnMouseUp; cb != nil {
			ev.Pos = cursorInWidgetSpace(w, cursor)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
			break
		}
	}
}
