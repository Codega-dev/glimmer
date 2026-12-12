package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// solidBox paints its bounds a solid colour — a theme-free content row for
// print tests, so pixel probes read exact colours instead of glyph shapes.
type solidBox struct {
	*core.BaseWidget
	w, h int
	col  color.RGBA
}

func newSolidBox(id string, w, h int, col color.RGBA) *solidBox {
	return &solidBox{BaseWidget: core.NewBaseWidget(id), w: w, h: h, col: col}
}

func (b *solidBox) Measure(c render.Constraints) render.Size {
	// Respect MaxW: the rows are viewport-wide content, not horizontal
	// overflow — claiming more than the viewport would make the derived-Auto
	// x axis reserve a scrollbar gutter it does not need.
	w := b.w
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return render.Size{W: w, H: b.h}
}
func (b *solidBox) Layout(r render.Rect) { b.SetBounds(r) }
func (b *solidBox) Draw(s canvas.Surface) {
	r := b.Bounds()
	s.FillRect(image.Rect(r.X, r.Y, r.Right(), r.Bottom()), b.col)
}

var (
	printRed   = color.RGBA{R: 0xff, A: 0xff}
	printGreen = color.RGBA{R: 0x00, G: 0xff, A: 0xff}
	printBlue  = color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff}
)

// printScroller builds the regression case: a fixed 100x100 viewport with
// OverflowY:Auto holding three 60px rows (180px of content). Plain variant
// keeps padding out of the geometry.
func printScroller(id string) *Container {
	c := NewContainer(id)
	c.variant = theme.ContainerPlain
	c.SetLayout(layout.NewVerticalLayout(0))
	c.SetFixedSize(100, 100)
	c.OverflowY = OverflowAuto
	c.AddChild(newSolidBox(id+"-r1", 100, 60, printRed))
	c.AddChild(newSolidBox(id+"-r2", 100, 60, printGreen))
	c.AddChild(newSolidBox(id+"-r3", 100, 60, printBlue))
	return c
}

func pixelAt(t *testing.T, img *image.RGBA, x, y int) color.RGBA {
	t.Helper()
	if !(image.Point{X: x, Y: y}.In(img.Bounds())) {
		t.Fatalf("probe (%d,%d) outside %v", x, y, img.Bounds())
	}
	return img.RGBAAt(x, y)
}

// TestContainerPrintExpander_MeasuresFullContent is the viewport-absorption
// contract and its print reversal: a fixed-height scrolled container
// reports the viewport on screen and the whole content expanded.
func TestContainerPrintExpander_MeasuresFullContent(t *testing.T) {
	scrollTheme(t)
	c := printScroller("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 100 {
		t.Fatalf("screen Measure.H = %d, want 100 (viewport absorbed)", got)
	}

	c.ScrollTo(0, 40)
	restore := c.ExpandForPrint()

	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 180 {
		t.Errorf("expanded Measure.H = %d, want 180 (full content)", got)
	}
	if x, y := c.ScrollOffset(); x != 0 || y != 0 {
		t.Errorf("expanded offset = (%d,%d), want (0,0)", x, y)
	}

	restore()
	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 100 {
		t.Errorf("restored Measure.H = %d, want 100 (viewport again)", got)
	}
	if _, y := c.ScrollOffset(); y != 40 {
		t.Errorf("restored offset y = %d, want 40", y)
	}
	restore() // idempotent: second call is a no-op, not a state toggle
	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 100 {
		t.Errorf("double-restored Measure.H = %d, want 100", got)
	}
}

// TestContainerPrintExpander_DrawsRowsPastViewport proves the pixels: rows
// below the viewport fold are painted once expanded, and only then.
func TestContainerPrintExpander_DrawsRowsPastViewport(t *testing.T) {
	scrollTheme(t)
	c := printScroller("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	screen := canvas.NewCPUSurface(100, 100)
	c.Draw(screen)
	// Row 2 spans y 60..120 but the viewport clips at 100.
	if got := pixelAt(t, screen.Image(), 50, 90); got != printGreen {
		t.Fatalf("screen pixel (50,90) = %v, want green (clipped row 2)", got)
	}

	restore := c.ExpandForPrint()
	full := c.Measure(render.Constraints{MaxW: 100})
	c.Layout(render.Rect{X: 0, Y: 0, W: full.W, H: full.H})
	expanded := canvas.NewCPUSurface(full.W, full.H)
	c.Draw(expanded)
	// Row 3 (y 120..180) paints only in expanded form.
	if got := pixelAt(t, expanded.Image(), 50, 150); got != printBlue {
		t.Errorf("expanded pixel (50,150) = %v, want blue (row 3)", got)
	}
	// No scrollbar chrome in print form: the right edge is content, not a bar.
	if got := pixelAt(t, expanded.Image(), 98, 150); got != printBlue {
		t.Errorf("expanded pixel (98,150) = %v, want blue (no gutter reserved)", got)
	}
	restore()
}

// TestContainerPrintExpander_ExpandsDerivedAuto: a fixed box left at
// Overflow Default scrolls as a derived Auto on screen, so print expands it
// like an explicit Auto, and restore puts the raw Default fields back.
func TestContainerPrintExpander_ExpandsDerivedAuto(t *testing.T) {
	scrollTheme(t)
	c := NewContainer("derived")
	c.variant = theme.ContainerPlain
	c.SetLayout(layout.NewVerticalLayout(0))
	c.SetFixedSize(100, 100)
	c.AddChild(newSolidBox("r1", 100, 60, printRed))
	c.AddChild(newSolidBox("r2", 100, 60, printGreen))
	c.AddChild(newSolidBox("r3", 100, 60, printBlue))
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	if got := c.EffectiveOverflowY(); got != OverflowAuto {
		t.Fatalf("premise: effective Y = %v, want Auto (fixed height, Default)", got)
	}
	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 100 {
		t.Fatalf("screen Measure.H = %d, want 100 (the fixed height)", got)
	}
	c.ScrollTo(0, 40)

	restore := c.ExpandForPrint()
	if c.OverflowY != OverflowVisible || c.EffectiveOverflowY() != OverflowVisible {
		t.Errorf("expanded OverflowY = %v (effective %v), want Visible", c.OverflowY, c.EffectiveOverflowY())
	}
	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 180 {
		t.Errorf("expanded Measure.H = %d, want 180 (full content)", got)
	}
	if x, y := c.ScrollOffset(); x != 0 || y != 0 {
		t.Errorf("expanded offset = (%d,%d), want (0,0)", x, y)
	}

	restore()
	if c.OverflowX != OverflowDefault || c.OverflowY != OverflowDefault {
		t.Errorf("restored fields = %v/%v, want Default/Default", c.OverflowX, c.OverflowY)
	}
	if got := c.EffectiveOverflowY(); got != OverflowAuto {
		t.Errorf("restored effective Y = %v, want Auto", got)
	}
	if got := c.Measure(render.Constraints{MaxW: 100}).H; got != 100 {
		t.Errorf("restored Measure.H = %d, want 100", got)
	}
	if _, y := c.ScrollOffset(); y != 40 {
		t.Errorf("restored offset y = %d, want 40", y)
	}
}

// TestContainerPrintExpander_NoopWhenVisible: a non-scrolling container has
// nothing to expand; the round-trip must leave it untouched.
func TestContainerPrintExpander_NoopWhenVisible(t *testing.T) {
	scrollTheme(t)
	c := NewContainer("plain")
	c.variant = theme.ContainerPlain
	c.SetLayout(layout.NewVerticalLayout(0))
	c.AddChild(newSolidBox("b", 100, 60, printRed))
	before := c.Measure(render.Constraints{MaxW: 100})
	restore := c.ExpandForPrint()
	if got := c.Measure(render.Constraints{MaxW: 100}); got != before {
		t.Errorf("expanded Measure = %v, want unchanged %v", got, before)
	}
	restore()
	if got := c.Measure(render.Constraints{MaxW: 100}); got != before {
		t.Errorf("restored Measure = %v, want unchanged %v", got, before)
	}
}

// TestPrintRenderPages_ExpandsScrollers is the end-to-end regression for
// silent content loss. A scrolled container NESTED in the page paginates as
// one block: on screen it measures its 100px viewport, so without expansion
// the sheet fits header (50) + viewport (100) + footer (50) on one 200px
// page and 200px of rows are silently dropped. Expanded, the container
// reports its full 300px: the header takes page 1, the container overflows
// alone on page 2 (reported, not clipped), the footer lands on page 3.
func TestPrintRenderPages_ExpandsScrollers(t *testing.T) {
	scrollTheme(t)
	build := func() (*Container, *Container) {
		root := NewContainer("page")
		root.variant = theme.ContainerPlain
		root.SetLayout(layout.NewVerticalLayout(0))
		root.AddChild(newSolidBox("header", 200, 50, printRed))
		scroller := NewContainer("scroller")
		scroller.variant = theme.ContainerPlain
		scroller.SetLayout(layout.NewVerticalLayout(0))
		scroller.SetFixedSize(200, 100)
		scroller.OverflowY = OverflowAuto
		for i := 0; i < 5; i++ {
			scroller.AddChild(newSolidBox("row", 200, 60, printGreen))
		}
		root.AddChild(scroller)
		root.AddChild(newSolidBox("footer", 200, 50, printBlue))
		return root, scroller
	}
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}

	// Premise: without expansion the nested scroller paginates at viewport
	// height — one page, with most rows missing from it.
	root, _ := build()
	root.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 500})
	unexpanded := print.Paginate(print.BlocksOf(root), nil, spec.ContentW(), spec.ContentH())
	if len(unexpanded) != 1 {
		t.Fatalf("unexpanded pages = %d, want 1 (the silent-loss shape)", len(unexpanded))
	}

	// With the pipeline (RenderPages expands first): 3 pages, overflow noted.
	root, scroller := build()
	res := print.RenderPages(root, spec, nil)
	if len(res.Images) != 3 {
		t.Fatalf("pages = %d, want 3 (header / scroller / footer)", len(res.Images))
	}
	if len(res.Overflow) != 1 || res.Overflow[0].ID != "scroller" {
		t.Fatalf("overflow = %+v, want the scroller reported", res.Overflow)
	}
	// The screen form is intact afterwards: viewport sizing and no residue.
	if got := scroller.Measure(render.Constraints{MaxW: 200}).H; got != 100 {
		t.Errorf("post-render scroller Measure.H = %d, want 100 (viewport restored)", got)
	}
	if scroller.OverflowY != OverflowAuto {
		t.Errorf("post-render OverflowY = %v, want Auto", scroller.OverflowY)
	}
}
