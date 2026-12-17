package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// gridEditTree3 builds a 3-column flat Tree in grid-edit mode with the
// given rows, laid out so CellAt/CellRect resolve against real geometry.
func gridEditTree3(rows [][3]string) *Tree {
	tt := NewTree("ge3")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Age", Sizing: ColumnFixed, Width: 120},
		{Title: "City", Sizing: ColumnFixed, Width: 120},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.GridEdit = true
	root := &TreeNode{Expanded: true}
	for _, r := range rows {
		root.Children = append(root.Children, &TreeNode{
			Label: r[0],
			Texts: []string{"", r[1], r[2]},
		})
	}
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 240})
	return tt
}

// cellCentre is the point a cell's own rect hit-tests back to itself.
func cellCentre(r render.Rect) render.Point {
	return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestTreeCellAt_HeaderBodyOutside(t *testing.T) {
	tt := gridEditTree3([][3]string{{"a", "1", "x"}, {"b", "2", "y"}})

	if r, c := tt.CellAt(cellCentre(tt.CellRect(1, 2))); r != 1 || c != 2 {
		t.Errorf("body cell (1,2): got (%d,%d), want (1,2)", r, c)
	}
	hx, hw := tt.headerColBounds(1)
	hp := render.Point{X: hx + hw/2, Y: tt.headerTop() + tt.headerH()/2}
	if r, c := tt.CellAt(hp); r != -1 || c != 1 {
		t.Errorf("header column 1: got (%d,%d), want (-1,1)", r, c)
	}
	b := tt.Bounds()
	out := render.Point{X: b.X + b.W + 5, Y: b.Y + 5}
	if r, c := tt.CellAt(out); r != -1 || c != -1 {
		t.Errorf("outside bounds: got (%d,%d), want (-1,-1)", r, c)
	}
}

func TestTreeCellCursor_FollowsSetCellCursor(t *testing.T) {
	tt := gridEditTree3([][3]string{{"a", "1", "x"}, {"b", "2", "y"}})
	if r, c := tt.CellCursor(); r != -1 || c != -1 {
		t.Fatalf("before SetCellCursor: (%d,%d), want (-1,-1)", r, c)
	}
	tt.SetCellCursor(1, 0)
	if r, c := tt.CellCursor(); r != 1 || c != 0 {
		t.Fatalf("after SetCellCursor(1,0): (%d,%d), want (1,0)", r, c)
	}
}

func TestTreeCellRect_CentreHitsSameCell(t *testing.T) {
	tt := gridEditTree3([][3]string{{"a", "1", "x"}, {"b", "2", "y"}})
	for col := 0; col < len(tt.columns); col++ {
		if r, c := tt.CellAt(cellCentre(tt.CellRect(-1, col))); r != -1 || c != col {
			t.Errorf("header cell (-1,%d): CellAt of its centre = (%d,%d), want (-1,%d)", col, r, c, col)
		}
	}
	for row := 0; row < len(tt.visible); row++ {
		for col := 0; col < len(tt.columns); col++ {
			if r, c := tt.CellAt(cellCentre(tt.CellRect(row, col))); r != row || c != col {
				t.Errorf("body cell (%d,%d): CellAt of its centre = (%d,%d)", row, col, r, c)
			}
		}
	}
	if got := tt.CellRect(5, 0); got != (render.Rect{}) {
		t.Errorf("CellRect(5,0) = %+v, want zero rect", got)
	}
	if got := tt.CellRect(0, 9); got != (render.Rect{}) {
		t.Errorf("CellRect(0,9) = %+v, want zero rect", got)
	}
}
