package view

import "sort"

// c4Pos is a coordinate tied to a variable of a c4Solver.
type c4Pos struct{ v, off int }

// plus is the position d units further on.
func (p c4Pos) plus(d int) c4Pos { return c4Pos{p.v, p.off + d} }

// c4Solver finds coordinates on one axis. It starts from a layout where
// everything has room, takes the distances each pair of neighbours must keep,
// and gives back the closest layout that keeps them: the boxes as near the
// start of the axis as they go, and each line in the middle of the room that
// leaves it.
//
// **invariant:** the starting layout meets every constraint (add lowers a
// distance the start does not have), so there is always an answer and no cycle
// of constraints pushes for ever.
type c4Solver struct {
	at    []int   // the starting coordinate of each variable
	ends  []c4Pos // the far edges of the boxes, which the lines stay about
	box   []bool  // an edge of a card or a boundary
	fixed bool    // the boxes keep their starting coordinates
	cons  []c4Con
}

// c4Con says x[b] - x[a] >= d.
type c4Con struct{ a, b, d int }

func (s *c4Solver) variable(at int, box bool) c4Pos {
	s.at, s.box = append(s.at, at), append(s.box, box)
	return c4Pos{len(s.at) - 1, 0}
}

func (s *c4Solver) pos(p c4Pos) int { return s.at[p.v] + p.off }

// add keeps b at least d past a, or as far as it starts.
func (s *c4Solver) add(a, b c4Pos, d int) {
	if a.v == b.v {
		return
	}
	d = min(d, s.pos(b)-s.pos(a))
	s.cons = append(s.cons, c4Con{a.v, b.v, d - b.off + a.off})
}

// solve replaces the starting coordinates by the answer. near names the lines
// that go as close as they can to what is before them (-1) or after them (1),
// being legs that reach out only to come back.
func (s *c4Solver) solve(near map[int]int) {
	n := len(s.at)
	if n == 0 {
		return
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return s.at[order[i]] < s.at[order[j]] })
	out, in := s.index(func(c c4Con) int { return c.a }), s.index(func(c c4Con) int { return c.b })
	lo := make([]int, n)
	least := func() {
		for again := true; again; {
			again = false
			for _, v := range order {
				for _, k := range out(v) {
					if c := s.cons[k]; lo[c.b] < lo[v]+c.d {
						lo[c.b], again = lo[v]+c.d, true
					}
				}
			}
		}
	}
	if s.fixed {
		first := s.at[order[0]]
		for v := range lo {
			if lo[v] = first; s.box[v] {
				lo[v] = s.at[v]
			}
		}
	}
	// With the boxes held where they start the constraints between them still
	// hold, so this moves lines only.
	least()
	hi, last := make([]int, n), lo[0]
	for _, v := range lo {
		last = max(last, v)
	}
	for _, e := range s.ends {
		last = max(last, lo[e.v]+e.off)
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
}

// index groups the constraints by the variable key picks.
func (s *c4Solver) index(key func(c4Con) int) func(v int) []int {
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
