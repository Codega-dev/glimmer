package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestTree_CheckboxColumnFloorsOnWidgetMin is a regression test for a
// cross-boundary bug: a narrow parent squeezed a checkbox-cell column below
// the box size, clipping the control. The column must floor on the cell
// widget's intrinsic min (SelectableList declares its indicator width as
// Hints.Min), so an interactive cell can never be crushed to a clipped
// sliver — while a plain text column stays free to shrink and ellipsize.
func TestTree_CheckboxColumnFloorsOnWidgetMin(t *testing.T) {
	cols := []TreeColumn{
		{Title: "A very long header that will never fit", Field: "field"},
		{Title: "On", Field: "value"},
	}
	src := &SliceSource[int]{
		Items: []int{0},
		Cols:  cols,
		Key:   func(i int) RowKey { return RowKey("a") },
		Row: func(i int) Row {
			return Row{Key: RowKey("a"), Record: map[string]any{"field": "flag", "value": true}}
		},
	}
	tt := NewTree("cbfloor")
	tt.SetSource(src)
	// Squeeze the whole grid far narrower than the two columns' natural widths.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 48, H: 120})

	node := tt.VisibleNodes()[0]
	cell := tt.cellFor(node, 1)
	if _, ok := cell.(*Checkbox); !ok {
		t.Fatalf("bool value cell = %T, want *Checkbox", cell)
	}
	cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	boxMin := cell.Base().Hints.Min.W
	if boxMin <= 0 {
		t.Fatalf("checkbox cell declared no intrinsic min (Hints.Min.W=%d); "+
			"SelectableList.Measure must floor it on the indicator width", boxMin)
	}

	widths := tt.columnWidths()
	// The checkbox column must be at least the box min (plus cell padding) so
	// the control renders whole, even though the grid is far too narrow.
	wantFloor := boxMin + 2*tt.cellPad()
	if widths[1] < wantFloor {
		t.Errorf("checkbox column width = %d, want >= %d (box %d + padding); "+
			"a squeezed column crushed the control", widths[1], wantFloor, boxMin)
	}
	// The text column yields ahead of the checkbox, but only down to its own
	// header title — a column whose heading is clipped can't be identified at
	// all, which is worse than values that ellipsize. When both floors together
	// exceed the bounds (as here, at W=48) the grid overflows and the host
	// scrolls rather than crushing either column.
	if floor := tt.headerMinWidth(0); widths[0] < floor {
		t.Errorf("text column width = %d fell below its header floor %d; the title clips",
			widths[0], floor)
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	if total <= tt.Bounds().W {
		t.Errorf("expected the floors to overflow the 48px bounds, got total %d; "+
			"this test only exercises the crush path when they do", total)
	}
}
