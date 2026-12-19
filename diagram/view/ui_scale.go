package view

import "github.com/ricochet2200/glimmer/render"

// A diagram written for UI scale 1 draws at any other scale as the same
// diagram enlarged. Spacing and text follow the theme, which is built at the
// UI scale; the lengths that do not come from the theme (a hairline, a dash, a
// corner radius, how far a press may travel and still be a click) are written
// in pixels at scale 1 and pass through ui, uiInt or uiDash where they are used.

// ui is v, a length written for UI scale 1, at the current UI scale.
//
// **Ensures:** v exactly at scale 1.
func ui(v float64) float64 { return v * render.UIScale() }

// uiInt is ui rounded to a whole pixel.
func uiInt(v int) int { return int(ui(float64(v)) + 0.5) }

// uiDash is a dash pattern written for UI scale 1 at the current UI scale; the
// pattern itself when the scale is 1.
func uiDash(d []float64) []float64 {
	if len(d) == 0 || render.UIScale() == 1 {
		return d
	}
	out := make([]float64, len(d))
	for i, v := range d {
		out[i] = ui(v)
	}
	return out
}
