package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// gradientRender lays w out in a width x height rect and paints it on the CPU
// rasterizer, the test-truth backend.
func gradientRender(w core.Widget, width, height int) *image.RGBA {
	w.Measure(render.Constraints{MaxW: width, MaxH: height})
	w.Layout(render.Rect{X: 0, Y: 0, W: width, H: height})
	s := canvas.NewCPUSurface(width, height)
	w.Draw(s)
	return s.Image()
}

// gradientPixelsDiffer reports the first pixel where two renders differ.
func gradientPixelsDiffer(a, b *image.RGBA) (int, int, bool) {
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// gradientChannelDiff is the largest per-channel difference between two
// colours, alpha included.
func gradientChannelDiff(a, b [4]uint8) int {
	d := 0
	for i := 0; i < 4; i++ {
		v := int(a[i]) - int(b[i])
		if v < 0 {
			v = -v
		}
		if v > d {
			d = v
		}
	}
	return d
}

// TestContainerGradientFollowsTheme: a Container whose FillGradient stops are
// all bound to theme.ColorPrimary paints the light theme's Primary at its
// centre, and after theme.SetTheme(themes.Dark()) the dark theme's (CPU
// render).
func TestContainerGradientFollowsTheme(t *testing.T) {
	theme.SetTheme(themes.Light())
	c := inputs.NewContainer("grad-theme")
	c.SetVariant(theme.ContainerFilled)
	c.FillGradient = theme.GradientValue{
		Angle: 90,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
			{Offset: 1, Color: theme.TokenColor(theme.ColorPrimary)},
		},
	}

	const w, h = 120, 80
	light := gradientRender(c, w, h)
	wantLight := theme.Active().Tokens.Primary
	if got := light.RGBAAt(w/2, h/2); got != wantLight {
		t.Errorf("light centre = %v, want light Primary %v", got, wantLight)
	}

	theme.SetTheme(themes.Dark())
	// Redraw the same widget: a live theme switch repaints the tree, and the
	// gradient resolves its token-bound stops against the active tokens again,
	// so the switch lands without rebuilding the widget.
	c.Repaint()
	dark := gradientRender(c, w, h)
	wantDark := theme.Active().Tokens.Primary
	if got := dark.RGBAAt(w/2, h/2); got != wantDark {
		t.Errorf("dark centre = %v, want dark Primary %v", got, wantDark)
	}
	if wantLight == wantDark {
		t.Fatalf("light and dark Primary tokens are identical (%v); the test cannot tell them apart", wantLight)
	}
}

// TestContainerFillWithoutGradientUnchanged: a Container with a zero
// FillGradient, and one with a single stop, renders byte-identical to a
// Container that never set the field.
func TestContainerFillWithoutGradientUnchanged(t *testing.T) {
	theme.SetTheme(themes.Light())

	build := func(name string) *inputs.Container {
		c := inputs.NewContainer(name)
		c.SetVariant(theme.ContainerFilled)
		c.Fill = theme.TokenColor(theme.ColorSurfaceHigh)
		return c
	}

	never := gradientRender(build("grad-never"), 120, 80)

	zero := build("grad-zero")
	zero.FillGradient = theme.GradientValue{}
	if x, y, differ := gradientPixelsDiffer(never, gradientRender(zero, 120, 80)); differ {
		t.Fatalf("zero FillGradient differs from unset at (%d,%d): got %v, want %v", x, y, gradientRender(zero, 120, 80).RGBAAt(x, y), never.RGBAAt(x, y))
	}

	one := build("grad-one")
	one.FillGradient = theme.GradientValue{
		Angle: 45,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
		},
	}
	if x, y, differ := gradientPixelsDiffer(never, gradientRender(one, 120, 80)); differ {
		t.Fatalf("single-stop FillGradient differs from unset at (%d,%d): got %v, want %v", x, y, gradientRender(one, 120, 80).RGBAAt(x, y), never.RGBAAt(x, y))
	}
}

// TestCardFillGradient: a Card (which embeds *Container, so FillGradient is
// promoted to it) with a two-stop horizontal FillGradient shows the first
// colour at its left edge and the second at its right, within 3 per channel.
func TestCardFillGradient(t *testing.T) {
	theme.SetTheme(themes.Light())

	card := inputs.NewCard("grad-card")
	card.SetCardVariant(inputs.CardFilled)
	card.FillGradient = theme.GradientValue{
		Angle: 90,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
			{Offset: 1, Color: theme.TokenColor(theme.ColorSurface)},
		},
	}

	const w, h = 200, 100
	img := gradientRender(card, w, h)
	tok := theme.Active().Tokens
	wantLeft := tok.Primary
	wantRight := tok.Surface
	mid := h / 2

	to4 := func(c interface {
		RGBA() (uint32, uint32, uint32, uint32)
	}) [4]uint8 {
		r, g, b, a := c.RGBA()
		return [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
	}
	left := to4(img.RGBAAt(0, mid))
	right := to4(img.RGBAAt(w-1, mid))
	if d := gradientChannelDiff(left, to4(wantLeft)); d > 3 {
		t.Errorf("left edge = %v, want Primary %v (diff %d > 3)", left, to4(wantLeft), d)
	}
	if d := gradientChannelDiff(right, to4(wantRight)); d > 3 {
		t.Errorf("right edge = %v, want Surface %v (diff %d > 3)", right, to4(wantRight), d)
	}
}
