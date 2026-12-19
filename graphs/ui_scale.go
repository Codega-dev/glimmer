package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// The pixel lengths in this package (arrowheads, line widths, dash lengths,
// margins around a label, the distance lines keep) are written for a screen at
// UI scale 1. Theme spacing and text grow with render.UIScale, so every such
// length is passed through uiPx or uiInt where it is used, and a graph laid out
// and drawn at scale S is the graph at scale 1 enlarged by S.

// uiPx is v, a length written for UI scale 1, at the current UI scale.
//
// **Ensures:** v exactly at scale 1.
func uiPx(v float64) float64 { return v * render.UIScale() }

// uiInt is v, a whole length written for UI scale 1, at the current UI scale,
// rounded.
//
// **Ensures:** v exactly at scale 1.
func uiInt(v int) int { return int(math.Round(float64(v) * render.UIScale())) }

// textZoom is the zoom a label's text is drawn at when a graph draws at edge
// scale k. The text's own size already follows the UI scale, so what is left
// for the zoom is k with the UI scale taken out.
//
// **Ensures:** exactly 1 whenever k is the UI scale, which is the unzoomed
// graph.
func textZoom(k float64) float64 {
	u := render.UIScale()
	if u <= 0 || k <= 0 {
		return 1
	}
	if z := k / u; math.Abs(z-1) > 1e-9 {
		return z
	}
	return 1
}
