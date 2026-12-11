package tests

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// Offscreen layers are the framework's one unbounded allocation on the draw
// path: on the GPU backend each is a texture that ebiten frees only when the
// garbage collector reaches its pointer-sized wrapper, so the Go heap never
// feels the megabytes behind it and never collects on their account. A host
// that allocates layers per frame therefore grows resident memory without any
// bound the runtime can see — which is what a 4 GB designer session was.
//
// Two properties keep that in check, and both are easy to regress from a long
// way away (a `b.needsRepaint = true` in a layout path, a `NewLayer` where a
// `Clear` belongs). These tests pin them.

// countingSurface wraps a Surface and tallies NewLayer allocations and the pixel
// bytes they cost.
type countingSurface struct {
	canvas.Surface
	n     *int
	bytes *int
}

func newCountingSurface(w, h int) *countingSurface {
	var n, bytes int
	return &countingSurface{Surface: canvas.NewCPUSurface(w, h), n: &n, bytes: &bytes}
}

func (c *countingSurface) reset() { *c.n, *c.bytes = 0, 0 }

func (c *countingSurface) NewLayer(w, h int) canvas.Surface {
	*c.n++
	*c.bytes += w * h * 4
	return &countingSurface{Surface: c.Surface.NewLayer(w, h), n: c.n, bytes: c.bytes}
}

func (c *countingSurface) SubSurface(r image.Rectangle) canvas.Surface {
	return &countingSurface{Surface: c.Surface.SubSurface(r), n: c.n, bytes: c.bytes}
}

// unwrap hands the backend its own surface type back — the backends require a
// src from their own NewLayer and no-op on a foreign one.
func unwrap(s canvas.Surface) canvas.Surface {
	if cs, ok := s.(*countingSurface); ok {
		return cs.Surface
	}
	return s
}

func (c *countingSurface) DrawSurface(src canvas.Surface, at image.Point) {
	c.Surface.DrawSurface(unwrap(src), at)
}

func (c *countingSurface) DrawSurfaceAlpha(src canvas.Surface, at image.Point, a float64) {
	c.Surface.DrawSurfaceAlpha(unwrap(src), at, a)
}

func (c *countingSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	c.Surface.DrawSurfaceClipped(unwrap(src), at, clip)
}

func (c *countingSurface) DrawSurfaceScaled(src canvas.Surface, dst image.Rectangle) {
	c.Surface.DrawSurfaceScaled(unwrap(src), dst)
}

// churnTree builds a panel of rows roughly the shape of a designer pane: a
// column of containers, each holding a label and a button.
func churnTree(rows int) core.Widget {
	root := inputs.NewContainer("root")
	root.SetLayout(&layout.VerticalLayout{Spacing: 2})
	for i := 0; i < rows; i++ {
		row := inputs.NewContainer(fmt.Sprintf("row%d", i))
		row.SetLayout(&layout.HorizontalLayout{Spacing: 4})
		row.AddChild(inputs.NewLabel(fmt.Sprintf("lbl%d", i), "Item label"))
		row.AddChild(inputs.NewButton(fmt.Sprintf("btn%d", i), "Go"))
		root.AddChild(row)
	}
	return root
}

const churnW, churnH = 1200, 800

func layoutTree(root core.Widget) {
	root.Measure(render.Constraints{MaxW: churnW, MaxH: churnH})
	root.Layout(render.Rect{X: 0, Y: 0, W: churnW, H: churnH})
}

// TestRelayoutWithoutBoundsChangeAllocatesNoLayers pins the property that makes
// glimmer safe to host under ebiten, whose Game.Layout runs once per frame: a
// layout pass that moves nothing must leave every widget clean. When Layout
// dirtied unconditionally, this tree re-rasterised 4.26 MB of offscreen surfaces
// every frame — 255 MB/s at 60fps, from an idle window.
func TestRelayoutWithoutBoundsChangeAllocatesNoLayers(t *testing.T) {
	root := churnTree(8)
	s := newCountingSurface(churnW, churnH)

	layoutTree(root)
	root.Draw(s)
	if *s.n == 0 {
		t.Fatal("cold frame allocated no layers; the tree is not exercising the chrome cache")
	}

	for frame := 0; frame < 3; frame++ {
		s.reset()
		layoutTree(root)
		root.Draw(s)
		if *s.n != 0 {
			t.Errorf("frame %d: re-layout at unchanged bounds allocated %d layers (%.2f MB); "+
				"a layout pass that moves nothing must not dirty the tree",
				frame, *s.n, float64(*s.bytes)/1e6)
		}
	}
}

// TestLeafWidgetsConvergeToClean states the same property on the dirty flag
// rather than on the allocation it causes, which makes a regression far easier
// to read: a leaf that has been drawn and then re-laid-out at unchanged bounds
// must settle clean. A leaf that never settles re-rasterises forever.
//
// It guards a bug worth naming, because nothing about it is local: Button.Layout
// installed its resolved style through SetStyle, and the style it resolved was a
// fresh clone every pass — a new pointer, so SetStyle always fired, and SetStyle
// repaints and BUBBLES to the root. One button kept its whole ancestor chain
// dirty at the host's frame rate.
//
// Containers are deliberately not asserted here: inputs.Container.Layout still
// calls RepaintSelf unconditionally, so a container re-rasterises on
// every layout pass. With the cache layer now reused rather than reallocated
// that costs drawing work but no allocation, which is why the allocation tests
// above still hold. Removing it is a separate change — dialogs currently depend
// on the repaint it forces.
func TestLeafWidgetsConvergeToClean(t *testing.T) {
	root := churnTree(8)
	s := newCountingSurface(churnW, churnH)

	// Two frames to settle: the first paint is what teaches a widget what it
	// last rendered, and a widget may legitimately mark itself once on learning.
	for i := 0; i < 2; i++ {
		layoutTree(root)
		root.Draw(s)
	}

	for frame := 0; frame < 3; frame++ {
		layoutTree(root)
		if dirty := dirtyLeaves(root); len(dirty) != 0 {
			t.Fatalf("frame %d: %d leaf widget(s) still dirty after a no-op layout: %v",
				frame, len(dirty), dirty)
		}
		root.Draw(s)
		if dirty := dirtyLeaves(root); len(dirty) != 0 {
			t.Fatalf("frame %d: %d leaf widget(s) dirty after draw: %v", frame, len(dirty), dirty)
		}
	}
}

// dirtyLeaves returns the IDs of childless widgets still marked for repaint.
func dirtyLeaves(w core.Widget) []string {
	var out []string
	var walk func(core.Widget)
	walk = func(w core.Widget) {
		kids := w.Children()
		if len(kids) == 0 && w.Base().NeedsRepaint() {
			out = append(out, w.ID())
		}
		for _, c := range kids {
			walk(c)
		}
	}
	walk(w)
	return out
}

// TestRepaintReusesCacheLayer pins the other half: a widget that genuinely needs
// re-rasterising (hover, caret blink, selection) clears its existing layer
// instead of allocating a replacement. A blinking caret alone would otherwise
// discard a texture twice a second, forever.
func TestRepaintReusesCacheLayer(t *testing.T) {
	root := churnTree(4)
	s := newCountingSurface(churnW, churnH)
	layoutTree(root)
	root.Draw(s)

	s.reset()
	for i := 0; i < 5; i++ {
		root.Base().RepaintSelf()
		root.Draw(s)
	}
	if *s.n != 0 {
		t.Errorf("5 repaints at a stable size allocated %d layers (%.2f MB); "+
			"a repaint must clear the cache layer in place, not replace it",
			*s.n, float64(*s.bytes)/1e6)
	}
}

// TestResizeReallocatesCacheLayer is the counterweight: reuse must not survive a
// size change, or the widget would paint into a layer of the wrong dimensions.
func TestResizeReallocatesCacheLayer(t *testing.T) {
	root := churnTree(4)
	s := newCountingSurface(churnW, churnH)
	layoutTree(root)
	root.Draw(s)

	s.reset()
	root.Measure(render.Constraints{MaxW: churnW / 2, MaxH: churnH})
	root.Layout(render.Rect{X: 0, Y: 0, W: churnW / 2, H: churnH})
	root.Draw(s)
	if *s.n == 0 {
		t.Error("resize reused the old cache layer; a widget must get a layer matching its new bounds")
	}
}

// TestRepaintAfterClearActuallyRepaints guards the correctness risk that comes
// with reuse: clearing in place must leave no trace of the previous paint. A
// container repainted with a new background must show only the new one.
func TestRepaintAfterClearActuallyRepaints(t *testing.T) {
	base := canvas.NewCPUSurface(200, 200)
	c := inputs.NewContainer("c")
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}

	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	c.SetStyle(&render.Style{BackgroundColor: &red})
	c.Draw(base)
	if got := base.Image().RGBAAt(100, 100); got != red {
		t.Fatalf("first paint: got %v, want %v", got, red)
	}

	// Same size, new colour: the layer is reused, so the old fill must be gone.
	c.SetStyle(&render.Style{BackgroundColor: &blue})
	base.Clear()
	c.Draw(base)
	if got := base.Image().RGBAAt(100, 100); got != blue {
		t.Errorf("repaint into a reused layer: got %v, want %v — the clear left stale pixels", got, blue)
	}
}
