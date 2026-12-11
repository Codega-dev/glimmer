package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	gtheme "github.com/ricochet2200/glimmer/theme"
)

// TestButton_OverrideSurvivesThemeSwap: a per-instance HoverStyle override wins
// over the variant's resolved background, and the un-overridden slots (here the
// Filled variant's Hover TextColor = OnPrimary) fall through to whatever theme is
// active — tracking a live theme swap. Button now computes its base variant
// styles from tokens (buttonStylesForVariant), so the two themes differ only in
// OnPrimary to make the fall-through observable. (The themes package can't be
// imported here — it would close an import cycle through inputs — so the themes
// are hand-built theme.Theme values carrying just the tokens the button reads.)
func TestButton_OverrideSurvivesThemeSwap(t *testing.T) {
	saved := gtheme.Active()
	defer gtheme.SetTheme(saved)

	rgba := func(r, g, b uint8) *color.RGBA {
		c := color.RGBA{R: r, G: g, B: b, A: 0xff}
		return &c
	}
	mk := func(onPrimary color.RGBA) *gtheme.Theme {
		return &gtheme.Theme{Tokens: gtheme.Tokens{
			SpacingBase:    4,
			Primary:        color.RGBA{R: 0x30, G: 0x30, B: 0x30, A: 0xff},
			OnPrimary:      onPrimary,
			Surface:        color.RGBA{R: 0xf3, G: 0xef, B: 0xf7, A: 0xff},
			SurfaceHighest: color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
			OnSurface:      color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
		}}
	}
	themeA := mk(color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	themeB := mk(color.RGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff})

	gtheme.SetTheme(themeA)
	btn := NewButton("b", "x")
	btn.SetVariant(gtheme.ButtonFilled)
	btn.HoverStyle = &render.Style{BackgroundColor: rgba(0xff, 0x00, 0x00)} // custom red bg
	btn.rebuildResolvedStyles()

	if btn.rHover.BackgroundColor == nil || btn.rHover.BackgroundColor.R != 0xff {
		t.Fatalf("override should win on background, got %+v", btn.rHover.BackgroundColor)
	}
	if btn.rHover.TextColor == nil || *btn.rHover.TextColor != themeA.Tokens.OnPrimary {
		t.Fatalf("themeA TextColor (OnPrimary) should fall through, got %+v", btn.rHover.TextColor)
	}

	// NewButton installs no theme-change hook: resolveVisualStyle rebuilds
	// lazily whenever resolvedFor != theme.Active(), so an explicit rebuild
	// call (standing in for the next draw/layout pass) is what picks up the
	// swap here, and the fall-through TextColor tracks themeB while the
	// override holds.
	gtheme.SetTheme(themeB)
	btn.rebuildResolvedStyles()
	if btn.rHover.BackgroundColor == nil || btn.rHover.BackgroundColor.R != 0xff {
		t.Fatalf("override should still win after swap, got %+v", btn.rHover.BackgroundColor)
	}
	if btn.rHover.TextColor == nil || *btn.rHover.TextColor != themeB.Tokens.OnPrimary {
		t.Fatalf("themeB TextColor should fall through after swap, got %+v", btn.rHover.TextColor)
	}
}
