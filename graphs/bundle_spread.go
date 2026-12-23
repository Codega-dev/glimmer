package graphs

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/render"
)

// bundleLine is one straight line of a bundle: edges that join the same two
// nodes and run side by side.
type bundleLine struct {
	e   *GraphEdge
	pts []pointF
	pos float64 // where it runs, across the bundle
}

// spreadLabelledBundles moves apart three or more straight lines that join one
// pair of nodes, so that the label of a line between two others fits between
// them.
//
// The two outer lines take their labels on their outer sides (outerSpots). A
// line between them has no such side: its label sits on it, and at the few
// pixels the router fans lines out by it covers both neighbours. The lines keep
// their order and their common centre as far as the sides of the two nodes
// allow, and all move or none does: a bundle that does not fit the narrower
// node, or would run through a node or into another edge's lane or port, stays
// as the router drew it.
//
// Edges with waypoints, direct edges, ExactDst edges and edges whose host gave
// their route are the author's line and are left alone.
//
// **Ensures:** a graph with no three parallel labelled edges routes exactly as
// before; the pass is deterministic and idempotent; cachedRouteBounds is rebuilt
// for every moved edge.
func (g *Graph) spreadLabelledBundles() {
	if len(g.cachedRoutes) < 3 || g.EdgeLabelsOnHover {
		return
	}
	bundles := map[[2]string][]bundleLine{}
	var order [][2]string
	var ids []string
	for _, e := range g.edges {
		pts := g.cachedRoutes[e.EdgeID]
		if e.Hidden || isDirectEdge(e) || len(pts) < 2 {
			continue
		}
		ids = append(ids, e.EdgeID)
		if len(e.Waypoints) > 0 || e.ExactDst || len(e.Route) > 1 || e.FromID == e.ToID {
			continue
		}
		k := [2]string{min(e.FromID, e.ToID), max(e.FromID, e.ToID)}
		if len(bundles[k]) == 0 {
			order = append(order, k)
		}
		bundles[k] = append(bundles[k], bundleLine{e: e, pts: pts})
	}
	for _, k := range order {
		if len(bundles[k]) >= 3 {
			g.spreadBundle(bundles[k], ids)
		}
	}
}

// spreadBundle spreads one bundle; ids are all the routed edges.
func (g *Graph) spreadBundle(lines []bundleLine, ids []string) {
	first := lines[0].pts
	vert := first[0].X == first[1].X
	for i := range lines {
		l := &lines[i]
		if len(l.pts) != 2 || (l.pts[0].X == l.pts[1].X) != vert || (!vert && l.pts[0].Y != l.pts[1].Y) {
			return // not a bundle of straight, parallel lines
		}
		l.pos = l.pts[0].Y
		if vert {
			l.pos = l.pts[0].X
		}
	}
	sort.SliceStable(lines, func(a, b int) bool { return lines[a].pos < lines[b].pos })
	// reach is the room the label of a line between two others needs on each
	// side of that line.
	reach := func(i int) float64 {
		e := lines[i].e
		if i == 0 || i == len(lines)-1 || e.Label == "" || e.LabelPlacement != LabelOnLine {
			return 0
		}
		m := measureLabel(e.Label, render.UIScale())
		half := float64(m.f.lh*m.lines) / 2
		if vert {
			half = float64(m.w) / 2
		}
		return math.Ceil(half) + uiPx(labelBackingPad) + uiPx(labelClearance)
	}
	to := make([]float64, len(lines))
	moved := false
	for i := 1; i < len(lines); i++ {
		gap := lines[i].pos - lines[i-1].pos
		need := math.Max(gap, math.Max(reach(i-1), reach(i)))
		moved = moved || need > gap+0.5
		to[i] = to[i-1] + need
	}
	if !moved {
		return
	}
	// The stretch both nodes offer, and the bundle centred where it was, or as
	// near as that stretch allows.
	a, b := g.endpointRect(g.nodeIdx[lines[0].e.FromID]), g.endpointRect(g.nodeIdx[lines[0].e.ToID])
	lo, hi := max(a.Y, b.Y), min(a.Bottom(), b.Bottom())
	if vert {
		lo, hi = max(a.X, b.X), min(a.Right(), b.Right())
	}
	corner := uiPx(8) // conformance:ignore custom-spacing -- world-unit port-routing inset, not theme spacing
	total := to[len(to)-1]
	low, high := float64(lo)+corner, float64(hi)-corner-total
	if low > high {
		return
	}
	start := (lines[0].pos+lines[len(lines)-1].pos)/2 - total/2
	start = math.Round(math.Max(low, math.Min(high, start)))

	mine := map[string]bool{}
	for _, l := range lines {
		mine[l.e.EdgeID] = true
	}
	var others []string
	for _, id := range ids {
		if !mine[id] {
			others = append(others, id)
		}
	}
	bx := g.buildLaneBoxes(others)
	next := make([][]pointF, len(lines))
	for i, l := range lines {
		next[i] = append([]pointF(nil), l.pts...)
		for p := range next[i] {
			if vert {
				next[i][p].X = start + to[i]
			} else {
				next[i][p].Y = start + to[i]
			}
		}
		g.reseatEnds(l.e, next[i], vert)
		if rectHits(next[i], bx.rects) > rectHits(l.pts, bx.rects) || !bx.laneFree(l.pts, next[i], 0) || bx.portTaken(l.pts, next[i], vert) {
			return
		}
	}
	for i, l := range lines {
		copy(l.pts, next[i])
		g.cachedRouteBounds[l.e.EdgeID] = pointsBounds(l.pts)
	}
}

// reseatEnds puts the two ends of a moved straight line back on the sides of
// its nodes: on the box, then in to the outline of a node that draws a shape.
func (g *Graph) reseatEnds(e *GraphEdge, pts []pointF, vert bool) {
	seat := func(id string, p *pointF, toward pointF) {
		n := g.nodeIdx[id]
		if !hasOutliner(n) {
			return
		}
		r := g.endpointRect(n)
		switch {
		case vert && toward.Y > p.Y:
			p.Y = float64(r.Bottom())
		case vert:
			p.Y = float64(r.Y)
		case toward.X > p.X:
			p.X = float64(r.Right())
		default:
			p.X = float64(r.X)
		}
	}
	seat(e.FromID, &pts[0], pts[1])
	seat(e.ToID, &pts[1], pts[0])
	g.snapRouteToNodeOutlines(e, pts)
}

// portTaken reports whether a moved line would end beside the port of another
// edge, nearer than two lanes keep, where it did not before.
func (bx laneBoxes) portTaken(old, next []pointF, vert bool) bool {
	near := func(p, q pointF) bool {
		if vert {
			return math.Abs(p.X-q.X) < uiPx(routeLaneSep) && math.Abs(p.Y-q.Y) <= 1.5
		}
		return math.Abs(p.Y-q.Y) < uiPx(routeLaneSep) && math.Abs(p.X-q.X) <= 1.5
	}
	for _, o := range bx.all {
		for _, q := range [2]pointF{o[0], o[len(o)-1]} {
			for i := range next {
				if near(next[i], q) && !near(old[i], q) {
					return true
				}
			}
		}
	}
	return false
}
