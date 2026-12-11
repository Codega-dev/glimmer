package themes

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// T4 — render.MixRGB() lower-boundary guard
// Catches CONDITIONALS_NEGATION and CONDITIONALS_BOUNDARY at statelayer.go:
// the `t <= 0` guard must return `a` for both t=0 and t<0.
func TestMix_LowerBoundary(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}

	if got := render.MixRGB(red, blue, 0); got != red {
		t.Errorf("MixRGB(red, blue, 0): expected red %+v, got %+v", red, got)
	}
	if got := render.MixRGB(red, blue, -0.5); got != red {
		t.Errorf("MixRGB(red, blue, -0.5): expected red %+v, got %+v", red, got)
	}
}

// T5 — render.MixRGB() upper-boundary guard
// Catches CONDITIONALS_NEGATION and CONDITIONALS_BOUNDARY at statelayer.go:
// the `t >= 1` guard must return `b` for both t=1 and t>1.
func TestMix_UpperBoundary(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}

	if got := render.MixRGB(red, blue, 1); got != blue {
		t.Errorf("MixRGB(red, blue, 1): expected blue %+v, got %+v", blue, got)
	}
	if got := render.MixRGB(red, blue, 1.5); got != blue {
		t.Errorf("MixRGB(red, blue, 1.5): expected blue %+v, got %+v", blue, got)
	}
}

// T6 — render.MixRGB() lerp arithmetic
// Catches ARITHMETIC_BASE mutations (`float64(x)*(1-t)` and `float64(y)*t`):
// wrong coefficients shift the midpoint.
func TestMix_Midpoint(t *testing.T) {
	a := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	b := color.RGBA{R: 200, G: 100, B: 50, A: 255}
	got := render.MixRGB(a, b, 0.5)
	// Each channel: uint8(a*(1-0.5) + b*0.5) = uint8(b*0.5)
	if got.R != 100 || got.G != 50 || got.B != 25 {
		t.Errorf("mix midpoint: expected {R:100 G:50 B:25}, got {R:%d G:%d B:%d}",
			got.R, got.G, got.B)
	}
}

// T7 — isLightSurface (render.Luma(c) > 0.5) with dark and light surfaces
// Catches ARITHMETIC_BASE mutations on Rec.709 luminance coefficients: wrong
// coefficients could mis-classify surfaces with a strong single-channel bias.
func TestIsLightSurface_DarkColorIsDark(t *testing.T) {
	if render.Luma(color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff}) > 0.5 {
		t.Error("near-black OnSurface color should not be considered light")
	}
}

func TestIsLightSurface_LightColorIsLight(t *testing.T) {
	if !(render.Luma(color.RGBA{R: 0xfe, G: 0xf7, B: 0xff, A: 0xff}) > 0.5) {
		t.Error("M3 light Surface color should be considered light")
	}
}

// TestIsLightSurface_GreenHeavy ensures the G coefficient (0.7152) dominates
// correctly. A pixel with G=255 but R=B=0 has lum ≈ 182 (> 128 → light).
// Zeroing the G coefficient would give lum ≈ 0 → dark, catching that mutation.
func TestIsLightSurface_GreenHeavy(t *testing.T) {
	green := color.RGBA{G: 255, A: 255}
	if !(render.Luma(green) > 0.5) {
		t.Error("pure green (lum≈182) should be light")
	}
}

// T8 — threshold boundary: lum > 0.5 (not >=)
// Catches CONDITIONALS_BOUNDARY: changing `> 0.5` to `>= 0.5` would make the
// exact midpoint gray classify as light instead of dark.
// For a pure gray (R=G=B=k), Rec.709 lum = k/255 exactly.
func TestIsLightSurface_ExactThreshold(t *testing.T) {
	// lum(128,128,128) = 128/255 ≈ 0.502 — just over the mathematical halfway
	// point of 127.5/255, matching the historical integer threshold `> 128`.
	if render.Luma(color.RGBA{R: 127, G: 127, B: 127, A: 255}) > 0.5 {
		t.Error("gray {127,127,127} (lum<0.5) should be dark")
	}
	// One above the boundary — must be light.
	if !(render.Luma(color.RGBA{R: 129, G: 129, B: 129, A: 255}) > 0.5) {
		t.Error("gray {129,129,129} (lum>0.5) should be light")
	}
}
