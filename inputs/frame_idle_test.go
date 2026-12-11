package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// countingCell is a cell widget that counts how often the Tree measures it.
type countingCell struct {
	*Label
	measures *int
}

func (c *countingCell) Measure(cs render.Constraints) render.Size {
	*c.measures++
	return c.Label.Measure(cs)
}

// A steady-state Tree.Layout measures each cell at most about once. Laying a
// row's cells out used to re-derive every column width and the row's height
// per cell — each of those measured cells again — so a hosted table that is
// relaid out every frame cost O(rows·cols²) widget measures per frame (40 ms a
// frame on the Tickets page). Row heights now come from the rowYs cache and
// the per-column floors are cached with the content widths.
func TestTreeLayout_MeasuresEachCellAboutOncePerPass(t *testing.T) {
	const rows, cols = 40, 6
	measures := 0
	var columns []TreeColumn
	for i := 0; i < cols; i++ {
		columns = append(columns, TreeColumn{Title: "Column"})
	}
	tt := NewTree("t")
	tt.SetColumns(columns)
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		return &countingCell{Label: NewLabel("c", n.Label), measures: &measures}
	}
	root := &TreeNode{Expanded: true}
	for i := 0; i < rows; i++ {
		root.Children = append(root.Children, &TreeNode{Label: "row label"})
	}
	tt.SetRoot(root)
	tt.Refresh()
	r := render.Rect{W: 1200, H: 2400}
	tt.Layout(r)
	tt.Layout(r)

	measures = 0
	tt.Layout(r)
	if limit := rows*cols + cols; measures > limit {
		t.Errorf("a steady-state Layout measured cells %d times, want at most %d (%d cells)", measures, limit, rows*cols)
	}
}

// A hidden indeterminate spinner must not keep the window drawing: the Chat
// composer builds one hidden, and its per-frame tick invalidated every frame.
func TestProgressBar_HiddenSpinnerDoesNotInvalidate(t *testing.T) {
	p := NewCircularProgress("spin")
	p.Indeterminate = true
	p.Layout(render.Rect{W: 20, H: 20})
	gen := core.FrameGeneration()
	p.Update()
	if core.FrameGeneration() == gen {
		t.Error("a shown indeterminate spinner did not animate")
	}
	p.SetVisible(false)
	gen = core.FrameGeneration()
	p.Update()
	if core.FrameGeneration() != gen {
		t.Error("a hidden spinner invalidated the frame")
	}
}
