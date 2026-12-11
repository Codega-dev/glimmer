package dialogs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDialogScrollbarIsThemeWidth shows an overflowing dialog at 400x300,
// paints it on a CPU surface, and measures the painted gutter: the track is
// Space(ScrollbarUnits) wide (8 at the default base, which themes.Light uses,
// 10 at base 5) and the thumb is that width minus 2.
func TestDialogScrollbarIsThemeWidth(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	for _, tc := range []struct {
		name string
		base int
		want int
	}{
		{"base4", 4, 8},
		{"base5", 5, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Distinctive opaque scrollbar colours so the painted gutter can
			// be measured: the shipped track is transparent (see
			// Theme.ScrollbarColors), which would leave no pixels to scan.
			trackCol := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
			thumbCol := color.RGBA{R: 0xee, G: 0x55, B: 0x11, A: 0xff}
			th := &theme.Theme{
				Tokens: theme.Tokens{SpacingBase: tc.base},
				ScrollArea: theme.ScrollAreaStyles{
					Track: &render.Style{BackgroundColor: &trackCol},
					Thumb: &render.Style{BackgroundColor: &thumbCol},
				},
			}
			theme.SetTheme(th)

			if got := th.Tokens.Space(theme.ScrollbarUnits); got != tc.want {
				t.Fatalf("Space(ScrollbarUnits) = %d, want %d (base %d)", got, tc.want, tc.base)
			}
			if got := dlgScrollbarW(); got != tc.want {
				t.Fatalf("dlgScrollbarW() = %d, want theme width %d", got, tc.want)
			}

			d := NewDialog("w")
			d.SetContent(newFakeContent("body", 200, 2000))
			d.Show(400, 300)
			t.Cleanup(d.Close)

			if d.contentH <= d.bodyRect.H {
				t.Fatalf("setup: content %d does not overflow body %d", d.contentH, d.bodyRect.H)
			}

			surf := canvas.NewCPUSurface(400, 300)
			surf.FillRect(surf.Bounds(), shapeBackdrop)
			d.drawSurface(surf)
			img := surf.Image()

			card := d.Bounds()
			barW := dlgScrollbarW()
			trackX := card.X + card.W - (d.Padding+barW)/2
			if centre := trackX + barW/2; centre != card.Right()-d.Padding/2 {
				t.Errorf("track centre = %d, want centred in right padding %d", centre, card.Right()-d.Padding/2)
			}

			trackH := d.bodyRect.H
			thumbH := trackH * trackH / d.scrollExtent()
			if m := dlgSpace(dlgThumbMinHMult); thumbH < m {
				thumbH = m
			}

			yTrack := d.bodyRect.Y + thumbH + (trackH-thumbH)/2
			if yTrack >= d.bodyRect.Y+trackH {
				t.Fatalf("test setup: no track-only row (thumbH=%d trackH=%d)", thumbH, trackH)
			}
			lo, hi := -1, -1
			for x := card.X; x < card.Right(); x++ {
				if img.RGBAAt(x, yTrack) == trackCol {
					if lo < 0 {
						lo = x
					}
					hi = x
				}
			}
			if lo < 0 {
				t.Fatalf("no track pixels on row y=%d", yTrack)
			}
			if got := hi - lo + 1; got != tc.want {
				t.Errorf("painted track width = %d, want %d (Space(ScrollbarUnits) at base %d)", got, tc.want, tc.base)
			}
			if lo != trackX {
				t.Errorf("track left = %d, want %d", lo, trackX)
			}

			yThumb := d.bodyRect.Y + thumbH/2
			tlo, thi := -1, -1
			for x := card.X; x < card.Right(); x++ {
				if img.RGBAAt(x, yThumb) == thumbCol {
					if tlo < 0 {
						tlo = x
					}
					thi = x
				}
			}
			if tlo < 0 {
				t.Fatalf("no thumb pixels on row y=%d", yThumb)
			}
			if got := thi - tlo + 1; got != tc.want-2 {
				t.Errorf("painted thumb width = %d, want %d (track minus 2)", got, tc.want-2)
			}
			if tlo != trackX+1 {
				t.Errorf("thumb left = %d, want %d (trackX+1)", tlo, trackX+1)
			}
		})
	}
}
