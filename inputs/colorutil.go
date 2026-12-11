package inputs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shared drawing, color-math, and hex helpers for the color widgets
// (ColorWheel, ColorWheelChooser, ColorPickerDialog, SwatchPicker, the alpha
// track). This file is the color-picker raw-color exemption: the selector
// cursor's white/dark tones and the transparency checkerboard's greys are
// authored as literals here (a swatch cursor must read on any underlying color,
// so it can't come from a theme token) and nowhere else, so the sibling widget
// files stay token-clean.

// --- Geometry helpers -----------------------------------------------

// initialPickerColor is the colour a picker holds before anything is chosen:
// opaque black. It is a VALUE, not chrome — the same kind of thing as a text
// field's empty string — so there is no token for it and no theme that could
// supply one. It is named here, in the file that already carries the
// colour-picker raw-colour exemption, so the sibling widget files stay clean
// rather than each seeding its own literal.
func initialPickerColor() color.RGBA { return color.RGBA{A: 0xff} }

func drawOutline(screen canvas.Surface, r render.Rect, col color.RGBA) {
	screen.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+1), col)
	screen.FillRect(image.Rect(r.X, r.Bottom()-1, r.X+r.W, r.Bottom()), col)
	screen.FillRect(image.Rect(r.X, r.Y, r.X+1, r.Y+r.H), col)
	screen.FillRect(image.Rect(r.Right()-1, r.Y, r.Right(), r.Y+r.H), col)
}

// selectorRingWidthMult is each selector ring's stroke width in Space units
// (half a grid unit, 2px at the default base). The rings were 1.5px while the
// CPU stroker over-inked small circles by ~40%; with exact stroke coverage a
// 1.5px pair read faint, and half a unit restores the cursor's old presence.
const selectorRingWidthMult = 0.5

func drawRing(screen canvas.Surface, p render.Point, radius int, col color.RGBA) {
	if radius <= 0 {
		return
	}
	w := float64(theme.Active().Tokens.Space(selectorRingWidthMult))
	render.DrawCircleOutline(screen, float64(p.X), float64(p.Y), float64(radius), w, col)
}

// drawSelectorRing draws the standard two-tone cursor (white outer ring over a
// dark inner ring) so the handle reads on any underlying color. Used by the HSL
// wheel's hue ring and its saturation/lightness triangle handle.
func drawSelectorRing(screen canvas.Surface, p render.Point) {
	drawRing(screen, p, 5, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	drawRing(screen, p, 4, color.RGBA{R: 0x10, G: 0x10, B: 0x10, A: 0xff})
}

// drawBarMarkerV draws the standard two-tone marker down a horizontal slider
// track at screen-x, overhanging the track edges slightly so it reads against
// both the checkerboard and the wash. Counterpart to drawSelectorRing for the
// alpha track.
func drawBarMarkerV(screen canvas.Surface, r render.Rect, x int) {
	dark := color.RGBA{R: 0x10, G: 0x10, B: 0x10, A: 0xff}
	light := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	screen.FillRect(image.Rect(x-1, r.Y-2, x+2, r.Y+r.H+2), dark)
	screen.FillRect(image.Rect(x, r.Y-2, x+1, r.Y+r.H+2), light)
}

func drawCheckerboard(screen canvas.Surface, r render.Rect, tile int) {
	light := color.RGBA{R: 0xc8, G: 0xc8, B: 0xc8, A: 0xff}
	dark := color.RGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}
	for y := 0; y < r.H; y += tile {
		for x := 0; x < r.W; x += tile {
			col := light
			if ((x/tile)+(y/tile))%2 == 0 {
				col = dark
			}
			tw := tile
			th := tile
			if x+tw > r.W {
				tw = r.W - x
			}
			if y+th > r.H {
				th = r.H - y
			}
			screen.FillRect(image.Rect(r.X+x, r.Y+y, r.X+x+tw, r.Y+y+th), col)
		}
	}
}

// --- Color math -----------------------------------------------------

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampUint8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// --- Hex codec ------------------------------------------------------

// decodeHexColor / encodeHexColor delegate to the canonical codec in theme, so
// the hex form a picker parses is byte-for-byte the form that gets persisted.
// They keep their local names only to spare the call sites.
func decodeHexColor(s string) (color.RGBA, bool) { return theme.ParseHexColor(s) }

func encodeHexColor(c color.RGBA) string { return theme.FormatHexColor(c) }
