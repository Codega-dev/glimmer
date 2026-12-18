package view

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// poly is a closed polygon in node-local coordinates, the last vertex joining
// the first. Curved shapes are sampled into one so a single list serves the
// fill, the stroke, the edge outline and the hit test.
type poly [][2]float64

// shapeGeom is what a shape draws inside a node of one size.
type shapeGeom struct {
	// body is the closed outline: filled, stroked, clipped to by edges and
	// hit-tested.
	body poly
	// marks are open polylines stroked with the body (a subroutine's bars,
	// a cylinder's lid, a note's fold).
	marks [][][2]float64
	// rings are closed polygons stroked only (a double circle's inner ring).
	rings []poly
	// solid shapes fill with the stroke colour, not the fill (a state's
	// start dot, a fork bar), because they have no inside to colour.
	solid bool
	// dot is an extra disc painted in the stroke colour (a state end's core):
	// centre x, y and radius; radius 0 means none.
	dot [3]float64
	// label is where the label is centred.
	label [2]float64
}

// shapeSizing is the room a shape's label asks for, in pixels.
type shapeSizing struct {
	tw, th int // the label's own size
	padX   int // horizontal padding inside a box
	padY   int
	u      int // the grid unit, Space(1)
	// dirs are a block arrow's directions.
	dirs []string
}

// shapeDef sizes and draws one shape.
type shapeDef struct {
	size func(s shapeSizing) (w, h int)
	geom func(w, h, u float64) shapeGeom
	// noLabel shapes draw no text and size without it (a state's start and
	// end, fork, choice).
	noLabel bool
}

// shapeDefs holds every shape the model names. A shape missing here, or the
// zero Shape, draws as a rectangle (see defFor).
var shapeDefs = map[diagram.Shape]shapeDef{}

func init() {
	shapeDefs[diagram.ShapeRect] = shapeDef{boxSize(0, 0), rectGeom(0), false}
	shapeDefs[diagram.ShapeRound] = shapeDef{boxSize(0, 0), roundGeom, false}
	shapeDefs[diagram.ShapeStadium] = shapeDef{stadiumSize, stadiumGeom, false}
	shapeDefs[diagram.ShapeSubroutine] = shapeDef{subroutineSize, subroutineGeom, false}
	shapeDefs[diagram.ShapeCylinder] = shapeDef{cylinderSize, cylinderGeom, false}
	shapeDefs[diagram.ShapeCircle] = shapeDef{circleSize(0), circleGeom, false}
	shapeDefs[diagram.ShapeDoubleCircle] = shapeDef{circleSize(2), doubleCircleGeom, false}
	shapeDefs[diagram.ShapeDiamond] = shapeDef{diamondSize, diamondGeom, false}
	shapeDefs[diagram.ShapeHexagon] = shapeDef{hexagonSize, hexagonGeom, false}
	shapeDefs[diagram.ShapeLeanRight] = shapeDef{leanSize, leanGeom(false), false}
	shapeDefs[diagram.ShapeLeanLeft] = shapeDef{leanSize, leanGeom(true), false}
	shapeDefs[diagram.ShapeTrapezoid] = shapeDef{leanSize, trapezoidGeom(false), false}
	shapeDefs[diagram.ShapeTrapezoidAlt] = shapeDef{leanSize, trapezoidGeom(true), false}
	shapeDefs[diagram.ShapeAsymmetric] = shapeDef{asymmetricSize, asymmetricGeom, false}
	shapeDefs[diagram.ShapeEllipse] = shapeDef{ellipseSize(1.42), ellipseGeom, false}
	shapeDefs[diagram.ShapeNote] = shapeDef{noteSize, noteGeom, false}
	shapeDefs[diagram.ShapeStateStart] = shapeDef{fixedSize(4, 4), stateStartGeom, true}
	shapeDefs[diagram.ShapeStateEnd] = shapeDef{fixedSize(5, 5), stateEndGeom, true}
	shapeDefs[diagram.ShapeFork] = shapeDef{fixedSize(16, 2), forkGeom, true}
	shapeDefs[diagram.ShapeChoice] = shapeDef{fixedSize(5, 5), choiceGeom, true}
	shapeDefs[diagram.ShapeMindBang] = shapeDef{ellipseSize(1.7), bangGeom, false}
	shapeDefs[diagram.ShapeMindCloud] = shapeDef{ellipseSize(1.5), cloudGeom, false}
	shapeDefs[diagram.ShapeC4Person] = shapeDef{personSize, personGeom, false}
	shapeDefs[diagram.ShapeQueue] = shapeDef{queueSize, queueGeom, false}
	// (The geometry of a block arrow reads its directions, which a node holds:
	// shapeNode.geometry calls blockArrowGeom for it.)
	shapeDefs[diagram.ShapeBlockArrow] = shapeDef{blockArrowSize, func(w, h, u float64) shapeGeom { return blockArrowGeom(w, h, u, nil) }, false}
}

// defFor returns the definition drawing s; an unknown or empty shape is a
// rectangle, which keeps a diagram readable when a codec carries a shape name
// the view cannot draw.
func defFor(s diagram.Shape) shapeDef {
	if d, ok := shapeDefs[s]; ok {
		return d
	}
	return shapeDefs[diagram.ShapeRect]
}

// knownShapes lists every shape the view draws, in the model's order.
func knownShapes() []diagram.Shape {
	return []diagram.Shape{
		diagram.ShapeRect, diagram.ShapeRound, diagram.ShapeStadium, diagram.ShapeSubroutine,
		diagram.ShapeCylinder, diagram.ShapeCircle, diagram.ShapeDoubleCircle, diagram.ShapeDiamond,
		diagram.ShapeHexagon, diagram.ShapeLeanRight, diagram.ShapeLeanLeft, diagram.ShapeTrapezoid,
		diagram.ShapeTrapezoidAlt, diagram.ShapeAsymmetric, diagram.ShapeEllipse, diagram.ShapeNote,
		diagram.ShapeStateStart, diagram.ShapeStateEnd, diagram.ShapeFork, diagram.ShapeChoice,
		diagram.ShapeMindBang, diagram.ShapeMindCloud, diagram.ShapeC4Person, diagram.ShapeQueue,
		diagram.ShapeBlockArrow,
	}
}

// boxW and boxH are the label plus its padding.
func (s shapeSizing) boxW() int { return s.tw + 2*s.padX }
func (s shapeSizing) boxH() int { return s.th + 2*s.padY }

func boxSize(extraW, extraH int) func(shapeSizing) (int, int) {
	return func(s shapeSizing) (int, int) { return s.boxW() + extraW*s.u, s.boxH() + extraH*s.u }
}

// fixedSize is a shape that ignores its label: wMult and hMult are Space
// multiples.
func fixedSize(wMult, hMult int) func(shapeSizing) (int, int) {
	return func(s shapeSizing) (int, int) { return wMult * s.u, hMult * s.u }
}

// ---- polygon building blocks ----

// curveSteps is how many segments one quarter turn is sampled into. Sixteen
// keeps a 100 px circle within a tenth of a pixel of the true curve.
const curveSteps = 16

// ellipsePts samples the arc of the ellipse centred (cx, cy) from angle a0 to
// a1 (radians, y down), n segments, ends included.
func ellipsePts(cx, cy, rx, ry, a0, a1 float64, n int) [][2]float64 {
	out := make([][2]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		out = append(out, [2]float64{cx + rx*math.Cos(a), cy + ry*math.Sin(a)})
	}
	return out
}

func ellipsePoly(cx, cy, rx, ry float64) poly {
	pts := ellipsePts(cx, cy, rx, ry, 0, 2*math.Pi, 4*curveSteps)
	return poly(pts[:len(pts)-1]) // the last point repeats the first
}

// roundedRect is a w by h rectangle with corner radius r.
func roundedRect(w, h, r float64) poly {
	r = math.Min(r, math.Min(w, h)/2)
	if r <= 0 {
		return poly{{0, 0}, {w, 0}, {w, h}, {0, h}}
	}
	var out poly
	add := func(cx, cy, a0 float64) {
		pts := ellipsePts(cx, cy, r, r, a0, a0+math.Pi/2, curveSteps/2)
		out = append(out, pts...)
	}
	add(w-r, r, -math.Pi/2) // top right
	add(w-r, h-r, 0)        // bottom right
	add(r, h-r, math.Pi/2)  // bottom left
	add(r, r, math.Pi)      // top left
	return out
}

func rectPoly(w, h float64) poly { return poly{{0, 0}, {w, 0}, {w, h}, {0, h}} }

func centre(w, h float64) [2]float64 { return [2]float64{w / 2, h / 2} }

// ---- rect family ----

func rectGeom(radius float64) func(w, h, u float64) shapeGeom {
	return func(w, h, u float64) shapeGeom {
		return shapeGeom{body: roundedRect(w, h, radius*u), label: centre(w, h)}
	}
}

func roundGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: roundedRect(w, h, 2*u), label: centre(w, h)}
}

func stadiumSize(s shapeSizing) (int, int) { return s.boxW() + s.boxH()/2, s.boxH() }

func stadiumGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: roundedRect(w, h, h/2), label: centre(w, h)}
}

func subroutineSize(s shapeSizing) (int, int) { return s.boxW() + 4*s.u, s.boxH() }

func subroutineGeom(w, h, u float64) shapeGeom {
	g := shapeGeom{body: rectPoly(w, h), label: centre(w, h)}
	for _, x := range []float64{2 * u, w - 2*u} {
		g.marks = append(g.marks, [][2]float64{{x, 0}, {x, h}})
	}
	return g
}

func noteSize(s shapeSizing) (int, int) { return s.boxW() + 3*s.u, s.boxH() }

func noteGeom(w, h, u float64) shapeGeom {
	c := math.Min(3*u, math.Min(w, h)/2)
	return shapeGeom{
		body:  poly{{0, 0}, {w - c, 0}, {w, c}, {w, h}, {0, h}},
		marks: [][][2]float64{{{w - c, 0}, {w - c, c}, {w, c}}},
		label: [2]float64{(w - c/2) / 2, h / 2},
	}
}

// ---- cylinder and queue ----

// cylinderRy is the vertical radius of a cylinder's lid.
func cylinderRy(u float64) float64 { return 2 * u }

func cylinderSize(s shapeSizing) (int, int) { return s.boxW(), s.boxH() + 3*2*s.u }

func cylinderGeom(w, h, u float64) shapeGeom {
	ry := math.Min(cylinderRy(u), h/4)
	rx := w / 2
	var body poly
	body = append(body, ellipsePts(rx, ry, rx, ry, math.Pi, 2*math.Pi, 2*curveSteps)...)
	body = append(body, ellipsePts(rx, h-ry, rx, ry, 0, math.Pi, 2*curveSteps)...)
	lid := ellipsePts(rx, ry, rx, ry, 0, math.Pi, 2*curveSteps)
	return shapeGeom{body: body, marks: [][][2]float64{lid}, label: [2]float64{w / 2, (2*ry + h - ry) / 2}}
}

func queueSize(s shapeSizing) (int, int) { return s.boxW() + 3*2*s.u, s.boxH() }

func queueGeom(w, h, u float64) shapeGeom {
	g := cylinderGeom(h, w, u) // a cylinder on its side: swap the axes
	return shapeGeom{body: transpose(g.body), marks: transposeAll(g.marks), label: [2]float64{g.label[1], g.label[0]}}
}

func transpose(p [][2]float64) [][2]float64 {
	out := make([][2]float64, len(p))
	for i, v := range p {
		out[i] = [2]float64{v[1], v[0]}
	}
	return out
}

func transposeAll(ps [][][2]float64) [][][2]float64 {
	out := make([][][2]float64, len(ps))
	for i, p := range ps {
		out[i] = transpose(p)
	}
	return out
}

// ---- circles ----

// circleSize fits the label's box in a circle; rings extra grid units are
// added for each inner ring.
func circleSize(rings int) func(shapeSizing) (int, int) {
	return func(s shapeSizing) (int, int) {
		d := int(math.Ceil(math.Hypot(float64(s.tw), float64(s.th)))) + 2*s.padY + rings*2*s.u
		return d, d
	}
}

func circleGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: ellipsePoly(w/2, h/2, w/2, h/2), label: centre(w, h)}
}

func doubleCircleGeom(w, h, u float64) shapeGeom {
	g := circleGeom(w, h, u)
	g.rings = []poly{ellipsePoly(w/2, h/2, w/2-u, h/2-u)}
	return g
}

func ellipseSize(k float64) func(shapeSizing) (int, int) {
	return func(s shapeSizing) (int, int) {
		return int(math.Ceil(float64(s.tw)*k)) + 2*s.padX, int(math.Ceil(float64(s.th)*k)) + 2*s.padY
	}
}

func ellipseGeom(w, h, u float64) shapeGeom { return circleGeom(w, h, u) }

// ---- polygons ----

// A diamond's label sits in its middle: twice the label's box on each axis
// puts the box's corners on the diamond's edges.
func diamondSize(s shapeSizing) (int, int) { return 2 * (s.tw + s.padY), 2 * (s.th + s.padY) }

func diamondGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: poly{{w / 2, 0}, {w, h / 2}, {w / 2, h}, {0, h / 2}}, label: centre(w, h)}
}

func hexagonSize(s shapeSizing) (int, int) { return s.boxW() + s.boxH()/2, s.boxH() }

func hexagonGeom(w, h, u float64) shapeGeom {
	k := h / 4
	return shapeGeom{body: poly{{k, 0}, {w - k, 0}, {w, h / 2}, {w - k, h}, {k, h}, {0, h / 2}}, label: centre(w, h)}
}

func leanSize(s shapeSizing) (int, int) { return s.boxW() + s.boxH()*2/3, s.boxH() }

// leanGeom is a parallelogram: leaning right (/ /) or, with left set, left.
func leanGeom(left bool) func(w, h, u float64) shapeGeom {
	return func(w, h, u float64) shapeGeom {
		k := h / 3
		p := poly{{k, 0}, {w, 0}, {w - k, h}, {0, h}}
		if left {
			p = poly{{0, 0}, {w - k, 0}, {w, h}, {k, h}}
		}
		return shapeGeom{body: p, label: centre(w, h)}
	}
}

// trapezoidGeom is wider at the bottom, or with inverted set, wider at the top.
func trapezoidGeom(inverted bool) func(w, h, u float64) shapeGeom {
	return func(w, h, u float64) shapeGeom {
		k := h / 3
		p := poly{{k, 0}, {w - k, 0}, {w, h}, {0, h}}
		if inverted {
			p = poly{{0, 0}, {w, 0}, {w - k, h}, {k, h}}
		}
		return shapeGeom{body: p, label: centre(w, h)}
	}
}

func asymmetricSize(s shapeSizing) (int, int) { return s.boxW() + s.boxH()/4, s.boxH() }

func asymmetricGeom(w, h, u float64) shapeGeom {
	k := h / 4
	return shapeGeom{body: poly{{0, 0}, {w, 0}, {w, h}, {0, h}, {k, h / 2}}, label: [2]float64{(w + k) / 2, h / 2}}
}

// ---- state pseudo-states ----

func stateStartGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: ellipsePoly(w/2, h/2, w/2, h/2), solid: true, label: centre(w, h)}
}

func stateEndGeom(w, h, u float64) shapeGeom {
	return shapeGeom{
		body:  ellipsePoly(w/2, h/2, w/2, h/2),
		dot:   [3]float64{w / 2, h / 2, w/2 - u},
		label: centre(w, h),
	}
}

func forkGeom(w, h, u float64) shapeGeom {
	return shapeGeom{body: roundedRect(w, h, math.Min(w, h)/4), solid: true, label: centre(w, h)}
}

func choiceGeom(w, h, u float64) shapeGeom {
	return diamondGeom(w, h, u)
}

// ---- mindmap and C4 ----

// bangGeom is a starburst: the outline alternates between the full radius and
// a notch two thirds in.
func bangGeom(w, h, u float64) shapeGeom {
	const spikes = 14
	var p poly
	for i := 0; i < 2*spikes; i++ {
		a := math.Pi * float64(i) / spikes
		k := 1.0
		if i%2 == 1 {
			k = 0.78
		}
		p = append(p, [2]float64{w/2 + k*w/2*math.Cos(a), h/2 + k*h/2*math.Sin(a)})
	}
	return shapeGeom{body: p, label: centre(w, h)}
}

// cloudGeom is an ellipse with scalloped edges: the radius dips to a cusp
// between eight lobes.
func cloudGeom(w, h, u float64) shapeGeom {
	const lobes = 8
	var p poly
	for i := 0; i < lobes*curveSteps/2; i++ {
		a := 2 * math.Pi * float64(i) / float64(lobes*curveSteps/2)
		k := 0.9 + 0.1*math.Abs(math.Sin(lobes*a/2))
		p = append(p, [2]float64{w/2 + k*w/2*math.Cos(a), h/2 + k*h/2*math.Sin(a)})
	}
	return shapeGeom{body: p, label: centre(w, h)}
}

// personHead is a C4 person's head diameter, in grid units.
const personHead = 6

func personSize(s shapeSizing) (int, int) {
	w := max(s.boxW(), personHead*s.u)
	return w, s.boxH() + personHead*s.u
}

// personGeom is one silhouette: a body box with the head's circle standing on
// its top edge, so edges end on the whole figure.
func personGeom(w, h, u float64) shapeGeom {
	d := personHead * u
	r := d / 2
	body := poly{{0, r}, {w/2 - r, r}}
	body = append(body, ellipsePts(w/2, r, r, r, math.Pi, 2*math.Pi, 2*curveSteps)[1:]...)
	body = append(body, [2]float64{w, r}, [2]float64{w, h}, [2]float64{0, h})
	return shapeGeom{body: body, label: [2]float64{w / 2, (d + h) / 2}}
}

// ---- block arrows ----

// A block arrow is a box with a head on each side it points to. A head is
// blockHeadDepth grid units deep and stands blockHeadOver units beyond the box
// on each side of it, as wide as the box is tall (or wide) plus the two.
const (
	blockHeadDepth = 3
	blockHeadOver  = 2
)

// blockArrowSides reads a block arrow's directions into the four sides it
// points to: `x` is left and right, `y` is up and down, none is right.
func blockArrowSides(dirs []string) (left, right, up, down bool) {
	for _, d := range dirs {
		switch strings.ToLower(strings.TrimSpace(d)) {
		case "left":
			left = true
		case "right":
			right = true
		case "up":
			up = true
		case "down":
			down = true
		case "x":
			left, right = true, true
		case "y":
			up, down = true, true
		}
	}
	if !left && !right && !up && !down {
		right = true
	}
	return
}

// blockArrowSize is the box of the label, with a head's depth added at each
// side it points to, and the overshoot of the heads across the other axis.
func blockArrowSize(s shapeSizing) (int, int) {
	l, r, u, d := blockArrowSides(s.dirs)
	w, h := s.boxW(), s.boxH()
	if l {
		w += blockHeadDepth * s.u
	}
	if r {
		w += blockHeadDepth * s.u
	}
	if u {
		h += blockHeadDepth * s.u
	}
	if d {
		h += blockHeadDepth * s.u
	}
	if l || r {
		h += 2 * blockHeadOver * s.u
	}
	if u || d {
		w += 2 * blockHeadOver * s.u
	}
	return w, h
}

// blockArrowGeom is the outline of an arrow of w by h that points where dirs
// say: the box, inset from the sides that point and from the sides the heads of
// the other axis stand beyond, then a triangle on each pointing side. The label
// sits in the middle of the box.
func blockArrowGeom(w, h, u float64, dirs []string) shapeGeom {
	l, r, up, down := blockArrowSides(dirs)
	depth, over := blockHeadDepth*u, blockHeadOver*u
	xl, xr, yt, yb := 0.0, w, 0.0, h
	if l {
		xl = depth
	} else if up || down {
		xl = over
	}
	if r {
		xr = w - depth
	} else if up || down {
		xr = w - over
	}
	if up {
		yt = depth
	} else if l || r {
		yt = over
	}
	if down {
		yb = h - depth
	} else if l || r {
		yb = h - over
	}
	cx, cy := w/2, h/2
	// A head stands beyond the box by `over` on each side, except where the head
	// of the other axis is: there it stops at the box, so two heads never cross.
	ol, or, ot, ob := over, over, over, over
	if l {
		ol = 0
	}
	if r {
		or = 0
	}
	if up {
		ot = 0
	}
	if down {
		ob = 0
	}
	pts := poly{{xl, yt}}
	if up {
		pts = append(pts, [2]float64{xl - ol, yt}, [2]float64{cx, 0}, [2]float64{xr + or, yt})
	}
	pts = append(pts, [2]float64{xr, yt})
	if r {
		pts = append(pts, [2]float64{xr, yt - ot}, [2]float64{w, cy}, [2]float64{xr, yb + ob})
	}
	pts = append(pts, [2]float64{xr, yb})
	if down {
		pts = append(pts, [2]float64{xr + or, yb}, [2]float64{cx, h}, [2]float64{xl - ol, yb})
	}
	pts = append(pts, [2]float64{xl, yb})
	if l {
		pts = append(pts, [2]float64{xl, yb + ob}, [2]float64{0, cy}, [2]float64{xl, yt - ot})
	}
	return shapeGeom{body: pts, label: [2]float64{(xl + xr) / 2, (yt + yb) / 2}}
}
