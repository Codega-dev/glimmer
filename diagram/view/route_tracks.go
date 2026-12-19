package view

import (
	"math"
	"slices"

	"github.com/ricochet2200/glimmer/render"
)

// Prices of a route, in units of line length.
const (
	bendCost  = 160
	crossCost = 56
	// homeCost is the price of crossing the border of a group that holds
	// an end of the line, foreignCost of one that has no part in it.
	homeCost    = 32
	foreignCost = 48
	// outCost is the price of crossing the border of a group that holds both ends of
	// the line, for a page in an order, where a group has room for the lines in it.
	outCost = 256
	// offCentre is the price of a port per unit it is off the middle of its
	// side, as a fraction.
	offCentre = 16
	// onTopCost is the price of a step along another line or through a label,
	// charged only when a line has no way through without one.
	onTopCost = 1000
)

// trackGrid is the routing grid: tracks one step apart both ways, over the whole
// starting layout. A line runs along tracks, and a track's stretch that is
// taken by one line (or lies too near a box, a heading or a label) is closed to
// the others, so no two lines ever share one.
//
// The arrays are by edge of the grid: index j*nx+i of an h array is the stretch
// from track i to i+1 on row j, of a v array the stretch from row j to j+1 on
// track i.
type trackGrid struct {
	step, x0, y0, nx, ny int
	greed                int // see routeEffort

	legs [2][]trackStretch

	path      trackSearch // the search from a line's source
	back      trackSearch // and from its target, when a label's place is looked for
	goal      []int32     // by vertex: 1 + the index of the target's port there
	goalAlive []uint32
}

// trackStretch is the grid between two neighbouring tracks: what a step along it
// costs, with the lines and borders it crosses, and how many lines and labels
// are in the way, or trackWall when a box, a heading or a border beside it is.
type trackStretch struct{ price, taken uint16 }

const trackWall = 1 << 15

// trackSearch is a least-cost search over the grid's states, 2*vertex +
// orientation: the line is at the vertex and runs that way.
type trackSearch struct {
	run   uint32 // the current search; states of another are unset
	state []searchState
	// The target, and the weight of the way left to it in quarters (see
	// routeEffort); 0 for a search of everything in the window.
	box                    render.Rect
	greed                  int
	minI, maxI, minJ, maxJ int // the tracks the search keeps to
	// The queue: entries by their cost, searchBucket units to a bucket, in a ring.
	// Costs only grow by less than the ring holds, so a bucket never has two
	// ranges in it.
	ring    [][]searchEntry
	at, far int // the bucket in hand and the last one in use
	bucket  int // the cost a bucket holds: searchBucket at the UI scale
}

// searchState is what a search knows of one state. done is the run that went on from
// it when the search has greed: such a state is not gone back to for a cheaper
// way, or the search would go over the grid many times. Its route still costs at
// most greed times the least.
type searchState struct {
	live, done uint32
	cost       int32
	from       int32 // the state before, or -(1 + index) of the port it started at
}

// searchEntry is a state waiting at the cost it had when it was queued.
type searchEntry struct{ state, cost int32 }

const (
	searchBucket = 8    // at UI scale 1; a search at another scale takes buckets that much wider
	searchRing   = 2048 // a power of two
)

// clear empties the search.
func (q *trackSearch) clear() {
	for i := q.at; i <= q.far; i++ {
		q.ring[i%searchRing] = q.ring[i%searchRing][:0]
	}
	q.run++
	q.at, q.far = math.MaxInt, -1
}

// set offers a way to state s at cost, with at least left still to go.
func (q *trackSearch) set(s, cost, from, left int) {
	t := &q.state[s]
	if t.live == q.run && (int(t.cost) <= cost || t.done == q.run) {
		return
	}
	t.live, t.cost, t.from = q.run, int32(cost), int32(from)
	k := (cost + left) / q.bucket
	q.at, q.far = min(q.at, k), max(q.far, k)
	q.ring[k%searchRing] = append(q.ring[k%searchRing], searchEntry{int32(s), int32(cost)})
}

// next takes the state that is cheapest to within a bucket; below is the least
// any state still waiting can cost. Entries that a cheaper way has replaced are
// passed over.
func (q *trackSearch) next() (s, below int, ok bool) {
	for q.at <= q.far {
		b := &q.ring[q.at%searchRing]
		if n := len(*b); n > 0 {
			e := (*b)[n-1]
			*b = (*b)[:n-1]
			if t := &q.state[e.state]; t.cost == e.cost && t.done != q.run {
				if q.greed > 4 {
					t.done = q.run
				}
				return int(e.state), q.at * q.bucket, true
			}
			continue
		}
		q.at++
	}
	return 0, 0, false
}

// reset makes g cover area with tracks step apart, the first a multiple of it
// plus shift, and nothing on them. It keeps the room g has already taken.
func (g *trackGrid) reset(area render.Rect, step, shift, greed int) {
	g.step, g.greed = step, greed
	g.path.bucket, g.back.bucket = bucketAt(render.UIScale()), bucketAt(render.UIScale())
	g.x0, g.y0 = floorTo(area.X, step)+shift-step, floorTo(area.Y, step)+shift-step
	g.nx, g.ny = (area.Right()-g.x0)/step+2, (area.Bottom()-g.y0)/step+2
	n := g.nx * g.ny
	for o := range 2 {
		g.legs[o] = sized(g.legs[o], n)
		for k := range g.legs[o] {
			g.legs[o][k] = trackStretch{price: uint16(step)}
		}
	}
	g.path.state, g.back.state = sized(g.path.state, 2*n), sized(g.back.state, 2*n)
	g.goal, g.goalAlive = sized(g.goal, n), sized(g.goalAlive, n)
	if g.path.ring == nil {
		g.path.ring, g.back.ring = make([][]searchEntry, searchRing), make([][]searchEntry, searchRing)
	}
}

// sized is s with length n, in its own room if that is enough. What was in it
// stays: the searches tell their own entries by the number of their run.
func sized[T any](s []T, n int) []T {
	if cap(s) >= n {
		return s[:n]
	}
	return make([]T, n)
}

func floorTo(v, step int) int { return v - ((v%step)+step)%step }

func (g *trackGrid) x(i int) int { return g.x0 + i*g.step }
func (g *trackGrid) y(j int) int { return g.y0 + j*g.step }

// tracks is the range of tracks strictly between lo and hi.
func (g *trackGrid) tracks(lo, hi, origin, n int) (from, to int) {
	from = floorTo(lo-origin, g.step)/g.step + 1
	to = (floorTo(hi-origin-1, g.step)) / g.step
	return max(from, 0), min(to, n-1)
}

// stretches calls f with every grid edge of orientation o that enters the open
// rectangle r.
func (g *trackGrid) stretches(o int, r render.Rect, f func(k int)) {
	if o == 0 {
		j0, j1 := g.tracks(r.Y, r.Bottom(), g.y0, g.ny)
		i0, i1 := g.tracks(r.X-g.step, r.Right(), g.x0, g.nx)
		for j := j0; j <= j1; j++ {
			for i := i0; i <= i1; i++ {
				f(j*g.nx + i)
			}
		}
		return
	}
	i0, i1 := g.tracks(r.X, r.Right(), g.x0, g.nx)
	j0, j1 := g.tracks(r.Y-g.step, r.Bottom(), g.y0, g.ny)
	for j := j0; j <= j1; j++ {
		for i := i0; i <= i1; i++ {
			f(j*g.nx + i)
		}
	}
}

// grown is r larger by d on every side.
func grown(r render.Rect, d int) render.Rect {
	return render.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// block closes every stretch that enters r.
func (g *trackGrid) block(r render.Rect) {
	for o := range 2 {
		g.stretches(o, r, func(k int) { g.legs[o][k].taken |= trackWall })
	}
}

// crossings calls f with every grid edge that the line from a to b crosses; a
// track on the line counts for the stretch that ends on it.
func (g *trackGrid) crossings(a, b render.Point, f func(o, k int)) {
	if a.Y == b.Y {
		if a.X > b.X {
			a, b = b, a
		}
		j := floorTo(a.Y-g.y0-1, g.step) / g.step
		if j < 0 || j >= g.ny {
			return
		}
		i0, i1 := g.tracks(a.X, b.X, g.x0, g.nx)
		for i := i0; i <= i1; i++ {
			f(1, j*g.nx+i)
		}
		return
	}
	if a.Y > b.Y {
		a, b = b, a
	}
	i := floorTo(a.X-g.x0-1, g.step) / g.step
	if i < 0 || i >= g.nx {
		return
	}
	j0, j1 := g.tracks(a.Y, b.Y, g.y0, g.ny)
	for j := j0; j <= j1; j++ {
		f(0, j*g.nx+i)
	}
}

// addBorder closes the tracks beside a border and prices crossing it.
func (g *trackGrid) addBorder(a, b render.Point, sep int) {
	o := 1
	if a.Y == b.Y {
		o = 0
	}
	r := render.Rect{X: a.X, Y: a.Y, W: b.X - a.X, H: b.Y - a.Y}
	g.stretches(o, grown(r, sep), func(k int) { g.legs[o][k].taken |= trackWall })
	g.priceBorder(a, b, prices().foreign)
}

// priceBorder adds d to the price of crossing the border from a to b.
func (g *trackGrid) priceBorder(a, b render.Point, d int) {
	g.crossings(a, b, func(o, k int) { g.legs[o][k].price += uint16(d) })
}

// take closes (d = 1) or opens again (d = -1) the stretches a line runs along
// or beside, and counts it on those it crosses. At an end named in point it closes
// none past the line's end: the box there is so small that they lead away from its
// other side.
func (g *trackGrid) take(pts []render.Point, point [2]bool, d int) {
	cross := prices().cross
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		o := 1
		if a.Y == b.Y {
			o = 0
		}
		near := grown(legRect(a, b), g.step)
		if i == 0 && point[0] {
			near = upTo(near, a, b)
		}
		if i == len(pts)-2 && point[1] {
			near = upTo(near, b, a)
		}
		g.stretches(o, near, func(k int) { g.legs[o][k].taken += uint16(d) })
		g.crossings(a, b, func(o, k int) { g.legs[o][k].price += uint16(d * cross) })
	}
}

// upTo is the part of r on the side of a that the leg from a to b is on.
func upTo(r render.Rect, a, b render.Point) render.Rect {
	switch {
	case b.X > a.X:
		r.X, r.W = a.X, r.Right()-a.X
	case b.X < a.X:
		r.W = a.X - r.X
	case b.Y > a.Y:
		r.Y, r.H = a.Y, r.Bottom()-a.Y
	case b.Y < a.Y:
		r.H = a.Y - r.Y
	}
	return r
}

// takeBox closes or opens again every stretch that enters r.
func (g *trackGrid) takeBox(r render.Rect, d int) {
	for o := range 2 {
		g.stretches(o, r, func(k int) { g.legs[o][k].taken += uint16(d) })
	}
}

// routePort is a place where a line can leave a box: the point on its side, the
// grid vertex its stub reaches and the grid edges under the stub.
type routePort struct {
	side   routeSide
	at     render.Point
	vertex int
	stub   []int // of the stub's orientation
	price  int
}

// orientation of a stub: 0 for the left and right sides, 1 for the others.
func (p routePort) orientation() int { return int(p.side) / 2 }

// inward is the step from a port's vertex back over its stub.
func (g *trackGrid) inward(p routePort) int { return [...]int{1, -1, g.nx, -g.nx}[p.side] }

// stubCost is what leaving by p costs now, and whether it can be done; onTop
// lets it run over other lines.
func (g *trackGrid) stubCost(p routePort, onTop bool) (int, bool) {
	o, c := p.orientation(), p.price
	for _, k := range p.stub {
		e := g.legs[o][k]
		if e.taken&^trackWall > 0 {
			if !onTop {
				return 0, false
			}
			c += prices().onTop
		}
		c += int(e.price) - g.step
	}
	return c, true
}

// anyOpen reports whether a line can leave by any of ports now.
func (g *trackGrid) anyOpen(ports []routePort, onTop bool) bool {
	for _, p := range ports {
		if _, ok := g.stubCost(p, onTop); ok {
			return true
		}
	}
	return false
}

// route is the cheapest line from a port of one box to a port of another, box
// being the target: least length, bends and crossings together (or near it, see
// routeEffort). It looks in window first and then everywhere. It returns nil when
// there is none, and else its price. With onTop it may run along other lines, at
// a price.
//
// **Ensures:** the same grid gives the same line.
func (g *trackGrid) route(from, to []routePort, box, window render.Rect, onTop bool) ([]render.Point, int) {
	if !g.anyOpen(from, onTop) || !g.anyOpen(to, onTop) {
		return nil, 0 // or it would look everywhere for nothing
	}
	everywhere := render.Rect{X: g.x0 - 1, Y: g.y0 - 1, W: g.nx*g.step + 2, H: g.ny*g.step + 2}
	for _, w := range [2]render.Rect{window, everywhere} {
		if pts, cost := g.routeIn(from, to, box, w, onTop); pts != nil {
			return pts, cost
		}
	}
	return nil, 0
}

// routeOut is route for a line between a group and a box inside it, which can reach
// every port of the group soonest over the port's own stub, from inside, and then
// has to turn on the spot. It keeps off the stubs of both ends.
func (g *trackGrid) routeOut(from, to []routePort, box, window render.Rect) []render.Point {
	type stretch struct{ o, k int }
	was := map[stretch]uint16{}
	for _, ports := range [2][]routePort{from, to} {
		for _, p := range ports {
			for _, k := range p.stub {
				at := stretch{p.orientation(), k}
				if _, seen := was[at]; !seen {
					was[at] = g.legs[at.o][k].taken
					g.legs[at.o][k].taken |= trackWall // a port's own stub counts no wall
				}
			}
		}
	}
	pts, _ := g.route(from, to, box, window, false)
	for at, taken := range was {
		g.legs[at.o][at.k].taken = taken
	}
	return pts
}

func (g *trackGrid) routeIn(from, to []routePort, box, window render.Rect, onTop bool) ([]render.Point, int) {
	q := &g.path
	g.begin(q, from, box, window, g.greed, onTop)
	for i, p := range to {
		g.goal[p.vertex], g.goalAlive[p.vertex] = int32(i+1), q.run
	}
	best, bestState, bestPort := math.MaxInt, -1, -1
	for {
		s, below, ok := q.next()
		if !ok || below >= best {
			break
		}
		if v := s >> 1; g.goalAlive[v] == q.run {
			p := to[g.goal[v]-1]
			if e, ok := g.stubCost(p, onTop); ok && !g.turnsBack(q, s, p) {
				if p.orientation() != s&1 {
					e += prices().bend
				}
				if c := int(q.state[s].cost) + e; c < best {
					best, bestState, bestPort = c, s, int(g.goal[v]-1)
				}
			}
		}
		g.advance(q, s, from, onTop)
	}
	if bestState < 0 {
		return nil, 0
	}
	pts := append(g.trace(q, bestState, from), to[bestPort].at)
	return straightened(pts), best
}

// begin starts a search at the ports of from, for box (greed of 0: for
// everything), that keeps to window.
func (g *trackGrid) begin(q *trackSearch, from []routePort, box, window render.Rect, greed int, onTop bool) {
	q.clear()
	q.box, q.greed = box, greed
	q.minI, q.maxI = g.tracks(window.X, window.Right(), g.x0, g.nx)
	q.minJ, q.maxJ = g.tracks(window.Y, window.Bottom(), g.y0, g.ny)
	for i, p := range from {
		if c, ok := g.stubCost(p, onTop); ok {
			s := 2*p.vertex + p.orientation()
			q.set(s, c, -(i + 1), g.left(q, p.vertex%g.nx, p.vertex/g.nx, p.orientation()))
		}
	}
}

// left is what a line at track i, j running along o still has to pay at the
// least: the distance to the box, and a bend when it does not head straight for
// it.
func (g *trackGrid) left(q *trackSearch, i, j, o int) int {
	if q.greed == 0 {
		return 0
	}
	x, y := g.x0+i*g.step, g.y0+j*g.step
	dx, dy := max(q.box.X-x, 0, x-q.box.Right()), max(q.box.Y-y, 0, y-q.box.Bottom())
	d := dx + dy
	if dx > 0 && (dy > 0 || o == 1) || (dy > 0 && o == 0) {
		d += prices().bend
	}
	return d * q.greed / 4
}

// turnsBack reports whether a line at state s that ends at port p would run back
// over itself: it came over p's stub.
func (g *trackGrid) turnsBack(q *trackSearch, s int, p routePort) bool {
	if q.state[s].from < 0 {
		return false
	}
	before := int(q.state[s].from) >> 1
	if p.orientation() == s&1 {
		return before == s>>1+g.inward(p)
	}
	return before == s>>1 // turned on the spot, and would turn again
}

// advance goes on from state s: a turn, and a step either way.
func (g *trackGrid) advance(q *trackSearch, s int, from []routePort, onTop bool) {
	v, o, c := s>>1, s&1, int(q.state[s].cost)
	i, j := v%g.nx, v/g.nx
	pr := prices()
	q.set(s^1, c+pr.bend, s, g.left(q, i, j, 1-o))
	back := 0
	if f := q.state[s].from; f < 0 {
		back = g.inward(from[-f-1])
	}
	for d := -1; d <= 1; d += 2 {
		i, j, stride := i+d, j, 1
		if o == 1 {
			i, j, stride = i-d, j+d, g.nx
		}
		if i < q.minI || i > q.maxI || j < q.minJ || j > q.maxJ || d*stride == back {
			continue
		}
		e := g.legs[o][min(v, v+d*stride)]
		w := int(e.price)
		if e.taken != 0 {
			if !onTop || e.taken&trackWall != 0 {
				continue
			}
			w += pr.onTop
		}
		q.set(s+2*d*stride, c+w, s, g.left(q, i, j, o))
	}
}

// trace is the line of q to state s, from its port on, with a point at every
// step.
func (g *trackGrid) trace(q *trackSearch, s int, from []routePort) []render.Point {
	var pts []render.Point
	for ; ; s = int(q.state[s].from) {
		pts = append(pts, g.point(s>>1))
		if q.state[s].from < 0 {
			break
		}
	}
	pts = append(pts, from[-q.state[s].from-1].at)
	slices.Reverse(pts)
	return pts
}

func (g *trackGrid) point(v int) render.Point {
	return render.Point{X: g.x(v % g.nx), Y: g.y(v / g.nx)}
}

// flood fills q with the cheapest way from a port of from to every state inside
// window.
func (g *trackGrid) flood(q *trackSearch, from []routePort, window render.Rect) {
	g.begin(q, from, render.Rect{}, window, 0, false)
	for s, _, ok := q.next(); ok; s, _, ok = q.next() {
		g.advance(q, s, from, false)
	}
}

// routeBy is the cheapest line from a port of one box to a port of another that
// runs straight through some vertex for reach[o] either way, o being the way it
// runs there, and not through one closed names: the place of a label. It returns
// the line, or nil. It looks no further than window.
func (g *trackGrid) routeBy(from, to []routePort, reach, label [2]int, closed []bool, window render.Rect) []render.Point {
	a, b := &g.path, &g.back
	g.flood(a, from, window)
	g.flood(b, to, window)
	ok := func(v routeVia, pts []render.Point) bool {
		a, b := g.point(v.source>>1), g.point(v.target>>1)
		at := render.Rect{X: (a.X + b.X - label[0]) / 2, Y: (a.Y + b.Y - label[1]) / 2, W: label[0], H: label[1]}
		on := 0
		for i := 0; i+1 < len(pts); i++ {
			if meets(legRect(pts[i], pts[i+1]), at) {
				on++
			}
		}
		return on == 1 && !meetsItself(pts, g.step)
	}
	var first routeVia
	g.through(reach, closed, func(v routeVia) {
		if first.cost == 0 || v.cost < first.cost {
			first = v
		}
	})
	if first.cost == 0 {
		return nil
	}
	if pts := g.join(first, from, to); ok(first, pts) {
		return pts
	}
	// The two halves are found by themselves, and here one runs over the other or
	// through the label on it: the cheapest pair that does neither.
	var all []routeVia
	g.through(reach, closed, func(v routeVia) { all = append(all, v) })
	slices.SortStableFunc(all, func(a, b routeVia) int { return a.cost - b.cost })
	for _, v := range all[:min(len(all), routeByTries)] {
		if pts := g.join(v, from, to); ok(v, pts) {
			return pts
		}
	}
	return nil
}

// routeByTries is how many pairs of halves routeBy looks at.
const routeByTries = 4000

// routeVia is a line through a place: the states where the search from the source
// and the one from the target reach the stretch there, and its price.
type routeVia struct{ cost, source, target int }

// through calls f with every line of those routeBy looks for, by the searches it
// has made.
func (g *trackGrid) through(reach [2]int, closed []bool, f func(v routeVia)) {
	a, b := &g.path, &g.back
	for v, no := range closed {
		if no {
			continue
		}
		for o := range 2 {
			stride, pos, n := 1, v%g.nx, g.nx
			if o == 1 {
				stride, pos, n = g.nx, v/g.nx, g.ny
			}
			k := (reach[o] + g.step - 1) / g.step
			if pos < k || pos+k >= n {
				continue
			}
			c, open := 0, true
			for e := v - k*stride; e < v+k*stride && open; e += stride {
				open = g.legs[o][e].taken == 0
				c += int(g.legs[o][e].price)
			}
			if !open {
				continue
			}
			for d := -1; d <= 1; d += 2 {
				s, t := 2*(v-d*k*stride)+o, 2*(v+d*k*stride)+o
				x, y := a.state[s], b.state[t]
				if x.live != a.run || y.live != b.run || int(x.from)>>1 == s>>1+d*stride || int(y.from)>>1 == t>>1-d*stride {
					continue
				}
				f(routeVia{int(x.cost) + int(y.cost) + c, s, t})
			}
		}
	}
}

// join is the whole line of v.
func (g *trackGrid) join(v routeVia, from, to []routePort) []render.Point {
	pts := g.trace(&g.path, v.source, from)
	rest := g.trace(&g.back, v.target, to)
	slices.Reverse(rest)
	return straightened(append(pts, rest...))
}

// meetsItself reports whether two legs of pts run alongside each other nearer
// than step, or cross.
func meetsItself(pts []render.Point, step int) bool {
	for i := 0; i+1 < len(pts); i++ {
		for j := i + 1; j+1 < len(pts); j++ {
			a, b := legRect(pts[i], pts[i+1]), legRect(pts[j], pts[j+1])
			if (a.H == 0) == (b.H == 0) && meets(a, grown(b, step)) || legsCross(pts[i], pts[i+1], pts[j], pts[j+1]) {
				return true
			}
		}
	}
	return false
}

// straightened is pts without the points that are not bends.
func straightened(pts []render.Point) []render.Point {
	out := pts[:0:0]
	for _, p := range pts {
		if k := len(out); k > 0 && out[k-1] == p {
			continue
		}
		if k := len(out); k > 1 && ((out[k-1].X == p.X && out[k-2].X == p.X) || (out[k-1].Y == p.Y && out[k-2].Y == p.Y)) {
			out[k-1] = p
			continue
		}
		out = append(out, p)
	}
	return out
}

// bucketAt is the cost one bucket of a search holds at UI scale u: costs grow
// with the scale, and the ring of buckets must still cover the span between the
// cheapest state waiting and the dearest.
func bucketAt(u float64) int { return max(1, int(math.Round(searchBucket*u))) }
