package view

import (
	"slices"
	"sort"

	"github.com/ricochet2200/glimmer/render"
)

// routeOrder is the fourth way the boxes of a page can stand: in the order a layout
// has found for them. The members of the page and of each group stand in layers along
// the flow of their group (routeBox.flow), in the order they have in their layer.
// Every box comes with a place, and stays as near it as the lines and labels between
// the boxes let it.
//
// The boxes of one layer have their middles on one line across the flow, and those of a
// chain on one line along it (lineUp). Each such line is one variable of the solver, so
// what is pushed takes all of them with it.
//
// **invariant:** no box changes its layer or its place in it, and two neighbours keep
// at least their gap.
type routeOrder struct {
	leaves, groups []*routeBox // every one, also what is not drawn; a group before what is in it
	// want is where each line of boxes (axis 0: upright ones, their x) would be.
	want [2][]int
	next [2][]orderPair
}

// orderPair is two neighbours, the first before the second on an axis.
type orderPair struct {
	a, b *routeBox
	gap  int
}

// orderSnap is how far apart the middles of two joined boxes may be, as a share of the
// routing step, to be put in line: a line that steps aside by less reads as a mistake.
const orderSnap = 1.5

// startOrder works out, from the places the boxes came with, which layers there are,
// who stands beside whom, and where each box would be.
func (r *router) startOrder() {
	o := r.page.order
	r.linesAt = map[*routeBox][]*routeLine{}
	for _, l := range r.lines {
		r.linesAt[l.from] = append(r.linesAt[l.from], l)
		if l.to != l.from {
			r.linesAt[l.to] = append(r.linesAt[l.to], l)
		}
	}
	var fill func(k *routeBox)
	fill = func(k *routeBox) {
		for _, it := range k.kids {
			it.parent = k
			if len(it.kids) == 0 {
				it.mid = [2]int{it.w / 2, it.h / 2}
				o.leaves = append(o.leaves, it)
				continue
			}
			o.groups = append(o.groups, it)
			fill(it)
		}
	}
	fill(r.page)
	if r.fixed {
		r.frameOrder(nil)
		return
	}
	for i := len(o.groups) - 1; i >= 0; i-- {
		g := o.groups[i]
		r.frameGroup(g, [2][2]int{})
		if !g.bare {
			// What is in a group with a wide heading stands under the middle of it.
			lo, hi := g.kids[0].rect.X, g.kids[0].rect.Right()
			for _, m := range g.kids {
				lo, hi = min(lo, m.rect.X), max(hi, m.rect.Right())
			}
			beside := max(g.w-(hi-lo), 0) / 2
			g.extra[0] = [2]int{beside, beside}
		}
	}
	layers := map[*routeBox][][]*routeBox{}
	levels := append([]*routeBox{r.page}, o.groups...)
	for _, k := range levels {
		layers[k] = orderLayers(k)
	}
	for i := len(levels) - 1; i >= 0; i-- {
		k := levels[i]
		for _, layer := range layers[k] {
			// The middles of a layer are in line.
			lo, hi := extent(layer[0].rect, k.flow).lo, extent(layer[0].rect, k.flow).hi
			for _, it := range layer {
				e := extent(it.rect, k.flow)
				lo, hi = min(lo, e.lo), max(hi, e.hi)
			}
			for _, it := range layer {
				e := extent(it.rect, k.flow)
				it.shift(k.flow, (lo+hi-e.hi-e.lo)/2)
			}
		}
	}
	for _, k := range levels {
		for i, layer := range layers[k] {
			for j, it := range layer {
				if j > 0 {
					o.next[1-k.flow] = append(o.next[1-k.flow], orderPair{layer[j-1], it, r.sep.cross})
				}
				if i == 0 {
					continue
				}
				for _, up := range layers[k][i-1] {
					gap := r.sep.gapOf(k.flow)
					for _, b := range [2]*routeBox{up, it} {
						if b.bare && b.group {
							gap -= r.sep.pad // it has that much inside, with no border to see
						}
					}
					o.next[k.flow] = append(o.next[k.flow], orderPair{up, it, gap})
				}
			}
		}
	}
	r.lineUp(levels, layers)
}

// shift moves a box and all that is in it by d along axis.
func (it *routeBox) shift(axis, d int) {
	if axis == 0 {
		it.rect.X, it.title.X = it.rect.X+d, it.title.X+d
	} else {
		it.rect.Y, it.title.Y = it.rect.Y+d, it.title.Y+d
	}
	for _, m := range it.kids {
		m.shift(axis, d)
	}
}

// orderLayers are the members of k by the layer they stand in along its flow, each
// layer in the order across it.
func orderLayers(k *routeBox) (out [][]*routeBox) {
	all := append([]*routeBox(nil), k.kids...)
	at := func(it *routeBox, axis int) int { return extent(it.rect, axis).lo }
	sort.SliceStable(all, func(i, j int) bool { return at(all[i], k.flow) < at(all[j], k.flow) })
	far := 0
	for i, it := range all {
		if e := extent(it.rect, k.flow); i == 0 || e.lo >= far {
			out, far = append(out, nil), e.hi
		} else {
			far = max(far, e.hi)
		}
		out[len(out)-1] = append(out[len(out)-1], it)
	}
	for _, layer := range out {
		sort.SliceStable(layer, func(i, j int) bool { return at(layer[i], 1-k.flow) < at(layer[j], 1-k.flow) })
	}
	return out
}

// memberOf is the member of k that it is or is in, nil when it is in none.
func (it *routeBox) memberOf(k *routeBox) *routeBox {
	for p := it; p != nil; p = p.parent {
		if p.parent == k {
			return p
		}
	}
	return nil
}

// orderPull draws two boxes that are joined together across the flow.
type orderPull struct {
	a, b   *routeBox
	weight int
}

// Weights of a pull: a line to the next layer can be straight, one that passes other
// layers goes round their boxes anyway, and all are stronger than the pull to the place
// the layout gave, which keeps a long flow from drifting off to one side.
const (
	nextPull = 8
	farPull  = 2
	homePull = 2
)

// alignPasses is how often the boxes are drawn towards those they are joined to.
const alignPasses = 60

// lineUp gives every box its two lines, and each line its place. A box shares one line
// with the boxes of its layer. Across the flow it shares one with the box it alone
// follows and that it alone is followed by, so a chain is as straight as it can be. The
// lines are then drawn towards the middle of those they are joined to, as far as the
// order lets them, for a layout by layers puts every layer in the middle of the page, where
// a box is seldom under the one it follows; and two that come out all but in line become
// one.
func (r *router) lineUp(levels []*routeBox, layers map[*routeBox][][]*routeBox) {
	place := map[*routeBox]int{} // the layer of each box in its level
	for _, k := range levels {
		for i, layer := range layers[k] {
			for _, it := range layer {
				place[it] = i
			}
		}
	}
	var pulls [2][]orderPull
	near := [2]map[*routeBox]map[*routeBox]bool{{}, {}} // who follows a box in the next layer, and whom it follows
	put := func(way int, a, b *routeBox) {
		if near[way][a] == nil {
			near[way][a] = map[*routeBox]bool{}
		}
		near[way][a][b] = true
	}
	for _, l := range r.links {
		for _, k := range levels {
			a, b := l[0].memberOf(k), l[1].memberOf(k)
			if a == nil || b == nil || a == b {
				continue
			}
			p := orderPull{l[0], l[1], farPull}
			switch place[b] - place[a] {
			case 1:
				p.weight = nextPull
				put(0, l[0], l[1])
				put(1, l[1], l[0])
			case -1:
				p.weight = nextPull
				put(0, l[1], l[0])
				put(1, l[0], l[1])
			}
			pulls[1-k.flow] = append(pulls[1-k.flow], p)
		}
	}
	for axis := range 2 {
		g := newOrderLines(r, axis)
		for _, k := range levels {
			if k.flow != axis {
				continue
			}
			for _, layer := range layers[k] {
				var first *routeBox
				for _, it := range layer {
					if len(it.kids) > 0 {
						continue
					}
					if first == nil {
						first = it
					}
					g.join(first, it)
				}
			}
		}
		single := func(a, b *routeBox) bool { return len(near[0][a]) == 1 && near[0][a][b] && len(near[1][b]) == 1 }
		leaf := func(p orderPull) bool { return len(p.a.kids) == 0 && len(p.b.kids) == 0 && p.a != p.b }
		for _, p := range pulls[axis] {
			if leaf(p) && (single(p.a, p.b) || single(p.b, p.a)) {
				g.join(p.a, p.b)
			}
		}
		g.settle(r)
		g.draw(r, pulls[axis])
		joined := false
		for _, p := range pulls[axis] {
			if leaf(p) && abs(g.middle(p.a)-g.middle(p.b)) <= int(orderSnap*float64(r.sep.step)) {
				joined = g.join(p.a, p.b) || joined
			}
		}
		if joined {
			g.settle(r)
			g.draw(r, pulls[axis])
		}
	}
}

// orderLines is the lines of boxes on one axis while they are made.
type orderLines struct {
	axis int
	root map[*routeBox]*routeBox
	// after is what stands after a line or a border of a group, by the box that stands for it:
	// what would go round in a ring may not be one line.
	after map[orderEdge][]orderEdge
	at    map[*routeBox]int // where a line starts out
}

// orderEdge is a line of boxes (far false) or the near or the far border of a group.
type orderEdge struct {
	it  *routeBox
	far bool
}

func newOrderLines(r *router, axis int) *orderLines {
	g := &orderLines{axis: axis, root: map[*routeBox]*routeBox{}, after: map[orderEdge][]orderEdge{}, at: map[*routeBox]int{}}
	o := r.page.order
	for _, it := range o.leaves {
		g.root[it], g.at[it] = it, extent(it.rect, axis).lo+it.mid[axis]
	}
	edge := func(it *routeBox, far bool) orderEdge { return orderEdge{it, far && len(it.kids) > 0} }
	for _, k := range o.groups {
		for _, m := range k.kids {
			g.after[orderEdge{k, false}] = append(g.after[orderEdge{k, false}], edge(m, false))
			g.after[edge(m, true)] = append(g.after[edge(m, true)], orderEdge{k, true})
		}
	}
	for _, p := range o.next[axis] {
		g.after[edge(p.a, true)] = append(g.after[edge(p.a, true)], edge(p.b, false))
	}
	return g
}

func (g *orderLines) find(it *routeBox) *routeBox {
	for g.root[it] != it {
		g.root[it] = g.root[g.root[it]]
		it = g.root[it]
	}
	return it
}

// join puts a and b on one line, unless one has to stand after the other. It reports
// whether they were not on one yet.
func (g *orderLines) join(a, b *routeBox) bool {
	a, b = g.find(a), g.find(b)
	if a == b || g.reaches(a, b) || g.reaches(b, a) {
		return false
	}
	g.root[b] = a
	g.at[a] = (g.at[a] + g.at[b]) / 2
	g.after[orderEdge{a, false}] = append(g.after[orderEdge{a, false}], g.after[orderEdge{b, false}]...)
	return true
}

// reaches reports whether something has to stand after line a and before or on line b.
func (g *orderLines) reaches(a, b *routeBox) bool {
	seen := map[orderEdge]bool{}
	var visit func(e orderEdge) bool
	visit = func(e orderEdge) bool {
		if _, leaf := g.root[e.it]; leaf {
			e.it = g.find(e.it)
		}
		if seen[e] {
			return false
		}
		seen[e] = true
		for _, n := range g.after[e] {
			if _, leaf := g.root[n.it]; leaf && g.find(n.it) == b {
				return true
			}
			if visit(n) {
				return true
			}
		}
		return false
	}
	return visit(orderEdge{a, false})
}

// settle numbers the lines, as the boxes and the order keep them.
func (g *orderLines) settle(r *router) {
	o, line := r.page.order, map[*routeBox]int{}
	o.want[g.axis] = nil
	for _, it := range o.leaves {
		k := g.find(it)
		if _, ok := line[k]; !ok {
			line[k] = len(o.want[g.axis])
			o.want[g.axis] = append(o.want[g.axis], g.at[k])
		}
		it.on[g.axis] = line[k]
	}
}

// middle is where the middle of a box is, between its members for a group.
func (g *orderLines) middle(it *routeBox) int {
	e := extent(it.rect, g.axis)
	if len(it.kids) == 0 {
		return e.lo + it.mid[g.axis]
	}
	return (e.lo + e.hi) / 2
}

// draw moves the lines towards the middle of those they are joined to, each time as near
// as the order lets them, and leaves every box where its line came to.
func (g *orderLines) draw(r *router, pulls []orderPull) {
	o := r.page.order
	want := o.want[g.axis]
	s := newAxisSolver(false)
	s.loose = true
	r.orderVariables(s, g.axis, func(p orderPair) int { return p.gap }, func(it *routeBox) [2][2]int { return it.extra })
	home := append([]int(nil), want...)
	put := func() {
		s.standBoxes()
		for _, it := range o.leaves {
			it.setOn(g.axis, s.pos(it.lo[g.axis]), it.sizeOn(g.axis))
		}
		r.frameOrder(nil)
	}
	put()
	if len(pulls) == 0 {
		return
	}
	sum, weight, boxes := make([]int, len(want)), make([]int, len(want)), make([]int, len(want))
	for _, it := range o.leaves {
		boxes[it.on[g.axis]]++
	}
	for range alignPasses {
		for j := range want {
			weight[j] = homePull * boxes[j]
			sum[j] = weight[j] * (home[j] - want[j])
		}
		for _, p := range pulls {
			d := p.weight * (g.middle(p.b) - g.middle(p.a))
			add := func(it *routeBox, d int) {
				each := []*routeBox{it}
				if len(it.kids) > 0 {
					each = it.leavesIn()
				}
				for _, m := range each {
					sum[m.on[g.axis]] += d
					weight[m.on[g.axis]] += p.weight
				}
			}
			add(p.a, d)
			add(p.b, -d)
		}
		moved := false
		for _, it := range o.leaves {
			want[it.on[g.axis]] = extent(it.rect, g.axis).lo + it.mid[g.axis]
		}
		for j := range want {
			// Half way: two that are drawn to each other meet.
			d := sum[j] / (2 * weight[j])
			want[j] += d
			moved = moved || d != 0
		}
		if !moved {
			break
		}
		for v, j := range s.lineOf {
			s.want[v] = want[j]
		}
		put()
	}
	for _, it := range o.leaves {
		want[it.on[g.axis]] = extent(it.rect, g.axis).lo + it.mid[g.axis]
	}
	g.together(r)
}

// together starts the parts of a level that nothing joins, which stand one after the other
// along its flow, at the same place across it: each was moved by itself.
func (g *orderLines) together(r *router) {
	o := r.page.order
	for _, k := range append([]*routeBox{r.page}, o.groups...) {
		if k.flow == g.axis || len(k.kids) < 2 {
			continue
		}
		part := map[*routeBox]*routeBox{}
		for _, it := range k.kids {
			part[it] = it
		}
		var find func(it *routeBox) *routeBox
		find = func(it *routeBox) *routeBox {
			if part[it] != it {
				part[it] = find(part[it])
			}
			return part[it]
		}
		joined := false // a member is joined to something outside, which says where it is
		for _, l := range r.links {
			switch a, b := l[0].memberOf(k), l[1].memberOf(k); {
			case a != nil && b != nil:
				part[find(b)] = find(a)
			case a != nil || b != nil:
				joined = true
			}
		}
		if joined {
			continue
		}
		least := map[*routeBox]int{}
		for _, it := range k.kids {
			p, lo := find(it), extent(it.rect, g.axis).lo
			if was, ok := least[p]; !ok || lo < was {
				least[p] = lo
			}
		}
		first := least[find(k.kids[0])]
		moved := map[int]bool{}
		for _, it := range k.kids {
			d := first - least[find(it)]
			each := it.leavesIn()
			if len(it.kids) == 0 {
				each = []*routeBox{it}
			}
			for _, m := range each {
				if j := m.on[g.axis]; d != 0 && !moved[j] {
					o.want[g.axis][j] += d
					moved[j] = true
				}
			}
			if d != 0 {
				it.shift(g.axis, d)
			}
		}
	}
}

// leavesIn are the boxes in group it, at any depth.
func (it *routeBox) leavesIn() (out []*routeBox) {
	for _, m := range it.kids {
		if len(m.kids) == 0 {
			out = append(out, m)
		} else {
			out = append(out, m.leavesIn()...)
		}
	}
	return out
}

// frameGroup puts the border and the heading of g round its members, with room more
// than the padding before and after them on each axis.
func (r *router) frameGroup(g *routeBox, room [2][2]int) {
	var all render.Rect
	for i, m := range g.kids {
		if i == 0 {
			all = m.rect
		}
		all = all.Union(m.rect)
	}
	pad := r.sep.pad
	if g.bare {
		g.rect = grown(all, pad)
		return
	}
	x, y := all.X-room[0][0]-pad, all.Y-room[1][0]-pad-g.h-r.sep.head
	g.rect = render.Rect{X: x, Y: y, W: max(all.Right()+room[0][1]+pad-x, g.w+2*pad), H: all.Bottom() + room[1][1] + pad - y}
	g.title = render.Rect{X: x + pad, Y: y + pad, W: g.w, H: g.h}
}

// frameOrder frames every group, the inner ones first. room is nil for none.
func (r *router) frameOrder(room func(g *routeBox) [2][2]int) {
	groups := r.page.order.groups
	for i := len(groups) - 1; i >= 0; i-- {
		var d [2][2]int
		if room != nil && !groups[i].bare {
			d = room(groups[i])
		}
		r.frameGroup(groups[i], d)
	}
}

// frameBare goes round what is in the groups with no border, which the solver does not
// place.
func (r *router) frameBare() {
	if r.page.order == nil {
		return
	}
	groups := r.page.order.groups
	for i := len(groups) - 1; i >= 0; i-- {
		if groups[i].bare {
			r.frameGroup(groups[i], [2][2]int{})
		}
	}
}

// orderVariables makes the variables of a page in an order: one for each line of boxes,
// and two for each group, whose borders go as near its members as they can. Neighbours
// keep the distance gap says, and a group's members the room it has beyond its padding.
func (r *router) orderVariables(s *axisSolver, axis int, gap func(p orderPair) int, room func(g *routeBox) [2][2]int) {
	o, sep := r.page.order, r.sep
	at := make([]axisPos, len(o.want[axis]))
	for _, it := range o.leaves {
		at[it.on[axis]].off = extent(it.rect, axis).lo + it.mid[axis]
	}
	for j := range at {
		at[j] = s.variable(at[j].off, true)
		s.want[at[j].v] = o.want[axis][j]
		s.lineOf[at[j].v] = j
	}
	for _, it := range o.leaves {
		it.lo[axis] = at[it.on[axis]].plus(-it.mid[axis])
		it.hi[axis] = it.lo[axis].plus(it.sizeOn(axis))
	}
	for _, g := range o.groups {
		e := extent(g.rect, axis)
		g.lo[axis], g.hi[axis] = s.variable(e.lo, true), s.variable(e.hi, true)
		s.hug = append(s.hug, [2]int{g.lo[axis].v, g.hi[axis].v})
		if axis == 0 && !g.bare {
			s.add(g.lo[axis].plus(sep.pad+g.w), g.hi[axis], sep.pad)
		}
	}
	for _, g := range o.groups {
		before, after := sep.pad, sep.pad
		if !g.bare {
			d := room(g)[axis]
			before, after = sep.pad+g.headOf(axis, sep)+d[0], sep.pad+d[1]
		}
		for _, m := range g.kids {
			s.add(g.lo[axis], m.lo[axis], before)
			s.add(m.hi[axis], g.hi[axis], after)
		}
	}
	for _, p := range o.next[axis] {
		s.add(p.a.hi[axis], p.b.lo[axis], gap(p))
	}
}

// layOrder puts every box as near its place as it goes with the gaps and the room
// given, its middle on a track.
func (r *router) layOrder(gap func(axis int, p orderPair) int, room func(g *routeBox) [2][2]int) {
	for axis := range 2 {
		s := newAxisSolver(false)
		s.loose = true
		r.orderVariables(s, axis, func(p orderPair) int { return gap(axis, p) + r.sep.step }, room)
		s.stand(nil)
		for _, it := range r.page.order.leaves {
			mid := floorTo(s.pos(it.lo[axis])+it.mid[axis], r.sep.step)
			it.setOn(axis, mid-it.mid[axis], it.sizeOn(axis))
		}
	}
	r.frameOrder(room)
}

// openOrder moves the boxes of the last answer apart by across and down more than they
// are, and the borders of groups away from their members.
func (r *router) openOrder(across, down int) {
	by := [2]int{across, down}
	gaps := map[[2]*routeBox]int{}
	for axis := range 2 {
		for _, p := range r.page.order.next[axis] {
			gaps[[2]*routeBox{p.a, p.b}] = extent(p.b.rect, axis).lo - extent(p.a.rect, axis).hi + by[axis]
		}
	}
	rooms := map[*routeBox][2][2]int{}
	for _, g := range r.page.order.groups {
		var d [2][2]int
		for axis := range 2 {
			e := extent(g.rect, axis)
			lo, hi := e.hi, e.lo
			for _, m := range g.kids {
				o := extent(m.rect, axis)
				lo, hi = min(lo, o.lo), max(hi, o.hi)
			}
			d[axis] = [2]int{max(lo-e.lo-r.sep.pad-g.headOf(axis, r.sep), 0), max(e.hi-hi-r.sep.pad, 0)}
			if by[axis] > 0 && r.inward {
				d[axis][0], d[axis][1] = d[axis][0]+r.inner, d[axis][1]+r.inner
			}
		}
		rooms[g] = d
	}
	r.layOrder(func(_ int, p orderPair) int { return gaps[[2]*routeBox{p.a, p.b}] }, func(g *routeBox) [2][2]int { return rooms[g] })
}

// onward pushes everything in x that is too near what is before it further on, and
// backward what is too near what is after it back.
func (s *axisSolver) onward(x []int) []int {
	for again := true; again; {
		again = false
		for _, v := range s.order {
			for _, k := range s.out(v) {
				if c := s.cons[k]; x[c.b] < x[v]+c.d {
					x[c.b], again = x[v]+c.d, true
				}
			}
		}
	}
	return x
}

func (s *axisSolver) backward(x []int) []int {
	for again := true; again; {
		again = false
		for i := len(s.order) - 1; i >= 0; i-- {
			v := s.order[i]
			for _, k := range s.out(v) {
				if c := s.cons[k]; x[v] > x[c.b]-c.d {
					x[v], again = x[c.b]-c.d, true
				}
			}
		}
	}
	return x
}

// farOff is past everything on an axis.
const farOff = 1 << 28

// standBoxes puts every line of boxes at the place it wants, or as near it as the
// distances allow, with what pushes it and what it pushes sharing the way.
func (s *axisSolver) standBoxes() {
	s.prepare()
	a, b := make([]int, len(s.at)), make([]int, len(s.at))
	for v := range a {
		a[v], b[v] = -farOff, farOff
	}
	for v, at := range s.want {
		a[v], b[v] = at, at
	}
	s.onward(a)
	s.backward(b)
	for v := range s.want {
		// The mean of two answers is an answer, whole numbers and all.
		s.at[v] = (a[v] + b[v]) >> 1
	}
}

// stand is solve for a page in an order: the boxes by standBoxes, then the borders of the
// groups as near what is in them as they go, and the lines in the middle of the room that
// leaves.
func (s *axisSolver) stand(near map[int]int) {
	if len(s.at) == 0 {
		return
	}
	s.standBoxes()
	held := make([]bool, len(s.at))
	for v := range s.want {
		held[v] = true
	}
	start := func(free int) []int {
		x := make([]int, len(s.at))
		for v := range x {
			if x[v] = free; held[v] {
				x[v] = s.at[v]
			}
		}
		return x
	}
	x := s.backward(start(farOff))
	for _, h := range s.hug {
		s.at[h[0]], held[h[0]] = x[h[0]], true
	}
	x = s.onward(start(-farOff))
	for _, h := range s.hug {
		s.at[h[1]], held[h[1]] = x[h[1]], true
	}
	first := farOff
	for _, v := range s.backward(start(farOff)) {
		first = min(first, v)
	}
	s.finish(s.onward(start(first)), near)
}

// centrePorts wishes the ends of the lines on each side of a box a step apart about the
// middle of it, in the order they have. A line that is straight goes by the box it leaves.
func (r *router) centrePorts(s *axisSolver, axis int, legs [][]axisPos) {
	type side struct {
		it   *routeBox
		side routeSide
	}
	type end struct {
		leg axisPos
		at  int
	}
	ends := map[side][]end{}
	var order []side
	for i, l := range r.lines {
		last := len(l.pts) - 1
		if last < 1 {
			continue
		}
		for e, it := range [2]*routeBox{l.from, l.to} {
			k := e * (last - 1)
			if l.leg(k) == axis || it.group || (e == 1 && last == 1) {
				continue
			}
			at := side{it, it.sideOf(l.pts[e*last], axis)}
			if ends[at] == nil {
				order = append(order, at)
			}
			ends[at] = append(ends[at], end{legs[i][k], coord(l.pts[e*last], axis)})
		}
	}
	for range 2 { // the first that moves may have been in the way of the next
		for _, at := range order {
			all, pitch := ends[at], r.sep.step
			if at.it.sizeOn(1-axis) < r.sep.step && len(ends[side{at.it, at.side ^ 1}])%2 != len(all)%2 {
				pitch *= 2 // the ends on the two sides of a bar stand between each other
			}
			sort.SliceStable(all, func(i, j int) bool { return all[i].at < all[j].at })
			for i, x := range all {
				s.wish = append(s.wish, axisWish{x.leg.v, at.it.lo[axis].plus(at.it.mid[axis] + (2*i-len(all)+1)*pitch/2)})
			}
		}
	}
}

// awayCost is the price of leaving a box on the side that faces away from the box at the
// other end, and slotCost of a port per unit, in quarters, it is off the place the line
// has among those that leave the box its way.
const (
	awayCost = 320
	slotCost = 2
)

// portsToward is ports, those of the box at one end of l, with what they cost a line that
// follows the flow: it leaves by the side that faces the other box or one beside it, and
// the lines of a fan in the order of the boxes they go to, so that they need not cross.
func (r *router) portsToward(l *routeLine, end int, ports []routePort) []routePort {
	it, other := l.from, l.to
	if end == 1 {
		it, other = other, it
	}
	if it == other || it.within(other) || other.within(it) {
		return ports
	}
	axis := it.parent.flow
	facing, ok := it.towards(other)
	if !ok {
		return ports
	}
	slot := r.slotOf(l, end, axis, facing)
	out := append([]routePort(nil), ports...)
	for i := range out {
		switch p := &out[i]; p.side {
		case facing:
			p.price += abs(coord(p.at, 1-axis)-slot) * slotCost / 4
		case facing ^ 1:
			p.price += prices().away
		}
	}
	return out
}

// towards is the side of it that faces other along the flow of its group, if it lies that way.
func (it *routeBox) towards(other *routeBox) (routeSide, bool) {
	axis := it.parent.flow
	a, b := extent(it.rect, axis), extent(other.rect, axis)
	switch {
	case b.hi <= a.lo:
		return routeSide(2 * axis), true
	case b.lo >= a.hi:
		return routeSide(2*axis + 1), true
	}
	return 0, false
}

// awayPrice is the price of the ends of l that leave a box by the side that faces away from
// the other, in a page in an order.
func (r *router) awayPrice(l *routeLine) (c int) {
	if r.page.order == nil || l.from == l.to || l.from.within(l.to) || l.to.within(l.from) || len(l.pts) < 2 {
		return 0
	}
	n := len(l.pts) - 1
	for end, it := range [2]*routeBox{l.from, l.to} {
		p, q := l.pts[end*n], l.pts[[2]int{1, n - 1}[end]]
		facing, ok := it.towards([2]*routeBox{l.to, l.from}[end])
		if axis := int(facing) / 2; ok && coord(p, 1-axis) == coord(q, 1-axis) && (coord(q, axis) > coord(p, axis)) != (facing&1 == 1) {
			c += prices().away
		}
	}
	return c
}

// slotOf is where on the side of a box that faces the other end l would leave it: the lines
// that leave it that way, in the order of the boxes they go to, a step apart about its middle.
func (r *router) slotOf(l *routeLine, end, axis int, facing routeSide) int {
	it := [2]*routeBox{l.from, l.to}[end]
	middle := func(b *routeBox) int {
		e := extent(b.rect, 1-axis)
		return (e.lo + e.hi) / 2
	}
	mine := middle([2]*routeBox{l.to, l.from}[end])
	before, all := 0, 0
	for _, o := range r.linesAt[it] {
		for e, b := range [2]*routeBox{o.from, o.to} {
			other := [2]*routeBox{o.to, o.from}[e]
			if b != it || other == it {
				continue
			}
			a, c := extent(it.rect, axis), extent(other.rect, axis)
			if (facing&1 == 1 && c.lo < a.hi) || (facing&1 == 0 && c.hi > a.lo) {
				continue
			}
			all++
			if m := middle(other); m < mine || (m == mine && o.n < l.n) {
				before++
			}
		}
	}
	return middle(it) + (2*before-all+1)*r.sep.step/2
}

// offHeadings is room, where the label of l may be on a plumb leg at x, without the rows the
// headings of the groups round it stand in, unless that leaves nothing: a label beside a
// heading makes the group as wide as both.
func (r *router) offHeadings(l *routeLine, x, half int, room []routeSpan) []routeSpan {
	out := room
	for _, g := range r.items {
		if g.group && g.rect.X < x && x < g.rect.Right() {
			out = without(out, g.title.Y-r.sep.labelTitle-half, g.title.Bottom()+r.sep.labelTitle+half)
		}
	}
	if len(out) == 0 {
		return room
	}
	return out
}

// fanLeast is the fewest lines that leave a box one way for them to be drawn as a fan.
const fanLeast = 5

// fans draws the lines of every box that has many to boxes on one side of it, or from
// them, all at once. One at a time, each takes the best way for itself, and the last ones
// go round. The farthest boxes to each hand are joined from the side of the box, with one
// bend. The others take the places on the side that faces them in the order of the boxes,
// the farthest on the nearest track, so that no line of the fan crosses another.
func (r *router) fans() {
	for _, it := range r.page.order.leaves {
		if it.bare || len(r.linesAt[it]) < fanLeast {
			continue
		}
		axis := it.parent.flow
		for facing := routeSide(2 * axis); facing <= routeSide(2*axis+1); facing++ {
			r.fan(it, axis, facing)
		}
	}
}

// fanArm is one line of a fan: the box at its other end, where along the fan that is, and
// its way before.
type fanArm struct {
	l     *routeLine
	end   int // the end at the hub
	other *routeBox
	at    int
	was   routeLine
}

// fan is fans for the lines of it towards facing.
func (r *router) fan(it *routeBox, axis int, facing routeSide) {
	way := 2*int(facing&1) - 1
	edge := func(b *routeBox, side routeSide) int {
		if side&1 == 0 {
			return extent(b.rect, int(side)/2).lo
		}
		return extent(b.rect, int(side)/2).hi
	}
	var arms []fanArm
	joined := map[*routeBox]bool{}
	for _, l := range r.linesAt[it] {
		end, other := 0, l.to
		if l.to == it {
			end, other = 1, l.from
		}
		if other == it || it.within(other) || (edge(other, facing^1)-edge(it, facing))*way < 2*r.sep.box {
			continue
		}
		if l.fanned || joined[other] {
			return // part of the fan at its other end, or of a bundle that runs side by side
		}
		joined[other] = true
		e := extent(other.rect, 1-axis)
		arms = append(arms, fanArm{l, end, other, (e.lo + e.hi) / 2, *l})
	}
	if len(arms) < fanLeast {
		return
	}
	for _, a := range arms {
		r.withdraw(a.l)
		a.l.pts, a.l.seg, a.l.straight = nil, -1, false
	}
	sort.SliceStable(arms, func(i, j int) bool { return arms[i].at < arms[j].at })
	// The places on a side of b that are free, in order.
	free := func(b *routeBox, side routeSide) (out []int) {
		for _, p := range r.ports[b] {
			if _, ok := r.grid.stubCost(p, false); ok && p.side == side {
				out = append(out, coord(p.at, 1-int(side)/2))
			}
		}
		sort.Ints(out)
		return out
	}
	point := func(flow, across int) render.Point {
		return withCoord(withCoord(render.Point{}, axis, flow), 1-axis, across)
	}
	draw := func(a fanArm, pts []render.Point) bool {
		l := a.l
		if a.end == 1 {
			slices.Reverse(pts)
		}
		if !r.clearRoute(l, pts, true) {
			return false
		}
		l.pts = pts
		if l.w > 0 {
			// Beside the other end the lines are far apart.
			leg := (1 - a.end) * (len(pts) - 2)
			if at, ok := nearest(r.labelRoom(l, leg), (coord(pts[leg], axis)+coord(pts[leg+1], axis))/2); ok {
				l.seg, l.label = leg, withCoord(pts[leg], axis, at)
			} else if r.setLabel(l); l.seg < 0 {
				l.pts = nil
				return false
			}
		}
		l.fanned = true
		r.commit(l)
		return true
	}
	target := func(a fanArm) (to int, ok bool) {
		for _, p := range free(a.other, facing^1) {
			if !ok || abs(p-a.at) < abs(to-a.at) {
				to, ok = p, true
			}
		}
		return to, ok
	}
	rest := arms
	for hand := range 2 {
		side, out := routeSide(2*(1-axis)+hand), 2*hand-1
		places := free(it, side)
		if way < 0 {
			slices.Reverse(places) // the farthest from where they go
		}
		for _, from := range places {
			if len(rest) == 0 {
				break
			}
			k := hand * (len(rest) - 1)
			a := rest[k]
			to, ok := target(a)
			if !ok || (to-edge(it, side))*out < r.sep.box || !draw(a, []render.Point{point(from, edge(it, side)), point(from, to), point(edge(a.other, facing^1), to)}) {
				break
			}
			rest = slices.Delete(slices.Clone(rest), k, k+1)
		}
	}
	// The window of places in which the most boxes stand right before their own, and of
	// those the one nearest the middle.
	places := free(it, facing)
	first, best := -1, 0
	for s := 0; s+len(rest) <= len(places); s++ {
		score := -abs(2*s + len(rest) - len(places))
		for i, a := range rest {
			if slices.Contains(free(a.other, facing^1), places[s+i]) {
				score += len(places)
			}
		}
		if first < 0 || score > best {
			first, best = s, score
		}
	}
	if first >= 0 {
		turn := floorTo(edge(it, facing)+r.sep.box-r.trackAt(axis)+r.sep.step-1, r.sep.step) + r.trackAt(axis)
		if way < 0 {
			turn = floorTo(edge(it, facing)-r.sep.box-r.trackAt(axis), r.sep.step) + r.trackAt(axis)
		}
		var bent [2][]int // the arms to each hand, the farthest first
		for i, a := range rest {
			from, end := places[first+i], edge(a.other, facing^1)
			if slices.Contains(free(a.other, facing^1), from) && draw(a, []render.Point{point(edge(it, facing), from), point(end, from)}) {
				continue
			}
			if a.at < from {
				bent[0] = append(bent[0], i)
			} else {
				bent[1] = slices.Insert(bent[1], 0, i)
			}
		}
		for _, hand := range bent {
			for track, i := range hand {
				a, from := rest[i], places[first+i]
				to, ok := target(a)
				end, at := edge(a.other, facing^1), turn+way*track*r.sep.step
				if ok && (end-at)*way >= r.sep.box {
					draw(a, []render.Point{point(edge(it, facing), from), point(at, from), point(at, to), point(end, to)})
				}
			}
		}
	}
	for _, a := range arms {
		if len(a.l.pts) == 0 && len(a.was.pts) > 0 && r.clearRoute(a.l, a.was.pts, true) {
			*a.l = a.was
			if r.setLabel(a.l); a.l.w > 0 && a.l.seg < 0 {
				a.l.pts, a.l.straight = nil, false
				continue
			}
			r.commit(a.l)
		}
	}
}

// trackAt is where the first track across axis is.
func (r *router) trackAt(axis int) int {
	if axis == 0 {
		return r.grid.x0
	}
	return r.grid.y0
}

// nearLabels are the parts of the labels beside the ends of l for the solver of axis: each
// past the marker, on the side of the line that has the more room.
func (r *router) nearLabels(l *routeLine, axis int, legs []axisPos, ends [2]axisPos) (out []routePart) {
	for end, size := range l.near {
		if size == [2]int{} || len(l.pts) < 2 {
			continue
		}
		box := l.nearBox(end, l.nearSide[end], r.sep)
		part := routePart{kind: partLabel, line: l, near: true, p: extent(box, 1-axis).lo, q: extent(box, 1-axis).hi}
		e := extent(box, axis)
		at, k := ends[end], end*(len(l.pts)-2)
		if l.leg(k) != axis {
			at = legs[k]
		}
		from := coord(l.pts[end*(len(l.pts)-1)], axis)
		part.lo, part.hi = at.plus(e.lo-from), at.plus(e.hi-from)
		out = append(out, part)
	}
	return out
}

// nearBox is the room of the label beside an end of l, on one side of the line (-1 or 1).
func (l *routeLine) nearBox(end, side int, sep routeSep) render.Rect {
	p, q := l.pts[end*(len(l.pts)-1)], l.pts[[2]int{1, len(l.pts) - 2}[end]]
	k := end * (len(l.pts) - 2)
	axis := l.leg(k)
	way := 1
	if coord(q, axis) < coord(p, axis) {
		way = -1
	}
	gap := sep.title / 2
	u, v := withOrder(coord(p, axis)+way*(l.reach[end]+gap), coord(p, axis)+way*(l.reach[end]+gap+l.near[end][axis]))
	c := coord(p, 1-axis)
	x, y := withOrder(c+side*gap, c+side*(gap+l.near[end][1-axis]))
	if axis == 0 {
		return render.Rect{X: u, Y: x, W: v - u, H: y - x}
	}
	return render.Rect{X: x, Y: u, W: y - x, H: v - u}
}

// sideLabels picks the side of its line for the label at every end: the one where it
// meets the fewest lines, boxes and labels.
func (r *router) sideLabels() {
	var placed []render.Rect
	for _, l := range r.lines {
		for end, size := range l.near {
			if size == [2]int{} || len(l.pts) < 2 {
				continue
			}
			best := -1
			for _, side := range [2]int{1, -1} {
				box, n := l.nearBox(end, side, r.sep), 0
				for _, it := range r.items {
					if b := it.rect; !it.group && meets(box, b) || it.group && meets(box, it.title) {
						n++
					}
				}
				for _, o := range r.lines {
					for i := 0; i+1 < len(o.pts); i++ {
						if meets(legRect(o.pts[i], o.pts[i+1]), box) {
							n++
						}
					}
					if o.seg >= 0 && meets(box, o.box()) {
						n++
					}
				}
				for _, b := range placed {
					if meets(box, b) {
						n++
					}
				}
				if best < 0 || n < best {
					best, l.nearSide[end] = n, side
				}
			}
			placed = append(placed, l.nearBox(end, l.nearSide[end], r.sep))
		}
	}
}

// stepsAside reports whether l moves over by less than least and goes on the way it went.
func (l *routeLine) stepsAside(least int) bool {
	for k := 1; k+2 < len(l.pts); k++ {
		along := l.leg(k - 1)
		p, a, b, q := coord(l.pts[k-1], along), coord(l.pts[k], along), coord(l.pts[k+1], along), coord(l.pts[k+2], along)
		if (a-p)*(q-b) > 0 && abs(l.pts[k].X-l.pts[k+1].X)+abs(l.pts[k].Y-l.pts[k+1].Y) < least {
			return true
		}
	}
	return false
}
