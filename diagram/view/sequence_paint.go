package view

import (
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Strokes of a sequence diagram, in pixels at UI scale 1, and the pattern of a
// dotted line, as the functions below give them at the current scale.
const (
	seqLineWidth   = 1.0
	seqSymbolWidth = 1.5
	seqDashLength  = 6.0
	seqDashSpace   = 4.0
)

func seqLineW() float64   { return ui(seqLineWidth) }
func seqSymbolW() float64 { return ui(seqSymbolWidth) }
func seqDash() float64    { return ui(seqDashLength) }
func seqDashGap() float64 { return ui(seqDashSpace) }

// seqPainter paints a layout. It places nothing: every rectangle, line and text
// is where the layout says, and what is left for the painter is colour.
//
// Colour comes from the theme for everything the document did not colour. A
// `rect` or a `box` the document did fill is drawn as written, and the text and
// lines that lie on it take the readable ink for that fill, as a flowchart
// node's text does (see inkOn); a translucent fill is judged as it shows over
// the page.
//
// **invariant:** painting reads the layout and the model and changes neither.
// **invariant:** a colour comes from tk, from a fill the document wrote, or
// from inkOn of one; there is no other literal.
type seqPainter struct {
	l    *seqLayout
	seq  *diagram.Sequence
	tk   theme.Tokens
	lk   look
	back []seqRegion
	s    canvas.Surface
	// texts are set aside while painting, for drawTexts.
	texts []seqTextOp
}

// seqRegion is a stretch of the diagram a document filled with a colour.
type seqRegion struct {
	rect render.Rect
	fill color.RGBA
}

func newSeqPainter(l *seqLayout, seq *diagram.Sequence, tk theme.Tokens) *seqPainter {
	p := &seqPainter{l: l, seq: seq, tk: tk, lk: resolveLook(diagram.Style{}, tk)}
	// In paint order, so a nested fill lies over the one around it.
	for _, b := range l.Boxes {
		if b.Box != nil && b.Box.Fill != nil {
			p.addRegion(b.Rect, b.Box.Fill.Resolve(tk))
		}
	}
	for _, f := range l.Fragments {
		if f.Fragment != nil && f.Fragment.Kind == diagram.FragRect && f.Fragment.Fill != nil {
			p.addRegion(f.Rect, f.Fragment.Fill.Resolve(tk))
		}
	}
	return p
}

func (p *seqPainter) addRegion(r render.Rect, c color.RGBA) {
	if c.A > 0 && r.W > 0 && r.H > 0 {
		p.back = append(p.back, seqRegion{r, c})
	}
}

// ground is what shows at a point under whatever the painter draws there: the
// page, with each document fill that covers the point laid over it. custom is
// false when none does.
func (p *seqPainter) ground(x, y int) (c color.RGBA, custom bool) {
	c = render.Opaque(p.tk.SurfaceDim)
	pt := render.Point{X: x, Y: y}
	for _, r := range p.back {
		if r.rect.ContainsPoint(pt) {
			c = render.Opaque(render.MixRGB(c, render.Opaque(r.fill), float64(r.fill.A)/255))
			custom = true
		}
	}
	return c, custom
}

// ink is the colour of text or a line at (x, y) whose colour the document did
// not set: def, or what reads on a fill under it.
func (p *seqPainter) ink(x, y int, def color.RGBA) color.RGBA {
	if g, custom := p.ground(x, y); custom {
		return inkOn(g, p.tk)
	}
	return def
}

// cuts is the places in [lo, hi) where the ground along a line may change: the
// sides of every fill the line crosses. vertical says whether the line runs
// down at coordinate at, and so crosses a fill's top and bottom, or across at
// y = at.
func (p *seqPainter) cuts(lo, hi, at int, vertical bool) []int {
	out := []int{lo}
	for _, r := range p.back {
		a, b, c, d := r.rect.X, r.rect.X+r.rect.W, r.rect.Y, r.rect.Y+r.rect.H
		if vertical {
			a, b, c, d = c, d, a, b
		}
		if at < c || at >= d {
			continue
		}
		for _, v := range []int{a, b} {
			if v > lo && v < hi {
				out = append(out, v)
			}
		}
	}
	sort.Ints(out)
	return append(out, hi)
}

// stretch draws a straight horizontal (vertical false) or vertical line from
// lo to hi at the other coordinate at, in def or the ink the fills under each
// piece ask for.
func (p *seqPainter) stretch(lo, hi, at int, vertical bool, w float64, dash bool, def color.RGBA) {
	if hi <= lo {
		return
	}
	cuts := p.cuts(lo, hi, at, vertical)
	for i := 0; i+1 < len(cuts); i++ {
		a, b := cuts[i], cuts[i+1]
		if b <= a {
			continue
		}
		mid := (a + b) / 2
		col := p.ink(mid, at, def)
		x0, y0, x1, y1 := float64(a), float64(at)+0.5, float64(b), float64(at)+0.5
		if vertical {
			col = p.ink(at, mid, def)
			x0, y0, x1, y1 = float64(at)+0.5, float64(a), float64(at)+0.5, float64(b)
		}
		if dash {
			render.DrawDashedLine(p.s, x0, y0, x1, y1, w, seqDash(), seqDashGap(), col)
		} else {
			render.DrawAALine(p.s, x0, y0, x1, y1, w, col)
		}
	}
}

// paint draws the whole diagram onto s, whose origin is the layout's.
func (p *seqPainter) paint(s canvas.Surface) {
	p.s = s
	p.boxes()
	p.rectFills()
	for i := range p.l.Participants {
		p.participant(&p.l.Participants[i])
	}
	p.lifelines()
	p.bars()
	for i := range p.l.Fragments {
		p.frame(&p.l.Fragments[i])
	}
	for i := range p.l.Notes {
		p.note(&p.l.Notes[i])
	}
	for i := range p.l.Messages {
		p.message(&p.l.Messages[i])
	}
}

// ---- filled areas ----

func (p *seqPainter) boxes() {
	for _, b := range p.l.Boxes {
		r := rectOf(b.Rect)
		if b.Box != nil && b.Box.Fill != nil {
			if c := b.Box.Fill.Resolve(p.tk); c.A > 0 {
				p.s.FillRect(r, c)
			}
		}
		p.outline(b.Rect, p.ink(b.Rect.X+1, b.Rect.Y+1, p.tk.OutlineVariant), false)
		p.groundText(b.Title, p.tk.OnSurface)
	}
}

func (p *seqPainter) rectFills() {
	for _, f := range p.l.Fragments {
		if f.Fragment != nil && f.Fragment.Kind == diagram.FragRect && f.Fragment.Fill != nil {
			if c := f.Fragment.Fill.Resolve(p.tk); c.A > 0 {
				p.s.FillRect(rectOf(f.Rect), c)
			}
		}
	}
}

func rectOf(r render.Rect) image.Rectangle { return image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H) }

// outline strokes a hairline just inside r, so it is a crisp line of its own.
func (p *seqPainter) outline(r render.Rect, c color.RGBA, dash bool) {
	if r.W < 2 || r.H < 2 {
		return
	}
	x0, y0, x1, y1 := float64(r.X)+0.5, float64(r.Y)+0.5, float64(r.X+r.W)-0.5, float64(r.Y+r.H)-0.5
	pts := [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}
	if dash {
		render.DrawDashedPolyline(p.s, pts, seqLineW(), seqDash(), seqDashGap(), c)
		return
	}
	render.DrawAAPolyline(p.s, pts, seqLineW(), c)
}

// ---- text ----

// seqTextOp is a text the painter has set aside for drawTexts: the shapes are
// painted at the diagram's own size and scaled with it, but a text is drawn at
// the zoom itself, from its own em, so it stays sharp at every scale.
type seqTextOp struct {
	rich seqText // a text in the Body role, wrapped as the layout measured it
	tag  seqTag  // or a short word in the Label role
	col  color.RGBA
	// pieces, when there are any, are the parts of the text over grounds that
	// ask for different inks: the text is drawn once in each, clipped to it.
	pieces []seqInkPiece
}

// seqInkPiece is a part of the diagram and the ink of a text inside it.
type seqInkPiece struct {
	rect render.Rect
	col  color.RGBA
}

// text sets t aside to draw in colour c. A text with nothing to draw has an
// empty rectangle and is skipped.
func (p *seqPainter) text(t seqText, c color.RGBA) {
	if t.Rect.W > 0 && t.Rect.H > 0 {
		p.texts = append(p.texts, seqTextOp{rich: t, col: c})
	}
}

// groundText sets t aside to draw on whatever lies under it: in def, or the ink
// a document fill asks for. A text that crosses from one fill to another
// changes ink where the fill changes, as a line does (see stretch), since one
// ink for all of it would be lost on one of the two.
func (p *seqPainter) groundText(t seqText, def color.RGBA) {
	if pieces := p.inkPieces(t.Rect, def); len(pieces) > 1 && t.Rect.H > 0 {
		p.texts = append(p.texts, seqTextOp{rich: t, col: def, pieces: pieces})
		return
	}
	p.text(t, p.ink(t.Rect.X+t.Rect.W/2, t.Rect.Y+t.Rect.H/2, def))
}

// inkPieces cuts r where the ground under it changes and gives each piece its
// ink; one piece when a single ink serves all of r. The outer pieces reach the
// diagram's edges, so no part of a letter that leans out of r is cut off.
func (p *seqPainter) inkPieces(r render.Rect, def color.RGBA) []seqInkPiece {
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	var xs, ys []int
	for _, g := range p.back {
		if !g.rect.Overlaps(r) {
			continue
		}
		xs = append(xs, g.rect.X, g.rect.X+g.rect.W)
		ys = append(ys, g.rect.Y, g.rect.Y+g.rect.H)
	}
	xs, ys = between(xs, r.X, r.X+r.W), between(ys, r.Y, r.Y+r.H)
	var out []seqInkPiece
	same := true
	for j := 0; j+1 < len(ys); j++ {
		for i := 0; i+1 < len(xs); i++ {
			c := render.Rect{X: xs[i], Y: ys[j], W: xs[i+1] - xs[i], H: ys[j+1] - ys[j]}
			ink := p.ink(c.X+c.W/2, c.Y+c.H/2, def)
			same = same && (len(out) == 0 || ink == out[0].col)
			if i == 0 {
				c.X, c.W = 0, c.X+c.W
			}
			if i+2 == len(xs) {
				c.W = p.l.Size.W - c.X
			}
			if j == 0 {
				c.Y, c.H = 0, c.Y+c.H
			}
			if j+2 == len(ys) {
				c.H = p.l.Size.H - c.Y
			}
			out = append(out, seqInkPiece{c, ink})
		}
	}
	if same {
		return out[:1]
	}
	return out
}

// between is lo, the values of vs inside (lo, hi) in order and once each, and hi.
func between(vs []int, lo, hi int) []int {
	sort.Ints(vs)
	out := []int{lo}
	for _, v := range vs {
		if v > out[len(out)-1] && v < hi {
			out = append(out, v)
		}
	}
	return append(out, hi)
}

// tag sets a short word aside to draw centred in the TextRect it was given, in
// the Label role.
func (p *seqPainter) tag(t seqTag, c color.RGBA) {
	if t.Text != "" && t.TextRect.W > 0 {
		p.texts = append(p.texts, seqTextOp{tag: t, col: c})
	}
}

// drawTexts draws every text the painter set aside onto s, which is the
// diagram at zoom z: each word's rectangle, and its em, is z times what the
// layout says, so the letters are rasterised at the size they show.
//
// **Ensures:** the words of a text keep the places the arrangement at the
// diagram's own size gave them, so a text never reflows with the zoom; at z of 1
// each is where the layout put it.
func (p *seqPainter) drawTexts(s canvas.Surface, z float64) {
	for _, op := range p.texts {
		if op.tag.Text != "" {
			attr := theme.UIText(theme.UITextStyleLabel)
			drawWord(s, op.tag.Text, attr, op.tag.TextRect, op.col, z)
			continue
		}
		l := newRichLabel("seq", op.rich.Text, false, false)
		l.wrapW = op.rich.WrapW
		l.Layout(op.rich.Rect) // the arrangement at the diagram's own size
		if len(op.pieces) == 0 {
			p.drawRich(s, l, op.col, z)
			continue
		}
		for _, pc := range op.pieces {
			at := func(v int) int { return int(math.Round(float64(v) * z)) }
			clip := image.Rect(at(pc.rect.X), at(pc.rect.Y), at(pc.rect.X+pc.rect.W), at(pc.rect.Y+pc.rect.H))
			p.drawRich(s.SubSurface(clip), l, pc.col, z)
		}
	}
}

// drawRich draws the words of an arranged text in col at zoom z.
func (p *seqPainter) drawRich(s canvas.Surface, l *richLabel, col color.RGBA, z float64) {
	for _, ch := range l.Children() {
		w, ok := ch.(*inputs.Label)
		if !ok || w.TextAttr == nil {
			continue
		}
		c := col
		if w.TextAttr.Underline { // a link run keeps the link tone
			c = p.tk.Primary
		}
		drawWord(s, w.Text, *w.TextAttr, w.Bounds(), c, z)
	}
}

// drawWord paints word in the box b, given at the diagram's size, at zoom z:
// the box moves and the em grows with z, and the baseline sits where it does in
// a Label, centred in the box.
func drawWord(s canvas.Surface, word string, attr render.TextAttr, b render.Rect, col color.RGBA, z float64) {
	attr.EmPx = attrEmPx(attr) * z
	h, asc := render.RichTextMetrics(attr)
	x := int(math.Round(float64(b.X) * z))
	y := int(math.Round(float64(b.Y)*z+(float64(b.H)*z-float64(h))/2)) + asc
	render.DrawRichStyledText(s, word, x, y, col, attr)
}

// attrEmPx is the em, in pixels, a run of attr is painted at: an explicit EmPx,
// else the Body role's em (the default UI face's) scaled by how the run's size
// compares with the Body role's. Sizes are in text units, which scale em
// linearly, so this is the em the run paints at without a zoom.
func attrEmPx(a render.TextAttr) float64 {
	if a.EmPx > 0 {
		return a.EmPx
	}
	body := theme.UIText(theme.UITextStyleBody).FontSize
	if a.FontSize <= 0 || body <= 0 {
		return render.UIEm()
	}
	return render.UIEm() * float64(a.FontSize) / float64(body)
}

// ---- participants ----

func (p *seqPainter) participant(c *seqColumn) {
	if c.Header.Box.W > 0 {
		p.head(c.Participant, c.Header)
	}
	if c.HasFooter {
		p.head(c.Participant, c.Footer)
	}
	if c.Cross.W > 0 {
		p.cross(c.Cross)
	}
}

// head paints a participant's symbol and label.
func (p *seqPainter) head(part *diagram.Participant, h seqHead) {
	if part == nil {
		return
	}
	p.symbol(part.Kind, h)
	// The label lies in the symbol of some kinds and under it on the page
	// (or a box fill) for the rest.
	if labelInside(part.Kind) {
		p.text(h.Label, p.lk.text)
	} else {
		p.groundText(h.Label, p.tk.OnSurface)
	}
}

// cross is the X that ends a destroyed participant's lifeline.
func (p *seqPainter) cross(r render.Rect) {
	c := p.ink(r.X+r.W/2, r.Y+r.H/2, p.tk.OnSurface)
	x0, y0, x1, y1 := float64(r.X), float64(r.Y), float64(r.X+r.W), float64(r.Y+r.H)
	render.DrawAALine(p.s, x0, y0, x1, y1, ui(2), c)
	render.DrawAALine(p.s, x0, y1, x1, y0, ui(2), c)
}

// ---- lifelines, bars, frames, notes ----

func (p *seqPainter) lifelines() {
	for _, c := range p.l.Participants {
		for _, sp := range c.Segments {
			p.stretch(sp.Top, sp.Bottom, c.X, true, seqLineW(), false, p.tk.Outline)
		}
	}
}

func (p *seqPainter) bars() {
	for _, b := range p.l.Bars {
		r := rectOf(b.Rect)
		p.s.FillRect(r, p.lk.fill)
		p.outline(b.Rect, p.lk.stroke, false)
	}
}

// frame paints a fragment: its border, its tab and label, and its dividers. A
// rect has only the fill, which has been painted already.
func (p *seqPainter) frame(f *seqFrame) {
	if f.Fragment == nil || f.Fragment.Kind == diagram.FragRect {
		return
	}
	border := p.ink(f.Rect.X+1, f.Rect.Y+1, p.tk.Outline)
	p.outline(f.Rect, border, false)
	if f.Tab.Rect.W > 0 {
		t := f.Tab.Rect
		cut := float64(t.H) / 3
		x0, y0, x1, y1 := float64(t.X), float64(t.Y), float64(t.X+t.W), float64(t.Y+t.H)
		poly := [][2]float64{{x0, y0}, {x1, y0}, {x1, y1 - cut}, {x1 - cut, y1}, {x0, y1}}
		path := &canvas.Path{}
		for i, v := range poly {
			if i == 0 {
				path.MoveTo(float32(v[0]), float32(v[1]))
			} else {
				path.LineTo(float32(v[0]), float32(v[1]))
			}
		}
		path.Close()
		p.s.Fill(path, p.lk.fill)
		render.DrawAAStrokePolygon(p.s, poly, seqLineW(), border)
		p.tag(f.Tab, p.lk.text)
	}
	p.groundText(f.Label, p.tk.OnSurface)
	for _, d := range f.Dividers {
		p.stretch(f.Rect.X, f.Rect.X+f.Rect.W, d.Y, false, seqLineW(), true, p.tk.Outline)
		p.groundText(d.Label, p.tk.OnSurface)
	}
}

// note paints a note in the look of a note elsewhere: the node fill and a
// folded top right corner, sized to stay clear of the text.
func (p *seqPainter) note(n *seqNoteBox) {
	r := n.Rect
	if r.W <= 0 || r.H <= 0 {
		return
	}
	fold := math.Min(float64(theme.Active().Tokens.Space(1.5)), math.Min(float64(r.W), float64(r.H))/2)
	x0, y0, x1, y1 := float64(r.X)+0.5, float64(r.Y)+0.5, float64(r.X+r.W)-0.5, float64(r.Y+r.H)-0.5
	poly := [][2]float64{{x0, y0}, {x1 - fold, y0}, {x1, y0 + fold}, {x1, y1}, {x0, y1}}
	path := &canvas.Path{}
	for i, v := range poly {
		if i == 0 {
			path.MoveTo(float32(v[0]), float32(v[1]))
		} else {
			path.LineTo(float32(v[0]), float32(v[1]))
		}
	}
	path.Close()
	p.s.Fill(path, p.lk.fill)
	render.DrawAAStrokePolygon(p.s, poly, seqLineW(), p.lk.stroke)
	render.DrawAAPolyline(p.s, [][2]float64{{x1 - fold, y0}, {x1 - fold, y0 + fold}, {x1, y0 + fold}}, seqLineW(), p.lk.stroke)
	p.text(n.Text, p.lk.text)
}

// ---- messages ----

func (p *seqPainter) message(a *seqArrow) {
	m := a.Message
	if m == nil {
		return
	}
	dashed := m.Line == diagram.LineDotted
	def := p.tk.OnSurfaceVariant
	half := float64(theme.Active().Tokens.Space(1))
	if a.Self {
		p.selfLine(a, dashed, def, half)
	} else {
		x0, x1 := a.From.X, a.To.X
		// Each end is pulled in where its head's body would otherwise show
		// the round cap of the line past its point.
		in := 1
		if a.To.X < a.From.X {
			in = -1
		}
		x0 += in * int(headBack(a.From, half))
		x1 -= in * int(headBack(a.To, half))
		p.stretch(min(x0, x1), max(x0, x1), a.From.Y, false, seqLineW(), dashed, def)
	}
	for _, e := range []struct {
		end seqEnd
		dir float64
	}{{a.From, p.dirOf(a, true)}, {a.To, p.dirOf(a, false)}} {
		p.endHead(e.end, e.dir, half, def)
		if e.end.Circle.W > 0 {
			c := p.ink(e.end.Circle.X, e.end.Y, def)
			render.DrawCircleOutline(p.s, float64(e.end.Circle.X)+float64(e.end.Circle.W)/2, float64(e.end.Circle.Y)+float64(e.end.Circle.H)/2,
				float64(e.end.Circle.W)/2-seqLineW()/2, seqLineW(), c)
		}
	}
	p.groundText(a.Text, p.tk.OnSurface)
	if a.Badge.Text != "" {
		r := a.Badge.Rect
		pill := &canvas.Path{}
		pill.RoundedRect(rectOf(r), float64(min(r.W, r.H))/2)
		p.s.Fill(pill, p.tk.Primary)
		p.tag(a.Badge, p.tk.OnPrimary)
	}
}

// headBack is how far a line is pulled back from the tip of the head at an
// end: the length of a solid head, half of a cross, none for the rest.
func headBack(e seqEnd, half float64) float64 {
	switch e.Head {
	case diagram.HeadArrow, diagram.HeadSolidTop, diagram.HeadSolidBottom:
		return half * 2
	case diagram.HeadCross:
		return half
	}
	return 0
}

// dirOf is the direction a head at an end of a message points: out of the line
// it ends, toward the participant (+1 is to the right).
func (p *seqPainter) dirOf(a *seqArrow, from bool) float64 {
	if a.Self {
		return -1 // a loop leaves to the right and comes home from the right
	}
	right := a.To.X > a.From.X
	if from {
		right = !right
	}
	if right {
		return 1
	}
	return -1
}

// selfLine draws a message to self: out to the loop, down, and back.
func (p *seqPainter) selfLine(a *seqArrow, dashed bool, def color.RGBA, half float64) {
	y0, y1 := float64(a.From.Y)+0.5, float64(a.To.Y)+0.5
	fx, tx, lx := float64(a.From.X)+headBack(a.From, half), float64(a.To.X)+headBack(a.To, half), float64(a.LoopX)+0.5
	pts := [][2]float64{{fx, y0}, {lx, y0}, {lx, y1}, {tx, y1}}
	c := p.ink(a.LoopX, (a.From.Y+a.To.Y)/2, def)
	if dashed {
		render.DrawDashedPolyline(p.s, pts, seqLineW(), seqDash(), seqDashGap(), c)
		return
	}
	render.DrawAAPolyline(p.s, pts, seqLineW(), c)
}

// endHead draws the head an end of a message carries, with its tip at the end's
// point and pointing along dir.
func (p *seqPainter) endHead(e seqEnd, dir, half float64, def color.RGBA) {
	if e.Head == diagram.HeadNone {
		return
	}
	c := p.ink(e.X, e.Y, def)
	tx, ty := float64(e.X), float64(e.Y)+0.5
	length := half * 2.5
	back := tx - dir*length
	// A half head has one barb, so it is taller than a whole head's half.
	barb := half * 1.6
	pt := func(d, o float64) [2]float64 { return [2]float64{tx - dir*d, ty + o} }
	switch e.Head {
	case diagram.HeadArrow:
		render.DrawAAFilledTriangle(p.s, [2]float64{tx, ty}, pt(length, -half), pt(length, half), c)
	case diagram.HeadAsync:
		render.DrawAAPolyline(p.s, [][2]float64{pt(length, -half), {tx, ty}, pt(length, half)}, seqLineW(), c)
	case diagram.HeadCross:
		cx := tx - dir*half
		render.DrawAALine(p.s, cx-half, ty-half, cx+half, ty+half, ui(1.5), c)
		render.DrawAALine(p.s, cx-half, ty+half, cx+half, ty-half, ui(1.5), c)
	case diagram.HeadSolidTop:
		render.DrawAAFilledTriangle(p.s, [2]float64{tx, ty}, pt(length, -barb), [2]float64{back, ty}, c)
	case diagram.HeadSolidBottom:
		render.DrawAAFilledTriangle(p.s, [2]float64{tx, ty}, pt(length, barb), [2]float64{back, ty}, c)
	case diagram.HeadStickTop:
		render.DrawAALine(p.s, tx, ty, back, ty-barb, seqLineW(), c)
	case diagram.HeadStickBottom:
		render.DrawAALine(p.s, tx, ty, back, ty+barb, seqLineW(), c)
	}
}
