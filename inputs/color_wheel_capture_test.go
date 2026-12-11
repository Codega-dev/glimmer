package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// TestColorWheel_AbortedRingDragReleasesCapture is the regression for the
// leaked wheel capture that froze the ColorPickerDialog: a ring drag whose
// button release arrives as a move (no routed MouseUp) must clear dragMode
// AND release capture, so a later mouse-up releases nothing and the dialog's
// action button still hit-tests.
func TestColorWheel_AbortedRingDragReleasesCapture(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	wheel := NewColorWheel("w")
	wheel.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	root.AddChild(wheel)
	apply := NewButton("apply", "Apply")
	apply.Layout(render.Rect{X: 0, Y: 300, W: 120, H: 32})
	root.AddChild(apply)

	p := ringPointAt(wheel, 90)
	if !wheel.pointInRing(p) {
		t.Fatalf("point %v should be on the ring", p)
	}
	d.SimulateMouseDown(root, core.MouseButtonLeft, render.ScreenPoint{X: p.X, Y: p.Y}, 0, time.Now())
	if d.Captured() != core.Widget(wheel) {
		t.Fatalf("ring press should capture the mouse, got %v", d.Captured())
	}
	// The release arrives as a move with the left button no longer held.
	wheel.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: p.X + 4, Y: p.Y}, Buttons: 0})
	if wheel.dragMode != 0 {
		t.Fatalf("aborted move should clear dragMode, got %d", wheel.dragMode)
	}
	if got := d.Captured(); got != nil {
		t.Fatalf("aborted move must release capture, got %v", got)
	}
	d.SimulateMouseUp(root, core.MouseButtonLeft, render.ScreenPoint{X: p.X + 4, Y: p.Y}, 0, time.Now())
	if got := d.Captured(); got != nil {
		t.Fatalf("capture after aborted drag + mouse-up = %v, want nil", got)
	}
	centre := render.Point{X: 60, Y: 316}
	if hit := dispatch.HitTest(root, centre); hit != core.Widget(apply) {
		t.Fatalf("dialog action button should still hit-test, got %v", hit)
	}
}

// TestAlphaSlider_AbortedDragReleasesCapture covers the same abort sequence
// on the alpha track: a move reporting the button released must drop the
// dragging flag and the capture, so a later mouse-up leaves no capture.
func TestAlphaSlider_AbortedDragReleasesCapture(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	track := newAlphaSlider("alpha")
	track.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	root.AddChild(track)

	down := render.Point{X: 150, Y: 10}
	d.SimulateMouseDown(root, core.MouseButtonLeft, render.ScreenPoint{X: down.X, Y: down.Y}, 0, time.Now())
	if d.Captured() != core.Widget(track) {
		t.Fatalf("alpha press should capture the mouse, got %v", d.Captured())
	}
	track.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 160, Y: 10}, Buttons: 0})
	if track.dragging {
		t.Fatal("aborted move should clear the dragging flag")
	}
	if got := d.Captured(); got != nil {
		t.Fatalf("aborted alpha move must release capture, got %v", got)
	}
	d.SimulateMouseUp(root, core.MouseButtonLeft, render.ScreenPoint{X: 160, Y: 10}, 0, time.Now())
	if got := d.Captured(); got != nil {
		t.Fatalf("capture after aborted alpha drag + mouse-up = %v, want nil", got)
	}
}
