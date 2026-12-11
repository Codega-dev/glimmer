package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installRingTheme installs M3-dark-like role tokens with distinct Primary /
// OnSurface / Surface / OutlineVariant values, so the selected-ring contrast
// rule has legible ground to decide on.
func installRingTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:        color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
			OnSurface:      color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
			Surface:        color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
			OutlineVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// ringOf reads the stroke applyStyle resolved for tile back out of its
// effective style.
func ringOf(tile *swatchTile) (color.RGBA, int) {
	st := tile.EffectiveStyle()
	if st == nil {
		return color.RGBA{}, 0
	}
	var c color.RGBA
	if st.BorderColor != nil {
		c = *st.BorderColor
	}
	return c, st.BorderWidth
}

// TestSwatchTile_SelectedRingContrasts pins the visible-selection rule: a
// selected tile strokes OnSurface at width 2 — Surface when the fill sits too
// close to OnSurface for a 3:1 contrast, so the default Primary selection
// (Primary-on-Primary) actually reads — while unselected tiles keep the quiet
// OutlineVariant hairline.
func TestSwatchTile_SelectedRingContrasts(t *testing.T) {
	installRingTheme(t)
	tk := theme.Active().Tokens

	fills := map[string]color.RGBA{
		"primary": tk.Primary,
		"dark":    tk.OnSurface,
		"light":   tk.Surface,
	}
	for name, fill := range fills {
		tile := &swatchTile{BaseWidget: core.NewBaseWidget("ring-" + name), col: fill}

		tile.applyStyle(true)
		stroke, width := ringOf(tile)
		if width != 2 {
			t.Errorf("%s: selected ring width = %d, want 2", name, width)
		}
		want := tk.OnSurface
		if contrastRatio(fill, tk.OnSurface) < 3 {
			want = tk.Surface
		}
		if stroke != want {
			t.Errorf("%s: selected stroke = %v, want %v", name, stroke, want)
		}
		if stroke == fill {
			t.Errorf("%s: selected stroke equals the fill — the ring is invisible", name)
		}
		if r := contrastRatio(stroke, fill); r < 3 {
			other := tk.OnSurface
			if stroke == other {
				other = tk.Surface
			}
			if r < contrastRatio(other, fill) {
				t.Errorf("%s: stroke contrast %.2f is below 3:1 and below the alternative %.2f",
					name, r, contrastRatio(other, fill))
			}
		}

		tile.applyStyle(false)
		stroke, width = ringOf(tile)
		if stroke != tk.OutlineVariant || width != 1 {
			t.Errorf("%s: unselected tile strokes (%v, %d), want (OutlineVariant, 1)",
				name, stroke, width)
		}
	}

	// CPU-render check: the ring pixel on the Primary tile's edge row differs
	// from the tile's interior pixel, so the selection is actually visible.
	// Rendered from the tile's effective style through the framework's own
	// background/border painter — BaseWidget.Draw ignores derived chrome
	// (the known "swatch tiles paint nothing" issue this plan leaves alone),
	// so the test paints the resolved style directly.
	primary := &swatchTile{BaseWidget: core.NewBaseWidget("ring-cpu"), col: tk.Primary}
	primary.applyStyle(true)
	w, h := primary.size()
	primary.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	surf := canvas.NewCPUSurface(w, h)
	render.DrawBackgroundBorder(surf, primary.EffectiveStyle(), render.Rect{X: 0, Y: 0, W: w, H: h})
	img := surf.Image()
	if edge, inner := img.RGBAAt(w/2, 0), img.RGBAAt(w/2, h/2); edge == inner {
		t.Errorf("primary tile ring pixel %v equals interior %v — selection invisible", edge, inner)
	}
}
