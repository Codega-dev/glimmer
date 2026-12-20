package mainwindow

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/overlay"
)

type tickOverlay struct {
	*core.BaseWidget
	ticks int
}

func newTickOverlay(id string) *tickOverlay {
	w := &tickOverlay{BaseWidget: core.NewBaseWidget(id)}
	w.SetSelf(w)
	return w
}

func (w *tickOverlay) Update() { w.ticks++ }

func (w *tickOverlay) DrawOverlay(canvas.Surface) {}

func TestUpdateRoot_OverlayUpdateOnce(t *testing.T) {
	root := core.NewBaseWidget("root")
	m := NewMainWindow(root)
	defer m.Close()

	// overlay widget also in Root tree
	inTree := newTickOverlay("in-tree")
	root.AddChild(inTree)
	overlay.PushOverlay(inTree)
	defer overlay.PopOverlay(inTree)

	// overlay widget outside Root tree
	outside := newTickOverlay("outside")
	overlay.PushOverlay(outside)
	defer overlay.PopOverlay(outside)

	// overlay widget whose parent does not return it from Children()
	orphan := newTickOverlay("orphan")
	parent := core.NewBaseWidget("parent")
	root.AddChild(parent)
	orphan.SetParent(parent) // parent chain, but not in Children()
	overlay.PushOverlay(orphan)
	defer overlay.PopOverlay(orphan)

	m.UpdateRoot()

	if inTree.ticks != 1 {
		t.Errorf("in-tree overlay ticks = %d, want 1", inTree.ticks)
	}
	if outside.ticks != 1 {
		t.Errorf("outside overlay ticks = %d, want 1", outside.ticks)
	}
	if orphan.ticks != 1 {
		t.Errorf("orphan overlay ticks = %d, want 1", orphan.ticks)
	}
}
