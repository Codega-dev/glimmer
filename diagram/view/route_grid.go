package view

import "github.com/ricochet2200/glimmer/render"

// routeGrid is the arrangement of a group's members in the cells of columns and
// rows. Given the gaps, everything else about it follows (measure and spread):
//
//   - the columns are all one width, wide enough for the widest member in them, a
//     member that spans n columns needing n of them and the gaps between;
//   - a row is as tall as its tallest member, and a row with none as the tallest
//     row of the group;
//   - a member fills its cell, unless the cell names a size for it, and then it
//     stands in the middle;
//   - a group in a cell larger than it needs shares the rest out among its own
//     columns and rows, a unit at a time to the first ones;
//   - the padding round the members of a group is the same on every side.
//
// So a grid keeps its promises whatever the gaps are, and the gaps are all the
// router ever sets: one for a whole column boundary, one for a whole row
// boundary, and one under the heading, which is a row boundary too.
//
// **invariant:** gapX has one entry less than cols, gapY one entry per row, the
// first being the gap under the heading and nothing without one.
type routeGrid struct {
	cols, rows int
	cells      []routeCell
	minW, minH int // the least a column and a row with nothing in it are

	gapX, gapY []int

	// What spread made of them: where each column and row starts, and its size.
	x, y       []int
	colW, rowH []int

	needW int   // the width the members ask of every column
	needH []int // and the height of each row

	at [2][]axisPos // the starts of the columns and rows for the solver, by axis
}

// routeCell is a place on a grid, span columns wide. box is nil when it is empty.
type routeCell struct {
	row, col, span int
	box            *routeBox
	// own, when not zero, is the size box keeps in the middle of the cell.
	own [2]int
}

// newRouteGrid is a grid of that many columns and rows with every gap the least
// there is. heading says whether the group has one.
func newRouteGrid(cols, rows int, sep routeSep, heading bool) *routeGrid {
	g := &routeGrid{cols: cols, rows: rows, gapX: make([]int, max(cols-1, 0)), gapY: make([]int, rows),
		x: make([]int, cols), y: make([]int, rows), needH: make([]int, rows)}
	for j := range g.gapX {
		g.gapX[j] = sep.gx
	}
	for i := range g.gapY {
		if g.gapY[i] = sep.gy; i == 0 {
			g.gapY[i] = 0
			if heading {
				g.gapY[i] = sep.head
			}
		}
	}
	return g
}

// starts and sizes are the columns (axis 0) or the rows (axis 1) as they are
// placed.
func (g *routeGrid) starts(axis int) []int {
	if axis == 0 {
		return g.x
	}
	return g.y
}

func (g *routeGrid) sizes(axis int) []int {
	if axis == 0 {
		return g.colW
	}
	return g.rowH
}

// gridPad is the padding of k: none for the page.
func (k *routeBox) gridPad(sep routeSep) int {
	if k.parent == nil {
		return 0
	}
	return sep.pad
}

// sum adds up some sizes.
func sum(v []int) (n int) {
	for _, x := range v {
		n += x
	}
	return n
}

// ceilDiv is a/b rounded up, for b > 0.
func ceilDiv(a, b int) int {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}

// share divides total into n parts that differ by at most one, the larger first.
func share(total, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = total / n
		if i < total%n {
			out[i]++
		}
	}
	return out
}

// measure works out the columns and rows k and the groups in it need at their
// gaps, and returns the size of k.
func (k *routeBox) measure(sep routeSep) (w, h int) {
	g := k.grid
	if g == nil {
		return max(k.w, 1), max(k.h, 1)
	}
	g.needW = 0
	clear(g.needH)
	for _, c := range g.cells {
		if c.box == nil {
			continue
		}
		bw, bh := c.box.measure(sep)
		g.needW = max(g.needW, ceilDiv(bw-sum(g.gapX[c.col:c.col+c.span-1]), c.span))
		g.needH[c.row] = max(g.needH[c.row], bh)
	}
	tallest := 0
	for _, v := range g.needH {
		tallest = max(tallest, v)
	}
	if tallest == 0 {
		tallest = g.minH
	}
	for i, v := range g.needH {
		if v == 0 {
			g.needH[i] = tallest
		}
	}
	g.needW = max(g.needW, g.minW)
	pad := k.gridPad(sep)
	w = 2*pad + max(g.cols*g.needW+sum(g.gapX), k.w)
	return w, 2*pad + k.h + sum(g.gapY) + sum(g.needH)
}

// spread gives k the rectangle r, at least as large as it needs, and its members
// their places in it. It follows measure.
func (k *routeBox) spread(r render.Rect, sep routeSep) {
	k.rect = r
	g := k.grid
	if g == nil {
		if k.ports != nil {
			k.spans = k.ports(r.W, r.H)
		}
		return
	}
	pad := k.gridPad(sep)
	k.title = render.Rect{X: r.X + pad, Y: r.Y + pad, W: k.w, H: k.h}
	k.setBorderPorts(sep)
	g.colW = share(max(r.W-2*pad-sum(g.gapX), 0), g.cols)
	for j, at := 0, r.X+pad; j < g.cols; j++ {
		g.colW[j] = max(g.colW[j], g.needW)
		if j > 0 {
			at += g.colW[j-1] + g.gapX[j-1]
		}
		g.x[j] = at
	}
	g.rowH = share(max(r.H-2*pad-k.h-sum(g.gapY)-sum(g.needH), 0), g.rows)
	for i, at := 0, r.Y+pad+k.h; i < g.rows; i++ {
		g.rowH[i] += g.needH[i]
		at += g.gapY[i]
		g.y[i] = at
		at += g.rowH[i]
	}
	for _, c := range g.cells {
		if c.box == nil {
			continue
		}
		b := g.cell(c)
		if c.own != [2]int{} {
			b = render.Rect{X: b.X + (b.W-c.own[0])/2, Y: b.Y + (b.H-c.own[1])/2, W: c.own[0], H: c.own[1]}
		}
		c.box.spread(b, sep)
	}
}

// cell is the rectangle of c as the grid is placed.
func (g *routeGrid) cell(c routeCell) render.Rect {
	last := c.col + c.span - 1
	return render.Rect{X: g.x[c.col], Y: g.y[c.row], W: g.x[last] + g.colW[last] - g.x[c.col], H: g.rowH[c.row]}
}

// placeGrid puts everything under page, which has a grid, at the gaps the grids
// hold, from (x, y) on.
func placeGrid(page *routeBox, x, y int, sep routeSep) {
	w, h := page.measure(sep)
	page.spread(render.Rect{X: x, Y: y, W: w, H: h}, sep)
}

// alignGrid widens the gaps of k and of the groups in it until a column and a row
// start at the same place between two tracks as the one before, so that the first
// port of every box can lie on a track. (A group that is stretched may be off.)
func (k *routeBox) alignGrid(sep routeSep) {
	g := k.grid
	for _, c := range g.cells {
		if c.box != nil && c.box.grid != nil {
			c.box.alignGrid(sep)
		}
	}
	up := func(gap *int, beside int) {
		*gap += -floorTo(-(*gap+beside), sep.step) - (*gap + beside)
	}
	for range 2 { // the columns follow the gaps that members span
		k.measure(sep)
		for j := range g.gapX {
			up(&g.gapX[j], g.needW)
		}
	}
	for i := range g.gapY {
		if i > 0 {
			up(&g.gapY[i], g.needH[i-1])
		} else if k.h > 0 {
			up(&g.gapY[0], sep.pad+k.h)
		}
	}
}

// gridGaps is every gap of the grids on an axis, in the order of the groups, with
// the place the page starts at before them.
func (r *router) gridGaps(axis int) []int {
	out := []int{extent(r.page.rect, axis).lo}
	for _, g := range r.grids {
		if axis == 0 {
			out = append(out, g.gapX...)
		} else {
			out = append(out, g.gapY...)
		}
	}
	return out
}

// setGridGaps is the opposite of gridGaps, and places the boxes.
func (r *router) setGridGaps(axis int, gaps []int) {
	x, y := r.page.rect.X, r.page.rect.Y
	if axis == 0 {
		x = gaps[0]
	} else {
		y = gaps[0]
	}
	at := 1
	for _, g := range r.grids {
		v := g.gapX
		if axis == 1 {
			v = g.gapY
		}
		at += copy(v, gaps[at:])
	}
	placeGrid(r.page, x, y, r.sep)
}

// gridVariables makes the variables of a page with a grid on axis: one for the
// page's start, one for each column or row after it. A box has none of its own:
// its edges are tied to the columns and rows it stands in, at the distances the
// last placement gave them.
func (r *router) gridVariables(s *axisSolver, axis int) {
	var fill func(k *routeBox, lo axisPos)
	fill = func(k *routeBox, lo axisPos) {
		g, sep := k.grid, r.sep
		least, heading := sep.gx, axis == 1 && k.h > 0
		if axis == 1 {
			least = sep.gy
		}
		at := make([]axisPos, len(g.starts(axis)))
		for j := range at {
			if at[j] = lo.plus(k.gridPad(sep)); j == 0 && !heading {
				continue
			}
			before, d := at[j].plus(k.h), sep.head
			if at[j] = s.placed(func() int { return g.starts(axis)[j] }); j > 0 {
				before, d = s.sized(at[j-1], func() int { return g.sizes(axis)[j-1] }), least
			}
			s.add(before, at[j], d)
		}
		g.at[axis] = at
		for _, c := range g.cells {
			it, first, last := c.box, c.col, c.col+c.span-1
			if it == nil {
				continue
			}
			if axis == 1 {
				first, last = c.row, c.row
			}
			it.lo[axis] = at[first]
			if c.own != [2]int{} {
				it.lo[axis] = s.sized(at[first], func() int { return extent(it.rect, axis).lo - g.starts(axis)[first] })
			}
			it.hi[axis] = s.sized(at[last], func() int { return extent(it.rect, axis).hi - g.starts(axis)[last] })
			if it.group {
				fill(it, it.lo[axis])
			}
		}
	}
	fill(r.page, s.placed(func() int { return extent(r.page.rect, axis).lo }))
}

// solvedGaps reads the gaps of every grid on axis out of an answer of s.
func (r *router) solvedGaps(s *axisSolver, lo []int, axis int) []int {
	pos := func(p axisPos) int { return lo[p.v] + p.off + s.now[p.size] }
	var out []int
	r.eachGrid(func(k *routeBox) {
		g := k.grid
		at := g.at[axis]
		if k == r.page {
			out = append(out, pos(at[0])) // the page has no padding and no heading
		}
		if axis == 1 {
			head := 0
			if k.h > 0 {
				head = pos(at[0]) - pos(k.lo[axis]) - k.gridPad(r.sep) - k.h
			}
			out = append(out, head)
		}
		for j := 1; j < len(at); j++ {
			out = append(out, pos(at[j])-pos(at[j-1])-g.sizes(axis)[j-1])
		}
	})
	return out
}

// eachGrid calls f with the page and every group in it, a group before its members.
func (r *router) eachGrid(f func(k *routeBox)) {
	f(r.page)
	for _, it := range r.items {
		if it.grid != nil {
			f(it)
		}
	}
}

// gridTries is how often the gaps of the grids are worked out from the sizes the
// last ones gave.
const gridTries = 6

// solveGrid is solve for a picture on a grid. The distances between columns that
// are equal, fill their group and hold groups of their own are not differences of
// two coordinates, so the solver does not decide sizes. It proposes gaps for the
// sizes the columns have, the grids say what sizes those gaps make, and so on
// until the lines have their distances in what the grids made of the gaps. When
// the lines cannot follow (a straight line between two boxes that no longer face
// each other), the gaps go back towards the ones the lines were routed in, where
// everything fits, as far as they must.
func (r *router) solveGrid(s *axisSolver, axis int, near map[int]int) {
	from := r.gridGaps(axis)
	first := s.at[0]
	for _, v := range s.at {
		first = min(first, v)
	}
	from[0] -= first // an answer starts at 0
	lo, _ := s.least(false)
	var gaps, best, bestLo []int
	for range gridTries {
		next := r.solvedGaps(s, lo, axis)
		if gaps != nil && equalInts(next, gaps) {
			break
		}
		gaps = next
		r.setGridGaps(axis, gaps)
		s.resize()
		if at, ok := s.least(true); ok && (best == nil || r.shorter(gaps, best, axis)) {
			best, bestLo = gaps, at
		}
		var ok bool
		if lo, ok = s.least(false); !ok {
			break
		}
	}
	for k := 1; best == nil; k++ {
		back := make([]int, len(gaps))
		for i := range back {
			back[i] = gaps[i] + ceilDiv((from[i]-gaps[i])*k, 8)
			if from[i] < gaps[i] {
				back[i] = gaps[i] - (gaps[i]-from[i])*k/8
			}
		}
		r.setGridGaps(axis, back)
		s.resize()
		if at, ok := s.least(true); ok || k >= 8 {
			best, bestLo = back, at
		}
	}
	r.setGridGaps(axis, best)
	s.resize()
	s.finish(bestLo, near)
}

// shorter reports whether gaps a make a smaller page than gaps b. It leaves the
// boxes at a.
func (r *router) shorter(a, b []int, axis int) bool {
	size := func(gaps []int) int {
		r.setGridGaps(axis, gaps)
		return extent(r.page.rect, axis).hi
	}
	was := size(b)
	return size(a) < was
}

func equalInts(a, b []int) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return len(a) == len(b)
}

// startingGridGaps makes every gap of every grid wide enough for the widest
// labels, room more, and the labels of several lines between two neighbours one
// after the other. pairs counts the lines between two boxes, either way.
func (r *router) startingGridGaps(gx, gy, w, h int, pairs map[[2]*routeBox]int) {
	r.eachGrid(func(k *routeBox) {
		g := k.grid
		for j := range g.gapX {
			g.gapX[j] = gx
		}
		for i := range g.gapY {
			if i > 0 {
				g.gapY[i] = gy
			} else if k.h > 0 {
				g.gapY[0] = max(r.sep.head, h+r.sep.labelTitle+r.sep.labelBox+2*r.sep.step)
			}
		}
		for i, a := range g.cells {
			for _, b := range g.cells[i+1:] {
				n := min(pairs[[2]*routeBox{a.box, b.box}]-1, 2)
				if a.box == nil || b.box == nil || n < 1 {
					continue
				}
				if a.row == b.row && a.col+a.span == b.col {
					g.gapX[b.col-1] = max(g.gapX[b.col-1], gx+n*(w+r.sep.labelLabel))
				}
				if a.row+1 == b.row {
					g.gapY[b.row] = max(g.gapY[b.row], gy+n*(h+r.sep.labelLabel))
				}
			}
		}
	})
}
