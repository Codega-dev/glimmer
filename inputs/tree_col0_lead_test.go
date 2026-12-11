package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// leadTestTree is a two-level tree whose column 0 holds a control cell, with
// both of the reservations that push that control rightward: the reorder grip
// gutter and the hierarchy caret + indent.
func leadTestTree(t *testing.T) (*Tree, *Checkbox, *Checkbox) {
	t.Helper()
	tt := NewTree("lead")
	tt.HideRoot = true
	tt.RowReorder = RowReorderFlat
	tt.RowDragAlways = true
	tt.SetColumns([]TreeColumn{
		{Title: "", Sizing: ColumnContent, Align: ColumnAlignCenter},
		{Title: "Field"},
	})

	parentBox := NewCheckbox("p-tick", []string{""})
	childBox := NewCheckbox("c-tick", []string{""})
	child := &TreeNode{Label: "child", Cells: []core.Widget{childBox, NewLabel("c-lbl", "child")}}
	parent := &TreeNode{
		Label:    "parent",
		Cells:    []core.Widget{parentBox, NewLabel("p-lbl", "parent")},
		Expanded: true,
		Children: []*TreeNode{child},
	}
	// the reorder-grip gutter only exists when rows
	// are reorderable, and sourced rows need a MoveSource for that; this
	// chrome test covers the static gutter path.
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{parent}})
	return tt, parentBox, childBox
}

// TestTree_Col0WidthCoversItsLead is the regression for column-0 controls
// rendering clipped on nested rows.
//
// Column 0 is one width for every row, but its lead is per row: the grip
// gutter, the caret slot and one indent step per level all come out of that
// width before the cell gets any. The width was derived from the cell alone, so
// a nested row's cell was handed less than it asked for and drew clipped.
func TestTree_Col0WidthCoversItsLead(t *testing.T) {
	tt, parentBox, childBox := leadTestTree(t)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	// Measure before reading bounds: a control reports its intrinsic min from
	// Measure, which is the width below which it clips.
	wantParent := parentBox.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W
	wantChild := childBox.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	if got := parentBox.Bounds().W; got < wantParent {
		t.Errorf("parent row: column-0 checkbox laid out %dpx wide, needs %dpx — it renders clipped", got, wantParent)
	}
	if got := childBox.Bounds().W; got < wantChild {
		t.Errorf("child row: column-0 checkbox laid out %dpx wide, needs %dpx — it renders clipped", got, wantChild)
	}

	// The deepest row is the one the width has to satisfy, so the column must be
	// wide enough for the lead its cells actually start after.
	if w, lead := tt.columnWidths()[0], tt.maxCol0Lead(); w-lead < wantChild {
		t.Errorf("column 0 is %dpx with a %dpx lead, leaving %dpx for a cell that needs %dpx",
			w, lead, w-lead, wantChild)
	}
}

// The lead only exists when something reserves it. A flat table with no carets,
// no selection checkboxes and no drag grips must not pay for one — its column 0
// would otherwise start with a gap it never fills.
func TestTree_Col0WidthAddsNoLeadWhenNothingReservesOne(t *testing.T) {
	tt := NewTree("flat")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{{Title: "", Sizing: ColumnContent}, {Title: "Field"}})
	box := NewCheckbox("tick", []string{""})
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "row", Label: "row", Cells: []core.Widget{box, NewLabel("lbl", "row")}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	if lead := tt.maxCol0Lead(); lead != 0 {
		t.Errorf("flat tree reserved a %dpx column-0 lead it never draws into", lead)
	}
}

// Expanding a row deepens the tree, so column 0 has to widen with it — the
// reservation is a property of the current visible rows, not of the columns.
func TestTree_Col0LeadGrowsWithVisibleDepth(t *testing.T) {
	tt, _, _ := leadTestTree(t)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	expanded := tt.maxCol0Lead()

	for _, n := range tt.VisibleNodes() {
		if n.Label == "parent" && n.Expanded {
			tt.ToggleExpand(n)
		}
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	if collapsed := tt.maxCol0Lead(); collapsed >= expanded {
		t.Errorf("collapsing the only nested row left the lead at %d (was %d when expanded)", collapsed, expanded)
	}
}
