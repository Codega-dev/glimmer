package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboBox_InsideModalDialog is the end-to-end regression for the
// configure-binding wizard bug: a ComboBox inside a shown Dialog (which holds
// mouse capture and paints on the overlay layer) must open its dropdown on a
// trigger click, and a click on a dropdown row — a popup OUTSIDE the dialog's
// widget subtree — must select the option, not vanish into the dialog's
// capture. Drives real dispatcher routing via SimulateClick, not direct
// handler calls.
func TestComboBox_InsideModalDialog(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 1200, H: 800})

	combo := NewComboBox("tables", []string{"tickets", "users", "groups"})
	dlg := dialogs.NewDialog("dlg")
	dlg.Title = "Configure binding"
	dlg.SetContent(combo)
	dlg.SetParent(root)
	dlg.Show(1200, 800)
	t.Cleanup(dlg.Close)

	if d.Captured() == nil {
		t.Fatal("shown dialog should hold mouse capture")
	}

	// Click the combo trigger — inside the captured dialog's subtree.
	tb := combo.Trigger().Bounds()
	trigger := render.ScreenPoint{X: tb.X + tb.W/2, Y: tb.Y + tb.H/2}
	d.SimulateClick(root, core.MouseButtonLeft, trigger, core.Modifiers(0), time.Now())
	if !combo.Expanded() {
		t.Fatal("trigger click under dialog capture should open the dropdown")
	}

	// Click the "users" row — the dropdown popup is outside the dialog's
	// subtree, so this only works if popups hit-test above mouse capture.
	l := combo.content.list
	row := combo.optionRow(1)
	rowPt := render.ScreenPoint{
		X: l.Bounds().X + 10,
		Y: l.bodyTop() + row*l.RowHeightPx() + l.RowHeightPx()/2,
	}
	d.SimulateClick(root, core.MouseButtonLeft, rowPt, core.Modifiers(0), time.Now())

	if combo.Selected != 1 {
		t.Errorf("after clicking the second row, Selected = %d, want 1", combo.Selected)
	}
	if combo.Expanded() {
		t.Error("picking an option should collapse the dropdown")
	}
	if d.Captured() == nil {
		t.Error("the dialog should still hold capture after the pick")
	}
}
