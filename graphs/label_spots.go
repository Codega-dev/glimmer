package graphs

import (
	"hash/fnv"
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// edgeScaleFloor is the least scale edge labels, markers and line widths are
// drawn at: below it a label's text would stop being legible. Node text has no
// floor, but a node is a larger target to read than a thin line and a few
// glyphs.
const edgeScaleFloor = 0.6

// edgeScale is the scale edge labels, arrowheads and line widths are drawn at:
// the UI scale, since the nodes they join are drawn at it, times the zoom, so
// they shrink with those nodes, the zoom kept between edgeScaleFloor and 1.
// Above zoom 1 they stay at screen size, as they always have.
//
// **Ensures:** the UI scale at zoom 1 and above (1 on a screen at scale 1,
// which draws exactly as before); never below edgeScaleFloor times the UI
// scale.
func (g *Graph) edgeScale() float64 {
	z := g.Zoom
	if z <= 0 || z >= 1 {
		return render.UIScale()
	}
	return math.Max(z, edgeScaleFloor) * render.UIScale()
}

// scaledEdgeWidth is a line width of w drawn at scale k: w at scale 1, never
// less than one pixel.
func scaledEdgeWidth(w int, k float64) int {
	if k == 1 {
		return w
	}
	return max(1, int(math.Round(float64(w)*k)))
}

// labelRoutes lists every edge that draws this frame, with its screen-space
// polyline, and whether its mid label draws. The polylines are copies, safe to
// keep. hash, when non-nil, is fed everything the placement depends on.
func (g *Graph) labelRoutes(avoidRoutes map[string][]pointF, copyPts bool, h interface{ Write([]byte) (int, error) }) []routeItem {
	var out []routeItem
	var buf [8]byte
	feed := func(v float64) {
		u := math.Float64bits(v)
		for i := range buf {
			buf[i] = byte(u >> (8 * i))
		}
		_, _ = h.Write(buf[:])
	}
	for _, e := range g.edges {
		if e.Hidden {
			continue
		}
		if fromH, toH := g.hiddenEndpoints(e); fromH || toH {
			continue
		}
		fa, fb := g.frames[e.FromID], g.frames[e.ToID]
		if fa == nil || fb == nil {
			continue
		}
		pts := g.routeScreenPts(e, avoidRoutes)
		if pts == nil {
			pts = edgePath(e.Style, fa.Bounds(), fb.Bounds())
		}
		if len(pts) < 2 {
			continue
		}
		hovered := g.hoverEdgeID != "" && e.EdgeID == g.hoverEdgeID
		labelled := e.Label != "" && g.edgeLabelsShown(e, hovered)
		var at *pointF
		if labelled && e.LabelAt != nil {
			p := g.WorldToScreen(*e.LabelAt)
			at = &pointF{X: float64(p.X), Y: float64(p.Y)}
		}
		if h != nil {
			_, _ = h.Write([]byte(e.EdgeID))
			if labelled {
				_, _ = h.Write([]byte(e.Label))
				feed(float64(e.LabelPlacement))
				if at != nil {
					feed(at.X)
					feed(at.Y)
				}
			}
			for _, p := range pts {
				feed(p.X)
				feed(p.Y)
			}
		}
		if copyPts {
			pts = append([]pointF(nil), pts...)
		}
		out = append(out, routeItem{edge: e, pts: pts, labelled: labelled, at: at})
	}
	return out
}

// edgeLabelSpots is where every visible mid label draws this frame, placed
// together so no label sits on another edge or another label (see
// placeEdgeLabels). The result is cached until a route, a label, a node box,
// the zoom or the pan moves.
func (g *Graph) edgeLabelSpots(avoidRoutes map[string][]pointF) map[string]labelSpot {
	h := fnv.New64a()
	obstacles := g.labelObstacles()
	k := g.edgeScale()
	var buf [8]byte
	for _, v := range []float64{k, g.Zoom, g.PanX, g.PanY} {
		u := math.Float64bits(v)
		for i := range buf {
			buf[i] = byte(u >> (8 * i))
		}
		_, _ = h.Write(buf[:])
	}
	for _, o := range obstacles {
		for _, v := range []int{o.X, o.Y, o.W, o.H} {
			_, _ = h.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
		}
	}
	routes := g.labelRoutes(avoidRoutes, false, h)
	key := h.Sum64()
	if g.labelSpotCache != nil && g.labelSpotKey == key {
		return g.labelSpotCache
	}
	routes = g.labelRoutes(avoidRoutes, true, nil)
	g.labelSpotCache = placeEdgeLabels(routes, obstacles, k)
	g.labelSpotKey = key
	return g.labelSpotCache
}

// RouteAudit is how clean the drawn edges and their mid labels are in a
// graph's current layout and zoom, counted from the same placement Draw uses.
type RouteAudit struct {
	// Labels is how many mid labels draw.
	Labels int
	// LabelsOnEdges counts labels whose box meets another edge's route.
	LabelsOnEdges int
	// LabelsOnLabels counts pairs of labels whose boxes meet or come closer
	// than the gap labels keep apart.
	LabelsOnLabels int
	// LabelsOnNodes counts labels whose box meets a node box or a group header.
	LabelsOnNodes int
	// RoutesOnGroupTitles counts edges whose line runs through the title text
	// of a group.
	RoutesOnGroupTitles int
	// SharedSegments counts pairs of distinct edges that run along the same
	// stretch of line, which no reader can tell apart.
	SharedSegments int
	// MarkersOnMarkers counts pairs of edge ends whose markers draw over each
	// other: two ends on one side of a node closer together than their
	// markers are wide.
	MarkersOnMarkers int
	// LabelsOnOwnEnds counts labels whose box touches an arrowhead of their own
	// edge, or covers the whole of its first or last segment, so the line seems
	// to start or end under the text.
	LabelsOnOwnEnds int
	// RoutesOverlapping counts pairs of edges that run alongside each other,
	// within overlapTol, for more than overlapMin pixels, anywhere on them: up to
	// a node they share as well.
	RoutesOverlapping int
	// LabelsOnBorders counts labels whose box meets the border of a group.
	LabelsOnBorders int
}

// AuditRoutes measures the graph as Draw would paint it at its current size,
// pan and zoom: lay it out first. It is the oracle the label and route tests
// share, and a way for a host to check a diagram it built.
//
// **Requires:** the graph has been laid out, as before Draw.
func (g *Graph) AuditRoutes() RouteAudit {
	avoid := g.avoidEdgeRoutes()
	routes := g.labelRoutes(avoid, true, nil)
	spots := g.edgeLabelSpots(avoid)
	obstacles := g.labelObstacles()
	var a RouteAudit
	for i, r := range routes {
		sp, ok := spots[r.edge.EdgeID]
		if !r.labelled || !ok {
			continue
		}
		a.Labels++
		onEdge := false
		for j, o := range routes {
			if j != i && routeMeetsBox(o.pts, sp.Box) {
				onEdge = true
			}
		}
		if onEdge {
			a.LabelsOnEdges++
		}
		for _, o := range obstacles {
			if !sp.Box.Intersect(o).IsEmpty() {
				a.LabelsOnNodes++
				break
			}
		}
		for j := i + 1; j < len(routes); j++ {
			if o, ok := spots[routes[j].edge.EdgeID]; ok && routes[j].labelled && labelsTooClose(sp.Box, o.Box, g.edgeScale()) {
				a.LabelsOnLabels++
			}
		}
	}
	titles := g.groupTitleBoxes()
	for _, r := range routes {
		for _, tb := range titles {
			if routeMeetsBox(r.pts, tb) {
				a.RoutesOnGroupTitles++
				break
			}
		}
	}
	for i := range routes {
		for j := i + 1; j < len(routes); j++ {
			if stackedOnPurpose(routes[i].edge, routes[j].edge) {
				continue
			}
			if routesShareSegment(routes[i].pts, routes[j].pts) {
				a.SharedSegments++
			}
		}
	}
	a.MarkersOnMarkers = markersOnMarkers(routes, g.edgeScale())
	for _, r := range routes {
		if sp, ok := spots[r.edge.EdgeID]; ok && r.labelled && labelOnOwnEnds(r, sp.Box, g.edgeScale()) {
			a.LabelsOnOwnEnds++
		}
	}
	borders := g.groupBorders()
	for _, r := range routes {
		sp, ok := spots[r.edge.EdgeID]
		if !ok || !r.labelled {
			continue
		}
		for _, b := range borders {
			if routeMeetsBox(b, sp.Box) {
				a.LabelsOnBorders++
				break
			}
		}
	}
	for i := range routes {
		for j := i + 1; j < len(routes); j++ {
			if !stackedOnPurpose(routes[i].edge, routes[j].edge) && routesOverlap(routes[i], routes[j]) {
				a.RoutesOverlapping++
			}
		}
	}
	return a
}

// markersOnMarkers counts pairs of marker boxes, each from a different edge
// end, that overlap by more than the slack of rounding them to pixels.
func markersOnMarkers(routes []routeItem, k float64) int {
	type end struct {
		box  render.Rect
		edge *GraphEdge
	}
	var ends []end
	for _, r := range routes {
		for _, b := range headRects(r, k) {
			ends = append(ends, end{b, r.edge})
		}
	}
	n := 0
	for i := range ends {
		for j := i + 1; j < len(ends); j++ {
			if stackedOnPurpose(ends[i].edge, ends[j].edge) {
				continue
			}
			if o := ends[i].box.Intersect(ends[j].box); o.W > 1 && o.H > 1 {
				n++
			}
		}
	}
	return n
}

// routeMeetsBox reports whether any segment of pts runs through box.
func routeMeetsBox(pts []pointF, box render.Rect) bool {
	for s := 0; s+1 < len(pts); s++ {
		if segClipLen(pts[s], pts[s+1], box) > 0 {
			return true
		}
	}
	return false
}

// sharedSegmentTol is how close two parallel segments must lie to count as one
// line, in pixels at UI scale 1: a stroke is wider than this, so the two draw
// as one.
const sharedSegmentTol = 1.0

// routesShareSegment reports whether a and b have a stretch of positive
// length where they run along the same horizontal or vertical line.
func routesShareSegment(a, b []pointF) bool {
	for i := 0; i+1 < len(a); i++ {
		for j := 0; j+1 < len(b); j++ {
			if segsOverlapOnLine(a[i], a[i+1], b[j], b[j+1]) {
				return true
			}
		}
	}
	return false
}

// segsOverlapOnLine reports whether two axis-parallel segments lie on one line
// (within sharedSegmentTol) and overlap by more than sharedSegmentTol.
func segsOverlapOnLine(p1, p2, p3, p4 pointF) bool {
	tol := uiPx(sharedSegmentTol)
	switch {
	case p1.Y == p2.Y && p3.Y == p4.Y:
		return math.Abs(p1.Y-p3.Y) <= tol && overlapLen(p1.X, p2.X, p3.X, p4.X) > tol
	case p1.X == p2.X && p3.X == p4.X:
		return math.Abs(p1.X-p3.X) <= tol && overlapLen(p1.Y, p2.Y, p3.Y, p4.Y) > tol
	}
	return false
}

// anyMidLabel reports whether any edge has a mid label to place.
func (g *Graph) anyMidLabel() bool {
	for _, e := range g.edges {
		if e.Label != "" && !e.Hidden {
			return true
		}
	}
	return false
}

// stackedOnPurpose reports whether a and b are two ExactDst edges into one
// node, which share the end of their routes by design.
func stackedOnPurpose(a, b *GraphEdge) bool {
	return a.ExactDst && b.ExactDst && a.ToID == b.ToID
}

// labelOnOwnEnds reports whether box touches an arrowhead of r's own edge, or
// covers all of r's first or last segment.
func labelOnOwnEnds(r routeItem, box render.Rect, k float64) bool {
	for _, h := range headRects(r, k) {
		if !box.Intersect(h).IsEmpty() {
			return true
		}
	}
	n := len(r.pts)
	if n < 2 {
		return false
	}
	covers := func(a, b pointF) bool {
		l := math.Hypot(b.X-a.X, b.Y-a.Y)
		return l > 0 && segClipLen(a, b, box) >= l-1
	}
	return covers(r.pts[0], r.pts[1]) || covers(r.pts[n-2], r.pts[n-1])
}

// Tolerances of routesOverlap, in pixels at UI scale 1.
const (
	overlapTol = 3.0
	overlapMin = 4.0
)

// routesOverlap reports whether two routes run alongside each other, within
// overlapTol, for more than overlapMin pixels.
func routesOverlap(a, b routeItem) bool {
	tol, least := uiPx(overlapTol), uiPx(overlapMin)
	for i := 0; i+1 < len(a.pts); i++ {
		for j := 0; j+1 < len(b.pts); j++ {
			p1, p2, p3, p4 := a.pts[i], a.pts[i+1], b.pts[j], b.pts[j+1]
			switch {
			case p1.Y == p2.Y && p3.Y == p4.Y:
				if math.Abs(p1.Y-p3.Y) <= tol && overlapLen(p1.X, p2.X, p3.X, p4.X) > least {
					return true
				}
			case p1.X == p2.X && p3.X == p4.X:
				if math.Abs(p1.X-p3.X) <= tol && overlapLen(p1.Y, p2.Y, p3.Y, p4.Y) > least {
					return true
				}
			}
		}
	}
	return false
}

// groupBorders are the outlines of the groups that draw one, in screen space, as
// closed lines.
func (g *Graph) groupBorders() (out [][]pointF) {
	for _, n := range g.nodes {
		f := g.frames[n.NodeID]
		if f == nil || n.Hidden || n.Phantom || n.Frameless || !f.containmentExpanded {
			continue
		}
		b := f.Bounds()
		x0, y0, x1, y1 := float64(b.X), float64(b.Y), float64(b.Right()), float64(b.Bottom())
		out = append(out, []pointF{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}, {X: x0, Y: y0}})
	}
	return out
}
