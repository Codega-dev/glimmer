package view

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Padding inside a node's box, in grid units: Mermaid's 15 px by 8 px at the
// theme's grid.
const (
	nodePadXMult = 4
	nodePadYMult = 2
)

// nodeOpts are the few things a node needs that its model does not say.
type nodeOpts struct {
	// Vertical turns a fork/join bar upright, for a diagram that flows left
	// to right.
	Vertical bool
}

// shapeNode draws one node of a diagram: its outline in the resolved style,
// and its label inside.
//
// It implements graphs.Outliner, so an edge ends on the outline instead of
// the empty corner of the box a diamond or a circle sits in.
//
// **invariant:** Measure, Layout, Draw, Outline and the hit test all read one
// geometry, built by geometry(w, h) from the shape's definition; there is no
// second copy of a shape's coordinates.
// **invariant:** an unknown shape draws as a rectangle; no shape fails to draw.
// **invariant:** a click reaches host.FollowLink only when it lands inside
// the outline of a node whose link has an href.
type shapeNode struct {
	*core.BaseWidget
	shape diagram.Shape
	style diagram.Style
	label *richLabel
	link  *diagram.NodeLink
	host  Host
	opts  nodeOpts

	hovered bool
	cursor  core.CursorShape
}

// newShapeNode builds the node for n drawn with st (see nodeStyle). host may
// be nil: a click on a link then does nothing.
func newShapeNode(id string, n *diagram.Node, st diagram.Style, host Host, opts nodeOpts) *shapeNode {
	lk := resolveLook(st, theme.Active().Tokens)
	s := &shapeNode{
		BaseWidget: core.NewBaseWidget(id),
		shape:      n.Shape,
		style:      st,
		link:       n.Link,
		host:       host,
		opts:       opts,
	}
	s.SetSelf(s)
	s.label = newRichLabel(id+".label", n.Label, lk.bold, lk.italic)
	s.label.Inert = true
	s.AddChild(s.label)
	if n.Tooltip != "" {
		s.AddChild(inputs.AttachToolTip(s, n.Tooltip))
	}
	s.OnClick = s.click
	s.OnHover = func(ev *core.HoverEvent) {
		if ev.Entered {
			s.setHover(s.contains(ev.Pos))
			return
		}
		s.setHover(false)
	}
	s.OnMouseMove = func(ev *core.MouseMoveEvent) { s.setHover(s.contains(ev.Pos)) }
	return s
}

// linked reports whether the node follows a link when clicked.
func (s *shapeNode) linked() bool { _, ok := linkHref(s.link); return ok }

// setHover records whether the pointer is over the node's outline and, for a
// linked node, shows the pointer cursor and the hover tone.
func (s *shapeNode) setHover(over bool) {
	over = over && s.linked()
	if over == s.hovered {
		return
	}
	s.hovered = over
	if over {
		core.SetCursorShape(core.CursorShapePointer)
	} else {
		core.SetCursorShape(core.CursorShapeDefault)
	}
	s.Repaint()
}

// click follows the node's link when the press lands inside its outline.
func (s *shapeNode) click(ev *core.MouseEvent) {
	href, ok := linkHref(s.link)
	if !ok || s.host == nil || !s.contains(ev.Pos) {
		return
	}
	s.host.FollowLink(href)
	ev.Handled = true
}

// sizing reads the label and the theme into the numbers a shape sizes from.
func (s *shapeNode) sizing(c render.Constraints) shapeSizing {
	tk := theme.Active().Tokens
	z := shapeSizing{padX: tk.Space(nodePadXMult), padY: tk.Space(nodePadYMult), u: tk.Space(1)}
	if defFor(s.shape).noLabel {
		return z
	}
	room := c
	if c.MaxW > 0 {
		room.MaxW = max(1, c.MaxW-2*z.padX)
	}
	sz := s.label.Measure(room)
	if s.label.IsEmpty() {
		bodyH, _ := theme.UITextMetrics(theme.UITextStyleBody)
		sz = render.Size{H: bodyH}
	}
	z.tw, z.th = sz.W, sz.H
	return z
}

// Measure reports the node's natural size: the label plus the shape's own
// allowance around it.
func (s *shapeNode) Measure(c render.Constraints) render.Size {
	z := s.sizing(c)
	w, h := defFor(s.shape).size(z)
	if s.opts.Vertical && s.shape == diagram.ShapeFork {
		w, h = h, w
	}
	pad := s.strokePad()
	return s.ClampToHints(render.Size{W: w + pad, H: h + pad}, c)
}

// strokePad is the room the outline's own width takes, so a thick border is
// not cut by the node's box.
func (s *shapeNode) strokePad() int {
	lk := resolveLook(s.style, theme.Active().Tokens)
	return int(math.Ceil(lk.strokeW))
}

// geometry builds the shape for a node of w by h, inside the stroke's margin.
// Coordinates are relative to the node's top-left.
func (s *shapeNode) geometry(w, h int) shapeGeom {
	pad := float64(s.strokePad())
	u := float64(theme.Active().Tokens.Space(1))
	fw, fh := float64(w)-pad, float64(h)-pad
	var g shapeGeom
	if s.opts.Vertical && s.shape == diagram.ShapeFork {
		g = defFor(s.shape).geom(fh, fw, u)
		g.body = transpose(g.body)
		g.label = [2]float64{g.label[1], g.label[0]}
	} else {
		g = defFor(s.shape).geom(fw, fh, u)
	}
	g.body = shift(g.body, pad/2)
	for i, m := range g.marks {
		g.marks[i] = shift(m, pad/2)
	}
	for i, r := range g.rings {
		g.rings[i] = poly(shift(r, pad/2))
	}
	g.dot[0] += pad / 2
	g.dot[1] += pad / 2
	g.label[0] += pad / 2
	g.label[1] += pad / 2
	return g
}

func shift[T ~[][2]float64](p T, d float64) T {
	out := make(T, len(p))
	for i, v := range p {
		out[i] = [2]float64{v[0] + d, v[1] + d}
	}
	return out
}

// Layout places the label at the shape's label point.
func (s *shapeNode) Layout(r render.Rect) {
	s.SetBounds(r)
	g := s.geometry(r.W, r.H)
	z := s.sizing(render.Constraints{})
	lw, lh := min(z.tw, r.W), min(z.th, r.H)
	s.label.Layout(render.Rect{
		X: r.X + int(math.Round(g.label[0])) - lw/2,
		Y: r.Y + int(math.Round(g.label[1])) - lh/2,
		W: lw, H: lh,
	})
	for _, ch := range s.Children() {
		if ch != core.Widget(s.label) {
			ch.Layout(render.Rect{})
		}
	}
}

// Outline reports the shape's polygon inside b, in b's space, for edges to
// end on. It satisfies graphs.Outliner.
func (s *shapeNode) Outline(b render.Rect) [][2]float64 {
	g := s.geometry(b.W, b.H)
	out := make([][2]float64, len(g.body))
	for i, v := range g.body {
		out[i] = [2]float64{v[0] + float64(b.X), v[1] + float64(b.Y)}
	}
	return out
}

// contains reports whether p, in the node's bounds space, is inside the shape.
func (s *shapeNode) contains(p render.Point) bool {
	b := s.Bounds()
	g := s.geometry(b.W, b.H)
	return pointInPoly(g.body, float64(p.X-b.X)+0.5, float64(p.Y-b.Y)+0.5)
}

// pointInPoly is the even-odd rule.
func pointInPoly(p poly, x, y float64) bool {
	in := false
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		a, b := p[i], p[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// pathOf builds the closed path of pts, moved by (ox, oy).
func pathOf(pts [][2]float64, ox, oy float64, closed bool) *canvas.Path {
	p := &canvas.Path{}
	for i, v := range pts {
		x, y := float32(v[0]+ox), float32(v[1]+oy)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	if closed {
		p.Close()
	}
	return p
}

// Draw paints the outline, then the label.
func (s *shapeNode) Draw(surf canvas.Surface) {
	tk := theme.Active().Tokens
	lk := resolveLook(s.style, tk)
	b := s.Bounds()
	g := s.geometry(b.W, b.H)
	ox, oy := float64(b.X), float64(b.Y)

	fill, stroke := lk.fill, lk.stroke
	if g.solid {
		fill, stroke = lk.solid, lk.solid
	}
	if g.dot[2] > 0 {
		stroke = lk.solid
	}
	if s.hovered {
		fill = render.HoverColor(fill)
	}
	body := pathOf(g.body, ox, oy, true)
	if fill.A > 0 {
		surf.Fill(body, fill)
	}
	pen := func(p *canvas.Path) {
		if lk.strokeW <= 0 || stroke.A == 0 {
			return
		}
		if len(lk.dash) > 0 {
			p = canvas.DashPath(p, lk.dash, 0)
		}
		surf.Stroke(p, lk.strokeW, stroke)
	}
	if !g.solid {
		pen(body)
	}
	for _, r := range g.rings {
		pen(pathOf(r, ox, oy, true))
	}
	for _, m := range g.marks {
		pen(pathOf(m, ox, oy, false))
	}
	if g.dot[2] > 0 {
		d := &canvas.Path{}
		d.Circle(g.dot[0]+ox, g.dot[1]+oy, g.dot[2])
		surf.Fill(d, stroke)
	}
	if defFor(s.shape).noLabel {
		return
	}
	s.label.SetTextColor(lk.text)
	clip := surf.SubSurface(image.Rect(b.X-1, b.Y-1, b.X+b.W+1, b.Y+b.H+1))
	s.label.Draw(clip)
	for _, ch := range s.Children() {
		if ch != core.Widget(s.label) {
			ch.Draw(surf)
		}
	}
}
