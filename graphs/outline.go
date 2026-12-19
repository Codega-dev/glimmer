package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// Outliner is an optional interface a GraphNode's widget can implement to
// report the shape it draws inside its bounding box (a diamond, a circle, a
// parallelogram). When an edge ends on such a node the graph moves the
// endpoint inward along the edge's last segment until it meets the outline,
// so arrows touch the shape rather than the empty corner of its box. Widgets
// that do not implement it keep ending on the box, as before.
//
// Outline returns a closed polygon (the last vertex joins the first) in the
// same coordinate space as b, the node's rect. It mirrors RowAnchorer, which
// reports interior points the same way. A polygon with fewer than three
// vertices is ignored.
//
// **invariant:** Outline's vertices lie inside or on b and are expressed in
// b's coordinate space (the graph passes world coordinates); the polygon is
// closed implicitly and need not be convex.
type Outliner interface {
	Outline(b render.Rect) [][2]float64
}

// nodeOutline returns n's outline polygon for rect, or nil when the node's
// widget is not an Outliner or reports a degenerate polygon.
func nodeOutline(n *GraphNode, rect render.Rect) [][2]float64 {
	if n == nil || n.Widget == nil {
		return nil
	}
	o, ok := n.Widget.(Outliner)
	if !ok {
		return nil
	}
	poly := o.Outline(rect)
	if len(poly) < 3 {
		return nil
	}
	return poly
}

// hasOutliner reports whether n's widget implements Outliner, without asking
// it for a polygon. Used to decide cheaply whether an edge needs the
// outline-aware path.
func hasOutliner(n *GraphNode) bool {
	if n == nil || n.Widget == nil {
		return false
	}
	_, ok := n.Widget.(Outliner)
	return ok
}

// snapToOutline moves p, a point on the bounding box, inward along inward
// (any non-zero length) to the first crossing of the polygon, so an edge
// that reached the box ends on the shape. A crossing within a pixel behind p
// counts as p itself (a diamond's tip sits on the box). It returns p
// unchanged when the ray never meets the polygon.
func snapToOutline(poly [][2]float64, p, inward pointF) pointF {
	mag := math.Hypot(inward.X, inward.Y)
	if mag == 0 || len(poly) < 3 {
		return p
	}
	dx, dy := inward.X/mag, inward.Y/mag
	best, found := math.Inf(1), false
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		ex, ey := b[0]-a[0], b[1]-a[1]
		denom := dx*ey - dy*ex
		if math.Abs(denom) < 1e-9 {
			continue // ray parallel to this side
		}
		// p + t*d = a + u*e
		wx, wy := a[0]-p.X, a[1]-p.Y
		t := (wx*ey - wy*ex) / denom
		u := (wx*dy - wy*dx) / denom
		if u < -1e-9 || u > 1+1e-9 || t < -1 {
			continue
		}
		if t < best {
			best, found = t, true
		}
	}
	if !found {
		return snapToNearVertex(poly, p, dx, dy)
	}
	if best < 0 {
		best = 0
	}
	return pointF{X: p.X + dx*best, Y: p.Y + dy*best}
}

// outlineGrazeTol is how far, in pixels at UI scale 1, a ray may pass a polygon's vertex
// without touching it and still count as grazing it: a shape's outline is drawn
// half a stroke inside its box, so a port on the box's very top or bottom edge
// misses a diamond's tip by that much.
const outlineGrazeTol = 1.5

// snapToNearVertex is snapToOutline's fallback for a ray that meets no side:
// when a vertex of poly lies within outlineGrazeTol of the ray ahead of p, p
// moves along the ray to it. Otherwise p is returned unchanged.
func snapToNearVertex(poly [][2]float64, p pointF, dx, dy float64) pointF {
	bestDist, bestT, found := math.Inf(1), 0.0, false
	for _, v := range poly {
		wx, wy := v[0]-p.X, v[1]-p.Y
		t := wx*dx + wy*dy
		dist := math.Abs(wx*dy - wy*dx)
		if t >= 0 && dist <= uiPx(outlineGrazeTol) && dist < bestDist {
			bestDist, bestT, found = dist, t, true
		}
	}
	if !found {
		return p
	}
	return pointF{X: p.X + dx*bestT, Y: p.Y + dy*bestT}
}

// snapRouteToOutlines moves the two endpoints of a routed polyline onto the
// outlines of their nodes (polygons nil for a plain box). Each endpoint moves
// along its own last segment, so an orthogonal route stays orthogonal.
func snapRouteToOutlines(pts []pointF, from, to [][2]float64) {
	if len(pts) < 2 {
		return
	}
	n := len(pts)
	if from != nil {
		pts[0] = snapToOutline(from, pts[0], pointF{X: pts[0].X - pts[1].X, Y: pts[0].Y - pts[1].Y})
	}
	if to != nil {
		pts[n-1] = snapToOutline(to, pts[n-1], pointF{X: pts[n-1].X - pts[n-2].X, Y: pts[n-1].Y - pts[n-2].Y})
	}
}
