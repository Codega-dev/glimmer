package view

import (
	"sort"

	"github.com/ricochet2200/glimmer/render"
)

// routeLine is one line of a picture: the boxes it joins, what it needs, and,
// once it is routed, its way.
type routeLine struct {
	from, to *routeBox
	w, h     int           // the room its label takes, 0 without one
	head     [2]bool       // an arrowhead at its source, at its target
	reach    [2]int        // how far those reach along the line
	near     [2][2]int     // the size of the label beside each end, 0 without one
	nearSide [2]int        // the side of the line it is on
	leave    [2]routeSides // the sides it may meet its boxes on
	// beside, for an end at a group, is a box in it: the line meets the border
	// beside that box, where it would have met the box. nil leaves it any place.
	beside [2]*routeBox

	n        int // its place among the lines
	pts      []render.Point
	straight bool
	fanned   bool // drawn as one of a fan
	onTop    bool // had no way but along another line
	seg      int  // the leg its label is on, -1 for none
	label    render.Point
}

// leg is the orientation of leg i: 0 for a level one, 1 for a plumb one.
func (l *routeLine) leg(i int) int {
	if l.pts[i].Y == l.pts[i+1].Y {
		return 0
	}
	return 1
}

// endRoom is how much of the line, along axis there, is between the label and the box at
// one end.
func (l *routeLine) endRoom(end, axis int, s routeSep) int {
	d := s.endPlain
	if l.head[end] {
		d = max(s.endHead, l.reach[end]+s.title)
	}
	if n := l.near[end][axis]; n > 0 {
		d = max(d, l.reach[end]+n+s.title)
	}
	return d
}

// box is the room the label takes, where it is.
func (l *routeLine) box() render.Rect {
	return render.Rect{X: l.label.X - l.w/2, Y: l.label.Y - l.h/2, W: l.w, H: l.h}
}

// A figure stops shrinking at zoom leastZoom, and the text on its lines before
// that, at leastText of its size, so beside the boxes a label is then larger
// than at zoom 1.
const leastZoom, leastText = 0.5, 0.6

// routeInput is a diagram as the router sees it. Nothing in it says what kind of
// diagram it is.
type routeInput struct {
	sep routeSep
	// page is the top level: a group with members and no border or heading.
	page *routeBox
	// lines are the lines to route, in the order of the document. A line may join
	// any two boxes: a group, a group and a box inside it, a box and itself, and
	// several lines may join one pair.
	lines []*routeLine
	// links are the boxes that belong together in a page in an order: the ends of the
	// lines, and of those that are not drawn.
	links [][2]*routeBox
	// pinned are boxes with a place of their own, the top left corner. With any,
	// nothing moves and the lines make do with the room there is. A picture with a
	// grid has none, and of one in an order it is all or none.
	pinned map[*routeBox]render.Point
}

// router places the boxes of a diagram and routes its lines.
//
// The text fixes the order of the boxes but not the width of the gaps between
// them. So the routes are found first, where there is plenty of room, and the
// gaps are sized after them. Each round:
//
//  1. places the boxes with gaps wide enough for anything;
//  2. joins the boxes that face each other by straight lines (faceToFace);
//  3. routes the other lines round those and their labels (trackGrid), each
//     line and each label closing its track to the rest;
//  4. solves both axes for the closest layout in which every neighbour of that
//     picture keeps its order and its distance (tighten).
//
// Distances are kept by construction, so what comes out has no line on another
// and no label on a line unless a line had no way through. The boxes move in
// the last step, so a pair that faces each other in the answer may not have in
// the roomy start: the next round starts from the answer's gaps plus some room,
// and the best round is kept.
//
// **invariant:** the order of the boxes in a row and of the rows never changes,
// nor does what a grid promises (see routeGrid); only the gaps do.
// **invariant:** every choice follows the order of the input, so the same
// input gives the same picture.
type router struct {
	sep    routeSep
	page   *routeBox
	items  []*routeBox
	lines  []*routeLine
	effort routeEffort
	fixed  bool // a pinned box: nothing moves, the lines make do
	inward bool // this round leaves room for a label between a border and the members after it
	inner  int  // the room a round leaves between a group's border and its members
	grid   *trackGrid
	ports  map[*routeBox][]routePort
	first  map[int]bool // the lines, by place, that are routed before the rest
	grids  []*routeGrid // the page's and those of the groups in it, when it has one
	links  [][2]*routeBox
	// linesAt are the lines of each box of a page in an order.
	linesAt map[*routeBox][]*routeLine
}

// routeDiagram places every box of in and routes every line, leaving the answer
// in them: rect and title of a box, pts, seg and label of a line.
//
// **Requires:** every box a line joins is under in.page.
// **Ensures:** boxes in in.pinned keep their place, and then no gap is fitted to
// the lines; the same input gives the same answer. A line that could not be
// routed has no pts.
func routeDiagram(in routeInput) {
	r := &router{sep: in.sep, page: in.page, lines: in.lines, links: in.links, fixed: len(in.pinned) > 0}
	in.page.group = true
	in.page.each(func(it *routeBox) {
		if !it.bare {
			r.items = append(r.items, it)
		}
	})
	for i, l := range r.lines {
		l.n, l.seg = i, -1
	}
	if r.page.grid != nil {
		r.eachGrid(func(k *routeBox) { r.grids = append(r.grids, k.grid) })
	}
	if r.page.lattice != nil {
		r.startLattice()
	}
	if r.page.order != nil {
		r.startOrder()
	}
	r.effort = effortFor(len(r.lines))
	r.run(in.pinned)
	if r.page.lattice != nil {
		r.tryAside()
	}
}

// run does the rounds and leaves the best one in the boxes and the lines.
func (r *router) run(pinned map[*routeBox]render.Point) {
	if r.fixed && r.page.order != nil {
		r.round()
		return
	}
	if r.fixed {
		r.startingGaps(0)
		placeRows(r.page, 0, 0, r.sep, false)
		for _, it := range r.items {
			if at, ok := pinned[it]; ok {
				it.rect.X, it.rect.Y = at.X, at.Y
			}
		}
		for i := len(r.items) - 1; i >= 0; i-- {
			if it := r.items[i]; it.group {
				it.rect = it.frame(r.sep)
			}
		}
		r.round()
		return
	}
	rounds := r.effort.rounds
	if len(r.lines) == 0 {
		rounds = 1
	}
	room := min(2+len(r.lines)/4, 12) * r.sep.step
	if t := r.page.lattice; t != nil && len(r.lines) > 80 {
		// So many lines are spread over many columns and rows, and the search for a
		// way takes as long as the page is large.
		room = min(room, max(3, len(r.lines)/(len(t.at[0])+len(t.at[1])))*r.sep.step)
	}
	var best, last *routeAnswer
	try := func() {
		r.placeRoomy()
		r.round()
		if last = r.answer(); best == nil || last.cost < best.cost {
			best = last
		}
	}
	r.startingGaps(room)
	for i := range rounds {
		try()
		r.inward = i%2 == 0
		r.gapsFromAnswer(3*r.sep.step, 3*r.sep.step)
	}
	// The lines that came out wrong had what they needed taken by others: they go
	// first now, in the room of the best answer and more on both axes, on one (two
	// boxes that only just face each other no longer do when the room across them
	// grows), and in ever more room.
	both := 3 * r.sep.step
	for again := 0; again < r.effort.again && len(best.wrong) > 0; again++ {
		if r.first == nil {
			r.first = map[int]bool{}
		}
		for _, a := range [2]*routeAnswer{best, last} {
			for _, n := range a.wrong {
				r.first[n] = true
			}
		}
		best.restore(r)
		switch w, h := r.largestLabel(); again % 4 {
		case 0:
			r.gapsFromAnswer(both, both)
		case 1:
			r.gapsFromAnswer(0, max(both, h+2*r.sep.endHead+r.sep.step))
		case 2:
			r.gapsFromAnswer(max(both, w+2*r.sep.endHead+r.sep.step), 0)
		default:
			r.startingGaps((2 + again/4) * room)
		}
		try()
	}
	best.restore(r)
	keep := func(changed bool) {
		if !changed {
			return
		}
		if a := r.answer(); a.cost < best.cost {
			best = a
		} else {
			best.restore(r)
		}
	}
	for i := range r.effort.polishes {
		// The finished picture is off the grid, so each time other tracks are free.
		keep(r.polish(i * r.sep.step / r.effort.polishes))
	}
	if r.effort.bends > 0 {
		return
	}
	for pass, found := 0, true; found && pass < 3; pass++ {
		found = false // a line that gave way may have left room for another
		for _, l := range r.lines {
			if r.shortcut(l) {
				was := best
				if keep(true); best != was {
					found = true
					r.settle()
					keep(true)
				}
			}
		}
	}
}

// settle closes the room between the boxes round the routes as they are now.
func (r *router) settle() {
	if r.page.order != nil {
		r.sideLabels()
	}
	r.tighten(0)
	r.tighten(1)
	for _, l := range r.lines {
		r.centreLabel(l)
	}
}

// placeRoomy puts the boxes at the gaps of this round, so that the first port of
// a row lies on a track.
func (r *router) placeRoomy() {
	if r.page.lattice != nil || r.page.order != nil {
		return // its gaps were set by placing it
	}
	if r.page.grid == nil {
		placeRows(r.page, 0, 0, r.sep, true)
		return
	}
	r.page.alignGrid(r.sep)
	at := r.sep.step - r.sep.corner
	placeGrid(r.page, at, at, r.sep)
}

// polish routes the lines again, one at a time, through the finished
// picture, where the order they were first routed in no longer counts, and keeps
// each new route that is better. shift moves the grid's tracks. It reports whether any was.
func (r *router) polish(shift int) bool {
	if len(r.lines) == 0 {
		return false
	}
	r.buildGrid(shift)
	for _, l := range r.lines {
		r.commit(l)
	}
	better := false
	for _, l := range r.lines {
		old := *l
		clean := len(old.pts) > 0 && !old.onTop && (old.seg >= 0 || old.w == 0)
		if clean && (l.from == l.to || len(l.pts) == 2 || l.fanned) {
			continue
		}
		if clean && len(old.pts)-2 <= r.effort.bends {
			continue
		}
		if !r.straighten(l) {
			r.lay(l, true)
		}
		if len(l.pts) < 2 || l.onTop || (l.w > 0 && l.seg < 0) || (clean && r.price(l)+r.sep.step >= r.price(&old)) {
			r.withdraw(l)
			*l = old
			r.commit(l)
			continue
		}
		better = true
	}
	if better {
		r.settle()
	}
	return better
}

// straighten makes l a straight line if its boxes face each other now, when no
// other line of the pair is one yet and there is room.
func (r *router) straighten(l *routeLine) bool {
	f, ok := r.facingOf(l)
	if !ok || !l.joins(&f) {
		return false
	}
	r.withdraw(l)
	old := *l
	l.pts, l.seg = nil, -1
	if r.clearLines(&f); r.abreast(f, []*routeLine{l}, true) {
		return true
	}
	*l = old
	r.commit(l)
	return false
}

// price is the length, the bends and the crossings of l as the grid charges them.
func (r *router) price(l *routeLine) int {
	pr := prices()
	c := (len(l.pts)-2)*pr.bend + r.borderPrice(l) + r.awayPrice(l)
	for k := 0; k+1 < len(l.pts); k++ {
		c += abs(l.pts[k+1].X-l.pts[k].X) + abs(l.pts[k+1].Y-l.pts[k].Y)
		for _, o := range r.lines {
			for m := 0; o.n != l.n && m+1 < len(o.pts); m++ {
				if legsCross(l.pts[k], l.pts[k+1], o.pts[m], o.pts[m+1]) {
					c += pr.cross
				}
			}
		}
	}
	return c
}

// routeEffort is how much work the router does, less for each line the more
// there are: a page with hundreds is too dense for the last bend to be missed,
// and has to be ready as soon.
type routeEffort struct {
	rounds   int // placements tried
	reroutes int // how often a round routes every line again with the others in place
	again    int // how often to start once more while a line comes out wrong
	polishes int // how often the finished picture is gone over once more
	// bends is how many a clean route may have for the polish to leave it alone.
	bends int
	// greed is the weight, in quarters, of the distance still to go when the
	// grid is searched. At 4 a route is the cheapest there is; above, it is
	// found sooner and costs at most that much more.
	greed int
}

func effortFor(lines int) routeEffort {
	switch {
	case lines <= 16:
		return routeEffort{rounds: 5, reroutes: 2, again: 8, polishes: 4, greed: 4}
	case lines <= 40:
		return routeEffort{rounds: 3, reroutes: 2, again: 4, polishes: 4, greed: 5}
	case lines <= 80:
		return routeEffort{rounds: 2, reroutes: 1, polishes: 2, greed: 8}
	}
	return routeEffort{rounds: 1, reroutes: 1, polishes: 1, bends: 3, greed: 12}
}

// startingGaps sets every gap wide enough for the widest labels and room more.
func (r *router) startingGaps(room int) {
	if len(r.lines) == 0 {
		room = 0
	}
	w, h, pairs := 0, 0, map[[2]*routeBox]int{}
	for _, l := range r.lines {
		w, h = max(w, l.w), max(h, l.h)
		pairs[[2]*routeBox{l.from, l.to}]++
		if l.from != l.to {
			pairs[[2]*routeBox{l.to, l.from}]++
		}
	}
	gx, gy := r.sep.gx, r.sep.gy
	if r.inner = 0; room > 0 {
		r.inner = max(min(room, 3*r.sep.step), w/2, h+2*r.sep.endHead)
	}
	if w > 0 {
		gx = max(gx, w+r.sep.labelLabel+2*r.sep.endHead) + room
		gy = max(gy, 2*(h+r.sep.labelLabel)+2*r.sep.endHead) + room
	}
	if r.page.lattice != nil {
		r.placeLattice(gx, gy, min(room, 3*r.sep.step))
		return
	}
	if r.page.order != nil {
		if w == 0 {
			gx, gy = gx+room, gy+room // the gaps of a layout hold a line or two
		}
		r.layOrder(func(axis int, p orderPair) int { return max(p.gap, [2]int{gx, gy}[axis]) },
			func(g *routeBox) [2][2]int {
				beside := max(r.inner, g.extra[0][0])
				return [2][2]int{{beside, beside}, {r.inner, r.inner}}
			})
		return
	}
	if r.page.grid != nil {
		r.startingGridGaps(gx, gy, w, h, pairs)
		return
	}
	// Neighbours in a row that several lines join may need their labels one
	// after the other.
	ranks := func(row *routeRow, j int) int {
		if j == 0 {
			return 0
		}
		return min(max(pairs[[2]*routeBox{row.items[j-1], row.items[j]}]-1, 0), 2) * (w + r.sep.labelLabel)
	}
	for _, it := range append([]*routeBox{r.page}, r.items...) {
		for j := range it.cols {
			it.cols[j] = gx
		}
		for i, row := range it.rows {
			if row.gap = gy; i == 0 {
				row.gap = 0
				if it != r.page && !r.fixed {
					row.gap = min(room, 3*r.sep.step)
					it.inset, it.side, it.spare = r.inset(w), r.inset(w), r.inner
				}
			}
			for j := range row.items {
				if row.lined {
					it.cols[j] = max(it.cols[j], gx+ranks(row, j))
				} else if j > 0 {
					row.cols[j] = gx + ranks(row, j)
				}
			}
		}
	}
}

// inset is the room a round leaves before the members of a group: none, for
// the boxes of nested groups to line up as they will in the end. But a label
// as wide as w that would reach past a box's side to the border needs some, so
// then every other round has it.
func (r *router) inset(w int) int {
	for _, it := range r.items {
		if !r.inward {
			break
		}
		if !it.group && w > it.w-2*r.sep.step {
			return r.inner
		}
	}
	return 0
}

// largestLabel is the width of the widest label and the height of the tallest.
func (r *router) largestLabel() (w, h int) {
	for _, l := range r.lines {
		// With the labels beside its ends, which go before and after it.
		w, h = max(w, l.w+l.near[0][0]+l.near[1][0]), max(h, l.h+l.near[0][1]+l.near[1][1])
	}
	return w, h
}

// gapsFromAnswer sets every gap to what the last round left plus some room to
// route again, across between boxes side by side and down between rows.
func (r *router) gapsFromAnswer(across, down int) {
	wide, _ := r.largestLabel()
	if r.page.lattice != nil {
		r.openLattice(across, down)
		return
	}
	if r.page.order != nil {
		r.openOrder(across, down)
		return
	}
	if r.page.grid != nil {
		for _, g := range r.grids {
			for j := range g.gapX {
				g.gapX[j] += across
			}
			for i := range g.gapY {
				if i > 0 || g.gapY[0] > 0 {
					g.gapY[i] += down
				}
			}
		}
		return
	}
	for _, it := range append([]*routeBox{r.page}, r.items...) {
		if len(it.rows) == 0 {
			continue
		}
		for _, row := range it.rows {
			for j := 1; j < len(row.items); j++ {
				gap := row.items[j].rect.X - row.items[j-1].rect.Right() + across
				if row.lined {
					it.cols[j] = gap
				} else {
					row.cols[j] = gap
				}
			}
		}
		if it != r.page {
			it.side = r.inset(wide)
			it.inset = it.rows[0].items[0].rect.X - it.title.X + it.side
		}
		bottom := it.title.Bottom() + r.sep.head
		for i, row := range it.rows {
			if i > 0 || it != r.page {
				row.gap = row.items[0].rect.Y - bottom + down
			}
			for _, m := range row.items {
				bottom = max(bottom, m.rect.Bottom())
			}
		}
	}
}

// round routes every line in the current placement and tightens it.
func (r *router) round() {
	for _, it := range r.items {
		if it.group {
			it.setBorderPorts(r.sep)
		}
	}
	for _, l := range r.lines {
		l.pts, l.seg, l.straight, l.fanned, l.onTop = nil, -1, false, false, false
	}
	if len(r.lines) > 0 {
		r.buildGrid(0)
		r.faceToFace()
		if r.page.order != nil {
			r.fans()
		}
		rest := r.byLength()
		for pass := 0; pass <= r.effort.reroutes; pass++ {
			for _, l := range rest {
				r.lay(l, pass == r.effort.reroutes)
			}
		}
	}
	r.settle()
}

// setBorderPorts lets a line meet a group's border anywhere but near its corners.
func (it *routeBox) setBorderPorts(sep routeSep) {
	for side := range it.spans {
		n := it.rect.H
		if routeSide(side) >= sideTop {
			n = it.rect.W
		}
		it.spans[side] = []routeSpan{{min(sep.group, n/2), max(n-sep.group, n/2)}}
	}
}

// byLength is the lines still to route, the shortest first: a short one has
// the fewest ways to go.
func (r *router) byLength() []*routeLine {
	var rest []*routeLine
	far := map[*routeLine]int{}
	for _, l := range r.lines {
		if l.straight || l.fanned {
			continue
		}
		rest = append(rest, l)
		a, b := l.from.rect, l.to.rect
		far[l] = max(a.X-b.Right(), b.X-a.Right(), 0) + max(a.Y-b.Bottom(), b.Y-a.Bottom(), 0)
	}
	sort.SliceStable(rest, func(i, j int) bool {
		if a, b := r.first[rest[i].n], r.first[rest[j].n]; a != b {
			return a
		}
		return far[rest[i]] < far[rest[j]]
	})
	return rest
}

// buildGrid makes the routing grid of the current placement, its tracks moved by
// shift, and the ports of every box that has a line.
func (r *router) buildGrid(shift int) {
	var area render.Rect
	for i, it := range r.items {
		if i == 0 {
			area = it.rect
		}
		area = area.Union(it.rect)
	}
	wide := 0
	for _, l := range r.lines {
		wide = max(wide, l.w)
	}
	area = grown(area, min(len(r.lines)+4, 16)*r.sep.step+wide/2)
	if r.grid == nil {
		r.grid = &trackGrid{}
	}
	r.grid.reset(area, r.sep.step, shift, r.effort.greed)
	for _, it := range r.items {
		if !it.group {
			r.grid.block(grown(it.rect, r.sep.box))
			continue
		}
		r.grid.block(grown(it.title, r.sep.title))
		for _, b := range borders(it.rect) {
			r.grid.addBorder(b[0], b[1], r.sep.border)
		}
	}
	r.ports = map[*routeBox][]routePort{}
	for _, l := range r.lines {
		for _, it := range [2]*routeBox{l.from, l.to} {
			if _, ok := r.ports[it]; !ok {
				r.ports[it] = r.portsOf(it)
			}
		}
	}
}

// borders are the four sides of a rectangle, each from its lesser end.
func borders(b render.Rect) [4][2]render.Point {
	tl, tr := render.Point{X: b.X, Y: b.Y}, render.Point{X: b.Right(), Y: b.Y}
	bl, br := render.Point{X: b.X, Y: b.Bottom()}, render.Point{X: b.Right(), Y: b.Bottom()}
	return [4][2]render.Point{{tl, bl}, {tr, br}, {tl, tr}, {bl, br}}
}

// portsOf lists where a line can leave it: on each track that meets one of its
// sides, with a straight stub out to the first track a line may turn on.
func (r *router) portsOf(it *routeBox) []routePort {
	g, b := r.grid, it.rect
	var out []routePort
	for side := sideLeft; side <= sideBottom; side++ {
		level := side < sideTop
		start, n, origin, size := b.Y, g.ny, g.y0, b.H
		if !level {
			start, n, origin, size = b.X, g.nx, g.x0, b.W
		}
		for _, sp := range it.spans[side] {
			a, z := g.tracks(start+sp.lo-1, start+sp.hi+1, origin, n)
			for t := a; t <= z; t++ {
				p := routePort{side: side}
				at := origin + t*g.step
				var out0, out1 int // the stub's tracks, inner and outer
				switch side {
				case sideLeft:
					p.at = render.Point{X: b.X, Y: at}
					out1, out0 = floorTo(b.X-r.sep.box-g.x0, g.step)/g.step, floorTo(b.X-g.x0, g.step)/g.step
				case sideRight:
					p.at = render.Point{X: b.Right(), Y: at}
					out0, out1 = floorTo(b.Right()-g.x0, g.step)/g.step, floorTo(b.Right()+r.sep.box-g.x0+g.step-1, g.step)/g.step
				case sideTop:
					p.at = render.Point{X: at, Y: b.Y}
					out1, out0 = floorTo(b.Y-r.sep.box-g.y0, g.step)/g.step, floorTo(b.Y-g.y0, g.step)/g.step
				case sideBottom:
					p.at = render.Point{X: at, Y: b.Bottom()}
					out0, out1 = floorTo(b.Bottom()-g.y0, g.step)/g.step, floorTo(b.Bottom()+r.sep.box-g.y0+g.step-1, g.step)/g.step
				}
				if out1 < 0 || (level && out1 >= g.nx) || (!level && out1 >= g.ny) {
					continue
				}
				var end render.Point
				if level {
					end = render.Point{X: g.x(out1), Y: at}
					p.vertex = t*g.nx + out1
				} else {
					end = render.Point{X: at, Y: g.y(out1)}
					p.vertex = out1*g.nx + t
				}
				if !r.open(p.at, end, it) {
					continue
				}
				for k := min(out0, out1); k < max(out0, out1); k++ {
					if level {
						p.stub = append(p.stub, t*g.nx+k)
					} else {
						p.stub = append(p.stub, k*g.nx+t)
					}
				}
				p.price = abs(end.X-p.at.X) + abs(end.Y-p.at.Y) + abs(at-start-size/2)/offCentre
				out = append(out, p)
			}
		}
	}
	return out
}

// open reports whether a line from a to b, on a side of each box in ends, keeps
// clear of every other box, heading and parallel border.
func (r *router) open(a, b render.Point, ends ...*routeBox) bool {
	line := legRect(a, b)
	for _, o := range r.items {
		ours := false
		for _, it := range ends {
			ours = ours || (it != nil && (o == it || (it.group && o.within(it))))
		}
		if ours {
			continue
		}
		if !o.group {
			if meets(line, grown(o.rect, r.sep.box)) {
				return false
			}
			continue
		}
		if meets(line, grown(o.title, r.sep.title)) {
			return false
		}
		for i, s := range borders(o.rect) {
			if (i < 2) == (line.W == 0) && meets(line, grown(legRect(s[0], s[1]), r.sep.border)) {
				return false
			}
		}
	}
	return true
}

// meets reports whether two rectangles share any inside, a line having none but
// its own length.
func meets(a, b render.Rect) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom() ||
		a.W == 0 && b.X < a.X && a.X < b.Right() && a.Y < b.Bottom() && b.Y < a.Bottom() ||
		a.H == 0 && b.Y < a.Y && a.Y < b.Bottom() && a.X < b.Right() && b.X < a.Right()
}

// commit closes the tracks of l and of its label to the others; withdraw opens
// them again.
func (r *router) commit(l *routeLine)   { r.mark(l, 1) }
func (r *router) withdraw(l *routeLine) { r.mark(l, -1) }

func (r *router) mark(l *routeLine, d int) {
	point := func(it *routeBox) bool { return it.rect.W <= r.sep.step || it.rect.H <= r.sep.step }
	r.grid.take(l.pts, [2]bool{point(l.from), point(l.to)}, d)
	if l.seg >= 0 {
		r.grid.takeBox(grown(l.box(), r.sep.labelLine), d)
	}
}

// lay routes l with everything else in place, taking its old route away first.
// With last it goes out of its way to find a place for the label.
func (r *router) lay(l *routeLine, last bool) {
	r.withdraw(l)
	l.pts, l.seg, l.onTop = nil, -1, false
	if l.from == l.to {
		r.loop(l)
	} else {
		r.priceHome(l, 1)
		from, to := r.portsFor(l, 0), r.portsFor(l, 1)
		window := grown(l.from.rect.Union(l.to.rect), l.w+8*r.sep.box)
		l.pts, _ = r.grid.route(from, to, l.to.rect, window, false)
		if l.pts == nil && (l.from.within(l.to) || l.to.within(l.from)) {
			l.pts = r.grid.routeOut(from, to, l.to.rect, window)
		}
		if l.pts == nil {
			l.pts, _ = r.grid.route(from, to, l.to.rect, window, true)
			l.onTop = true
		}
		if r.setLabel(l); last && l.w > 0 && l.seg < 0 {
			r.layForLabel(l, from, to)
		}
		if last {
			r.middleLabel(l)
		}
		r.priceHome(l, -1)
	}
	r.commit(l)
}

// portsFor are the ports of the box at one end of l that l may use.
func (r *router) portsFor(l *routeLine, end int) []routePort {
	ports := r.ports[[2]*routeBox{l.from, l.to}[end]]
	if r.page.order != nil {
		ports = r.portsToward(l, end, ports)
	}
	if l.leave[end] == 0 && l.beside[end] == nil {
		return ports
	}
	var out []routePort
	for _, p := range ports {
		if l.leave[end].has(p.side) && l.besideAt(end, p.side, coord(p.at, 1-int(p.side)/2)) {
			out = append(out, p)
		}
	}
	return out
}

// layForLabel routes l through the cheapest place with room for its label, when
// the cheapest route has none. Without such a place l keeps the route it has.
func (r *router) layForLabel(l *routeLine, from, to []routePort) {
	g, s := r.grid, r.sep
	closed := make([]bool, g.nx*g.ny)
	shut := func(b render.Rect, d int) {
		i0, i1 := g.tracks(b.X-l.w/2-d, b.Right()+l.w/2+d, g.x0, g.nx)
		j0, j1 := g.tracks(b.Y-l.h/2-d, b.Bottom()+l.h/2+d, g.y0, g.ny)
		for j := j0; j <= j1; j++ {
			for i := i0; i <= i1; i++ {
				closed[j*g.nx+i] = true
			}
		}
	}
	for _, it := range r.items {
		if !it.group {
			shut(it.rect, s.labelBox)
			continue
		}
		shut(it.title, s.labelTitle)
		for _, b := range borders(it.rect) {
			shut(legRect(b[0], b[1]), s.labelBorder)
		}
	}
	for _, o := range r.lines {
		if o == l {
			continue
		}
		for k := 0; k+1 < len(o.pts); k++ {
			shut(legRect(o.pts[k], o.pts[k+1]), s.labelLine)
		}
		if o.seg >= 0 {
			shut(o.box(), s.labelLabel)
		}
	}
	kept := *l
	window := grown(l.from.rect.Union(l.to.rect), l.w+6*s.box)
	if l.pts = g.routeBy(from, to, [2]int{l.w/2 + s.endBend, l.h/2 + s.endBend}, [2]int{l.w + 2*s.labelLine, l.h + 2*s.labelLine}, closed, window); l.pts != nil {
		l.onTop = false
		r.setLabel(l)
	}
	if l.seg < 0 {
		*l = kept
	}
}

// borderPrice is the price of the borders l crosses.
func (r *router) borderPrice(l *routeLine) (c int) {
	for _, it := range r.items {
		if !it.group {
			continue
		}
		d := r.crossing(l, it)
		for _, b := range borders(it.rect) {
			for k := 0; k+1 < len(l.pts); k++ {
				if legsCross(l.pts[k], l.pts[k+1], b[0], b[1]) {
					c += d
				}
			}
		}
	}
	return c
}

// crossing is the price of one border of group it for l.
func (r *router) crossing(l *routeLine, it *routeBox) int {
	switch from, to := l.from.within(it), l.to.within(it); {
	case from && to && r.page.order != nil && l.from != it && l.to != it:
		return prices().out
	case from || to:
		return prices().home
	}
	return prices().foreign
}

// priceHome sets the price of crossing every group that holds an end of l to what it is
// for l (way 1), or back (way -1).
func (r *router) priceHome(l *routeLine, way int) {
	for _, it := range r.items {
		if d := r.crossing(l, it) - prices().foreign; it.group && d != 0 {
			for _, b := range borders(it.rect) {
				r.grid.priceBorder(b[0], b[1], way*d)
			}
		}
	}
}
