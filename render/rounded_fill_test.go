package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestDrawRoundedFilled_TranslucentSinglePass guards the single-pass fill:
// a translucent rounded rect must cover every interior pixel exactly once.
// The old implementation composited the shape from overlapping strips plus
// corner discs, so the central cross (both strips) and the corners blended
// twice — invisible for opaque fills but doubling the alpha of state-layer
// haloes, buffered progress, and skeleton overlays. Here we draw a translucent
// black rect over opaque white and assert the centre (formerly double-covered)
// matches an edge-strip pixel (always single-covered).
//
// Runs on the pure-Go CPU backend, so pixel readback is always available (no
// headless skip) — and it exercises exactly the backend used for off-GPU render.
func TestDrawRoundedFilled_TranslucentSinglePass(t *testing.T) {
	const w, h, radius = 40, 40, 8
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})

	// 50% black: every single-covered pixel lands near 0x80; a double-covered
	// pixel would land near 0x40 (two 50% blends), which this test rejects.
	DrawRoundedFilled(s, Rect{X: 0, Y: 0, W: w, H: h}, radius, color.RGBA{A: 0x80})

	// Centre: old code covered this twice (both centre strips overlap here).
	center := s.Image().RGBAAt(w/2, h/2)
	// Top edge strip at mid-x: inside the rounded body, covered exactly once.
	edge := s.Image().RGBAAt(w/2, 2)

	const tol = 8
	if diff(center.R, edge.R) > tol {
		t.Errorf("centre %#x and edge %#x differ by more than %d — overlap is double-blending",
			center.R, edge.R, tol)
	}
	if center.R < 0x70 {
		t.Errorf("centre channel %#x too dark — alpha doubled (want ~0x80 single-pass blend)", center.R)
	}
}

func diff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// TestWithOpacity_PremultipliedWash guards the state-layer/drag-wash contract:
// color.RGBA is premultiplied-alpha, so WithOpacity must scale ALL channels,
// not the alpha alone. Scaling only alpha leaves RGB > A — an invalid
// premultiplied value the rasterizer renders far too dark (a 16 % Primary drop
// wash came out near-solid navy instead of a faint lavender slot, so the Tree's
// drop indicator read as an opaque block). Drawn on the CPU backend, whose
// blend the ebiten backend mirrors, so this is what both backends paint.
func TestWithOpacity_PremultipliedWash(t *testing.T) {
	const w, h = 20, 20
	primary := color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff} // saturated purple
	bg := color.RGBA{R: 0xf5, G: 0xf0, B: 0xfa, A: 0xff}      // pale lavender surface

	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), bg)
	DrawRoundedFilled(s, Rect{X: 0, Y: 0, W: w, H: h}, 4, WithOpacity(primary, StateDraggedOpacity))
	got := s.Image().RGBAAt(w/2, h/2)

	// A 16 % wash over a pale surface stays pale: every channel must land far
	// closer to the background than to the saturated ink. If WithOpacity leaked
	// straight-alpha, the channels would collapse dark (R ≈ 0x36, B ≈ 0x63).
	if got.R < 0xb0 || got.G < 0xa8 || got.B < 0xc0 {
		t.Errorf("16%% Primary wash rendered too dark: %#v — WithOpacity must return a premultiplied color", got)
	}
}
