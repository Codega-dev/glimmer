package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// cellPadBase4Theme installs a base-4 spacing theme for the test's lifetime so
// the Space-multiple literals below are exact: Space(1) = 4, Space(InsetMd) =
// Space(3) = 12. The real light theme cannot be imported in-package (import
// cycle through the glimmer top-level aliases); only the spacing grid matters
// to cellPad, and base 4 is the grid the literals assume.
func cellPadBase4Theme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestMenuCellPadFlooredAtInsetMd: a Menu's list is menu-mode (MinimalChrome +
// flatSurface), so its horizontal cell pad is floored at the InsetMd role —
// Space(3) = 12px at base 4 — whatever the density's vertical row padding.
// MenuRegular and MenuDense both floor to 12, and the row heights stay the
// values they had before the floor (which is horizontal only): each density's
// row-height literal is what the density sets, and the list's realized row
// height is what SetRowHeight lands on for it (the nearest padding multiple to
// the density's target — 32 / 24 under the base-4 reference metrics), exactly
// as it was before the floor existed.
func TestMenuCellPadFlooredAtInsetMd(t *testing.T) {
	installPopupLayer(t)
	cellPadBase4Theme(t)
	for _, tc := range []struct {
		size   MenuSize
		name   string
		target int // the row-height literal the density sets
		rowH   int // the realized row height, unchanged by the floor
	}{
		{MenuRegular, "Regular", 28, 32},
		{MenuDense, "Dense", 22, 24},
	} {
		m := NewMenu("m_"+tc.name, []menus.MenuItem{{Label: "One", OnClick: func() {}}})
		m.SetSize(tc.size)
		anchor := core.NewBaseWidget("a")
		anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
		m.ShowAnchored(anchor)
		l := m.content.list
		if got := l.cellPad(); got != 12 {
			t.Errorf("%s: cellPad = %d, want the InsetMd floor 12", tc.name, got)
		}
		if got := m.rowHeight(); got != tc.target {
			t.Errorf("%s: row-height target = %d, want the density's literal %d", tc.name, got, tc.target)
		}
		if got := l.RowHeightPx(); got != tc.rowH {
			t.Errorf("%s: list row height = %d, want %d (the value before the floor)", tc.name, got, tc.rowH)
		}
		m.Hide()
	}
}

// TestMinimalChromeTreeCellPadFloored: a Tree with MinimalChrome and a dense
// RowPadV (1 → 4px of vertical padding per side) still pads cells horizontally
// by at least the InsetMd role: 12px at base 4.
func TestMinimalChromeTreeCellPadFloored(t *testing.T) {
	cellPadBase4Theme(t)
	tt := NewTree("t")
	tt.MinimalChrome = true
	tt.RowPadV = 1
	if got := tt.cellPad(); got != 12 {
		t.Errorf("cellPad = %d, want the InsetMd floor 12", got)
	}
}

// TestPlainTreeCellPadNotFloored: a Tree with neither menu-mode flag keeps the
// symmetric behaviour — cellPad equals Space(RowPadV) (4px at RowPadV 1).
func TestPlainTreeCellPadNotFloored(t *testing.T) {
	cellPadBase4Theme(t)
	tt := NewTree("t")
	tt.RowPadV = 1
	if got := tt.cellPad(); got != 4 {
		t.Errorf("cellPad = %d, want Space(RowPadV) = 4", got)
	}
}

// TestExplicitCellPadWinsInMenuMode: an explicit CellPad overrides the floor
// even in menu mode.
func TestExplicitCellPadWinsInMenuMode(t *testing.T) {
	cellPadBase4Theme(t)
	tt := NewTree("t")
	tt.MinimalChrome = true
	tt.CellPad = 6
	if got := tt.cellPad(); got != 6 {
		t.Errorf("cellPad = %d, want the explicit CellPad 6", got)
	}
}
