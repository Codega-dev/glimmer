package canvas

import (
	"image"
	"image/color"
	"testing"
)

// TestLayerRoundTrip draws into an offscreen layer and composites it back,
// verifying the pixels land at the right offset and transparent areas of the
// layer let the base show through (source-over).
func TestLayerRoundTrip(t *testing.T) {
	base := NewCPUSurface(100, 100)
	bg := color.RGBA{0x20, 0x20, 0x20, 0xff}
	base.FillRect(image.Rect(0, 0, 100, 100), bg)

	// A 40×40 layer with a 20×20 red square in its top-left; the rest stays
	// transparent.
	layer := base.NewLayer(40, 40)
	red := color.RGBA{0xd0, 0x30, 0x30, 0xff}
	layer.FillRect(image.Rect(0, 0, 20, 20), red)

	base.DrawSurface(layer, image.Pt(30, 30))

	// Red square landed at (30,30)..(50,50).
	if got := base.Image().RGBAAt(35, 35); got != red {
		t.Errorf("composited pixel: got %v want %v", got, red)
	}
	// Inside the composited layer (30,30)..(70,70) but outside the red square:
	// the layer was transparent there, so the base shows through.
	if got := base.Image().RGBAAt(60, 60); got != bg {
		t.Errorf("transparent layer area should show base: got %v want %v", got, bg)
	}
	// Outside the layer entirely.
	if got := base.Image().RGBAAt(10, 10); got != bg {
		t.Errorf("outside layer: got %v want %v", got, bg)
	}
}

// TestDrawSurfaceAlpha checks the drag-ghost seam: an opaque layer composited at
// half alpha lands as the midpoint blend of source and destination, and alpha 1
// is exactly DrawSurface. Robust to ±1 rounding on each channel.
func TestDrawSurfaceAlpha(t *testing.T) {
	base := NewCPUSurface(40, 40)
	bg := color.RGBA{0x00, 0x00, 0x00, 0xff}
	base.FillRect(image.Rect(0, 0, 40, 40), bg)

	layer := base.NewLayer(20, 20)
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	layer.FillRect(image.Rect(0, 0, 20, 20), white)

	base.DrawSurfaceAlpha(layer, image.Pt(0, 0), 0.5)

	// Half-alpha white over black ≈ 0x80 on each channel.
	got := base.Image().RGBAAt(10, 10)
	near := func(v, want uint8) bool { d := int(v) - int(want); return d >= -2 && d <= 2 }
	if !near(got.R, 0x80) || !near(got.G, 0x80) || !near(got.B, 0x80) {
		t.Errorf("half-alpha blend: got %v, want ~{0x80,0x80,0x80,0xff}", got)
	}

	// alpha 1 == full opacity.
	base.DrawSurfaceAlpha(layer, image.Pt(0, 0), 1)
	if got := base.Image().RGBAAt(10, 10); got != white {
		t.Errorf("alpha 1: got %v, want %v", got, white)
	}
}

// TestDrawSurfaceScaled pins the graph-node seam: a small layer composited into
// a larger dst rectangle fills that whole rectangle (upscaled) and leaves the
// area outside it untouched. The graph node cache relies on this to blit its
// native-size subtree zoomed to screen without a CPU round-trip on the GPU path.
func TestDrawSurfaceScaled(t *testing.T) {
	base := NewCPUSurface(80, 80)
	bg := color.RGBA{0x10, 0x10, 0x10, 0xff}
	base.FillRect(image.Rect(0, 0, 80, 80), bg)

	// A solid 10×10 blue layer, composited scaled 4× into a 40×40 dst at (20,20).
	layer := base.NewLayer(10, 10)
	blue := color.RGBA{0x30, 0x60, 0xd0, 0xff}
	layer.FillRect(image.Rect(0, 0, 10, 10), blue)

	base.DrawSurfaceScaled(layer, image.Rect(20, 20, 60, 60))

	// Center of the scaled region is the layer's solid colour.
	if got := base.Image().RGBAAt(40, 40); got != blue {
		t.Errorf("scaled interior: got %v, want %v", got, blue)
	}
	// Outside the dst rectangle the background is untouched.
	if got := base.Image().RGBAAt(5, 5); got != bg {
		t.Errorf("outside scaled dst: got %v, want %v", got, bg)
	}
}

// TestDrawSurfaceClippedRounds pins the rounded-corner seam: an opaque layer
// stamped through a rounded-rect clip fills the interior but leaves the extreme
// corner transparent (background shows through), so a gradient/image background
// no longer pokes out square past a rounded container.
func TestDrawSurfaceClippedRounds(t *testing.T) {
	base := NewCPUSurface(60, 60)
	bg := color.RGBA{0x22, 0x22, 0x22, 0xff}
	base.FillRect(image.Rect(0, 0, 60, 60), bg)

	layer := base.NewLayer(60, 60)
	fill := color.RGBA{0xc0, 0x40, 0x40, 0xff}
	layer.FillRect(image.Rect(0, 0, 60, 60), fill)

	var clip Path
	clip.RoundedRectCorners(image.Rect(0, 0, 60, 60), 20, 20, 20, 20)
	base.DrawSurfaceClipped(layer, image.Pt(0, 0), &clip)

	// Deep interior is filled.
	if got := base.Image().RGBAAt(30, 30); got != fill {
		t.Errorf("interior: got %v, want %v", got, fill)
	}
	// The extreme top-left corner is well outside a radius-20 arc → untouched bg.
	if got := base.Image().RGBAAt(1, 1); got != bg {
		t.Errorf("rounded corner should be transparent (bg): got %v, want %v", got, bg)
	}
}
