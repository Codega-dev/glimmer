package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installOptionIconTheme installs the Card-test token set plus the bundled
// material icon set, so per-option icons resolve while geometry matches the
// other Card tests (same Space grid).
func installOptionIconTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	surface := color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Icons: theme.IconProvider(material.Set),
		Tokens: theme.Tokens{
			Primary:          color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
			OnPrimary:        on,
			OnSurface:        on,
			OnSurfaceVariant: on,
			OutlineVariant:   on,
			SurfaceLow:       surface,
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestCardOptionIconShiftsTitle covers the Card-mode OptionIcons slot: an
// option with an icon paints ink in its icon box, its title (and so its
// measured width) shifts right by the icon plus the label gap, and an option
// without an icon is untouched.
func TestCardOptionIconShiftsTitle(t *testing.T) {
	installOptionIconTheme(t)
	tok := theme.Active().Tokens
	shift := tok.Space(theme.IconUnitSm) + tok.Space(theme.IconLabelGapUnits)

	plain := newRadioCard(t, []string{"Alpha", "Alpha"})
	with := newRadioCard(t, []string{"Alpha", "Alpha"})
	with.OptionIcons = []string{"bolt", ""}
	if got := with.Measure(render.Constraints{}).W - plain.Measure(render.Constraints{}).W; got != shift {
		t.Fatalf("icon Measure width grew by %d, want icon shift %d", got, shift)
	}

	sz := with.Measure(render.Constraints{})
	with.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	with.Draw(surf)
	img := surf.Image()
	bg := tok.SurfaceLow
	ink := func(x, y int) bool { return img.RGBAAt(x, y) != bg }

	size := tok.Space(theme.IconUnitSm)
	textX := with.cardPad() + with.outerD() + tok.Space(2)
	baseH := with.cardBaseTileHeight()
	titleTop := func(i int) int {
		return with.cardTileTop(i) + (baseH-render.UITextHeight)/2
	}

	// Ink exists in option 0's icon box (the title-line band at textX).
	found := false
	for y := titleTop(0); y < titleTop(0)+render.UITextHeight && !found; y++ {
		for x := textX; x < textX+size; x++ {
			if ink(x, y) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no ink in option 0's icon box")
	}

	// Leftmost title ink per option: option 0 starts shift right of option 1.
	// Both options share one label so glyph side bearings cancel out of the
	// comparison.
	leftmost := func(i, fromX int) int {
		top := titleTop(i)
		for x := fromX; x < sz.W; x++ {
			for y := top; y < top+render.UITextHeight; y++ {
				if ink(x, y) {
					return x
				}
			}
		}
		return -1
	}
	x0 := leftmost(0, textX+shift)
	x1 := leftmost(1, textX)
	if x0 < 0 || x1 < 0 {
		t.Fatalf("title ink not found: option 0 at %d, option 1 at %d", x0, x1)
	}
	if x0-x1 != shift {
		t.Errorf("option 0 title ink starts at %d, option 1 at %d: shift %d, want %d", x0, x1, x0-x1, shift)
	}
}

// TestCardOptionIconUnknownDrawsPlaceholder covers the missing-icon path of
// the Card-mode OptionIcons slot: an unknown name resolves through the theme
// seam to the missing-icon glyph, so the icon box still paints ink.
func TestCardOptionIconUnknownDrawsPlaceholder(t *testing.T) {
	installOptionIconTheme(t)
	tok := theme.Active().Tokens
	r := newRadioCard(t, []string{"Alpha"})
	r.OptionIcons = []string{"no_such_icon_xyz"}

	sz := r.Measure(render.Constraints{})
	r.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	r.Draw(surf)
	img := surf.Image()
	bg := tok.SurfaceLow

	size := tok.Space(theme.IconUnitSm)
	textX := r.cardPad() + r.outerD() + tok.Space(2)
	top := r.cardTileTop(0) + (r.cardBaseTileHeight()-render.UITextHeight)/2
	found := false
	for y := top; y < top+render.UITextHeight && !found; y++ {
		for x := textX; x < textX+size; x++ {
			if img.RGBAAt(x, y) != bg {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("unknown icon name painted no ink in the icon box; want the missing-icon glyph")
	}
}
