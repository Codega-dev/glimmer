package render

import (
	"image/color"
	"testing"
)

func chroma(c color.RGBA) int {
	hi, lo := c.R, c.R
	for _, v := range []uint8{c.G, c.B} {
		if v > hi {
			hi = v
		}
		if v < lo {
			lo = v
		}
	}
	return int(hi) - int(lo)
}

func TestHoverPressedStraddleByLuminance(t *testing.T) {
	dark := color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff}  // saturated, luma < 0.5
	light := color.RGBA{R: 0xea, G: 0xdd, B: 0xff, A: 0xff} // pale, luma > 0.5

	// Dark fill: hover lightens, pressed darkens.
	if Luma(HoverColor(dark)) <= Luma(dark) {
		t.Errorf("hover on a dark fill should lighten: base=%.3f hover=%.3f", Luma(dark), Luma(HoverColor(dark)))
	}
	if Luma(PressedColor(dark)) >= Luma(dark) {
		t.Errorf("pressed on a dark fill should darken: base=%.3f pressed=%.3f", Luma(dark), Luma(PressedColor(dark)))
	}

	// Light fill: hover darkens, pressed lightens (stays visible either way).
	if Luma(HoverColor(light)) >= Luma(light) {
		t.Errorf("hover on a light fill should darken: base=%.3f hover=%.3f", Luma(light), Luma(HoverColor(light)))
	}
	if Luma(PressedColor(light)) <= Luma(light) {
		t.Errorf("pressed on a light fill should lighten: base=%.3f pressed=%.3f", Luma(light), Luma(PressedColor(light)))
	}
}

func TestDisabledFillDesaturates(t *testing.T) {
	base := color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff}
	got := DisabledFill(base)
	if chroma(got) >= chroma(base) {
		t.Errorf("disabled fill should reduce chroma: base=%d got=%d", chroma(base), chroma(got))
	}
}

func TestDisabledContentFades(t *testing.T) {
	on := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	got := DisabledContent(on)
	if want := uint8(float64(on.A)*DisabledContentOpacity + 0.5); got.A != want {
		t.Errorf("disabled content alpha = %d, want %d", got.A, want)
	}
	// Only the alpha fades: the seam premultiplies at draw time, so scaling
	// chroma here too would fade the colour twice.
	if got.R != on.R || got.G != on.G || got.B != on.B {
		t.Errorf("disabled content chroma = %v, want %v unchanged", got, on)
	}
}
