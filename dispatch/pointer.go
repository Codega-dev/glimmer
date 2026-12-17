package dispatch

import (
	"sort"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// touchPointer holds the dispatcher's touch-pointer state: the previous
// frame's touch set, the primary touch, its last position, the mouse position
// at touch start, and the mouse buttons whose presses must be ignored.
//
// **invariant:** primaryDown is true only while primaryID names the primary
// touch; ignored holds every non-primary touch for its whole life, never
// outliving the touch it names; ignoredBtns holds only mouse buttons whose
// press was suppressed and clears on that button's release.
type touchPointer struct {
	prev            map[int]bool
	ignored         map[int]bool
	primaryID       int
	primaryDown     bool
	lastPos         render.ScreenPoint
	mouseAtStart    render.ScreenPoint
	mousePosIgnored bool
	ignoredBtns     [3]bool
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
	releasePos      render.ScreenPoint
	suppressMouse   bool
	mouseDownMask   core.MouseButtonMask
	mouseUpMask     core.MouseButtonMask
	droppedReleases core.MouseButtonMask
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
		if !existingDown && !p.primaryDown && !mouseHeld {
			pid := newIDs[0]
			t := cur[pid]
			p.primaryID = pid
			p.primaryDown = true
			p.lastPos = render.ScreenPoint{X: t.X, Y: t.Y}
			p.mouseAtStart = rawMouse
			p.mousePosIgnored = false
			pf.touchPress = true
			pf.touchDriven = true
			pf.kind = core.PointerTouch
			for _, id := range newIDs[1:] {
				p.ignored[id] = true
			}
		} else {
			for _, id := range newIDs {
				p.ignored[id] = true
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
	if pf.touchRelease && !p.primaryDown {
		p.mousePosIgnored = true
	}

	// 4. Resolve mouse-driven or pointer-gone frames.
	if !pf.touchDriven {
		if p.mousePosIgnored && rawMouse != p.mouseAtStart {
			p.mousePosIgnored = false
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
