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
	// Detail is text drawn below the label, under a rule across the node (a
	// state's further descriptions). Empty draws the label alone.
	Detail string
	// Even rounds the node's width and height up to even numbers, so nodes
	// that the layout centres on one line share an exact centre and the edge
	// between them is straight, not a one pixel jog.
	Even bool
	// PadScale multiplies the padding inside the node; zero means 1.
	PadScale float64
	// Dirs are the directions a block arrow points (right, left, up, down, x
	// for both of the first two, y for both of the others); empty means right.
	Dirs []string
	// WrapW is the width a plain label wraps at; zero means it never wraps.
	WrapW int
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
	// detail is the text under the rule, nil when the node has none.
	detail *richLabel
	link   *diagram.NodeLink
	host   Host
	opts   nodeOpts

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
	if opts.WrapW > 0 {
		s.label.wrapW = opts.WrapW
	}
	s.label.Inert = true
	s.AddChild(s.label)
	if opts.Detail != "" {
		s.detail = newRichLabel(id+".detail", diagram.Text{Raw: opts.Detail}, lk.bold, lk.italic)
		s.detail.Inert = true
		s.AddChild(s.detail)
	}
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
	z := shapeSizing{padX: tk.Space(nodePadXMult), padY: tk.Space(nodePadYMult), u: tk.Space(1), dirs: s.opts.Dirs}
	if k := s.opts.PadScale; k > 0 && k != 1 {
		z.padX, z.padY = int(math.Round(float64(z.padX)*k)), int(math.Round(float64(z.padY)*k))
	}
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
	if s.detail != nil {
		d := s.detail.Measure(room)
		z.tw, z.th = max(sz.W, d.W), sz.H+2*z.u+ruleW+d.H
	}
	return z
}

// ruleW is the thickness of the rule between a label and its detail.
const ruleW = 1

// stack is where the label and the detail sit inside a node whose content
// block is centred at (cx, cy), in node-local space and clamped to maxW by
// maxH when there is no detail: each as a rectangle, and the y of the rule
// between them (zero when there is no detail).
func (s *shapeNode) stack(cx, cy float64, z shapeSizing, maxW, maxH int) (title, detail render.Rect, rule float64) {
	ls := s.label.Measure(render.Constraints{})
	if s.label.IsEmpty() {
		bodyH, _ := theme.UITextMetrics(theme.UITextStyleBody)
		ls = render.Size{H: bodyH}
	}
	if s.detail == nil {
		lw, lh := min(z.tw, maxW), min(z.th, maxH)
		return render.Rect{X: int(math.Round(cx)) - lw/2, Y: int(math.Round(cy)) - lh/2, W: lw, H: lh}, render.Rect{}, 0
	}
	ds := s.detail.Measure(render.Constraints{})
	top := cy - float64(z.th)/2
	title = render.Rect{X: int(math.Round(cx)) - ls.W/2, Y: int(math.Round(top)), W: ls.W, H: ls.H}
	rule = top + float64(ls.H+z.u)
	detail = render.Rect{X: int(math.Round(cx)) - ds.W/2, Y: int(math.Round(rule)) + ruleW + z.u, W: ds.W, H: ds.H}
	return title, detail, rule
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
	w, h = w+pad, h+pad
	if s.opts.Even {
		w, h = w+w%2, h+h%2
	}
	return s.ClampToHints(render.Size{W: w, H: h}, c)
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
	} else if s.shape == diagram.ShapeBlockArrow {
		g = blockArrowGeom(fw, fh, u, s.opts.Dirs)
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
	title, detail, _ := s.stack(g.label[0], g.label[1], z, r.W, r.H)
	title.W, title.H = min(title.W, r.W), min(title.H, r.H)
	title.X += r.X
	title.Y += r.Y
	s.label.Layout(title)
	if s.detail != nil {
		detail.W, detail.H = min(detail.W, r.W), min(detail.H, r.H)
		detail.X += r.X
		detail.Y += r.Y
		s.detail.Layout(detail)
	}
	for _, ch := range s.Children() {
		if ch != core.Widget(s.label) && ch != core.Widget(s.detail) {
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
	s.paintShape(surf, lk)
	if defFor(s.shape).noLabel {
		return
	}
	b := s.Bounds()
	s.label.SetTextColor(lk.text)
	clip := surf.SubSurface(image.Rect(b.X-1, b.Y-1, b.X+b.W+1, b.Y+b.H+1))
	s.label.Draw(clip)
	if s.detail != nil {
		s.detail.SetTextColor(lk.text)
		s.detail.Draw(clip)
	}
	for _, ch := range s.Children() {
		if ch != core.Widget(s.label) && ch != core.Widget(s.detail) {
			ch.Draw(surf)
		}
	}
}

// paintShape paints the outline, fill, marks and the rule above the detail in
// the look lk, with no text: a figure that draws its own text, at a zoom of its
// own, paints the node with this.
func (s *shapeNode) paintShape(surf canvas.Surface, lk look) {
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
	if s.detail != nil && lk.strokeW > 0 && stroke.A > 0 {
		_, _, y := s.stack(g.label[0], g.label[1], s.sizing(render.Constraints{}), b.W, b.H)
		inset := float64(s.strokePad()) / 2
		surf.Stroke(pathOf([][2]float64{{inset, math.Floor(y) + 0.5}, {float64(b.W) - inset, math.Floor(y) + 0.5}}, ox, oy, false), lk.strokeW, stroke)
	}
	if g.dot[2] > 0 {
		d := &canvas.Path{}
		d.Circle(g.dot[0]+ox, g.dot[1]+oy, g.dot[2])
		surf.Fill(d, stroke)
	}
}
