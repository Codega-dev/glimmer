package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestDrawDashedRoundedOutline_DashGapPattern guards the dash walk: the first
// dash starts at the path origin (the top edge's left corner run) and a pixel
// past dash+gap on the same straight run stays background. A phase slip —
// dashes starting mid-gap, or the walk emitting solid coverage — fails one of
// the two reads.
//
// Runs on the pure-Go CPU backend, so pixel readback is always available (no
// headless skip) — and it exercises exactly the backend used for off-GPU render.
func TestDrawDashedRoundedOutline_DashGapPattern(t *testing.T) {
	const w, h, radius = 120, 60, 8
	s := canvas.NewCPUSurface(w, h)
	bg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	s.FillRect(image.Rect(0, 0, w, h), bg)
	ink := color.RGBA{R: 0xc0, G: 0x20, B: 0x20, A: 0xff}

	const dash, gap = 10.0, 6.0
	DrawDashedRoundedOutline(s, Rect{X: 10, Y: 10, W: 100, H: 40}, radius, 1, dash, gap, ink)

	// Top edge runs from x=18 to x=102 at y=10 (radius 8 insets the corner
	// runs). x=23 is inside the first dash; x=18+10+3=31 is inside the gap.
	on := s.Image().RGBAAt(23, 10)
	if on.R < 0x80 || on.G > 0x80 {
		t.Errorf("on-dash pixel = %#v, want near-ink red (dash starts at the path origin)", on)
	}
	off := s.Image().RGBAAt(31, 10)
	if diff(off.R, 0xff) > 16 || diff(off.G, 0xff) > 16 || diff(off.B, 0xff) > 16 {
		t.Errorf("in-gap pixel = %#v, want background white (dash 10 + gap 6)", off)
	}
}

// TestDrawDashedRoundedOutline_SolidFallback guards the degenerate inputs: a
// non-positive dash or gap renders the solid outline rather than nothing (or a
// hang in the dash walk — the walk divides the phase by the period, so a zero
// period must never reach it).
func TestDrawDashedRoundedOutline_SolidFallback(t *testing.T) {
	const w, h, radius = 120, 60, 8
	s := canvas.NewCPUSurface(w, h)
	bg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	s.FillRect(image.Rect(0, 0, w, h), bg)
	ink := color.RGBA{R: 0xc0, G: 0x20, B: 0x20, A: 0xff}

	DrawDashedRoundedOutline(s, Rect{X: 10, Y: 10, W: 100, H: 40}, radius, 1, 0, 6, ink)

	// x=31 sits in what would be the first gap — with a zero dash the solid
	// fallback must still ink it. The 1px stroke centres on the half-pixel so
	// the read is a blend, not full ink: assert reddish (R dominates), which
	// still discriminates cleanly against the white background.
	got := s.Image().RGBAAt(31, 10)
	if got.R < 0xd0 || got.R < got.G+0x20 {
		t.Errorf("solid-fallback pixel = %#v, want reddish blend (inked, not background)", got)
	}
}

// TestDrawDashedRoundedOutline_FractionalDashTerminates guards the dash walk
// against a step that rounds to nothing: a zoomed dash is not a whole number,
// and the phase can land within rounding of a dash end, which once looped
// forever.
func TestDrawDashedRoundedOutline_FractionalDashTerminates(t *testing.T) {
	ink := color.RGBA{R: 0xc0, G: 0x20, B: 0x20, A: 0xff}
	for _, z := range []float64{0.5, 0.55, 0.7, 0.88, 1.3} {
		s := canvas.NewCPUSurface(400, 300)
		DrawDashedRoundedOutline(s, Rect{X: 3, Y: 3, W: 380, H: 270}, 8, 1, 8*z, 4*z, ink)
	}
}
