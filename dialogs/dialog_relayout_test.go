package dialogs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
)

// A table in an open dialog whose rows are replaced by as many others builds
// new cells without changing height. The dialog must place them, or the rows
// draw blank. An untouched dialog must not keep marking frames dirty.
func TestOpenDialogPlacesReplacedCells(t *testing.T) {
	src := &inputs.SliceSource[string]{Items: []string{"a", "b", "c"},
		Key: func(s string) inputs.RowKey { return inputs.RowKey(s) },
		Row: func(s string) inputs.Row { return inputs.Row{Key: inputs.RowKey(s), Label: s} }}
	tree := inputs.NewTree("rows")
	tree.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
	cells := map[string]core.Widget{}
	tree.CellFor = func(n *inputs.TreeNode, _ int) core.Widget {
		cells[n.Label] = inputs.NewLabel("cell-"+n.Label, n.Label)
		return cells[n.Label]
	}
	tree.SetSource(src)
	fresh := src.Items
	for _, scrollable := range []bool{true, false} {
		src.Items = fresh
		src.Reload()
		d := dialogs.NewDialog("d")
		d.Title = "Rows"
		d.Scrollable = scrollable
		d.SetLayout(layout.NewVerticalLayout(0))
		d.AddChild(tree)
		d.Show(800, 600)
		d.Update()
		before := d.Bounds()

		src.Items = []string{"x", "y", "z"}
		clear(cells)
		src.Reload()
		d.Update()
		for _, n := range tree.VisibleNodes() {
			if cell := cells[n.Label]; cell == nil || cell.Base().Bounds().IsEmpty() {
				t.Errorf("scrollable %v: the cell of %q has no place", scrollable, n.Label)
			}
		}
		if d.Bounds() != before {
			t.Errorf("scrollable %v: the dialog moved from %v to %v with nothing resized", scrollable, before, d.Bounds())
		}

		for i := 0; i < 3; i++ {
			d.Update()
		}
		gen := core.FrameGeneration()
		d.Update()
		if core.FrameGeneration() != gen {
			t.Errorf("scrollable %v: an untouched dialog marks a frame dirty on every update", scrollable)
		}
		d.Close()
		d.RemoveChild(tree)
	}
}
