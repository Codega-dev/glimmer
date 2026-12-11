package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

func bleedSurface(w, h int, keep render.Rect) (canvas.Surface, func() int) {
	s := canvas.NewCPUSurface(w, h)
	inside := image.Rect(keep.X, keep.Y, keep.X+keep.W, keep.Y+keep.H)
	return s, func() int {
		img, n := s.Image(), 0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if image.Pt(x, y).In(inside) {
					continue
				}
				if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
					n++
				}
			}
		}
		return n
	}
}

func scrollXTree(t *testing.T) *Tree {
	t.Helper()
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 200},
		{Title: "B", Sizing: ColumnFixed, Width: 200},
		{Title: "C", Sizing: ColumnFixed, Width: 200},
	})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "row0", Label: "row0"}, Row{Key: "row1", Label: "row1"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	return tt
}

func TestTree_TotalColumnsWidthReportsOverflow(t *testing.T) {
	tt := scrollXTree(t)
	if got, want := tt.TotalColumnsWidth(), 600; got != want {
		t.Fatalf("TotalColumnsWidth = %d, want %d (widths %v)", got, want, tt.columnWidths())
	}
	if tt.TotalColumnsWidth() <= tt.Bounds().W {
		t.Fatal("test setup no longer overflows; ScrollX would have nothing to reveal")
	}
}

func TestTree_ScrollXShiftsColumnGeometry(t *testing.T) {
	tt := scrollXTree(t)
	before := []render.Rect{tt.columnRectInRow(0, 0), tt.columnRectInRow(1, 0), tt.columnRectInRow(1, 1)}

	tt.ScrollX = 150
	after := []render.Rect{tt.columnRectInRow(0, 0), tt.columnRectInRow(1, 0), tt.columnRectInRow(1, 1)}

	for i := range before {
		if got, want := after[i].X, before[i].X-150; got != want {
			t.Errorf("rect %d X = %d, want %d (shifted by ScrollX)", i, got, want)
		}
		if after[i].W != before[i].W {
			t.Errorf("rect %d width changed under scroll: %d -> %d", i, before[i].W, after[i].W)
		}
	}
}

func TestTree_ScrollXHitTestRoundTrip(t *testing.T) {
	tt := scrollXTree(t)
	for _, scroll := range []int{0, 120, 300} {
		tt.ScrollX = scroll
		for col := 0; col < 3; col++ {
			r := tt.columnRectInRow(col, 0)
			mid := render.Point{X: r.X + r.W/2, Y: tt.coreBounds().Y + tt.headerH()/2}
			if mid.X < tt.Bounds().X || mid.X >= tt.Bounds().Right() {
				continue
			}
			if got := tt.headerColAt(mid.X); got != col {
				t.Errorf("ScrollX=%d: headerColAt(%d) = %d, want %d", scroll, mid.X, got, col)
			}
		}
	}
}

func TestTree_ScrollXMovesResizeDividers(t *testing.T) {
	tt := scrollXTree(t)
	for i := range tt.columns {
		tt.columns[i].Resizable = true
	}
	tt.ScrollX = 120

	edge := tt.columnRectInRow(0, 0).Right()
	if got := tt.dividerAt(edge); got != 0 {
		t.Errorf("dividerAt(%d) = %d, want 0 (column 0's scrolled right edge)", edge, got)
	}

	if got := tt.dividerAt(tt.Bounds().X + 200); got == 0 {
		t.Error("divider still registers at the unscrolled position; hot zone did not move")
	}
}

func TestTree_ScrollXKeepsTrailingAffordancesPinned(t *testing.T) {
	tt := scrollXTree(t)
	tt.SubscribeAddColumn(func() {})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	before := tt.addColumnRect()
	if before.IsEmpty() {
		t.Fatal("expected an add-column affordance")
	}
	tt.ScrollX = 150
	if after := tt.addColumnRect(); after.X != before.X {
		t.Errorf("add-column slot moved with scroll: %d -> %d", before.X, after.X)
	}
}

func TestTree_ScrollXDrawsWithoutPaintingOutsideBounds(t *testing.T) {
	tt := scrollXTree(t)
	tt.ShowSort = true
	tt.Layout(render.Rect{X: 40, Y: 20, W: 300, H: 200})
	tt.ScrollX = 250

	surf, bleed := bleedSurface(400, 260, tt.Bounds())
	tt.Draw(surf)
	if n := bleed(); n > 0 {
		t.Errorf("%d pixels painted outside the Tree's bounds while scrolled", n)
	}
}
