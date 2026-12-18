package dispatch

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// pinchState is the dispatcher's per-pinch bookkeeping.
//
// **invariant:** active and suppressing are never both true; suppressing stays
// true from the frame a pinch ends until a frame in which no finger is live
// (every finger up), and while suppressing no touch event is delivered.
// widget is non-nil while active and names the nearest OnPinch handler under
// the two fingers' midpoint when the pinch started.
type pinchState struct {
	active      bool
	widget      core.Widget
	secondID    int
	lastPrimary render.ScreenPoint
	lastSecond  render.ScreenPoint
	lastMid     render.ScreenPoint
	lastDist    float64
	suppressing bool
}

// pinchMidpoint returns the midpoint of two fingers in whole pixels.
func pinchMidpoint(a, b render.ScreenPoint) render.ScreenPoint {
	return render.ScreenPoint{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
}

// pinchDistance returns the distance between two fingers.
func pinchDistance(a, b render.ScreenPoint) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}

// tryStartPinch starts a pinch on the second finger's touch-down frame when
// exactly one other touch went down while the primary is down. The pinch
// widget is the nearest ancestor of the widget hit at the fingers' midpoint
// whose OnPinch is non-nil. It returns false when there is none, a long-press
// already fired for this touch, or the drag or resize layer is active, in
// which case the second finger stays ignored as before.
func (d *Dispatcher) tryStartPinch(root core.Widget, pf *pointerFrame, mods core.Modifiers, when time.Time) bool {
	if !pf.secondTouchDown {
		return false
	}
	p := &d.pointer
	if p.pinch.active || p.pinch.suppressing {
		return false
	}
	if d.longPress.fired {
		return false
	}
	if d.dragLayer != nil && d.dragLayer.Active() {
		return false
	}
	if d.resizeLayer != nil && d.resizeLayer.Active() {
		return false
	}

	primaryPos := p.lastPos
	secondPos := pf.secondTouchPos
	mid := pinchMidpoint(primaryPos, secondPos)
	target := d.capturedOrHitTest(root, mid)
	var pinchWidget core.Widget
	for w := target; w != nil; w = w.Parent() {
		if w.Base().OnPinch != nil {
			pinchWidget = w
			break
		}
	}
	if pinchWidget == nil {
		return false
	}

	pressDelivered := d.longPress.pressDelivered
	// The pending long-press is cancelled for this touch.
	d.longPress.active = false
	d.longPress.prevented = true

	// A panning primary ends its pan where it is with no fling; a held,
	// swallowed or inert primary never delivers a press.
	d.touchPan.held = false
	d.touchPan.panning = false
	d.touchPan.swallowed = false
	d.touchPan.inert = false
	if pressDelivered {
		d.handleTouchCancel(root, primaryPos, mods, when)
		core.MarkFrameDirty()
	}

	p.pinch = pinchState{
		active:      true,
		widget:      pinchWidget,
		secondID:    pf.secondTouchID,
		lastPrimary: primaryPos,
		lastSecond:  secondPos,
		lastMid:     mid,
		lastDist:    pinchDistance(primaryPos, secondPos),
	}
	// Nothing from the primary is delivered in the pinch's start frame.
	pf.touchPress = false
	pf.touchMove = false
	pf.touchRelease = false
	pf.touchCancel = false
	pf.pinchActive = true
	return true
}

// resolvePinch advances an active pinch by one frame: when both fingers are
// down it records a pinch event if either moved and suppresses the normal
// pointer events; when either lifts or cancels it ends the pinch and suppresses
// every touch event until all fingers are up.
func (p *touchPointer) resolvePinch(cur map[int]core.Touch, pf *pointerFrame) {
	pin := &p.pinch
	if pin.active {
		pt, primaryOK := cur[p.primaryID]
		if !primaryOK || pt.Cancelled {
			primaryOK = false
		}
		st, secondOK := cur[pin.secondID]
		if !secondOK || st.Cancelled {
			secondOK = false
		}
		if !primaryOK || !secondOK {
			pin.active = false
			pin.suppressing = true
			pf.touchPress = false
			pf.touchMove = false
			pf.touchRelease = false
			pf.touchCancel = false
		} else {
			primaryPos := render.ScreenPoint{X: pt.X, Y: pt.Y}
			secondPos := render.ScreenPoint{X: st.X, Y: st.Y}
			if primaryPos != pin.lastPrimary || secondPos != pin.lastSecond {
				mid := pinchMidpoint(primaryPos, secondPos)
				dist := pinchDistance(primaryPos, secondPos)
				scale := 1.0
				if pin.lastDist != 0 {
					scale = dist / pin.lastDist
				}
				pf.pinchEvent = true
				pf.pinchCenter = mid
				pf.pinchScale = scale
				pf.pinchPan = render.Point{X: mid.X - pin.lastMid.X, Y: mid.Y - pin.lastMid.Y}
				pin.lastMid = mid
				pin.lastDist = dist
			}
			pin.lastPrimary = primaryPos
			pin.lastSecond = secondPos
			pf.touchPress = false
			pf.touchMove = false
			pf.touchRelease = false
			pf.touchCancel = false
			pf.pinchActive = true
		}
	}
	if pin.suppressing {
		pf.touchPress = false
		pf.touchMove = false
		pf.touchRelease = false
		pf.touchCancel = false
		pf.pinchSuppressed = true
		live := 0
		for _, t := range cur {
			if !t.Cancelled {
				live++
			}
		}
		if live == 0 {
			pin.suppressing = false
			pf.pinchAllUp = true
		}
	}
}

// dispatchPinch delivers one frame's PinchEvent to the pinch widget and its
// ancestors until Handled or the capture floor, setting Center in each
// receiver's own coordinate space.
func (d *Dispatcher) dispatchPinch(pf *pointerFrame, when time.Time) {
	p := &d.pointer
	if !p.pinch.active || p.pinch.widget == nil {
		return
	}
	core.MarkFrameDirty()
	ev := &core.PinchEvent{
		ID:      core.NextEventID(),
		Center:  render.Point(pf.pinchCenter),
		Scale:   pf.pinchScale,
		Pan:     pf.pinchPan,
		Pointer: core.PointerTouch,
		When:    when,
	}
	captureFloor := d.Captured()
	for w := p.pinch.widget; w != nil; w = w.Parent() {
		if cb := w.Base().OnPinch; cb != nil {
			ev.Center = cursorInWidgetSpace(w, pf.pinchCenter)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) {
			break
		}
	}
}
