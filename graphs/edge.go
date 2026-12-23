package graphs

import (
	"image/color"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// pointF is a float-precision point used for edge geometry. World-space node
// positions stay int (matching Rect), but path math benefits from sub-pixel
// resolution so curves don't wobble at non-integer zoom levels.
type pointF struct{ X, Y float64 }

func (p pointF) toPoint() render.Point {
	return render.Point{X: int(math.Round(p.X)), Y: int(math.Round(p.Y))}
}

// bezierSegments controls how finely cubic Beziers are sampled. 24 is smooth
// at typical screen sizes and well below the perf knee for hundreds of edges.
const bezierSegments = 24

// rectExit returns the point at which the segment from→to exits the
// axis-aligned rect r. If from is inside r and to is outside, the result lies
// on r's boundary along the segment. If both are outside or the segment
// doesn't cross, the original from is returned.
func rectExit(r render.Rect, from, to pointF) pointF {
	// Liang–Barsky-style: parameterize p(t) = from + t*(to-from), find the
	// largest 0<t<=1 where the segment is still inside r on every axis. The
	// exit point is at that t.
	dx := to.X - from.X
	dy := to.Y - from.Y
	if dx == 0 && dy == 0 {
		return from
	}
	tExit := 1.0
	rxL, rxR := float64(r.X), float64(r.X+r.W)
	ryT, ryB := float64(r.Y), float64(r.Y+r.H)

	// The crossed edge is snapped exactly: from + t*d lands a rounding error
	// off it (50 + 0.2*-250 is -2.8e-15, not 0), and rectSide compares
	// boundary coordinates exactly.
	snapX, snapY := math.NaN(), math.NaN()
	tryT := func(t float64, x, y float64) {
		if t > 0 && t < tExit {
			tExit, snapX, snapY = t, x, y
		}
	}
	if dx > 0 {
		tryT((rxR-from.X)/dx, rxR, math.NaN())
	} else if dx < 0 {
		tryT((rxL-from.X)/dx, rxL, math.NaN())
	}
	if dy > 0 {
		tryT((ryB-from.Y)/dy, math.NaN(), ryB)
	} else if dy < 0 {
		tryT((ryT-from.Y)/dy, math.NaN(), ryT)
	}
	p := pointF{X: from.X + tExit*dx, Y: from.Y + tExit*dy}
	if !math.IsNaN(snapX) {
		p.X = snapX
	}
	if !math.IsNaN(snapY) {
		p.Y = snapY
	}
	return p
}

// rectSide reports which side of r a boundary point p lies on, so we can pick
// the outward normal for bezier control points and clean orthogonal elbows.
type rectSide int

const (
	sideRight rectSide = iota
	sideLeft
	sideTop
	sideBottom
)

func sideForExit(r render.Rect, p pointF) rectSide {
	// Pick the side with the smallest absolute distance from the point.
	dL := math.Abs(p.X - float64(r.X))
	dR := math.Abs(p.X - float64(r.X+r.W))
	dT := math.Abs(p.Y - float64(r.Y))
	dB := math.Abs(p.Y - float64(r.Y+r.H))
	min := dL
	side := sideLeft
	if dR < min {
		min, side = dR, sideRight
	}
	if dT < min {
		min, side = dT, sideTop
	}
	if dB < min {
		side = sideBottom
	}
	return side
}

func outwardNormal(side rectSide) pointF {
	switch side {
	case sideLeft:
		return pointF{X: -1, Y: 0}
	case sideRight:
		return pointF{X: 1, Y: 0}
	case sideTop:
		return pointF{X: 0, Y: -1}
	case sideBottom:
		return pointF{X: 0, Y: 1}
	}
	return pointF{}
}

// straightPath returns the two-point polyline for a straight edge between two
// rects. Endpoints are clipped to each rect's border along the centre-to-
// centre line so the edge doesn't disappear inside the node.
func straightPath(a, b render.Rect) []pointF {
	return appendStraightPath(make([]pointF, 0, 2), a, b)
}

// appendStraightPath appends straightPath(a, b)'s two points to dst, so a
// caller laying out many straight edges can share one backing array.
func appendStraightPath(dst []pointF, a, b render.Rect) []pointF {
	cA := pointF{X: float64(a.X) + float64(a.W)/2, Y: float64(a.Y) + float64(a.H)/2}
	cB := pointF{X: float64(b.X) + float64(b.W)/2, Y: float64(b.Y) + float64(b.H)/2}
	return append(dst, rectExit(a, cA, cB), rectExit(b, cB, cA))
}

// orthogonalPath returns a three-point polyline with a single right-angle
// bend. The bend axis is chosen by which centre-to-centre delta is larger:
// horizontal-first when |dx|>=|dy|, otherwise vertical-first. It does not
// route around intervening nodes.
func orthogonalPath(a, b render.Rect) []pointF {
	cA := pointF{X: float64(a.X) + float64(a.W)/2, Y: float64(a.Y) + float64(a.H)/2}
	cB := pointF{X: float64(b.X) + float64(b.W)/2, Y: float64(b.Y) + float64(b.H)/2}
	dx := cB.X - cA.X
	dy := cB.Y - cA.Y
	horizontalFirst := math.Abs(dx) >= math.Abs(dy)

	var startSide, endSide rectSide
	if horizontalFirst {
		if dx >= 0 {
			startSide, endSide = sideRight, sideLeft
		} else {
			startSide, endSide = sideLeft, sideRight
		}
	} else {
		if dy >= 0 {
			startSide, endSide = sideBottom, sideTop
		} else {
			startSide, endSide = sideTop, sideBottom
		}
	}
	start := sideMidpoint(a, startSide)
	end := sideMidpoint(b, endSide)

	var bend pointF
	if horizontalFirst {
		bend = pointF{X: end.X, Y: start.Y}
	} else {
		bend = pointF{X: start.X, Y: end.Y}
	}
	return []pointF{start, bend, end}
}

// manhattanPath returns a four-point polyline with two right-angle bends
// routed through the vertical midline between a and b. The path always
// exits the source on the side facing the target (right when target is to
// the right; left otherwise) and enters the target on the opposite side,
// keeping the perpendicular leg in the channel between the two rects.
//
// This is the right routing for tree- and sitemap-style diagrams where
// children stack to the parent's right: every arrow exits the parent's
// right edge, travels vertically in the gap, and enters the child's left.
// The basic three-point orthogonalPath bends on the target's centerline
// instead, which can route through a sibling node when one sits between
// the endpoints — manhattanPath sidesteps that by keeping the bend in the
// gap. Best when sources and targets occupy disjoint X ranges.
func manhattanPath(a, b render.Rect) []pointF {
	cA := pointF{X: float64(a.X) + float64(a.W)/2, Y: float64(a.Y) + float64(a.H)/2}
	cB := pointF{X: float64(b.X) + float64(b.W)/2, Y: float64(b.Y) + float64(b.H)/2}
	var startSide, endSide rectSide
	if cB.X >= cA.X {
		startSide, endSide = sideRight, sideLeft
	} else {
		startSide, endSide = sideLeft, sideRight
	}
	start := sideMidpoint(a, startSide)
	end := sideMidpoint(b, endSide)
	midX := (start.X + end.X) / 2
	return []pointF{
		start,
		{X: midX, Y: start.Y},
		{X: midX, Y: end.Y},
		end,
	}
}

// sideMidpoint returns the centre point of one of r's four sides.
func sideMidpoint(r render.Rect, s rectSide) pointF {
	switch s {
	case sideLeft:
		return pointF{X: float64(r.X), Y: float64(r.Y) + float64(r.H)/2}
	case sideRight:
		return pointF{X: float64(r.X + r.W), Y: float64(r.Y) + float64(r.H)/2}
	case sideTop:
		return pointF{X: float64(r.X) + float64(r.W)/2, Y: float64(r.Y)}
	case sideBottom:
		return pointF{X: float64(r.X) + float64(r.W)/2, Y: float64(r.Y + r.H)}
	}
	return pointF{}
}

// bezierPath returns a sampled cubic-Bezier polyline. The control points are
// offset perpendicular from each rect's exit side so the curve leaves and
// enters its endpoints normal to the node border. offset = max(40, dist/3)
// keeps the curve loose for short edges and tight for long ones.
func bezierPath(a, b render.Rect) []pointF {
	cA := pointF{X: float64(a.X) + float64(a.W)/2, Y: float64(a.Y) + float64(a.H)/2}
	cB := pointF{X: float64(b.X) + float64(b.W)/2, Y: float64(b.Y) + float64(b.H)/2}
	exitA := rectExit(a, cA, cB)
	exitB := rectExit(b, cB, cA)
	sideA := sideForExit(a, exitA)
	sideB := sideForExit(b, exitB)
	nA := outwardNormal(sideA)
	nB := outwardNormal(sideB)

	dx := exitB.X - exitA.X
	dy := exitB.Y - exitA.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	offset := dist / 3
	if offset < 40 {
		offset = 40
	}

	c1 := pointF{X: exitA.X + nA.X*offset, Y: exitA.Y + nA.Y*offset}
	c2 := pointF{X: exitB.X + nB.X*offset, Y: exitB.Y + nB.Y*offset}

	out := make([]pointF, bezierSegments+1)
	for i := 0; i <= bezierSegments; i++ {
		t := float64(i) / float64(bezierSegments)
		out[i] = cubicBezierPoint(exitA, c1, c2, exitB, t)
	}
	return out
}

func cubicBezierPoint(p0, p1, p2, p3 pointF, t float64) pointF {
	u := 1 - t
	uu := u * u
	uuu := uu * u
	tt := t * t
	ttt := tt * t
	return pointF{
		X: uuu*p0.X + 3*uu*t*p1.X + 3*u*tt*p2.X + ttt*p3.X,
		Y: uuu*p0.Y + 3*uu*t*p1.Y + 3*u*tt*p2.Y + ttt*p3.Y,
	}
}

// drawThickLine renders a single anti-aliased line segment of the given
// stroke width. Kept as a small wrapper around render.DrawAALine so
// callers inside this package read the same way regardless of segment
// count.
func drawThickLine(target canvas.Surface, p0, p1 pointF, w int, c color.RGBA) {
	if w <= 0 {
		w = 1
	}
	render.DrawAALine(target, p0.X, p0.Y, p1.X, p1.Y, float64(w), c)
}

// drawPolyline renders pts as a single anti-aliased stroke with round
// joins so the bends never stair-step. A single tessellated stroke is
// also visibly smoother than the previous "stamp a square per pixel"
// rasterisation when stroke width > 1.
func drawPolyline(target canvas.Surface, pts []pointF, w int, c color.RGBA) {
	if len(pts) < 2 || w <= 0 {
		return
	}
	pp := make([][2]float64, len(pts))
	for i, p := range pts {
		pp[i] = [2]float64{p.X, p.Y}
	}
	render.DrawAAPolyline(target, pp, float64(w), c)
}

// markerDims returns the (length, half-width) of a marker. Markers
// have a minimum size that's independent of stroke width — a thin
// edge still needs a recognisable arrowhead — and then scale UP
// for thicker edges so the head doesn't disappear under a chunky
// line.
//
// The minimums (10×5 for arrow, 14×7 for triangles, 7×5 for
// diamonds) are calibrated so the head is clearly visible at
// width=1 (the new theme default) without dominating at width=4.
func markerDims(kind EdgeMarker, strokeW int) (length, half float64) {
	sw := float64(strokeW)
	if sw < 1 {
		sw = 1
	}
	switch kind {
	case MarkerArrow:
		// 7.5×3.75 at the width=1 default — 3/4 of the previous
		// arrow head. Grows ~1.5px per stroke unit so a 3px edge
		// gets a 12×6 head — still proportional, never disappears.
		return 7.5 + 1.5*sw, 3.75 + 0.75*sw
	case MarkerOpenTriangle, MarkerFilledTriangle:
		// 16×8 at width=1. UML inheritance triangles need extra
		// room to read as outlined-vs-filled.
		return 13 + 3*sw, 6.5 + 1.5*sw
	case MarkerOpenDiamond, MarkerFilledDiamond:
		// Diamonds are drawn as two segments meeting at left-right
		// midline, so total length is 2*length; pick a smaller
		// length per side. 8×6 per-side at width=1.
		return 6.5 + 1.5*sw, 4.5 + sw
	case MarkerOpenArrow:
		// Same footprint as the filled arrow, so switching a head between
		// filled and open never moves the edge.
		return 7.5 + 1.5*sw, 3.75 + 0.75*sw
	case MarkerCross:
		// A square X: length is the side, half the half-side.
		side := 7 + 1.5*sw
		return side, side / 2
	case MarkerCircle, MarkerLollipop:
		r := 3.5 + 0.75*sw
		return 2 * r, r
	case MarkerOne:
		return erBarB + 1, erHalf + 0.5*sw
	case MarkerZeroOrOne:
		return erZeroRingAt + erRing + 0.5, erHalf + 0.5*sw
	case MarkerOneOrMore:
		return erFoot + erBarGap + 1, erHalf + 0.5*sw
	case MarkerZeroOrMore:
		return erFoot + erMoreRingAt + erRing + 0.5, erHalf + 0.5*sw
	}
	return 0, 0
}

// ER marker geometry, in pixels along the edge measured back from the tip.
// The bars, ring and foot are fixed in size: only the foot's spread and the
// stroke follow the edge width, so cardinalities stay legible side by side.
const (
	erBarA       = 2.0  // nearer bar of the "exactly one" pair, and the lone bar of zero-or-one
	erBarB       = 6.0  // farther bar of the "exactly one" pair
	erHalf       = 5.0  // base half-width of a bar or the foot's spread
	erRing       = 3.5  // radius of the "zero" ring
	erZeroRingAt = 9.0  // zero-or-one: ring centre
	erFoot       = 10.0 // crow's foot: apex distance from the tip
	erBarGap     = 3.0  // one-or-more: bar distance past the foot's apex
	erMoreRingAt = 5.0  // zero-or-more: ring centre past the foot's apex
)

// drawArrowhead paints a filled triangle at tip pointing along dir. Uses
// the AA filled-triangle primitive in render so the slanted edges
// rasterise smooth instead of stair-stepping.
func drawArrowhead(target canvas.Surface, tip, dir pointF, length, half float64, c color.RGBA) {
	mag := math.Sqrt(dir.X*dir.X + dir.Y*dir.Y)
	if mag == 0 {
		return
	}
	ux, uy := dir.X/mag, dir.Y/mag
	px, py := -uy, ux
	baseCentre := pointF{X: tip.X - ux*length, Y: tip.Y - uy*length}
	baseLeft := pointF{X: baseCentre.X + px*half, Y: baseCentre.Y + py*half}
	baseRight := pointF{X: baseCentre.X - px*half, Y: baseCentre.Y - py*half}
	render.DrawAAFilledTriangle(target,
		[2]float64{tip.X, tip.Y},
		[2]float64{baseLeft.X, baseLeft.Y},
		[2]float64{baseRight.X, baseRight.Y},
		c)
}

// drawOpenTriangle outlines an AA triangle pointing along dir at tip.
func drawOpenTriangle(target canvas.Surface, tip, dir pointF, length, half float64, strokeW int, c color.RGBA) {
	mag := math.Sqrt(dir.X*dir.X + dir.Y*dir.Y)
	if mag == 0 {
		return
	}
	ux, uy := dir.X/mag, dir.Y/mag
	px, py := -uy, ux
	baseCentre := pointF{X: tip.X - ux*length, Y: tip.Y - uy*length}
	baseLeft := pointF{X: baseCentre.X + px*half, Y: baseCentre.Y + py*half}
	baseRight := pointF{X: baseCentre.X - px*half, Y: baseCentre.Y - py*half}
	sw := float64(strokeW)
	if sw < 1 {
		sw = 1
	}
	render.DrawAAStrokePolygon(target, [][2]float64{
		{tip.X, tip.Y},
		{baseLeft.X, baseLeft.Y},
		{baseRight.X, baseRight.Y},
	}, sw, c)
}

// drawDiamond paints an AA diamond (rhombus) extending 2*length back
// along dir from tip. half is the perpendicular half-width.
func drawDiamond(target canvas.Surface, tip, dir pointF, length, half float64, strokeW int, filled bool, c color.RGBA) {
	mag := math.Sqrt(dir.X*dir.X + dir.Y*dir.Y)
	if mag == 0 {
		return
	}
	ux, uy := dir.X/mag, dir.Y/mag
	px, py := -uy, ux
	front := tip
	back := pointF{X: tip.X - ux*(2*length), Y: tip.Y - uy*(2*length)}
	mid := pointF{X: tip.X - ux*length, Y: tip.Y - uy*length}
	left := pointF{X: mid.X + px*half, Y: mid.Y + py*half}
	right := pointF{X: mid.X - px*half, Y: mid.Y - py*half}
	if filled {
		render.DrawAAFilledQuad(target,
			[2]float64{front.X, front.Y},
			[2]float64{left.X, left.Y},
			[2]float64{back.X, back.Y},
			[2]float64{right.X, right.Y},
			c)
		return
	}
	sw := float64(strokeW)
	if sw < 1 {
		sw = 1
	}
	render.DrawAAStrokePolygon(target, [][2]float64{
		{front.X, front.Y},
		{left.X, left.Y},
		{back.X, back.Y},
		{right.X, right.Y},
	}, sw, c)
}

// drawEdgeMarker dispatches by EdgeMarker kind to the right shape painter.
// Marker dimensions come from markerDims so heads scale with stroke width, and
// are drawn at the UI scale.
func drawEdgeMarker(target canvas.Surface, tip, dir pointF, kind EdgeMarker, strokeW int, c color.RGBA) {
	u := render.UIScale()
	drawEdgeMarkerScaled(target, tip, dir, kind, strokeW, scaledEdgeWidth(strokeW, u), u, c)
}

// drawEdgeMarkerScaled is drawEdgeMarker at scale k (an edge scale, which
// includes the UI scale): the head is k times the size it has for an edge of
// width w at UI scale 1, and its own strokes are drawn strokeW wide (w scaled,
// never under a pixel).
func drawEdgeMarkerScaled(target canvas.Surface, tip, dir pointF, kind EdgeMarker, w, strokeW int, k float64, c color.RGBA) {
	if kind == MarkerNone {
		return
	}
	length, half := markerDims(kind, w)
	length, half = length*k, half*k
	switch kind {
	case MarkerArrow:
		drawArrowhead(target, tip, dir, length, half, c)
	case MarkerOpenTriangle:
		drawOpenTriangle(target, tip, dir, length, half, strokeW, c)
	case MarkerFilledTriangle:
		drawArrowhead(target, tip, dir, length, half, c)
	case MarkerOpenDiamond:
		drawDiamond(target, tip, dir, length, half, strokeW, false, c)
	case MarkerFilledDiamond:
		drawDiamond(target, tip, dir, length, half, strokeW, true, c)
	case MarkerOpenArrow, MarkerCross, MarkerCircle, MarkerLollipop,
		MarkerOne, MarkerZeroOrOne, MarkerOneOrMore, MarkerZeroOrMore:
		length, half = length/k, half/k
		drawStrokeMarker(target, tip, dir, kind, length, half, strokeW, k, markerInset(kind, w), c)
	}
}

// drawStrokeMarker paints the markers built from strokes and rings. Each one
// also draws the stretch of line the router cut away (the inset), because a
// hollow ring or an open head would otherwise leave a gap between the route
// and the marker. Everything lands between tip-inset and tip along dir, and
// within half of the edge's axis.
//
// length, half and inset are at scale 1, and k scales every distance along and
// across the axis and every ring radius; strokeW is the stroke as drawn.
func drawStrokeMarker(target canvas.Surface, tip, dir pointF, kind EdgeMarker, length, half float64, strokeW int, k float64, inset float64, c color.RGBA) {
	mag := math.Sqrt(dir.X*dir.X + dir.Y*dir.Y)
	if mag == 0 {
		return
	}
	ux, uy := dir.X/mag, dir.Y/mag
	px, py := -uy, ux
	sw := float64(strokeW)
	if sw < 1 {
		sw = 1
	}
	// at returns the point d pixels back from the tip and o to the side.
	at := func(d, o float64) pointF {
		d, o = d*k, o*k
		return pointF{X: tip.X - ux*d + px*o, Y: tip.Y - uy*d + py*o}
	}
	// stem draws the axis between two distances back from the tip.
	stem := func(from, to float64) {
		if from == to {
			return
		}
		render.DrawAALine(target, at(from, 0).X, at(from, 0).Y, at(to, 0).X, at(to, 0).Y, sw, c)
	}
	bar := func(d, h float64) {
		a, b := at(d, -h), at(d, h)
		render.DrawAALine(target, a.X, a.Y, b.X, b.Y, sw, c)
	}
	ring := func(d float64) {
		ctr := at(d, 0)
		render.DrawCircleOutline(target, ctr.X, ctr.Y, erRing*k-sw/2, sw, c)
	}
	foot := func() {
		apex := at(erFoot, 0)
		for _, o := range []float64{-half, half} {
			p := at(0, o)
			render.DrawAALine(target, apex.X, apex.Y, p.X, p.Y, sw, c)
		}
	}
	switch kind {
	case MarkerOpenArrow:
		stem(inset, 0)
		l, r := at(length, half), at(length, -half)
		drawPolyline(target, []pointF{l, tip, r}, strokeW, c)
	case MarkerCross:
		stem(inset, length/2)
		for _, o := range []float64{-half, half} {
			a, b := at(0, o), at(length, -o)
			render.DrawAALine(target, a.X, a.Y, b.X, b.Y, sw, c)
		}
	case MarkerCircle:
		stem(inset, length)
		ctr := at(half, 0)
		render.DrawFilledCircle(target, ctr.X, ctr.Y, half*k, c)
	case MarkerLollipop:
		stem(inset, length)
		ctr := at(half, 0)
		render.DrawCircleOutline(target, ctr.X, ctr.Y, half*k-sw/2, sw, c)
	case MarkerOne:
		stem(inset, 0)
		bar(erBarA, half)
		bar(erBarB, half)
	case MarkerZeroOrOne:
		stem(erZeroRingAt-erRing, 0)
		stem(inset, erZeroRingAt+erRing)
		bar(erBarA, half)
		ring(erZeroRingAt)
	case MarkerOneOrMore:
		stem(inset, 0)
		foot()
		bar(erFoot+erBarGap, half)
	case MarkerZeroOrMore:
		stem(erFoot+erMoreRingAt-erRing, 0)
		stem(inset, erFoot+erMoreRingAt+erRing)
		foot()
		ring(erFoot + erMoreRingAt)
	}
}

// markerInset returns the distance in pixels by which the polyline should
// terminate short of the target node so the arrow head sits in clear
// space and is always visible. Returns 0 when no marker draws — the
// polyline runs all the way to the boundary as before.
//
// 2px of headroom past the marker length keeps the arrow tip clearly
// proud of the target's border rather than touching it (the visual
// "kissing the box" tipping point at which the head reads as merged
// with the node's border).
func markerInset(kind EdgeMarker, strokeW int) float64 {
	if kind == MarkerNone {
		return 0
	}
	length, _ := markerDims(kind, strokeW)
	switch kind {
	case MarkerOpenDiamond, MarkerFilledDiamond:
		// Diamonds extend 2*length back from the tip.
		return 2*length + 2
	default:
		return length + 2
	}
}

// shortenEndpoint moves pts[idx] inward along the segment connecting it
// to its neighbour by `inset` pixels. Returns the ORIGINAL endpoint as
// `tip` so the marker can be drawn tip-on-boundary while the polyline
// terminates short of it. idx must be 0 (shorten from start) or
// len(pts)-1 (shorten from end). No-op when the segment is shorter than
// `inset` — the marker handles its own clipping in that degenerate case.
func shortenEndpoint(pts []pointF, idx int, inset float64) (tip pointF, dir pointF) {
	if inset <= 0 || len(pts) < 2 {
		if idx < 0 || idx >= len(pts) {
			return pointF{}, pointF{X: 1}
		}
		// No inset — return tip + a direction taken from the adjacent vertex.
		tip = pts[idx]
		if idx == 0 {
			dir = pointF{X: pts[0].X - pts[1].X, Y: pts[0].Y - pts[1].Y}
		} else {
			dir = pointF{X: pts[idx].X - pts[idx-1].X, Y: pts[idx].Y - pts[idx-1].Y}
		}
		return tip, dir
	}
	var nbr pointF
	if idx == 0 {
		tip = pts[0]
		nbr = pts[1]
	} else {
		tip = pts[idx]
		nbr = pts[idx-1]
	}
	dx := tip.X - nbr.X
	dy := tip.Y - nbr.Y
	segLen := math.Sqrt(dx*dx + dy*dy)
	if segLen <= inset {
		// Segment too short to inset cleanly — leave the endpoint and let the
		// marker render at the boundary.
		return tip, pointF{X: dx, Y: dy}
	}
	ux, uy := dx/segLen, dy/segLen
	pts[idx] = pointF{X: tip.X - ux*inset, Y: tip.Y - uy*inset}
	return tip, pointF{X: dx, Y: dy}
}

// dashPattern returns the (dash, gap) lengths in screen pixels at UI scale 1
// for a given LineStyle. For solid we return (0, 0) which the caller treats as "draw the
// whole line continuously".
func dashPattern(style LineStyle) (dash, gap float64) {
	switch style {
	case LineDashed:
		return 8, 4
	case LineDotted:
		return 1.5, 4
	default:
		return 0, 0
	}
}

// drawPolylineStyled renders pts with the given line style. Solid routes
// to the AA polyline stroke; dashed/dotted walks the polyline tracking
// the dash period and emits a short AA line per "on" segment. Each dash
// is its own tessellated stroke so the ends rasterise round-capped
// instead of pixel-square — matches MUI's strokeDasharray look.
func drawPolylineStyled(target canvas.Surface, pts []pointF, w int, style LineStyle, c color.RGBA) {
	if len(pts) < 2 {
		return
	}
	dash, gap := dashPattern(style)
	if dash == 0 && gap == 0 {
		drawPolyline(target, pts, w, c)
		return
	}
	dash, gap = uiPx(dash), uiPx(gap)
	period := dash + gap
	cumulative := 0.0
	for i := 1; i < len(pts); i++ {
		p0, p1 := pts[i-1], pts[i]
		dx := p1.X - p0.X
		dy := p1.Y - p0.Y
		segLen := math.Sqrt(dx*dx + dy*dy)
		if segLen == 0 {
			continue
		}
		ux, uy := dx/segLen, dy/segLen
		walked := 0.0
		// Each iteration emits one dash plus a gap. Honour the cumulative
		// phase so the pattern continues seamlessly across joints.
		for walked < segLen {
			phase := math.Mod(cumulative+walked, period)
			var dashStart, dashEnd float64
			if phase < dash {
				dashStart = walked
				dashEnd = walked + (dash - phase)
			} else {
				// Currently in gap — jump to the next dash boundary.
				walked += period - phase
				continue
			}
			if dashEnd > segLen {
				dashEnd = segLen
			}
			x0 := p0.X + ux*dashStart
			y0 := p0.Y + uy*dashStart
			x1 := p0.X + ux*dashEnd
			y1 := p0.Y + uy*dashEnd
			render.DrawAALine(target, x0, y0, x1, y1, float64(w), c)
			walked = dashEnd + gap
		}
		cumulative += segLen
	}
}

// polylineLength returns the total arc length of pts. Used by label
// placement to find the midpoint deterministically.
func polylineLength(pts []pointF) float64 {
	total := 0.0
	for i := 1; i < len(pts); i++ {
		dx := pts[i].X - pts[i-1].X
		dy := pts[i].Y - pts[i-1].Y
		total += math.Sqrt(dx*dx + dy*dy)
	}
	return total
}

// pointAtArcLength returns the point (and local segment direction) at arc
// length t from the start of pts. Clamps to the endpoints when t is out of
// range. Used by label placement so labels always sit on the path.
func pointAtArcLength(pts []pointF, t float64) (pointF, pointF) {
	if len(pts) < 2 {
		return pointF{}, pointF{X: 1}
	}
	if t <= 0 {
		dx := pts[1].X - pts[0].X
		dy := pts[1].Y - pts[0].Y
		return pts[0], pointF{X: dx, Y: dy}
	}
	walked := 0.0
	for i := 1; i < len(pts); i++ {
		dx := pts[i].X - pts[i-1].X
		dy := pts[i].Y - pts[i-1].Y
		segLen := math.Sqrt(dx*dx + dy*dy)
		if walked+segLen >= t {
			frac := (t - walked) / segLen
			return pointF{
				X: pts[i-1].X + dx*frac,
				Y: pts[i-1].Y + dy*frac,
			}, pointF{X: dx, Y: dy}
		}
		walked += segLen
	}
	last := pts[len(pts)-1]
	prev := pts[len(pts)-2]
	return last, pointF{X: last.X - prev.X, Y: last.Y - prev.Y}
}

// edgePath returns the polyline for the given edge style between two rects.
// It is the single dispatch point used by both rendering and edge-creation
// preview logic.
func edgePath(style EdgeStyle, a, b render.Rect) []pointF {
	switch style {
	case EdgeOrthogonal:
		return orthogonalPath(a, b)
	case EdgeManhattan:
		return manhattanPath(a, b)
	case EdgeBezier:
		return bezierPath(a, b)
	default:
		return straightPath(a, b)
	}
}

// edgeTipDirection returns the unit direction at the tip of a polyline (the
// last segment), used to orient the arrowhead.
func edgeTipDirection(pts []pointF) pointF {
	if len(pts) < 2 {
		return pointF{X: 1, Y: 0}
	}
	a := pts[len(pts)-2]
	b := pts[len(pts)-1]
	return pointF{X: b.X - a.X, Y: b.Y - a.Y}
}

// drawEdgeMidLabel renders s near the polyline's midpoint by arc length.
// LabelAbove sits the text a few pixels above the line so it doesn't overlap
// it; LabelOnLine centres it on the line over a backing rectangle in
// backing's colour (the canvas), so the line appears to pass behind the text.
// s may hold several lines separated by "\n"; each is centred on the
// midpoint and the block grows upward (above) or both ways (on line).
func drawEdgeMidLabel(target canvas.Surface, pts []pointF, s string, placement EdgeLabelPlacement, c, backing color.RGBA) {
	if s == "" || len(pts) < 2 {
		return
	}
	at, _ := pointAtArcLength(pts, polylineLength(pts)/2)
	drawEdgeLabelAt(target, at, s, placement, c, backing)
}

// drawEdgeLabelAt draws a mid label centred on at; see drawEdgeMidLabel.
func drawEdgeLabelAt(target canvas.Surface, at pointF, s string, placement EdgeLabelPlacement, c, backing color.RGBA) {
	drawEdgeLabelScaled(target, at, s, placement, c, backing, render.UIScale(), false)
}

// drawEdgeLabelScaled is drawEdgeLabelAt at scale k. forceBacking lays the
// backing under a LabelAbove label too, for a label that has to sit over
// another line: the text stays readable and the line stops short of it.
// backing's alpha of 0 draws none either way.
func drawEdgeLabelScaled(target canvas.Surface, at pointF, s string, placement EdgeLabelPlacement, c, backing color.RGBA, k float64, forceBacking bool) {
	if s == "" {
		return
	}
	lines := strings.Split(s, "\n")
	f := labelFontAt(k)
	lh, ascent := f.lh, f.ascent
	pad := max(1, f.scaled(labelBackingPad))
	clear := f.clearance()
	switch {
	case placement == LabelOnLine:
		blockW := 0
		for _, ln := range lines {
			blockW = max(blockW, f.width(ln))
		}
		blockH := lh * len(lines)
		top := int(math.Round(at.Y)) - blockH/2
		left := int(math.Round(at.X)) - blockW/2
		if backing.A != 0 {
			render.DrawFilledRects(target, []render.Rect{{
				X: left - pad, Y: top - pad,
				W: blockW + 2*pad, H: blockH + 2*pad,
			}}, backing)
		}
		for i, ln := range lines {
			x := int(math.Round(at.X)) - f.width(ln)/2
			render.DrawUITextZoomed(target, ln, x, top+i*lh+ascent, c, f.k)
		}
	default:
		// The last line keeps the single-line position (4 px above the
		// midpoint) so one-line labels draw exactly as before.
		if forceBacking && backing.A != 0 {
			box := edgeLabelBoxK(at, s, placement, k)
			render.DrawFilledRects(target, []render.Rect{{
				X: box.X + clear - pad, Y: box.Y + clear - pad,
				W: box.W - 2*clear + 2*pad, H: box.H - 2*clear + 2*pad,
			}}, backing)
		}
		for i, ln := range lines {
			x := int(at.X) - f.width(ln)/2
			y := int(at.Y) - f.scaled(4) - (len(lines)-1-i)*lh
			render.DrawUITextZoomed(target, ln, x, y, c, f.k)
		}
	}
}

// labelBackingPad is the margin of canvas colour around an on-line label, so
// the line stops visibly short of the glyphs.
const labelBackingPad = 3 // conformance:ignore custom-spacing -- world-unit margin around label glyphs, not theme spacing

// drawEdgeEndLabel renders an endpoint label (e.g. multiplicity) near pts[end].
// atStart=true places the label near pts[0], otherwise near pts[len-1]. The
// label is offset perpendicular to the local segment so it doesn't sit on
// top of any marker.
func drawEdgeEndLabel(target canvas.Surface, pts []pointF, s string, atStart bool, c color.RGBA) {
	drawEdgeEndLabelScaled(target, pts, s, atStart, c, render.UIScale())
}

// drawEdgeEndLabelScaled is drawEdgeEndLabel at edge scale k: the text and both
// offsets shrink together.
func drawEdgeEndLabelScaled(target canvas.Surface, pts []pointF, s string, atStart bool, c color.RGBA, k float64) {
	if s == "" || len(pts) < 2 {
		return
	}
	var anchor pointF
	var seg pointF
	if atStart {
		anchor = pts[0]
		seg = pointF{X: pts[1].X - pts[0].X, Y: pts[1].Y - pts[0].Y}
	} else {
		anchor = pts[len(pts)-1]
		seg = pointF{X: pts[len(pts)-1].X - pts[len(pts)-2].X, Y: pts[len(pts)-1].Y - pts[len(pts)-2].Y}
	}
	mag := math.Sqrt(seg.X*seg.X + seg.Y*seg.Y)
	if mag == 0 {
		return
	}
	ux, uy := seg.X/mag, seg.Y/mag
	// Step inward 14 px from the endpoint along the segment so we sit clear
	// of any marker, then nudge perpendicular by 8 px so we sit beside the
	// line instead of on it.
	inward := 14 * k
	if atStart {
		anchor = pointF{X: anchor.X + ux*inward, Y: anchor.Y + uy*inward}
	} else {
		anchor = pointF{X: anchor.X - ux*inward, Y: anchor.Y - uy*inward}
	}
	px, py := -uy, ux
	off := 8 * k
	zoom := textZoom(k)
	textW := render.MeasureUITextZoomed(s, zoom)
	x := int(anchor.X+px*off) - textW/2
	y := int(anchor.Y + py*off)
	render.DrawUITextZoomed(target, s, x, y, c, zoom)
}

// selfLoopOut is how far a self-loop reaches out of its node, in world units
// at UI scale 1, and selfLoopMinSpan the least gap between its two ends, so a
// loop whose anchors coincide (or that has none and sits on a tiny node) still
// reads as a loop.
const (
	selfLoopOut     = 30
	selfLoopMinSpan = 14
)

// SelfLoopReach is how far a self-loop reaches out of its node, in world
// units at UI scale 1; SelfLoopExtent is the same at the current UI scale.
const SelfLoopReach = selfLoopOut

// SelfLoopExtent is how far a self-loop reaches out of its node, in world
// units at the current UI scale, so a layout can leave room beside the node
// for it.
//
// **Ensures:** SelfLoopReach at UI scale 1.
func SelfLoopExtent() float64 { return uiPx(selfLoopOut) }

// isDirectEdge reports whether e is drawn from a line the graph computes
// itself instead of one the avoid router solved: EdgeStraight edges (the
// author's explicit choice of no obstacle avoidance), self-loops, which no
// router can solve between a node and itself, and edges whose host gave them
// their route.
func isDirectEdge(e *GraphEdge) bool {
	return e.Style == EdgeStraight || e.FromID == e.ToID || hostRouted(e)
}

// hostRouted reports whether e draws the route its host gave it.
func hostRouted(e *GraphEdge) bool { return len(e.Route) >= 2 }

// anchorResolves reports whether n's widget resolves anchorID, the cheap
// test behind resolveAnchorWorldY that allocates nothing.
func anchorResolves(n *GraphNode, anchorID string) bool {
	if anchorID == "" || n == nil || n.Widget == nil {
		return false
	}
	a, ok := n.Widget.(RowAnchorer)
	if !ok {
		return false
	}
	_, ok = a.AnchorY(anchorID)
	return ok
}

// usesLegacyLine reports whether e is a plain straight edge: no self-loop,
// no resolved anchor, no named side, no outline on either end. Those draw
// from the screen-space centre-to-centre line exactly as they always have;
// every other direct edge draws from its cached world route (or, while the
// router is paused for a drag, one computed on the spot).
func (g *Graph) usesLegacyLine(e *GraphEdge) bool {
	if e.Style != EdgeStraight || hostRouted(e) || e.FromID == e.ToID || e.FromSide != EdgeSideAuto || e.ToSide != EdgeSideAuto {
		return false
	}
	a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
	if anchorResolves(a, e.FromAnchor) || anchorResolves(b, e.ToAnchor) {
		return false
	}
	return !hasOutliner(a) && !hasOutliner(b)
}

// appendDirectRoute appends to dst the world-space polyline of a direct edge
// (see isDirectEdge) between nodes a and b:
//
//   - an edge with a Route draws it;
//   - a self-loop leaves its node through one side and comes back, spanning
//     the two anchor rows when anchors are set;
//   - otherwise the edge is a single segment. Without anchors or sides it runs
//     centre to centre, clipped to each node's box. With anchors it runs from
//     the anchor row on the side facing the other node, like the routed
//     anchored edges, so a sequence message stays level; a named side pins
//     that end to the side's midpoint (or the anchor's row on left and right).
//
// An end on a node with an Outliner finishes on the outline, not the box.
func (g *Graph) appendDirectRoute(dst []pointF, e *GraphEdge, a, b *GraphNode) []pointF {
	ar := g.endpointRect(a)
	if hostRouted(e) {
		start := len(dst)
		for _, p := range e.Route {
			dst = append(dst, pointF{X: float64(p.X), Y: float64(p.Y)})
		}
		snapRouteToOutlines(dst[start:], nodeOutline(a, ar), nodeOutline(b, g.endpointRect(b)))
		return dst
	}
	if e.FromID == e.ToID {
		return g.appendSelfLoop(dst, e, a, ar)
	}
	br := g.endpointRect(b)
	oa, ob := nodeOutline(a, ar), nodeOutline(b, br)
	ay := g.resolveAnchorWorldY(a, e.FromAnchor, ar)
	by := g.resolveAnchorWorldY(b, e.ToAnchor, br)
	start := len(dst)
	if ay == nil && by == nil && e.FromSide == EdgeSideAuto && e.ToSide == EdgeSideAuto {
		dst = appendStraightPath(dst, ar, br)
	} else {
		cA := pointF{X: float64(ar.X) + float64(ar.W)/2, Y: float64(ar.Y) + float64(ar.H)/2}
		cB := pointF{X: float64(br.X) + float64(br.W)/2, Y: float64(br.Y) + float64(br.H)/2}
		facesRight := cB.X >= cA.X
		// One anchored end makes the other face it at its midpoint, as the
		// routed anchored edges do.
		if ay != nil && by == nil {
			m := br.Y + br.H/2
			by = &m
		} else if by != nil && ay == nil {
			m := ar.Y + ar.H/2
			ay = &m
		}
		p0, ok0 := directEnd(ar, e.FromSide, ay, facesRight)
		p1, ok1 := directEnd(br, e.ToSide, by, !facesRight)
		switch {
		case !ok0 && !ok1:
			p0, p1 = rectExit(ar, cA, cB), rectExit(br, cB, cA)
		case !ok0:
			p0 = rectExit(ar, cA, p1)
		case !ok1:
			p1 = rectExit(br, cB, p0)
		}
		dst = append(dst, p0, p1)
	}
	pts := dst[start:]
	snapRouteToOutlines(pts, oa, ob)
	return dst
}

// directEnd returns the point where a straight edge meets rect: the named
// side's midpoint (with the anchor's row on left and right), or, with no
// side but an anchor, the anchor's row on the facing side (right when
// facesRight). ok is false when neither is set and the caller must clip the
// centre line instead.
func directEnd(rect render.Rect, side EdgeSide, anchorY *int, facesRight bool) (pointF, bool) {
	if s, ok := side.rectSide(); ok {
		p := sideMidpoint(rect, s)
		if anchorY != nil && (s == sideLeft || s == sideRight) {
			p.Y = float64(*anchorY)
		}
		return p, true
	}
	if anchorY == nil {
		return pointF{}, false
	}
	x := float64(rect.X)
	if facesRight {
		x = float64(rect.Right())
	}
	return pointF{X: x, Y: float64(*anchorY)}, true
}

// appendSelfLoop appends the four-point rectangular loop of a self-edge:
// out of the node through FromSide (right by default), selfLoopOut units
// away, and back through the same side. On the left and right sides the
// loop's two ends sit on FromAnchor's and ToAnchor's rows when they resolve
// (a sequence diagram's self-message spans its row), otherwise a quarter of
// the node's height above and below the centre. On the top and bottom they
// sit a quarter of the width either side of the centre.
func (g *Graph) appendSelfLoop(dst []pointF, e *GraphEdge, n *GraphNode, rect render.Rect) []pointF {
	side, ok := e.FromSide.rectSide()
	if !ok {
		side = sideRight
	}
	cx := float64(rect.X) + float64(rect.W)/2
	cy := float64(rect.Y) + float64(rect.H)/2
	reach := SelfLoopExtent()
	var pts [4]pointF
	switch side {
	case sideLeft, sideRight:
		y0, y1 := cy-float64(rect.H)/4, cy+float64(rect.H)/4
		if ay := g.resolveAnchorWorldY(n, e.FromAnchor, rect); ay != nil {
			y0 = float64(*ay)
		}
		if by := g.resolveAnchorWorldY(n, e.ToAnchor, rect); by != nil {
			y1 = float64(*by)
		}
		if math.Abs(y1-y0) < uiPx(selfLoopMinSpan) {
			y1 = y0 + uiPx(selfLoopMinSpan)
		}
		x, out := float64(rect.Right()), float64(rect.Right())+reach
		if side == sideLeft {
			x, out = float64(rect.X), float64(rect.X)-reach
		}
		pts = [4]pointF{{X: x, Y: y0}, {X: out, Y: y0}, {X: out, Y: y1}, {X: x, Y: y1}}
	default:
		x0, x1 := cx-float64(rect.W)/4, cx+float64(rect.W)/4
		y, out := float64(rect.Bottom()), float64(rect.Bottom())+reach
		if side == sideTop {
			y, out = float64(rect.Y), float64(rect.Y)-reach
		}
		pts = [4]pointF{{X: x0, Y: y}, {X: x0, Y: out}, {X: x1, Y: out}, {X: x1, Y: y}}
	}
	if poly := nodeOutline(n, rect); poly != nil {
		// Each end slides inward from its side onto the outline; the loop's
		// outer legs stay where they were.
		in := pointF{X: -(pts[1].X - pts[0].X), Y: -(pts[1].Y - pts[0].Y)}
		pts[0] = snapToOutline(poly, pts[0], in)
		pts[3] = snapToOutline(poly, pts[3], in)
	}
	return append(dst, pts[:]...)
}
