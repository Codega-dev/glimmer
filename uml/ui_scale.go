package uml

import "github.com/ricochet2200/glimmer/render"

// uiPx is v, a whole length written for UI scale 1, at the current UI scale,
// rounded: a card's least width, its icons and its hairline grow with the text
// and the spacing, which follow the scale.
//
// **Ensures:** v exactly at scale 1.
func uiPx(v int) int { return int(float64(v)*render.UIScale() + 0.5) }
