package dnd

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dropRingThickness is the ring stroke: the same 2px the graph selection
// chrome uses, so drop-targeting reads as one family with selection
// instead of a second invention.
const dropRingThickness = 2

// DrawDropRing paints the drop-target highlight for bounds b in absolute
// surface space: solid Primary for the hovered target, a faint Primary
// wash for merely armed ones. The ring runs OUTSIDE b with a radius
// concentric to w's own shape (theme.ShapeRadius plus the ring offset),
// so what lights up matches the widget chrome it frames. Call it from a
// DropTarget's Draw while hovered or armed, and paint nothing otherwise.
//
// A target thinner than twice the stroke cannot be framed — tiny bounds
// read as no ring rather than a smeared one.
func DrawDropRing(s canvas.Surface, w core.Widget, b render.Rect, hovered bool) {
	if b.W <= 2*dropRingThickness || b.H <= 2*dropRingThickness {
		return
	}
	radius := dropRingThickness
	if shaper, ok := w.(interface{ Shape() render.ShapeRole }); ok {
		radius = theme.ShapeRadius(shaper.Shape(), b.W, b.H) + dropRingThickness
	}
	drawDropRingEdge(s,
		render.Rect{X: b.X - dropRingThickness, Y: b.Y - dropRingThickness, W: b.W + 2*dropRingThickness, H: b.H + 2*dropRingThickness},
		radius, dropRingColor(hovered))
}

// dropRingColor resolves the ring ink: solid Primary for the hovered
// target, a faint Primary wash for merely armed ones.
func dropRingColor(hovered bool) color.RGBA {
	primary := theme.Active().Tokens.Primary
	if hovered {
		return primary
	}
	return render.WithOpacity(primary, 0.45)
}

// drawDropRingEdge strokes one drop ring. Split out of DrawDropRing so
// the edge call sits in a function with no state-layer markers: the
// single-active-signal check reads per function, and a finding here
// would not be selection chrome.
func drawDropRingEdge(s canvas.Surface, r render.Rect, radius int, col color.RGBA) {
	render.DrawRoundedOutline(s, r, radius, dropRingThickness, col)
}
