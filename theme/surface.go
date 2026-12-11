package theme

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// SurfaceAtElevation maps an Material 3 elevation level to a tonal surface colour: a
// more-raised surface reads lighter/more-tinted, climbing the surface ladder
// toward SurfaceHighest ("most raised"). Level 0 is the resting Surface tone,
// level 1 steps to SurfaceHigh, and level ≥2 tops out at SurfaceHighest — higher
// levels keep the top tone and lean on the deeper drop shadow to read as raised.
//
// This is what lets Container's Filled variant drive both its fill and its shadow
// from a single Elevation field (see inputs.Container): the tone and the shadow
// move together, so "elevation" means one thing. Colours come from live tokens,
// so a theme edit cascades.
func (t Tokens) SurfaceAtElevation(level int) color.RGBA {
	switch {
	case level <= 0:
		return t.Surface
	case level == 1:
		return t.SurfaceHigh
	default:
		return t.SurfaceHighest
	}
}

// surfaceLadder is the five surface tones in elevation order, lowest first:
// the ground (SurfaceDim), SurfaceLow, Surface, SurfaceHigh,
// SurfaceHighest. Higher is lighter, as docs/kb/elevation.md says.
func (t Tokens) surfaceLadder() [5]color.RGBA {
	return [5]color.RGBA{t.SurfaceDim, t.SurfaceLow, t.Surface, t.SurfaceHigh, t.SurfaceHighest}
}

// SurfaceTwoStepsFrom is the tone a surface takes to read as separate from the
// parent tone it sits on: two steps up the surface ladder (higher = lighter, as
// docs/kb/elevation.md says). Two steps because one (≈1.07:1) is too faint to
// see; two measure about 1.15:1.
//
// The parent is located on the ladder by equality, or — for a custom fill that
// is not a ladder tone — by the nearest tone in relative luminance. At the top
// of the ladder, where fewer than two steps remain above (SurfaceHigh,
// SurfaceHighest), the result is two steps DOWN instead (a recessed surface,
// still two steps of separation; never a one-step or clamped result). So:
// ground → Surface, Low → High, Surface → Highest, High → Low,
// Highest → Surface.
func (t Tokens) SurfaceTwoStepsFrom(parent color.RGBA) color.RGBA {
	ladder := t.surfaceLadder()
	idx := -1
	for i, c := range ladder {
		if c == parent {
			idx = i
			break
		}
	}
	if idx < 0 {
		lp := render.RelLuminance(parent)
		best := math.Inf(1)
		for i, c := range ladder {
			if d := math.Abs(render.RelLuminance(c) - lp); d < best {
				best, idx = d, i
			}
		}
	}
	if idx+2 < len(ladder) {
		return ladder[idx+2]
	}
	return ladder[idx-2]
}
