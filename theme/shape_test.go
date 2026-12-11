package theme

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// ShapeRadius is a pure function — no active theme is needed.

func TestShapeRadiusFamilies(t *testing.T) {
	if got := ShapeRadius(render.Sharp, 100, 40); got != 0 {
		t.Errorf("Sharp = %d, want 0", got)
	}
	if got := ShapeRadius(render.Pill, 200, 40); got != 20 {
		t.Errorf("Pill = %d, want min/2 = 20", got)
	}
	if got := ShapeRadius(render.Pill, 48, 48); got != 24 {
		t.Errorf("Pill on square = %d, want min/2 = 24 (a circle)", got)
	}
}

func TestShapeRadiusNonPositive(t *testing.T) {
	for _, c := range [][2]int{{0, 40}, {40, 0}, {-5, 10}, {0, 0}} {
		if got := ShapeRadius(render.Soft, c[0], c[1]); got != 0 {
			t.Errorf("ShapeRadius(Soft, %d, %d) = %d, want 0", c[0], c[1], got)
		}
	}
}

func TestShapeRadiusSoftFixed(t *testing.T) {
	// Soft is one curve everywhere it fits: identical pixels regardless of size.
	for _, sz := range []int{16, 40, 100, 400, 1000} {
		if got := ShapeRadius(render.Soft, sz, sz); got != softFixedRadius {
			t.Errorf("Soft(%d) = %d, want fixed %d", sz, got, softFixedRadius)
		}
	}
	// Too small to hold the curve: half the short dimension, never an ellipse.
	if got := ShapeRadius(render.Soft, 100, 10); got != 5 {
		t.Errorf("Soft small = %d, want 5 (half the short dimension)", got)
	}
}

func TestShapeRadiusInherit(t *testing.T) {
	prev := activeTheme
	t.Cleanup(func() { activeTheme = prev })

	// ShapeInherit resolves to the active theme's global Shape token.
	SetTheme(&Theme{Tokens: Tokens{Shape: render.Pill}})
	if got, want := ShapeRadius(render.ShapeInherit, 200, 80), ShapeRadius(render.Pill, 200, 80); got != want {
		t.Errorf("Inherit with Pill theme = %d, want Pill %d", got, want)
	}
	SetTheme(&Theme{Tokens: Tokens{Shape: render.Sharp}})
	if got := ShapeRadius(render.ShapeInherit, 200, 80); got != 0 {
		t.Errorf("Inherit with Sharp theme = %d, want 0", got)
	}
	// A theme normalized by themes.Build defaults Shape to Soft; emulate that by
	// setting Soft explicitly here (a raw zero-value Tokens would itself be
	// ShapeInherit, which build.go bumps to Soft).
	SetTheme(&Theme{Tokens: Tokens{Shape: render.Soft}})
	if got, want := ShapeRadius(render.ShapeInherit, 60, 60), ShapeRadius(render.Soft, 60, 60); got != want {
		t.Errorf("Inherit with Soft theme = %d, want Soft %d", got, want)
	}
}

func TestShapeRadiusPillConcentric(t *testing.T) {
	// A Pill inset by p on each side stays exactly concentric: its radius is
	// the outer radius minus p. Holds in the regime where min/2 isn't forced
	// by a tiny size.
	for _, p := range []int{2, 6, 10, 20} {
		outer := ShapeRadius(render.Pill, 200, 80)
		inner := ShapeRadius(render.Pill, 200-2*p, 80-2*p)
		if inner != outer-p {
			t.Errorf("Pill inset by %d: inner=%d, want outer-p=%d", p, inner, outer-p)
		}
	}
}
