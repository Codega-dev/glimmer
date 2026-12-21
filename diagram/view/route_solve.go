package view

import (
	"math"
	"sort"
)

// axisPos is a coordinate tied to a variable of an axisSolver: off units past it
// and, when size is not 0, past one of the solver's sizes too.
type axisPos struct{ v, off, size int }

// plus is the position d units further on.
func (p axisPos) plus(d int) axisPos { return axisPos{p.v, p.off + d, p.size} }

// axisSolver finds coordinates on one axis. It starts from a layout where
// everything has room, takes the distances each pair of neighbours must keep,
// and gives back the closest layout that keeps them: the boxes as near the
// start of the axis as they go, and each line in the middle of the room that
// leaves it.
//
// **invariant:** the starting layout meets every constraint (add lowers a
// distance the start does not have), so there is always an answer and no cycle
// of constraints pushes for ever.
type axisSolver struct {
	at    []int     // the starting coordinate of each variable
	ends  []axisPos // the far edges of the boxes, which the lines stay about
	box   []bool    // an edge of a box or a group
	order []int     // the variables as they start
	fixed bool      // the boxes keep their starting coordinates
	cons  []axisRule
	// out and in are the constraints that start and end at a variable.
	out, in func(v int) []int

	// A grid's boxes have sizes that follow from its gaps (see solveGrid): sizes
	// work them out as the boxes are placed, now is what they came to last, entry 0
	// being no size, and place is where the grid has put a variable of its own.
	sizes []func() int
	now   []int
	place map[int]func() int

	// hug are the near and far border of each group whose near one closes up to
	// what is in it.
	hug [][2]int
	// want is where a page in an order would have each line of boxes (see stand), and
	// loose says that the start keeps no distances yet, as when the boxes are placed.
	want   map[int]int
	lineOf map[int]int // which of the page's lines each of those is
	loose  bool
	// wish is where a line would rather be than in the middle of the room it has.
	wish []axisWish
}

// axisWish is a variable and the place it would rather have.
type axisWish struct {
	v  int
	at axisPos
}

func newAxisSolver(fixed bool) *axisSolver {
	return &axisSolver{fixed: fixed, sizes: []func() int{nil}, now: []int{0}, place: map[int]func() int{}, want: map[int]int{}, lineOf: map[int]int{}}
}

// axisRule says x[b] - x[a] >= d, d being base and the sizes between the two.
type axisRule struct{ a, b, d, base, sizeA, sizeB int }

func (s *axisSolver) variable(at int, box bool) axisPos {
	s.at, s.box = append(s.at, at), append(s.box, box)
	return axisPos{v: len(s.at) - 1}
}

// placed is a variable of a box edge that a grid puts where at says.
func (s *axisSolver) placed(at func() int) axisPos {
	p := s.variable(at(), true)
	s.place[p.v] = at
	return p
}

// sized is p and as much further as f says each time the boxes are placed.
func (s *axisSolver) sized(p axisPos, f func() int) axisPos {
	if base := p.size; base > 0 {
		g := f
		f = func() int { return s.now[base] + g() }
	}
	s.sizes, s.now = append(s.sizes, f), append(s.now, f())
	p.size = len(s.sizes) - 1
	return p
}

// resize works out the sizes again, and the distances that hold them, after the
// grids have placed the boxes anew.
func (s *axisSolver) resize() {
	for i := 1; i < len(s.sizes); i++ {
		s.now[i] = s.sizes[i]()
	}
	for i := range s.cons {
		c := &s.cons[i]
		c.d = c.base + s.now[c.sizeA] - s.now[c.sizeB]
	}
}

func (s *axisSolver) pos(p axisPos) int { return s.at[p.v] + p.off + s.now[p.size] }

// add keeps b at least d past a, or as far as it starts.
func (s *axisSolver) add(a, b axisPos, d int) {
	if a.v == b.v {
		return
	}
	if !s.loose {
		d = min(d, s.pos(b)-s.pos(a))
	}
	base := d - b.off + a.off
	s.cons = append(s.cons, axisRule{a.v, b.v, base + s.now[a.size] - s.now[b.size], base, a.size, b.size})
}

// solve replaces the starting coordinates by the answer. near names the lines
// that go as close as they can to what is before them (-1) or after them (1),
// being legs that reach out only to come back.
func (s *axisSolver) solve(near map[int]int) {
	if len(s.at) == 0 {
		return
	}
	lo, _ := s.least(false)
	if len(s.hug) > 0 {
		s.closeUp(lo)
	}
	s.finish(lo, near)
}

// closeUp moves the near border of every group in s.hug, which nothing but the start
// of the axis holds back, as far on as what is in the group and the lines allow,
// and what that pushes after it. Nothing else moves.
func (s *axisSolver) closeUp(lo []int) {
	free := map[int]bool{}
	for _, h := range s.hug {
		free[h[0]], free[h[1]] = true, true
	}
	hi := make([]int, len(lo))
	last := 0
	for _, v := range lo {
		last = max(last, v)
	}
	for v := range hi {
		if hi[v] = last; s.box[v] && !free[v] {
			hi[v] = lo[v]
		}
	}
	for again := true; again; {
		again = false
		for i := len(s.order) - 1; i >= 0; i-- {
			v := s.order[i]
			for _, k := range s.out(v) {
				if c := s.cons[k]; hi[v] > hi[c.b]-c.d {
					hi[v], again = hi[c.b]-c.d, true
				}
			}
		}
	}
	for _, h := range s.hug {
		lo[h[0]] = hi[h[0]]
	}
	for again := true; again; {
		again = false
		for _, v := range s.order {
			for _, k := range s.out(v) {
				if c := s.cons[k]; lo[c.b] < lo[v]+c.d {
					lo[c.b], again = lo[v]+c.d, true
				}
			}
		}
	}
}

// prepare puts the variables in the order they start in and groups the
// constraints by both their ends.
func (s *axisSolver) prepare() {
	if s.order != nil {
		return
	}
	s.order = make([]int, len(s.at))
	for i := range s.order {
		s.order[i] = i
	}
	sort.SliceStable(s.order, func(i, j int) bool { return s.at[s.order[i]] < s.at[s.order[j]] })
	s.out, s.in = s.index(func(c axisRule) int { return c.a }), s.index(func(c axisRule) int { return c.b })
}

// gridPasses is how often least goes over a picture on a grid. One whose distances
// can all be kept settles in a few.
const gridPasses = 60

// least is the answer with everything as near the start of the axis as it goes.
// With held, the variables a grid places stay where it put them. It reports
// false when there is no answer: the lines would push a held box, or the sizes
// have changed since the start and the distances now push each other for ever.
func (s *axisSolver) least(held bool) ([]int, bool) {
	s.prepare()
	lo := make([]int, len(s.at))
	if s.fixed {
		first := s.at[s.order[0]]
		for v := range lo {
			if lo[v] = first; s.box[v] {
				lo[v] = s.at[v]
			}
		}
	}
	if held {
		for v, at := range s.place {
			lo[v] = at()
		}
	}
	// Only sizes that have changed can leave no answer, and then it takes for ever.
	passes := math.MaxInt
	if len(s.place) > 0 {
		passes = gridPasses
	}
	// With the boxes held where they start the constraints between them still
	// hold, so this moves lines only.
	for again := true; again; passes-- {
		if again = false; passes == 0 {
			return lo, false
		}
		for _, v := range s.order {
			for _, k := range s.out(v) {
				if c := s.cons[k]; lo[c.b] < lo[v]+c.d {
					if lo[c.b], again = lo[v]+c.d, true; held && s.place[c.b] != nil {
						return lo, false
					}
				}
			}
		}
	}
	return lo, true
}

// finish turns the least answer into the final one, the boxes where it has them
// and the lines in the middle of the room that leaves.
func (s *axisSolver) finish(lo []int, near map[int]int) {
	n, order, out, in := len(s.at), s.order, s.out, s.in
	hi, last := make([]int, n), lo[0]
	for _, v := range lo {
		last = max(last, v)
	}
	for _, e := range s.ends {
		last = max(last, lo[e.v]+e.off+s.now[e.size])
	}
	if s.fixed {
		last = max(last, s.at[order[n-1]])
	}
	for v := range hi {
		if hi[v] = last; s.box[v] {
			hi[v] = lo[v]
		}
	}
	for again := true; again; {
		again = false
		for i := n - 1; i >= 0; i-- {
			v := order[i]
			for _, k := range out(v) {
				if c := s.cons[k]; hi[v] > hi[c.b]-c.d {
					hi[v], again = hi[c.b]-c.d, true
				}
			}
		}
	}
	for v := range s.at {
		// The mean of two answers is an answer, whole numbers and all.
		s.at[v] = (lo[v] + hi[v]) >> 1
	}
	pull := func(v int) {
		from, to := lo[v], hi[v]
		for _, k := range in(v) {
			from = max(from, s.at[s.cons[k].a]+s.cons[k].d)
		}
		for _, k := range out(v) {
			to = min(to, s.at[s.cons[k].b]-s.cons[k].d)
		}
		if from > to {
			return
		}
		if near[v] < 0 {
			s.at[v] = from
		} else {
			s.at[v] = to
		}
	}
	for i := range order {
		if v := order[i]; near[v] < 0 {
			pull(v)
		}
		if v := order[n-1-i]; near[v] > 0 {
			pull(v)
		}
	}
	for _, w := range s.wish {
		from, to := lo[w.v], hi[w.v]
		for _, k := range in(w.v) {
			from = max(from, s.at[s.cons[k].a]+s.cons[k].d)
		}
		for _, k := range out(w.v) {
			to = min(to, s.at[s.cons[k].b]-s.cons[k].d)
		}
		if from <= to {
			s.at[w.v] = min(max(s.pos(w.at), from), to)
		}
	}
}

// index groups the constraints by the variable key picks.
func (s *axisSolver) index(key func(axisRule) int) func(v int) []int {
	start := make([]int, len(s.at)+1)
	for _, c := range s.cons {
		start[key(c)+1]++
	}
	for i := 1; i < len(start); i++ {
		start[i] += start[i-1]
	}
	list, fill := make([]int, len(s.cons)), append([]int(nil), start...)
	for i, c := range s.cons {
		list[fill[key(c)]] = i
		fill[key(c)]++
	}
	return func(v int) []int { return list[start[v]:start[v+1]] }
}
