package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_SourceReloadPrunesOrphanCells guards the inspector click-routing
// bug: cells are cached by node pointer and Children() exposes the whole
// cache to the dispatcher's hit-test. A source Reload that swaps the visible
// rows (e.g. selecting a different widget, so the inspector's Fields tree
// shows a different field set) used to leave the previous rows' cell widgets
// in the cache. Those orphans kept their stale bounds — overlapping the new
// cells at the same row Y — so a click resolved to a ghost widget from the
// prior selection at random (Go map iteration order), and e.g. clicking a
// checkbox opened a leftover combobox's dropdown.
func TestTree_SourceReloadPrunesOrphanCells(t *testing.T) {
	cols := []TreeColumn{{Title: "Field", Sizing: ColumnFixed, Width: 90}, {Title: "Value", Sizing: ColumnFixed, Width: 130}}
	tt, src := makeTreeSource([]string{"a", "b", "c"}, cols)
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		return NewLabel(n.Label+"_cell", n.Label)
	}
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 240, H: 300})
	tt.Layout(tt.Bounds()) // builds + positions cells for a, b, c

	// Swap the row set wholesale and re-page, as an inspector selection change does.
	src.Items = []string{"x", "y", "z"}
	src.Reload()
	tt.Layout(tt.Bounds()) // builds cells for x, y, z

	live := map[*TreeNode]bool{}
	for _, n := range tt.VisibleNodes() {
		live[n] = true
	}
	if tt.draftNode != nil {
		live[tt.draftNode] = true
	}
	for k, w := range tt.cells {
		if !live[k.node] {
			t.Fatalf("orphaned cell left in cache after reload: node=%q col=%d widget=%v — Children() would expose its stale bounds to hit-test",
				k.node.Label, k.col, w.ID())
		}
	}

	// Children() must not surface any widget belonging to a departed row.
	for _, w := range tt.Children() {
		if id := w.ID(); id == "a_cell" || id == "b_cell" || id == "c_cell" {
			t.Fatalf("Children() still exposes orphaned cell %q to the dispatcher", id)
		}
	}
}
