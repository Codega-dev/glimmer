package view

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Sizes of a C4 card, as Space multiples: Mermaid draws an element 216 px wide
// at the least, and wraps a description at 200 px.
const (
	c4MinWMult = 54
	c4WrapMult = 50
	c4GapMult  = 1
	c4PadXMult = 4
	c4PadYMult = 3
	// c4QuietMix is how far the type line's ink is taken toward the card's
	// fill: enough to sit back from the name, not enough to lose contrast.
	c4QuietMix = 0.25
)

// c4Look is the colours of a C4 element: its own tones from the theme, an
// explicit style from UpdateElementStyle laid over them as written.
type c4Look struct {
	fill, stroke, text, quiet color.RGBA
	strokeW                   float64
}

// c4LookOf resolves the colours of an element. An element outside the system
// is drawn in the quiet tones of the page (the surface and its outline); one
// inside it in the theme's informational tone. A style property the document
// set replaces the tone it stands for; a fill with no font colour gets the ink
// that reads on it.
func c4LookOf(st diagram.Style, external bool, tk theme.Tokens) c4Look {
	lk := c4Look{fill: tk.InfoContainer, stroke: tk.Info, text: tk.OnInfoContainer, strokeW: ui(defaultStrokeW)}
	if external {
		lk = c4Look{fill: tk.SurfaceHigh, stroke: tk.OutlineVariant, text: tk.OnSurfaceVariant, strokeW: ui(defaultStrokeW)}
	}
	if st.Fill != nil {
		lk.fill = st.Fill.Resolve(tk)
		lk.text = inkOn(lk.fill, tk)
	}
	if st.Stroke != nil {
		lk.stroke = st.Stroke.Resolve(tk)
	}
	if st.Color != nil {
		lk.text = st.Color.Resolve(tk)
	}
	if st.StrokeWidth != nil && *st.StrokeWidth >= 0 {
		lk.strokeW = ui(*st.StrokeWidth)
	}
	lk.quiet = render.MixRGB(lk.text, render.Opaque(lk.fill), c4QuietMix)
	return lk
}

// c4Text is the three blocks of text an element shows: its name, its type and
// technology in brackets, and its description.
type c4Text struct {
	name, kind, descr diagram.Text
}

// c4Stereotype is the word a type line shows for an element type.
func c4Stereotype(typ string) string {
	switch diagram.C4Level(typ) {
	case "person":
		return "Person"
	case "system":
		return "Software System"
	case "container":
		return "Container"
	case "component":
		return "Component"
	}
	return typ
}

// c4TypeLine is `[Container: Go]`, or `[Person]` when there is no technology.
func c4TypeLine(typ, tech string) string {
	if tech = strings.TrimSpace(tech); tech != "" {
		return "[" + c4Stereotype(typ) + ": " + tech + "]"
	}
	return "[" + c4Stereotype(typ) + "]"
}

// c4Outline is the outline an element draws, as Mermaid 12.4.1 chooses it: a
// shape named by `$shape`, `$sprite` or a tag if it is one of the words below,
// else the one its type has: a person, a cylinder for a database, a pipe for a
// queue, a rounded box for everything else.
func c4Outline(n *diagram.Node) diagram.Shape {
	c := n.C4
	if c == nil {
		return diagram.ShapeRound
	}
	word := func(s string) diagram.Shape {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "person":
			return diagram.ShapeC4Person
		case "box", "rounded":
			return diagram.ShapeRound
		case "cylinder", "database", "db":
			return diagram.ShapeCylinder
		case "queue", "pipe":
			return diagram.ShapeQueue
		case "component":
			return diagram.ShapeRect
		}
		return ""
	}
	for _, s := range []string{c.Shape, c.StyleSprite, c.Sprite} {
		if sh := word(s); sh != "" {
			return sh
		}
	}
	for _, tag := range strings.Split(c.Tags, ",") {
		if sh := word(tag); sh != "" {
			return sh
		}
	}
	switch {
	case diagram.C4Level(c.Type) == "person":
		return diagram.ShapeC4Person
	case diagram.C4Database(c.Type):
		return diagram.ShapeCylinder
	case diagram.C4Queue(c.Type):
		return diagram.ShapeQueue
	}
	return diagram.ShapeRound
}

// c4Node draws one element: its outline, and inside it the name, the type line
// and the description, each centred.
//
// It implements graphs.Outliner, so a relation ends on the outline.
//
// **invariant:** Measure, Layout, Draw, Outline and the hit test read one
// geometry, built from the shape's definition in shapes.go.
// **invariant:** a click reaches host.FollowLink only when it lands inside the
// outline of an element whose link has an href.
type c4Node struct {
	*core.BaseWidget
	shape diagram.Shape
	look  c4Look
	name  *richLabel
	kind  *richLabel
	descr *richLabel
	link  *diagram.NodeLink
	host  Host
	hover bool
	// minW is the width every card of the diagram is at least, so a column of
	// them lines up and a relation between two stands straight.
	minW int
}

// newC4Node builds the card of n drawn with st (see c4Style).
func newC4Node(id string, n *diagram.Node, st diagram.Style, host Host) *c4Node {
	tk := theme.Active().Tokens
	c := n.C4
	if c == nil {
		c = &diagram.C4Data{Type: "system"}
	}
	lk := c4LookOf(st, diagram.C4External(c.Type), tk)
	w := &c4Node{BaseWidget: core.NewBaseWidget(id), shape: c4Outline(n), look: lk, link: n.Link, host: host}
	w.SetSelf(w)
	bold := isBold(st.FontWeight) || st.FontWeight == ""
	italic := strings.EqualFold(strings.TrimSpace(st.FontStyle), "italic")
	w.name = newRichLabel(id+".name", n.Label, bold, italic)
	w.kind = newRichLabel(id+".type", diagram.Text{Raw: c4TypeLine(c.Type, c.Technology.Raw)}, false, false)
	w.descr = newRichLabel(id+".descr", c.Description, false, false)
	wrap := theme.Active().Tokens.Space(c4WrapMult)
	w.name.wrapW, w.descr.wrapW = wrap, wrap
	for _, l := range []*richLabel{w.name, w.kind, w.descr} {
		l.Inert = true
		w.AddChild(l)
	}
	if n.Tooltip != "" {
		w.AddChild(inputs.AttachToolTip(w, n.Tooltip))
	}
	w.OnClick = w.click
	w.OnHover = func(ev *core.HoverEvent) {
		if ev.Entered {
			w.setHover(w.contains(ev.Pos))
			return
		}
		w.setHover(false)
	}
	w.OnMouseMove = func(ev *core.MouseMoveEvent) { w.setHover(w.contains(ev.Pos)) }
	return w
}

func (w *c4Node) linked() bool { _, ok := linkHref(w.link); return ok }

func (w *c4Node) setHover(over bool) {
	over = over && w.linked()
	if over == w.hover {
		return
	}
	w.hover = over
	if over {
		core.SetCursorShape(core.CursorShapePointer)
	} else {
		core.SetCursorShape(core.CursorShapeDefault)
	}
	w.Repaint()
}

func (w *c4Node) click(ev *core.MouseEvent) {
	href, ok := linkHref(w.link)
	if !ok || w.host == nil || !w.contains(ev.Pos) {
		return
	}
	w.host.FollowLink(href)
	ev.Handled = true
}

// blocks are the labels that have text, in order, with the gap above each.
func (w *c4Node) blocks() []*richLabel {
	out := []*richLabel{w.name, w.kind}
	if !w.descr.IsEmpty() {
		out = append(out, w.descr)
	}
	return out
}

// stack measures the text blocks: the widest, and the height of all with a
// gap between them.
func (w *c4Node) stack() (tw, th int, sizes []render.Size) {
	gap := theme.Active().Tokens.Space(c4GapMult)
	for i, l := range w.blocks() {
		sz := l.Measure(render.Constraints{})
		sizes = append(sizes, sz)
		tw = max(tw, sz.W)
		th += sz.H
		if i > 0 {
			th += gap
		}
	}
	return
}

func (w *c4Node) sizing() shapeSizing {
	tk := theme.Active().Tokens
	tw, th, _ := w.stack()
	return shapeSizing{tw: tw, th: th, padX: tk.Space(c4PadXMult), padY: tk.Space(c4PadYMult), u: tk.Space(1)}
}

func (w *c4Node) strokePad() int { return int(math.Ceil(w.look.strokeW)) }

// Measure reports the card's natural size: the text plus the shape's own
// allowance, and never narrower than Mermaid's element.
func (w *c4Node) Measure(c render.Constraints) render.Size {
	tk := theme.Active().Tokens
	cw, ch := c4Def(w.shape).size(w.sizing())
	pad := w.strokePad()
	cw = max(cw, tk.Space(c4MinWMult), w.minW)
	cw, ch = cw+pad, ch+pad
	cw, ch = cw+cw%2, ch+ch%2
	return w.ClampToHints(render.Size{W: cw, H: ch}, c)
}

func (w *c4Node) geometry(cw, ch int) shapeGeom {
	pad := float64(w.strokePad())
	u := float64(theme.Active().Tokens.Space(1))
	g := c4Def(w.shape).geom(float64(cw)-pad, float64(ch)-pad, u)
	g.body = shift(g.body, pad/2)
	for i, m := range g.marks {
		g.marks[i] = shift(m, pad/2)
	}
	for i, r := range g.rings {
		g.rings[i] = poly(shift(r, pad/2))
	}
	g.label[0] += pad / 2
	g.label[1] += pad / 2
	return g
}

// Layout stacks the text blocks about the shape's label point.
func (w *c4Node) Layout(r render.Rect) {
	w.SetBounds(r)
	g := w.geometry(r.W, r.H)
	_, th, sizes := w.stack()
	gap := theme.Active().Tokens.Space(c4GapMult)
	y := int(math.Round(g.label[1])) - th/2
	for i, l := range w.blocks() {
		sz := sizes[i]
		l.Layout(render.Rect{X: r.X + int(math.Round(g.label[0])) - sz.W/2, Y: r.Y + y, W: sz.W, H: sz.H})
		y += sz.H + gap
	}
	if w.descr.IsEmpty() {
		w.descr.Layout(render.Rect{})
	}
}

// Outline is the shape's polygon inside b, for edges to end on.
func (w *c4Node) Outline(b render.Rect) [][2]float64 {
	g := w.geometry(b.W, b.H)
	out := make([][2]float64, len(g.body))
	for i, v := range g.body {
		out[i] = [2]float64{v[0] + float64(b.X), v[1] + float64(b.Y)}
	}
	return out
}

func (w *c4Node) contains(p render.Point) bool {
	b := w.Bounds()
	g := w.geometry(b.W, b.H)
	return pointInPoly(g.body, float64(p.X-b.X)+0.5, float64(p.Y-b.Y)+0.5)
}

// Draw paints the outline, then the text.
func (w *c4Node) Draw(surf canvas.Surface) {
	b := w.Bounds()
	g := w.geometry(b.W, b.H)
	ox, oy := float64(b.X), float64(b.Y)
	lk := w.look
	fill := lk.fill
	if w.hover {
		fill = render.HoverColor(fill)
	}
	body := pathOf(g.body, ox, oy, true)
	if fill.A > 0 {
		surf.Fill(body, fill)
	}
	pen := func(p *canvas.Path) {
		if lk.strokeW > 0 && lk.stroke.A > 0 {
			surf.Stroke(p, lk.strokeW, lk.stroke)
		}
	}
	pen(body)
	for _, r := range g.rings {
		pen(pathOf(r, ox, oy, true))
	}
	for _, m := range g.marks {
		pen(pathOf(m, ox, oy, false))
	}
	clip := surf.SubSurface(image.Rect(b.X-1, b.Y-1, b.X+b.W+1, b.Y+b.H+1))
	w.name.SetTextColor(lk.text)
	w.kind.SetTextColor(lk.quiet)
	w.descr.SetTextColor(lk.text)
	for _, l := range w.blocks() {
		l.Draw(clip)
	}
	for _, ch := range w.Children() {
		if ch != core.Widget(w.name) && ch != core.Widget(w.kind) && ch != core.Widget(w.descr) {
			ch.Draw(surf)
		}
	}
}

// c4Heading is the title of a boundary: its name in bold, then its type in
// brackets and its description, left-aligned.
//
// **invariant:** the blocks stack top to bottom in that order and a block with
// no text takes no room.
type c4Heading struct {
	*core.BaseWidget
	labels []*richLabel
	gap    int
}

func newC4Heading(id string, name diagram.Text, kind, descr string) *c4Heading {
	tk := theme.Active().Tokens
	h := &c4Heading{BaseWidget: core.NewBaseWidget(id), gap: tk.Space(c4GapMult) / 2}
	h.SetSelf(h)
	add := func(l *richLabel, c color.RGBA) {
		l.Inert = true
		l.SetTextColor(c)
		h.labels = append(h.labels, l)
		h.AddChild(l)
	}
	add(newRichLabel(id+".name", name, true, false), tk.OnSurface)
	if kind != "" {
		add(newRichLabel(id+".type", diagram.Text{Raw: kind}, false, false), tk.OnSurfaceVariant)
	}
	if descr != "" {
		l := newRichLabel(id+".descr", diagram.Text{Raw: descr}, false, false)
		l.wrapW = tk.Space(c4WrapMult)
		add(l, tk.OnSurfaceVariant)
	}
	return h
}

func (h *c4Heading) Measure(c render.Constraints) render.Size {
	var out render.Size
	for i, l := range h.labels {
		sz := l.Measure(render.Constraints{})
		out.W = max(out.W, sz.W)
		out.H += sz.H
		if i > 0 {
			out.H += h.gap
		}
	}
	return out
}

func (h *c4Heading) Layout(r render.Rect) {
	h.SetBounds(r)
	y := r.Y
	for _, l := range h.labels {
		sz := l.Measure(render.Constraints{})
		l.Layout(render.Rect{X: r.X, Y: y, W: sz.W, H: sz.H})
		y += sz.H + h.gap
	}
}

func (h *c4Heading) Draw(s canvas.Surface) {
	for _, l := range h.labels {
		l.Draw(s)
	}
}

// setInk colours every block of the heading with one tone, as a style's font
// colour (or the ink that reads on its fill) asks.
func (h *c4Heading) setInk(c color.RGBA) {
	for _, l := range h.labels {
		l.SetTextColor(c)
	}
}

// c4Def is the definition that draws a shape in a C4 card: the shared ones, but
// for the person, whose head is a full circle over rounded shoulders.
func c4Def(s diagram.Shape) shapeDef {
	if s == diagram.ShapeC4Person {
		return shapeDef{c4PersonSize, c4PersonGeom, false}
	}
	return defFor(s)
}

// c4HeadMult is a person's head diameter, as a Space multiple: about a third of a
// card with a description.
const c4HeadMult = 8

// c4PersonSize is the shoulders around the text, with the head standing on them.
func c4PersonSize(s shapeSizing) (int, int) {
	d := c4HeadMult * s.u
	return max(s.boxW(), d+2*s.u), s.boxH() + d - uiInt(2)
}

// c4PersonGeom is one silhouette: rounded shoulders with a round head whose
// lowest point sits just inside them, so edges end on the whole figure. The
// label is centred on the shoulders.
func c4PersonGeom(w, h, u float64) shapeGeom {
	d := c4HeadMult * u
	r := d / 2
	y0 := d - ui(2) // the top of the shoulders
	corner := math.Min(3*u, math.Min(w, h-y0)/2)
	phi := math.Asin((y0 - r) / r)
	var body poly
	body = append(body, [2]float64{0, h}, [2]float64{0, y0 + corner})
	body = append(body, ellipsePts(corner, y0+corner, corner, corner, math.Pi, 1.5*math.Pi, curveSteps)...)
	body = append(body, ellipsePts(w/2, r, r, r, math.Pi-phi, 2*math.Pi+phi, 4*curveSteps)...)
	body = append(body, ellipsePts(w-corner, y0+corner, corner, corner, 1.5*math.Pi, 2*math.Pi, curveSteps)...)
	body = append(body, [2]float64{w, h})
	return shapeGeom{body: body, label: [2]float64{w / 2, (y0 + h) / 2}}
}
