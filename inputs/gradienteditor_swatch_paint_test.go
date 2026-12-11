package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestGradientEditor_StartSwatchPaintsItsColour is the regression for the
// invisible GradientEditor start/end swatches: each stop swatch is a bare
// BaseWidget whose look comes only from SetDerivedStyle, and BaseWidget.Draw
// painted from the explicit style alone — so the swatches reserved their space
// and painted nothing.
func TestGradientEditor_StartSwatchPaintsItsColour(t *testing.T) {
	applyDefaultTheme(t)
	start := color.RGBA{R: 0xe4, G: 0x2c, B: 0x1a, A: 0xff}
	end := color.RGBA{R: 0x1a, G: 0x3c, B: 0xe4, A: 0xff}

	g := NewGradientEditor("ge-swatch")
	g.SetGradient(render.Gradient{Start: start, End: end, Direction: "vertical"})
	bounds := render.Rect{X: 0, Y: 0, W: 400, H: 300}
	g.Measure(render.Constraints{MaxW: bounds.W, MaxH: bounds.H})
	g.Layout(bounds)

	check := func(name string, sw interface{ Bounds() render.Rect }, want color.RGBA, surf *canvas.CPUSurface) {
		t.Helper()
		sb := sw.Bounds()
		if sb.W <= 2 || sb.H <= 2 {
			t.Fatalf("%s swatch bounds not laid out: %+v", name, sb)
		}
		if got := surf.Image().RGBAAt(sb.X+sb.W/2, sb.Y+sb.H/2); got != want {
			t.Errorf("%s swatch centre pixel = %v, want %v", name, got, want)
		}
	}

	s := canvas.NewCPUSurface(bounds.W, bounds.H)
	g.Draw(s)
	check("start", g.startSw, start, s)
	check("end", g.endSw, end, s)
}
