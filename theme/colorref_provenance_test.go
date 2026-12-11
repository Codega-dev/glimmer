// This file is an EXTERNAL test package on purpose: these tests need a real
// built theme, and themes imports theme, so an internal test
// could not load one without an import cycle. Everything exercised here is
// exported API.
package theme_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// withLightTheme installs a real theme for the duration of the test.
func withLightTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

// RolePalette is a hand-curated subset of a generated token set, so it can drift
// silently: a renamed or removed token, or a swatch wired to the wrong token,
// would still compile. Every Theme swatch must therefore carry a Token that
// resolves to exactly the color the swatch shows.
func TestRolePaletteTokenProvenance(t *testing.T) {
	tk := withLightTheme(t)
	for _, sw := range theme.RolePalette().Swatches {
		if sw.Token == "" {
			t.Errorf("swatch %q has no Token; the theme palette is token-derived", sw.Name)
			continue
		}
		got, ok := sw.Token.Resolve(tk)
		if !ok {
			t.Errorf("swatch %q: token %q does not resolve", sw.Name, sw.Token)
			continue
		}
		if got != sw.Color {
			t.Errorf("swatch %q: token %q resolves to %v, but the swatch shows %v — wired to the wrong token",
				sw.Name, sw.Token, got, sw.Color)
		}
	}
}

// A swatch is addressable by either spelling: its display Name ("Surface
// Dim") or its ColorToken ("SurfaceDim"). This is what stops the two
// vocabularies from being disjoint, and it keeps refs already persisted in
// display-name form resolving.
func TestResolveColorRefAcceptsBothSpellings(t *testing.T) {
	tk := withLightTheme(t)
	want := tk.SurfaceDim

	byName, ok := theme.ResolveColorRef(theme.EncodeColorRef(theme.ThemePaletteName, "Surface Dim"))
	if !ok || byName != want {
		t.Errorf("display-name ref: got %v ok=%v, want %v", byName, ok, want)
	}
	byToken, ok := theme.ResolveColorRef(theme.RefForToken(theme.ColorSurfaceDim))
	if !ok || byToken != want {
		t.Errorf("token ref: got %v ok=%v, want %v", byToken, ok, want)
	}

	// And the ref -> token direction recovers provenance for both spellings.
	for _, ref := range []string{
		theme.EncodeColorRef(theme.ThemePaletteName, "Surface Dim"),
		theme.RefForToken(theme.ColorSurfaceDim),
	} {
		if tok, ok := theme.TokenForRef(ref); !ok || tok != theme.ColorSurfaceDim {
			t.Errorf("TokenForRef(%q) = %q ok=%v, want %q", ref, tok, ok, theme.ColorSurfaceDim)
		}
	}
}

// TokenForColor must recover provenance for tokens OUTSIDE the curated palette —
// a resolved style routinely holds one (a button's Elevated fill is
// SurfaceLow, which RolePalette does not offer).
func TestTokenForColorCoversNonPaletteTokens(t *testing.T) {
	tk := withLightTheme(t)

	if got, ok := theme.TokenForColor(tk.Primary); !ok || got != theme.ColorPrimary {
		t.Errorf("TokenForColor(Primary) = %q ok=%v, want %q", got, ok, theme.ColorPrimary)
	}
	// SurfaceLow is deliberately absent from RolePalette.
	for _, sw := range theme.RolePalette().Swatches {
		if sw.Token == theme.ColorSurfaceLow {
			t.Fatal("test premise broken: SurfaceLow is now in RolePalette")
		}
	}
	if got, ok := theme.TokenForColor(tk.SurfaceLow); !ok || got != theme.ColorSurfaceLow {
		t.Errorf("TokenForColor(SurfaceLow) = %q ok=%v, want %q", got, ok, theme.ColorSurfaceLow)
	}
}

// A reference to a valid theme token that is NOT one of RolePalette's curated
// swatches must still resolve (the palette is the pickable subset, not the set
// of valid references). This is exactly the case a deep-copy snapshot hits when
// it binds a token like OnPrimary that no swatch lists.
func TestResolveColorRefResolvesNonPaletteToken(t *testing.T) {
	tk := withLightTheme(t)

	// OnPrimary is a real token but not a RolePalette swatch.
	for _, sw := range theme.RolePalette().Swatches {
		if sw.Token == theme.ColorOnPrimary {
			t.Fatal("test premise broken: OnPrimary is now a RolePalette swatch")
		}
	}
	ref := theme.RefForToken(theme.ColorOnPrimary)
	got, ok := theme.ResolveColorRef(ref)
	if !ok || got != tk.OnPrimary {
		t.Errorf("ResolveColorRef(%q) = %v ok=%v, want OnPrimary %v", ref, got, ok, tk.OnPrimary)
	}
	if tok, ok := theme.TokenForRef(ref); !ok || tok != theme.ColorOnPrimary {
		t.Errorf("TokenForRef(%q) = %q ok=%v, want %q", ref, tok, ok, theme.ColorOnPrimary)
	}
	// A bogus name in the Theme palette must still fail.
	if _, ok := theme.ResolveColorRef(theme.EncodeColorRef(theme.ThemePaletteName, "NotAToken")); ok {
		t.Error("a non-token name must not resolve")
	}
}

// An unknown ref and a literal must not masquerade as tokens.
func TestTokenLookupsRejectNonTokens(t *testing.T) {
	withLightTheme(t)

	if _, ok := theme.ResolveColorRef("#FF0000"); ok {
		t.Error("a literal hex must not resolve as a color ref")
	}
	if _, ok := theme.TokenForRef(theme.EncodeColorRef(theme.ThemePaletteName, "No Such Swatch")); ok {
		t.Error("an unknown swatch must not report a token")
	}
	// A deliberately off-palette color no token holds.
	if _, ok := theme.TokenForColor(color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}); ok {
		t.Error("a color matching no token must report ok=false")
	}
}
