package mainwindow

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// layoutCounter counts Layout passes and can be told to move a child, the way
// a container whose content grew re-places it.
type layoutCounter struct {
	*core.BaseWidget
	passes int
	child  *core.BaseWidget
	childX int
}

func (w *layoutCounter) Layout(r render.Rect) {
	w.passes++
	w.SetBounds(r)
	w.child.SetBounds(render.Rect{X: w.childX, W: 10, H: 10})
}

func newLayoutCounter() *layoutCounter {
	w := &layoutCounter{BaseWidget: core.NewBaseWidget("root"), child: core.NewBaseWidget("child")}
	w.SetSelf(w)
	w.AddChild(w.child)
	return w
}

// LayoutIfChanged is what lets an idle window skip layout every tick: it must
// lay out on the first pass, after any invalidation, on a resize and on a root
// swap — and skip otherwise. A pass that moves widgets is followed by one more
// pass (the generation is snapshotted before it), so layout still settles.
func TestLayoutIfChanged_SkipsOnlyUnchangedFrames(t *testing.T) {
	root := newLayoutCounter()
	m := NewMainWindow(root)

	m.LayoutIfChanged(100, 80) // first pass places the child: moves bounds
	m.LayoutIfChanged(100, 80) // settle pass after the move
	settled := root.passes
	m.LayoutIfChanged(100, 80)
	m.LayoutIfChanged(100, 80)
	if root.passes != settled {
		t.Fatalf("unchanged frames still laid out: %d passes after settling at %d", root.passes, settled)
	}

	root.child.RepaintSelf()
	m.LayoutIfChanged(100, 80)
	if root.passes != settled+1 {
		t.Errorf("an invalidation did not trigger a layout pass")
	}

	m.LayoutIfChanged(120, 80)
	if root.passes != settled+2 {
		t.Errorf("a resize did not trigger a layout pass")
	}

	root.childX = 5 // the next pass will move the child
	root.child.RepaintSelf()
	m.LayoutIfChanged(120, 80)
	m.LayoutIfChanged(120, 80)
	if root.passes != settled+4 {
		t.Errorf("a pass that moved a widget was not followed by a settle pass (%d passes, want %d)", root.passes, settled+4)
	}

	m.Root = newLayoutCounter()
	m.LayoutIfChanged(120, 80)
	if m.Root.(*layoutCounter).passes != 1 {
		t.Errorf("a root swap did not trigger a layout pass")
	}

	st := m.TakeFrameStats()
	if st.LaidOut == 0 || st.LayoutSkipped == 0 {
		t.Errorf("frame stats not counted: %+v", st)
	}
}

// Popups and overlays live outside the root, so showing or dismissing one
// must invalidate the frame by itself. The test owns its window: the popup and
// overlay helpers reach their layers through the active dispatcher, which
// NewMainWindow installs with both layers attached, so no earlier test's
// window is needed.
func TestPopupAndOverlayChangesInvalidateTheFrame(t *testing.T) {
	prev := dispatch.ActiveDispatcher()
	m := NewMainWindow(core.NewBaseWidget("root"))
	t.Cleanup(func() {
		m.Close()
		dispatch.SetActiveDispatcher(prev)
	})

	gen := core.FrameGeneration()
	pu := &testPopup{BaseWidget: core.NewBaseWidget("popup")}
	popup.ShowPopup(pu)
	if core.FrameGeneration() == gen {
		t.Error("showing a popup did not invalidate the frame")
	}
	if got := popup.Widgets(); len(got) != 1 || got[0] != core.Widget(pu) {
		t.Errorf("the popup did not land in this window's layer: %v", got)
	}
	gen = core.FrameGeneration()
	popup.DismissPopup(pu)
	if core.FrameGeneration() == gen {
		t.Error("dismissing a popup did not invalidate the frame")
	}
	ov := &testOverlay{BaseWidget: core.NewBaseWidget("overlay")}
	gen = core.FrameGeneration()
	overlay.PushOverlay(ov)
	if core.FrameGeneration() == gen {
		t.Error("pushing an overlay did not invalidate the frame")
	}
	if got := overlay.Widgets(); len(got) != 1 || got[0] != core.Widget(ov) {
		t.Errorf("the overlay did not land in this window's layer: %v", got)
	}
	gen = core.FrameGeneration()
	overlay.PopOverlay(ov)
	if core.FrameGeneration() == gen {
		t.Error("popping an overlay did not invalidate the frame")
	}
}

// Game is the adapter hosts embed: its Draw is DrawRootIfChanged, so a second
// Draw with nothing invalidated in between must be skipped.
func TestGameDrawSkipsWhenNothingInvalidated(t *testing.T) {
	g := NewGame(NewMainWindow(newLayoutCounter()))
	screen := ebiten.NewImage(100, 80)
	// Settle: the first passes move widgets and create cache layers, which
	// invalidate, so a couple of frames run before the window is idle.
	for i := 0; i < 3; i++ {
		g.Layout(100, 80)
		g.Draw(screen)
	}
	g.mw.TakeFrameStats()
	g.Draw(screen)
	g.Draw(screen)
	st := g.mw.TakeFrameStats()
	if st.Drawn != 0 || st.DrawSkipped != 2 {
		t.Errorf("Game.Draw twice with no invalidation: %+v, want both skipped", st)
	}
}
