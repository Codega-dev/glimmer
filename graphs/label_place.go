package graphs

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// edgeLabelBox is the rectangle a mid label centred on at occupies, in the
// space of at, with a margin so text never touches what it clears.
func edgeLabelBox(at pointF, label string, placement EdgeLabelPlacement) render.Rect {
	lines := strings.Split(label, "\n")
	lh, ascent := theme.UITextMetrics(theme.UITextStyleBody)
	w := 0
	for _, ln := range lines {
		w = max(w, render.MeasureUITextWidth(ln))
	}
	var top, h int
	if placement == LabelOnLine {
		h = lh * len(lines)
		top = int(math.Round(at.Y)) - h/2
	} else {
		baseline := int(at.Y) - 4
		top = baseline - ascent - (len(lines)-1)*lh
		h = ascent + (len(lines)-1)*lh + (lh - ascent)
	}
	left := int(math.Round(at.X)) - w/2
	return render.Rect{X: left - labelClearance, Y: top - labelClearance, W: w + 2*labelClearance, H: h + 2*labelClearance}
}

// labelClearance is the margin kept between a label's text and any node,
// in world units.
const labelClearance = 2 // conformance:ignore custom-spacing world-unit text clearance, not theme spacing

// edgeLabelAnchor picks where a mid label sits on pts: the arc-length
// midpoint when its box is clear of every obstacle, else the nearest point to
// the midpoint (searching both ways) whose box is clear, keeping off the
// route's two ends where arrowheads draw. With no clear stretch the midpoint
// is used.
//
// **Ensures:** a route whose midpoint label already clears every obstacle
// gets exactly the midpoint, as before.
func edgeLabelAnchor(pts []pointF, label string, placement EdgeLabelPlacement, obstacles []render.Rect) pointF {
	total := polylineLength(pts)
	mid, _ := pointAtArcLength(pts, total/2)
	clear := func(at pointF) bool {
		box := edgeLabelBox(at, label, placement)
		for _, o := range obstacles {
			if !box.Intersect(o).IsEmpty() {
				return false
			}
		}
		return true
	}
	if len(obstacles) == 0 || clear(mid) {
		return mid
	}
	const step, endMargin = 4.0, 14.0 // conformance:ignore magic-geometry world-unit search step along a route
	for d := step; d <= total/2; d += step {
		for _, t := range []float64{total/2 - d, total/2 + d} {
			if t < endMargin || t > total-endMargin {
				continue
			}
			if at, _ := pointAtArcLength(pts, t); clear(at) {
				return at
			}
		}
	}
	return mid
}

// labelObstacles are the boxes a label must keep off, in screen space: every
// visible node's drawn box, and for a group its header only (the chrome around
// the members is open canvas an edge may cross).
func (g *Graph) labelObstacles() []render.Rect {
	out := make([]render.Rect, 0, len(g.nodes))
	for _, n := range g.nodes {
		if n.Hidden {
			continue
		}
		f := g.frames[n.NodeID]
		if f == nil {
			continue
		}
		if f.containmentExpanded && f.headerInset > 0 {
			c := f.contentRect()
			out = append(out, render.Rect{X: c.X, Y: c.Y, W: int(math.Round(float64(f.scaled.nativeW) * g.Zoom)), H: f.headerH})
			continue
		}
		out = append(out, f.Bounds())
	}
	return out
}
