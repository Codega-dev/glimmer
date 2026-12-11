package theme

import (
	"image/color"
	"testing"
)

// TestRolePalette_FollowsActiveTokens confirms the built-in palette is generated
// from the active theme's tokens (no hand-maintained duplicate).
func TestRolePalette_FollowsActiveTokens(t *testing.T) {
	prev := Active()
	t.Cleanup(func() { SetTheme(prev) })

	th := *prev // copy so we don't mutate the shared theme in place
	th.Tokens.Primary = color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	SetTheme(&th)

	p := RolePalette()
	if p.Name != ThemePaletteName {
		t.Errorf("RolePalette name = %q, want %q", p.Name, ThemePaletteName)
	}
	if len(p.Swatches) == 0 || p.Swatches[0].Color != th.Tokens.Primary {
		t.Errorf("first swatch should be the active Primary %v, got %+v", th.Tokens.Primary, p.Swatches)
	}
}

// TestRolePalette_FallsBackWhenEmpty: with no theme loaded (Primary alpha 0) the
// palette still returns a usable named set.
func TestRolePalette_FallsBackWhenEmpty(t *testing.T) {
	prev := Active()
	t.Cleanup(func() { SetTheme(prev) })
	SetTheme(&Theme{}) // zero value → Tokens.Primary.A == 0

	p := RolePalette()
	if len(p.Swatches) == 0 {
		t.Fatal("fallback palette should be non-empty")
	}
	for _, s := range p.Swatches {
		if s.Color.A == 0 {
			t.Errorf("fallback swatch %q is transparent", s.Name)
		}
	}
}

// TestPaletteRegistry_RegisterAndUnregister exercises a custom palette appearing
// in Palettes() after the built-in Theme palette, and being removable.
func TestPaletteRegistry_RegisterAndUnregister(t *testing.T) {
	const name = "test-chart-palette"
	t.Cleanup(func() { UnregisterPalette(name) })

	chart := Palette{Name: "Chart", Swatches: []Swatch{
		{Name: "S1", Color: color.RGBA{R: 0xff, A: 0xff}},
	}}
	RegisterPalette(name, func() Palette { return chart })

	all := Palettes()
	if len(all) == 0 || all[0].Name != ThemePaletteName {
		t.Fatalf("Theme palette should be first, got %+v", all)
	}
	found := false
	for _, p := range all {
		if p.Name == "Chart" && len(p.Swatches) == 1 {
			found = true
		}
	}
	if !found {
		t.Errorf("registered chart palette not found in Palettes(): %+v", all)
	}

	if got, ok := PaletteByName(name); !ok || got.Name != "Chart" {
		t.Errorf("PaletteByName(%q) = %+v,%v", name, got, ok)
	}

	UnregisterPalette(name)
	if _, ok := PaletteByName(name); ok {
		t.Errorf("palette %q should be gone after UnregisterPalette", name)
	}
}

// TestPaletteRegistry_ThemeNotRemovable guards the built-in palette.
func TestPaletteRegistry_ThemeNotRemovable(t *testing.T) {
	UnregisterPalette(ThemePaletteName)
	if _, ok := PaletteByName(ThemePaletteName); !ok {
		t.Error("Theme palette must not be removable")
	}
}
