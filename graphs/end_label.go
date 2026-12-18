package graphs

import (
	"hash/fnv"
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// Clearances of an end label, in world units at scale 1.
const (
	endLabelGapAlong = 3.0 // from the marker, or the node, along the line
	endLabelGapSide  = 3.0 // from the line, across it
)

// endSpot is where one end label draws: its text box, and the point its text is
// drawn from (left of the first glyph, baseline).
type endSpot struct {
	Box  render.Rect
	X, Y int
	Hits int
}

// endKey names one end of an edge in an endSpots map.
func endKey(edgeID string, atStart bool) string {
	if atStart {
		return edgeID + "\x00s"
	}
	return edgeID + "\x00t"
}

// anyClearEndLabel reports whether an edge draws its end labels by the
// clear-of-everything rule.
func (g *Graph) anyClearEndLabel() bool {
	for _, e := range g.edges {
		if e.EndLabelsClear && !e.Hidden && (e.SourceLabel != "" || e.TargetLabel != "") {
			return true
		}
	}
	return false
}

// endLabelSpots places every end label of an EndLabelsClear edge, in screen
// space, as Draw paints it. Each label sits beside its own end of the line, at
// least a gap off the line, past the marker, and not on a node, another edge,
// another edge's marker, a mid label or another end label; of the places that
// meet the fewest of those it takes the nearest the end. The result is cached
// until a route, the zoom, the pan or a label changes.
func (g *Graph) endLabelSpots(avoidRoutes map[string][]pointF) map[string]endSpot {
	k := g.edgeScale()
	h := fnv.New64a()
	var buf [8]byte
	for _, v := range []float64{k, g.Zoom, g.PanX, g.PanY} {
		u := math.Float64bits(v)
		for i := range buf {
			buf[i] = byte(u >> (8 * i))
		}
		_, _ = h.Write(buf[:])
	}
	for _, o := range g.labelObstacles() {
		for _, v := range []int{o.X, o.Y, o.W, o.H} {
			_, _ = h.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
		}
	}
	routes := g.labelRoutes(avoidRoutes, false, h)
	for _, e := range g.edges {
		if e.EndLabelsClear {
			_, _ = h.Write([]byte(e.EdgeID + "\x00" + e.SourceLabel + "\x00" + e.TargetLabel))
			_, _ = h.Write([]byte{byte(e.SourceMarker), byte(e.TargetMarker), byte(e.Width)})
		}
	}
	_ = routes
	key := h.Sum64()
	if g.endSpotCache != nil && g.endSpotKey == key {
		return g.endSpotCache
	}
	g.endSpotCache = g.placeEndLabels(g.labelRoutes(avoidRoutes, true, nil), k)
	g.endSpotKey = key
	return g.endSpotCache
}

// markerBox is the box a marker at tip occupies, along dir (unit, from the tip
// into the line) for inset and across it for half either side.
func markerBox(tip, dir pointF, inset, half float64) render.Rect {
	ex, ey := tip.X+dir.X*inset, tip.Y+dir.Y*inset
	x0, x1 := math.Min(tip.X, ex), math.Max(tip.X, ex)
	y0, y1 := math.Min(tip.Y, ey), math.Max(tip.Y, ey)
	if math.Abs(dir.X) >= math.Abs(dir.Y) {
		y0, y1 = tip.Y-half, tip.Y+half
	} else {
		x0, x1 = tip.X-half, tip.X+half
	}
	return render.Rect{X: int(math.Floor(x0)), Y: int(math.Floor(y0)), W: int(math.Ceil(x1-x0)) + 1, H: int(math.Ceil(y1-y0)) + 1}
}

// endOf is the tip of one end of a polyline and the unit direction from the tip
// into the line.
func endOf(pts []pointF, atStart bool) (tip, dir pointF, ok bool) {
	tip, nbr := pts[0], pts[1]
	if !atStart {
		tip, nbr = pts[len(pts)-1], pts[len(pts)-2]
	}
	dx, dy := nbr.X-tip.X, nbr.Y-tip.Y
	mag := math.Hypot(dx, dy)
	if mag == 0 {
		return tip, pointF{}, false
	}
	return tip, pointF{X: dx / mag, Y: dy / mag}, true
}

// placeEndLabels is the placement behind endLabelSpots.
func (g *Graph) placeEndLabels(routes []routeItem, k float64) map[string]endSpot {
	f := labelFontAt(k)
	obstacles := g.labelObstacles()
	// What no label may sit on besides lines and boxes: every marker drawn.
	var markers []render.Rect
	for _, r := range routes {
		w := r.edge.Width
		for _, atStart := range [2]bool{true, false} {
			kind := r.edge.TargetMarker
			if atStart {
				kind = r.edge.SourceMarker
			}
			if kind == MarkerNone {
				continue
			}
			tip, dir, ok := endOf(r.pts, atStart)
			if !ok {
				continue
			}
			inset, half := MarkerExtent(kind, w)
			markers = append(markers, markerBox(tip, dir, inset*k, half*k))
		}
	}
	var mids []render.Rect
	for _, sp := range g.labelSpots {
		mids = append(mids, sp.Box)
	}
	out := map[string]endSpot{}
	var placed []render.Rect
	for _, r := range routes {
		if !r.edge.EndLabelsClear {
			continue
		}
		for _, atStart := range [2]bool{true, false} {
			text, kind := r.edge.TargetLabel, r.edge.TargetMarker
			if atStart {
				text, kind = r.edge.SourceLabel, r.edge.SourceMarker
			}
			if text == "" {
				continue
			}
			tip, dir, ok := endOf(r.pts, atStart)
			if !ok {
				continue
			}
			inset, _ := MarkerExtent(kind, r.edge.Width)
			tw, th := f.width(text), f.lh
			horizontal := math.Abs(dir.X) >= math.Abs(dir.Y)
			along, across := th, tw
			if horizontal {
				along, across = tw, th
			}
			px, py := -dir.Y, dir.X
			best := endSpot{Hits: math.MaxInt}
			for step := 0; step < 3; step++ {
				d := inset*k + (endLabelGapAlong*k + float64(along)/2) + float64(step)*float64(along+f.scaled(endLabelGapAlong))
				for _, side := range [2]float64{1, -1} {
					o := side * (endLabelGapSide*k + float64(across)/2)
					cx, cy := tip.X+dir.X*d+px*o, tip.Y+dir.Y*d+py*o
					box := render.Rect{X: int(math.Round(cx)) - tw/2, Y: int(math.Round(cy)) - th/2, W: tw, H: th}
					hits := endLabelHits(box, r, routes, obstacles, markers, mids, placed)
					if hits < best.Hits {
						best = endSpot{Box: box, X: box.X, Y: box.Y + f.ascent, Hits: hits}
					}
				}
				if best.Hits == 0 {
					break
				}
			}
			placed = append(placed, best.Box)
			out[endKey(r.edge.EdgeID, atStart)] = best
		}
	}
	return out
}

// endLabelHits counts what a label box at box meets: any edge's line, a node,
// a marker, a mid label or an end label already placed. The label's own
// marker is among the markers; the box is placed beyond it, so it only
// counts when it truly reaches it.
func endLabelHits(box render.Rect, self routeItem, routes []routeItem, obstacles, markers, mids, placed []render.Rect) int {
	n := 0
	for _, o := range routes {
		if routeMeetsBox(o.pts, box) {
			n++
		}
	}
	for _, list := range [][]render.Rect{obstacles, markers, mids, placed} {
		for _, r := range list {
			if !box.Intersect(r).IsEmpty() {
				n++
			}
		}
	}
	return n
}

// EndLabelAudit is how clean the end labels of the EndLabelsClear edges are.
type EndLabelAudit struct {
	// Labels is how many end labels draw.
	Labels int
	// OnLines counts labels whose box meets any edge's line.
	OnLines int
	// OnMarkers counts labels whose box meets a marker.
	OnMarkers int
	// OnNodes counts labels whose box meets a node box or a group header.
	OnNodes int
	// OnLabels counts labels whose box meets another end label or a mid label.
	OnLabels int
}

// AuditEndLabels measures the end labels as Draw paints them at the graph's
// current size, pan and zoom.
//
// **Requires:** the graph has been laid out, as before Draw.
func (g *Graph) AuditEndLabels() EndLabelAudit {
	avoid := g.avoidEdgeRoutes()
	g.labelSpots = nil
	if g.anyMidLabel() {
		g.labelSpots = g.edgeLabelSpots(avoid)
	}
	spots := g.endLabelSpots(avoid)
	routes := g.labelRoutes(avoid, true, nil)
	k := g.edgeScale()
	obstacles := g.labelObstacles()
	var markers []render.Rect
	for _, r := range routes {
		for _, atStart := range [2]bool{true, false} {
			kind := r.edge.TargetMarker
			if atStart {
				kind = r.edge.SourceMarker
			}
			if tip, dir, ok := endOf(r.pts, atStart); ok && kind != MarkerNone {
				inset, half := MarkerExtent(kind, r.edge.Width)
				markers = append(markers, markerBox(tip, dir, inset*k, half*k))
			}
		}
	}
	var a EndLabelAudit
	keys := make([]string, 0, len(spots))
	for key := range spots {
		keys = append(keys, key)
	}
	for _, key := range keys {
		box := spots[key].Box
		a.Labels++
		for _, o := range routes {
			if routeMeetsBox(o.pts, box) {
				a.OnLines++
				break
			}
		}
		for _, m := range markers {
			if !box.Intersect(m).IsEmpty() {
				a.OnMarkers++
				break
			}
		}
		for _, o := range obstacles {
			if !box.Intersect(o).IsEmpty() {
				a.OnNodes++
				break
			}
		}
		hit := false
		for _, sp := range g.labelSpots {
			hit = hit || !box.Intersect(sp.Box).IsEmpty()
		}
		for _, other := range keys {
			hit = hit || (other != key && !box.Intersect(spots[other].Box).IsEmpty())
		}
		if hit {
			a.OnLabels++
		}
	}
	return a
}
