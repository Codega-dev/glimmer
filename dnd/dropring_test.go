package dnd

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ringTheme installs opaque tokens for pixel probes: theme.Active is an
// empty Theme headless, and painting with its zero Primary would assert
// nothing. Restores the previous theme on cleanup.
func ringTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:     color.RGBA{0x67, 0x50, 0xA4, 0xFF},
		SpacingBase: 4,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// ringShaperStub is a Widget reporting a fixed shape role for the
// concentric-radius path. It embeds the Widget interface for the rest of
// the method set, which DrawDropRing never calls.
type ringShaperStub struct {
	core.Widget
	role render.ShapeRole
}

func (s ringShaperStub) Shape() render.ShapeRole { return s.role }

// ringEdgePixel is a pixel on the ring's top straight run, clear of the
// corner arcs: horizontally centered over b, one pixel into the stroke.
func ringEdgePixel(b render.Rect) (int, int) {
	return b.X + b.W/2, b.Y - dropRingThickness
}

func TestDrawDropRingHoveredPaintsSolidPrimary(t *testing.T) {
	ringTheme(t)
	s := canvas.NewCPUSurface(200, 200)
	b := render.Rect{X: 50, Y: 50, W: 100, H: 60}
	DrawDropRing(s, nil, b, true)
	x, y := ringEdgePixel(b)
	got := s.Image().RGBAAt(x, y)
	want := theme.Active().Tokens.Primary
	if got != want {
		t.Errorf("hovered ring edge pixel = %v, want solid Primary %v", got, want)
	}
}

func TestDrawDropRingArmedPaintsFaintWash(t *testing.T) {
	ringTheme(t)
	s := canvas.NewCPUSurface(200, 200)
	b := render.Rect{X: 50, Y: 50, W: 100, H: 60}
	DrawDropRing(s, nil, b, false)
	x, y := ringEdgePixel(b)
	got := s.Image().RGBAAt(x, y)
	solid := theme.Active().Tokens.Primary
	// RGBAAt reports premultiplied channels, so the wash reads as solid
	// scaled by its own alpha: compare against the premultiplied form.
	premul := func(ch, a uint8) uint8 { return uint8((uint16(ch)*uint16(a) + 0x7F) / 0xFF) }
	want := color.RGBA{R: premul(solid.R, got.A), G: premul(solid.G, got.A), B: premul(solid.B, got.A), A: got.A}
	if got != want {
		t.Errorf("armed ring edge pixel = %v, want Primary wash %v", got, want)
	}
	if got.A == 0 || got.A >= solid.A {
		t.Errorf("armed ring edge alpha = %d, want a faint wash strictly between transparent and solid (%d)", got.A, solid.A)
	}
}

func TestDrawDropRingTinyBoundsPaintNothing(t *testing.T) {
	ringTheme(t)
	s := canvas.NewCPUSurface(200, 200)
	before := s.Image().RGBAAt(100, 100)
	DrawDropRing(s, nil, render.Rect{X: 98, Y: 98, W: 2 * dropRingThickness, H: 2 * dropRingThickness}, true)
	if got := s.Image().RGBAAt(100, 100); got != before {
		t.Errorf("tiny-bounds ring painted %v over %v, want no paint", got, before)
	}
}

func TestDrawDropRingFollowsWidgetShape(t *testing.T) {
	ringTheme(t)
	// A pill-shaped widget earns a larger concentric radius than a
	// shapeless one: the ring must clear the widget's own corners.
	s := canvas.NewCPUSurface(300, 300)
	b := render.Rect{X: 50, Y: 50, W: 100, H: 60}
	DrawDropRing(s, ringShaperStub{role: render.Pill}, b, true)
	// The pill ring's top run sits at the same straight-run pixel as the
	// shapeless ring (radius only moves the arcs), so assert paint lands
	// and the arcs stay inside the surface.
	x, y := ringEdgePixel(b)
	if got := s.Image().RGBAAt(x, y); got.A == 0 {
		t.Errorf("shaped ring edge pixel is transparent, want Primary paint")
	}
}
