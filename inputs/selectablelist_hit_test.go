package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A box/ring SelectableList placed edge-to-edge in a Tree cell (taller and
// wider than its natural indicator) must be clickable across the WHOLE cell —
// no dead strip in the padding or below the box — so a checkbox cell reliably
// toggles wherever the user clicks. Regression for "toggling variant-tree
// checkboxes is hit and miss".
func TestSelectableList_OptionAtFillsCell(t *testing.T) {
	cb := NewCheckbox("cb", []string{""})
	cell := render.Rect{X: 100, Y: 200, W: 80, H: 40} // 40dp row, wide column
	cb.SetBounds(cell)

	inside := []render.Point{
		{X: cell.X, Y: cell.Y},                           // top-left corner
		{X: cell.X + cell.W - 1, Y: cell.Y},              // top-right
		{X: cell.X, Y: cell.Y + cell.H - 1},              // bottom-left
		{X: cell.X + cell.W - 1, Y: cell.Y + cell.H - 1}, // bottom-right
		{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2},     // centre
		{X: cell.X + 2, Y: cell.Y + cell.H - 2},          // lower-left padding
	}
	for _, p := range inside {
		if got := cb.optionAt(p.X, p.Y); got != 0 {
			t.Errorf("optionAt(%d,%d) inside cell = %d, want 0 (full-cell hit)", p.X, p.Y, got)
		}
	}

	outside := []render.Point{
		{X: cell.X - 1, Y: cell.Y + cell.H/2},      // left of cell
		{X: cell.X + cell.W, Y: cell.Y},            // right edge (exclusive)
		{X: cell.X + cell.W/2, Y: cell.Y - 1},      // above
		{X: cell.X + cell.W/2, Y: cell.Y + cell.H}, // below (exclusive)
	}
	for _, p := range outside {
		if got := cb.optionAt(p.X, p.Y); got != -1 {
			t.Errorf("optionAt(%d,%d) outside cell = %d, want -1", p.X, p.Y, got)
		}
	}
}

// A multi-option vertical list still maps clicks to distinct rows (the fix must
// not collapse a real list into a single hit target).
func TestSelectableList_OptionAtMultiRow(t *testing.T) {
	list := NewCheckbox("cb", []string{"a", "b", "c"})
	nat := list.Measure(render.Constraints{})
	list.SetBounds(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})

	rowH := list.effectiveRowHeight()
	// A point in the vertical middle of each option's drawn row resolves to it.
	for i := 0; i < 3; i++ {
		y := i*(rowH+list.optionGap()) + rowH/2
		if got := list.optionAt(2, y); got != i {
			t.Errorf("optionAt row %d (y=%d) = %d, want %d", i, y, got, i)
		}
	}
}
