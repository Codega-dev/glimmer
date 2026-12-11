package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_ContentColumnNeverPushesCellsOffGrid is a regression test for a
// cross-boundary layout bug seen in garnish's "Configure data" wizard: the
// Available-fields list (a headerless List-variant Tree with a content-sized
// "Field" column and a right-aligned type-chip column) placed the chip cell
// PAST the tree's right edge — the chip painted outside its parent pane.
//
// Root cause: columnWidths pinned the content-sized column to its full natural
// width first, then the interactive chip column floored on its widget min, so
// the two summed to more than the tree's bounds and the chip's rect started
// beyond the right edge. A cell laid out outside the widget breaks both paint
// clipping and hit-testing (the layout invariant HitTest relies on). Soft
// Content/text columns must yield — ellipsize — so the grid always fits.
func TestTree_ContentColumnNeverPushesCellsOffGrid(t *testing.T) {
	// Mirror pages.ConfigureData.populateAvailable: List variant (no header),
	// Content Field column + a fixed right-aligned type-chip column.
	tt := NewTree("avail")
	tt.SetVariant(TreeList) // headerless flat list, like the Available pane
	tt.SetColumns([]TreeColumn{
		{Title: "Field", Sizing: ColumnContent, MinWidth: 90},
		{Title: "Type", Sizing: ColumnFixed, Width: 56, Align: ColumnAlignRight},
	})
	var kids []*TreeNode
	for _, name := range []string{"firstRegistered", "lastRegistered", "handlers", "identity"} {
		chip := NewChip("chip-"+name, "date")
		chip.ChipSize = ChipSizeSmall
		chip.ChipVariant = ChipOutlined
		kids = append(kids, &TreeNode{
			Label: name,
			Cells: []core.Widget{NewLabel("f-"+name, name), chip},
		})
	}
	// a 2-column List: sourced Lists are
	// single-column by design (SetSource forces one column), so this
	// content-vs-chip floor shape only exists on the static path.
	tt.SetRoot(&TreeNode{Expanded: true, Children: kids})

	// Choose a width from the columns' own hard floors so the assertion holds
	// regardless of theme metrics: just above the combined floor budget (so the
	// grid CAN fit once the soft Field column yields) yet far below the Field
	// column's natural width (so before the fix the pinned content width shoved
	// the chip off the edge). A hardcoded width would drift as spacing tokens
	// change; deriving it from effMinWidth keeps the test pinned to the bug.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 4096, H: 200}) // populate cell measures
	floorBudget := tt.effMinWidth(0) + tt.effMinWidth(1)
	W := floorBudget + tt.cellPad() // a little slack above the floors
	tt.Layout(render.Rect{X: 0, Y: 0, W: W, H: 200})

	right := tt.Bounds().X + tt.Bounds().W

	// The summed column widths must fit the grid: no column may start off-edge.
	widths := tt.columnWidths()
	sum := 0
	for _, w := range widths {
		sum += w
	}
	if sum > tt.Bounds().W {
		t.Errorf("column widths sum to %d > tree width %d; a column starts past the right edge", sum, tt.Bounds().W)
	}

	// Every laid-out chip cell must sit fully within the tree's bounds.
	for _, n := range kids {
		cell := tt.cellFor(n, 1)
		b := cell.Bounds()
		if b.X+b.W > right {
			t.Errorf("chip for %q laid out at X+W=%d, past tree right edge %d — cell paints outside its parent",
				n.Label, b.X+b.W, right)
		}
		if b.X < tt.Bounds().X {
			t.Errorf("chip for %q laid out at X=%d, left of tree edge %d", n.Label, b.X, tt.Bounds().X)
		}
	}
}
