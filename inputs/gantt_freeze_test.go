package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

func opaqueRedForFreezeTest() color.RGBA { return color.RGBA{R: 0xff, A: 0xff} }

func newGanttTestBounds() render.Rect { return render.Rect{X: 0, Y: 0, W: 900, H: 400} }

func frozenGanttTree(t *testing.T) *Tree {
	t.Helper()
	tt := NewTree("frozen")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 120},
		{Title: "B", Sizing: ColumnFixed, Width: 120},
		{Title: "C", Sizing: ColumnFixed, Width: 400},
	})
	src := &SliceSource[Row]{Items: []Row{{Key: "r0", Label: "r0"}, {Key: "r1", Label: "r1"}},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r }}
	tt.SetSource(src)
	// These tests drive ScrollX by hand: pin X Visible, as an owner that
	// scrolls the Tree itself must.
	tt.OverflowX = OverflowVisible
	tt.Layout(newGanttTestBounds())
	return tt
}

func TestTree_FrozenColsDefaultZeroKeepsLegacyGeometry(t *testing.T) {
	tt := frozenGanttTree(t)
	if got := tt.frozenCount(); got != 0 {
		t.Fatalf("frozenCount = %d, want 0 by default", got)
	}
	if got, want := tt.columnLeft(0), tt.Bounds().X; got != want {
		t.Errorf("columnLeft(0) = %d, want bounds %d", got, want)
	}
}

func TestTree_FrozenColsPinWhileScrollableShifts(t *testing.T) {
	tt := frozenGanttTree(t)
	tt.SetFrozenCols(2)
	tt.ScrollX = 150
	tt.Layout(newGanttTestBounds())
	bx := tt.Bounds().X
	if got := tt.columnLeft(0); got != bx {
		t.Errorf("frozen col 0 X = %d, want pinned %d", got, bx)
	}
	if got := tt.columnLeft(1); got != bx+120 {
		t.Errorf("frozen col 1 X = %d, want %d", got, bx+120)
	}
	// Scrollable block starts at the frozen block's right edge minus ScrollX.
	if got, want := tt.columnLeft(2), bx+240-150; got != want {
		t.Errorf("scrollable col 2 X = %d, want %d", got, want)
	}
}

func TestTree_FrozenColsHitTestRoundTrip(t *testing.T) {
	tt := frozenGanttTree(t)
	tt.SetFrozenCols(1)
	rowY := tt.bodyTop() + 4
	for _, scroll := range []int{0, 60, 200} {
		tt.ScrollX = scroll
		tt.Layout(newGanttTestBounds())
		// Frozen col 0 always answers at its pinned span.
		if row, got := tt.rowColAt(render.Point{X: 60, Y: rowY}); row != 0 || got != 0 {
			t.Errorf("scroll %d frozen col: hit (%d, %d), want (0, 0)", scroll, row, got)
		}
		// Every VISIBLE span of a scrollable column round-trips. Spans
		// sliding under the frozen block belong to the frozen column
		// (it paints on top), so probe past the frozen edge.
		widths := tt.ColumnWidths()
		edge := tt.frozenEdge(widths)
		for col := 1; col < 3; col++ {
			x := tt.columnLeftW(widths, col)
			probe := x + 10
			if probe < edge+5 {
				probe = edge + 5
			}
			if probe >= x+widths[col] || probe >= tt.Bounds().X+tt.Bounds().W {
				continue // fully scrolled out — nothing visible to hit
			}
			if row, got := tt.rowColAt(render.Point{X: probe, Y: rowY}); row != 0 || got != col {
				t.Errorf("scroll %d col %d (x %d): hit (%d, %d), want (0, %d)", scroll, col, probe, row, got, col)
			}
		}
	}
}

func TestTree_FrozenCellTargetClipsUnderlap(t *testing.T) {
	tt := frozenGanttTree(t)
	tt.SetFrozenCols(1)
	tt.ScrollX = 200
	tt.Layout(newGanttTestBounds())
	widths := tt.ColumnWidths()
	s := canvas.NewCPUSurface(900, 400)
	// Column 2 ([40, 440)) slides mostly under the frozen [0, 120)
	// block: painting through its target must not touch frozen pixels.
	target, ok := tt.frozenCellTarget(s, widths, 2, 0)
	if !ok {
		t.Fatal("col 2 keeps a visible span past the frozen edge, want ok=true")
	}
	cr := tt.columnRectInRow(2, 0)
	target.FillRect(image.Rect(cr.X, cr.Y, cr.X+cr.W, cr.Y+cr.H), opaqueRedForFreezeTest())
	img := s.Image()
	for x := 0; x < 120; x++ {
		if _, _, _, a := img.At(x, cr.Y+2).RGBA(); a != 0 {
			t.Fatalf("paint through scrollable target touched frozen x=%d", x)
		}
	}
	if _, _, _, a := img.At(200, cr.Y+2).RGBA(); a == 0 {
		t.Error("visible span past the frozen edge painted nothing")
	}
	// Column 1 ([-80, 40)) hides fully behind the block: ok=false.
	if _, ok := tt.frozenCellTarget(s, widths, 1, 0); ok {
		t.Error("fully-hidden column should report ok=false")
	}
	// Far scroll: every scrollable column hides: ok=false.
	tt.ScrollX = 2000
	tt.Layout(newGanttTestBounds())
	widths = tt.ColumnWidths()
	if _, ok := tt.frozenCellTarget(s, widths, 2, 0); ok {
		t.Error("fully-hidden column should report ok=false")
	}
	// Frozen columns always draw direct.
	if _, ok := tt.frozenCellTarget(s, widths, 0, 0); !ok {
		t.Error("frozen column should always draw direct")
	}
}

func TestTree_FrozenColsClamp(t *testing.T) {
	tt := frozenGanttTree(t)
	tt.SetFrozenCols(99)
	if got := tt.frozenCount(); got != 3 {
		t.Errorf("frozenCount over range = %d, want 3", got)
	}
	tt.SetFrozenCols(-4)
	if got := tt.frozenCount(); got != 0 {
		t.Errorf("frozenCount negative = %d, want 0", got)
	}
}
