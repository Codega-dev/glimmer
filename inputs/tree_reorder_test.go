package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestTree_MoveColumn(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}, {Title: "C"}})
	tt.SortColumn = 2
	tt.SortDir = SortAsc
	ttKids := map[RowKey][]Row{"a1": []Row{Row{Key: "a2", Label: "a2", Texts: []string{"", "b2", "c2"}}}}
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a0", Label: "a0", Texts: []string{"", "b0", "c0"}}, Row{Key: "a1", HasKids: true, Label: "a1", Texts: []string{"", "b1", "c1"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "b"})

	tt.moveColumn(0, 2)

	if got := []string{tt.Columns()[0].Title, tt.Columns()[1].Title, tt.Columns()[2].Title}; got[0] != "B" || got[1] != "C" || got[2] != "A" {
		t.Fatalf("columns after move: got %v, want [B C A]", got)
	}
	// Resolve live rows by key (source mode has no Root graph); expand a1
	// first so its child materialises.
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "a1" && !n.Expanded {
			tt.ToggleExpand(n)
			break
		}
	}
	var a0, a2 *TreeNode
	for _, n := range tt.VisibleNodes() {
		switch tt.RowKeyOf(n) {
		case "a0":
			a0 = n
		case "a2":
			a2 = n
		}
	}
	if a0 == nil || a2 == nil {
		t.Fatalf("live rows missing: a0=%v a2=%v", a0 != nil, a2 != nil)
	}
	if cellTextFor(a0, 0) != "b0" || cellTextFor(a0, 1) != "c0" || cellTextFor(a0, 2) != "a0" {
		t.Errorf("row cells after move: got %q/%q/%q, want b0/c0/a0",
			cellTextFor(a0, 0), cellTextFor(a0, 1), cellTextFor(a0, 2))
	}
	if cellTextFor(a2, 0) != "b2" || cellTextFor(a2, 2) != "a2" {
		t.Errorf("nested row not reordered: col0=%q col2=%q", cellTextFor(a2, 0), cellTextFor(a2, 2))
	}
	if tt.SortColumn != 1 {
		t.Errorf("SortColumn: col 2 should move to index 1, got %d", tt.SortColumn)
	}
	if _, ok := tt.filters[0]; !ok {
		t.Errorf("filter on column 1 should move to column 0; filters=%v", tt.filters)
	}
}

func TestTree_ReorderDrag(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 100}, {Title: "B", Sizing: ColumnFixed, Width: 100}, {Title: "C"}})
	tt.ReorderableColumns = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "b", "c"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 200})

	headerY := tt.Bounds().Y + tt.headerH()/2
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 50, Y: headerY}})
	tt.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 250, Y: headerY}})
	tt.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 250, Y: headerY}})

	if tt.Columns()[0].Title != "B" || tt.Columns()[2].Title != "A" {
		t.Errorf("columns after drag: got %v, want first=B last=A",
			[]string{tt.Columns()[0].Title, tt.Columns()[1].Title, tt.Columns()[2].Title})
	}
}

func TestTree_ReorderClickStillSorts(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 100}, {Title: "B", Sizing: ColumnFixed, Width: 100}, {Title: "C"}})
	tt.ReorderableColumns = true
	tt.ShowSort = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 200})

	headerY := tt.Bounds().Y + tt.headerH()/2
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 150, Y: headerY}})
	tt.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 150, Y: headerY}})

	if tt.SortColumn != 1 {
		t.Errorf("a click without drag should sort column 1; SortColumn=%d", tt.SortColumn)
	}
	if tt.Columns()[1].Title != "B" {
		t.Errorf("columns must not move on a plain click")
	}
}
