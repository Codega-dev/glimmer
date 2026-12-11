package core

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSetStyle_TokenBindingTracksTheme verifies a Style whose *Token field names
// a theme token resolves to the live token value, re-resolves on SetTheme, and
// stops re-resolving once the widget is unmounted.
func TestSetStyle_TokenBindingTracksTheme(t *testing.T) {
	c1 := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c1}})

	w := NewBaseWidget("w")
	w.SetStyle(&render.Style{BackgroundColorToken: theme.EncodeColorRef(theme.ThemePaletteName, "Primary")})

	if got := w.Style().BackgroundColor; got == nil || *got != c1 {
		t.Fatalf("initial bind = %v, want %v", got, c1)
	}

	// A live theme swap re-resolves the bound background.
	c2 := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c2}})
	if got := w.Style().BackgroundColor; got == nil || *got != c2 {
		t.Fatalf("after SetTheme bind = %v, want %v", got, c2)
	}

	// After unmount the binding is cancelled: further theme swaps don't touch it.
	FireUnmount(w)
	c3 := color.RGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c3}})
	if got := w.Style().BackgroundColor; got == nil || *got != c2 {
		t.Fatalf("after unmount bind = %v, want it to stay %v", got, c2)
	}
}

// TestBindColor_TracksThemeAndCancels covers the widget-property binding path.
func TestBindColor_TracksThemeAndCancels(t *testing.T) {
	c1 := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c1}})

	var seen color.RGBA
	w := NewBaseWidget("w")
	w.BindColor(func(c color.RGBA) { seen = c }, theme.EncodeColorRef(theme.ThemePaletteName, "Primary"))
	if seen != c1 {
		t.Fatalf("BindColor initial apply = %v, want %v", seen, c1)
	}

	c2 := color.RGBA{R: 0x90, G: 0xa0, B: 0xb0, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c2}})
	if seen != c2 {
		t.Fatalf("BindColor after SetTheme = %v, want %v", seen, c2)
	}

	FireUnmount(w)
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: color.RGBA{A: 0xff}}})
	if seen != c2 {
		t.Fatalf("BindColor fired after unmount: got %v, want it to stay %v", seen, c2)
	}
}
