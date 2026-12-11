package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestTree_AddColumn_AppendsAndInvalidatesCells(t *testing.T) {
	tt := flatTree(2)
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 60}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	if len(tt.cells) == 0 {
		t.Fatalf("expected cells cache to be populated after Layout; got 0")
	}
	cachedBefore := len(tt.cells)

	tt.AddColumn(TreeColumn{Title: "B", Sizing: ColumnFixed, Width: 40})

	if len(tt.Columns()) != 2 || tt.Columns()[1].Title != "B" {
		t.Errorf("AddColumn: Columns = %v, want [A, B]", tt.Columns())
	}
	if len(tt.cells) != 0 {
		t.Errorf("AddColumn did not drop cell cache: had %d entries before, %d after",
			cachedBefore, len(tt.cells))
	}
}

func TestTree_InsertColumn_AtVariousPositions(t *testing.T) {
	tests := []struct {
		name      string
		insertAt  int
		wantOrder []string
	}{
		{"front", 0, []string{"X", "A", "B"}},
		{"middle", 1, []string{"A", "X", "B"}},
		{"beyond_end_clamps", 99, []string{"A", "B", "X"}},
		{"negative_clamps_to_front", -1, []string{"X", "A", "B"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tt := flatTree(1)
			tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 40}, {Title: "B", Sizing: ColumnFixed, Width: 40}})
			tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

			tt.InsertColumn(tc.insertAt, TreeColumn{Title: "X", Sizing: ColumnFixed, Width: 40})

			got := titlesOf(tt.Columns())
			if !equalStrings(got, tc.wantOrder) {
				t.Errorf("InsertColumn(%d): order = %v, want %v", tc.insertAt, got, tc.wantOrder)
			}
			if len(tt.cells) != 0 {
				t.Errorf("InsertColumn did not drop cell cache: %d entries left", len(tt.cells))
			}
		})
	}
}

func TestTree_RemoveColumn_DropsTargetOrNoOp(t *testing.T) {
	tt := flatTree(1)
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 40},
		{Title: "B", Sizing: ColumnFixed, Width: 40},
		{Title: "C", Sizing: ColumnFixed, Width: 40},
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	tt.RemoveColumn(1)
	if got := titlesOf(tt.Columns()); !equalStrings(got, []string{"A", "C"}) {
		t.Errorf("RemoveColumn(1): order = %v, want [A, C]", got)
	}
	if len(tt.cells) != 0 {
		t.Errorf("RemoveColumn did not drop cell cache: %d entries left", len(tt.cells))
	}

	tt.RemoveColumn(99)
	tt.RemoveColumn(-1)
	if got := titlesOf(tt.Columns()); !equalStrings(got, []string{"A", "C"}) {
		t.Errorf("out-of-range RemoveColumn mutated Columns: %v", got)
	}
}

func TestTree_AddColumn_HitTestFiresDesignerHook(t *testing.T) {
	tt := NewTree("hits")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 40}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "row", Label: "row"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	fired := 0
	tt.SubscribeAddColumn(func() { fired++ })

	rect := tt.addColumnRect()
	if rect.IsEmpty() {
		t.Fatalf("addColumnRect is empty after OnAddColumn was set; expected a non-empty slot")
	}

	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2},
	})
	if fired != 1 {
		t.Errorf("OnAddColumn fired %d times after click in slot, want 1", fired)
	}

	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: rect.X - 5, Y: rect.Y + rect.H/2},
	})
	if fired != 1 {
		t.Errorf("OnAddColumn fired %d times after click outside slot, want 1", fired)
	}
}

// The designer "+ Add column" slot comes out of the width before the columns
// see it, for the header and the body alike: the last body column stops where
// its header does, and the strip under the slot belongs to no column (the
// row's own fill runs under it).
func TestTree_LastBodyColumn_StopsAtAddColumnSlot(t *testing.T) {
	tt := NewTree("fill")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 120}, {Title: "B"}})
	tt.SuppressHierarchy = true
	tt.SubscribeAddColumn(func() {})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "row", Label: "row"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})

	last := len(tt.Columns()) - 1
	add := tt.addColumnRect()
	if add.IsEmpty() {
		t.Fatalf("addColumnRect empty — OnAddColumn was set, expected the reserved slot")
	}

	hx, hw := tt.headerColBounds(last)
	if got, want := hx+hw, tt.Bounds().Right()-add.W; got != want {
		t.Errorf("last header column right edge = %d, want %d (grid edge minus add slot)", got, want)
	}

	if got, want := tt.columnRectInRow(last, 0).Right(), hx+hw; got != want {
		t.Errorf("last body column right edge = %d, want %d (its header's right edge)", got, want)
	}

	probe := render.Point{X: tt.Bounds().Right() - add.W/2, Y: tt.bodyTop() + tt.rowHOf(0)/2}
	if row, col := tt.rowColAt(probe); row != 0 || col != -1 {
		t.Errorf("rowColAt under the add slot = (%d, %d), want (0, -1): a row, no column", row, col)
	}
}

func TestTree_AddAndDeleteSlotsAlign(t *testing.T) {
	tt := NewTree("align")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 120}, {Title: "B"}})
	tt.SuppressHierarchy = true
	tt.SubscribeAddColumn(func() {})
	tt.Deletable = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "row", Label: "row"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})

	last := len(tt.Columns()) - 1
	hx, hw := tt.headerColBounds(last)
	headerRight := hx + hw
	bodyRight := tt.columnRectInRow(last, 0).Right()
	if headerRight != bodyRight {
		t.Errorf("header last-col right (%d) != body last-col right (%d) — add/delete slots must align",
			headerRight, bodyRight)
	}
	if want := tt.Bounds().Right() - tt.trailingSlotW(); bodyRight != want {
		t.Errorf("last column right = %d, want %d (grid edge minus the shared affordance slot)", bodyRight, want)
	}

	tt.SetHot(tt.VisibleNodes()[0])
	add, del := tt.addColumnRect(), tt.rowDeleteRect(0)
	if add.X != del.X || add.W != del.W {
		t.Errorf("add slot {X:%d W:%d} and delete slot {X:%d W:%d} must share one X span",
			add.X, add.W, del.X, del.W)
	}
}

func titlesOf(cs []TreeColumn) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Title
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
