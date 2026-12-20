package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// Lane constants for separateSharedRoutes, in world units at UI scale 1.
const (
	// routeLaneMerge is how close two parallel segments may lie and still
	// read as one line: strokes are a pixel or three wide, so lanes nearer than
	// this are one thick line to the eye.
	routeLaneMerge = 3.0
	// routeLaneSep is where a lane that merged with another is moved to, the
	// router's own nudging distance, so a separated lane looks like one the
	// router placed.
	routeLaneSep = 12.0
	// routeLaneTight is the least a lane is moved off another when room is
	// short: still clear of the merge distance, so the two read as two.
	routeLaneTight = 5.0
	// routeSeparatePasses bounds the sweep: each pass can uncover a clash with
	// a third lane that the move created.
	routeSeparatePasses = 4
)

// routeSeparation turns separateSharedRoutes on; only a test that measures what
// the router alone leaves turns it off.
var routeSeparation = true

// separateSharedRoutes moves apart any two routed edges that run along the
// same line, so distinct edges never share a segment.
//
// The router nudges parallel lanes apart, but not always: edges that enter one
// side of a node, or that leave through the same corridor, can come out one
// pixel apart. For each such pair the later edge's lane moves to routeLaneSep
// from the earlier one, on the side it already lay on; the legs on either side
// of it stretch or shrink to follow, so the route stays orthogonal.
//
// A lane moves only when it is interior (a first or last segment is a port
// stub and is never moved), the legs on either side keep their direction, and
// the move crosses no more node boxes than before. Edges with waypoints, and
// direct edges, and ExactDst edges, which stack on one anchor on purpose, are
// the author's line and are left alone. A clash that cannot
// move is left as the router drew it.
//
// **Ensures:** the cached routes of untouched edges are unchanged; every
// changed edge's cachedRouteBounds is rebuilt; the pass is deterministic, in
// edge order.
func (g *Graph) separateSharedRoutes() {
	if !routeSeparation || len(g.cachedRoutes) < 2 {
		return
	}
	var ids []string
	for _, e := range g.edges {
		if e.Hidden || isDirectEdge(e) || len(e.Waypoints) > 0 || e.ExactDst {
			continue
		}
		if len(g.cachedRoutes[e.EdgeID]) >= 3 {
			ids = append(ids, e.EdgeID)
		}
	}
	if len(ids) < 2 {
		return
	}
	bx := g.buildLaneBoxes(ids)
	for pass := 0; pass < routeSeparatePasses; pass++ {
		changed := false
		for a := 0; a < len(ids); a++ {
			for b := a + 1; b < len(ids); b++ {
				if separatePair(g.cachedRoutes[ids[a]], g.cachedRoutes[ids[b]], bx) {
					g.cachedRouteBounds[ids[b]] = pointsBounds(g.cachedRoutes[ids[b]])
					g.cachedRouteBounds[ids[a]] = pointsBounds(g.cachedRoutes[ids[a]])
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// buildLaneBoxes is the node boxes, port sides and routes a lane move checks
// against, for the routes named by ids.
func (g *Graph) buildLaneBoxes(ids []string) laneBoxes {
	var rects, sides []render.Rect
	var shaped []bool
	for _, n := range g.nodes {
		if g.frames[n.NodeID] == nil {
			continue
		}
		if w, h := nodeSize(n); w > 0 && h > 0 {
			sides = append(sides, g.endpointRect(n))
			shaped = append(shaped, hasOutliner(n))
			if !n.ZBack {
				rects = append(rects, render.Rect{X: n.X, Y: n.Y, W: w, H: h})
			}
		}
	}
	for _, n := range g.nodes {
		if r, ok := g.groupTitleRect(n); ok {
			rects = append(rects, r)
		}
	}
	bx := laneBoxes{rects: rects, sides: sides, shaped: shaped}
	bx.all = make([][]pointF, len(ids))
	for i, id := range ids {
		bx.all[i] = g.cachedRoutes[id]
	}
	return bx
}

// separatePair moves one lane of a or b where they merge, reporting whether it
// moved anything. It prefers to move b's lane, and moves a's when b's is a
// port stub.
func separatePair(a, b []pointF, bx laneBoxes) bool {
	moved := false
	for i := 0; i+1 < len(a); i++ {
		for j := 0; j+1 < len(b); j++ {
			vert, ok := mergedLanes(a[i], a[i+1], b[j], b[j+1])
			if !ok {
				continue
			}
			if moveLane(b, j, a[i], vert, bx) || moveLane(a, i, b[j], vert, bx) {
				moved = true
			}
		}
	}
	return moved
}

// mergedLanes reports whether two segments are parallel, on lines nearer than
// routeLaneMerge, and overlap along them; vert is whether they run vertically.
func mergedLanes(p1, p2, p3, p4 pointF) (vert, ok bool) {
	switch {
	case p1.Y == p2.Y && p3.Y == p4.Y:
		return false, math.Abs(p1.Y-p3.Y) < uiPx(routeLaneMerge) && overlapLen(p1.X, p2.X, p3.X, p4.X) > 1
	case p1.X == p2.X && p3.X == p4.X:
		return true, math.Abs(p1.X-p3.X) < uiPx(routeLaneMerge) && overlapLen(p1.Y, p2.Y, p3.Y, p4.Y) > 1
	}
	return false, false
}

// lanePlans is the order moveLane tries: the full separation on the side the
// lane already lay on, then the other side, then the tighter separations, in
// world units at the current UI scale.
func lanePlans() [6]struct{ side, sep float64 } {
	full, tight := uiPx(routeLaneSep), uiPx(routeLaneTight)
	return [6]struct{ side, sep float64 }{
		{1, full}, {-1, full},
		{1, (full + tight) / 2}, {-1, (full + tight) / 2},
		{1, tight}, {-1, tight},
	}
}

// laneBoxes are the node boxes a moved lane must not newly cross (rects, not
// group chrome), every node and group box a port can sit on (sides), and which
// of the sides draw a shape, whose ports sit on an outline a lane move would
// leave.
type laneBoxes struct {
	// all are the routes being separated, so a move can avoid making a new
	// clash with a third.
	all    [][]pointF
	rects  []render.Rect
	sides  []render.Rect
	shaped []bool
}

// portSlide reports whether the port p, which a moved stub drags along its
// node's side to coordinate to (on the axis perpendicular to the stub), still
// lies on that side, inside its span. A port on a shaped node, or on no side,
// cannot slide.
func (bx laneBoxes) portSlide(p pointF, vert bool, to float64) bool {
	edgeTol, margin := 1.5, uiPx(4)
	for i, r := range bx.sides {
		x0, y0, x1, y1 := float64(r.X), float64(r.Y), float64(r.Right()), float64(r.Bottom())
		var onSide bool
		var lo, hi float64
		if vert {
			// A vertical stub leaves a top or bottom side: slide along x.
			onSide = (math.Abs(p.Y-y0) <= edgeTol || math.Abs(p.Y-y1) <= edgeTol) && p.X >= x0-edgeTol && p.X <= x1+edgeTol
			lo, hi = x0+margin, x1-margin
		} else {
			onSide = (math.Abs(p.X-x0) <= edgeTol || math.Abs(p.X-x1) <= edgeTol) && p.Y >= y0-edgeTol && p.Y <= y1+edgeTol
			lo, hi = y0+margin, y1-margin
		}
		if !onSide {
			continue
		}
		return !bx.shaped[i] && to >= lo && to <= hi
	}
	return false
}

// moveLane shifts segment k of pts sideways to routeLaneSep from the lane of
// other, away from it, trying the other side when that is not allowed. A port
// stub moves by sliding its port along the node's side. It returns false,
// leaving pts untouched, when neither side keeps the route valid.
func moveLane(pts []pointF, k int, other pointF, vert bool, bx laneBoxes) bool {
	cur := pts[k].Y
	ref := other.Y
	if vert {
		cur, ref = pts[k].X, other.X
	}
	dir := 1.0
	if cur < ref {
		dir = -1
	}
	before := rectHits(pts, bx.rects)
	last := len(pts) - 1
	for _, c := range lanePlans() {
		d, sep := dir*c.side, c.sep
		target := ref + d*sep
		if k == 0 && !bx.portSlide(pts[0], vert, target) {
			continue
		}
		if k+1 == last && !bx.portSlide(pts[last], vert, target) {
			continue
		}
		next := append([]pointF(nil), pts...)
		if vert {
			next[k].X, next[k+1].X = target, target
		} else {
			next[k].Y, next[k+1].Y = target, target
		}
		if !legsKeepDirection(pts, next, k, vert) {
			continue
		}
		if rectHits(next, bx.rects) > before {
			continue
		}
		if !bx.laneFree(pts, next, k) {
			continue
		}
		copy(pts, next)
		return true
	}
	return false
}

// legsKeepDirection reports whether the two legs beside segment k run the way
// they did before the move: a leg the move would flip or shrink to nothing
// turns the route back on itself.
func legsKeepDirection(old, next []pointF, k int, vert bool) bool {
	axis := func(p pointF) float64 {
		if vert {
			return p.X
		}
		return p.Y
	}
	for _, leg := range [2][2]int{{k - 1, k}, {k + 1, k + 2}} {
		if leg[0] < 0 || leg[1] >= len(old) {
			continue
		}
		o := axis(old[leg[1]]) - axis(old[leg[0]])
		n := axis(next[leg[1]]) - axis(next[leg[0]])
		if o == 0 || n == 0 || (o < 0) != (n < 0) {
			return false
		}
	}
	return true
}

// rectHits counts how many segments of pts cross a node box, summed over
// boxes.
func rectHits(pts []pointF, rects []render.Rect) int {
	n := 0
	for _, r := range rects {
		n += countRectCrossings(pts, r)
	}
	return n
}

// laneFree reports whether the three segments of next that a move of segment k
// changes (the lane and the legs beside it) merge with no segment of any other
// route, other than ones they already merged with in old.
func (bx laneBoxes) laneFree(old, next []pointF, k int) bool {
	for _, other := range bx.all {
		if len(other) == 0 || len(old) == 0 || &other[0] == &old[0] {
			continue
		}
		for s := max(k-1, 0); s <= k+1 && s+1 < len(next); s++ {
			for t := 0; t+1 < len(other); t++ {
				if _, ok := mergedLanes(next[s], next[s+1], other[t], other[t+1]); !ok {
					continue
				}
				if _, was := mergedLanes(old[s], old[s+1], other[t], other[t+1]); !was {
					return false
				}
			}
		}
	}
	return true
}
