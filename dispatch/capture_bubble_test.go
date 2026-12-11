package dispatch

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestCapture_StopsBubblePastCapturedWidget is the regression guard for
// the bug where a ComboBox opened inside a Tree would leak its hover
// events into the underlying tree row. With mouse capture active on the
// combo, OnMouseMove was still bubbling up the parent chain — past the
// captured widget — and the Tree's OnMouseMove handler updated its hot
// row from the cursor position. Visual result: the tree row sitting
// underneath the open dropdown lit up as "hovered" even though the user
// was hovering over the popup, not the tree.
//
// Mouse capture means exclusive delivery: ancestors above the captured
// widget must NOT see events that belong to the capture.
func TestCapture_StopsBubblePastCapturedWidget(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher

	parent := core.NewBaseWidget("parent")
	parent.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	child := core.NewBaseWidget("child")
	child.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	parent.AddChild(child)

	parentMoves := 0
	parent.OnMouseMove = func(*core.MouseMoveEvent) { parentMoves++ }
	childMoves := 0
	child.OnMouseMove = func(*core.MouseMoveEvent) { childMoves++ }

	// Without capture: the bubble should reach both child AND parent.
	d.cursorValid = true
	d.lastCursor = render.ScreenPoint{X: 50, Y: 10}
	d.hoverTarget = child
	d.dispatchMouseMove(parent, render.ScreenPoint{X: 50, Y: 15}, time.Now())
	if childMoves != 1 || parentMoves != 1 {
		t.Fatalf("no-capture bubble: child=%d parent=%d, want 1/1", childMoves, parentMoves)
	}

	// With capture on child: the bubble must terminate at the captured
	// widget. The parent's handler stays at its previous count.
	d.CaptureMouse(child)
	d.lastCursor = render.ScreenPoint{X: 50, Y: 15}
	d.dispatchMouseMove(parent, render.ScreenPoint{X: 50, Y: 20}, time.Now())
	if childMoves != 2 {
		t.Errorf("capture: child should still receive moves, got %d (want 2)", childMoves)
	}
	if parentMoves != 1 {
		t.Errorf("capture: parent must NOT receive bubbled move, got %d (want 1)", parentMoves)
	}

	// Child handler releases capture mid-dispatch (the ComboBox option-
	// click pattern: it picks a row, then calls collapse → ReleaseMouse,
	// then would normally let the bubble continue). The bubble must
	// still stop at the original captured widget — otherwise the moment
	// the combo released capture, the click would leak into the Tree
	// underneath, restoring the original symptom.
	child.OnMouseDown = func(*core.MouseEvent) {
		childMoves++ // reuse the counter as a "child fired" tally
		d.ReleaseMouse()
	}
	d.CaptureMouse(child)
	parentDowns := 0
	parent.OnMouseDown = func(*core.MouseEvent) { parentDowns++ }
	d.handleMouseDown(parent, core.MouseButtonLeft, render.ScreenPoint{X: 50, Y: 20}, 0, time.Now())
	if parentDowns != 0 {
		t.Errorf("mid-bubble ReleaseMouse: parent should not receive bubbled MouseDown, got %d", parentDowns)
	}
}
