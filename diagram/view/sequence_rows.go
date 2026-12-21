package view

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
)

// seqRows is the vertical half of the layout. It walks the script once with a
// cursor that only moves down: each item takes the rows from the gap under the
// cursor to the bottom of what it draws, so rows are in reading order and
// nothing needs to be checked against anything that came before.
type seqRows struct {
	*seqPlan
	out *seqLayout
	// y is the cursor: the bottom of everything placed so far.
	y int
	// gaps are the texts across each lifeline, in order.
	gaps [][]seqSpan
	// barEnd is the bottom of the last bar that closed on each lifeline.
	barEnd []int
	bars   []*seqBarPlan
	// The extent of what is placed.
	x0, x1, y1 int
	any        bool
}

func newSeqRows(p *seqPlan, out *seqLayout) *seqRows {
	n := len(p.parts)
	r := &seqRows{seqPlan: p, out: out, gaps: make([][]seqSpan, n), barEnd: make([]int, n)}
	r.x0, r.x1 = math.MaxInt, math.MinInt
	for i := range r.barEnd {
		r.barEnd[i] = math.MinInt
	}
	return r
}

// cover grows the extent; a zero rect is nothing.
func (r *seqRows) cover(b render.Rect) render.Rect {
	if b.W > 0 || b.H > 0 {
		r.any = true
		r.x0, r.x1 = min(r.x0, b.X), max(r.x1, b.X+b.W)
		r.y1 = max(r.y1, b.Y+b.H)
	}
	return b
}

func (r *seqRows) row(kind seqRowKind, it diagram.SeqItem, b *diagram.SeqBranch, top, bottom int) int {
	r.out.Rows = append(r.out.Rows, seqRow{Kind: kind, Item: it, Branch: b, Top: top, Bottom: bottom})
	return len(r.out.Rows) - 1
}

// across breaks the lifelines a text lies over, from top to bottom.
func (r *seqRows) across(text render.Rect, top, bottom int) {
	if text.W <= 0 {
		return
	}
	pad := r.sp.textGap
	for i := sort.SearchInts(r.x, text.X-pad); i < len(r.x) && r.x[i] <= text.X+text.W+pad; i++ {
		r.gaps[i] = append(r.gaps[i], seqSpan{top, bottom})
	}
}

func (r *seqRows) run() {
	r.heads()
	for _, op := range r.ops {
		switch op.kind {
		case seqOpMessage:
			r.message(op.msg)
		case seqOpNote:
			r.note(op.note)
		case seqOpActivation:
			// The bar stands a little off what is above it, and takes rows of
			// its own when nothing between its ends did.
			r.bar(op.bars, r.y+r.sp.barTail, r.y+r.sp.barTail)
		case seqOpOpen:
			r.openFrame(op.frag)
		case seqOpBranch:
			r.branch(op.frag, op.branch)
		case seqOpClose:
			fr := &r.out.Fragments[op.frag.index]
			r.y += r.sp.frameBottom
			fr.Rect.H = r.y - fr.Rect.Y
			r.cover(fr.Rect)
		}
	}
	r.finish()
}

// heads places the titles of the boxes and the header row, its heads standing
// on one line.
func (r *seqRows) heads() {
	r.out.Participants = make([]seqColumn, len(r.parts))
	if len(r.runs) > 0 {
		title := 0
		for _, run := range r.runs {
			title = max(title, run.title.Rect.H)
		}
		r.y += r.sp.boxPad
		if title > 0 {
			r.y += title + r.sp.boxPad
		}
	}
	tall := 0
	for _, part := range r.parts {
		if part.created == nil {
			tall = max(tall, part.head.h)
		}
	}
	r.y += tall
	for i, part := range r.parts {
		c := &r.out.Participants[i]
		c.Participant, c.X = part.p, r.x[i]
		if part.created == nil {
			c.Header = r.head(i, r.y-part.head.h)
			c.Top = r.y
		}
	}
}

// head places participant i's head with its top at y.
func (r *seqRows) head(i, y int) seqHead {
	h := r.parts[i].head.head
	for _, b := range []*render.Rect{&h.Box, &h.Symbol, &h.Back, &h.Label.Rect} {
		if b.W > 0 {
			b.X += r.x[i]
			b.Y += y
		} else {
			*b = render.Rect{}
		}
	}
	r.cover(h.Box)
	return h
}

// message places a message: its text, the line under it, and on the line the
// head of a participant it creates and under it the cross of one it destroys.
func (r *seqRows) message(m *seqMsgPlan) {
	sp := r.sp
	a := m.a
	if m.created && !m.createsTo {
		// A message to self cannot end at its own head: the head comes first.
		top := r.y + sp.rowGap
		r.create(m.to, m.m, top)
		r.y = top + r.parts[m.to].head.h
	}
	top := r.y + sp.rowGap
	up := max(sp.headHalf, m.badge.H/2)
	if m.m.Central != diagram.CentralNone {
		up = max(up, sp.circleR)
	}
	down := up
	above := up
	if h := a.Text.Rect.H; h > 0 {
		above = max(above, h+sp.textGap)
	}
	if m.createsTo {
		sym := r.parts[m.to].head.head.Symbol
		mid := sym.Y + sym.H/2
		above = max(above, mid)
		down = max(down, r.parts[m.to].head.h-mid)
	}
	y := top + above
	a.From.Y, a.To.Y = y, y
	if a.Self {
		a.To.Y = y + max(sp.loopH, up+down+sp.textGap)
	}
	r.y = a.To.Y + down
	if a.Text.Rect.W > 0 {
		a.Text.Rect.Y = y - sp.textGap - a.Text.Rect.H
		r.cover(a.Text.Rect)
		r.across(a.Text.Rect, a.Text.Rect.Y, y)
	} else {
		a.Text.Rect = render.Rect{}
	}
	if a.Badge.Text != "" {
		a.Badge.Rect.Y = y - a.Badge.Rect.H/2
		if m.m.Ends == diagram.EndsFrom {
			a.Badge.Rect.Y = a.To.Y - a.Badge.Rect.H/2
		}
		a.Badge.TextRect = centred(a.Badge.Rect, r.measure.Small(a.Badge.Text))
		r.cover(a.Badge.Rect)
	}
	for _, e := range []*seqEnd{&a.From, &a.To} {
		if e.Circle.W > 0 {
			e.Circle.Y = e.Y - e.Circle.H/2
			r.cover(e.Circle)
		}
	}
	l, right := min(a.From.X, a.To.X), max(a.From.X, a.To.X)
	if a.Self {
		right = max(right, a.LoopX)
	}
	r.cover(render.Rect{X: l, Y: y - sp.headHalf, W: right - l, H: a.To.Y - y + 2*sp.headHalf})
	if m.createsTo {
		sym := r.parts[m.to].head.head.Symbol
		r.create(m.to, m.m, y-sym.Y-sym.H/2)
	}
	r.bar(m.bars, a.To.Y-sp.barTail, a.To.Y+sp.barTail)
	for _, i := range m.destroyed {
		c := &r.out.Participants[i]
		// Below the line, its head and its badge, any bar that ended here, and
		// the participant's own head if this message creates it too.
		c.Bottom = max(a.To.Y+up, r.barEnd[i], c.Top) + sp.cross
		c.DestroyedBy = m.m
		c.Cross = r.cover(render.Rect{X: c.X - sp.cross, Y: c.Bottom - sp.cross, W: 2 * sp.cross, H: 2 * sp.cross})
		r.y = max(r.y, c.Bottom+sp.cross)
	}
	a.Row = r.row(seqRowMessage, m.m, nil, top, r.y)
	r.out.Messages = append(r.out.Messages, a)
}

// create places the head of a participant that appears here.
func (r *seqRows) create(i int, by *diagram.SeqMessage, top int) {
	c := &r.out.Participants[i]
	c.Header = r.head(i, top)
	c.Top = top + r.parts[i].head.h
	c.CreatedBy = by
}

func centred(in render.Rect, sz render.Size) render.Rect {
	return render.Rect{X: in.X + (in.W-sz.W)/2, Y: in.Y + (in.H-sz.H)/2, W: sz.W, H: sz.H}
}

// bar opens bars at top and closes them at bottom, moving the cursor when a bar
// needs more height than the rows between gave it. A bar that opens where
// another has just closed starts a little below it, so the two stay apart.
func (r *seqRows) bar(events []seqBarEvent, top, bottom int) {
	for _, e := range events {
		i := e.bar.part
		if e.on {
			e.bar.top = max(top, r.out.Participants[i].Top)
			if r.barEnd[i] != math.MinInt {
				e.bar.top = max(e.bar.top, r.barEnd[i]+r.sp.barTail)
			}
			e.bar.bottom = math.MinInt
			r.bars = append(r.bars, e.bar)
			r.y = max(r.y, e.bar.top)
			continue
		}
		e.bar.bottom = max(bottom, e.bar.top+r.sp.barMin, r.barEnd[i])
		r.barEnd[i] = e.bar.bottom
		r.y = max(r.y, e.bar.bottom)
	}
}

func (r *seqRows) note(n *seqNotePlan) {
	sp := r.sp
	top := r.y + sp.rowGap
	l, right := n.sides(r.seqPlan)
	b := seqNoteBox{Note: n.n, Text: n.text, Rect: render.Rect{X: l, Y: top, W: right - l, H: n.text.Rect.H + 2*sp.notePadY}}
	if n.text.Rect.W > 0 {
		b.Text.Rect = centred(b.Rect, render.Size{W: n.text.Rect.W, H: n.text.Rect.H})
	}
	r.y = top + b.Rect.H
	r.cover(b.Rect)
	b.Row = r.row(seqRowNote, n.n, nil, top, r.y)
	r.out.Notes = append(r.out.Notes, b)
}

func (r *seqRows) openFrame(f *seqFragPlan) {
	sp := r.sp
	top := r.y + sp.rowGap
	fr := seqFrame{Fragment: f.f, Depth: f.depth, Rect: render.Rect{X: f.l, Y: top, W: f.r - f.l}, Label: f.label}
	r.y = top
	if f.f.Kind != diagram.FragRect {
		word := seqKeyword(f.f.Kind)
		fr.Tab = seqTag{Text: word, Rect: render.Rect{X: f.l, Y: top, W: f.tab.W, H: f.tab.H}}
		fr.Tab.TextRect = centred(fr.Tab.Rect, r.measure.Small(word))
		r.y += f.tab.H
		if f.label.Rect.W > 0 {
			fr.Label.Rect.Y = top + sp.textGap
			r.y = max(r.y, fr.Label.Rect.Y+fr.Label.Rect.H)
			r.across(fr.Label.Rect, fr.Label.Rect.Y, fr.Label.Rect.Y+fr.Label.Rect.H)
		}
	}
	fr.Row = r.row(seqRowFragment, f.f, nil, top, r.y)
	f.index = len(r.out.Fragments)
	r.out.Fragments = append(r.out.Fragments, fr)
}

func (r *seqRows) branch(f *seqFragPlan, b *seqBranchPlan) {
	sp := r.sp
	d := seqDivider{Branch: b.b, Y: r.y + sp.frameBottom, Label: b.label}
	r.y = d.Y
	if b.label.Rect.W > 0 {
		d.Label.Rect.Y = d.Y + sp.textGap
		r.y = d.Label.Rect.Y + d.Label.Rect.H
		r.across(d.Label.Rect, d.Label.Rect.Y, r.y)
	}
	d.Row = r.row(seqRowBranch, f.f, b.b, d.Y, r.y)
	fr := &r.out.Fragments[f.index]
	fr.Dividers = append(fr.Dividers, d)
}

// finish ends the lifelines, mirrors the heads, closes what is open, and moves
// everything so the diagram starts at its margin.
func (r *seqRows) finish() {
	sp := r.sp
	for _, b := range r.bars {
		if b.bottom == math.MinInt {
			r.y = max(r.y, b.top+sp.barMin)
		}
	}
	bottom := r.y + sp.footGap
	for i, part := range r.parts {
		c := &r.out.Participants[i]
		if part.destroyed == nil {
			c.Bottom = bottom
			if r.noFooter {
				// The lifeline's end still counts toward the size.
				r.cover(render.Rect{X: r.x[i], Y: bottom - 1, H: 1})
			} else {
				c.Footer, c.HasFooter = r.head(i, bottom), true
			}
		}
		c.Segments = seqCut(c.Top, c.Bottom, r.gaps[i])
	}
	for _, b := range r.bars {
		if b.bottom == math.MinInt {
			b.bottom = r.out.Participants[b.part].Bottom
		}
		rect := render.Rect{X: r.x[b.part] + (b.level-1)*sp.barHalf, Y: b.top, W: 2 * sp.barHalf, H: b.bottom - b.top}
		r.cover(rect)
		r.out.Bars = append(r.out.Bars, seqBar{Participant: r.parts[b.part].p, Opened: b.opened, Closed: b.closed, Level: b.level, Rect: rect})
	}
	r.groups(max(bottom, r.y1) + sp.boxPad)
	if !r.any {
		return
	}
	r.out.Size = render.Size{W: r.x1 - r.x0 + 2*sp.margin, H: r.y1 + 2*sp.margin}
	r.out.shift(sp.margin-r.x0, sp.margin)
}

// groups frames the boxes from the top of the diagram to bottom.
func (r *seqRows) groups(bottom int) {
	for _, run := range r.runs {
		a, b := r.parts[run.first].head.half, r.parts[run.last].head.half
		g := seqGroup{Box: run.box, Title: run.title}
		g.Rect.X = r.x[run.first] - a - run.pad
		g.Rect.W = r.x[run.last] + b + run.pad - g.Rect.X
		g.Rect.H = bottom
		if t := &g.Title.Rect; t.W > 0 {
			t.X, t.Y = g.Rect.X+(g.Rect.W-t.W)/2, r.sp.boxPad
		}
		r.cover(g.Rect)
		r.out.Boxes = append(r.out.Boxes, g)
	}
}

// seqCut is the line from top to bottom without the gaps, which are in order.
func seqCut(top, bottom int, gaps []seqSpan) []seqSpan {
	var out []seqSpan
	for _, g := range gaps {
		if g.Top >= bottom {
			break
		}
		if g.Top > top {
			out = append(out, seqSpan{top, g.Top})
		}
		top = max(top, g.Bottom)
	}
	if bottom > top {
		out = append(out, seqSpan{top, bottom})
	}
	return out
}

// shift moves the whole layout by (dx, dy). A zero rect stands for nothing and
// stays zero.
func (l *seqLayout) shift(dx, dy int) {
	move := func(rs ...*render.Rect) {
		for _, b := range rs {
			if b.W > 0 || b.H > 0 {
				b.X += dx
				b.Y += dy
			}
		}
	}
	head := func(h *seqHead) { move(&h.Box, &h.Symbol, &h.Back, &h.Label.Rect) }
	for i := range l.Participants {
		c := &l.Participants[i]
		c.X += dx
		c.Top += dy
		c.Bottom += dy
		for j := range c.Segments {
			c.Segments[j].Top += dy
			c.Segments[j].Bottom += dy
		}
		head(&c.Header)
		head(&c.Footer)
		move(&c.Cross)
	}
	for i := range l.Boxes {
		move(&l.Boxes[i].Rect, &l.Boxes[i].Title.Rect)
	}
	for i := range l.Fragments {
		f := &l.Fragments[i]
		move(&f.Rect, &f.Tab.Rect, &f.Tab.TextRect, &f.Label.Rect)
		for j := range f.Dividers {
			f.Dividers[j].Y += dy
			move(&f.Dividers[j].Label.Rect)
		}
	}
	for i := range l.Bars {
		move(&l.Bars[i].Rect)
	}
	for i := range l.Messages {
		m := &l.Messages[i]
		for _, e := range []*seqEnd{&m.From, &m.To} {
			e.X += dx
			e.Y += dy
			e.Edge += dx
			move(&e.Circle)
		}
		if m.Self {
			m.LoopX += dx
		}
		move(&m.Text.Rect, &m.Badge.Rect, &m.Badge.TextRect)
	}
	for i := range l.Notes {
		move(&l.Notes[i].Rect, &l.Notes[i].Text.Rect)
	}
	for i := range l.Rows {
		l.Rows[i].Top += dy
		l.Rows[i].Bottom += dy
	}
}
