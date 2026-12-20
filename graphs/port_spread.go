package graphs

import (
	"math"
	"sort"
)

// portGap is the clear space kept between the markers of two edges that end on
// one side of a node, in world units at UI scale 1.
const portGap = 4.0

// MarkerExtent is how far a marker reaches from its tip along the edge
// (inset, the stretch of line the marker replaces) and how far it reaches to
// each side of the edge (half), in world units at the current UI scale, for an
// edge drawn width pixels wide at scale 1. A width below 1 means the graph's
// default of 2. A diagram view reads it to leave room between nodes for what
// is drawn between them.
//
// **Ensures:** what a graph at zoom 1 draws, so the room a view reserves and
// the marker are the same size at every UI scale.
func MarkerExtent(kind EdgeMarker, width int) (inset, half float64) {
	inset, half = markerReach(kind, width)
	return uiPx(inset), uiPx(half)
}

// markerReach is MarkerExtent at UI scale 1, for a caller that scales by the
// edge scale itself.
func markerReach(kind EdgeMarker, width int) (inset, half float64) {
	if kind == MarkerNone {
		return 0, 0
	}
	if width < 1 {
		width = 2
	}
	_, half = markerDims(kind, width)
	return markerInset(kind, width), half
}

// wideMarker reports whether a marker is one that two neighbouring ports must
// make room for: the triangles, the diamonds, the lollipop ball and the
// entity-relationship cardinalities (a crow's foot spreads as wide as a
// triangle's base, and the bars and ring of the others are as wide as the
// foot). A line arrowhead is narrow enough for the router's own spacing.
func wideMarker(kind EdgeMarker) bool {
	switch kind {
	case MarkerOpenTriangle, MarkerFilledTriangle, MarkerOpenDiamond, MarkerFilledDiamond, MarkerLollipop,
		MarkerOne, MarkerZeroOrOne, MarkerOneOrMore, MarkerZeroOrMore:
		return true
	}
	return false
}

// cardinalityMarker reports whether a marker is one of the entity-relationship
// cardinalities.
func cardinalityMarker(kind EdgeMarker) bool {
	switch kind {
	case MarkerOne, MarkerZeroOrOne, MarkerOneOrMore, MarkerZeroOrMore:
		return true
	}
	return false
}

// cardinalityNudging is the spacing the router must keep between lines that
// share a port when any of edges ends in a cardinality marker: the widest
// marker's width and the gap two markers keep, or 0 when none does.
//
// Two edges between entities that face each other squarely run straight and
// side by side, so there is no lane for spreadWideMarkerPorts to slide: the
// router's own fan-out is the only place their spacing is set, and its default
// is narrower than two crow's feet. Only graphs with cardinality markers ask
// for more, so every other graph routes as before.
func cardinalityNudging(edges []*GraphEdge) float64 {
	d := 0.0
	for _, e := range edges {
		if e.Hidden {
			continue
		}
		for _, m := range [2]EdgeMarker{e.SourceMarker, e.TargetMarker} {
			if cardinalityMarker(m) {
				_, half := MarkerExtent(m, e.Width)
				d = math.Max(d, 2*half+uiPx(portGap))
			}
		}
	}
	return d
}

// portEnd is one end of a routed edge, on one side of one node.
type portEnd struct {
	id   string
	last bool // the route's last point, else its first
	pos  float64
	half float64
	vert bool // the end's stub is vertical: the side is a top or bottom one
	wide bool
	// movable is false for a two-point route, a straight line with no lane to
	// slide: its port stays and its neighbours make room.
	movable bool
	route   []pointF
}

// spreadWideMarkerPorts moves apart the ports of edges that end on one side of
// a node when a wide marker would overlap its neighbour's.
//
// The router fans ports out by a few pixels, which is enough for arrowheads and
// not for the 19 px a triangle, the 13 px a diamond or the 11 px a crow's foot
// takes. For each side of
// each node that has two or more ends and at least one wide marker among
// them, ports whose markers would touch (less than the two half-widths and
// portGap apart) are spread about their centre, in their present order, until
// they clear. A port moves only as separateSharedRoutes moves one: the stub
// slides along the node's side, the lane after it follows, and the move is
// dropped if it would flip a leg, cross a node box it did not cross, or merge
// with another route. A group that does not fit the side is spread as far as
// it goes.
//
// Edges with waypoints, direct edges and ExactDst edges are left alone, as in
// separateSharedRoutes.
//
// **Ensures:** a graph with no wide markers routes exactly as before; routes
// of edges whose ports do not move are unchanged; cachedRouteBounds is rebuilt
// for every moved edge.
func (g *Graph) spreadWideMarkerPorts() {
	if len(g.cachedRoutes) == 0 {
		return
	}
	wideAny := false
	for _, e := range g.edges {
		if wideMarker(e.SourceMarker) || wideMarker(e.TargetMarker) {
			wideAny = true
			break
		}
	}
	if !wideAny {
		return
	}
	var ids []string
	for _, e := range g.edges {
		if e.Hidden || isDirectEdge(e) || len(e.Waypoints) > 0 || e.ExactDst {
			continue
		}
		if len(g.cachedRoutes[e.EdgeID]) >= 2 {
			ids = append(ids, e.EdgeID)
		}
	}
	bx := g.buildLaneBoxes(ids)
	byID := map[string]*GraphEdge{}
	for _, e := range g.edges {
		byID[e.EdgeID] = e
	}
	// Group the ends by node side.
	groups := map[int][]*portEnd{}
	for _, id := range ids {
		e, pts := byID[id], g.cachedRoutes[id]
		for _, last := range [2]bool{false, true} {
			p, nbr, kind := pts[0], pts[1], e.SourceMarker
			if last {
				p, nbr, kind = pts[len(pts)-1], pts[len(pts)-2], e.TargetMarker
			}
			vert := p.X == nbr.X && p.Y != nbr.Y
			if !vert && !(p.Y == nbr.Y && p.X != nbr.X) {
				continue
			}
			si, ok := bx.sideOf(p, vert)
			if !ok {
				continue
			}
			_, half := MarkerExtent(kind, e.Width)
			pos := p.X
			if !vert {
				pos = p.Y
			}
			key := si * 2
			if vert {
				key++
			}
			// A top and a bottom side of one node share the index; tell them
			// apart by which edge of the box the port is on.
			r := bx.sides[si]
			if vert && math.Abs(p.Y-float64(r.Bottom())) <= 1.5 {
				key += 2 * len(bx.sides)
			} else if !vert && math.Abs(p.X-float64(r.Right())) <= 1.5 {
				key += 2 * len(bx.sides)
			}
			groups[key] = append(groups[key], &portEnd{id: id, last: last, pos: pos, half: half, vert: vert, wide: wideMarker(kind), movable: len(pts) >= 3, route: pts})
		}
	}
	keys := make([]int, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		grp := groups[k]
		wide := false
		for _, pe := range grp {
			wide = wide || pe.wide
		}
		if len(grp) < 2 || !wide {
			continue
		}
		g.spreadSide(grp, bx)
	}
}

// spreadSide spreads one side's ports until their markers clear one another.
// Ports are pushed apart in their present order: of a violating pair the
// movable ones give way (both, half each, when both can), and a fixed port, a
// straight edge, stays where it is.
func (g *Graph) spreadSide(grp []*portEnd, bx laneBoxes) {
	for round := 0; round < 3; round++ {
		if !g.spreadSideOnce(grp, bx) {
			return
		}
	}
}

// spreadSideOnce is one round of spreadSide; it reports whether it moved a port.
func (g *Graph) spreadSideOnce(grp []*portEnd, bx laneBoxes) bool {
	sort.SliceStable(grp, func(a, b int) bool { return grp[a].pos < grp[b].pos })
	need := make([]float64, len(grp)-1)
	violated := false
	for i := range need {
		need[i] = grp[i].half + grp[i+1].half + uiPx(portGap)
		if grp[i+1].pos-grp[i].pos < need[i]-0.5 {
			violated = true
		}
	}
	if !violated {
		return false
	}
	lo, hi, found := bx.sideSpan(grp[0].route, grp[0].last, grp[0].vert)
	pos := make([]float64, len(grp))
	for i, pe := range grp {
		pos[i] = pe.pos
	}
	for pass := 0; pass < 2*len(grp)+2; pass++ {
		moved := false
		for i := 0; i+1 < len(grp); i++ {
			deficit := need[i] - (pos[i+1] - pos[i])
			if deficit <= 0.01 {
				continue
			}
			a, b := grp[i].movable, grp[i+1].movable
			switch {
			case a && b:
				pos[i] -= deficit / 2
				pos[i+1] += deficit / 2
			case b:
				pos[i+1] += deficit
			case a:
				pos[i] -= deficit
			default:
				continue
			}
			moved = true
		}
		if found {
			for i, pe := range grp {
				if pe.movable {
					pos[i] = math.Max(lo, math.Min(hi, pos[i]))
				}
			}
		}
		if !moved {
			break
		}
	}
	any := false
	for i, pe := range grp {
		if !pe.movable || math.Abs(pos[i]-pe.pos) < 0.5 {
			continue
		}
		// A lane another route already holds blocks the exact spot: try
		// further along, away from the neighbour, which keeps the markers
		// clear of it.
		dir := 1.0
		if pos[i] < pe.pos {
			dir = -1
		}
		for step := 0; step < 8; step++ {
			if g.slidePort(pe, pos[i]+dir*4*float64(step), bx) {
				any = true
				break
			}
		}
	}
	return any
}

// slidePort moves the port of pe to target along its side, with the stub lane
// that leaves it, under the same rules as moveLane. It reports whether it moved.
func (g *Graph) slidePort(pe *portEnd, target float64, bx laneBoxes) bool {
	pts := g.cachedRoutes[pe.id]
	k := 0
	if pe.last {
		k = len(pts) - 2
	}
	before := rectHits(pts, bx.rects)
	next := append([]pointF(nil), pts...)
	if pe.vert {
		next[k].X, next[k+1].X = target, target
	} else {
		next[k].Y, next[k+1].Y = target, target
	}
	port := pts[0]
	if pe.last {
		port = pts[len(pts)-1]
	}
	if !bx.portSlide(port, pe.vert, target) {
		return false
	}
	if !legsKeepDirection(pts, next, k, pe.vert) || rectHits(next, bx.rects) > before || !bx.laneFree(pts, next, k) {
		return false
	}
	copy(pts, next)
	g.cachedRouteBounds[pe.id] = pointsBounds(pts)
	pe.pos = target
	return true
}

// sideOf finds the node side a port sits on: the index into bx.sides of the
// box whose top or bottom (vert) or left or right edge the port lies on.
func (bx laneBoxes) sideOf(p pointF, vert bool) (int, bool) {
	const edgeTol = 1.5
	for i, r := range bx.sides {
		x0, y0, x1, y1 := float64(r.X), float64(r.Y), float64(r.Right()), float64(r.Bottom())
		if vert {
			if (math.Abs(p.Y-y0) <= edgeTol || math.Abs(p.Y-y1) <= edgeTol) && p.X >= x0-edgeTol && p.X <= x1+edgeTol {
				return i, true
			}
		} else if (math.Abs(p.X-x0) <= edgeTol || math.Abs(p.X-x1) <= edgeTol) && p.Y >= y0-edgeTol && p.Y <= y1+edgeTol {
			return i, true
		}
	}
	return 0, false
}

// sideSpan is the range along its side that a port of a route may take, the
// side's span less the margin portSlide keeps.
func (bx laneBoxes) sideSpan(route []pointF, last, vert bool) (lo, hi float64, ok bool) {
	p := route[0]
	if last {
		p = route[len(route)-1]
	}
	i, found := bx.sideOf(p, vert)
	if !found {
		return 0, 0, false
	}
	const margin = 4.0
	r := bx.sides[i]
	if vert {
		return float64(r.X) + margin, float64(r.Right()) - margin, true
	}
	return float64(r.Y) + margin, float64(r.Bottom()) - margin, true
}
