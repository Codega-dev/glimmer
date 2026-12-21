package uml_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/uml"
)

// overOpaque lays c, with its alpha, over an opaque backdrop.
func overOpaque(c, back color.RGBA) color.RGBA {
	a := float64(c.A) / 255
	mix := func(f, b uint8) uint8 { return uint8(math.Round(float64(f)*a + float64(b)*(1-a))) }
	return color.RGBA{R: mix(c.R, back.R), G: mix(c.G, back.G), B: mix(c.B, back.B), A: 255}
}

// TestFigureClassOutlineReadsOnAPackage: a class box's hairline reads against
// the package fill it sits on, and the box fill is the diagram node's, in both
// themes. The package fill is the Graph's container chrome (Surface at 0xc0)
// over the canvas (SurfaceDim).
func TestFigureClassOutlineReadsOnAPackage(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		theme.SetTheme(th)
		tk := theme.Active().Tokens
		pkg := overOpaque(render.WithAlpha(tk.Surface, 0xc0), tk.SurfaceDim)
		if got := render.ContrastRatio(tk.Outline, pkg); got < 3 {
			t.Errorf("%s: class outline against the package fill is %.2f:1, want at least 3:1", name, got)
		}
		d := uml.NewDiagram("d")
		d.SetReadOnly(true)
		_ = d.AddClass(uml.ClassNode{NodeID: "B", Name: "Dog"})
		card, ok := d.Graph().Node("B").Widget.(*inputs.Container)
		if !ok {
			t.Fatalf("%s: a class is %T, want the card container", name, d.Graph().Node("B").Widget)
		}
		if got := card.EffectiveFill(); got != tk.SurfaceHigh {
			t.Errorf("%s: class fill %v, want the node fill %v", name, got, tk.SurfaceHigh)
		}
		if card.BorderWidth.Literal != 1 || card.BorderColor.Resolve(tk) != tk.Outline {
			t.Errorf("%s: class outline %v wide in %v, want a hairline in Outline", name, card.BorderWidth.Literal, card.BorderColor.Resolve(tk))
		}
	}
}
