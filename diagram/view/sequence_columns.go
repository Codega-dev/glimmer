package view

import (
	"math"
	"slices"
	"sort"
	"strconv"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
)

// seqPlan is the horizontal half of the layout: what the items are, how big
// their texts are, where the columns stand and how wide the frames are. The
// rows pass reads it and adds the vertical.
type seqPlan struct {
	sp      seqSpace
	measure seqMeasurer
	wrap    bool
	// numberAll numbers every message from the start and keeps it on.
	numberAll bool
	// noFooter leaves out the mirrored heads at the bottom.
	noFooter bool

	parts []*seqPart
	index map[string]int
	runs  []*seqRun
	ops   []*seqOp
	// roots are the fragments with nothing to draw that are in no other.
	roots []*seqFragPlan

	x     []int
	pitch []int // least distance from column i to i+1
	wide  map[[2]int]int
	// open is how many participants have a bar at the point the walk is at.
	open int
}

// seqPart is a participant and the state the walk keeps of it.
type seqPart struct {
	p                  *diagram.Participant
	head               seqHeadPlan
	created, destroyed *seqMsgPlan
	// depth and live are the walk's: the bars open now, and whether the
	// lifeline is there yet (and still).
	depth int
	live  bool
	bars  []*seqBarPlan
}

// seqHeadPlan is a head with X measured from the lifeline and Y from its top.
type seqHeadPlan struct {
	h, half int // half is the wider side from the lifeline
	head    seqHead
}

// seqRun is a stretch of neighbouring participants of one box.
type seqRun struct {
	box         *diagram.SeqBox
	first, last int
	pad         int
	title       seqText
}

type seqOpKind int

const (
	seqOpMessage seqOpKind = iota
	seqOpNote
	seqOpActivation
	seqOpOpen
	seqOpBranch
	seqOpClose
)

// seqOp is one step of the flattened script. Fragments are an open and a close
// with their items between, which is what the passes walk.
type seqOp struct {
	kind   seqOpKind
	msg    *seqMsgPlan
	note   *seqNotePlan
	act    *diagram.SeqActivation
	part   int
	bars   []seqBarEvent
	frag   *seqFragPlan
	branch *seqBranchPlan
	// taken marks an activation that belongs to the message just before it.
	taken bool
}

// seqBarPlan is an activation; the rows pass gives it its rows.
type seqBarPlan struct {
	part           int
	level          int
	opened, closed diagram.SeqItem
	top, bottom    int
}

type seqBarEvent struct {
	bar *seqBarPlan
	on  bool
}

// seqObstacle is a bar a text should not lie on: participant and bars open.
type seqObstacle struct{ part, depth int }

type seqMsgPlan struct {
	m        *diagram.SeqMessage
	from, to int
	number   string
	badge    render.Size
	// createsTo: the line ends at the head of the participant it creates.
	// created is set too when a message to self creates its participant, whose
	// head then stands above it.
	created, createsTo bool
	destroyed          []int
	bars               []seqBarEvent
	// fromDepth and toDepth are the bars open where the ends attach.
	fromDepth, toDepth int
	between            []seqObstacle
	depth              int // fragments around it
	text               seqText
	a                  seqArrow // X filled by placeColumns
}

type seqNotePlan struct {
	n      *diagram.SeqNote
	lo, hi int
	text   seqText
	// left and right are the box's sides from the lo and hi lifelines.
	left, right int
}

type seqFragPlan struct {
	f        *diagram.SeqFragment
	parent   *seqFragPlan
	depth    int
	drawn    bool // has something in it that sets its width
	l, r     int
	empties  []*seqFragPlan
	tab      render.Size
	label    seqText
	open     []seqObstacle
	branches []*seqBranchPlan
	index    int // in the result
}

type seqBranchPlan struct {
	b     *diagram.SeqBranch
	label seqText
	open  []seqObstacle
}

func newSeqPlan(s *diagram.Sequence, o seqOptions) *seqPlan {
	p := &seqPlan{sp: o.Space, measure: o.Measure, wrap: o.Wrap, numberAll: o.NumberAll, noFooter: o.NoFooter,
		index: map[string]int{}, wide: map[[2]int]int{}}
	var used map[string]bool
	if o.HideUnused {
		used = seqMessageEnds(s)
	}
	for _, part := range s.Participants {
		if part == nil || used != nil && !used[part.ID] {
			continue
		}
		if _, dup := p.index[part.ID]; dup {
			continue
		}
		p.index[part.ID] = len(p.parts)
		p.parts = append(p.parts, &seqPart{p: part})
	}
	p.measureHeads()
	p.findRuns(s)
	return p
}

// seqMessageEnds is the ids of the participants a message starts or ends at,
// fragments included: Mermaid's hideUnusedParticipants keeps just these.
func seqMessageEnds(s *diagram.Sequence) map[string]bool {
	used := map[string]bool{}
	s.Walk(func(it diagram.SeqItem, _ int) {
		if m, ok := it.(*diagram.SeqMessage); ok && m != nil {
			used[m.From], used[m.To] = true, true
		}
	})
	return used
}

// label measures t under its wrap mark, with the wrap width a marked text gets.
func (p *seqPlan) label(t diagram.Text, mark diagram.SeqWrap, wrapW int) seqText {
	if mark == diagram.SeqWrapOff || mark == diagram.SeqWrapDefault && !p.wrap {
		wrapW = 0
	}
	return p.sized(t, wrapW)
}

func (p *seqPlan) sized(t diagram.Text, wrapW int) seqText {
	if t.Raw == "" {
		return seqText{Text: t}
	}
	sz := p.measure.Label(t, wrapW)
	if sz.W <= 0 || sz.H <= 0 {
		return seqText{Text: t}
	}
	return seqText{Text: t, WrapW: wrapW, Rect: render.Rect{W: sz.W, H: sz.H}}
}

func even(n int) int { return n + n&1 }

// labelInside reports whether a kind draws its label in its symbol.
func labelInside(k diagram.ParticipantKind) bool {
	switch k {
	case diagram.PartActor, diagram.PartBoundary, diagram.PartControl, diagram.PartEntity, diagram.PartDatabase:
		return false
	}
	return true
}

// measureHeads sizes every participant's head. The heads that hold their label
// share the height of the tallest, so a row of boxes is one row.
func (p *seqPlan) measureHeads() {
	sp := p.sp
	boxH := 0
	for _, part := range p.parts {
		t := part.p.Label
		if t.Raw == "" {
			t.Raw = part.p.ID
		}
		part.head.head.Label = p.label(t, part.p.Wrap, sp.wrapW-2*sp.headPadX)
		if labelInside(part.p.Kind) {
			boxH = max(boxH, part.head.head.Label.Rect.H+2*sp.headPadY)
		}
	}
	for _, part := range p.parts {
		h := &part.head
		lw, lh := h.head.Label.Rect.W, h.head.Label.Rect.H
		if !labelInside(part.p.Kind) {
			side := even(sp.symbol)
			h.head.Symbol = render.Rect{X: -side / 2, W: side, H: side}
			h.head.Label.Rect.X, h.head.Label.Rect.Y = -lw/2, side+sp.symbolGap
			w := even(max(side, lw))
			h.h = side
			if lw > 0 {
				h.h += sp.symbolGap + lh
			}
			h.half = w / 2
			h.head.Box = render.Rect{X: -w / 2, W: w, H: h.h}
			continue
		}
		w := lw + 2*sp.headPadX
		if part.p.Kind == diagram.PartQueue {
			w += 2 * sp.cap
		}
		w = even(max(w, sp.headMinW))
		h.h, h.half = boxH, w/2
		h.head.Symbol = render.Rect{X: -w / 2, W: w, H: boxH}
		h.head.Box = h.head.Symbol
		if part.p.Kind == diagram.PartCollections {
			// The second sheet shows above and to the right of the first.
			h.head.Symbol.Y = sp.sheet
			h.head.Back = render.Rect{X: -w/2 + sp.sheet, W: w, H: boxH}
			h.head.Box = render.Rect{X: -w / 2, W: w + sp.sheet, H: boxH + sp.sheet}
			h.h, h.half = boxH+sp.sheet, w/2+sp.sheet
		}
		h.head.Label.Rect.X = -lw / 2
		h.head.Label.Rect.Y = h.head.Symbol.Y + (boxH-lh)/2
	}
}

// findRuns groups neighbouring participants of one box.
func (p *seqPlan) findRuns(s *diagram.Sequence) {
	boxes := map[string]*diagram.SeqBox{}
	for _, b := range s.Boxes {
		if b != nil && boxes[b.ID] == nil {
			boxes[b.ID] = b
		}
	}
	titled := map[*diagram.SeqBox]bool{}
	var cur *seqRun
	for i, part := range p.parts {
		var b *diagram.SeqBox
		if part.p.Box != "" {
			b = boxes[part.p.Box]
		}
		if b == nil {
			cur = nil
			continue
		}
		if cur != nil && cur.box == b {
			cur.last = i
			continue
		}
		cur = &seqRun{box: b, first: i, last: i, pad: p.sp.boxPad}
		if !titled[b] {
			titled[b] = true
			cur.title = p.label(b.Name, b.Wrap, p.sp.wrapW)
		}
		p.runs = append(p.runs, cur)
	}
}

// read flattens the script into ops and settles what depends on order alone:
// the numbers, and which message creates or destroys which participant.
func (p *seqPlan) read(s *diagram.Sequence) {
	var (
		creating, destroying = -1, -1
		show                 = p.numberAll
		next, step           = 1.0, 1.0
	)
	find := func(id string) int {
		if i, ok := p.index[id]; ok {
			return i
		}
		return -1
	}
	var walk func(items []diagram.SeqItem, frag *seqFragPlan, depth int)
	walk = func(items []diagram.SeqItem, frag *seqFragPlan, depth int) {
		for _, it := range items {
			switch v := it.(type) {
			case *diagram.SeqMessage:
				if v == nil {
					continue
				}
				m := &seqMsgPlan{m: v, from: find(v.From), to: find(v.To), depth: depth}
				c, d := creating, destroying
				creating, destroying = -1, -1
				if m.from < 0 || m.to < 0 {
					continue
				}
				// One that was destroyed was there before, and Mermaid refuses
				// to create a participant it has.
				if c >= 0 && c == m.to && p.parts[c].created == nil && p.parts[c].destroyed == nil {
					p.parts[c].created = m
					m.created = true
					m.createsTo = m.from != m.to
				}
				if d >= 0 && (d == m.to || d == m.from) && p.parts[d].destroyed == nil {
					p.parts[d].destroyed = m
					m.destroyed = append(m.destroyed, d)
				}
				if show {
					m.number = seqNumber(next)
				}
				// Mermaid counts the messages it does not number too, so a
				// later `autonumber` carries on from them.
				next = math.Round((next+step)*100) / 100
				p.ops = append(p.ops, &seqOp{kind: seqOpMessage, msg: m})
			case *diagram.SeqNote:
				if v == nil {
					continue
				}
				if n := p.newNote(v, find); n != nil {
					p.ops = append(p.ops, &seqOp{kind: seqOpNote, note: n})
				}
			case *diagram.SeqActivation:
				if v == nil {
					continue
				}
				if i := find(v.Participant); i >= 0 {
					p.ops = append(p.ops, &seqOp{kind: seqOpActivation, act: v, part: i})
				}
			case *diagram.SeqAutonumber:
				if v == nil {
					continue
				}
				show = !v.Off || p.numberAll
				// Zero reads as not given, as in Mermaid.
				if v.HasStart && v.Start != 0 && finite(v.Start) {
					next = v.Start
				}
				if v.HasStep && v.Step != 0 && finite(v.Step) {
					step = v.Step
				}
			case *diagram.SeqCreate:
				if v != nil {
					creating = find(v.Participant)
				}
			case *diagram.SeqDestroy:
				if v != nil {
					destroying = find(v.Participant)
				}
			case *diagram.SeqFragment:
				if v == nil {
					continue
				}
				f := &seqFragPlan{f: v, parent: frag, depth: depth}
				p.ops = append(p.ops, &seqOp{kind: seqOpOpen, frag: f})
				walk(v.Items, f, depth+1)
				for _, b := range v.Branches {
					if b == nil {
						continue
					}
					bp := &seqBranchPlan{b: b}
					f.branches = append(f.branches, bp)
					p.ops = append(p.ops, &seqOp{kind: seqOpBranch, frag: f, branch: bp})
					walk(b.Items, f, depth+1)
				}
				p.ops = append(p.ops, &seqOp{kind: seqOpClose, frag: f})
			}
		}
	}
	walk(s.Items, nil, 0)
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

// seqNumber writes a message number as JavaScript would.
func seqNumber(f float64) string {
	if math.Abs(f) >= 1e21 {
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// newNote resolves a note's participants; nil when the diagram has none of
// them.
func (p *seqPlan) newNote(v *diagram.SeqNote, find func(string) int) *seqNotePlan {
	n := &seqNotePlan{n: v, lo: -1}
	for i, id := range v.Participants {
		if i > 0 && v.Placement != diagram.NoteOver {
			break
		}
		at := find(id)
		switch {
		case at < 0:
		case n.lo < 0:
			n.lo, n.hi = at, at
		default:
			n.lo, n.hi = min(n.lo, at), max(n.hi, at)
		}
	}
	if n.lo < 0 {
		return nil
	}
	return n
}

// reachR and reachL are how far the bars of a lifeline with depth open reach
// from it. Each nested bar moves half a bar to the right, so the left side
// stays where it was.
func (p *seqPlan) reachR(depth int) int {
	if depth <= 0 {
		return 0
	}
	return p.sp.barHalf * depth
}

func (p *seqPlan) reachL(depth int) int {
	if depth <= 0 {
		return 0
	}
	return p.sp.barHalf
}

// need asks for at least w between the lifelines of i and j.
func (p *seqPlan) need(i, j, w int) {
	if j == i+1 {
		p.pitch[i] = max(p.pitch[i], w)
		return
	}
	if j > i {
		k := [2]int{i, j}
		p.wide[k] = max(p.wide[k], w)
	}
}

// keepOff asks that an item which covers the participants lo to hi and reaches
// left and right past them stays off the neighbours' lifelines and bars, with
// the frames around it: each adds its margin.
func (p *seqPlan) keepOff(lo, hi, left, right, frames int) {
	m := p.sp.clear + frames*p.sp.frameX
	if lo > 0 {
		p.need(lo-1, lo, left+m+p.reachR(p.parts[lo-1].depth))
	}
	if hi+1 < len(p.parts) {
		p.need(hi, hi+1, right+m+p.reachL(p.parts[hi+1].depth))
	}
}

// openBars lists the bars open on the participants strictly between lo and hi.
func (p *seqPlan) openBars(lo, hi int) []seqObstacle {
	if p.open == 0 {
		return nil
	}
	var out []seqObstacle
	for i := lo + 1; i < hi; i++ {
		if d := p.parts[i].depth; d > 0 {
			out = append(out, seqObstacle{i, d})
		}
	}
	return out
}

// setBar opens or closes a bar on part i for the statement by; nothing for a
// lifeline that is not there, or a close with no bar to close. The last bar
// opened is the first closed.
func (p *seqPlan) setBar(i int, on bool, by diagram.SeqItem, events []seqBarEvent) []seqBarEvent {
	part := p.parts[i]
	if !part.live {
		return events
	}
	if on {
		b := &seqBarPlan{part: i, level: part.depth, opened: by}
		part.bars = append(part.bars, b)
		if part.depth == 0 {
			p.open++
		}
		part.depth++
		return append(events, seqBarEvent{b, true})
	}
	if part.depth == 0 {
		return events
	}
	b := part.bars[len(part.bars)-1]
	part.bars = part.bars[:len(part.bars)-1]
	b.closed = by
	part.depth--
	if part.depth == 0 {
		p.open--
	}
	return append(events, seqBarEvent{b, false})
}

// measureItems walks the script once with the bars open at each step. It
// measures every text and asks for the room each item needs between columns.
func (p *seqPlan) measureItems() {
	n := len(p.parts)
	p.pitch = make([]int, max(0, n-1))
	for _, part := range p.parts {
		part.live = part.created == nil
	}
	p.needHeads()
	var stack []*seqFragPlan
	for i, op := range p.ops {
		switch op.kind {
		case seqOpMessage:
			p.measureMessage(op.msg, p.ops[i+1:])
		case seqOpNote:
			p.measureNote(op.note, len(stack))
		case seqOpActivation:
			if !op.taken {
				op.bars = p.setBar(op.part, op.act.On, op.act, nil)
			}
		case seqOpOpen:
			op.frag.open = p.openBars(-1, n)
			stack = append(stack, op.frag)
			continue
		case seqOpBranch:
			op.branch.open = p.openBars(-1, n)
			continue
		case seqOpClose:
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if f.drawn && len(stack) > 0 {
				stack[len(stack)-1].drawn = true
			}
			continue
		}
		if op.kind != seqOpActivation && len(stack) > 0 {
			stack[len(stack)-1].drawn = true
		}
	}
}

// needHeads asks for the room the heads and the boxes around them take.
func (p *seqPlan) needHeads() {
	sp := p.sp
	side := make([]int, len(p.parts)) // a box's padding past its participant
	run := make([]*seqRun, len(p.parts))
	for _, r := range p.runs {
		need := r.title.Rect.W
		if need > 0 {
			need += 2 * sp.boxPad
		}
		a, b := p.parts[r.first].head.half, p.parts[r.last].head.half
		if r.first == r.last {
			r.pad = max(r.pad, (need-2*a+1)/2)
		} else {
			p.need(r.first, r.last, need-a-b-2*r.pad)
		}
		for i := r.first; i <= r.last; i++ {
			run[i] = r
		}
		side[r.first], side[r.last] = r.pad, r.pad
	}
	for i := range p.pitch {
		gap := sp.headGap
		if run[i] != run[i+1] {
			gap = max(gap, side[i]+side[i+1]+sp.boxPad)
		}
		p.need(i, i+1, p.parts[i].head.half+gap+p.parts[i+1].head.half)
	}
}

// endRoom is what a badge and a central circle take of the line at one end,
// from the edge it attaches to: where the line starts, and the circle's centre
// when there is one. The badge stands on the edge and the circle past it.
func (p *seqPlan) endRoom(m *seqMsgPlan, from bool) (start, centre int, circle bool) {
	if p.badgeAtFrom(m) == from && m.number != "" {
		start = m.badge.W / 2
	}
	c := m.m.Central
	circle = c == diagram.CentralBoth || c == diagram.CentralFrom && from || c == diagram.CentralTo && !from
	if !circle {
		return start, 0, false
	}
	if start > 0 {
		centre = start + p.sp.circleR
	}
	return centre + p.sp.circleR, centre, true
}

// badgeAtFrom: a number stands where the arrow starts, which for a reverse
// half arrow is the participant named second.
func (p *seqPlan) badgeAtFrom(m *seqMsgPlan) bool { return m.m.Ends != diagram.EndsFrom }

// measureMessage sizes a message, settles the bars it opens and closes, and
// asks for the room of its text. rest are the ops after it: an activate or
// deactivate that follows directly and names one of its participants belongs to
// it, so `A->>B` then `activate B` reads as `A->>+B`.
func (p *seqPlan) measureMessage(m *seqMsgPlan, rest []*seqOp) {
	sp := p.sp
	if m.number != "" {
		sz := p.measure.Small(m.number)
		h := even(max(0, sz.H))
		m.badge = render.Size{W: even(max(h, sz.W+2*sp.badgePadX)), H: h}
	}
	from, to := p.parts[m.from], p.parts[m.to]
	if m.created {
		to.live = true
	}
	doomed := func(i int) bool { return slices.Contains(m.destroyed, i) }
	m.fromDepth, m.toDepth = from.depth, to.depth
	// A bar this message opens is there for its line, unless one it closes on
	// the same lifeline is: then the new bar starts under that one.
	open := func(i int, by diagram.SeqItem) {
		m.bars = p.setBar(i, true, by, m.bars)
		for _, e := range m.bars {
			if e.bar.part == i && !e.on {
				return
			}
		}
		if i == m.to {
			m.toDepth = max(m.toDepth, to.depth)
		} else {
			m.fromDepth = max(m.fromDepth, from.depth)
		}
	}
	if m.m.Deactivate {
		m.bars = p.setBar(m.from, false, m.m, m.bars)
	}
	if m.m.Activate && !doomed(m.to) {
		open(m.to, m.m)
	}
	for _, op := range rest {
		if op.kind != seqOpActivation {
			break
		}
		if op.part != m.from && op.part != m.to {
			continue
		}
		op.taken = true
		switch {
		case !op.act.On:
			m.bars = p.setBar(op.part, false, op.act, m.bars)
		case !doomed(op.part):
			open(op.part, op.act)
		}
	}
	for _, i := range m.destroyed {
		for p.parts[i].depth > 0 {
			m.bars = p.setBar(i, false, m.m, m.bars)
		}
		p.parts[i].live = false
	}
	m.text = p.label(m.m.Text, m.m.Wrap, sp.wrapW)
	outFrom, _, _ := p.endRoom(m, true)
	outTo, _, _ := p.endRoom(m, false)
	half := 0
	if m.number != "" {
		half = m.badge.W / 2
	}
	if m.from == m.to {
		left, right := p.selfReach(m)
		if m.created {
			left, right = max(left, to.head.half), max(right, to.head.half)
		}
		p.keepOff(m.from, m.from, left, right, m.depth)
		return
	}
	lo, hi := m.from, m.to
	loDepth, hiDepth, loOut, hiOut := m.fromDepth, m.toDepth, outFrom, outTo
	if lo > hi {
		lo, hi = hi, lo
		loDepth, hiDepth, loOut, hiOut = hiDepth, loDepth, hiOut, loOut
	}
	m.between = p.openBars(lo, hi)
	loReach, hiReach := p.reachR(loDepth), p.reachL(hiDepth)
	// What the ends take on the far side of their lifelines.
	left, right := max(p.reachL(loDepth), half), max(p.reachR(hiDepth), half)
	if m.createsTo {
		l, r := to.symbolSides()
		if m.to == lo {
			loReach = r
			left = max(left, to.head.half)
		} else {
			hiReach = l
			right = max(right, to.head.half)
		}
	}
	for _, i := range m.destroyed {
		if i == lo {
			left = max(left, sp.cross)
		} else {
			right = max(right, sp.cross)
		}
	}
	p.need(lo, hi, loReach+loOut+sp.textPadX+m.text.Rect.W+sp.textPadX+hiOut+hiReach)
	p.keepOff(lo, hi, left, right, m.depth)
}

// symbolSides is how far the symbol reaches left and right of the lifeline,
// the second sheet of collections included: where a line that creates the
// participant ends.
func (s *seqPart) symbolSides() (left, right int) {
	h := s.head.head
	return -h.Symbol.X, max(h.Symbol.X+h.Symbol.W, h.Back.X+h.Back.W)
}

// selfReach is how far a message to self reaches from its lifeline. Its text
// stands over the loop, to the right of the lifeline and clear of the badge.
func (p *seqPlan) selfReach(m *seqMsgPlan) (left, right int) {
	_, loop := p.selfText(m)
	left = p.reachL(max(m.fromDepth, m.toDepth))
	if m.number != "" {
		left = max(left, m.badge.W/2-p.reachR(m.fromDepth))
	}
	if len(m.destroyed) > 0 {
		left = max(left, p.sp.cross)
	}
	right = loop
	if w := m.text.Rect.W; w > 0 {
		text, _ := p.selfText(m)
		right = max(right, text+w)
	}
	return left, right
}

// selfText is where the text and the turn of a message to self stand, from the
// lifeline.
func (p *seqPlan) selfText(m *seqMsgPlan) (text, loop int) {
	base := p.reachR(max(m.fromDepth, m.toDepth))
	a, _, _ := p.endRoom(m, true)
	b, _, _ := p.endRoom(m, false)
	out := max(a, b)
	text = base + p.sp.textPadX
	if m.number != "" {
		text = max(text, base+m.badge.W/2+p.sp.textGap)
	}
	return text, base + out + p.sp.loopW
}

// measureNote sizes a note and asks for its room.
func (p *seqPlan) measureNote(n *seqNotePlan, frames int) {
	sp := p.sp
	pad := 2 * sp.notePadX
	lo, hi := p.parts[n.lo], p.parts[n.hi]
	if n.n.Placement != diagram.NoteOver {
		n.text = p.label(n.n.Text, n.n.Wrap, sp.wrapW-pad)
		w := max(sp.noteMinW, n.text.Rect.W+pad)
		if n.n.Placement == diagram.NoteLeftOf {
			n.left = p.reachL(lo.depth) + sp.noteGap + w
			n.right = n.left - w
			p.keepOff(n.lo, n.lo, n.left, p.reachR(lo.depth), frames)
			n.right = -n.right
		} else {
			n.right = p.reachR(lo.depth) + sp.noteGap + w
			p.keepOff(n.lo, n.lo, p.reachL(lo.depth), n.right, frames)
			n.left = w - n.right
		}
		return
	}
	if n.lo == n.hi {
		headW := 2 * lo.head.half
		n.text = p.label(n.n.Text, n.n.Wrap, max(sp.wrapW, headW)-pad)
		w := even(max(headW, n.text.Rect.W+pad, 2*(p.reachR(lo.depth)+sp.clear)))
		n.left, n.right = w/2, w/2
	} else {
		n.text = p.label(n.n.Text, n.n.Wrap, sp.wrapW)
		n.left = max(sp.noteOver, p.reachL(lo.depth)+sp.clear)
		n.right = max(sp.noteOver, p.reachR(hi.depth)+sp.clear)
		p.need(n.lo, n.hi, n.text.Rect.W+pad-n.left-n.right)
	}
	p.keepOff(n.lo, n.hi, n.left, n.right, frames)
}

// placeColumns settles the lifelines: every pair of neighbours at its least
// distance, and what a text over several columns still lacks shared evenly
// among the gaps it spans, short spans first so a wide text uses the room the
// narrow ones made. Then it fills in the X of everything that hangs on them.
//
// A text over k columns only lacks room if it is wider than k least distances,
// so the work is bounded by the width of the texts, not by items times columns.
func (p *seqPlan) placeColumns() {
	n := len(p.parts)
	p.x = make([]int, n)
	for i := range p.pitch {
		p.x[i+1] = p.x[i] + p.pitch[i]
	}
	type span struct{ i, j, w int }
	var spans []span
	for k, w := range p.wide {
		if p.x[k[1]]-p.x[k[0]] < w {
			spans = append(spans, span{k[0], k[1], w})
		}
	}
	sort.Slice(spans, func(a, b int) bool {
		s, t := spans[a], spans[b]
		if s.j-s.i != t.j-t.i {
			return s.j-s.i < t.j-t.i
		}
		return s.i < t.i
	})
	for _, s := range spans {
		have := 0
		for i := s.i; i < s.j; i++ {
			have += p.pitch[i]
		}
		lack, gaps := s.w-have, s.j-s.i
		for i := 0; i < gaps && lack > 0; i++ {
			add := (lack + gaps - i - 1) / (gaps - i)
			p.pitch[s.i+i] += add
			lack -= add
		}
	}
	for i := range p.pitch {
		p.x[i+1] = p.x[i] + p.pitch[i]
	}
	for _, op := range p.ops {
		if op.kind == seqOpMessage {
			p.placeMessage(op.msg)
		}
		if op.kind == seqOpNote && op.note.lo != op.note.hi && op.note.text.WrapW > 0 {
			// The columns may have left more room than the note asked for.
			l, r := op.note.sides(p)
			op.note.text = p.sized(op.note.n.Text, max(op.note.text.WrapW, r-l-2*p.sp.notePadX))
		}
	}
}

func (n *seqNotePlan) sides(p *seqPlan) (l, r int) { return p.x[n.lo] - n.left, p.x[n.hi] + n.right }

// placeMessage fills in the X of a message's line, text and badge.
func (p *seqPlan) placeMessage(m *seqMsgPlan) {
	a := &m.a
	a.Message = m.m
	a.From.Head, a.To.Head = diagram.HeadNone, m.m.Head
	switch m.m.Ends {
	case diagram.EndsFrom:
		a.From.Head, a.To.Head = m.m.Head, diagram.HeadNone
	case diagram.EndsBoth:
		a.From.Head = m.m.Head
	}
	fx, tx := p.x[m.from], p.x[m.to]
	out := 1
	if m.from == m.to {
		a.Self = true
		a.From.Edge = fx + p.reachR(m.fromDepth)
		a.To.Edge = tx + p.reachR(m.toDepth)
		p.placeEnd(m, &a.From, true, 1)
		p.placeEnd(m, &a.To, false, 1)
		text, loop := p.selfText(m)
		a.LoopX = fx + loop
		a.Text = m.text
		if a.Text.Rect.W > 0 {
			a.Text.Rect.X = fx + text
		}
		return
	}
	if fx > tx {
		out = -1
	}
	edge := func(x, depth, out int) int {
		if out > 0 {
			return x + p.reachR(depth)
		}
		return x - p.reachL(depth)
	}
	a.From.Edge, a.To.Edge = edge(fx, m.fromDepth, out), edge(tx, m.toDepth, -out)
	if m.createsTo {
		l, r := p.parts[m.to].symbolSides()
		if a.To.Edge = tx - l; out < 0 {
			a.To.Edge = tx + r
		}
	}
	p.placeEnd(m, &a.From, true, out)
	p.placeEnd(m, &a.To, false, -out)
	lo, hi := min(a.From.X, a.To.X)+p.sp.textPadX, max(a.From.X, a.To.X)-p.sp.textPadX
	if m.text.WrapW > 0 && hi-lo > m.text.WrapW {
		m.text = p.sized(m.m.Text, hi-lo)
	}
	a.Text = m.text
	if w := a.Text.Rect.W; w > 0 {
		a.Text.Rect.X = p.placeText(lo, hi, w, m.between)
	}
}

// placeEnd sets an end's X, badge and circle for a line that leaves Edge in
// direction out.
func (p *seqPlan) placeEnd(m *seqMsgPlan, e *seqEnd, from bool, out int) {
	start, centre, circle := p.endRoom(m, from)
	e.X = e.Edge + out*start
	if m.number != "" && p.badgeAtFrom(m) == from {
		m.a.Badge = seqTag{Text: m.number, Rect: render.Rect{X: e.Edge - m.badge.W/2, W: m.badge.W, H: m.badge.H}}
	}
	if circle {
		r := p.sp.circleR
		e.Circle = render.Rect{X: e.Edge + out*centre - r, W: 2 * r, H: 2 * r}
	}
}

// clearStretches calls fn for each stretch of lo to hi that no bar is in, left
// to right.
func (p *seqPlan) clearStretches(lo, hi int, bars []seqObstacle, fn func(a, b int)) {
	from := lo
	for _, o := range bars {
		x := p.x[o.part]
		l, r := x-p.reachL(o.depth)-p.sp.textGap, x+p.reachR(o.depth)+p.sp.textGap
		if r <= from {
			continue
		}
		if l >= hi {
			break
		}
		if l > from {
			fn(from, l)
		}
		from = r
	}
	if hi > from {
		fn(from, hi)
	}
}

// placeText centres a text of width w between lo and hi, or sets it as near
// the centre as it goes without lying on one of the bars. When no stretch
// between them is wide enough it stays centred.
func (p *seqPlan) placeText(lo, hi, w int, bars []seqObstacle) int {
	mid := lo + (hi-lo-w)/2
	best, found := mid, false
	p.clearStretches(lo, hi, bars, func(a, b int) {
		if b-a < w {
			return
		}
		at := min(max(mid, a), b-w)
		if !found || abs(at-mid) < abs(best-mid) {
			best, found = at, true
		}
	})
	return best
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// placeFrames gives every fragment its sides, inside out: what its items draw
// and the frames in it, and a margin. A fragment with nothing to draw in it
// says nothing about where it belongs, so it takes the width of what is
// around it: the rest of its parent, or at the top all the participants.
func (p *seqPlan) placeFrames() {
	var stack []*seqFragPlan
	cover := func(l, r int) {
		if len(stack) > 0 {
			f := stack[len(stack)-1]
			f.l, f.r = min(f.l, l), max(f.r, r)
		}
	}
	for _, op := range p.ops {
		switch op.kind {
		case seqOpMessage:
			cover(p.messageSides(op.msg))
		case seqOpNote:
			cover(op.note.sides(p))
		case seqOpOpen:
			op.frag.l, op.frag.r = math.MaxInt, math.MinInt
			stack = append(stack, op.frag)
		case seqOpClose:
			f := op.frag
			stack = stack[:len(stack)-1]
			switch {
			case f.drawn:
				p.finishFrame(f)
				cover(f.l, f.r)
			case f.parent != nil:
				f.parent.empties = append(f.parent.empties, f)
			default:
				p.roots = append(p.roots, f)
			}
		}
	}
	l, r := 0, 0
	if n := len(p.x); n > 0 {
		r = p.x[n-1]
	}
	for _, f := range p.roots {
		f.l, f.r = l, r
		p.finishFrame(f)
	}
}

// messageSides is the width a message draws in, its ends' lifelines and bars
// included.
func (p *seqPlan) messageSides(m *seqMsgPlan) (l, r int) {
	fx, tx := p.x[m.from], p.x[m.to]
	if m.from == m.to {
		left, right := p.selfReach(m)
		l, r = fx-left, fx+right
	} else {
		l = min(fx-p.reachL(m.fromDepth), tx-p.reachL(m.toDepth))
		r = max(fx+p.reachR(m.fromDepth), tx+p.reachR(m.toDepth))
		if b := m.a.Badge.Rect; b.W > 0 {
			l, r = min(l, b.X), max(r, b.X+b.W)
		}
	}
	if m.created {
		b := p.parts[m.to].head.head.Box
		l, r = min(l, tx+b.X), max(r, tx+b.X+b.W)
	}
	for _, i := range m.destroyed {
		l, r = min(l, p.x[i]-p.sp.cross), max(r, p.x[i]+p.sp.cross)
	}
	return l, r
}

// finishFrame puts the margin around a fragment whose l and r are its
// contents', measures its labels in the width that gives, and widens it to the
// right when a label has a word that does not fit.
func (p *seqPlan) finishFrame(f *seqFragPlan) {
	sp := p.sp
	l, r := f.l, f.r
	for _, e := range f.empties {
		e.l, e.r = l, r
		p.finishFrame(e)
		f.l, f.r = min(f.l, e.l), max(f.r, e.r)
	}
	f.l -= sp.frameX
	f.r += sp.frameX
	if f.f.Kind == diagram.FragRect {
		// A rect has no tab and no label: its label is its colour. Only text
		// built in code can give it branches, which are dividers.
		f.tab = render.Size{}
	} else {
		sz := p.measure.Small(seqKeyword(f.f.Kind))
		f.tab = render.Size{W: max(0, sz.W) + 2*sp.tabPadX, H: max(0, sz.H) + 2*sp.tabPadY}
		before := f.tab.W + sp.labelPad
		f.label = p.guard(f.f.Label, f.f.Wrap, f.l+before, f.r-sp.labelPad, f.open)
		f.r = max(f.r, f.l+before+f.label.Rect.W+sp.labelPad)
	}
	for _, b := range f.branches {
		b.label = p.guard(b.b.Label, b.b.Wrap, f.l+sp.labelPad, f.r-sp.labelPad, b.open)
		f.r = max(f.r, f.l+b.label.Rect.W+2*sp.labelPad)
	}
	if f.label.Rect.W > 0 {
		f.label.Rect.X = p.placeText(f.l+f.tab.W+sp.labelPad, f.r-sp.labelPad, f.label.Rect.W, f.open)
	}
	for _, b := range f.branches {
		if b.label.Rect.W > 0 {
			b.label.Rect.X = p.placeText(f.l+sp.labelPad, f.r-sp.labelPad, b.label.Rect.W, b.open)
		}
	}
}

// guard measures a fragment's label in the brackets it is drawn in, between lo
// and hi. It wraps in the frame unless it is marked not to, whatever the
// diagram's default, as in Mermaid: a frame is as wide as its contents and not
// as its title. With bars open it wraps in the widest stretch between them, if
// that is wide enough to read.
func (p *seqPlan) guard(t diagram.Text, mark diagram.SeqWrap, lo, hi int, bars []seqObstacle) seqText {
	if t.Raw == "" {
		return seqText{Text: t}
	}
	t.Raw = "[" + t.Raw + "]"
	if mark == diagram.SeqWrapOff {
		return p.sized(t, 0)
	}
	wide := 0
	p.clearStretches(lo, hi, bars, func(a, b int) { wide = max(wide, b-a) })
	if len(bars) == 0 || wide < p.sp.labelMinClear {
		wide = max(p.sp.labelMinWrap, hi-lo)
	}
	return p.sized(t, wide)
}

// seqKeyword is the word in a fragment's tab. par_over is drawn as a par, as
// Mermaid 12.4.1 draws it.
func seqKeyword(k diagram.FragmentKind) string {
	switch k {
	case diagram.FragLoop:
		return "loop"
	case diagram.FragAlt:
		return "alt"
	case diagram.FragOpt:
		return "opt"
	case diagram.FragPar, diagram.FragParOver:
		return "par"
	case diagram.FragCritical:
		return "critical"
	case diagram.FragBreak:
		return "break"
	}
	return ""
}
