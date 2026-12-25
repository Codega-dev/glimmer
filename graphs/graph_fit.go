package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fitMinZoom is the smallest zoom FitWidth ever applies. Below it a figure
// stops shrinking (text would stop being legible) and pans horizontally
// inside its embed instead.
const fitMinZoom = 0.5

// fitPadMult is the margin around the content of a FitWidth graph, in Space
// multiples (world units, so it scales with the figure).
const fitPadMult = 2

// SetReadOnly turns the figure mode on or off. A read-only graph is not
// focusable (it has no key handling worth reaching) and drops any selection
// and in-flight gesture, so nothing editable survives the switch.
func (g *Graph) SetReadOnly(on bool) {
	g.ReadOnly = on
	// Keep the last-acted-on effective value in step so syncAccess does
	// not re-cancel gestures when a frame next runs.
	g.lastReadOnly = on || core.EffectiveAccess(g) == core.AccessRead
	g.Focusable = !g.lastReadOnly
	if !on {
		return
	}
	g.clearSelectionInternal()
	if g.interaction != isIdle {
		g.interaction = isIdle
		g.edgeFromID = ""
		g.resizeNodeID = ""
		g.waypointEdgeID = ""
		g.waypointIndex = -1
	}
	g.Repaint()
}

// contentBounds returns the world-space rectangle that holds everything a
// FitWidth graph draws: visible nodes (containers at their expanded chrome),
// routed edges, edge labels, and fitPadMult of margin on every side. ok is
// false for a graph with nothing visible.
func (g *Graph) contentBounds() (render.Rect, bool) {
	var r render.Rect
	have := false
	add := func(b render.Rect) {
		if b.W <= 0 && b.H <= 0 {
			return
		}
		if !have {
			r, have = b, true
			return
		}
		r = r.Union(b)
	}
	for _, n := range g.nodes {
		if n.Hidden || n.Phantom {
			continue
		}
		// A group counts as its drawn chrome, which pads each nesting level.
		add(g.endpointRect(n))
	}
	if g.EdgesVisible && len(g.edges) > 0 {
		routes := g.avoidEdgeRoutes()
		for _, e := range g.edges {
			if fromH, toH := g.hiddenEndpoints(e); fromH || toH {
				continue
			}
			if b, ok := g.cachedRouteBounds[e.EdgeID]; ok {
				add(b)
			}
			route := routes[e.EdgeID]
			if len(route) < 2 {
				continue
			}
			if e.Label != "" && e.LabelAt != nil {
				add(edgeLabelBox(pointF{X: float64(e.LabelAt.X), Y: float64(e.LabelAt.Y)}, e.Label, e.LabelPlacement))
			} else if e.Label != "" {
				at, _ := pointAtArcLength(route, polylineLength(route)/2)
				if loop, ok := sideLoopAnchor(route, e.Label, render.UIScale()); ok {
					at = loop // a loop's label sits beside it, outside the route
				}
				tw := render.MeasureUITextWidth(e.Label)
				r := render.Rect{X: int(at.X) - tw/2, Y: int(at.Y) - uiInt(14), W: tw, H: uiInt(18)}
				if g.hasParallel(e) {
					// Its label may sit on the outer side of its line.
					r = render.Rect{X: r.X - tw, Y: r.Y - uiInt(18), W: r.W + 2*tw, H: r.H + uiInt(36)}
				}
				add(r)
			}
		}
	}
	if !have {
		return render.Rect{}, false
	}
	pad := theme.Active().Tokens.Space(fitPadMult)
	r.X -= pad
	r.Y -= pad
	r.W += 2 * pad
	r.H += 2 * pad
	return r, true
}

// fitZoomFor is the zoom a FitWidth graph uses at maxW: the content fits the
// width, is never scaled up, and never drops below fitMinZoom. A non-positive
// maxW (unconstrained) means natural size.
func (g *Graph) fitZoomFor(content render.Rect, maxW int) float64 {
	if maxW <= 0 || content.W <= 0 {
		return 1
	}
	z := math.Min(1, float64(maxW)/float64(content.W))
	return math.Max(z, fitMinZoom)
}

// measureFit is Measure for FitWidth: the content at its fit zoom, so the
// whole diagram shows at full height. Width is the content's, capped at MaxW
// (the floor case pans inside that width).
func (g *Graph) measureFit(c render.Constraints) render.Size {
	content, ok := g.contentBounds()
	if !ok {
		return g.ClampToHints(render.Size{W: 1, H: 1}, c)
	}
	z := g.fitZoomFor(content, c.MaxW)
	w := int(math.Ceil(float64(content.W) * z))
	h := int(math.Ceil(float64(content.H) * z))
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return g.ClampToHints(render.Size{W: w, H: h}, c)
}

// applyFit sets Zoom and the pan for a FitWidth graph laid out in r. Content
// that fits is centred; content wider than r (the floor case) keeps the
// reader's horizontal pan, clamped to the content. Vertically the figure
// shows whole, centred when r is taller and top-aligned when shorter.
func (g *Graph) applyFit(r render.Rect) {
	content, ok := g.contentBounds()
	if !ok || r.W <= 0 || r.H <= 0 {
		return
	}
	z := g.fitZoomFor(content, r.W)
	g.Zoom = z
	if z != g.fitAppliedZoom {
		// First fit, or the width changed the zoom: start at the left edge
		// rather than wherever an unrelated pan left the viewport.
		g.fitAppliedZoom = z
		g.PanX = float64(content.X)
	}
	viewW := float64(r.W) / z
	viewH := float64(r.H) / z
	minX, minY := float64(content.X), float64(content.Y)
	cw, ch := float64(content.W), float64(content.H)
	if cw <= viewW {
		g.PanX = minX - (viewW-cw)/2
	} else {
		g.PanX = math.Max(minX, math.Min(g.PanX, minX+cw-viewW))
	}
	if ch <= viewH {
		g.PanY = minY - (viewH-ch)/2
	} else {
		g.PanY = minY
	}
}

// canPanHorizontally reports whether a FitWidth, ReadOnly figure is wider
// than its bounds, so a drag has somewhere to go.
func (g *Graph) canPanHorizontally() bool {
	if !g.readOnlyNow() {
		return true
	}
	if !g.FitWidth {
		return true
	}
	content, ok := g.contentBounds()
	if !ok || g.Zoom <= 0 {
		return false
	}
	return float64(content.W) > float64(g.Bounds().W)/g.Zoom+0.5
}
