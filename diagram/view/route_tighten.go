package view

import "github.com/ricochet2200/glimmer/render"

// partKind is what a routePart is of.
type partKind int

const (
	partBox partKind = iota
	partTitle
	partBorder
	partLeg
	partLabel
)

// routePart is a thing that takes room on the axis being solved: a box, a side of
// a group, a leg of a line that runs across the axis, or a label.
type routePart struct {
	kind   partKind
	lo, hi axisPos
	a, b   int // where lo and hi start
	p, q   int // its extent on the other axis
	item   *routeBox
	line   *routeLine
	ends   [2]*routeBox // the boxes a leg ends at
	near   bool         // the label is one beside an end of its line
}

// endsBy reports whether the leg x stops at the box y is of, or outside a
// group that y is inside: the two are near only where the line ends.
func (x *routePart) endsBy(y *routePart) bool {
	for _, end := range x.ends {
		if end != nil && (y.item == end || (y.item.within(end) && (x.p >= y.q || x.q <= y.p))) {
			return true
		}
	}
	return false
}

// between is the distance two parts keep.
func (s routeSep) between(x, y partKind) int {
	if x > y {
		x, y = y, x
	}
	if y == partLabel {
		return [...]int{s.labelBox, s.labelTitle, s.labelBorder, s.labelLine, s.labelLabel}[x]
	}
	return [...]int{s.box, s.title, s.border, s.step}[x]
}

// tighten solves one axis: it sizes the gaps between the boxes by the lines and
// labels that run through them, and moves every line and label to its place.
// Two parts that pass each other on the other axis keep the side they are on.
func (r *router) tighten(axis int) {
	s := newAxisSolver(r.fixed)
	r.boxVariables(s, axis)
	var parts []routePart
	for _, it := range r.items {
		s.ends = append(s.ends, it.hi[axis])
		across := extent(it.rect, 1-axis)
		if !it.group {
			parts = append(parts, routePart{kind: partBox, lo: it.lo[axis], hi: it.hi[axis], p: across.lo, q: across.hi, item: it})
			continue
		}
		t, at := extent(it.title, 1-axis), it.headingLo(axis, r.sep)
		size := extent(it.title, axis)
		parts = append(parts,
			routePart{kind: partTitle, lo: at, hi: at.plus(size.hi - size.lo), p: t.lo, q: t.hi, item: it},
			routePart{kind: partBorder, lo: it.lo[axis], hi: it.lo[axis], p: across.lo, q: across.hi, item: it},
			routePart{kind: partBorder, lo: it.hi[axis], hi: it.hi[axis], p: across.lo, q: across.hi, item: it})
	}
	boxes := len(parts)
	near := map[int]int{}
	legs := make([][]axisPos, len(r.lines))
	labels := make([]axisPos, len(r.lines))
	ends := r.lineEnds(axis)
	for i, l := range r.lines {
		legs[i], labels[i] = r.lineVariables(s, l, axis, near)
		for k := 0; k+1 < len(l.pts); k++ {
			if l.leg(k) == axis {
				continue
			}
			p, q := withOrder(coord(l.pts[k], 1-axis), coord(l.pts[k+1], 1-axis))
			part := routePart{kind: partLeg, lo: legs[i][k], hi: legs[i][k], p: p, q: q, line: l}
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
			parts = append(parts, routePart{kind: partLabel, lo: labels[i].plus(-half), hi: labels[i].plus(half), p: across.lo, q: across.hi, line: l})
		}
		if r.page.order != nil {
			parts = append(parts, r.nearLabels(l, axis, legs[i], ends[i])...)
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
			if x.near || y.near {
				d = r.sep.title / 2 // small, and beside what they are of
			}
			if x.p-y.q >= d || y.p-x.q >= d {
				continue
			}
			if j < boxes && x.kind == partLeg && x.endsBy(y) {
				continue
			}
			if r.page.order != nil && x.kind == partLeg && y.kind == partLeg && x.a == y.a && x.line != y.line {
				// One goes on where the other ended, past a bar no thicker than a step.
				s.add(x.hi, y.lo, 0)
				s.add(y.hi, x.lo, 0)
				continue
			}
			if x.kind == partLabel && y.kind == partLeg && x.line == y.line && x.lo.v == y.lo.v {
				continue
			}
			if x.a+x.b <= y.a+y.b {
				s.add(x.hi, y.lo, d)
			} else {
				s.add(y.hi, x.lo, d)
			}
		}
	}
	switch {
	case r.page.grid != nil:
		r.solveGrid(s, axis, near)
	case r.page.order != nil && !r.fixed:
		r.centrePorts(s, axis, legs)
		s.stand(near)
	default:
		s.solve(near)
	}
	r.move(s, axis, legs, labels, ends)
	r.frameBare()
}

// orBox is a, or b when there is none.
func orBox(a, b *routeBox) *routeBox {
	if a != nil {
		return a
	}
	return b
}

// headingLo is where the heading of group it starts on axis.
func (it *routeBox) headingLo(axis int, sep routeSep) axisPos {
	if axis == 0 && it.aside {
		return it.past.lo[axis].plus(it.past.mid[axis] + it.pastBy)
	}
	return it.lo[axis].plus(sep.pad)
}

// boxVariables gives every box its edges on axis and keeps Mermaid's order: the
// shape rows of a group share their columns, the members of a row their top.
func (r *router) boxVariables(s *axisSolver, axis int) {
	own := func(it *routeBox) {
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
	if r.page.grid != nil {
		r.gridVariables(s, axis)
		return
	}
	if r.page.lattice != nil {
		r.latticeVariables(s, axis)
		return
	}
	if r.page.order != nil {
		r.orderVariables(s, axis, func(p orderPair) int { return p.gap }, func(g *routeBox) [2][2]int { return g.extra })
		return
	}
	var fill func(k *routeBox, start axisPos)
	set := func(it *routeBox, lo axisPos, head int) {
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
	fill = func(k *routeBox, start axisPos) {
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
		cols := make([]axisPos, len(k.cols))
		wide := 0
		for _, row := range k.rows {
			for _, m := range row.items {
				if row.lined {
					wide = max(wide, m.w)
				}
			}
		}
		for _, row := range k.rows {
			for j, m := range row.items {
				if !row.lined {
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
func (r *router) lineVariables(s *axisSolver, l *routeLine, axis int, near map[int]int) (legs []axisPos, label axisPos) {
	last := len(l.pts) - 2
	if last < 0 {
		return nil, label
	}
	legs = make([]axisPos, last+1)
	for k := range legs {
		if l.leg(k) == axis {
			continue
		}
		at := coord(l.pts[k], axis)
		legs[k] = s.variable(at, false)
		for end, it := range [2]*routeBox{l.from, l.to} {
			if (end == 0 && k != 0) || (end == 1 && k != last) {
				continue
			}
			if !it.group && r.throughMiddle(l, axis, at) {
				s.add(it.lo[axis].plus(it.mid[axis]), legs[k], 0)
				s.add(legs[k], it.lo[axis].plus(it.mid[axis]), 0)
			}
			if b := orBox(l.beside[end], it); r.page.lattice != nil && !b.group && (k != 0 || end == 0) {
				s.wish = append(s.wish, axisWish{legs[k].v, b.lo[axis].plus(b.mid[axis])})
			}
			if b := l.beside[end]; b != nil {
				sp := b.spanFor(it.sideOf(l.pts[end*(last+1)], axis), at, axis)
				s.add(b.lo[axis], legs[k], sp.lo)
				s.add(legs[k], b.lo[axis].plus(sp.hi), 0)
				continue
			}
			if it.parent.grid != nil {
				// The side may be stretched, and its ports with it.
				span := it.portNow(l.pts[end*(last+1)], axis)
				s.add(s.sized(it.lo[axis], func() int { return span().lo }), legs[k], 0)
				s.add(legs[k], s.sized(it.lo[axis], func() int { return span().hi }), 0)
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
	if last == 0 && l.leg(0) == axis && r.page.order != nil {
		// The markers of a straight line have line between them, as between a box and the
		// border of the group it is in.
		ends := r.endsOf(l, axis)
		if s.pos(ends[0]) > s.pos(ends[1]) {
			ends[0], ends[1] = ends[1], ends[0]
		}
		s.add(ends[0], ends[1], l.reach[0]+l.reach[1]+r.sep.endBend)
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
	end := func(k int) (axisPos, int) { // the place of point k, and the line to show beside the label there
		it, d := l.from, l.endRoom(0, axis, r.sep)
		switch {
		case k > 0 && k <= last:
			if k == l.seg {
				return legs[k-1], r.sep.endBend
			}
			return legs[k], r.sep.endBend
		case k > 0:
			it, d = l.to, l.endRoom(1, axis, r.sep)
		}
		pos := it.lo[axis]
		if coord(l.pts[k], axis) == extent(it.rect, axis).hi {
			pos = it.hi[axis]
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

// throughMiddle reports whether l is a straight line at v on axis through the middles of
// two boxes in line, or through that of a box to a group. Then it stays there, and what is
// in the way of its label makes room for it.
func (r *router) throughMiddle(l *routeLine, axis, v int) bool {
	if r.page.order == nil || r.fixed || len(l.pts) != 2 || (l.from.group && l.to.group) {
		return false
	}
	if l.from.group || l.to.group {
		it := l.from
		if it.group {
			it = l.to
		}
		return v == extent(it.rect, axis).lo+it.mid[axis]
	}
	return l.from.on[axis] == l.to.on[axis] && v == extent(l.from.rect, axis).lo+l.from.mid[axis]
}

// sideOf is the side of it that p is on, p being on a leg across axis.
func (it *routeBox) sideOf(p render.Point, axis int) routeSide {
	switch {
	case axis == 0 && p.Y == it.rect.Y:
		return sideTop
	case axis == 0:
		return sideBottom
	case p.X == it.rect.X:
		return sideLeft
	}
	return sideRight
}

// portNow is portSpan of p now and after the box has been given another size.
func (it *routeBox) portNow(p render.Point, axis int) func() routeSpan {
	side, sp := it.sideOf(p, axis), it.portSpan(p, axis)
	k, n := -1, len(it.spans[side])
	for i, s := range it.spans[side] {
		if s == sp {
			k = i
		}
	}
	return func() routeSpan {
		switch now := it.spans[side]; {
		case k < 0:
			return sp
		case len(now) == n:
			return now[k]
		default:
			return now[min(k, len(now)-1)]
		}
	}
}

// portSpan is the stretch of it's side that p is on, along axis and from the
// side's start.
func (it *routeBox) portSpan(p render.Point, axis int) routeSpan {
	return it.spanFor(it.sideOf(p, axis), coord(p, axis), axis)
}

// spanFor is the stretch of side that coordinate v of axis is on, from the side's
// start.
func (it *routeBox) spanFor(side routeSide, v, axis int) routeSpan {
	at := v - extent(it.rect, axis).lo
	for _, sp := range it.spans[side] {
		if at >= sp.lo && at <= sp.hi {
			return sp
		}
	}
	return routeSpan{at, at}
}

// lineEnds is the edge of a box that each end of every line is on, along axis.
func (r *router) lineEnds(axis int) [][2]axisPos {
	ends := make([][2]axisPos, len(r.lines))
	for i, l := range r.lines {
		if len(l.pts) >= 2 {
			ends[i] = r.endsOf(l, axis)
		}
	}
	return ends
}

// endsOf is lineEnds for one line.
func (r *router) endsOf(l *routeLine, axis int) (ends [2]axisPos) {
	for e, it := range [2]*routeBox{l.from, l.to} {
		ends[e] = it.lo[axis]
		if coord(l.pts[e*(len(l.pts)-1)], axis) == extent(it.rect, axis).hi {
			ends[e] = it.hi[axis]
		}
	}
	return ends
}

// move puts the boxes, lines and labels where the solver has them on axis.
func (r *router) move(s *axisSolver, axis int, legs [][]axisPos, labels []axisPos, ends [][2]axisPos) {
	for _, it := range r.items {
		lo, hi := s.pos(it.lo[axis]), s.pos(it.hi[axis])
		if axis == 0 {
			it.rect.X, it.rect.W = lo, hi-lo
			it.title.X = s.pos(it.headingLo(axis, r.sep))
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

// routeAnswer is one round's placement and routes, and what is wrong with them.
type routeAnswer struct {
	cost int
	// wrong are the lines, by place, that have no route or share one, have no
	// place for their label, are not straight though their boxes face each other, or step
	// aside by a few units.
	wrong []int
	rects []render.Rect
	heads []render.Rect
	lines []routeLine
	gaps  [2][]int // of the grids, see gridGaps
}

// What a fault adds to the cost of an answer, beside its length, bends and
// crossings: far more than any of those.
const (
	lostCost    = 20000 // a line with no route
	sharedCost  = 10000 // a line on another
	labelCost   = 8000  // a label with no place of its own
	crookedCost = 4000  // boxes that face each other and are not joined straight
	asideCost   = 2000  // a line that steps aside by a few units, in a page in an order
)

// answer records the placement and routes as they are, moved to start at the
// origin, and their cost.
func (r *router) answer() *routeAnswer {
	x, y := 0, 0
	for i, it := range r.items {
		if i == 0 {
			x, y = it.rect.X, it.rect.Y
		}
		x, y = min(x, it.rect.X), min(y, it.rect.Y)
	}
	a := &routeAnswer{}
	if r.page.grid != nil {
		at := r.page.rect
		placeGrid(r.page, at.X-x, at.Y-y, r.sep)
		a.gaps = [2][]int{r.gridGaps(0), r.gridGaps(1)}
	}
	var all render.Rect
	for _, it := range r.items {
		if r.page.grid == nil {
			it.rect.X, it.rect.Y, it.title.X, it.title.Y = it.rect.X-x, it.rect.Y-y, it.title.X-x, it.title.Y-y
		}
		all = all.Union(it.rect)
		a.rects, a.heads = append(a.rects, it.rect), append(a.heads, it.title)
	}
	straight := map[[2]*routeBox]bool{}
	for _, l := range r.lines {
		for i := range l.pts {
			l.pts[i].X, l.pts[i].Y = l.pts[i].X-x, l.pts[i].Y-y
		}
		l.label.X, l.label.Y = l.label.X-x, l.label.Y-y
		if len(l.pts) == 2 {
			straight[[2]*routeBox{l.from, l.to}], straight[[2]*routeBox{l.to, l.from}] = true, true
		}
	}
	for i, l := range r.lines {
		wrong := func(cost int) {
			if a.cost += cost; len(a.wrong) == 0 || a.wrong[len(a.wrong)-1] != l.n {
				a.wrong = append(a.wrong, l.n)
			}
		}
		if len(l.pts) < 2 {
			wrong(prices().lost)
			continue
		}
		if l.onTop {
			wrong(prices().shared)
		}
		if l.w > 0 && l.seg < 0 {
			wrong(prices().label)
		}
		if !straight[[2]*routeBox{l.from, l.to}] && l.from != l.to {
			if f, ok := r.facingOf(l); ok && l.joins(&f) && f.share >= minShare*r.sep.step {
				wrong(prices().crooked)
			}
		}
		if r.page.order != nil && l.stepsAside(r.sep.step*3/2) {
			wrong(prices().aside)
		}
		a.cost += (len(l.pts)-2)*prices().bend + r.borderPrice(l) + r.awayPrice(l)
		for k := 0; k+1 < len(l.pts); k++ {
			a.cost += (abs(l.pts[k+1].X-l.pts[k].X) + abs(l.pts[k+1].Y-l.pts[k].Y)) / 4
			for _, o := range r.lines[:i] {
				for m := 0; m+1 < len(o.pts); m++ {
					if legsCross(l.pts[k], l.pts[k+1], o.pts[m], o.pts[m+1]) {
						a.cost += prices().cross
					}
				}
			}
		}
		c := *l
		c.pts = append([]render.Point(nil), l.pts...)
		a.lines = append(a.lines, c)
	}
	a.cost += all.W + all.H
	if r.page.order != nil {
		a.cost += 3 * all.W // a page makes a wide picture smaller, and not a tall one
	}
	return a
}

// restore puts the boxes and lines of r where a has them.
func (a *routeAnswer) restore(r *router) {
	for axis, gaps := range a.gaps {
		if gaps != nil {
			r.setGridGaps(axis, gaps)
		}
	}
	for i, it := range r.items {
		it.rect, it.title = a.rects[i], a.heads[i]
	}
	k := 0
	for _, l := range r.lines {
		if k < len(a.lines) && a.lines[k].n == l.n {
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
