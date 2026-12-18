package view

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// routeLattice is the third way the boxes of a page can stand: on columns and rows
// that the whole page shares, across its groups. A box stands on one column and
// one row with a point of its own (routeBox.mid) on the two lines, so two boxes
// on one row are joined by a level line whatever their sizes are, and a group is
// drawn round what is in it wherever that stands.
//
// The kind of diagram says which line every box is on, and has to see to it that
// nothing stands between the members of a group that is not one of them, and that
// no two boxes share a place. The router then sets every distance: the lines go
// as near each other as the boxes, the lines between them and their labels allow.
//
// **invariant:** the order of the columns and of the rows never changes, and each
// keeps everything that stands on it in line.
type routeLattice struct {
	// least is the least distance between a column (axis 0) or a row (axis 1) and
	// the one before it; the first entry of each counts for nothing.
	least [2][]int

	// at is where the lines are, and the members of every group that has some, in
	// the order of the boxes.
	at     [2][]int
	groups []*routeBox
	leaves []*routeBox
	// before are the siblings of which the first stands before the second on an
	// axis and has to be kept apart from it there.
	before [2][][2]*routeBox
}

// lines is the stretch of columns or rows that it takes.
func (it *routeBox) lines(axis int) routeSpan { return routeSpan{it.from[axis], it.upto[axis]} }

// startLattice works out what does not change from round to round: which boxes
// have to stay apart on which axis. Two siblings that share a row are kept apart
// across, all others down the page, and so are two that share neither.
func (r *router) startLattice() {
	t := r.page.lattice
	var fill func(k *routeBox)
	fill = func(k *routeBox) {
		for i, m := range k.kids {
			if len(m.kids) == 0 {
				t.leaves = append(t.leaves, m)
				m.from, m.upto = m.on, m.on
			} else {
				t.groups = append(t.groups, m)
				fill(m)
			}
			for axis := range 2 {
				if i == 0 {
					k.from[axis], k.upto[axis] = m.from[axis], m.upto[axis]
				}
				k.from[axis], k.upto[axis] = min(k.from[axis], m.from[axis]), max(k.upto[axis], m.upto[axis])
			}
		}
		for i, a := range k.kids {
			for _, b := range k.kids[i+1:] {
				axis := 1
				if a.from[1] <= b.upto[1] && b.from[1] <= a.upto[1] {
					axis = 0
				}
				if b.upto[axis] < a.from[axis] {
					t.before[axis] = append(t.before[axis], [2]*routeBox{b, a})
				} else {
					t.before[axis] = append(t.before[axis], [2]*routeBox{a, b})
				}
			}
		}
	}
	fill(r.page)
	for axis := range t.at {
		t.at[axis] = make([]int, len(t.least[axis]))
	}
}

// gapOf is the least gap between two siblings along axis.
func (s routeSep) gapOf(axis int) int {
	if axis == 0 {
		return s.gx
	}
	return s.gy
}

// headOf is what the heading of group g takes before its members along axis.
func (g *routeBox) headOf(axis int, sep routeSep) int {
	if axis == 1 && g.h > 0 {
		return g.h + sep.head
	}
	return 0
}

// placeLattice puts the lines as near each other as they go with gaps of at least
// gx and gy between siblings and inner more than its padding inside every group,
// and the boxes on them.
func (r *router) placeLattice(gx, gy, inner int) {
	for axis, gap := range [2]int{gx, gy} {
		r.layLattice(axis, gap, r.page.lattice.least[axis], func(g *routeBox) (before, after int) { return inner, inner })
	}
	r.placeHeadings()
}

// layLattice places everything on axis: each line at least its entry of least past
// the one before, siblings at least gap apart, and each group with as much room
// inside its border as room says, beyond its padding and heading, before its
// members and after them. Every line lies on a track.
func (r *router) layLattice(axis, gap int, least []int, room func(g *routeBox) (before, after int)) {
	t, sep, at := r.page.lattice, r.sep, r.page.lattice.at[axis]
	before, after := map[*routeBox]int{}, map[*routeBox]int{}
	for _, g := range t.groups {
		b, a := room(g)
		before[g], after[g] = sep.pad+g.headOf(axis, sep)+b, sep.pad+a
	}
	// lead is the room a box takes before its first line, at the most.
	lead := map[*routeBox]int{}
	for _, it := range t.leaves {
		lead[it] = it.mid[axis]
	}
	for i := len(t.groups) - 1; i >= 0; i-- { // the members of a group before it
		g := t.groups[i]
		for _, m := range g.kids {
			lead[g] = max(lead[g], lead[m])
		}
		lead[g] += before[g]
	}
	// far is where a box ends whose lines are all placed.
	ends := map[*routeBox]int{}
	var far func(it *routeBox) int
	far = func(it *routeBox) int {
		if len(it.kids) == 0 {
			return at[it.on[axis]] - it.mid[axis] + it.sizeOn(axis)
		}
		e, ok := ends[it]
		if !ok {
			e = at[it.from[axis]]
			for _, m := range it.kids {
				e = max(e, far(m))
			}
			e += after[it]
			if axis == 0 { // a heading wider than the members
				start := at[it.from[axis]] - lead[it] + sep.pad
				if it.aside {
					start = at[it.past.on[axis]] + it.pastBy
				}
				e = max(e, start+it.w+sep.pad)
			}
			ends[it] = e
		}
		return e
	}
	starts := make([][][2]*routeBox, len(at))
	for _, p := range t.before[axis] {
		starts[p[1].from[axis]] = append(starts[p[1].from[axis]], p)
	}
	for j := range at {
		if at[j] = 0; j == 0 {
			continue
		}
		at[j] = at[j-1] + least[j]
		for _, p := range starts[j] {
			at[j] = max(at[j], far(p[0])+gap+lead[p[1]])
		}
		at[j] = -floorTo(-at[j], sep.step)
	}
	for _, it := range t.leaves {
		it.setOn(axis, at[it.on[axis]]-it.mid[axis], it.sizeOn(axis))
	}
	for i := len(t.groups) - 1; i >= 0; i-- {
		g := t.groups[i]
		lo := math.MaxInt
		for _, m := range g.kids {
			lo = min(lo, extent(m.rect, axis).lo)
		}
		lo -= before[g]
		g.setOn(axis, lo, far(g)-lo)
	}
}

// asideLines is the most lines a picture may have for the headings to be tried in both
// their places.
const asideLines = 80

// tryAside moves the heading of every group that has a place for it past a line out
// of the way, one at a time, and keeps each that makes the picture better.
func (r *router) tryAside() {
	if len(r.lines) > asideLines {
		return
	}
	var best *routeAnswer
	for _, g := range r.page.lattice.groups {
		if g.past == nil {
			continue
		}
		if best == nil {
			best = r.answer()
			best.cost += r.askew()
		}
		g.aside, r.first, r.inward = true, nil, false
		r.run(nil)
		if a := r.answer(); a.cost+r.askew() < best.cost {
			best = a
			best.cost += r.askew()
			continue
		}
		g.aside = false
		best.restore(r)
	}
}

// askewCost is the price of a straight line per unit it is off the column or row
// of the box it leaves.
const askewCost = 4

// askew is what the straight lines off the middle of their boxes cost.
func (r *router) askew() (c int) {
	for _, l := range r.lines {
		if len(l.pts) != 2 || l.from.group {
			continue
		}
		axis := 1 - l.leg(0)
		c += askewCost * abs(coord(l.pts[0], axis)-extent(l.from.rect, axis).lo-l.from.mid[axis])
	}
	return c
}

// sizeOn is the size a box needs along axis.
func (it *routeBox) sizeOn(axis int) int {
	if axis == 0 {
		return it.w
	}
	return it.h
}

func (it *routeBox) setOn(axis, lo, size int) {
	if axis == 0 {
		it.rect.X, it.rect.W = lo, size
	} else {
		it.rect.Y, it.rect.H = lo, size
	}
}

func (r *router) placeHeadings() {
	for _, it := range r.page.lattice.groups {
		it.title = render.Rect{X: it.rect.X + r.sep.pad, Y: it.rect.Y + r.sep.pad, W: it.w, H: it.h}
		if it.aside {
			it.title.X = it.past.rect.X + it.past.mid[0] + it.pastBy
		}
	}
}

// openLattice moves the lines of the last answer apart, by across and down more
// than they are, and the borders and headings of the groups away from their members
// where there is not room for a line between them.
func (r *router) openLattice(across, down int) {
	t, sep := r.page.lattice, r.sep
	for axis, by := range [2]int{across, down} {
		was := make([]int, len(t.at[axis]))
		for _, it := range t.leaves {
			was[it.on[axis]] = extent(it.rect, axis).lo + it.mid[axis]
		}
		least := make([]int, len(was))
		for j := 1; j < len(was); j++ {
			least[j] = was[j] - was[j-1] + by
		}
		room := map[*routeBox][2]int{}
		for _, g := range t.groups {
			e := extent(g.rect, axis)
			lo, hi := math.MaxInt, math.MinInt
			for _, m := range g.kids {
				o := extent(m.rect, axis)
				lo, hi = min(lo, o.lo), max(hi, o.hi)
			}
			b, a := lo-e.lo-sep.pad-g.headOf(axis, sep), e.hi-hi-sep.pad
			if by > 0 && r.inward {
				b, a = b+sep.step, a+sep.step
			}
			if by > 0 && g.headOf(axis, sep) > 0 {
				// A line out of the top of a member turns under the heading.
				b = max(b, 3*sep.step)
			}
			room[g] = [2]int{b, a}
		}
		r.layLattice(axis, sep.gapOf(axis), least, func(g *routeBox) (before, after int) { return room[g][0], room[g][1] })
	}
	r.placeHeadings()
}

// latticeVariables makes the variables of a page on a lattice: one for each line,
// which every box on it is tied to, and two for each group. A group's near
// border is held back by nothing but its members, so it closes up to them
// (axisSolver.hug).
func (r *router) latticeVariables(s *axisSolver, axis int) {
	t, sep := r.page.lattice, r.sep
	at := make([]axisPos, len(t.at[axis]))
	for _, it := range t.leaves {
		at[it.on[axis]] = axisPos{v: -1, off: extent(it.rect, axis).lo + it.mid[axis]}
	}
	for j := range at {
		if at[j] = s.variable(at[j].off, true); j > 0 {
			s.add(at[j-1], at[j], t.least[axis][j])
		}
	}
	for _, it := range t.leaves {
		it.lo[axis] = at[it.on[axis]].plus(-it.mid[axis])
		it.hi[axis] = it.lo[axis].plus(it.sizeOn(axis))
	}
	for _, g := range t.groups {
		e := extent(g.rect, axis)
		g.lo[axis], g.hi[axis] = s.variable(e.lo, true), s.variable(e.hi, true)
		s.hug = append(s.hug, [2]int{g.lo[axis].v, g.hi[axis].v})
		if axis == 0 {
			if !g.aside {
				s.add(g.lo[axis].plus(sep.pad+g.w), g.hi[axis], sep.pad)
			}
		}
	}
	for _, g := range t.groups {
		if axis == 0 && g.aside {
			s.add(g.headingLo(axis, sep).plus(g.w), g.hi[axis], sep.pad)
		}
		for _, m := range g.kids {
			s.add(g.lo[axis].plus(sep.pad+g.headOf(axis, sep)), m.lo[axis], 0)
			s.add(m.hi[axis], g.hi[axis], sep.pad)
		}
	}
	for _, p := range t.before[axis] {
		s.add(p[0].hi[axis], p[1].lo[axis], sep.gapOf(axis))
	}
}
