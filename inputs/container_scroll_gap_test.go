package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newGapSurface is a backdrop-filled surface sized to the widget under test,
// so every pixel the scrollbar does not paint reads as the backdrop.
func newGapSurface(w, h int) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(s.Bounds(), shapeBackdrop)
	return s
}

// assertGapClear walks the clear strip between the content edge and the
// painted bar: every pixel must be backdrop (the bar sits gap pixels clear,
// and the transparent track paints nothing there), which also keeps the thumb
// out of the gap once the thumb leaves a mark on the backdrop.
func assertGapClear(t *testing.T, img *image.RGBA, strip image.Rectangle, thumb render.Rect) {
	t.Helper()
	tp := img.RGBAAt(thumb.X+thumb.W/2, thumb.Y+thumb.H/2)
	if tp == shapeBackdrop {
		t.Fatalf("thumb left no mark on the backdrop; the gap assertion proves nothing")
	}
	for y := strip.Min.Y; y < strip.Max.Y; y++ {
		for x := strip.Min.X; x < strip.Max.X; x++ {
			if got := img.RGBAAt(x, y); got != shapeBackdrop {
				t.Fatalf("gap pixel (%d,%d) = %v, want the backdrop — the bar must sit clear of the content", x, y, got)
			}
		}
	}
}

// TestContainerScrollbarGap pins the vertical contract: the content stops at
// the viewport edge, the clear gap runs from there to the painted bar (which
// keeps the last barW columns it always had), and a press anywhere in the
// gutter — the clear gap included — grabs the thumb.
func TestContainerScrollbarGap(t *testing.T) {
	shapeTheme(t, render.Sharp)
	c := NewContainer("c")
	c.variant = theme.ContainerPlain // chrome-free: isolate the gap from variant paint
	c.OverflowY = OverflowScroll
	body := newScrollBody("body", 400)
	c.AddChild(body)
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	s := &c.scroll
	gap := theme.Active().Tokens.Space(theme.GapUnitTight)
	if got, want := s.gap, gap; got != want {
		t.Fatalf("scroll gap = %d, want %d", got, want)
	}
	if body.Bounds().Right() != s.viewport.Right() {
		t.Errorf("content right edge %d, want the viewport edge %d", body.Bounds().Right(), s.viewport.Right())
	}
	strip := image.Rect(s.viewport.Right(), s.viewport.Y, s.viewport.Right()+gap, s.viewport.Bottom())
	thumb := s.vThumbRect()
	if thumb.X != strip.Max.X+1 {
		t.Errorf("thumb X = %d, want one pixel inside the bar at %d", thumb.X, strip.Max.X)
	}

	surf := newGapSurface(400, 200)
	c.Draw(surf)
	assertGapClear(t, surf.Image(), strip, thumb)

	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: strip.Min.X + 1, Y: 5}})
	if !c.scroll.Dragging() {
		t.Fatal("press in the clear gap should start a thumb drag")
	}
}

// TestContainerHorizontalScrollbarGap is the same contract on the x axis: the
// content stops at the viewport's bottom edge, the bar paints gap rows below
// it, and the gap is grabbable.
func TestContainerHorizontalScrollbarGap(t *testing.T) {
	shapeTheme(t, render.Sharp)
	c := NewContainer("c")
	c.variant = theme.ContainerPlain
	c.OverflowX = OverflowScroll
	body := newFixedBox("body", 900, 20)
	c.AddChild(body)
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	s := &c.scroll
	gap := theme.Active().Tokens.Space(theme.GapUnitTight)
	if body.Bounds().Bottom() != s.viewport.Bottom() {
		t.Errorf("content bottom edge %d, want the viewport edge %d", body.Bounds().Bottom(), s.viewport.Bottom())
	}
	strip := image.Rect(s.viewport.X, s.viewport.Bottom(), s.viewport.Right(), s.viewport.Bottom()+gap)
	thumb := s.hThumbRect()
	if thumb.Y != strip.Max.Y+1 {
		t.Errorf("thumb Y = %d, want one pixel inside the bar at %d", thumb.Y, strip.Max.Y)
	}

	surf := newGapSurface(400, 200)
	c.Draw(surf)
	assertGapClear(t, surf.Image(), strip, thumb)

	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: strip.Min.Y + 1}})
	if !c.scroll.Dragging() {
		t.Fatal("press in the clear gap should start a thumb drag")
	}
}

// TestTreeScrollbarGap pins the Tree side of the contract: the gutter the
// columns give up is the bar plus its tight gap, and the columns stop exactly
// at the gutter — no column's text can reach the bar.
func TestTreeScrollbarGap(t *testing.T) {
	scrollTheme(t)
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if !tt.showVBar {
		t.Fatal("vertical scrollbar not shown for 50 rows in a 200px viewport")
	}
	tok := theme.Active().Tokens
	bar := tt.scrollBarW()
	gap := tok.Space(theme.GapUnitTight)
	if got, want := tt.gutterW(), bar+gap; got != want {
		t.Fatalf("gutterW = %d, want %d (bar %d plus its %dpx gap)", got, want, bar, gap)
	}
	if got, want := sumInts(tt.ColumnWidths())+tt.trailingReserveW(), tt.Bounds().W-tt.gutterW(); got != want {
		t.Errorf("sum(ColumnWidths)+reserve = %d, want %d (granted width less the %dpx gutter)", got, want, tt.gutterW())
	}
}
