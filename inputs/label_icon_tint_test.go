package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// drawLabelWithNamedIcon renders a label whose only content is a provider-
// resolved glyph, in a known text colour, and returns the painted image.
func drawLabelWithNamedIcon(t *testing.T, set func(*Label)) *canvas.CPUSurface {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			SurfaceDim:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := NewLabel("l", "")
	l.SetTextColor(color.RGBA{R: 0xff, A: 0xff}) // pure red, unmistakable
	set(l)
	l.Layout(render.Rect{X: 0, Y: 0, W: 48, H: 32})
	s := canvas.NewCPUSurface(48, 32)
	l.Draw(s)
	return s
}

// countPixels reports how many opaque pixels of the drawn image are pure white
// (an untinted mask) and how many are red-dominant (the label's text colour).
func countPixels(s *canvas.CPUSurface) (white, red int) {
	img := s.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A < 0x80 {
				continue
			}
			switch {
			case c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0:
				white++
			case c.R > 0x80 && c.G < 0x60 && c.B < 0x60:
				red++
			}
		}
	}
	return white, red
}

// TestLabel_NamedIconPaintsInTheTextColor pins the IconProvider contract: a
// glyph the theme resolves is a white-with-alpha MASK (icons.Set forces RGB=A),
// so a Label that resolves one from IconName must tint it to the text colour on
// its own. Requiring the caller to also set IconTint is what made Button carry a
// reconcile pass and what forced garnish's designer to emit the flag alongside
// every icon it installed — a mask painted untinted is invisible on a light
// surface.
func TestLabel_NamedIconPaintsInTheTextColor(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*Label)
	}{
		{"leading", func(l *Label) { l.IconName = "home" }},
		{"trailing", func(l *Label) { l.EndIconName = "home" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := drawLabelWithNamedIcon(t, tc.set)
			white, red := countPixels(s)
			if red == 0 {
				t.Errorf("named icon painted no text-coloured pixels (white=%d) — the mask was drawn untinted", white)
			}
			if white > 0 {
				t.Errorf("named icon painted %d pure-white pixels — the mask reached the surface untinted", white)
			}
		})
	}
}

// TestLabel_ExplicitIconImageStillOptsInToTint guards the other half of the
// contract: IconTint stays the caller's opt-in for an image they supply
// themselves, which may be full-colour artwork that must render as-is.
func TestLabel_ExplicitIconImageStillOptsInToTint(t *testing.T) {
	l := NewLabel("l", "")
	l.Icon = material.Get("home", 24)
	if l.leadingIconIsMask() {
		t.Error("a caller-supplied Icon image must not be treated as a provider mask")
	}
	l.EndIcon = material.Get("home", 24)
	if l.endIconIsMask() {
		t.Error("a caller-supplied EndIcon image must not be treated as a provider mask")
	}
}
