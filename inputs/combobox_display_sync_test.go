package inputs

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboBox_TriggerTextReflectsSelectionAfterClickAndDraw is the
// smallest end-to-end test for the combobox display-sync contract:
// after the user opens the dropdown, clicks a row, and the surrounding
// app draws a new frame, the trigger field must show the picked option's
// text. No tree, no wrapper widget — just a ComboBox with valid bounds.
//
// If this fails, ComboBox itself is broken: any composition that relies
// on it will also fail. If it passes, the bug lies in some composing
// widget (Tree cell, typeEditor wrapper, etc.) and not the combo.
func TestComboBox_TriggerTextReflectsSelectionAfterClickAndDraw(t *testing.T) {
	cb := NewComboBox("cb", []string{"x", "y", "z"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Layout(cb.Bounds())

	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatal("combo should be Expanded() after first click")
	}
	// Pick row 1 ("y") by clicking it in the dropdown List.
	clickComboRow(cb, 1)
	if cb.Selected != 1 {
		t.Fatalf("after picking row 1: Selected=%d, want 1", cb.Selected)
	}

	// Now the bug-of-interest: does the trigger field display the new
	// selection after a redraw? Combo.Draw should sync input.text from
	// triggerLabel() every frame, so the next Draw on a fresh image
	// should leave the trigger showing "y".
	img := ebiten.NewImage(200, 30)
	cb.Draw(gpu.NewEbitenSurface(img))
	if got := cb.Trigger().Text(); got != "y" {
		t.Errorf("after Draw: Trigger().Text()=%q, want %q — combo's display did not sync to Selected", got, "y")
	}
}
