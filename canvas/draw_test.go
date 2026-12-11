package canvas

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestGeometrySampler exercises every Surface geometry helper on the pure-Go CPU
// backend, writes a sampler PNG for eyeball review, and pins a few pixels so a
// regression in the primitives (or the arc/circle path math) fails loudly. No
// ebiten, no cgo.
func TestGeometrySampler(t *testing.T) {
	const W, H = 520, 300
	s := NewCPUSurface(W, H)
	bg := color.RGBA{0x14, 0x14, 0x18, 0xff}
	s.FillRect(image.Rect(0, 0, W, H), bg)

	white := color.RGBA{0xe8, 0xe8, 0xec, 0xff}
	blue := color.RGBA{0x7a, 0x8c, 0xff, 0xff}
	green := color.RGBA{0x4c, 0xc2, 0x7a, 0xff}
	amber := color.RGBA{0xe0, 0xa0, 0x30, 0xff}

	// Filled rounded rect + its outlined sibling.
	DrawRoundedFilled(s, image.Rect(20, 20, 140, 90), 16, color.RGBA{0x2a, 0x2c, 0x33, 0xff})
	DrawRoundedOutline(s, image.Rect(20, 20, 140, 90), 16, 2, blue)

	// Per-corner AA (top corners round, bottom square) — the stacked-card seam.
	DrawRoundedFilledCornersAA(s, image.Rect(160, 20, 280, 90), 20, 20, 0, 0, color.RGBA{0x33, 0x2a, 0x2c, 0xff})

	// Disc, ring, arc.
	DrawFilledCircle(s, 340, 55, 28, green)
	DrawCircleOutline(s, 410, 55, 28, 3, white)
	DrawArc(s, 470, 55, 26, -1.2, 2.0, 5, amber)

	// Checkmark inside a filled box.
	DrawRoundedFilled(s, image.Rect(20, 120, 60, 160), 6, green)
	DrawCheckmark(s, image.Rect(20, 120, 60, 160), 3, color.RGBA{0x10, 0x20, 0x14, 0xff})

	// Focus ring around a plain fill.
	DrawRoundedFilled(s, image.Rect(90, 120, 150, 160), 4, color.RGBA{0x2a, 0x2c, 0x33, 0xff})
	DrawFocusRing(s, image.Rect(90, 120, 150, 160), blue)

	// AA line, polyline, filled + stroked polygons.
	DrawAALine(s, 180, 130, 260, 150, 3, white)
	DrawAAPolyline(s, [][2]float64{{280, 150}, {300, 125}, {320, 150}, {340, 125}}, 2.5, amber)
	DrawAAFilledTriangle(s, [2]float64{370, 150}, [2]float64{400, 125}, [2]float64{430, 150}, green)
	DrawAAStrokePolygon(s, [][2]float64{{450, 125}, {490, 135}, {470, 158}}, 2, blue)

	// Elevation shadow under a card, dotted placeholder outline, resize handle.
	DrawElevationShadow(s, image.Rect(30, 200, 160, 270), 12, 3)
	DrawRoundedFilled(s, image.Rect(30, 200, 160, 270), 12, color.RGBA{0x30, 0x32, 0x3a, 0xff})
	DrawDottedRoundedOutline(s, image.Rect(190, 200, 320, 270), 12, 2.5, 10, white)
	DrawRuntimeResizeHandle(s, image.Rect(350, 200, 480, 270), white)

	// Assertions: background untouched in a corner; disc centre is opaque green.
	if got := s.Image().RGBAAt(4, 4); got != bg {
		t.Errorf("background corner: got %v want %v", got, bg)
	}
	if got := s.Image().RGBAAt(340, 55); got != green {
		t.Errorf("disc centre: got %v want %v", got, green)
	}
	// Ring centre is hollow → still background.
	if got := s.Image().RGBAAt(410, 55); got != bg {
		t.Errorf("ring centre should be hollow: got %v want %v", got, bg)
	}

	out := filepath.Join(os.TempDir(), "glimmer_canvas_geometry.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, s.Image()); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%dx%d)", out, W, H)
}
