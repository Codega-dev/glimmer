package inputs

import (
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboBox_AsTreeCell_TriggerTextUpdatesAfterTreeDraw isolates the
// "ComboBox embedded directly in a Tree cell" case from the typeEditor
// wrapper. A ComboBox is placed as node.Cells[0]; we open the dropdown,
// click row 1 through the real dispatcher path, then draw the tree.
//
// If this passes, the Tree-cell → cell.Draw → ComboBox.Draw pipeline is
// fine, and any failure in the UML field-grid case is in the typeEditor
// wrapper between Tree and ComboBox. If it fails, the Tree-cell pipeline
// itself is the problem.
func TestComboBox_AsTreeCell_TriggerTextUpdatesAfterTreeDraw(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())

	cb := NewComboBox("cb", []string{"x", "y", "z"})

	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Type", Sizing: ColumnFixed, Width: 200}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "row", Cells: []core.Widget{cb}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()

	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	tt.Layout(tt.Bounds())

	if cb.Bounds().W <= 0 || cb.Bounds().H <= 0 {
		t.Fatalf("combo bounds empty after tree.Layout: %+v", cb.Bounds())
	}

	// Open the dropdown.
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatal("combo should be Expanded() after first click")
	}

	// Pick row 1 ("y") via the dispatcher — same path the live app uses.
	drop := render.ScreenRect(cb.pop.Bounds())
	clickX := drop.X + 20
	clickY := drop.Y + 8 /*paperPadY*/ + cb.RowHeight + cb.RowHeight/2
	d.SimulateMouseDown(tt, core.MouseButtonLeft, render.ScreenPoint{X: clickX, Y: clickY}, 0, time.Now())

	if cb.Selected != 1 {
		t.Fatalf("after picking row 1: cb.Selected=%d, want 1", cb.Selected)
	}

	// Draw the tree; ComboBox.Draw should fire as a side-effect of
	// Tree's per-cell draw loop and sync the trigger label.
	img := ebiten.NewImage(200, 200)
	tt.Draw(gpu.NewEbitenSurface(img))
	if got := cb.Trigger().Text(); got != "y" {
		t.Errorf("after tt.Draw: cb.Trigger().Text()=%q, want %q — tree-cell did not redraw combo", got, "y")
	}
}
