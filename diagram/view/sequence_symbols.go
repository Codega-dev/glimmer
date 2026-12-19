package view

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// symbol paints the symbol of a participant's kind inside h.Symbol: the boxes
// (a participant, collections and queue) take their label inside, and the
// figures (actor, boundary, control, entity, database) have it below. A kind
// the model has no constant for is drawn as a participant.
func (p *seqPainter) symbol(kind diagram.ParticipantKind, h seqHead) {
	r := h.Symbol
	if r.W <= 0 || r.H <= 0 {
		return
	}
	u := float64(theme.Active().Tokens.Space(1))
	switch kind {
	case diagram.PartCollections:
		p.shape(roundedRect(float64(h.Back.W), float64(h.Back.H), u/2), float64(h.Back.X), float64(h.Back.Y), nil)
		p.shape(roundedRect(float64(r.W), float64(r.H), u/2), float64(r.X), float64(r.Y), nil)
	case diagram.PartQueue:
		g := queueGeom(float64(r.W), float64(r.H), u)
		p.shape(poly(g.body), float64(r.X), float64(r.Y), g.marks)
	case diagram.PartDatabase:
		g := cylinderGeom(float64(r.W), float64(r.H), u)
		p.shape(poly(g.body), float64(r.X), float64(r.Y), g.marks)
	case diagram.PartActor:
		p.actor(r)
	case diagram.PartBoundary:
		p.boundary(r)
	case diagram.PartControl:
		p.control(r)
	case diagram.PartEntity:
		p.entity(r)
	default:
		p.shape(roundedRect(float64(r.W), float64(r.H), u), float64(r.X), float64(r.Y), nil)
	}
}

// shape fills body in the node fill and strokes it and the open marks in the
// node stroke, the polygons placed at (ox, oy).
func (p *seqPainter) shape(body poly, ox, oy float64, marks [][][2]float64) {
	path := pathOf(body, ox, oy, true)
	p.s.Fill(path, p.lk.fill)
	p.s.Stroke(path, p.lk.strokeW, p.lk.stroke)
	for _, m := range marks {
		p.s.Stroke(pathOf(m, ox, oy, false), p.lk.strokeW, p.lk.stroke)
	}
}

// circle fills and strokes a circle in the node look.
func (p *seqPainter) circle(cx, cy, rad float64) {
	path := &canvas.Path{}
	path.Circle(cx, cy, rad)
	p.s.Fill(path, p.lk.fill)
	p.s.Stroke(path, seqSymbolW(), p.lk.stroke)
}

func (p *seqPainter) line(x0, y0, x1, y1 float64) {
	render.DrawAALine(p.s, x0, y0, x1, y1, seqSymbolW(), p.lk.stroke)
}

// actor is the stick figure: a head, a body, arms and legs.
func (p *seqPainter) actor(r render.Rect) {
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	cx := x + w/2
	rad := h * 0.17
	p.circle(cx, y+rad+ui(1), rad)
	neck, hip := y+2*rad+ui(2), y+h*0.62
	p.line(cx, neck, cx, hip)
	p.line(x+w*0.18, y+h*0.42, x+w*0.82, y+h*0.42)
	p.line(cx, hip, x+w*0.22, y+h-ui(1))
	p.line(cx, hip, x+w*0.78, y+h-ui(1))
}

// boundary is a circle with a bar to its left, joined by a line.
func (p *seqPainter) boundary(r render.Rect) {
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	rad := h * 0.34
	cx, cy := x+w-rad-ui(1), y+h/2
	p.line(x+ui(1), y+h*0.25, x+ui(1), y+h*0.75)
	p.line(x+ui(1), cy, cx-rad, cy)
	p.circle(cx, cy, rad)
}

// control is a circle with an arrow head standing on its top.
func (p *seqPainter) control(r render.Rect) {
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	rad := h * 0.34
	cx, cy := x+w/2, y+h-rad-ui(1)
	p.circle(cx, cy, rad)
	top := cy - rad
	a := rad * 0.45
	render.DrawAAPolyline(p.s, [][2]float64{{cx + a, top - a}, {cx, top}, {cx + a, top + a}}, seqSymbolW(), p.lk.stroke)
}

// entity is a circle over a line.
func (p *seqPainter) entity(r render.Rect) {
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	rad := h * 0.34
	cx, cy := x+w/2, y+rad+ui(1)
	p.circle(cx, cy, rad)
	by := cy + rad + ui(2)
	p.line(cx-rad, by, cx+rad, by)
}
