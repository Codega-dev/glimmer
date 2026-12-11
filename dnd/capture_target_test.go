package dnd

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// TestDragController_CapturedTargetSurvivesHitTestDrift is the regression for
// "dragging a widget from one container into another shows the drop preview but
// the node snaps back on release." The design canvas captures the mouse for a
// node-move and paints an inline drop preview; that preview reflows the layout
// under the cursor (the source container collapses as the node is pulled out),
// so the live hit-test transiently drifts off the canvas. Before the fix that
// drift flipped the controller's target to nil, firing a spurious OnDragLeave
// that cancelled the move. A widget holding mouse capture must stay the drop
// target so the release still lands an OnDrop.
func TestDragController_CapturedTargetSurvivesHitTestDrift(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	defer dispatch.SetActiveDispatcher(prev)

	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50}, &Payload{Type: "x", Data: "n"})
	// The "canvas": an accepting target that will capture the mouse.
	canvas := newFakeTarget("canvas", render.Rect{X: 100, Y: 0, W: 200, H: 200}, []string{"x"}, true)
	root := makeRootWith(src, canvas)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	// Cross threshold while over the canvas → drag active, target = canvas.
	c.OnMouseMove(root, render.Point{X: 150, Y: 100}, time.Now())
	if c.CurrentTarget() != canvas {
		t.Fatalf("expected canvas as target after entering it, got %v", c.CurrentTarget())
	}

	// Canvas captures the mouse for the node-move (as the real canvas does).
	dispatch.CaptureMouse(canvas)

	// Hit-test now drifts to empty root space (no accepting DropTarget there) —
	// simulating the inline-preview reflow shoving content out from under the
	// cursor. The captured canvas must remain the target.
	c.OnMouseMove(root, render.Point{X: 600, Y: 600}, time.Now())
	if canvas.leaves != 0 {
		t.Errorf("captured canvas got a spurious OnDragLeave (%d) — the drag would cancel and the node snap back", canvas.leaves)
	}
	if c.CurrentTarget() != canvas {
		t.Errorf("target drifted off the captured canvas to %v", c.CurrentTarget())
	}

	if !c.OnMouseUp(render.Point{X: 600, Y: 600}, time.Now()) {
		t.Fatal("OnMouseUp should consume the active drag")
	}
	if canvas.drops != 1 {
		t.Errorf("expected OnDrop on the captured canvas (got %d) — the move was lost", canvas.drops)
	}
}

// TestDragController_TargetInsideCapturedOverlayResolves is the regression
// for "drag-and-drop is dead inside a modal dialog." A shown Dialog detaches
// itself from the widget tree and captures the mouse; the dialog itself is
// not a DropTarget, but widgets inside it are (the configure-data wizard's
// two trees). resolveTarget must hit-test INTO the captured subtree — the
// old up-only walk from the captured widget found nothing, the root
// hit-test couldn't reach the detached overlay, and every drop died
// silently. Capture is also exclusive: an accepting target in the tree
// UNDER the modal must not steal the drop.
func TestDragController_TargetInsideCapturedOverlayResolves(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	defer dispatch.SetActiveDispatcher(prev)

	// The "dialog": a plain, non-accepting container, detached from root.
	dialog := core.NewBaseWidget("dialog")
	dialog.SetBounds(render.Rect{X: 100, Y: 100, W: 600, H: 400})
	src := newFakeSource("src", render.Rect{X: 120, Y: 150, W: 200, H: 300}, &Payload{Type: "x", Data: "field"})
	inside := newFakeTarget("inside", render.Rect{X: 400, Y: 150, W: 200, H: 300}, []string{"x"}, true)
	for _, w := range []core.Widget{src, inside} {
		dialog.AddChild(w)
		w.SetParent(dialog)
	}
	// A decoy accepting target in the root, underneath the modal.
	under := newFakeTarget("under", render.Rect{X: 0, Y: 0, W: 1000, H: 1000}, []string{"x"}, true)
	root := makeRootWith(under)

	dispatch.CaptureMouse(dialog)
	defer dispatch.ReleaseMouseFor(dialog)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 150, Y: 200})
	// Cross threshold, then hover the accepting target inside the dialog.
	c.OnMouseMove(root, render.Point{X: 450, Y: 200}, time.Now())
	if c.CurrentTarget() != core.Widget(inside) {
		t.Fatalf("target = %v, want the accepting widget inside the captured overlay", c.CurrentTarget())
	}
	if under.enters != 0 {
		t.Errorf("the target under the modal saw the drag — capture must be exclusive")
	}

	// Dialog dead space: nothing accepts, and the drag must NOT leak through
	// the modal to the root-level target underneath.
	c.OnMouseMove(root, render.Point{X: 360, Y: 200}, time.Now())
	if c.CurrentTarget() != nil {
		t.Errorf("dead space inside the modal resolved target %v, want none", c.CurrentTarget())
	}

	// Back over the inside target and release: the drop lands there.
	c.OnMouseMove(root, render.Point{X: 450, Y: 200}, time.Now())
	if !c.OnMouseUp(render.Point{X: 450, Y: 200}, time.Now()) {
		t.Fatal("OnMouseUp should consume the active drag")
	}
	if inside.drops != 1 || under.drops != 0 {
		t.Errorf("drops inside/under = %d/%d, want 1/0", inside.drops, under.drops)
	}
}
