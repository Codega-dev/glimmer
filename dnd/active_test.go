package dnd

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// otherDragLayer is a drag layer that is not a DragController and always
// reports an active drag.
type otherDragLayer struct{}

func (otherDragLayer) Active() bool                                     { return true }
func (otherDragLayer) Cancel()                                          {}
func (otherDragLayer) OnMouseDown(core.Widget, render.Point)            {}
func (otherDragLayer) OnMouseMove(core.Widget, render.Point, time.Time) {}
func (otherDragLayer) OnMouseUp(render.Point, time.Time) bool           { return false }
func (otherDragLayer) DrawOverlay(canvas.Surface)                       {}

func TestActivePayload(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(nil)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	if p := ActivePayload(); p != nil {
		t.Fatalf("no dispatcher: ActivePayload = %+v, want nil", p)
	}

	d := dispatch.NewDispatcher()
	dispatch.SetActiveDispatcher(d)
	if p := ActivePayload(); p != nil {
		t.Fatalf("no drag layer: ActivePayload = %+v, want nil", p)
	}

	d.AttachDragLayer(otherDragLayer{})
	if p := ActivePayload(); p != nil {
		t.Fatalf("drag layer is not a DragController: ActivePayload = %+v, want nil", p)
	}

	c := NewController()
	d.AttachDragLayer(c)
	want := &Payload{Type: "x", Data: 42}
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50}, want)
	root := makeRootWith(src)
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	if p := ActivePayload(); p != nil {
		t.Fatalf("pressed below threshold: ActivePayload = %+v, want nil", p)
	}
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	if p := ActivePayload(); p != want {
		t.Fatalf("active drag: ActivePayload = %+v, want %+v", p, want)
	}
	c.OnMouseUp(render.Point{X: 25, Y: 10}, time.Now())
	if p := ActivePayload(); p != nil {
		t.Fatalf("after release: ActivePayload = %+v, want nil", p)
	}
}
