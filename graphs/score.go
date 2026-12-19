package graphs

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/render"
)

// LayoutScore is the measured quality of one arranged graph: the shared
// oracle for the strategy A/B tests and, later, the objective the layout
// optimizer itself minimizes. Every term is computed from what Draw would
// paint — routed polylines plus arc-length-midpoint labels — never from the
// abstract graph, so the score cannot disagree with the picture.
//
// All distances are world units at zoom 1 (label metrics come from the real
// UI font via render.MeasureUITextWidth, which is screen px at zoom 1).
// Scores from different graphs are comparable only at the same zoom.
type LayoutScore struct {
	Nodes, Edges int
	// Crossings counts edge-edge segment intersections between different
	// edges' routed polylines, excluding pairs that share an endpoint node
	// (those meet by construction) and adjacent segments of one edge.
	Crossings int
	// Bends counts intermediate polyline vertices across all routed edges.
	Bends int
	// Length is the total routed edge length in world units.
	Length float64
	// DownstreamPct is the share of edges whose net flow goes down
	// (last point below first point): the top-down readability share both
	// the workflow and FK use cases want near 100.
	DownstreamPct float64
	// NodeHits counts routed segments crossing a non-incident node's rect —
	// an edge visually passing through a card it doesn't touch.
	NodeHits int
	// Area is the node bounding-box area in square world units: the ink
	// spread. Raw crossing counts are gameable by sprawl (infinite spacing
	// has zero crossings), so comparative tests must read crossings next to
	// area — fewer crossings at 4x the area is not a win once ZoomToFit
	// shrinks everything to fit.
	Area int
	// LabelHits counts edge-label collisions: label boxes overlapping each
	// other, a label box touching a bend vertex, or a label box overlapping
	// any node rect.
	LabelHits int
	// CloseLanes counts edge pairs whose routed polylines run parallel and
	// closer than laneSep over a sustained overlap — the "lines too close"
	// mark: two vertical (or horizontal) segments from different edges
	// overlapping by at least laneOverlap with perpendicular distance in
	// (0, laneSep). Pairs sharing an endpoint are skipped (they meet by
	// construction). Crossings are counted separately; close lanes are
	// the near-miss the crossing count cannot see.
	CloseLanes int
	// EntryMismatch counts edges whose entry side disagrees with their
	// net travel: a net-vertical drop (3x more vertical than horizontal
	// first-to-last) entering horizontally, or a net-horizontal run
	// entering vertically. The long channel drop that turns at the last
	// moment to hit the side middle (curve-to-center) and the drop that
	// should have entered the top share this shape. Diagonal edges
	// (neither axis dominates 3x) are skipped — side entry is legitimate
	// there.
	EntryMismatch int
}

// laneSep is the minimum readable gap between two parallel lanes in
// world units at zoom 1: below an arrowhead width plus margin the two
// strokes read as one thick line.
const laneSep = 12 // at UI scale 1

// laneOverlap is the sustained-overlap floor: parallel runs shorter
// than this are diverging fan-outs near a shared node, not a shared
// channel.
const laneOverlap = 40

// LayoutScore measures the graph's current arrangement. Call after
// AutoArrange/AutoLayout plus Layout (routes build from world positions;
// frames must exist so unlaid-out nodes are skipped the same way Draw skips
// them).
func (g *Graph) LayoutScore() LayoutScore {
	s := LayoutScore{Nodes: len(g.nodes), Edges: len(g.edges)}
	if len(g.edges) == 0 {
		return s
	}
	routes := g.avoidEdgeRoutes()
	type scored struct {
		edge *GraphEdge
		pts  []pointF
	}
	lines := make([]scored, 0, len(g.edges))
	rectOf := map[string]render.Rect{}
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1<<30, -1<<30
	for _, n := range g.nodes {
		nw, nh := nodeSize(n)
		rectOf[n.NodeID] = render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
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
	if len(g.nodes) > 0 {
		s.Area = (maxX - minX) * (maxY - minY)
	}
	for _, e := range g.edges {
		pts, ok := routes[e.EdgeID]
		if !ok || len(pts) < 2 {
			a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
			if a == nil || b == nil {
				continue
			}
			pts = edgePath(e.Style, rectOf[e.FromID], rectOf[e.ToID])
		}
		if len(pts) < 2 {
			continue
		}
		lines = append(lines, scored{edge: e, pts: pts})
		s.Bends += len(pts) - 2
		s.Length += polylineLength(pts)
		if entryMismatch(pts) {
			s.EntryMismatch++
		}
		if pts[len(pts)-1].Y > pts[0].Y {
			s.DownstreamPct++
		}
	}
	if len(lines) > 0 {
		s.DownstreamPct = s.DownstreamPct / float64(len(lines)) * 100
	}
	// Edge-edge crossings, close lanes, and node hits.
	for i := range lines {
		for j := i + 1; j < len(lines); j++ {
			if shareEndpoint(lines[i].edge, lines[j].edge) {
				continue
			}
			s.Crossings += countSegCrossings(lines[i].pts, lines[j].pts)
			if hasCloseLanes(lines[i].pts, lines[j].pts) {
				s.CloseLanes++
			}
		}
		for _, n := range g.nodes {
			if n.NodeID == lines[i].edge.FromID || n.NodeID == lines[i].edge.ToID {
				continue
			}
			s.NodeHits += countRectCrossings(lines[i].pts, rectOf[n.NodeID])
		}
	}
	// Label boxes where edgeLabelAnchor puts them: the midpoint unless a
	// node covers it. Node boxes here are header boxes, as the labels see them.
	type box struct{ r render.Rect }
	labels := []box{}
	obstacles := make([]render.Rect, 0, len(g.nodes))
	for _, n := range g.nodes {
		obstacles = append(obstacles, rectOf[n.NodeID])
	}
	for _, l := range lines {
		if l.edge.Label == "" {
			continue
		}
		at := edgeLabelAnchor(l.pts, l.edge.Label, l.edge.LabelPlacement, obstacles)
		r := edgeLabelBox(at, l.edge.Label, l.edge.LabelPlacement)
		labels = append(labels, box{r: r})
		w, h := r.W, r.H
		// Label touching a bend vertex of its own edge.
		for k := 1; k < len(l.pts)-1; k++ {
			if math.Abs(l.pts[k].X-at.X) < float64(w)/2+uiPx(4) && math.Abs(l.pts[k].Y-at.Y) < float64(h)/2+uiPx(4) {
				s.LabelHits++
				break
			}
		}
		// Label overlapping any node rect.
		for _, o := range obstacles {
			if !r.Intersect(o).IsEmpty() {
				s.LabelHits++
				break
			}
		}
	}
	for i := range labels {
		for j := i + 1; j < len(labels); j++ {
			if !labels[i].r.Intersect(labels[j].r).IsEmpty() {
				s.LabelHits++
			}
		}
	}
	return s
}

// shareEndpoint reports whether two edges meet at a node — their polylines
// converge there by construction, so no crossing is counted.
func shareEndpoint(a, b *GraphEdge) bool {
	return a.FromID == b.FromID || a.FromID == b.ToID || a.ToID == b.FromID || a.ToID == b.ToID
}

// SpineDeviation measures how straight an ordered node path draws: the max
// horizontal distance of any spine node's center from the spine median
// center. Zero means the common case reads as one vertical line with the
// rest as appendages. Unknown IDs are skipped; fewer than two known nodes
// scores zero.
func (g *Graph) SpineDeviation(spine []string) float64 {
	var centers []float64
	for _, id := range spine {
		n := g.nodeIdx[id]
		if n == nil {
			continue
		}
		nw, _ := nodeSize(n)
		centers = append(centers, float64(n.X)+float64(nw)/2)
	}
	if len(centers) < 2 {
		return 0
	}
	sorted := append([]float64(nil), centers...)
	sort.Float64s(sorted)
	median := sorted[len(sorted)/2]
	dev := 0.0
	for _, c := range centers {
		if d := math.Abs(c - median); d > dev {
			dev = d
		}
	}
	return dev
}

// ClusterCohesion measures the user's stated trade directly: tight is the
// mean nearest-same-cluster distance per clustered node, loose the mean
// nearest foreign-cluster distance. Groups that read as groups satisfy
// tight < loose — every grouped node has a groupmate nearer than any
// outsider — whatever the absolute scale. Nodes in several clusters share
// nearness with members of any of them; unclustered nodes are skipped.
// Either half reports zero when it has no members.
func (g *Graph) ClusterCohesion(clusters [][]string) (tight, loose float64) {
	center := func(id string) (pointF, bool) {
		n := g.nodeIdx[id]
		if n == nil {
			return pointF{}, false
		}
		nw, nh := nodeSize(n)
		return pointF{X: float64(n.X + nw/2), Y: float64(n.Y + nh/2)}, true
	}
	memberOf := map[string]map[int]bool{}
	positions := map[string]pointF{}
	for ci, c := range clusters {
		for _, id := range c {
			p, ok := center(id)
			if !ok {
				continue
			}
			positions[id] = p
			if memberOf[id] == nil {
				memberOf[id] = map[int]bool{}
			}
			memberOf[id][ci] = true
		}
	}
	dist := func(a, b pointF) float64 {
		dx, dy := a.X-b.X, a.Y-b.Y
		return math.Sqrt(dx*dx + dy*dy)
	}
	var tightSum, looseSum float64
	var tightN, looseN int
	for id, p := range positions {
		bestSame, bestForeign := math.MaxFloat64, math.MaxFloat64
		for oid, q := range positions {
			if oid == id {
				continue
			}
			shared := false
			for ci := range memberOf[id] {
				if memberOf[oid][ci] {
					shared = true
					break
				}
			}
			if d := dist(p, q); shared {
				if d < bestSame {
					bestSame = d
				}
			} else if d < bestForeign {
				bestForeign = d
			}
		}
		if bestSame < math.MaxFloat64 {
			tightSum += bestSame
			tightN++
		}
		if bestForeign < math.MaxFloat64 {
			looseSum += bestForeign
			looseN++
		}
	}
	if tightN > 0 {
		tight = tightSum / float64(tightN)
	}
	if looseN > 0 {
		loose = looseSum / float64(looseN)
	}
	return tight, loose
}

// countSegCrossings counts proper segment intersections between two
// polylines, skipping the shared-joint case of consecutive segments (the
// caller handles cross-edge endpoint sharing).
func countSegCrossings(a, b []pointF) int {
	n := 0
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			if segsCross(a[i-1], a[i], b[j-1], b[j]) {
				n++
			}
		}
	}
	return n
}

// countRectCrossings counts polyline segments properly crossing a rect's
// interior. A segment merely touching the rect boundary (an endpoint docked
// on the node's side) is not a hit.
func countRectCrossings(pts []pointF, r render.Rect) int {
	if r.W <= 0 || r.H <= 0 {
		return 0
	}
	n := 0
	for i := 1; i < len(pts); i++ {
		if segCrossesRectInterior(pts[i-1], pts[i], r) {
			n++
		}
	}
	return n
}

// entryMismatch reports whether a routed polyline enters from the
// wrong side: net-vertical travel with a horizontal final segment,
// or net-horizontal travel with a vertical one. Net axis needs 3x
// dominance first-to-last so diagonal runs (where side entry is
// legitimate) never count. Axis-alignment uses a 0.5-unit tolerance
// for router float output; a diagonal final segment never counts.
func entryMismatch(pts []pointF) bool {
	if len(pts) < 2 {
		return false
	}
	const eps = 0.5
	dx := pts[len(pts)-1].X - pts[0].X
	dy := pts[len(pts)-1].Y - pts[0].Y
	fx := pts[len(pts)-1].X - pts[len(pts)-2].X
	fy := pts[len(pts)-1].Y - pts[len(pts)-2].Y
	finalVert := math.Abs(fx) <= eps && math.Abs(fy) > eps
	finalHoriz := math.Abs(fy) <= eps && math.Abs(fx) > eps
	if finalVert == finalHoriz {
		return false
	}
	if math.Abs(dy) > 3*math.Abs(dx) && finalHoriz {
		return true
	}
	if math.Abs(dx) > 3*math.Abs(dy) && finalVert {
		return true
	}
	return false
}

// finalStubLen returns the length of a polyline's last segment: the
// "curve near the arrowhead" diagnostic. A stub under ~30 on an
// entry-mismatched edge means the turn happened AT the destination
// — high confidence the edge entered from the wrong side.
func finalStubLen(pts []pointF) float64 {
	if len(pts) < 2 {
		return 0
	}
	dx := pts[len(pts)-1].X - pts[len(pts)-2].X
	dy := pts[len(pts)-1].Y - pts[len(pts)-2].Y
	return math.Sqrt(dx*dx + dy*dy)
}

// hasCloseLanes reports whether two polylines share a sustained
// parallel run closer than laneSep: any vertical-vertical or
// horizontal-horizontal segment pair overlapping by at least
// laneOverlap whose perpendicular distance is in (0, laneSep).
// Axis-alignment uses a 0.5-unit tolerance for router float output.
func hasCloseLanes(a, b []pointF) bool {
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			if segsCloseParallel(a[i-1], a[i], b[j-1], b[j]) {
				return true
			}
		}
	}
	return false
}

// segsCloseParallel reports whether segments p1-p2 and p3-p4 are
// parallel to the same axis, overlap along that axis by at least
// laneOverlap, and sit closer than laneSep across it.
func segsCloseParallel(p1, p2, p3, p4 pointF) bool {
	const eps = 0.5
	aVert := math.Abs(p1.X-p2.X) <= eps
	bVert := math.Abs(p3.X-p4.X) <= eps
	if aVert && bVert {
		d := math.Abs((p1.X+p2.X)/2 - (p3.X+p4.X)/2)
		if d <= eps || d >= uiPx(laneSep) {
			return false
		}
		return overlapLen(p1.Y, p2.Y, p3.Y, p4.Y) >= uiPx(laneOverlap)
	}
	aHoriz := math.Abs(p1.Y-p2.Y) <= eps
	bHoriz := math.Abs(p3.Y-p4.Y) <= eps
	if aHoriz && bHoriz {
		d := math.Abs((p1.Y+p2.Y)/2 - (p3.Y+p4.Y)/2)
		if d <= eps || d >= uiPx(laneSep) {
			return false
		}
		return overlapLen(p1.X, p2.X, p3.X, p4.X) >= uiPx(laneOverlap)
	}
	return false
}

// overlapLen returns the length of the overlap of spans [a1,a2] and
// [b1,b2], or 0 when they merely touch.
func overlapLen(a1, a2, b1, b2 float64) float64 {
	lo := math.Max(math.Min(a1, a2), math.Min(b1, b2))
	hi := math.Min(math.Max(a1, a2), math.Max(b1, b2))
	if hi-lo <= 0 {
		return 0
	}
	return hi - lo
}

// segsCross is the orientation-test segment intersection, endpoints
// exclusive so docked joints don't count.
func segsCross(p1, p2, p3, p4 pointF) bool {
	d1 := orient(p3, p4, p1)
	d2 := orient(p3, p4, p2)
	d3 := orient(p1, p2, p3)
	d4 := orient(p1, p2, p4)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

func orient(a, b, c pointF) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

// segCrossesRectInterior reports whether the open segment passes through
// the rect's interior: exactly one endpoint strictly inside, or the segment
// crosses a full span of the rect (both endpoints outside on opposite
// sides with a proper crossing of two opposite edges).
func segCrossesRectInterior(p1, p2 pointF, r render.Rect) bool {
	x0, y0 := float64(r.X), float64(r.Y)
	x1, y1 := float64(r.X+r.W), float64(r.Y+r.H)
	in1 := p1.X > x0 && p1.X < x1 && p1.Y > y0 && p1.Y < y1
	in2 := p2.X > x0 && p2.X < x1 && p2.Y > y0 && p2.Y < y1
	if in1 != in2 {
		return true
	}
	if in1 {
		return true
	}
	// Both outside: a through-pass crosses two opposite edges.
	left := segHitsSpan(p1, p2, x0, y0, y1, true)
	right := segHitsSpan(p1, p2, x1, y0, y1, true)
	top := segHitsSpan(p1, p2, y0, x0, x1, false)
	bottom := segHitsSpan(p1, p2, y1, x0, x1, false)
	hits := 0
	for _, h := range []bool{left, right, top, bottom} {
		if h {
			hits++
		}
	}
	return hits >= 2
}

// segHitsSpan reports whether segment p1-p2 properly crosses the axis span
// (vertical line x=c over y0..y1 when vert, else horizontal line y=c over
// x0..x1), endpoints exclusive.
func segHitsSpan(p1, p2 pointF, c, lo, hi float64, vert bool) bool {
	var a1, a2, b1, b2 float64
	if vert {
		a1, a2, b1, b2 = p1.X, p2.X, p1.Y, p2.Y
	} else {
		a1, a2, b1, b2 = p1.Y, p2.Y, p1.X, p2.X
	}
	if (a1-c)*(a2-c) >= 0 {
		return false
	}
	t := (c - a1) / (a2 - a1)
	at := b1 + t*(b2-b1)
	return at > lo && at < hi
}
