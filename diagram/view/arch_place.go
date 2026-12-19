package view

import (
	"sort"

	"github.com/ricochet2200/glimmer/diagram"
)

// An architecture diagram says where its services stand only by the sides its
// edges use: the neighbour on the right side of a service stands to the right of
// it. Mermaid turns that into cells ([diagram.ArchSpatial]) and hands them to a
// force layout as hints; here they are columns and rows, worked out by a pure
// function (archPlace), the same for the same diagram. It reads the edges and not
// those cells, which keep one edge for each pair of sides of a node and can name one
// cell twice; where they are free of that, it has every node as they have it.
//
// Every service and junction has a column and a row, shared by the whole page,
// so services in two groups line up too. What is known about them is facts
// about two of them, each worth something (archPlacer.facts):
//
//   - an `align` statement: its members share a row, in their order from left to
//     right, or a column, from top to bottom;
//   - a side: the other end of the edge stands on that side;
//   - a straight line: the ends of an edge between opposite sides share the row or
//     the column. Of several lines on one side of a service only the middle one
//     can be straight;
//   - a fan: the services at the far ends of those lines stand in one row or
//     column, in the order of the text.
//
// They are taken in that order, and within a kind in the order of the text; a fact
// that contradicts what is already known is left out. One rule stands above
// them all: **two siblings never overlap**, a sibling being a service, a
// junction or a group and what is in it. So no cell holds two nodes, no group
// holds a node that is not its member and no two groups cross. Where the facts let
// two siblings overlap, one is put left of, right of, above or below the other,
// whichever costs least: first the facts that must go, the least worth first, then
// the length and the bends of the edges.
//
// Siblings that nothing relates, not even by way of others, form sets, and the
// sets stand side by side in the order of the text, in rows of at most archSetCols
// columns (archPack).

// archSetCols is how many columns a row of unconnected sets may take, unless one
// set alone is wider.
const archSetCols = 6

// What a fact is worth when two siblings cannot both keep theirs.
const (
	archAlignWorth    = 100
	archSideWorth     = 30
	archStraightWorth = 4
	archFanWorth      = 1
	archNearWorth     = 1
)

// archBox is a node, a group, or a set of siblings that belong together; a set
// keeps its members apart from the other sets as a group does, and is not drawn.
type archBox struct {
	id     string
	parent *archBox
	kids   []*archBox
	depth  int
	// lo and hi are the variables of its first and last column, and of its first and
	// last row on the other axis; equal for a node.
	lo, hi int
	first  int // the place in the text of the first node in it
	leaves []int
	sets   bool // its members are sets nothing relates
}

// archRule says that on axis (0 for columns, 1 for rows) variable b is at least d
// past a. fact is the fact it is of, or -1 for one that always holds.
type archRule struct{ axis, a, b, d, fact int }

// archPlan is where everything stands.
type archPlan struct {
	// cell is the column and the row of each node, and of each group with
	// nothing in it, by id.
	cell map[string][2]int
	// n is the number of columns and of rows. Each holds something.
	n [2]int
}

type archPlacer struct {
	g     *diagram.GraphData
	root  *archBox
	boxes []*archBox // every box, a parent before its members
	byID  map[string]*archBox
	leaf  []*archBox // by variable: the nodes come first
	vars  int
	rules []archRule
	out   [2][][]int // the rules that start at a variable, by axis
	worth []int      // of each fact
	on    []bool     // the facts taken
	links []archLink
	at    [2][]int
	dist  []int // scratch of path and solve
	via   []int
	queue []int
	in    []bool
}

// archLink is an edge between two nodes, by variable; from and to are the boxes
// its sides are of, a group's for an end written `{group}`.
type archLink struct {
	a, b     int
	sa, sb   routeSide
	from, to *archBox
}

var archSide = map[diagram.Side]routeSide{diagram.SideLeft: sideLeft, diagram.SideRight: sideRight, diagram.SideTop: sideTop, diagram.SideBottom: sideBottom}

// sideAxis is the axis a side looks along and the way it looks: -1 or 1.
func sideAxis(s routeSide) (axis, way int) { return int(s) / 2, 2*(int(s)%2) - 1 }

// archPlace puts the nodes of an architecture diagram in columns and rows.
//
// **Requires:** g is non-nil.
// **Ensures:** every node, and every group with nothing in it, has a cell of its
// own; no node stands between the first and last columns and rows of a group it
// is not in, and two groups neither of which holds the other do not overlap;
// every column and row from 0 to the last holds something; the same g gives the
// same answer. An edge to a node g does not hold changes nothing.
func archPlace(g *diagram.GraphData) archPlan {
	p := &archPlacer{g: g, byID: map[string]*archBox{}}
	p.tree()
	p.readLinks()
	p.split()
	p.variables()
	p.facts()
	// The deepest groups first: a group's members are apart before the group and
	// its neighbours are.
	order := append([]*archBox(nil), p.boxes...)
	sort.SliceStable(order, func(i, j int) bool { return order[i].depth > order[j].depth })
	for _, b := range order {
		if b.sets {
			p.solve()
			p.pack(b)
		} else {
			p.part(b)
		}
	}
	// Sets that were spread out may have made their group meet its neighbours.
	for again := true; again; {
		again = false
		for _, b := range order {
			again = p.part(b) || again
		}
	}
	p.settle()
	return p.plan()
}

// tree reads the groups and nodes into boxes, the nodes first among the variables.
func (p *archPlacer) tree() {
	p.root = &archBox{first: len(p.g.Nodes)}
	groups := parentFirst(p.g.Groups)
	for _, gr := range groups {
		p.byID[gr.ID] = &archBox{id: gr.ID, first: len(p.g.Nodes)}
	}
	holder := func(id string) *archBox {
		if b := p.byID[id]; b != nil && id != "" {
			return b
		}
		return p.root
	}
	hang := func(b, under *archBox) {
		b.parent = under
		under.kids = append(under.kids, b)
	}
	nodes := map[string]*archBox{}
	for i, n := range p.g.Nodes {
		b := &archBox{id: n.ID, first: i, lo: len(p.leaf), hi: len(p.leaf), leaves: []int{len(p.leaf)}}
		p.leaf = append(p.leaf, b)
		hang(b, holder(n.Group))
		nodes[n.ID] = b
	}
	for _, gr := range groups {
		hang(p.byID[gr.ID], holder(gr.Parent))
	}
	// A group with nothing in it stands in a cell as a node does.
	for i := len(groups) - 1; i >= 0; i-- {
		if b := p.byID[groups[i].ID]; len(b.kids) == 0 {
			b.lo, b.hi, b.leaves = len(p.leaf), len(p.leaf), []int{len(p.leaf)}
			b.first += i
			p.leaf = append(p.leaf, b)
		}
	}
	for id, b := range nodes {
		p.byID[id] = b
	}
	var gather func(b *archBox)
	gather = func(b *archBox) {
		for _, k := range b.kids {
			gather(k)
			b.first = min(b.first, k.first)
			b.leaves = append(b.leaves, k.leaves...)
		}
		sort.SliceStable(b.kids, func(i, j int) bool { return b.kids[i].first < b.kids[j].first })
	}
	gather(p.root)
}

// holds reports whether variable v is of a node in b.
func (b *archBox) holds(v int) bool {
	for _, l := range b.leaves {
		if l == v {
			return true
		}
	}
	return false
}

// readLinks reads the edges that join two different nodes.
func (p *archPlacer) readLinks() {
	for _, e := range p.g.Edges {
		from, to := p.byID[e.From], p.byID[e.To]
		sa, ok := archSide[e.FromSide]
		sb, ok2 := archSide[e.ToSide]
		if from == nil || to == nil || from == to || !ok || !ok2 || len(from.kids)+len(to.kids) > 0 {
			continue
		}
		l := archLink{a: from.lo, b: to.lo, sa: sa, sb: sb, from: from, to: to}
		if e.FromGroup && from.parent != p.root && !from.parent.holds(to.lo) {
			l.from = from.parent
		}
		if e.ToGroup && to.parent != p.root && !to.parent.holds(from.lo) {
			l.to = to.parent
		}
		p.links = append(p.links, l)
	}
}

// split puts the members of every group that has some that nothing relates into
// sets. Two members are related when a chain of edges, alignments and groups
// other than the ones they are in joins them.
func (p *archPlacer) split() {
	var visit func(b *archBox, depth int)
	visit = func(b *archBox, depth int) {
		b.depth = depth
		if len(b.kids) > 1 {
			p.splitOne(b)
		}
		p.boxes = append(p.boxes, b)
		for _, k := range b.kids {
			visit(k, depth+1)
		}
	}
	// The relations are read from the groups as they are written.
	visit(p.root, 0)
}

func (p *archPlacer) splitOne(b *archBox) {
	of := make([]int, len(p.leaf))
	for i := range of {
		of[i] = i
	}
	var find func(i int) int
	find = func(i int) int {
		if of[i] != i {
			of[i] = find(of[i])
		}
		return of[i]
	}
	join := func(i, j int) { of[find(i)] = find(j) }
	for _, l := range p.links {
		join(l.a, l.b)
	}
	for _, a := range p.g.Aligns {
		for i := 1; i < len(a.Members); i++ {
			if x, y := p.byID[a.Members[i-1]], p.byID[a.Members[i]]; x != nil && y != nil {
				join(x.leaves[0], y.leaves[0])
			}
		}
	}
	above := map[*archBox]bool{}
	for q := b; q != nil; q = q.parent {
		above[q] = true
	}
	var glue func(k *archBox)
	glue = func(k *archBox) {
		if !above[k] {
			for _, v := range k.leaves {
				join(v, k.leaves[0])
			}
			return
		}
		for _, m := range k.kids {
			glue(m)
		}
	}
	glue(p.root)
	var sets []*archBox
	bySet := map[int]*archBox{}
	for _, k := range b.kids {
		at := find(k.leaves[0])
		s := bySet[at]
		if s == nil {
			s = &archBox{first: k.first}
			bySet[at], sets = s, append(sets, s)
		}
		s.kids, s.leaves = append(s.kids, k), append(s.leaves, k.leaves...)
	}
	if len(sets) < 2 {
		return
	}
	b.sets = true
	for i, s := range sets {
		if len(s.kids) == 1 {
			sets[i] = s.kids[0]
			continue
		}
		s.parent = b
		for _, k := range s.kids {
			k.parent = s
		}
	}
	b.kids = sets
}

// variables gives every box with members its own and holds the members in it.
func (p *archPlacer) variables() {
	p.vars = len(p.leaf)
	for _, b := range p.boxes {
		if len(b.kids) > 0 {
			b.lo, b.hi = p.vars, p.vars+1
			p.vars += 2
		}
	}
	p.out = [2][][]int{make([][]int, p.vars), make([][]int, p.vars)}
	p.at = [2][]int{make([]int, p.vars), make([]int, p.vars)}
	p.dist, p.via, p.in = make([]int, p.vars), make([]int, p.vars), make([]bool, p.vars)
	for _, b := range p.boxes {
		for _, k := range b.kids {
			for axis := range 2 {
				p.rule(archRule{axis, b.lo, k.lo, 0, -1})
				p.rule(archRule{axis, k.hi, b.hi, 0, -1})
			}
		}
	}
}

func (p *archPlacer) rule(r archRule) {
	p.out[r.axis][r.a] = append(p.out[r.axis][r.a], len(p.rules))
	p.rules = append(p.rules, r)
}

// path is the longest way from variable a to b over the rules in force, and the
// rules on it. ok is false when there is none.
func (p *archPlacer) path(axis, a, b int, on []bool) (long int, way []int, ok bool) {
	const none = -1 << 30
	for i := range p.dist {
		p.dist[i], p.via[i] = none, -1
	}
	p.dist[a] = 0
	p.queue = append(p.queue[:0], a)
	for head := 0; head < len(p.queue); head++ {
		v := p.queue[head]
		p.in[v] = false
		for _, k := range p.out[axis][v] {
			r := &p.rules[k]
			if r.fact >= 0 && !on[r.fact] || p.dist[r.b] >= p.dist[v]+r.d {
				continue
			}
			p.dist[r.b], p.via[r.b] = p.dist[v]+r.d, k
			if !p.in[r.b] {
				p.in[r.b] = true
				p.queue = append(p.queue, r.b)
			}
		}
	}
	if p.dist[b] == none {
		return 0, nil, false
	}
	for v := b; v != a; v = p.rules[p.via[v]].a {
		way = append(way, p.via[v])
	}
	return p.dist[b], way, true
}

// solve puts every variable as near the first column and row as the rules allow.
func (p *archPlacer) solve() { p.solveWith(p.on, &p.at) }

func (p *archPlacer) solveWith(on []bool, at *[2][]int) {
	for axis := range 2 {
		x := at[axis]
		p.queue = p.queue[:0]
		for v := range x {
			x[v], p.in[v] = 0, true
			p.queue = append(p.queue, v)
		}
		for head := 0; head < len(p.queue); head++ {
			v := p.queue[head]
			p.in[v] = false
			for _, k := range p.out[axis][v] {
				r := &p.rules[k]
				if r.fact >= 0 && !on[r.fact] || x[r.b] >= x[v]+r.d {
					continue
				}
				x[r.b] = x[v] + r.d
				if !p.in[r.b] {
					p.in[r.b] = true
					p.queue = append(p.queue, r.b)
				}
			}
		}
	}
}

// fits reports whether r agrees with the rules in force.
func (p *archPlacer) fits(r archRule, on []bool) bool {
	long, _, ok := p.path(r.axis, r.b, r.a, on)
	return !ok || long+r.d <= 0
}

// take adds a fact if it agrees with those already taken, and reports whether.
func (p *archPlacer) take(worth int, rules ...archRule) bool {
	f := len(p.worth)
	p.worth, p.on = append(p.worth, worth), append(p.on, true)
	first := len(p.rules)
	for _, r := range rules {
		if !p.fits(r, p.on) {
			p.on[f] = false
			for k := len(p.rules) - 1; k >= first; k-- {
				o := p.out[p.rules[k].axis]
				o[p.rules[k].a] = o[p.rules[k].a][:len(o[p.rules[k].a])-1]
			}
			p.rules, p.worth, p.on = p.rules[:first], p.worth[:f], p.on[:f]
			return false
		}
		r.fact = f
		p.rule(r)
	}
	return true
}

// same holds two variables level on axis.
func same(axis, a, b int) [2]archRule {
	return [2]archRule{{axis, a, b, 0, -1}, {axis, b, a, 0, -1}}
}

// beyond says that b stands past side s of a.
func beyond(a *archBox, s routeSide, b *archBox) archRule {
	axis, way := sideAxis(s)
	if way > 0 {
		return archRule{axis, a.hi, b.lo, 1, -1}
	}
	return archRule{axis, b.hi, a.lo, 1, -1}
}

// facts takes what the document says, the statements worth most first.
func (p *archPlacer) facts() {
	for _, al := range p.g.Aligns {
		axis := 0 // the members follow each other along it
		if al.Dir == diagram.ArchColumn {
			axis = 1
		}
		for i := 1; i < len(al.Members); i++ {
			a, b := p.byID[al.Members[i-1]], p.byID[al.Members[i]]
			if a == nil || b == nil || a == b || len(a.kids)+len(b.kids) > 0 {
				continue
			}
			level := same(1-axis, a.lo, b.lo)
			p.take(archAlignWorth, level[:]...)
			p.take(archAlignWorth, archRule{axis, a.lo, b.lo, 1, -1})
		}
	}
	for _, l := range p.links {
		if l.sa == l.sb {
			continue // neither end can be past the other: they stand level
		}
		p.take(archSideWorth, beyond(l.from, l.sa, l.to))
		p.take(archSideWorth, beyond(l.to, l.sb, l.from))
	}
	// The nodes at the far ends of the lines on each side of each node, or of a
	// group an end is at, each once.
	type at struct {
		v    int
		side routeSide
	}
	fans := map[at][]int{}
	var order []at
	note := func(v int, s routeSide, o int) {
		k := at{v, s}
		if fans[k] == nil {
			order = append(order, k)
		}
		for _, x := range fans[k] {
			if x == o {
				return
			}
		}
		fans[k] = append(fans[k], o)
	}
	opposite := func(l archLink) bool { return l.sa/2 == l.sb/2 && l.sa != l.sb }
	for _, l := range p.links {
		if opposite(l) {
			note(l.from.lo, l.sa, l.b)
			note(l.to.lo, l.sb, l.a)
		}
	}
	middle := func(v int, s routeSide, o int) bool {
		f := fans[at{v, s}]
		return f[(len(f)-1)/2] == o
	}
	for _, l := range p.links {
		axis, _ := sideAxis(l.sa)
		switch {
		case l.sa == l.sb:
			level := same(axis, l.a, l.b)
			p.take(archStraightWorth, level[:]...)
		case opposite(l) && middle(l.from.lo, l.sa, l.b) && middle(l.to.lo, l.sb, l.a):
			level := same(1-axis, l.a, l.b)
			p.take(archStraightWorth, level[:]...)
		}
	}
	for _, k := range order {
		axis, _ := sideAxis(k.side)
		for i, f := 1, fans[k]; i < len(f); i++ {
			level := same(axis, f[i-1], f[i])
			p.take(archFanWorth, level[:]...)
			p.take(archFanWorth, archRule{1 - axis, f[i-1], f[i], 1, -1})
		}
	}
}

// archRect is the first and last column and row of a box.
type archRect struct{ lo, hi [2]int }

func (r archRect) meets(o archRect) bool {
	return r.lo[0] <= o.hi[0] && o.lo[0] <= r.hi[0] && r.lo[1] <= o.hi[1] && o.lo[1] <= r.hi[1]
}

// span is the part of the grid b takes in at.
func (b *archBox) span(at *[2][]int) (r archRect) {
	for axis := range 2 {
		r.lo[axis], r.hi[axis] = at[axis][b.leaves[0]], at[axis][b.leaves[0]]
		for _, v := range b.leaves[1:] {
			r.lo[axis], r.hi[axis] = min(r.lo[axis], at[axis][v]), max(r.hi[axis], at[axis][v])
		}
	}
	return r
}

// part puts the members of b that overlap apart, and reports whether any did.
func (p *archPlacer) part(b *archBox) (parted bool) {
	for {
		p.solve()
		spans := make([]archRect, len(b.kids))
		for i, k := range b.kids {
			spans[i] = k.span(&p.at)
		}
		i, j := 0, 1
		for ; i < len(spans); i, j = i+1, i+2 {
			for ; j < len(spans) && !spans[i].meets(spans[j]); j++ {
			}
			if j < len(spans) {
				break
			}
		}
		if i == len(spans) {
			return parted
		}
		p.partTwo(b.kids[i], b.kids[j])
		parted = true
	}
}

// partTwo puts x and y beside each other the way that costs least.
func (p *archPlacer) partTwo(x, y *archBox) {
	var best archRule
	var bestOn []bool
	cost := 0
	at := [2][]int{make([]int, p.vars), make([]int, p.vars)}
	for _, s := range [4]routeSide{sideRight, sideBottom, sideLeft, sideTop} {
		r := beyond(x, s, y)
		on, lost := p.force(r)
		if on == nil {
			continue
		}
		p.rule(r)
		p.solveWith(on, &at)
		c := lost*8 + p.price(&at)
		o := p.out[r.axis]
		o[r.a], p.rules = o[r.a][:len(o[r.a])-1], p.rules[:len(p.rules)-1]
		if bestOn == nil || c < cost {
			best, bestOn, cost = r, on, c
		}
	}
	// With every fact gone, siblings that overlap can go either way past each
	// other, so there is always a best.
	p.rule(best)
	p.on = bestOn
}

// force finds the facts that have to go for r to hold, the least worth first, and
// returns those that stay and what the others were worth; nil when r cannot hold.
func (p *archPlacer) force(r archRule) (on []bool, lost int) {
	on = append([]bool(nil), p.on...)
	if on == nil {
		on = []bool{}
	}
	for {
		long, way, ok := p.path(r.axis, r.b, r.a, on)
		if !ok || long+r.d <= 0 {
			return on, lost
		}
		drop := -1
		for _, k := range way {
			if f := p.rules[k].fact; f >= 0 && (drop < 0 || p.worth[f] < p.worth[drop] || p.worth[f] == p.worth[drop] && f > drop) {
				drop = f
			}
		}
		if drop < 0 {
			return nil, 0
		}
		on[drop] = false
		lost += p.worth[drop]
	}
}

// price is how good a placement is for the edges: their length in cells, the bends
// and the detours they need, the sides that do not come out, and the size of it.
func (p *archPlacer) price(at *[2][]int) (c int) {
	x, y := at[0], at[1]
	type cell struct{ x, y int }
	taken := make(map[cell]bool, len(p.leaf))
	w, h := 0, 0
	for v := range p.leaf {
		taken[cell{x[v], y[v]}] = true
		w, h = max(w, x[v]), max(h, y[v])
	}
	for _, l := range p.links {
		dx, dy := abs(x[l.a]-x[l.b]), abs(y[l.a]-y[l.b])
		c += 2 * (dx + dy)
		if l.sa/2 == l.sb/2 && l.sa != l.sb {
			if axis := int(l.sa) / 2; [2]int{dy, dx}[axis] != 0 {
				c += 6
			} else {
				for s := 1; s < max(dx, dy); s++ {
					q := cell{min(x[l.a], x[l.b]), y[l.a]}
					if dx > 0 {
						q.x += s
					} else {
						q = cell{x[l.a], min(y[l.a], y[l.b]) + s}
					}
					if taken[q] {
						c += 8
					}
				}
			}
		}
		for _, end := range [2]struct {
			a, b int
			s    routeSide
		}{{l.a, l.b, l.sa}, {l.b, l.a, l.sb}} {
			axis, way := sideAxis(end.s)
			if l.sa != l.sb && (at[axis][end.b]-at[axis][end.a])*way <= 0 {
				c += 20
			}
		}
	}
	return c + w + h
}

// pack stands the sets of b side by side, in rows of at most archSetCols columns or
// as many as the widest needs, or one below the other when that leaves the edges
// to the rest of the diagram a better way.
func (p *archPlacer) pack(b *archBox) {
	rules, on := len(p.rules), p.on
	var price [2]int
	for i, stacked := range [2]bool{false, true} {
		p.on = append([]bool(nil), on...)
		p.packIn(b, stacked)
		p.solve()
		price[i] = p.price(&p.at) + 8*p.clashes()
		for k := len(p.rules) - 1; k >= rules; k-- {
			o, a := p.out[p.rules[k].axis], p.rules[k].a
			o[a] = o[a][:len(o[a])-1]
		}
		p.rules = p.rules[:rules]
	}
	p.on = on
	p.solve()
	p.packIn(b, price[1] < price[0])
}

// packIn makes the rows of pack, as even as they can be, or with stacked one for
// each set.
func (p *archPlacer) packIn(b *archBox, stacked bool) {
	wide, all := 0, 0
	w := make([]int, len(b.kids))
	for i, k := range b.kids {
		s := k.span(&p.at)
		w[i] = s.hi[0] - s.lo[0] + 1
		wide, all = max(wide, w[i]), all+w[i]
	}
	rows := func(limit int) (first []int) { // the set each row starts with
		used := limit
		for i := range w {
			if used+w[i] > limit {
				first, used = append(first, i), 0
			}
			used += w[i]
		}
		return first
	}
	limit := max(wide, min(all, archSetCols))
	if stacked {
		limit = wide
	}
	first := rows(limit)
	for limit > wide && len(rows(limit-1)) == len(first) {
		limit--
		first = rows(limit)
	}
	row := 0
	for i, k := range b.kids {
		if row+1 < len(first) && i == first[row+1] {
			row++
		}
		if i > first[row] {
			p.must(beyond(b.kids[i-1], sideRight, k))
		}
		if row > 0 {
			for _, o := range b.kids[first[row-1]:first[row]] {
				p.must(beyond(o, sideBottom, k))
			}
		}
	}
}

// must makes r hold for good.
func (p *archPlacer) must(r archRule) {
	if on, _ := p.force(r); on != nil {
		p.on = on
		p.rule(r)
	}
}

// clashes is how many pairs of siblings overlap.
func (p *archPlacer) clashes() (n int) {
	for _, b := range p.boxes {
		spans := make([]archRect, len(b.kids))
		for i, k := range b.kids {
			spans[i] = k.span(&p.at)
			for j := range i {
				if spans[i].meets(spans[j]) {
					n++
				}
			}
		}
	}
	return n
}

// settle draws the ends of every edge as near each other as the rules allow, once
// nothing overlaps: the solver puts everything as far to the left and up as it
// goes, which can be far from its neighbours. Facts that were left out come back
// the same way when there is room for them after all.
func (p *archPlacer) settle() {
	p.solve()
	price := p.price(&p.at)
	try := func(rules ...archRule) bool {
		if !p.take(archNearWorth, rules...) {
			return false
		}
		p.solve()
		// The price first: it is the cheaper of the two to know.
		if c := p.price(&p.at); c < price && p.clashes() == 0 {
			price = c
			return true
		}
		p.on[len(p.on)-1] = false
		p.solve()
		return false
	}
	for _, l := range p.links {
		if l.sa/2 == l.sb/2 && l.sa != l.sb {
			if axis := 1 - int(l.sa)/2; p.at[axis][l.a] != p.at[axis][l.b] {
				level := same(axis, l.a, l.b)
				try(level[:]...)
			}
		}
	}
	for _, l := range p.links {
		for axis := range 2 {
			a, b := l.a, l.b
			if p.at[axis][a] > p.at[axis][b] {
				a, b = b, a
			}
			for d := 0; d < p.at[axis][b]-p.at[axis][a]; d++ {
				if try(archRule{axis, b, a, -d, -1}) {
					break
				}
			}
		}
	}
	p.solve()
}

// plan numbers the columns and rows that hold something.
func (p *archPlacer) plan() archPlan {
	out := archPlan{cell: map[string][2]int{}}
	var num [2]map[int]int
	for axis := range 2 {
		used := map[int]bool{}
		var all []int
		for v := range p.leaf {
			if x := p.at[axis][v]; !used[x] {
				used[x] = true
				all = append(all, x)
			}
		}
		sort.Ints(all)
		num[axis] = map[int]int{}
		for i, x := range all {
			num[axis][x] = i
		}
		out.n[axis] = len(all)
	}
	for v, b := range p.leaf {
		out.cell[b.id] = [2]int{num[0][p.at[0][v]], num[1][p.at[1][v]]}
	}
	return out
}
