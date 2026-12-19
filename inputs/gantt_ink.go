package inputs

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ganttRowInk is what one visible row draws in the timeline.
type ganttRowInk struct {
	cell render.Rect
	// shape is the bar, diamond or bracket; label the text beside it. Either is
	// empty when the row draws none.
	shape, label render.Rect
}

// ganttInk is what the timeline has on it when the overlay paints: the rows'
// bars and labels, then the arrows and marker chips as they are added. The
// overlay reads it to keep off what is there.
type ganttInk struct {
	// rows maps an index of Tree.visible to its ink; only rows in view are in it.
	rows map[int]ganttRowInk
	// order lists the keys of rows from the top down.
	order []int
	paths [][]render.Point
	chips []render.Rect
}

// ganttInkOf collects the ink of the rows in view, for a timeline column at
// baseX, w wide. A cell a host built itself, not a GanttBar, adds none.
func (tt *Tree) ganttInkOf(baseX, w int) *ganttInk {
	ink := &ganttInk{rows: map[int]ganttRowInk{}}
	b := tt.Bounds()
	top := tt.bodyTop()
	for i, n := range tt.visible {
		cell := render.Rect{X: baseX, Y: top + tt.rowYOf(i), W: w, H: tt.rowHOf(i)}
		if n == nil || cell.Bottom() <= b.Y || cell.Y >= b.Bottom() {
			continue
		}
		row := ganttRowInk{cell: cell}
		if bar, ok := tt.cellFor(n, tt.TimelineCol).(*GanttBar); ok {
			row.shape, row.label = bar.inkIn(cell)
		}
		ink.rows[i] = row
		ink.order = append(ink.order, i)
	}
	return ink
}

// arrow is the path of a dependency arrow from the end of row from's bar to the
// start of another's. It is the plain elbow, out to the right and over to the
// target half way, unless that runs through a label beside a bar: then the
// elbow's upright moves, and failing that the arrow leaves from the bottom of
// the bar (the top, for a target above) near its end, which is clear of a label
// after the bar. The path through the fewest labels wins, the plain elbow first.
func (k *ganttInk) arrow(from int, a, b render.Point) []render.Point {
	elbow := func(x int) []render.Point {
		return []render.Point{a, {X: x, Y: a.Y}, {X: x, Y: b.Y}, b}
	}
	best := elbow(max((a.X+b.X)/2, a.X+4))
	cost := k.labelsOn(best)
	try := func(p []render.Point) {
		if cost > 0 {
			if c := k.labelsOn(p); c < cost {
				best, cost = p, c
			}
		}
	}
	if cost == 0 {
		return best
	}
	step := theme.Active().Tokens.Space(ganttArrowStepUnits)
	for x := a.X + step; x <= b.X-2*step; x += step {
		try(elbow(x))
	}
	row, ok := k.rows[from]
	if !ok || row.shape.IsEmpty() {
		return best
	}
	// Leave the bar a little before its end, but never before its middle.
	x := max(a.X-step, row.shape.X+row.shape.W/2)
	y, edge := row.shape.Bottom(), row.cell.Bottom()
	if b.Y < a.Y {
		y, edge = row.shape.Y, row.cell.Y
	}
	if x <= b.X-2*step {
		try([]render.Point{{X: x, Y: y}, {X: x, Y: b.Y}, b})
	} else {
		// The target starts before this bar ends: go back along the line
		// between the rows and come at the target from its left.
		in := b.X - 2*step
		try([]render.Point{{X: x, Y: y}, {X: x, Y: edge}, {X: in, Y: edge}, {X: in, Y: b.Y}, b})
	}
	return best
}

// ganttArrowStepUnits is, in Space units, how far from the end of its bar an
// arrow leaves the bar's bottom, and the step its upright moves by.
const ganttArrowStepUnits = 1.5

// labelsOn counts the labels beside bars that path runs through.
func (k *ganttInk) labelsOn(path []render.Point) int {
	n := 0
	for _, i := range k.order {
		if pathMeets(path, k.rows[i].label) {
			n++
		}
	}
	return n
}

// chip places a marker's label chip of the given size beside its line at x, gap
// from the line and from the top of a row.
func (k *ganttInk) chip(x, top, gap int, size render.Size, bounds render.Rect) render.Rect {
	best := render.Rect{X: x + gap, Y: top + gap, W: size.W, H: size.H}
	if best.Right() > bounds.Right() {
		best.X = x - gap - size.W
	}
	cost := k.covered(best)
	for _, i := range k.order {
		cell := k.rows[i].cell
		if cell.Y < top || cell.Y+gap+size.H > bounds.Bottom() {
			continue
		}
		for _, cx := range [2]int{x + gap, x - gap - size.W} {
			c := render.Rect{X: cx, Y: cell.Y + gap, W: size.W, H: size.H}
			if cost == 0 {
				return best
			}
			if c.X < cell.X || c.Right() > bounds.Right() {
				continue
			}
			if over := k.covered(c); over < cost {
				best, cost = c, over
			}
		}
	}
	return best
}

// covered is how much of what is drawn a chip at c would hide, in pixels.
func (k *ganttInk) covered(c render.Rect) int {
	n := 0
	hide := func(r render.Rect) {
		o := c.Intersect(r)
		if !o.IsEmpty() {
			n += o.W * o.H
		}
	}
	for _, i := range k.order {
		hide(k.rows[i].shape)
		hide(k.rows[i].label)
	}
	for _, r := range k.chips {
		hide(r)
	}
	for _, p := range k.paths {
		for s := 0; s+1 < len(p); s++ {
			hide(legBox(p[s], p[s+1]))
		}
	}
	return n
}

// pathMeets reports whether a path of level and upright legs runs through r.
func pathMeets(path []render.Point, r render.Rect) bool {
	if r.IsEmpty() {
		return false
	}
	for s := 0; s+1 < len(path); s++ {
		if legBox(path[s], path[s+1]).Overlaps(r) {
			return true
		}
	}
	return false
}

// legBox is the pixels a level or upright leg covers.
func legBox(p, q render.Point) render.Rect {
	x0, x1, y0, y1 := min(p.X, q.X), max(p.X, q.X), min(p.Y, q.Y), max(p.Y, q.Y)
	return render.Rect{X: x0, Y: y0, W: x1 - x0 + 1, H: y1 - y0 + 1}
}
