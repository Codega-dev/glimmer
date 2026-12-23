package graphs

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// edgeLabelBox is the rectangle a mid label centred on at occupies, in the
// space of at, with a margin so text never touches what it clears.
func edgeLabelBox(at pointF, label string, placement EdgeLabelPlacement) render.Rect {
	return edgeLabelBoxK(at, label, placement, render.UIScale())
}

// labelFont is the label text at edge scale k: line height, ascent and the
// width of a line, in screen pixels. The theme's body text is already at the
// UI scale, so k equal to the UI scale (the graph unzoomed) is that text
// exactly; a smaller k scales all three together, so the box, the glyphs and
// the spacing between lines agree.
type labelFont struct {
	k          float64 // the zoom of the text itself: 1 for the theme's body text
	full       float64 // the edge scale, for lengths written for UI scale 1
	lh, ascent int
}

// labelFontAt is the label text at edge scale k; a k that is not positive is
// the UI scale.
func labelFontAt(k float64) labelFont {
	if k <= 0 {
		k = render.UIScale()
	}
	lh, ascent := theme.UITextMetrics(theme.UITextStyleBody)
	z := textZoom(k)
	if z != 1 {
		lh = max(1, int(math.Round(float64(lh)*z)))
		ascent = max(1, int(math.Round(float64(ascent)*z)))
	}
	return labelFont{k: z, full: k, lh: lh, ascent: ascent}
}

// width is the advance of one line of label text.
func (f labelFont) width(s string) int { return render.MeasureUITextZoomed(s, f.k) }

// scaled is v, a length written for UI scale 1, at this font's edge scale,
// rounded.
func (f labelFont) scaled(v float64) int { return int(math.Round(v * f.full)) }

// clearance is labelClearance at the UI scale, whatever the zoom: the margin
// around a label's text does not shrink with it.
func (f labelFont) clearance() int { return uiInt(labelClearance) }

// labelShape is the measured text of one label at one scale.
type labelShape struct {
	f     labelFont
	lines int
	w     int
}

// measureLabel measures label at scale k.
func measureLabel(label string, k float64) labelShape {
	f := labelFontAt(k)
	lines := strings.Split(label, "\n")
	w := 0
	for _, ln := range lines {
		w = max(w, f.width(ln))
	}
	return labelShape{f: f, lines: len(lines), w: w}
}

// box is the rectangle the label occupies when centred on at.
func (m labelShape) box(at pointF, placement EdgeLabelPlacement) render.Rect {
	lh, ascent := m.f.lh, m.f.ascent
	var top, h int
	if placement == LabelOnLine {
		h = lh * m.lines
		top = int(math.Round(at.Y)) - h/2
	} else {
		baseline := int(at.Y) - m.f.scaled(4)
		top = baseline - ascent - (m.lines-1)*lh
		h = ascent + (m.lines-1)*lh + (lh - ascent)
	}
	left := int(math.Round(at.X)) - m.w/2
	c := m.f.clearance()
	return render.Rect{X: left - c, Y: top - c, W: m.w + 2*c, H: h + 2*c}
}

// edgeLabelBoxK is edgeLabelBox for a label drawn at scale k.
func edgeLabelBoxK(at pointF, label string, placement EdgeLabelPlacement, k float64) render.Rect {
	return measureLabel(label, k).box(at, placement)
}

// labelClearance is the margin kept between a label's text and any node,
// in world units at UI scale 1.
const labelClearance = 2 // conformance:ignore custom-spacing -- world-unit text clearance, not theme spacing

// edgeLabelAnchor picks where a mid label sits on pts: the arc-length
// midpoint when its box is clear of every obstacle, else the nearest point to
// the midpoint (searching both ways) whose box is clear, keeping off the
// route's two ends where arrowheads draw. With no clear stretch the midpoint
// is used.
//
// **Ensures:** a route whose midpoint label already clears every obstacle
// gets exactly the midpoint, as before.
func edgeLabelAnchor(pts []pointF, label string, placement EdgeLabelPlacement, obstacles []render.Rect) pointF {
	return edgeLabelAnchorK(pts, label, placement, obstacles, render.UIScale())
}

// edgeLabelAnchorK is edgeLabelAnchor for a label drawn at scale k.
func edgeLabelAnchorK(pts []pointF, label string, placement EdgeLabelPlacement, obstacles []render.Rect, k float64) pointF {
	if at, ok := sideLoopAnchor(pts, label, k); ok {
		return at
	}
	total := polylineLength(pts)
	mid, _ := pointAtArcLength(pts, total/2)
	clear := func(at pointF) bool {
		box := edgeLabelBoxK(at, label, placement, k)
		for _, o := range obstacles {
			if !box.Intersect(o).IsEmpty() {
				return false
			}
		}
		return true
	}
	if len(obstacles) == 0 || clear(mid) {
		return mid
	}
	step, endMargin := uiPx(4), uiPx(14) // conformance:ignore magic-geometry -- world-unit search step along a route
	for d := step; d <= total/2; d += step {
		for _, t := range []float64{total/2 - d, total/2 + d} {
			if t < endMargin || t > total-endMargin {
				continue
			}
			if at, _ := pointAtArcLength(pts, t); clear(at) {
				return at
			}
		}
	}
	return mid
}

// labelObstacles are the boxes a label must keep off, in screen space: every
// visible node's drawn box, and for a group its header only (the chrome around
// the members is open canvas an edge may cross).
func (g *Graph) labelObstacles() []render.Rect {
	out := make([]render.Rect, 0, len(g.nodes))
	for _, n := range g.nodes {
		if n.Hidden || n.Phantom {
			continue
		}
		f := g.frames[n.NodeID]
		if f == nil {
			continue
		}
		if f.containmentExpanded && f.headerInset > 0 {
			c := f.contentRect()
			out = append(out, render.Rect{X: c.X, Y: c.Y, W: int(math.Round(float64(f.scaled.nativeW) * g.Zoom)), H: f.headerH})
			continue
		}
		out = append(out, f.Bounds())
	}
	return out
}

// cardinalityRects are the boxes the entity-relationship markers at the ends
// of routes draw in, in screen space at label scale k: from each end's tip back
// along the line as far as the marker reaches, and as wide as it spreads.
func cardinalityRects(routes []routeItem, k float64) []render.Rect {
	var out []render.Rect
	for _, r := range routes {
		out = append(out, markerBoxes(r, k, cardinalityMarker)...)
	}
	return out
}

// labelGapAt is the gap two labels keep apart at scale k, in pixels.
func labelGapAt(k float64) int { return int(math.Round(labelGapPx * k)) }

// labelsTooClose reports whether two label boxes meet or come closer than the
// gap labels keep apart at scale k. Placement and the audit share it.
func labelsTooClose(a, b render.Rect, k float64) bool {
	return !a.Intersect(inflate(b, labelGapAt(k))).IsEmpty()
}

// inflate grows r by d on every side.
func inflate(r render.Rect, d int) render.Rect {
	return render.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// headRects are the boxes the markers at the two ends of one route draw in, of
// whatever kind.
func headRects(r routeItem, k float64) []render.Rect {
	return markerBoxes(r, k, func(EdgeMarker) bool { return true })
}

// markerBoxes are the boxes the markers at the two ends of r that keep says to
// count draw in, in screen space at scale k: from the tip back along the line as
// far as the marker reaches, as wide as it spreads.
func markerBoxes(r routeItem, k float64, keep func(EdgeMarker) bool) []render.Rect {
	n := len(r.pts)
	if n < 2 {
		return nil
	}
	var out []render.Rect
	for _, end := range [2]struct {
		kind     EdgeMarker
		tip, nbr pointF
	}{
		{r.edge.SourceMarker, r.pts[0], r.pts[1]},
		{r.edge.TargetMarker, r.pts[n-1], r.pts[n-2]},
	} {
		if end.kind == MarkerNone || !keep(end.kind) {
			continue
		}
		inset, half := markerReach(end.kind, r.edge.Width)
		dx, dy := end.nbr.X-end.tip.X, end.nbr.Y-end.tip.Y
		mag := math.Hypot(dx, dy)
		if mag == 0 {
			continue
		}
		ux, uy := dx/mag, dy/mag
		reach, w := inset*k, half*k
		bx, by := end.tip.X+ux*reach, end.tip.Y+uy*reach
		x0, x1 := math.Min(end.tip.X, bx)-math.Abs(uy)*w, math.Max(end.tip.X, bx)+math.Abs(uy)*w
		y0, y1 := math.Min(end.tip.Y, by)-math.Abs(ux)*w, math.Max(end.tip.Y, by)+math.Abs(ux)*w
		out = append(out, render.Rect{X: int(math.Floor(x0)), Y: int(math.Floor(y0)), W: int(math.Ceil(x1 - x0)), H: int(math.Ceil(y1 - y0))})
	}
	return out
}

// groupTitleBoxes are the boxes the titles of groups draw in, in screen space.
func (g *Graph) groupTitleBoxes() []render.Rect {
	var out []render.Rect
	for _, n := range g.nodes {
		if n.Hidden || n.Phantom {
			continue
		}
		f := g.frames[n.NodeID]
		if f == nil || !f.containmentExpanded || f.headerInset <= 0 || n.Widget == nil || n.Frameless {
			continue
		}
		c := f.contentRect()
		out = append(out, render.Rect{X: c.X, Y: c.Y, W: int(math.Round(float64(f.scaled.nativeW) * g.Zoom)), H: f.headerH})
	}
	return out
}

// routeItem is one drawn edge as the label placer sees it: its polyline in
// screen space, whether its mid label draws, and where, when its host said
// (GraphEdge.LabelAt, in screen space).
type routeItem struct {
	edge     *GraphEdge
	pts      []pointF
	labelled bool
	at       *pointF
}

// labelSpot is where one edge's mid label draws.
type labelSpot struct {
	At  pointF
	Box render.Rect
	// Hits is how many things the box still overlaps: another edge's route,
	// another label, a node. Zero when the label sits clear.
	Hits int
}

// Cost weights of a label spot, in square pixels of overlap: a node or another
// label is worse than a line, and any overlap at all costs a flat amount, so a
// small overlap does not beat a clear spot a little further along.
const (
	labelAreaWeight = 4.0
	labelLineWeight = 12.0
	labelHitCost    = 100.0
	// A label over a node hides the node's text as well as its own, so a node
	// outweighs anything else the label could sit on.
	labelNodeWeight  = 12.0
	labelNodeHitCost = 1000.0
	// labelHeadWeight prices a label over its own arrowhead. It is far below
	// any hit, so a spot clear of its own head only ever breaks a tie between
	// spots equally clear of other labels, lines and nodes.
	labelHeadWeight = 0.001
	// labelGapPx is the clear space two labels keep, in world units at UI scale 1
	// (on top of each box's own clearance), so they do not read as one block.
	labelGapPx = 3 // conformance:ignore custom-spacing -- world-unit gap between label boxes, not theme spacing
	// labelBendCost is the soft price of a label covering a bend of its own
	// route: the line seems to break where the backing hides the corner. It is
	// below a hit, above a head.
	labelBendCost   = 60.0
	labelStep       = 2.0
	labelRefinePass = 2
)

// placeEdgeLabels picks, for every labelled route, the spot on its polyline
// where its mid label sits, keeping the box off every node box in obstacles,
// off every other edge's route and off every other label.
//
// Each label tries the arc-length midpoint first, then spots further out,
// alternating either side, and takes the nearest spot that overlaps nothing.
// With none, it takes the spot of least overlap. Labels are placed in route
// order, and a label that ended up overlapping another is placed again with
// the others held fixed, so an early label does not hog the only clear stretch
// of a later one.
//
// **Requires:** k is the label scale (1 for body-size text).
// **Ensures:** a label whose midpoint overlaps nothing sits exactly on it;
// every spot lies on its own route, 14k from either end or further when the
// route is long enough, so arrowheads stay clear; a label whose host gave it a
// place (routeItem.at) is put there whatever it overlaps; the result depends only on
// the arguments, so equal inputs give equal spots.
func placeEdgeLabels(routes []routeItem, obstacles []render.Rect, k float64) map[string]labelSpot {
	// A cardinality marker is as much in a label's way as a node is: its feet
	// reach 20 px or more along the line, past where an arrowhead would end.
	obstacles = append(obstacles[:len(obstacles):len(obstacles)], cardinalityRects(routes, k)...)
	// A label over its own arrowhead hides it: on a short last stretch the
	// head would sit under the label beside it. It costs, so a spot clear of
	// the head wins, but it is not a hit, since the head is the label's own.
	gap := labelGapAt(k)
	ownHead := make([][]render.Rect, len(routes))
	for i := range routes {
		ownHead[i] = headRects(routes[i], k)
	}
	shapes := make([]labelShape, len(routes))
	spots := make(map[string]labelSpot)
	placed := make([]render.Rect, len(routes))
	has := make([]bool, len(routes))
	hits := make([]int, len(routes))
	segBox := make([][]render.Rect, len(routes))
	for i, r := range routes {
		segBox[i] = make([]render.Rect, max(len(r.pts)-1, 0))
		for s := range segBox[i] {
			segBox[i][s] = segBounds(r.pts[s], r.pts[s+1])
		}
		if r.labelled && len(r.pts) >= 2 {
			shapes[i] = measureLabel(r.edge.Label, k)
		}
	}
	outer := outerSpots(routes, shapes)
	// score is the cost of putting route i's label at at, which lies on its
	// segment seg, and the number of things it overlaps.
	//
	// Costs count an area in squares and a length in pixels of UI scale 1, so a
	// label is placed at scale S as it is at scale 1 enlarged by S.
	u := render.UIScale()
	area := func(r render.Rect) float64 { return float64(r.W*r.H) / (u * u) }
	score := func(i int, at pointF, seg int) (float64, int, render.Rect) {
		box := shapes[i].box(at, routes[i].edge.LabelPlacement)
		cost, n := 0.0, 0
		for _, o := range ownHead[i] {
			if a := box.Intersect(o); !a.IsEmpty() {
				cost += area(a) * labelHeadWeight
			}
		}
		// The backing a label paints is wider than its box, so a bend just
		// outside the box is hidden too.
		hidden := inflate(box, max(1, int(math.Round((labelBackingPad-labelClearance)*k))))
		for v := 1; v+1 < len(routes[i].pts); v++ {
			if p := routes[i].pts[v]; p.X >= float64(hidden.X) && p.X <= float64(hidden.Right()) && p.Y >= float64(hidden.Y) && p.Y <= float64(hidden.Bottom()) {
				cost += labelBendCost
			}
		}
		for _, o := range obstacles {
			if a := box.Intersect(o); !a.IsEmpty() {
				cost += area(a)*labelNodeWeight + labelNodeHitCost
				n++
			}
		}
		for j := range routes {
			if j != i && has[j] {
				if a := box.Intersect(inflate(placed[j], gap)); !a.IsEmpty() { // labelsTooClose, with the overlap area
					cost += area(a)*labelAreaWeight + labelHitCost
					n++
				}
			}
			pts := routes[j].pts
			for s := 0; s+1 < len(pts); s++ {
				if j == i && s == seg {
					continue
				}
				if !segBoxTouches(box, segBox[j][s]) {
					continue
				}
				if l := segClipLen(pts[s], pts[s+1], box); l > 0 {
					cost += l/u*labelLineWeight + labelHitCost
					n++
				}
			}
		}
		return cost, n, box
	}
	place := func(i int) {
		pts := routes[i].pts
		cum := cumulativeLengths(pts)
		total := cum[len(cum)-1]
		mid := total / 2
		if at := routes[i].at; at != nil {
			_, n, box := score(i, *at, segmentAt(pts, *at))
			placed[i], has[i], hits[i] = box, true, n
			spots[routes[i].edge.EdgeID] = labelSpot{At: *at, Box: box}
			return
		}
		endMargin := 14 * k // conformance:ignore magic-geometry -- world-unit search margin where arrowheads draw
		if o, ok := outer[i]; ok {
			// Side by side with another edge between the same two nodes: the
			// label goes on the far side of its own line from the other.
			if c, n, box := score(i, o.at, o.seg); c == 0 {
				placed[i], has[i], hits[i] = box, true, n
				spots[routes[i].edge.EdgeID] = labelSpot{At: o.at, Box: box}
				return
			}
		}
		if at, ok := sideLoopAnchor(pts, routes[i].edge.Label, k); ok {
			// A loop's label goes beside its outer leg when that spot is clear.
			if c, n, box := score(i, at, 1); c == 0 {
				placed[i], has[i], hits[i] = box, true, n
				spots[routes[i].edge.EdgeID] = labelSpot{At: at, Box: box}
				return
			}
		}
		at0, seg0 := pointAtCum(pts, cum, mid)
		bestCost, bestN, bestBox := score(i, at0, seg0)
		best := at0
		if bestCost > 0 {
			for d := uiPx(labelStep); d <= mid && bestCost > 0; d += uiPx(labelStep) {
				for _, t := range [2]float64{mid - d, mid + d} {
					if t < endMargin || t > total-endMargin {
						continue
					}
					at, seg := pointAtCum(pts, cum, t)
					c, n, box := score(i, at, seg)
					if c < bestCost {
						bestCost, bestN, bestBox, best = c, n, box, at
						if c == 0 {
							break
						}
					}
				}
			}
		}
		placed[i], has[i], hits[i] = bestBox, true, bestN
		spots[routes[i].edge.EdgeID] = labelSpot{At: best, Box: bestBox, Hits: bestN}
	}
	for i := range routes {
		if routes[i].labelled && len(routes[i].pts) >= 2 {
			place(i)
		}
	}
	for pass := 0; pass < labelRefinePass; pass++ {
		changed := false
		for i := range routes {
			if !has[i] || hits[i] == 0 {
				continue
			}
			before := placed[i]
			has[i] = false
			place(i)
			changed = changed || placed[i] != before
		}
		if !changed {
			break
		}
	}
	// A label's Hits are counted against labels placed before it; recount
	// against the final layout so Hits is what the picture shows.
	for i := range routes {
		if !has[i] {
			continue
		}
		sp := spots[routes[i].edge.EdgeID]
		_, n, _ := score(i, sp.At, segmentAt(routes[i].pts, sp.At))
		sp.Hits = n
		spots[routes[i].edge.EdgeID] = sp
	}
	return spots
}

// cumulativeLengths is the arc length from the start of pts to each vertex.
func cumulativeLengths(pts []pointF) []float64 {
	cum := make([]float64, len(pts))
	for i := 1; i < len(pts); i++ {
		cum[i] = cum[i-1] + math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
	}
	return cum
}

// pointAtCum is the point at arc length t along pts, and the index of the
// segment it lies on.
func pointAtCum(pts []pointF, cum []float64, t float64) (pointF, int) {
	for i := 1; i < len(pts); i++ {
		if cum[i] >= t {
			seg := cum[i] - cum[i-1]
			if seg == 0 {
				return pts[i], i - 1
			}
			f := (t - cum[i-1]) / seg
			return pointF{X: pts[i-1].X + (pts[i].X-pts[i-1].X)*f, Y: pts[i-1].Y + (pts[i].Y-pts[i-1].Y)*f}, i - 1
		}
	}
	return pts[len(pts)-1], len(pts) - 2
}

// segmentAt is the index of the segment of pts nearest to p.
func segmentAt(pts []pointF, p pointF) int {
	best, bestD := 0, math.MaxFloat64
	for i := 0; i+1 < len(pts); i++ {
		if d := distToSegment(p, pts[i], pts[i+1]); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// distToSegment is the distance from p to the segment a-b.
func distToSegment(p, a, b pointF) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	t := math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2))
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

// segBounds is the bounding box of the segment a-b, one pixel thick at least.
func segBounds(a, b pointF) render.Rect {
	x0, x1 := math.Min(a.X, b.X), math.Max(a.X, b.X)
	y0, y1 := math.Min(a.Y, b.Y), math.Max(a.Y, b.Y)
	return render.Rect{X: int(math.Floor(x0)), Y: int(math.Floor(y0)), W: int(math.Ceil(x1)) - int(math.Floor(x0)) + 1, H: int(math.Ceil(y1)) - int(math.Floor(y0)) + 1}
}

// segBoxTouches is a cheap reject that never rejects too much: whether two
// boxes overlap or abut, which Intersect alone calls empty for a flat segment
// lying on a box edge.
func segBoxTouches(a, b render.Rect) bool {
	return a.X <= b.Right() && b.X <= a.Right() && a.Y <= b.Bottom() && b.Y <= a.Bottom()
}

// segClipLen is the length of the part of the segment a-b that lies strictly
// inside box: a line along the box's edge, or touching it, is 0.
func segClipLen(a, b pointF, box render.Rect) float64 {
	x0, y0 := float64(box.X)+0.001, float64(box.Y)+0.001
	x1, y1 := float64(box.Right())-0.001, float64(box.Bottom())-0.001
	dx, dy := b.X-a.X, b.Y-a.Y
	t0, t1 := 0.0, 1.0
	clip := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		r := q / p
		if p < 0 {
			if r > t1 {
				return false
			}
			t0 = math.Max(t0, r)
		} else {
			if r < t0 {
				return false
			}
			t1 = math.Min(t1, r)
		}
		return true
	}
	if !clip(-dx, a.X-x0) || !clip(dx, x1-a.X) || !clip(-dy, a.Y-y0) || !clip(dy, y1-a.Y) {
		return 0
	}
	if t1 <= t0 {
		return 0
	}
	return (t1 - t0) * math.Hypot(dx, dy)
}

// sideLoopAnchor is where the label of a loop that leaves one side of a node
// and comes back to it (a self-transition) sits: beside the loop's outer leg,
// clear of it. The midpoint of such a route is on the leg itself, where the
// text would hide the line it names.
//
// A route is a side loop when it has four points, its two ends share an x, and
// its two middle points share another; the label goes on the side the loop
// reaches toward.
func sideLoopAnchor(pts []pointF, label string, k float64) (pointF, bool) {
	if len(pts) != 4 || pts[0].X != pts[3].X || pts[1].X != pts[2].X || pts[1].X == pts[0].X {
		return pointF{}, false
	}
	m := measureLabel(label, k)
	gap := float64(m.w)/2 + uiPx(4)
	if pts[1].X < pts[0].X {
		gap = -gap
	}
	return pointF{X: pts[1].X + gap, Y: (pts[1].Y + pts[2].Y) / 2}, true
}

// outerSpot is a label's place on the outer side of its own line.
type outerSpot struct {
	at  pointF
	seg int
}

// longestSegment is the index of the longest axis-aligned segment of pts and
// whether it is vertical; -1 when there is none.
func longestSegment(pts []pointF) (seg int, vertical bool) {
	seg, best := -1, 0.0
	for s := 0; s+1 < len(pts); s++ {
		dx, dy := math.Abs(pts[s+1].X-pts[s].X), math.Abs(pts[s+1].Y-pts[s].Y)
		if (dx != 0 && dy != 0) || dx+dy <= best {
			continue
		}
		seg, best, vertical = s, dx+dy, dx == 0
	}
	return seg, vertical
}

// outerSpots finds, for each labelled route that runs side by side with
// another route joining the same two nodes, the spot for its label on the
// outer side of its own line: to the left of the left one of two vertical
// lines and to the right of the right one, above the upper of two horizontal
// lines and below the lower. The label is level with where the two lines
// overlap, so each reads as belonging to the line it touches and neither
// covers the other. Routes with no such partner, or whose longest legs are
// not parallel, get no entry and keep the ordinary placement.
func outerSpots(routes []routeItem, shapes []labelShape) map[int]outerSpot {
	out := map[int]outerSpot{}
	for i, r := range routes {
		if !r.labelled || len(r.pts) < 2 || r.edge.LabelPlacement != LabelOnLine || r.edge.FromID == r.edge.ToID {
			continue
		}
		si, vert := longestSegment(r.pts)
		if si < 0 {
			continue
		}
		// The line is outermost when every parallel partner lies to the same
		// side of it; a line between two others has no outer side.
		partners, before, after := 0, 0, 0
		lo, hi := math.Inf(-1), math.Inf(1)
		a0, a1 := r.pts[si], r.pts[si+1]
		for j, o := range routes {
			if j == i || len(o.pts) < 2 || !sameNodePair(r.edge, o.edge) {
				continue
			}
			sj, vj := longestSegment(o.pts)
			if sj < 0 || vj != vert {
				continue
			}
			b0, b1 := o.pts[sj], o.pts[sj+1]
			var from, to, bAt, aAt float64
			if vert {
				from, to = math.Max(math.Min(a0.Y, a1.Y), math.Min(b0.Y, b1.Y)), math.Min(math.Max(a0.Y, a1.Y), math.Max(b0.Y, b1.Y))
				bAt, aAt = b0.X, a0.X
			} else {
				from, to = math.Max(math.Min(a0.X, a1.X), math.Min(b0.X, b1.X)), math.Min(math.Max(a0.X, a1.X), math.Max(b0.X, b1.X))
				bAt, aAt = b0.Y, a0.Y
			}
			if to <= from || bAt == aAt {
				continue
			}
			partners++
			if bAt > aAt {
				before++ // the partner is on the far side: this line is the lesser
			} else {
				after++
			}
			lo, hi = math.Max(lo, from), math.Min(hi, to)
		}
		if partners == 0 || (before > 0 && after > 0) || hi <= lo {
			continue
		}
		m := shapes[i]
		if vert {
			gap := float64(m.w)/2 + float64(m.f.clearance()) + uiPx(3)
			x := a0.X - gap
			if after > 0 {
				x = a0.X + gap
			}
			out[i] = outerSpot{pointF{X: x, Y: (lo + hi) / 2}, si}
		} else {
			gap := float64(m.f.lh*m.lines)/2 + float64(m.f.clearance()) + uiPx(3)
			y := a0.Y - gap
			if after > 0 {
				y = a0.Y + gap
			}
			out[i] = outerSpot{pointF{X: (lo + hi) / 2, Y: y}, si}
		}
	}
	return out
}

// sameNodePair reports whether a and b join the same two nodes, in either
// direction.
func sameNodePair(a, b *GraphEdge) bool {
	return (a.FromID == b.FromID && a.ToID == b.ToID) || (a.FromID == b.ToID && a.ToID == b.FromID)
}

// hasParallel reports whether another drawn edge joins the same two nodes as e.
func (g *Graph) hasParallel(e *GraphEdge) bool {
	if e.FromID == e.ToID {
		return false
	}
	for _, o := range g.edges {
		if o != e && !o.Hidden && sameNodePair(e, o) {
			return true
		}
	}
	return false
}
