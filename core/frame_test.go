package core

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// bumps reports whether fn moved the frame generation — i.e. whether a host
// skipping unchanged frames would draw the next one.
func bumps(fn func()) bool {
	before := FrameGeneration()
	fn()
	return FrameGeneration() != before
}

// Every widget invalidation point must reach the frame counter, and the
// no-op variants must not: a steady-state Layout that re-applies the same
// bounds, visibility and enabled state has to leave an idle window idle.
func TestFrameGeneration_InvalidationPoints(t *testing.T) {
	parent := NewBaseWidget("p")
	w := NewBaseWidget("w")
	parent.AddChild(w)
	w.SetBounds(render.Rect{W: 10, H: 10})

	cases := []struct {
		name string
		fn   func()
		want bool
	}{
		{"Repaint", w.Repaint, true},
		{"RepaintSelf", w.RepaintSelf, true},
		{"clearRepaint", w.clearRepaint, false},
		{"SetBounds same rect", func() { w.SetBounds(render.Rect{W: 10, H: 10}) }, false},
		{"SetBounds moved", func() { w.SetBounds(render.Rect{X: 1, W: 10, H: 10}) }, true},
		{"SetVisible unchanged", func() { w.SetVisible(true) }, false},
		{"SetVisible changed", func() { w.SetVisible(false) }, true},
		{"SetEnabled unchanged", func() { w.SetEnabled(true) }, false},
		{"SetEnabled changed", func() { w.SetEnabled(false) }, true},
		{"AddChild", func() { parent.AddChild(NewBaseWidget("x")) }, true},
		{"MarkFrameDirty", MarkFrameDirty, true},
	}
	for _, c := range cases {
		if got := bumps(c.fn); got != c.want {
			t.Errorf("%s: frame generation moved = %v, want %v", c.name, got, c.want)
		}
	}
}

// Shown gates per-frame animation: a widget hidden itself, under a hidden
// ancestor, or collapsed to an empty rect is not on screen.
func TestShown(t *testing.T) {
	parent := NewBaseWidget("p")
	w := NewBaseWidget("w")
	parent.AddChild(w)
	if Shown(w) {
		t.Error("a widget with empty bounds reported shown")
	}
	w.SetBounds(render.Rect{W: 4, H: 4})
	if !Shown(w) {
		t.Error("a visible laid-out widget under a visible parent reported hidden")
	}
	parent.SetVisible(false)
	if Shown(w) {
		t.Error("a widget under a hidden parent reported shown")
	}
	parent.SetVisible(true)
	w.SetVisible(false)
	if Shown(w) {
		t.Error("a hidden widget reported shown")
	}
}

// A SurfaceCache composite must land the same pixels painting directly would,
// and re-rasterise only when its key moves.
func TestSurfaceCache_MatchesDirectPaintAndRastersOnKeyChange(t *testing.T) {
	bg := color.RGBA{R: 0x30, G: 0x60, B: 0x90, A: 0xff}
	r := render.Rect{X: 7, Y: 5, W: 40, H: 24}
	rasters := 0
	paint := func(col color.RGBA) func(s canvas.Surface, r render.Rect) {
		return func(s canvas.Surface, r render.Rect) {
			rasters++
			canvas.DrawRoundedFilled(s, image.Rect(r.X, r.Y, r.Right(), r.Bottom()), 9, col)
			canvas.DrawRoundedFrame(s, image.Rect(r.X, r.Y, r.Right(), r.Bottom()), 9, 1, color.RGBA{A: 0xff})
		}
	}
	fill := color.RGBA{R: 0xc0, G: 0x40, B: 0x20, A: 0xc0}

	direct := canvas.NewCPUSurface(60, 40)
	direct.FillRect(direct.Bounds(), bg)
	paint(fill)(direct, r)

	var c SurfaceCache[color.RGBA]
	cached := canvas.NewCPUSurface(60, 40)
	cached.FillRect(cached.Bounds(), bg)
	rasters = 0
	c.Draw(cached, "t", r, fill, paint(fill))
	c.Draw(cached, "t", r, fill, paint(fill))
	if rasters != 1 {
		t.Errorf("an unchanged key re-rasterised: %d rasters, want 1", rasters)
	}
	// The second Draw composited the translucent layer twice; compare a fresh
	// single composite instead.
	single := canvas.NewCPUSurface(60, 40)
	single.FillRect(single.Bounds(), bg)
	c.Draw(single, "t", r, fill, paint(fill))
	// Tolerance 2, not 0: the layer stores 8-bit PREMULTIPLIED pixels, so a
	// pixel where the translucent fill's AA corner and the frame's AA edge
	// both land partially is rounded once more on the cached path (into the
	// layer, then over bg) than on the direct one. Where both coverages are
	// partial that extra rounding reaches 2 on one channel (corner pixel
	// (40,28) of this shape). Exactness would need a 16-bit layer.
	if d := maxChannelDelta(direct.Image(), single.Image()); d > 2 {
		t.Errorf("cached composite differs from direct paint by %d per channel", d)
	}

	other := color.RGBA{R: 0x20, G: 0xc0, B: 0x40, A: 0xff}
	rasters = 0
	c.Draw(single, "t", r, other, paint(other))
	if rasters != 1 {
		t.Errorf("a changed key did not re-rasterise (%d rasters)", rasters)
	}

	// Partly outside the destination: painted directly, cache untouched.
	clip := canvas.NewCPUSurface(60, 40).SubSurface(image.Rect(0, 0, 20, 20))
	rasters = 0
	c.Draw(clip, "t", r, other, paint(other))
	if rasters != 1 {
		t.Errorf("an off-screen rect should paint directly once, got %d paints", rasters)
	}
}

func maxChannelDelta(a, b *image.RGBA) int {
	m := 0
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		if d < 0 {
			d = -d
		}
		if d > m {
			m = d
		}
	}
	return m
}
