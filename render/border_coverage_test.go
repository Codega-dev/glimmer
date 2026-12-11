package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// The see-through-fill branch of RenderBackgroundBorder used to stroke its
// ring with DrawRoundedOutline, whose integer half-stroke inset puts a
// width-1 stroke's centreline ON the rect boundary. Each straight edge then
// gets two half-covered pixel columns, which over a transparent fill reads as
// a washed, lighter border. The branch now paints the ring with
// DrawRoundedFrame, whose centreline sits a half-pixel inside, so every
// straight-run pixel is fully covered — the same coverage the opaque-fill
// branch gets. These tests pin that on the pure-Go CPU backend.

// borderColAt samples a premultiplied border pixel: at full coverage the
// straight-run pixel is exactly the border colour (opaque), so compare raw.
func borderColAt(img *image.RGBA, x, y int) color.RGBA {
	return img.RGBAAt(x, y)
}

// TestSeeThroughBorderIsWholePixel guards the width-1 see-through fill: the
// ring must land exactly on the outermost pixel row/column of each edge with
// full (opaque) coverage, not a half-blend split across the boundary.
func TestSeeThroughBorderIsWholePixel(t *testing.T) {
	const w, h, radius = 40, 40, 8
	border := color.RGBA{R: 0x33, G: 0x66, B: 0x99, A: 0xff}
	s := canvas.NewCPUSurface(w, h)
	RenderBackgroundBorder(s, &Style{
		BackgroundColor: &color.RGBA{}, // transparent fill: the see-through branch
		BorderWidth:     1,
		BorderColor:     &border,
		BorderRadius:    radius,
	}, Rect{X: 0, Y: 0, W: w, H: h})
	img := s.Image()

	// Mid-edge straight runs: the outer pixel row/column must be fully covered
	// (opaque border colour), and the pixel just inside must be untouched
	// (the ring sits inside r on its own pixel, not straddling the boundary).
	mid := w / 2
	cases := []struct {
		name string
		x, y int
	}{
		{"top", mid, 0},
		{"bottom", mid, h - 1},
		{"left", 0, mid},
		{"right", w - 1, mid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			px := borderColAt(img, tc.x, tc.y)
			if px != border {
				t.Errorf("%s edge pixel (%d,%d)=%#v, want full border %#v", tc.name, tc.x, tc.y, px, border)
			}
		})
	}

	// Just inside the top edge at mid-x: inside the ring, must be untouched.
	if got := img.RGBAAt(mid, 1); got.A != 0 {
		t.Errorf("pixel just inside top edge (%d,%d)=%#v, want transparent", mid, 1, got)
	}
}

// TestSeeThroughBorderWidth2 guards that a width-2 ring still lands fully
// covered on its own two pixels per edge (the outer and the next one inside),
// with nothing beyond.
func TestSeeThroughBorderWidth2(t *testing.T) {
	const w, h, radius = 40, 40, 8
	border := color.RGBA{R: 0x11, G: 0x22, B: 0x44, A: 0xff}
	s := canvas.NewCPUSurface(w, h)
	RenderBackgroundBorder(s, &Style{
		BackgroundColor: &color.RGBA{},
		BorderWidth:     2,
		BorderColor:     &border,
		BorderRadius:    radius,
	}, Rect{X: 0, Y: 0, W: w, H: h})
	img := s.Image()
	mid := w / 2

	// Both outer rows of the top edge fully covered.
	for _, y := range []int{0, 1} {
		if px := img.RGBAAt(mid, y); px != border {
			t.Errorf("top edge row y=%d pixel (%d,%d)=%#v, want full border %#v", y, mid, y, px, border)
		}
	}
	// Third row in is inside the ring: untouched.
	if got := img.RGBAAt(mid, 2); got.A != 0 {
		t.Errorf("pixel (%d,2)=%#v, want transparent (beyond the width-2 ring)", mid, got)
	}
}

// TestOpaqueBorderPathUnchanged guards that the opaque-fill branch still
// composites border-then-inset-fill: the outer pixel row is the border colour
// and the interior is the fill colour, so the see-through branch change
// leaves the opaque path's coverage identical.
func TestOpaqueBorderPathUnchanged(t *testing.T) {
	const w, h, radius = 40, 40, 8
	border := color.RGBA{R: 0x33, G: 0x66, B: 0x99, A: 0xff}
	fill := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	s := canvas.NewCPUSurface(w, h)
	RenderBackgroundBorder(s, &Style{
		BackgroundColor: &fill,
		BorderWidth:     1,
		BorderColor:     &border,
		BorderRadius:    radius,
	}, Rect{X: 0, Y: 0, W: w, H: h})
	img := s.Image()
	mid := w / 2

	for _, tc := range []struct {
		name string
		x, y int
	}{
		{"top", mid, 0},
		{"bottom", mid, h - 1},
		{"left", 0, mid},
		{"right", w - 1, mid},
	} {
		if px := img.RGBAAt(tc.x, tc.y); px != border {
			t.Errorf("opaque %s edge (%d,%d)=%#v, want border %#v", tc.name, tc.x, tc.y, px, border)
		}
	}
	// Interior is the fill colour.
	if px := img.RGBAAt(mid, mid); px != fill {
		t.Errorf("interior (%d,%d)=%#v, want fill %#v", mid, mid, px, fill)
	}
}
