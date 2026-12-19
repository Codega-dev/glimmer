package graphs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Boundary ghosts: how edges into filtered-out tables stay legible.
//
// A hidden node keeps its position, its widget state, and its place in the
// edge router's obstacle set, so its cached routes stay valid. An edge with
// exactly one hidden endpoint therefore still HAS a correct polyline —
// drawGhostStub paints it dimmed and trimmed to a ghost pill, a small
// non-interactive label drawn in place of the hidden card. An edge with two
// hidden endpoints draws nothing. The pill click reveals the node (see
// SubscribeNodeActivated); everything else about the pill is informational.
//
// Ghosts are deliberately cheap: a pill is one rounded rect plus a text run,
// never a rasterised card — baking hidden cards would reintroduce the load
// cost the filter exists to remove.

// ghostPillH is the drag ghost pill's height at UI scale 1: a size, not
// spacing, so it does not follow SpacingBase, only the UI scale its text grows
// with.
const ghostPillH = 24

// ghostPillHPad is the drag ghost pill's horizontal pad: the compact-surface
// inset role (InsetUnitSm), resolved at draw time so SpacingBase changes follow.
func ghostPillHPad() int {
	return theme.Active().Tokens.Space(theme.InsetUnitSm)
}

// ghostLabel returns the pill text for a node: its display Label, falling
// back to the stable NodeID when the host never set one.
func ghostLabel(n *GraphNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.NodeID
}

// hiddenEndpoints reports which ends of e land on hidden nodes.
func (g *Graph) hiddenEndpoints(e *GraphEdge) (fromHidden, toHidden bool) {
	if n := g.nodeIdx[e.FromID]; n != nil && n.Hidden {
		fromHidden = true
	}
	if n := g.nodeIdx[e.ToID]; n != nil && n.Hidden {
		toHidden = true
	}
	return fromHidden, toHidden
}

// hasVisibleIncidentEdge reports whether id names a hidden node with at
// least one edge to a visible node — the only hidden nodes that earn a
// pill. A hidden subgraph with no visible edges stays fully invisible.
func (g *Graph) hasVisibleIncidentEdge(id string) bool {
	for _, e := range g.edges {
		if e.Hidden {
			continue
		}
		fromH, toH := g.hiddenEndpoints(e)
		if !fromH && !toH {
			continue
		}
		if fromH && toH {
			continue
		}
		var other string
		if e.FromID == id {
			other = e.ToID
		} else if e.ToID == id {
			other = e.FromID
		} else {
			continue
		}
		if n := g.nodeIdx[other]; n != nil && !n.Hidden {
			return true
		}
	}
	return false
}

// ghostPillRect returns the screen-space pill rect for label centred on
// center. Pill geometry is derived from the measured text plus fixed
// padding, so stubs trim to the same rect the pill pass draws.
func ghostPillRect(center render.Point, label string) render.Rect {
	w := render.MeasureUITextWidth(label) + 2*ghostPillHPad()
	h := uiInt(ghostPillH)
	return render.Rect{X: center.X - w/2, Y: center.Y - h/2, W: w, H: h}
}

// drawGhosts paints one pill per hidden boundary node and records its
// screen rect for click-to-reveal. Runs after the content nodes so pills
// stay readable where a stub passes near a visible card.
func (g *Graph) drawGhosts(s canvas.Surface) {
	if !g.EdgesVisible {
		return
	}
	vp := g.Bounds()
	for _, n := range g.nodes {
		if !n.Hidden || !g.hasVisibleIncidentEdge(n.NodeID) {
			continue
		}
		f := g.frames[n.NodeID]
		if f == nil {
			continue
		}
		b := f.Bounds()
		if !b.Overlaps(vp) {
			continue
		}
		center := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		rect := ghostPillRect(center, ghostLabel(n))
		g.ghostRects[n.NodeID] = rect
		drawGhostPill(s, rect, ghostLabel(n))
	}
}

// drawGhostPill paints a translucent surface pill with centred label text.
// The outline carries the ghost read on themes where the fill matches the
// canvas: fill and border derive from live tokens (same ghost on every
// theme); the radius is half the pill height, so the ends stay fully round
// at any label width.
func drawGhostPill(s canvas.Surface, rect render.Rect, label string) {
	tk := theme.Active().Tokens
	fill := render.WithAlpha(tk.SurfaceDim, 0xe2)
	render.DrawRoundedFilled(s, rect, rect.H/2, fill)
	render.DrawRoundedOutline(s, rect, rect.H/2, uiInt(1), render.WithAlpha(tk.Outline, 0x80))
	textW := render.MeasureUITextWidth(label)
	// DrawUIText takes a baseline: centre the cap height on the pill.
	render.DrawUIText(s, label, rect.X+(rect.W-textW)/2, rect.Y+rect.H/2+uiInt(5), tk.OnSurfaceVariant)
}

// drawGhostStub paints the visible remnant of an edge with exactly one
// hidden endpoint: the cached route in a dimmed solid line, trimmed to the
// hidden node's pill, with the edge's markers. Verb labels are skipped —
// midpoints of a cut stub misplace them, and FK edges carry none. Falls
// back to the legacy endpoint path when the router has no route, exactly
// like a normal edge.
func (g *Graph) drawGhostStub(s canvas.Surface, e *GraphEdge, avoidRoutes map[string][]pointF, defaultCol color.RGBA, defaultWidth int, arrowCol color.RGBA) {
	fa := g.frames[e.FromID]
	fb := g.frames[e.ToID]
	if fa == nil || fb == nil {
		return
	}
	fromH, toH := g.hiddenEndpoints(e)
	if !fromH && !toH {
		return
	}
	col, arrowCol := edgeInks(e, defaultCol, arrowCol)
	w := defaultWidth
	if e.Width > 0 {
		w = e.Width
	}
	pts := g.routeScreenPts(e, avoidRoutes)
	if pts == nil {
		pts = edgePath(e.Style, fa.Bounds(), fb.Bounds())
	}
	if len(pts) < 2 {
		return
	}
	if !polylineScreenBounds(pts, uiInt(w+8)).Overlaps(g.Bounds()) {
		return
	}
	// Trim the hidden end to the pill the ghost pass draws, so the stub
	// visibly terminates at the pill instead of overshooting to the
	// hidden card's rect boundary.
	var hiddenID string
	trimEnd := toH
	if fromH {
		hiddenID = e.FromID
	} else {
		hiddenID = e.ToID
	}
	if n := g.nodeIdx[hiddenID]; n != nil {
		if f := g.frames[hiddenID]; f != nil {
			b := f.Bounds()
			rect := ghostPillRect(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, ghostLabel(n))
			pts = trimPolylineToRect(pts, rect, trimEnd)
		}
	}
	if len(pts) < 2 {
		return
	}
	dim := render.WithAlpha(col, col.A/2)
	dimArrow := render.WithAlpha(arrowCol, arrowCol.A/2)
	u := render.UIScale()
	drawPolylineStyled(s, pts, scaledEdgeWidth(w, u), LineSolid, dim)
	startTip, startDir := shortenEndpoint(pts, 0, markerInset(e.SourceMarker, w)*u)
	endTip, endDir := shortenEndpoint(pts, len(pts)-1, markerInset(e.TargetMarker, w)*u)
	if e.SourceMarker != MarkerNone {
		drawEdgeMarker(s, startTip, startDir, e.SourceMarker, w, dimArrow)
	}
	if e.TargetMarker != MarkerNone {
		drawEdgeMarker(s, endTip, endDir, e.TargetMarker, w, dimArrow)
	}
}

// trimPolylineToRect cuts a screen-space polyline to a rect it enters.
// trimEnd selects which end is cut (the hidden endpoint's side): the kept
// prefix runs from the visible end to the rect boundary. A polyline that
// starts inside returns empty — the pill alone carries that edge.
func trimPolylineToRect(pts []pointF, r render.Rect, trimEnd bool) []pointF {
	if len(pts) < 2 {
		return pts
	}
	if !trimEnd {
		rev := make([]pointF, len(pts))
		for i, p := range pts {
			rev[len(pts)-1-i] = p
		}
		trimmed := trimPolylineToRect(rev, r, true)
		for i, j := 0, len(trimmed)-1; i < j; i, j = i+1, j-1 {
			trimmed[i], trimmed[j] = trimmed[j], trimmed[i]
		}
		return trimmed
	}
	var out []pointF
	for i, p := range pts {
		if pointInRect(p, r) {
			if i > 0 && !pointInRect(pts[i-1], r) {
				if q, ok := segRectIntersect(pts[i-1], p, r); ok {
					out = append(out, q)
				}
			}
			break
		}
		out = append(out, p)
	}
	return out
}

func pointInRect(p pointF, r render.Rect) bool {
	return p.X >= float64(r.X) && p.X < float64(r.Right()) &&
		p.Y >= float64(r.Y) && p.Y < float64(r.Bottom())
}

// segRectIntersect returns where the segment a→b (a outside, b inside)
// crosses the rect boundary, via Liang–Barsky clipping.
func segRectIntersect(a, b pointF, r render.Rect) (pointF, bool) {
	dx, dy := b.X-a.X, b.Y-a.Y
	tmin, tmax := 0.0, 1.0
	x0, y0 := float64(r.X), float64(r.Y)
	x1, y1 := float64(r.Right()), float64(r.Bottom())
	if !clipAxis(a.X, dx, x0, x1, &tmin, &tmax) {
		return pointF{}, false
	}
	if !clipAxis(a.Y, dy, y0, y1, &tmin, &tmax) {
		return pointF{}, false
	}
	return pointF{X: a.X + dx*tmin, Y: a.Y + dy*tmin}, true
}

func clipAxis(p, d, lo, hi float64, tmin, tmax *float64) bool {
	if d == 0 {
		return p >= lo && p <= hi
	}
	t0, t1 := (lo-p)/d, (hi-p)/d
	if t0 > t1 {
		t0, t1 = t1, t0
	}
	if t0 > *tmin {
		*tmin = t0
	}
	if t1 < *tmax {
		*tmax = t1
	}
	return *tmin <= *tmax
}
