package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestColorField_SwatchPaintsItsColour is the regression for the invisible
// ColorField swatch: the leading swatch is a bare BaseWidget whose look comes
// only from SetDerivedStyle, and BaseWidget.Draw painted from the explicit
// style alone — so the swatch reserved its space and painted nothing.
func TestColorField_SwatchPaintsItsColour(t *testing.T) {
	applyDefaultTheme(t)
	red := color.RGBA{R: 0xe4, G: 0x2c, B: 0x1a, A: 0xff}

	f := NewColorField("cf-swatch")
	f.SetColor(red)
	bounds := render.Rect{X: 0, Y: 0, W: 320, H: 64}
	f.Measure(render.Constraints{MaxW: bounds.W, MaxH: bounds.H})
	f.Layout(bounds)

	sb := f.swatch.Bounds()
	if sb.W <= 2 || sb.H <= 2 {
		t.Fatalf("swatch bounds not laid out: %+v", sb)
	}

	s := canvas.NewCPUSurface(bounds.W, bounds.H)
	f.Draw(s)
	if got := s.Image().RGBAAt(sb.X+sb.W/2, sb.Y+sb.H/2); got != red {
		t.Errorf("swatch centre pixel = %v, want %v", got, red)
	}
}
