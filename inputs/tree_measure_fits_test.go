package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A Tree laid out at the width it asked for must fit inside it. Measure exists
// to answer "how wide do I want to be"; if the answer is too small the parent
// hands back exactly that and the trailing columns are cropped — silently,
// because clipping is not an error.
//
// This is the contract behind a user-visible defect: the UML table card's
// "Default" column vanished entirely, because every column in that grid carries
// a MinWidth and no content, and Measure floored each one at MinWidth while
// layout floored it at MinWidth *plus* the cell padding it draws with.
func TestTree_MeasuredWidthFitsItsOwnColumns(t *testing.T) {
	cases := []struct {
		name    string
		cellPad int
		cols    []TreeColumn
	}{
		{
			name:    "empty content columns with minimums",
			cellPad: 4,
			cols: []TreeColumn{
				{Title: "Name", Sizing: ColumnContent, MinWidth: 64},
				{Title: "Type", Sizing: ColumnContent, MinWidth: 64},
				{Title: "Null", Sizing: ColumnFixed, Width: 32},
				{Title: "Uniq", Sizing: ColumnFixed, Width: 32},
				{Title: "Filter", Sizing: ColumnFixed, Width: 36},
				{Title: "Sort", Sizing: ColumnFixed, Width: 32},
				{Title: "Hide", Sizing: ColumnFixed, Width: 32},
				{Title: "Default", Sizing: ColumnContent, MinWidth: 64},
			},
		},
		{
			name:    "no padding",
			cellPad: 0,
			cols: []TreeColumn{
				{Title: "A", Sizing: ColumnContent, MinWidth: 80},
				{Title: "B", Sizing: ColumnContent, MinWidth: 80},
			},
		},
		{
			name:    "wide padding",
			cellPad: 12,
			cols: []TreeColumn{
				{Title: "A", Sizing: ColumnContent, MinWidth: 40},
				{Title: "B", Sizing: ColumnFixed, Width: 40},
				{Title: "C", Sizing: ColumnContent, MinWidth: 40},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := NewTree("t")
			tr.SetColumns(c.cols)
			tr.CellPad = c.cellPad
			tr.SuppressHierarchy = true
			tr.HideRoot = true
			tr.SetSource(&SliceSource[Row]{
				Items: []Row{
					{Key: "r0", Texts: make([]string, len(c.cols))},
					{Key: "r1", Texts: make([]string, len(c.cols))},
				},
				Key: func(r Row) RowKey { return r.Key },
				Row: func(r Row) Row { return r },
			})

			want := tr.Measure(render.Constraints{MaxW: 4000, MaxH: 4000})
			tr.Layout(render.Rect{X: 0, Y: 0, W: want.W, H: want.H})

			widths := tr.columnWidths()
			total := 0
			for _, w := range widths {
				total += w
			}
			if total > want.W {
				t.Errorf("Measure asked for %dpx but the columns resolve to %dpx (%v) — "+
					"the last %dpx is cropped wherever this Tree is laid out at its natural width",
					want.W, total, widths, total-want.W)
			}
		})
	}
}
