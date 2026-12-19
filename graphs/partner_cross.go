package graphs

import "math"

// uncrossPartners swaps the ports of two edges that join the same two nodes and
// cross on the way, where the swap takes the crossing out.
//
// Such edges have no reason to cross: they go to the same place. The router
// orders the ports on each side on its own, so on a route that jogs, the edge
// that leaves on the right can arrive on the left. A crossing pair also has no
// outer side, so neither label has a place of its own (see outerSpots).
//
// Both ports lie on one side of one node; the swap exchanges them, and each stub
// and the leg beside it follow. It is kept only when the pair crosses less, the
// two cross nothing else more, and neither runs through a node box or into
// another edge's lane that it did not before. Edges with waypoints, direct
// edges, ExactDst edges and edges whose host gave their route are left alone.
//
// **Ensures:** a graph with no two crossing edges between one pair of nodes
// routes exactly as before; the pass is deterministic, in edge order;
// cachedRouteBounds is rebuilt for every changed edge.
func (g *Graph) uncrossPartners() {
	if len(g.cachedRoutes) < 2 {
		return
	}
	var ids []string
	var edges []*GraphEdge
	for _, e := range g.edges {
		if e.Hidden || isDirectEdge(e) || len(g.cachedRoutes[e.EdgeID]) < 2 {
			continue
		}
		ids, edges = append(ids, e.EdgeID), append(edges, e)
	}
	free := func(e *GraphEdge) bool {
		return len(e.Waypoints) == 0 && !e.ExactDst && len(e.Route) < 2 && e.FromID != e.ToID && len(g.cachedRoutes[e.EdgeID]) >= 3
	}
	var bx *laneBoxes
	for i, a := range edges {
		if !free(a) {
			continue
		}
		for _, b := range edges[i+1:] {
			if !sameNodePair(a, b) || !free(b) || countSegCrossings(g.cachedRoutes[a.EdgeID], g.cachedRoutes[b.EdgeID]) == 0 {
				continue
			}
			if bx == nil {
				boxes := g.buildLaneBoxes(ids)
				bx = &boxes
			}
			for _, node := range [2]string{a.FromID, a.ToID} {
				// Two crossings can take a swap at each end.
				g.swapPorts(a, b, node, *bx)
			}
		}
	}
}

// swapPorts exchanges the ports of a and b at node when that takes a crossing
// out. See uncrossPartners for what it must not make worse.
func (g *Graph) swapPorts(a, b *GraphEdge, node string, bx laneBoxes) {
	pa, pb := g.cachedRoutes[a.EdgeID], g.cachedRoutes[b.EdgeID]
	// ends are the index of the port at node and of the point beside it.
	ends := func(e *GraphEdge, pts []pointF) (port, next, stub int) {
		if e.FromID == node {
			return 0, 1, 0
		}
		return len(pts) - 1, len(pts) - 2, len(pts) - 2
	}
	ai, an, as := ends(a, pa)
	bi, bn, bs := ends(b, pb)
	vert := pa[ai].X == pa[an].X
	if vert != (pb[bi].X == pb[bn].X) {
		return
	}
	if up := pa[an].Y < pa[ai].Y; vert && up != (pb[bn].Y < pb[bi].Y) {
		return // opposite sides of the node
	}
	if left := pa[an].X < pa[ai].X; !vert && left != (pb[bn].X < pb[bi].X) {
		return
	}
	// The router can fan more ports along a short side than it holds and leave
	// the last off the node; moving a head there would detach it.
	r := g.endpointRect(g.nodeIdx[node])
	for _, p := range [2]pointF{pa[ai], pb[bi]} {
		at, lo, hi := p.Y, r.Y, r.Bottom()
		if vert {
			at, lo, hi = p.X, r.X, r.Right()
		}
		if at < float64(lo)+uiPx(portGap) || at > float64(hi)-uiPx(portGap) {
			return
		}
	}
	na, nb := append([]pointF(nil), pa...), append([]pointF(nil), pb...)
	na[ai], nb[bi] = pb[bi], pa[ai]
	if vert {
		na[an].X, nb[bn].X = pb[bi].X, pa[ai].X
	} else {
		na[an].Y, nb[bn].Y = pb[bi].Y, pa[ai].Y
	}
	for _, pts := range [2][]pointF{na, nb} {
		for s := 0; s+1 < len(pts); s++ {
			if math.Hypot(pts[s+1].X-pts[s].X, pts[s+1].Y-pts[s].Y) < 1 {
				return
			}
		}
	}
	if countSegCrossings(na, nb) >= countSegCrossings(pa, pb) || lanesMerge(na, nb) {
		return
	}
	// The other routes, without the pair itself.
	rest := bx
	rest.all = nil
	before, after := 0, 0
	for _, o := range bx.all {
		if len(o) == 0 || &o[0] == &pa[0] || &o[0] == &pb[0] {
			continue
		}
		rest.all = append(rest.all, o)
		before += countSegCrossings(pa, o) + countSegCrossings(pb, o)
		after += countSegCrossings(na, o) + countSegCrossings(nb, o)
	}
	if after > before || rectHits(na, bx.rects)+rectHits(nb, bx.rects) > rectHits(pa, bx.rects)+rectHits(pb, bx.rects) {
		return
	}
	if !rest.laneFree(pa, na, as) || !rest.laneFree(pb, nb, bs) {
		return
	}
	copy(pa, na)
	copy(pb, nb)
	g.cachedRouteBounds[a.EdgeID], g.cachedRouteBounds[b.EdgeID] = pointsBounds(pa), pointsBounds(pb)
}

// lanesMerge reports whether any lane of a runs on one of b's.
func lanesMerge(a, b []pointF) bool {
	for s := 0; s+1 < len(a); s++ {
		for t := 0; t+1 < len(b); t++ {
			if _, ok := mergedLanes(a[s], a[s+1], b[t], b[t+1]); ok {
				return true
			}
		}
	}
	return false
}
