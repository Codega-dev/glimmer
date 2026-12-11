package dispatch

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestCapture_ReleaseReachesCapturerWhenDownTargetOrphaned is the regression
// for "dragging a container into another container shows the ghost but never
// drops in." The design canvas captures the mouse for a node-move and then
// removes the dragged node from the tree to build its inline preview. The
// original press-target lives inside that removed subtree, so its parent chain
// no longer climbs back to the canvas. On release the dispatcher bubbled the
// mouse-up from that orphaned target and never reached the canvas, so the
// canvas's OnMouseUp — which commits the move — was silently skipped.
//
// A capturer must receive the release even when the down-target was pulled out
// of the tree mid-gesture.
func TestCapture_ReleaseReachesCapturerWhenDownTargetOrphaned(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher

	// canvas (capturer) → node (dragged) → inner (press hit-target).
	canvas := core.NewBaseWidget("canvas")
	canvas.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	node := core.NewBaseWidget("node")
	node.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 50})
	canvas.AddChild(node)
	inner := core.NewBaseWidget("inner")
	inner.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	node.AddChild(inner)

	canvasUp := 0
	canvas.OnMouseUp = func(*core.MouseEvent) { canvasUp++ }

	at := render.ScreenPoint{X: 50, Y: 15}
	// Press lands on the inner widget → it becomes the down-target.
	d.handleMouseDown(canvas, core.MouseButtonLeft, at, 0, time.Now())

	// Canvas captures the mouse for the move, then removes the dragged node
	// from the tree (as activateMoveDrag does), orphaning inner's parent chain.
	d.CaptureMouse(canvas)
	canvas.RemoveChild(node)
	node.SetParent(nil)

	d.handleMouseUp(canvas, core.MouseButtonLeft, at, 0, time.Now())

	if canvasUp != 1 {
		t.Errorf("canvas (capturer) OnMouseUp fired %d times, want 1 — the release never reached the capturer, so the move never commits", canvasUp)
	}
}
