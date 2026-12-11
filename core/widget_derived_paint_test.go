package core

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestBaseWidget_DrawPaintsDerivedStyleBackground is the regression for the
// invisible-swatch bug: every colour swatch in the framework (the ColorField
// swatch, the SwatchPicker tiles, the GradientEditor stop swatches) is a bare
// BaseWidget whose look comes only from SetDerivedStyle, and Draw painted from
// the explicit style alone — so the swatches reserved their space and painted
// nothing. Draw must paint the explicit style overlaid on the derived style.
func TestBaseWidget_DrawPaintsDerivedStyleBackground(t *testing.T) {
	red := color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}
	blue := color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff}

	w := NewBaseWidget("swatch")
	w.SetDerivedStyle(&render.Style{BackgroundColor: &red})
	w.Layout(render.Rect{X: 0, Y: 0, W: 18, H: 18})

	paint := func() color.RGBA {
		s := canvas.NewCPUSurface(18, 18)
		w.Draw(s)
		return s.Image().RGBAAt(9, 9)
	}

	// Derived-only: the swatch shows its derived colour.
	if got := paint(); got != red {
		t.Fatalf("derived-only centre pixel = %v, want %v (derived style not painted)", got, red)
	}

	// Explicit overlays derived: pinning blue wins while it is set.
	w.SetStyle(&render.Style{BackgroundColor: &blue})
	if got := paint(); got != blue {
		t.Fatalf("explicit-over-derived centre pixel = %v, want %v", got, blue)
	}

	// Clearing the explicit style reveals the derived colour again.
	w.SetStyle(nil)
	if got := paint(); got != red {
		t.Fatalf("after SetStyle(nil) centre pixel = %v, want derived %v", got, red)
	}
}
