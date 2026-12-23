package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func solidCornersTestImage(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// TestImageCornerRadiiClipsCPU pins the clipped paint path on the CPU backend:
// with TL/TR radii set, the top corner pixels fall outside the arc (transparent)
// while the square bottom corners and the centre stay painted. At least one
// pixel in the TL corner band must be partially covered — the clip is a
// Bézier arc, so its edge is anti-aliased.
func TestImageCornerRadiiClipsCPU(t *testing.T) {
	const w, h, radius = 40, 40, 8
	col := color.RGBA{R: 0xff, A: 0xff}
	img := NewImage("img-corners-cpu", solidCornersTestImage(w, h, col))
	img.SetCornerRadii(render.Corners{TL: radius, TR: radius})
	img.Measure(render.Constraints{MaxW: w, MaxH: h})
	img.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	s := canvas.NewCPUSurface(w, h)
	img.Draw(s)
	got := s.Image()

	for _, p := range [][2]int{{1, 1}, {w - 2, 1}} {
		if c := got.RGBAAt(p[0], p[1]); c.A != 0 {
			t.Fatalf("rounded corner pixel (%d,%d) = %v, want transparent", p[0], p[1], c)
		}
	}
	for _, p := range [][2]int{{1, h - 2}, {w - 2, h - 2}, {w / 2, h / 2}} {
		if c := got.RGBAAt(p[0], p[1]); c != col {
			t.Fatalf("square-corner/centre pixel (%d,%d) = %v, want %v", p[0], p[1], c, col)
		}
	}
	aa := false
	for y := 0; y < radius; y++ {
		for x := 0; x < radius; x++ {
			if c := got.RGBAAt(x, y); c.A > 0 && c.A < 0xff {
				aa = true
			}
		}
	}
	if !aa {
		t.Fatal("no anti-aliased pixel in the TL corner band; clip edge is not smooth")
	}
}

// TestImageZeroCornersUnchanged pins the short-circuit: with zero radii the
// source paints square — every corner pixel is fully covered, and the retained
// scratch layer is not consulted (the paint stays a plain blit).
func TestImageZeroCornersUnchanged(t *testing.T) {
	const w, h = 40, 40
	col := color.RGBA{R: 0xff, A: 0xff}
	img := NewImage("img-corners-zero", solidCornersTestImage(w, h, col))
	img.Measure(render.Constraints{MaxW: w, MaxH: h})
	img.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	s := canvas.NewCPUSurface(w, h)
	img.Draw(s)
	got := s.Image()
	for _, p := range [][2]int{{0, 0}, {w - 1, 0}, {0, h - 1}, {w - 1, h - 1}, {w / 2, h / 2}} {
		if c := got.RGBAAt(p[0], p[1]); c != col {
			t.Fatalf("pixel (%d,%d) = %v, want %v (zero radii must not clip)", p[0], p[1], c, col)
		}
	}
	if img.clipLayer != nil {
		t.Fatal("zero radii allocated a clip layer; the plain path must stay a direct blit")
	}
}

// TestImageCornerRadiiRepaintOnce pins the repaint contract of SetCornerRadii:
// one re-rasterisation for the change, and a second Draw with no further state
// change rasterises nothing (the retained cache layer is reused, and so is the
// retained clip layer inside it).
func TestImageCornerRadiiRepaintOnce(t *testing.T) {
	core.SetPerfTracing(true)
	defer core.SetPerfTracing(false)

	const w, h = 24, 24
	col := color.RGBA{R: 0xff, A: 0xff}
	img := NewImage("img-corners-repaint", solidCornersTestImage(w, h, col))
	img.Measure(render.Constraints{MaxW: w, MaxH: h})
	img.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	img.Draw(s) // establish the cache outside the sample window

	core.PerfSample() // reset counters
	img.SetCornerRadii(render.Corners{TL: 4, TR: 4})
	img.Draw(s) // exactly one re-rasterisation
	img.Draw(s) // cached: no re-rasterisation

	sample := core.PerfSample()
	for _, o := range sample {
		if o.ID == "img-corners-repaint" {
			if o.Rasts != 1 {
				t.Fatalf("SetCornerRadii caused %d rasters, want exactly 1", o.Rasts)
			}
			return
		}
	}
	t.Fatal("widget never re-rasterised after SetCornerRadii")
}
