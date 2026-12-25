package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Graph is the nearest Scroller of a touch that starts on its canvas: the
// dispatcher's touch classifier finds it before any scrolling ancestor, so a
// swipe over a graph — or over a UML diagram's, which holds its Graph as a
// child widget — pans the viewport instead of scrolling the page around it.
var _ core.Scroller = (*Graph)(nil)

// NodePositions returns a snapshot of every node's world position keyed by
// NodeID. The returned map is a copy — mutating it does not affect the graph.
// Pairs with SetNodePositions for persisting and restoring a saved layout.
func (g *Graph) NodePositions() map[string]render.Point {
	out := make(map[string]render.Point, len(g.nodes))
	for _, n := range g.nodes {
		out[n.NodeID] = render.Point{X: n.X, Y: n.Y}
	}
	return out
}

// SetNodePositions applies world positions to nodes by NodeID in bulk,
// relaying out once at the end (vs. SetNodePosition's per-call relayout — the
// difference matters when restoring a whole saved layout). Unknown IDs are
// ignored, so a stale persisted entry for a node that no longer exists is
// harmless. Like SetNodePosition, this does NOT publish NodeMoved: restoring a
// layout must not trip a persistence subscriber into re-saving (a load→save
// loop). Only an interactive drag publishes NodeMoved.
func (g *Graph) SetNodePositions(pos map[string]render.Point) {
	changed := false
	for id, p := range pos {
		if n := g.nodeIdx[id]; n != nil {
			n.X, n.Y = p.X, p.Y
			changed = true
		}
	}
	if changed {
		g.invalidateRoutes()
		g.relayout()
	}
}

// ZoomToFit pans and zooms so every node fits within the viewport, inset by
// padding screen-pixels on each side, with the content centered. No-op when
// there are no nodes or the graph has no on-screen area yet (Bounds unset).
// Zoom is clamped to [MinZoom, MaxZoom], so very sparse or very dense graphs
// stop at the configured limits rather than fitting exactly.
func (g *Graph) ZoomToFit(padding int) {
	if len(g.nodes) == 0 {
		return
	}
	b := g.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	// Hidden nodes are filtered out of the frame: fitting to what is
	// actually drawn keeps a filtered diagram centred instead of leaving
	// empty space where hidden cards sit.
	var first *GraphNode
	for _, n := range g.nodes {
		if !n.Hidden {
			first = n
			break
		}
	}
	if first == nil {
		return
	}
	fw, fh := nodeSize(first)
	minX, minY := first.X, first.Y
	maxX, maxY := first.X+fw, first.Y+fh
	for _, n := range g.nodes[1:] {
		if n.Hidden {
			continue
		}
		nw, nh := nodeSize(n)
		if n.X < minX {
			minX = n.X
		}
		if n.Y < minY {
			minY = n.Y
		}
		if n.X+nw > maxX {
			maxX = n.X + nw
		}
		if n.Y+nh > maxY {
			maxY = n.Y + nh
		}
	}
	contentW := maxX - minX
	contentH := maxY - minY
	if contentW <= 0 || contentH <= 0 {
		return
	}
	availW := math.Max(1, float64(b.W-2*padding))
	availH := math.Max(1, float64(b.H-2*padding))
	zoom := math.Min(availW/float64(contentW), availH/float64(contentH))
	if zoom < g.MinZoom {
		zoom = g.MinZoom
	}
	if zoom > g.MaxZoom {
		zoom = g.MaxZoom
	}
	g.Zoom = zoom
	centerX := float64(minX) + float64(contentW)/2
	centerY := float64(minY) + float64(contentH)/2
	g.PanX = centerX - float64(b.W)/2/zoom
	g.PanY = centerY - float64(b.H)/2/zoom
	g.relayout()
}

// SetPan sets pan offset in world units.
func (g *Graph) SetPan(x, y float64) {
	g.PanX, g.PanY = x, y
	g.relayout()
}

// SetZoom clamps z to [MinZoom, MaxZoom] and applies it.
func (g *Graph) SetZoom(z float64) {
	if z < g.MinZoom {
		z = g.MinZoom
	}
	if z > g.MaxZoom {
		z = g.MaxZoom
	}
	g.Zoom = z
	g.relayout()
}

// ScrollBy implements core.Scroller: a touch pan over the canvas moves the
// viewport so content follows the finger, the same transform the mouse pan
// applies. dx and dy are offset changes in the Scroller sense (positive dy
// reveals later content); dividing by the zero-guarded zoom converts them to
// the world units PanX/PanY are stored in. The graph has no scrollable edge,
// so the remainder is always (0, 0) and nothing chains outward. A zero delta
// changes nothing — no relayout, no repaint.
func (g *Graph) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	if g.readOnlyNow() {
		// A figure pans horizontally only, and only when it overflows;
		// everything else is left to the page.
		if dx == 0 || !g.canPanHorizontally() {
			return dx, dy
		}
		before := g.PanX
		g.PanX += float64(dx) / math.Max(g.Zoom, 1e-9)
		g.relayout()
		moved := int(math.Round((g.PanX - before) * g.Zoom))
		return dx - moved, dy
	}
	zoom := g.Zoom
	if zoom == 0 {
		zoom = 1
	}
	g.PanX += float64(dx) / zoom
	g.PanY += float64(dy) / zoom
	g.relayout()
	return 0, 0
}

// CanScroll implements core.Scroller. The canvas pans from any point in any
// direction, so at is ignored; only the zero delta reports false.
func (g *Graph) CanScroll(_ render.Point, dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	if g.readOnlyNow() {
		return dx != 0 && g.canPanHorizontally()
	}
	return true
}

// WorldToScreen maps world coordinates to screen space. Useful for subclass
// overlays (e.g. annotations) that want to render after Graph.Draw.
func (g *Graph) WorldToScreen(p render.Point) render.Point {
	return render.Point{
		X: g.Bounds().X + int(math.Round((float64(p.X)-g.PanX)*g.Zoom)),
		Y: g.Bounds().Y + int(math.Round((float64(p.Y)-g.PanY)*g.Zoom)),
	}
}

// ScreenToWorld is the inverse of WorldToScreen.
func (g *Graph) ScreenToWorld(p render.Point) render.Point {
	zoom := g.Zoom
	if zoom == 0 {
		zoom = 1
	}
	return render.Point{
		X: int(math.Round(float64(p.X-g.Bounds().X)/zoom + g.PanX)),
		Y: int(math.Round(float64(p.Y-g.Bounds().Y)/zoom + g.PanY)),
	}
}

func (g *Graph) screenToWorldF(p pointF) pointF {
	zoom := g.Zoom
	if zoom == 0 {
		zoom = 1
	}
	return pointF{
		X: (p.X-float64(g.Bounds().X))/zoom + g.PanX,
		Y: (p.Y-float64(g.Bounds().Y))/zoom + g.PanY,
	}
}

// ScrollsX and ScrollsY report that the canvas pans its content on both axes
// and clips node frames to its viewport, so a frame outside the bounds is
// scrolled out of view, not cut off by mistake. testutil.ClippedContent reads
// them to tell a panned figure from a clipped layout.
func (g *Graph) ScrollsX() bool { return true }

// ScrollsY is the vertical counterpart of ScrollsX.
func (g *Graph) ScrollsY() bool { return true }
