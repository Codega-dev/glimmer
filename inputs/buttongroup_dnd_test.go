package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layoutGroupForDrag lays a two-destination group out at a known rect so
// member buttons have bounds to hit-test against.
func layoutGroupForDrag(t *testing.T) *ButtonGroup {
	t.Helper()
	bg := NewButtonGroup("bg-drag", theme.ButtonText)
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	return bg
}

func centerOf(w core.Widget) render.Point {
	b := w.Bounds()
	return render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

// TestButtonGroup_StartDragResolvesMember verifies group-negotiated
// dragging: the pressed member resolves by position, the host decides
// per member, and spacers/misses cancel.
func TestButtonGroup_StartDragResolvesMember(t *testing.T) {
	bg := layoutGroupForDrag(t)
	if p := bg.StartDrag(centerOf(bg.Button(0))); p != nil {
		t.Errorf("no DragPayloadFor: StartDrag must be nil, got %+v", p)
	}
	bg.SetDragSource(func(idx int) *dnd.Payload {
		if idx == 0 {
			return &dnd.Payload{Type: "x/test;state=s1"}
		}
		return nil
	})
	if p := bg.StartDrag(centerOf(bg.Button(0))); p == nil || p.Type != "x/test;state=s1" {
		t.Errorf("member 0 should drag, got %+v", p)
	}
	if p := bg.StartDrag(centerOf(bg.Button(1))); p != nil {
		t.Errorf("member 1 vetoed by host, want nil, got %+v", p)
	}
	if p := bg.StartDrag(render.Point{X: -50, Y: -50}); p != nil {
		t.Errorf("off-group press must cancel, got %+v", p)
	}
}

// TestButtonGroup_DropTargetOptIn pins the default (accepts nothing) and
// the enabled path, including the nil-callback reject.
func TestButtonGroup_DropTargetOptIn(t *testing.T) {
	bg := layoutGroupForDrag(t)
	if len(bg.AcceptedTypes()) != 0 {
		t.Errorf("default AcceptedTypes = %v, want empty", bg.AcceptedTypes())
	}
	dropped := false
	bg.SetDropTarget([]string{"x/test"}, func(*core.DropEvent) bool { dropped = true; return true })
	ev := &core.DropEvent{}
	if !bg.OnDrop(ev) || !dropped {
		t.Error("enabled drop target should accept and fire")
	}
	over := &core.DragEvent{}
	bg.OnDragOver(over)
	if !over.Accept {
		t.Error("drag-over should auto-accept")
	}
	bg.SetDropTarget([]string{"x/test"}, nil)
	if bg.OnDrop(ev) {
		t.Error("nil callback must reject")
	}
}
