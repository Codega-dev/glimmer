package inputs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// drawClearGlyph paints the Material "close" glyph centred in rect, tinted with
// fg, plus a circular state-layer halo when hovered (and dimmed when disabled).
//
// This is the one inline "✕" affordance shared by Chip's trailing delete and
// ComboBox's clear button, so the glyph + hover halo read identically wherever
// an inline clear/delete appears. Each host owns its own hit-test and hover
// state (their structures differ — Chip overlays within its bounds, ComboBox
// uses a trailing adornment); only the rendering is centralised here.
func drawClearGlyph(s canvas.Surface, rect render.Rect, fg color.RGBA, hovered, disabled bool) {
	if hovered && !disabled {
		render.DrawRoundedFilled(s, rect, rect.W/2,
			render.WithOpacity(fg, render.StateHoverOpacity))
	}
	// Inset the glyph inside the hover-circle bounds so the circle reads as a
	// halo around it (matches the historical Chip delete sizing).
	glyph := theme.Active().ResolveIcon(material.Close, rect.W-4)
	if glyph == nil {
		return
	}
	gx := rect.X + (rect.W-glyph.Bounds().Dx())/2
	gy := rect.Y + (rect.H-glyph.Bounds().Dy())/2
	tint := render.Opaque(fg)
	if disabled {
		tint.A = uint8(math.Round(255 * render.DisabledContentOpacity))
	}
	s.DrawImageRectTinted(glyph, image.Rect(gx, gy, gx+glyph.Bounds().Dx(), gy+glyph.Bounds().Dy()), tint)
}
