// External test package: these need a real built theme, and themes
// imports theme.
package theme_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// String and ParseColorValue must be exact inverses for both halves of the
// model — a palette selection and a custom color.
func TestColorValueRoundTrip(t *testing.T) {
	withLightTheme(t)

	cases := []struct {
		name string
		in   theme.ColorValue
	}{
		{"token", theme.TokenColor(theme.ColorPrimary)},
		{"token with a spelled-out name", theme.TokenColor(theme.ColorSurfaceHighest)},
		{"opaque literal", theme.LiteralColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff})},
		// The regression that motivated the canonical codec: a 6-digit form
		// silently dropped alpha, so a translucent color survived a write and
		// died on the next read.
		{"translucent literal", theme.LiteralColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x80})},
		{"fully transparent literal", theme.LiteralColor(color.RGBA{})},
	}
	for _, c := range cases {
		s := c.in.String()
		got, ok := theme.ParseColorValue(s)
		if !ok {
			t.Errorf("%s: ParseColorValue(%q) reported not-ok", c.name, s)
			continue
		}
		if got != c.in {
			t.Errorf("%s: round trip via %q gave %+v, want %+v", c.name, s, got, c.in)
		}
	}
}

// A token-bound value must resolve to the same color as the token itself, and
// must follow a theme swap — that is the whole point of storing the token
// rather than the resolved number.
func TestColorValueTokenFollowsTheme(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	v := theme.TokenColor(theme.ColorPrimary)

	theme.SetTheme(themes.Light())
	light := v.Resolve(theme.Active().Tokens)
	if light != theme.Active().Tokens.Primary {
		t.Fatalf("light: resolved %v, want Primary %v", light, theme.Active().Tokens.Primary)
	}

	theme.SetTheme(themes.Dark())
	dark := v.Resolve(theme.Active().Tokens)
	if dark != theme.Active().Tokens.Primary {
		t.Fatalf("dark: resolved %v, want Primary %v", dark, theme.Active().Tokens.Primary)
	}
	if light == dark {
		t.Error("Primary resolved identically in light and dark; the test proves nothing")
	}

	// A literal, by contrast, must NOT move with the theme.
	lit := theme.LiteralColor(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	if got := lit.Resolve(theme.Active().Tokens); got != lit.Literal {
		t.Errorf("literal resolved to %v, want its own value %v", got, lit.Literal)
	}
}

// Values persisted in the display-name spelling must load unchanged and
// normalise to the canonical token, so old data upgrades on the next save.
func TestParseColorValueNormalisesDisplayNameSpelling(t *testing.T) {
	withLightTheme(t)

	legacy := theme.EncodeColorRef(theme.ThemePaletteName, "Surface Dim")
	got, ok := theme.ParseColorValue(legacy)
	if !ok {
		t.Fatalf("ParseColorValue(%q) reported not-ok", legacy)
	}
	if want := theme.TokenColor(theme.ColorSurfaceDim); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	// ...and re-saving emits the canonical spelling.
	if canon := got.String(); canon != theme.RefForToken(theme.ColorSurfaceDim) {
		t.Errorf("re-save produced %q, want the canonical token spelling", canon)
	}
}

// A 6-digit literal already on disk keeps its meaning (opaque), and re-saving
// widens it to the alpha-carrying form.
func TestParseColorValueAcceptsSixDigitLiteral(t *testing.T) {
	withLightTheme(t)

	got, ok := theme.ParseColorValue("#123456")
	if !ok {
		t.Fatal("6-digit literal must parse")
	}
	want := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	if got.Literal != want {
		t.Errorf("got %v, want %v (6-digit must mean opaque)", got.Literal, want)
	}
	if s := got.String(); s != "#123456ff" {
		t.Errorf("re-save produced %q, want the 8-digit form", s)
	}
}

func TestParseColorValueRejectsGarbage(t *testing.T) {
	withLightTheme(t)

	for _, s := range []string{
		"",
		"Primary", // a bare swatch name is ambiguous with a literal
		"#12345",  // wrong digit count
		"#zzzzzz", // not hex
		theme.EncodeColorRef(theme.ThemePaletteName, "No Such Swatch"),
		theme.EncodeColorRef("NoSuchPalette", "Primary"),
	} {
		if v, ok := theme.ParseColorValue(s); ok {
			t.Errorf("ParseColorValue(%q) = %+v, want not-ok", s, v)
		}
	}
}

// The constructors exist to keep the "at most one half carries the intent"
// invariant that a hand-written struct literal can violate.
func TestColorValueConstructorsAreExclusive(t *testing.T) {
	if v := theme.TokenColor(theme.ColorPrimary); !v.IsToken() || v.Literal != (color.RGBA{}) {
		t.Errorf("TokenColor left a literal set: %+v", v)
	}
	if v := theme.LiteralColor(color.RGBA{R: 1, A: 0xff}); v.IsToken() {
		t.Errorf("LiteralColor left a token set: %+v", v)
	}
}

func TestColorValueForColor(t *testing.T) {
	tk := withLightTheme(t)
	if v := theme.ColorValueForColor(tk.Primary); !v.IsToken() || v.Token != theme.ColorPrimary {
		t.Errorf("Primary color -> %+v, want the Primary token", v)
	}
	custom := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	if v := theme.ColorValueForColor(custom); v.IsToken() || v.Literal != custom {
		t.Errorf("custom color -> %+v, want a literal", v)
	}
}
