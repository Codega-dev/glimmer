// This file is an EXTERNAL test package on purpose: the resolve tests need a
// real built theme, and themes imports theme, so an internal test could not
// load one without an import cycle. Everything exercised here is exported
// API.
package theme_test

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestGradientValueRoundTrip: every shape of value a field carries survives
// the storage form — String writes it, ParseGradientValue reads it back
// unchanged. A value with no stops stores as the empty string and parses to
// the zero value.
func TestGradientValueRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		v    theme.GradientValue
	}{
		{"token-bound three stops", theme.GradientValue{
			Angle: 45,
			Stops: []theme.GradientStopValue{
				{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
				{Offset: 0.5, Color: theme.TokenColor(theme.ColorPrimary), Opacity: 0.5},
				{Offset: 1, Color: theme.TokenColor(theme.ColorSurface)},
			},
		}},
		{"literal with opacity", theme.GradientValue{
			Angle: 90,
			Stops: []theme.GradientStopValue{
				{Offset: 0, Color: theme.LiteralColor(color.RGBA{R: 0xff, G: 0x2c, B: 0x04, A: 0xff})},
				{Offset: 1, Color: theme.LiteralColor(color.RGBA{R: 0x1a, G: 0x2b, B: 0x3c, A: 0xff}), Opacity: theme.OpacityTransparent},
			},
		}},
		{"one stop", theme.GradientValue{
			Angle: 180,
			Stops: []theme.GradientStopValue{
				{Offset: 0.25, Color: theme.TokenColor(theme.ColorError), Opacity: 0.75},
			},
		}},
		{"zero", theme.GradientValue{}},
	}
	for _, tc := range cases {
		s := tc.v.String()
		got, ok := theme.ParseGradientValue(s)
		if !ok {
			t.Errorf("%s: ParseGradientValue(%q) refused", tc.name, s)
			continue
		}
		if !reflect.DeepEqual(got, tc.v) {
			t.Errorf("%s: %q round-tripped to %+v", tc.name, s, got)
		}
	}
}

// TestGradientValueParseRejects: a malformed string, an unknown colour and a
// non-finite number must not decode.
func TestGradientValueParseRejects(t *testing.T) {
	for _, s := range []string{
		"45deg;nope 0",       // unknown colour
		"NaNdeg;#ff0000ff 0", // non-finite angle
		"45deg;#ff0000ff",    // stop without an offset
	} {
		if v, ok := theme.ParseGradientValue(s); ok {
			t.Errorf("ParseGradientValue(%q) = %+v, true; want false", s, v)
		}
	}
}

// TestGradientValueResolve: token-bound stops resolve per theme, and Opacity
// scales the resolved alpha — 0 (and every negative) stays opaque, anything
// at or above 1 is full.
func TestGradientValueResolve(t *testing.T) {
	light := themes.Light().Tokens
	dark := themes.Dark().Tokens
	if light.Primary == dark.Primary {
		t.Fatal("light and dark share a Primary; the per-theme check below proves nothing")
	}
	v := theme.GradientValue{
		Angle: 90,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
			{Offset: 1, Color: theme.TokenColor(theme.ColorPrimary)},
		},
	}
	for name, tk := range map[string]theme.Tokens{"light": light, "dark": dark} {
		g := v.Resolve(tk)
		if g.Angle != 90 || len(g.Stops) != 2 {
			t.Fatalf("%s: Resolve gave %+v, want Angle 90 and two stops", name, g)
		}
		for _, s := range g.Stops {
			if s.Color != tk.Primary {
				t.Errorf("%s: stop resolved to %v, want the theme's Primary %v", name, s.Color, tk.Primary)
			}
		}
	}
	ov := theme.GradientValue{
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.LiteralColor(color.RGBA{R: 0x40, G: 0x80, B: 0xc0, A: 200}), Opacity: 0.5},
			{Offset: 0.5, Color: theme.TokenColor(theme.ColorPrimary), Opacity: -1},
			{Offset: 1, Color: theme.TokenColor(theme.ColorPrimary), Opacity: 2},
		},
	}
	g := ov.Resolve(light)
	if g.Stops[0].Color.A != 100 {
		t.Errorf("Opacity 0.5 gave alpha %d, want half of 200: 100", g.Stops[0].Color.A)
	}
	if g.Stops[1].Color != light.Primary {
		t.Errorf("Opacity -1 gave %v, want opaque %v", g.Stops[1].Color, light.Primary)
	}
	if g.Stops[2].Color != light.Primary {
		t.Errorf("Opacity 2 gave %v, want full %v", g.Stops[2].Color, light.Primary)
	}
}

// TestGradientValueFor: an edited gradient maps back to the value it came
// from. Untouched stops keep their token binding and exact Opacity; fresh
// stops recover the token binding where one exists and take their Opacity
// from the alpha; a transparent stop never turns opaque.
func TestGradientValueFor(t *testing.T) {
	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prevTheme) })
	tk := theme.Active().Tokens

	recipe := theme.GradientValue{
		Angle: 90,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorSurface), Opacity: 1},
			{Offset: 1, Color: theme.TokenColor(theme.ColorSurface), Opacity: theme.OpacityTransparent},
		},
	}
	if got := theme.GradientValueFor(recipe.Resolve(tk), recipe); !reflect.DeepEqual(got, recipe) {
		t.Errorf("an unchanged edge-fade did not map back: %+v", got)
	}

	half := theme.GradientValue{
		Angle: 45,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary), Opacity: 0.5},
			{Offset: 1, Color: theme.TokenColor(theme.ColorPrimary)},
		},
	}
	if got := theme.GradientValueFor(half.Resolve(tk), half); !reflect.DeepEqual(got, half) {
		t.Errorf("a stop at Opacity 0.5 did not map back: %+v", got)
	}

	shorthand := theme.GradientValueFor(render.Gradient{
		Direction: "horizontal",
		Start:     color.RGBA{R: 0xff, G: 0x0d, B: 0x13, A: 0xff},
		End:       color.RGBA{R: 0x1a, G: 0x2b, B: 0x3c, A: 0xff},
	}, theme.GradientValue{})
	if shorthand.Angle != 90 || len(shorthand.Stops) != 2 ||
		shorthand.Stops[0].Offset != 0 || shorthand.Stops[1].Offset != 1 {
		t.Errorf("horizontal shorthand gave %+v, want Angle 90 and stops at 0 and 1", shorthand)
	}
	vertical := theme.GradientValueFor(render.Gradient{
		Start: color.RGBA{R: 0xff, G: 0x0d, B: 0x13, A: 0xff},
		End:   color.RGBA{R: 0x1a, G: 0x2b, B: 0x3c, A: 0xff},
	}, theme.GradientValue{})
	if vertical.Angle != 180 {
		t.Errorf("vertical shorthand gave Angle %v, want 180", vertical.Angle)
	}

	primaryStop := theme.GradientValueFor(render.Gradient{
		Stops: []render.GradientStop{
			{Offset: 0, Color: tk.Primary},
			{Offset: 1, Color: tk.Primary},
		},
	}, theme.GradientValue{})
	for i, s := range primaryStop.Stops {
		if s.Color != theme.TokenColor(theme.ColorPrimary) {
			t.Errorf("stop %d equal to the active Primary mapped to %+v, want TokenColor(ColorPrimary)", i, s.Color)
		}
	}

	faded := theme.GradientValueFor(render.Gradient{
		Stops: []render.GradientStop{
			{Offset: 0, Color: color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0}},
			{Offset: 0.5, Color: color.RGBA{R: 0x77, G: 0x88, B: 0x99, A: 128}},
			{Offset: 1, Color: color.RGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff}},
		},
	}, theme.GradientValue{})
	if faded.Stops[0].Opacity != theme.OpacityTransparent {
		t.Errorf("alpha 0 gave Opacity %v, want OpacityTransparent", faded.Stops[0].Opacity)
	}
	want := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	if faded.Stops[0].Color.Resolve(tk) != want {
		t.Errorf("alpha 0 gave colour %+v, want it resolving to the opaque %v", faded.Stops[0].Color, want)
	}
	if faded.Stops[1].Opacity != float64(128)/255 {
		t.Errorf("alpha 128 gave Opacity %v, want 128/255", faded.Stops[1].Opacity)
	}
	if faded.Stops[2].Opacity != 0 {
		t.Errorf("alpha 255 gave Opacity %v, want 0 (opaque)", faded.Stops[2].Opacity)
	}

	edited := recipe.Resolve(tk)
	edited.Stops[0].Offset = 0.5
	moved := theme.GradientValueFor(edited, recipe)
	if moved.Stops[1].Opacity != theme.OpacityTransparent {
		t.Errorf("the unmoved stop gave Opacity %v, want it kept at OpacityTransparent", moved.Stops[1].Opacity)
	}
	if moved.Stops[1].Color != recipe.Stops[1].Color {
		t.Errorf("the unmoved stop gave colour %+v, want its Surface binding kept", moved.Stops[1].Color)
	}
	if moved.Stops[0].Opacity != 0 {
		t.Errorf("the moved stop gave Opacity %v, want the fresh 0 (its alpha was opaque)", moved.Stops[0].Opacity)
	}
}
