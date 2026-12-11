package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestTreeCol0Spacing pins the column-0 leading rhythm: every gap
// (edge→checkbox, checkbox→caret, caret→content) equals cellPad, and leaf
// rows reserve the caret slot so they share one content X with caret
// rows. Regression guard for the bloated caret→text gap and for the
// caret-draw / caret-hit-test position desync.
func TestTreeCol0Spacing(t *testing.T) {
	const pad = 16

	build := func() (*Tree, *TreeNode, *TreeNode) {
		tt := NewTree("t")
		tt.CellPad = pad // exercise a fixed cell inset independent of the theme
		tt.SetColumns([]TreeColumn{{Title: "Name"}})
		tt.HideRoot = true
		tt.Indent = 5 // 20dp per-depth step
		ttKids := map[RowKey][]Row{"Parent": []Row{
			{Key: "Child", Label: "Child"},
		}}
		ttSrc := &SliceSource[Row]{Items: []Row{
			{Key: "Leaf", Label: "Leaf"},
			{Key: "Parent", Label: "Parent", HasKids: true},
		}, Key: func(r Row) RowKey {
			return r.Key
		}, Row: func(r Row) Row {
			return r
		}, Kids: func(r Row) []Row {
			return ttKids[r.Key]
		}}
		tt.SetSource(ttSrc)
		expandKey(t, tt, "Parent")
		return tt, selNode(t, tt, "Leaf"), selNode(t, tt, "Parent")
	}

	t.Run("caret tree, no checkbox", func(t *testing.T) {
		tt, leaf, parent := build()
		tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

		caretX := tt.caretXOf(parent)
		slot := tt.caretSlotW()
		if got := caretX - tt.Bounds().X; got != pad {
			t.Errorf("edge→caret = %d, want cellPad %d", got, pad)
		}
		leafX := tt.cellFor(leaf, 0).Bounds().X
		parentX := tt.cellFor(parent, 0).Bounds().X
		if leafX != parentX {
			t.Errorf("leaf content X %d != caret-row content X %d (not aligned)", leafX, parentX)
		}
		if got := parentX - (caretX + slot); got != pad {
			t.Errorf("caret→content = %d, want cellPad %d", got, pad)
		}
	})

	t.Run("checkbox + caret tree", func(t *testing.T) {
		tt, _, parent := build()
		tt.Selection = SelectionMulti
		tt.SelectionStyle = SelectionCheckbox
		tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

		cb := tt.selectionCheckboxFor(parent)
		caretX := tt.caretXOf(parent)
		if got := cb.Bounds().X - tt.Bounds().X; got != pad {
			t.Errorf("edge→checkbox = %d, want cellPad %d", got, pad)
		}
		if got := caretX - (cb.Bounds().X + cb.Bounds().W); got != pad {
			t.Errorf("checkbox→caret = %d, want cellPad %d", got, pad)
		}
		if got := tt.cellFor(parent, 0).Bounds().X - (caretX + tt.caretSlotW()); got != pad {
			t.Errorf("caret→content = %d, want cellPad %d", got, pad)
		}
	})
}
