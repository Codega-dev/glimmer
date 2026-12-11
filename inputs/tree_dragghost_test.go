package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// ghostTree builds a laid-out two-column tree whose rows carry a label cell and
// a badge chip — the shape the configure-data wizard drags between panes.
func ghostTree(labels ...string) *Tree {
	tt := NewTree("ghost-tree")
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.RowReorder = RowReorderFlat
	tt.RowDragAlways = true
	tt.SetColumns([]TreeColumn{{Title: "Field"}, {Title: "Type", Sizing: ColumnContent, Align: ColumnAlignRight}})
	items := make([]Row, 0, len(labels))
	for _, l := range labels {
		chip := NewChip("chip-"+l, "text")
		chip.ChipSize = ChipSizeSmall
		items = append(items, Row{Key: RowKey(l), Label: l, Cells: []core.Widget{NewLabel("lbl-"+l, l), chip}})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 17, Y: 23, W: 300, H: 600})
	return tt
}

// TestRowDragGhost_IsTheRow: the ghost a row drag carries must be a copy of the
// row — same width, same height — not a label-sized pill. A pill loses the
// cells (the type badge, the grip) that are most of what the user grabbed, and
// nothing in a widget's Draw shows the ghost, so this is the only thing
// standing between it and silent drift.
func TestRowDragGhost_IsTheRow(t *testing.T) {
	tt := ghostTree("alpha", "beta", "gamma")
	row := tt.VisibleNodes()[1]

	ghost := tt.RowDragGhost([]*TreeNode{row})
	if ghost == nil {
		t.Fatal("row drag produced no ghost")
	}
	b := ghost.Bounds()
	if got, want := b.Dx(), tt.Bounds().W; got != want {
		t.Errorf("ghost width = %d, want the row's width %d", got, want)
	}
	if got, want := b.Dy(), tt.rowHOf(1); got != want {
		t.Errorf("ghost height = %d, want the row's height %d", got, want)
	}
}

// TestRowDragGhost_RestoresCellBounds: building the ghost shifts each cell
// widget into ghost space to draw it. Every cell must land back where the live
// row put it, or the row the user is dragging FROM visibly collapses to the
// top-left corner for the rest of the frame.
func TestRowDragGhost_RestoresCellBounds(t *testing.T) {
	tt := ghostTree("alpha", "beta")
	row := tt.VisibleNodes()[0]

	before := make([]render.Rect, len(tt.columns))
	for col := range tt.columns {
		before[col] = tt.cellFor(row, col).Bounds()
	}

	tt.RowDragGhost([]*TreeNode{row})

	for col := range tt.columns {
		if got := tt.cellFor(row, col).Bounds(); got != before[col] {
			t.Errorf("column %d cell bounds after building the ghost = %v, want %v (unmoved)", col, got, before[col])
		}
	}
}

// TestRowDragGhost_FallsBackWhenRowNotVisible: a node with no on-screen row has
// no geometry to copy, so the ghost falls back to the label pill rather than
// returning nothing — a drag with no ghost reads as "nothing is happening".
func TestRowDragGhost_FallsBackWhenRowNotVisible(t *testing.T) {
	tt := ghostTree("alpha")
	orphan := &TreeNode{Label: "not-in-this-tree"}

	ghost := tt.RowDragGhost([]*TreeNode{orphan})
	if ghost == nil {
		t.Fatal("off-screen row produced no ghost at all")
	}
	if got := ghost.Bounds().Dx(); got >= tt.Bounds().W {
		t.Errorf("fallback ghost width = %d, want a label-sized pill narrower than the row (%d)", got, tt.Bounds().W)
	}
}
