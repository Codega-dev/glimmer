package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Children's cached cell order must follow every change to the rows: a
// removed row's cells leave the list, an appended row's cells join it, in
// row order — the cache is an optimisation, never a stale view.
func TestTreeChildrenCacheFollowsRowChanges(t *testing.T) {
	src := &SliceSource[Row]{
		Items: []Row{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}, {Key: "c", Label: "C"}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	}
	tt := NewTree("cache")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	cellsOf := func() map[core.Widget]bool {
		out := map[core.Widget]bool{}
		for _, w := range tt.Children() {
			out[w] = true
		}
		return out
	}
	cellFor := func(i int) core.Widget {
		w, _ := tt.childCell(tt.visible[i], 0)
		return w
	}
	before := cellsOf()
	b := cellFor(1)
	if b == nil || !before[b] {
		t.Fatal("setup: row b's cell should be a child")
	}

	src.Remove("b")
	tt.Layout(tt.Bounds())
	if cellsOf()[b] {
		t.Fatal("a removed row's cell is still listed by Children — stale cached order")
	}

	src.Append(Row{Key: "d", Label: "D"})
	tt.Layout(tt.Bounds())
	got := tt.Children()
	last := cellFor(len(tt.visible) - 1)
	found := -1
	for i, w := range got {
		if w == last {
			found = i
		}
	}
	if found < 0 {
		t.Fatal("an appended row's cell is missing from Children")
	}
	if first := cellFor(0); found >= 0 && got[0] != first {
		t.Fatalf("cells should stay in row order; first child %v, want row a's cell", got[0].ID())
	}
}

// columnWidths is memoised, so a column mutation must reach it: a divider
// drag changes the resolved widths on the very next read.
func TestTreeColumnWidthsMemoFollowsColumnResize(t *testing.T) {
	tt := NewTree("widths")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	w0 := append([]int(nil), tt.columnWidths()...)
	tt.beginResize(0, 100)
	tt.updateResize(140)
	if w1 := tt.columnWidths(); w1[0] == w0[0] {
		t.Fatalf("column 0 width stayed %d after a resize — stale memo", w1[0])
	}
}
