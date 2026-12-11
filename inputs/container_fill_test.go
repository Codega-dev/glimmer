package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestContainerEffectiveFill covers the accessor the conformance page-checker
// reads to tell whether a nested container repeats its parent's background:
// an explicit opaque override is reported verbatim, and a Plain container
// (which paints no background) reports transparent.
func TestContainerEffectiveFill(t *testing.T) {
	want := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	c := NewContainer("c")
	c.Fill = theme.ColorValueForColor(want)
	if got := c.EffectiveFill(); got != want {
		t.Errorf("EffectiveFill with override: got %v, want %v", got, want)
	}

	p := NewContainer("p")
	p.variant = theme.ContainerPlain
	if got := p.EffectiveFill(); got.A != 0 {
		t.Errorf("Plain container paints no background; want transparent, got alpha %d", got.A)
	}
}
