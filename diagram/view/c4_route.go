package view

import (
	"sort"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// c4Line is the route of one relation.
type c4Line struct {
	edge     *graphs.GraphEdge
	from, to *c4Item
	w, h     int // the room its label takes, 0 without one
	head     [2]bool
	pts      []render.Point
	straight bool
	onTop    bool // had no way but along another line
	seg      int  // the leg its label is on, -1 for none
	label    render.Point
}

// leg is the orientation of leg i: 0 for a level one, 1 for a plumb one.
func (l *c4Line) leg(i int) int {
	if l.pts[i].Y == l.pts[i+1].Y {
		return 0
	}
	return 1
}

// box is the room the label takes, where it is.
func (l *c4Line) box() render.Rect {
	return render.Rect{X: l.label.X - l.w/2, Y: l.label.Y - l.h/2, W: l.w, H: l.h}
}

// A figure stops shrinking at zoom c4LeastZoom, and the text on its lines before
// that, at c4LeastText of its size, so beside the boxes a label is then larger
// than at zoom 1.
const c4LeastZoom, c4LeastText = 0.5, 0.6

// c4Router places the boxes of a C4 diagram and routes its relations.
//
// Mermaid's placement is rows of cards with channels between them, and it fixes
// the order of everything but not the width of a channel. So the routes are
// found first, where there is plenty of room, and the channels are sized after
// them. Each round:
//
//  1. places the boxes in their rows with channels wide enough for anything;
//  2. joins the boxes that face each other by straight lines (faceToFace);
//  3. routes the other relations round those and their labels (c4Grid), each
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
// **invariant:** the order of the boxes in a row and of the rows never changes;
// only the gaps do.
// **invariant:** every choice follows the order of the document, so the same
// document gives the same picture.
type c4Router struct {
	sep    c4Sep
	page   *c4Item
	items  []*c4Item
	lines  []*c4Line
	effort c4Effort
	fixed  bool // a pinned box: nothing moves, the lines make do
	inward bool // this round leaves room for a label between a border and the members after it
	inner  int  // the room a round leaves between a boundary's border and its members
	grid   *c4Grid
	ports  map[*c4Item][]c4Port
}

// c4Arrange places every box of g in Mermaid's rows and routes every relation,
// setting each edge's Route and LabelAt. Boxes in pinned keep their place, and
// then the gaps are not fitted to the relations.
func c4Arrange(g *graphs.Graph, d *diagram.Doc, pinned map[string]bool) {
	r := &c4Router{sep: c4Seps(), fixed: len(pinned) > 0}
	r.page, r.items = c4Tree(g, d, r.sep)
	byID := map[string]*c4Item{}
	for _, it := range r.items {
		byID[it.id] = it
	}
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	for _, e := range g.Edges() {
		l := &c4Line{edge: e, from: byID[e.FromID], to: byID[e.ToID], seg: -1,
			head: [2]bool{e.SourceMarker != graphs.MarkerNone, e.TargetMarker != graphs.MarkerNone}}
		if l.from == nil || l.to == nil {
			continue
		}
		if e.Label != "" {
			l.w, l.h = c4LabelRoom(e.Label, lineH)
		}
		r.lines = append(r.lines, l)
	}
	r.effort = c4EffortFor(len(r.lines))
	r.run(g, pinned)
	for _, it := range r.items {
		n := g.Node(it.id)
		if !it.group {
			n.X, n.Y = it.rect.X, it.rect.Y
			continue
		}
		n.X, n.Y = it.title.X, it.title.Y
		n.ChromeW, n.ChromeH = it.rect.W, it.rect.H
	}
	for _, l := range r.lines {
		if len(l.pts) < 2 {
			continue
		}
		l.edge.Route = l.pts
		if l.seg >= 0 {
			at := l.label
			l.edge.LabelAt = &at
		}
	}
}

// run does the rounds and leaves the best one in the boxes and the lines.
func (r *c4Router) run(g *graphs.Graph, pinned map[string]bool) {
	if r.fixed {
		r.startingGaps(0)
		c4Place(r.page, 0, 0, r.sep, false)
		for _, it := range r.items {
			if n := g.Node(it.id); pinned[it.id] {
				it.rect.X, it.rect.Y = n.X, n.Y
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
	r.startingGaps(min(2+len(r.lines)/4, 12) * r.sep.step)
	var best *c4Answer
	for i := range rounds {
		c4Place(r.page, 0, 0, r.sep, true)
		r.round()
		if a := r.answer(); best == nil || a.cost < best.cost {
			best = a
		}
		r.inward = i%2 == 0
		r.gapsFromAnswer()
	}
	best.restore(r)
	for i := range r.effort.polishes {
		// The finished picture is off the grid, so each time other tracks are free.
		if !r.polish(i * r.sep.step / r.effort.polishes) {
			continue
		}
		if a := r.answer(); a.cost < best.cost {
			best = a
		} else {
			best.restore(r)
		}
	}
}

// polish routes the relations again, one at a time, through the finished
// picture, where the order they were first routed in no longer counts, and keeps
// each new route that is better. shift moves the grid's tracks. It reports whether any was.
func (r *c4Router) polish(shift int) bool {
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
		if clean && (l.from == l.to || len(l.pts) == 2) {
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
		r.tighten(0)
		r.tighten(1)
		for _, l := range r.lines {
			r.centreLabel(l)
		}
	}
	return better
}

// straighten makes l a straight line if its boxes face each other now, when no
// other relation of the pair is one yet and there is room.
func (r *c4Router) straighten(l *c4Line) bool {
	f, ok := r.facing(l.from, l.to)
	if !ok {
		return false
	}
	r.withdraw(l)
	old := *l
	l.pts, l.seg = nil, -1
	if r.clearLines(&f); r.abreast(f, []*c4Line{l}, true) {
		return true
	}
	*l = old
	r.commit(l)
	return false
}

// price is the length, the bends and the crossings of l as the grid charges them.
func (r *c4Router) price(l *c4Line) int {
	c := (len(l.pts)-2)*c4BendCost + r.borderPrice(l)
	for k := 0; k+1 < len(l.pts); k++ {
		c += abs(l.pts[k+1].X-l.pts[k].X) + abs(l.pts[k+1].Y-l.pts[k].Y)
		for _, o := range r.lines {
			for m := 0; o.edge != l.edge && m+1 < len(o.pts); m++ {
				if legsCross(l.pts[k], l.pts[k+1], o.pts[m], o.pts[m+1]) {
					c += c4CrossCost
				}
			}
		}
	}
	return c
}

// c4Effort is how much work the router does, less for each relation the more
// there are: a page with hundreds is too dense for the last bend to be missed,
// and has to be ready as soon.
type c4Effort struct {
	rounds   int // placements tried
	reroutes int // how often a round routes every relation again with the others in place
	polishes int // how often the finished picture is gone over once more
	// bends is how many a clean route may have for the polish to leave it alone.
	bends int
	// greed is the weight, in quarters, of the distance still to go when the
	// grid is searched. At 4 a route is the cheapest there is; above, it is
	// found sooner and costs at most that much more.
	greed int
}

func c4EffortFor(relations int) c4Effort {
	switch {
	case relations <= 16:
		return c4Effort{rounds: 5, reroutes: 2, polishes: 4, greed: 4}
	case relations <= 40:
		return c4Effort{rounds: 3, reroutes: 2, polishes: 4, greed: 5}
	case relations <= 80:
		return c4Effort{rounds: 2, reroutes: 1, polishes: 2, greed: 8}
	}
	return c4Effort{rounds: 1, reroutes: 1, polishes: 1, bends: 3, greed: 12}
}

// startingGaps sets every gap wide enough for the widest labels and room more.
func (r *c4Router) startingGaps(room int) {
	if len(r.lines) == 0 {
		room = 0
	}
	w, h, pairs := 0, 0, map[[2]*c4Item]int{}
	for _, l := range r.lines {
		w, h = max(w, l.w), max(h, l.h)
		pairs[[2]*c4Item{l.from, l.to}]++
		if l.from != l.to {
			pairs[[2]*c4Item{l.to, l.from}]++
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
	// Neighbours in a row that several relations join may need their labels one
	// after the other.
	ranks := func(row *c4Row, j int) int {
		if j == 0 {
			return 0
		}
		return min(max(pairs[[2]*c4Item{row.items[j-1], row.items[j]}]-1, 0), 2) * (w + r.sep.labelLabel)
	}
	for _, it := range append([]*c4Item{r.page}, r.items...) {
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
				if row.shapes {
					it.cols[j] = max(it.cols[j], gx+ranks(row, j))
				} else if j > 0 {
					row.cols[j] = gx + ranks(row, j)
				}
			}
		}
	}
}

// inset is the room a round leaves before the members of a boundary: none, for
// the boxes of nested boundaries to line up as they will in the end. But a label
// as wide as w that would reach past a card's side to the border needs some, so
// then every other round has it.
func (r *c4Router) inset(w int) int {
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

// gapsFromAnswer sets every gap to what the last round left plus some room to
// route again.
func (r *c4Router) gapsFromAnswer() {
	room, wide := 3*r.sep.step, 0
	for _, l := range r.lines {
		wide = max(wide, l.w)
	}
	for _, it := range append([]*c4Item{r.page}, r.items...) {
		if len(it.rows) == 0 {
			continue
		}
		for _, row := range it.rows {
			for j := 1; j < len(row.items); j++ {
				gap := row.items[j].rect.X - row.items[j-1].rect.Right() + room
				if row.shapes {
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
				row.gap = row.items[0].rect.Y - bottom + room
			}
			for _, m := range row.items {
				bottom = max(bottom, m.rect.Bottom())
			}
		}
	}
}

// round routes every relation in the current placement and tightens it.
func (r *c4Router) round() {
	for _, it := range r.items {
		if it.group {
			it.setBorderPorts(r.sep)
		}
	}
	for _, l := range r.lines {
		l.pts, l.seg, l.straight, l.onTop = nil, -1, false, false
	}
	if len(r.lines) > 0 {
		r.buildGrid(0)
		r.faceToFace()
		rest := r.byLength()
		for pass := 0; pass <= r.effort.reroutes; pass++ {
			for _, l := range rest {
				r.lay(l, pass == r.effort.reroutes)
			}
		}
	}
	r.tighten(0)
	r.tighten(1)
	for _, l := range r.lines {
		r.centreLabel(l)
	}
}

// setBorderPorts lets a line meet a boundary's border anywhere but near its corners.
func (it *c4Item) setBorderPorts(sep c4Sep) {
	for side := range it.spans {
		n := it.rect.H
		if c4Side(side) >= c4Top {
			n = it.rect.W
		}
		it.spans[side] = []c4Span{{min(sep.group, n/2), max(n-sep.group, n/2)}}
	}
}

// byLength is the relations still to route, the shortest first: a short one has
// the fewest ways to go.
func (r *c4Router) byLength() []*c4Line {
	var rest []*c4Line
	far := map[*c4Line]int{}
	for _, l := range r.lines {
		if l.straight {
			continue
		}
		rest = append(rest, l)
		a, b := l.from.rect, l.to.rect
		far[l] = max(a.X-b.Right(), b.X-a.Right(), 0) + max(a.Y-b.Bottom(), b.Y-a.Bottom(), 0)
	}
	sort.SliceStable(rest, func(i, j int) bool { return far[rest[i]] < far[rest[j]] })
	return rest
}

// buildGrid makes the routing grid of the current placement, its tracks moved by
// shift, and the ports of every box that has a relation.
func (r *c4Router) buildGrid(shift int) {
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
		r.grid = &c4Grid{}
	}
	r.grid.reset(area, r.sep.step, shift, r.effort.greed)
	for _, it := range r.items {
		if !it.group {
			r.grid.block(grown(it.rect, r.sep.card))
			continue
		}
		r.grid.block(grown(it.title, r.sep.title))
		for _, b := range borders(it.rect) {
			r.grid.addBorder(b[0], b[1], r.sep.border)
		}
	}
	r.ports = map[*c4Item][]c4Port{}
	for _, l := range r.lines {
		for _, it := range [2]*c4Item{l.from, l.to} {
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
func (r *c4Router) portsOf(it *c4Item) []c4Port {
	g, b := r.grid, it.rect
	var out []c4Port
	for side := c4Left; side <= c4Bottom; side++ {
		level := side < c4Top
		start, n, origin, size := b.Y, g.ny, g.y0, b.H
		if !level {
			start, n, origin, size = b.X, g.nx, g.x0, b.W
		}
		for _, sp := range it.spans[side] {
			a, z := g.tracks(start+sp.lo-1, start+sp.hi+1, origin, n)
			for t := a; t <= z; t++ {
				p := c4Port{side: side}
				at := origin + t*g.step
				var out0, out1 int // the stub's tracks, inner and outer
				switch side {
				case c4Left:
					p.at = render.Point{X: b.X, Y: at}
					out1, out0 = floorTo(b.X-r.sep.card-g.x0, g.step)/g.step, floorTo(b.X-g.x0, g.step)/g.step
				case c4Right:
					p.at = render.Point{X: b.Right(), Y: at}
					out0, out1 = floorTo(b.Right()-g.x0, g.step)/g.step, floorTo(b.Right()+r.sep.card-g.x0+g.step-1, g.step)/g.step
				case c4Top:
					p.at = render.Point{X: at, Y: b.Y}
					out1, out0 = floorTo(b.Y-r.sep.card-g.y0, g.step)/g.step, floorTo(b.Y-g.y0, g.step)/g.step
				case c4Bottom:
					p.at = render.Point{X: at, Y: b.Bottom()}
					out0, out1 = floorTo(b.Bottom()-g.y0, g.step)/g.step, floorTo(b.Bottom()+r.sep.card-g.y0+g.step-1, g.step)/g.step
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
				p.price = abs(end.X-p.at.X) + abs(end.Y-p.at.Y) + abs(at-start-size/2)/c4OffCentre
				out = append(out, p)
			}
		}
	}
	return out
}

// open reports whether a line from a to b, on a side of each box in ends, keeps
// clear of every other box, heading and parallel border.
func (r *c4Router) open(a, b render.Point, ends ...*c4Item) bool {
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
			if meets(line, grown(o.rect, r.sep.card)) {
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
func (r *c4Router) commit(l *c4Line)   { r.mark(l, 1) }
func (r *c4Router) withdraw(l *c4Line) { r.mark(l, -1) }

func (r *c4Router) mark(l *c4Line, d int) {
	r.grid.take(l.pts, d)
	if l.seg >= 0 {
		r.grid.takeBox(grown(l.box(), r.sep.labelLine), d)
	}
}

// lay routes l with everything else in place, taking its old route away first.
// With last it goes out of its way to find a place for the label.
func (r *c4Router) lay(l *c4Line, last bool) {
	r.withdraw(l)
	l.pts, l.seg, l.onTop = nil, -1, false
	if l.from == l.to {
		r.loop(l)
	} else {
		r.priceHome(l, c4HomeCost-c4ForeignCost)
		from, to := r.ports[l.from], r.ports[l.to]
		window := grown(l.from.rect.Union(l.to.rect), l.w+8*r.sep.card)
		l.pts, _ = r.grid.route(from, to, l.to.rect, window, false)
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
		r.priceHome(l, c4ForeignCost-c4HomeCost)
	}
	r.commit(l)
}

// layForLabel routes l through the cheapest place with room for its label, when
// the cheapest route has none. Without such a place l keeps the route it has.
func (r *c4Router) layForLabel(l *c4Line, from, to []c4Port) {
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
			shut(it.rect, s.labelCard)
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
	window := grown(l.from.rect.Union(l.to.rect), l.w+6*s.card)
	if l.pts = g.routeBy(from, to, [2]int{l.w/2 + s.endBend, l.h/2 + s.endBend}, closed, window); l.pts != nil {
		l.onTop = false
		r.setLabel(l)
	}
	if l.seg < 0 {
		*l = kept
	}
}

// borderPrice is the price of the borders l crosses.
func (r *c4Router) borderPrice(l *c4Line) (c int) {
	for _, it := range r.items {
		if !it.group {
			continue
		}
		d := c4ForeignCost
		if l.from.within(it) || l.to.within(it) {
			d = c4HomeCost
		}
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

// priceHome adds d to the price of crossing every boundary that holds an end of l.
func (r *c4Router) priceHome(l *c4Line, d int) {
	for _, it := range r.items {
		if it.group && (l.from.within(it) || l.to.within(it)) {
			for _, b := range borders(it.rect) {
				r.grid.priceBorder(b[0], b[1], d)
			}
		}
	}
}
