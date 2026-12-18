package view

import "github.com/ricochet2200/glimmer/render"

// c4Kind is what a c4Part is of.
type c4Kind int

const (
	c4PartCard c4Kind = iota
	c4PartTitle
	c4PartBorder
	c4PartLeg
	c4PartLabel
)

// c4Part is a thing that takes room on the axis being solved: a box, a side of
// a boundary, a leg of a line that runs across the axis, or a label.
type c4Part struct {
	kind   c4Kind
	lo, hi c4Pos
	a, b   int // where lo and hi start
	p, q   int // its extent on the other axis
	item   *c4Item
	line   *c4Line
	ends   [2]*c4Item // the boxes a leg ends at
}

// endsBy reports whether the leg x stops at the box y is of, or outside a
// boundary that y is inside: the two are near only where the line ends.
func (x *c4Part) endsBy(y *c4Part) bool {
	for _, end := range x.ends {
		if end != nil && (y.item == end || (y.item.within(end) && (x.p >= y.q || x.q <= y.p))) {
			return true
		}
	}
	return false
}

// between is the distance two parts keep.
func (s c4Sep) between(x, y c4Kind) int {
	if x > y {
		x, y = y, x
	}
	if y == c4PartLabel {
		return [...]int{s.labelCard, s.labelTitle, s.labelBorder, s.labelLine, s.labelLabel}[x]
	}
	return [...]int{s.card, s.title, s.border, s.step}[x]
}

// tighten solves one axis: it sizes the gaps between the boxes by the lines and
// labels that run through them, and moves every line and label to its place.
// Two parts that pass each other on the other axis keep the side they are on.
func (r *c4Router) tighten(axis int) {
	s := &c4Solver{fixed: r.fixed}
	r.boxVariables(s, axis)
	var parts []c4Part
	for _, it := range r.items {
		s.ends = append(s.ends, it.hi[axis])
		across := extent(it.rect, 1-axis)
		if !it.group {
			parts = append(parts, c4Part{kind: c4PartCard, lo: it.lo[axis], hi: it.hi[axis], p: across.lo, q: across.hi, item: it})
			continue
		}
		t, at := extent(it.title, 1-axis), it.lo[axis].plus(r.sep.pad)
		size := extent(it.title, axis)
		parts = append(parts,
			c4Part{kind: c4PartTitle, lo: at, hi: at.plus(size.hi - size.lo), p: t.lo, q: t.hi, item: it},
			c4Part{kind: c4PartBorder, lo: it.lo[axis], hi: it.lo[axis], p: across.lo, q: across.hi, item: it},
			c4Part{kind: c4PartBorder, lo: it.hi[axis], hi: it.hi[axis], p: across.lo, q: across.hi, item: it})
	}
	boxes := len(parts)
	near := map[int]int{}
	legs := make([][]c4Pos, len(r.lines))
	labels := make([]c4Pos, len(r.lines))
	for i, l := range r.lines {
		legs[i], labels[i] = r.lineVariables(s, l, axis, near)
		for k := 0; k+1 < len(l.pts); k++ {
			if l.leg(k) == axis {
				continue
			}
			p, q := withOrder(coord(l.pts[k], 1-axis), coord(l.pts[k+1], 1-axis))
			part := c4Part{kind: c4PartLeg, lo: legs[i][k], hi: legs[i][k], p: p, q: q, line: l}
			if k == 0 {
				part.ends[0] = l.from
			}
			if k == len(l.pts)-2 {
				part.ends[1] = l.to
			}
			parts = append(parts, part)
		}
		if l.seg >= 0 {
			half := l.w / 2
			if axis == 1 {
				half = l.h / 2
			}
			across := extent(l.box(), 1-axis)
			parts = append(parts, c4Part{kind: c4PartLabel, lo: labels[i].plus(-half), hi: labels[i].plus(half), p: across.lo, q: across.hi, line: l})
		}
	}
	for i := range parts {
		parts[i].a, parts[i].b = s.pos(parts[i].lo), s.pos(parts[i].hi)
	}
	for i := boxes; i < len(parts); i++ {
		x := &parts[i]
		for j := 0; j < i; j++ {
			y := &parts[j]
			d := r.sep.between(x.kind, y.kind)
			if x.p-y.q >= d || y.p-x.q >= d {
				continue
			}
			if j < boxes && x.kind == c4PartLeg && x.endsBy(y) {
				continue
			}
			if x.kind == c4PartLabel && y.kind == c4PartLeg && x.line == y.line && x.lo.v == y.lo.v {
				continue
			}
			if x.a+x.b <= y.a+y.b {
				s.add(x.hi, y.lo, d)
			} else {
				s.add(y.hi, x.lo, d)
			}
		}
	}
	s.solve(near)
	r.move(s, axis, legs, labels)
}

// boxVariables gives every box its edges on axis and keeps Mermaid's order: the
// shape rows of a boundary share their columns, the members of a row their top.
func (r *c4Router) boxVariables(s *c4Solver, axis int) {
	own := func(it *c4Item) {
		e := extent(it.rect, axis)
		it.lo[axis] = s.variable(e.lo, true)
		it.hi[axis] = it.lo[axis].plus(e.hi - e.lo)
		if it.group {
			it.hi[axis] = s.variable(e.hi, true)
		}
	}
	if r.fixed {
		for _, it := range r.items {
			own(it)
		}
		return
	}
	var fill func(k *c4Item, start c4Pos)
	set := func(it *c4Item, lo c4Pos, head int) {
		e := extent(it.rect, axis)
		it.lo[axis], it.hi[axis] = lo, lo.plus(e.hi-e.lo)
		if !it.group {
			return
		}
		it.hi[axis] = s.variable(e.hi, true)
		title := extent(it.title, axis)
		s.add(lo.plus(r.sep.pad+title.hi-title.lo), it.hi[axis], r.sep.pad)
		start := lo.plus(head)
		if axis == 0 {
			// The members start under the heading unless a line or a label needs
			// room between them and the border.
			start = s.variable(it.rows[0].items[0].rect.X, true)
			s.add(lo.plus(head), start, 0)
		}
		fill(it, start)
		for _, row := range it.rows {
			for _, m := range row.items {
				s.add(m.hi[axis], it.hi[axis], r.sep.pad)
			}
		}
	}
	fill = func(k *c4Item, start c4Pos) {
		if axis == 1 {
			for i, row := range k.rows {
				top := s.variable(row.items[0].rect.Y, true)
				if i == 0 {
					s.add(start, top, 0)
				} else {
					for _, m := range k.rows[i-1].items {
						s.add(m.hi[axis], top, r.sep.gy)
					}
				}
				for _, m := range row.items {
					set(m, top, r.sep.pad+m.h+r.sep.head)
				}
			}
			return
		}
		cols := make([]c4Pos, len(k.cols))
		wide := 0
		for _, row := range k.rows {
			for _, m := range row.items {
				if row.shapes {
					wide = max(wide, m.w)
				}
			}
		}
		for _, row := range k.rows {
			for j, m := range row.items {
				if !row.shapes {
					if j == 0 {
						set(m, start, r.sep.pad)
						continue
					}
					lo := s.variable(m.rect.X, true)
					s.add(row.items[j-1].hi[axis], lo, r.sep.gx)
					set(m, lo, r.sep.pad)
					continue
				}
				if row == k.rows[0] {
					if cols[j] = start; j > 0 {
						cols[j] = s.variable(m.rect.X, true)
						s.add(cols[j-1].plus(wide), cols[j], r.sep.gx)
					}
				}
				set(m, cols[j], 0)
			}
		}
	}
	e := extent(r.page.rows[0].items[0].rect, axis)
	fill(r.page, s.variable(e.lo, true))
}

// lineVariables makes the variables of l on axis: one per leg that runs across
// it (the others have none), tied to the boxes the line ends at, and its label's
// middle. near gets the legs that only reach out and come back.
func (r *c4Router) lineVariables(s *c4Solver, l *c4Line, axis int, near map[int]int) (legs []c4Pos, label c4Pos) {
	last := len(l.pts) - 2
	if last < 0 {
		return nil, label
	}
	legs = make([]c4Pos, last+1)
	for k := range legs {
		if l.leg(k) == axis {
			continue
		}
		at := coord(l.pts[k], axis)
		legs[k] = s.variable(at, false)
		for end, it := range [2]*c4Item{l.from, l.to} {
			if (end == 0 && k != 0) || (end == 1 && k != last) {
				continue
			}
			sp := it.portSpan(l.pts[end*(last+1)], axis)
			s.add(it.lo[axis], legs[k], sp.lo)
			if it.group {
				// The far end of a border moves with its own variable.
				s.add(legs[k], it.hi[axis], extent(it.rect, axis).hi-extent(it.rect, axis).lo-sp.hi)
			} else {
				s.add(legs[k], it.lo[axis].plus(sp.hi), 0)
			}
		}
		if k > 0 && k < last {
			b, a := coord(l.pts[k-1], axis), coord(l.pts[k+2], axis)
			if b < at && a < at {
				near[legs[k].v] = -1
			} else if b > at && a > at {
				near[legs[k].v] = 1
			}
		}
	}
	if l.seg < 0 {
		return legs, label
	}
	if l.leg(l.seg) != axis {
		return legs, legs[l.seg]
	}
	label = s.variable(coord(l.label, axis), false)
	half := l.w / 2
	if axis == 1 {
		half = l.h / 2
	}
	end := func(k int) (c4Pos, int) { // the place of point k, and the line to show beside the label there
		it, head := l.from, l.head[0]
		switch {
		case k > 0 && k <= last:
			if k == l.seg {
				return legs[k-1], r.sep.endBend
			}
			return legs[k], r.sep.endBend
		case k > 0:
			it, head = l.to, l.head[1]
		}
		pos, d := it.lo[axis], r.sep.endPlain
		if coord(l.pts[k], axis) == extent(it.rect, axis).hi {
			pos = it.hi[axis]
		}
		if head {
			d = r.sep.endHead
		}
		return pos, d
	}
	a, da := end(l.seg)
	b, db := end(l.seg + 1)
	if s.pos(a) > s.pos(b) {
		a, b, da, db = b, a, db, da
	}
	s.add(a, label.plus(-half), da)
	s.add(label.plus(half), b, db)
	return legs, label
}

// portSpan is the stretch of it's side that p is on, along axis and from the
// side's start.
func (it *c4Item) portSpan(p render.Point, axis int) c4Span {
	side := c4Right
	switch {
	case axis == 0 && p.Y == it.rect.Y:
		side = c4Top
	case axis == 0:
		side = c4Bottom
	case p.X == it.rect.X:
		side = c4Left
	}
	at := coord(p, axis) - extent(it.rect, axis).lo
	for _, sp := range it.spans[side] {
		if at >= sp.lo && at <= sp.hi {
			return sp
		}
	}
	return c4Span{at, at}
}

// move puts the boxes, lines and labels where the solver has them on axis.
func (r *c4Router) move(s *c4Solver, axis int, legs [][]c4Pos, labels []c4Pos) {
	ends := make([][2]c4Pos, len(r.lines))
	for i, l := range r.lines {
		if len(l.pts) < 2 {
			continue
		}
		for e, it := range [2]*c4Item{l.from, l.to} {
			ends[i][e] = it.lo[axis]
			if coord(l.pts[e*(len(l.pts)-1)], axis) == extent(it.rect, axis).hi {
				ends[i][e] = it.hi[axis]
			}
		}
	}
	for _, it := range r.items {
		lo, hi := s.pos(it.lo[axis]), s.pos(it.hi[axis])
		if axis == 0 {
			it.rect.X, it.rect.W = lo, hi-lo
			it.title.X = lo + r.sep.pad
		} else {
			it.rect.Y, it.rect.H = lo, hi-lo
			it.title.Y = lo + r.sep.pad
		}
		if it.group {
			it.setBorderPorts(r.sep)
		}
	}
	for i, l := range r.lines {
		last := len(l.pts) - 1
		if last < 1 {
			continue
		}
		was := make([]int, last)
		for k := range was {
			was[k] = l.leg(k)
		}
		for e, k := range [2]int{0, last - 1} {
			if was[k] == axis {
				l.pts[e*last] = withCoord(l.pts[e*last], axis, s.pos(ends[i][e]))
			}
		}
		for k, o := range was {
			if o != axis {
				at := s.pos(legs[i][k])
				l.pts[k], l.pts[k+1] = withCoord(l.pts[k], axis, at), withCoord(l.pts[k+1], axis, at)
			}
		}
		if l.seg >= 0 {
			l.label = withCoord(l.label, axis, s.pos(labels[i]))
		}
	}
}

// c4Answer is one round's placement and routes, and what is wrong with them.
type c4Answer struct {
	cost  int
	rects []render.Rect
	heads []render.Rect
	lines []c4Line
}

// What a fault adds to the cost of an answer, beside its length, bends and
// crossings: far more than any of those.
const (
	c4LostCost    = 20000 // a relation with no route
	c4SharedCost  = 10000 // a line on another
	c4LabelCost   = 8000  // a label with no place of its own
	c4CrookedCost = 4000  // boxes that face each other and are not joined straight
)

// answer records the placement and routes as they are, moved to start at the
// origin, and their cost.
func (r *c4Router) answer() *c4Answer {
	x, y := 0, 0
	for i, it := range r.items {
		if i == 0 {
			x, y = it.rect.X, it.rect.Y
		}
		x, y = min(x, it.rect.X), min(y, it.rect.Y)
	}
	a := &c4Answer{}
	var all render.Rect
	for _, it := range r.items {
		it.rect.X, it.rect.Y, it.title.X, it.title.Y = it.rect.X-x, it.rect.Y-y, it.title.X-x, it.title.Y-y
		all = all.Union(it.rect)
		a.rects, a.heads = append(a.rects, it.rect), append(a.heads, it.title)
	}
	straight := map[[2]*c4Item]bool{}
	for _, l := range r.lines {
		for i := range l.pts {
			l.pts[i].X, l.pts[i].Y = l.pts[i].X-x, l.pts[i].Y-y
		}
		l.label.X, l.label.Y = l.label.X-x, l.label.Y-y
		if len(l.pts) == 2 {
			straight[[2]*c4Item{l.from, l.to}], straight[[2]*c4Item{l.to, l.from}] = true, true
		}
	}
	for i, l := range r.lines {
		if len(l.pts) < 2 {
			a.cost += c4LostCost
			continue
		}
		if l.onTop {
			a.cost += c4SharedCost
		}
		if l.w > 0 && l.seg < 0 {
			a.cost += c4LabelCost
		}
		if !straight[[2]*c4Item{l.from, l.to}] && l.from != l.to {
			if f, ok := r.facing(l.from, l.to); ok && f.share >= c4MinShare*r.sep.step {
				a.cost += c4CrookedCost
			}
		}
		a.cost += (len(l.pts)-2)*c4BendCost + r.borderPrice(l)
		for k := 0; k+1 < len(l.pts); k++ {
			a.cost += (abs(l.pts[k+1].X-l.pts[k].X) + abs(l.pts[k+1].Y-l.pts[k].Y)) / 4
			for _, o := range r.lines[:i] {
				for m := 0; m+1 < len(o.pts); m++ {
					if legsCross(l.pts[k], l.pts[k+1], o.pts[m], o.pts[m+1]) {
						a.cost += c4CrossCost
					}
				}
			}
		}
		c := *l
		c.pts = append([]render.Point(nil), l.pts...)
		a.lines = append(a.lines, c)
	}
	a.cost += all.W + all.H
	return a
}

// restore puts the boxes and lines of r where a has them.
func (a *c4Answer) restore(r *c4Router) {
	for i, it := range r.items {
		it.rect, it.title = a.rects[i], a.heads[i]
	}
	k := 0
	for _, l := range r.lines {
		if k < len(a.lines) && a.lines[k].edge == l.edge {
			*l = a.lines[k]
			l.pts = append([]render.Point(nil), l.pts...)
			k++
		} else {
			l.pts, l.seg = nil, -1
		}
	}
}

// legsCross reports whether a level and a plumb leg cross inside both.
func legsCross(a, b, c, d render.Point) bool {
	if a.Y != b.Y {
		a, b, c, d = c, d, a, b
	}
	if a.Y != b.Y || c.X != d.X {
		return false
	}
	x0, x1 := withOrder(a.X, b.X)
	y0, y1 := withOrder(c.Y, d.Y)
	return x0 < c.X && c.X < x1 && y0 < a.Y && a.Y < y1
}
