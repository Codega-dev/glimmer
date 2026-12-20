package view

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// routeSep is every distance the boxes and lines of a diagram keep, in world
// units.
type routeSep struct {
	step   int // between two lines side by side, and the pitch of the tracks
	box    int // from a line to a box beside it, and the straight stub at a box's side
	title  int // from a line to a group's heading
	border int // from a line to a group's border beside it

	labelLine, labelBorder, labelTitle, labelBox, labelLabel int // from a label's box

	endHead, endPlain, endBend int // of line between a label and an arrowhead's tip, a bare end, a bend

	pad, head int // a group's padding, and the gap under its heading
	gx, gy    int // the least gap between boxes side by side, and between rows
	cross     int // the least gap between two boxes of one layer, for boxes in an order
	corner    int // from a port to the corner of a box
	group     int // from a port to the corner of a group
}

// routeSeps are the distances the lines of every kind of diagram keep. The
// padding of groups and the least gaps are the kind's own.
func routeSeps(tk theme.Tokens) routeSep {
	return routeSep{
		step: tk.Space(4), box: tk.Space(6), title: tk.Space(2), border: tk.Space(3),
		labelLine: tk.Space(2), labelBorder: tk.Space(2), labelTitle: tk.Space(2), labelBox: tk.Space(3), labelLabel: tk.Space(4),
		endHead: tk.Space(6), endPlain: tk.Space(4), endBend: tk.Space(3),
		corner: tk.Space(2), group: tk.Space(4),
	}
}

// routeSide names a side of a box.
type routeSide int

const (
	sideLeft routeSide = iota
	sideRight
	sideTop
	sideBottom
)

// routeSides is a set of sides; the empty one stands for all four.
type routeSides uint8

// sidesOf is the set of the sides given.
func sidesOf(sides ...routeSide) (s routeSides) {
	for _, side := range sides {
		s |= 1 << side
	}
	return s
}

// has reports whether side is in the set.
func (s routeSides) has(side routeSide) bool { return s == 0 || s&(1<<side) != 0 }

// routeSpan is a stretch of coordinates, both ends in it.
type routeSpan struct{ lo, hi int }

// routeBox is a box of a picture: one that stands by itself, or a group, which
// has a border and a heading round its members.
//
// The members of a group are arranged in one of four ways. With rows, the boxes
// keep their size and the group is as large as they make it. With a grid, they
// stand in the cells of columns and rows, fill them, and the group fills its own
// cell in turn (routeGrid). On a lattice, the boxes keep their size and stand on
// columns and rows of the page, and a group goes round its members (routeLattice).
// In an order, they keep the layers and places a layout gave them (routeOrder).
// Every way only the gaps are the router's to choose.
type routeBox struct {
	id     string
	parent *routeBox // nil for the page, which is a group with no border of its own
	group  bool      // has members
	w, h   int       // the size a box needs, or the size of a group's heading

	// rows are the members of a group that has them in rows, and cols the gaps
	// between the columns its lined rows share. inset, side and spare are the room
	// for lines and labels between the members and the left, the right and the
	// lower border.
	rows  []*routeRow
	cols  []int
	inset int
	side  int
	spare int

	// grid holds the members instead, when they stand on one.
	grid *routeGrid

	// lattice, on the page alone, makes its boxes stand on columns and rows that
	// groups do not break (routeLattice). kids are then the members of the page and
	// of each group; a box that is none stands on the column and the row of on, the
	// point mid from its corner on both lines; from and upto are the first and
	// last line a box or a group takes.
	lattice    *routeLattice
	kids       []*routeBox
	on, mid    [2]int
	from, upto [2]int
	// past, for a group on a lattice, is a box under its heading that a line comes down
	// to: the heading may stand pastBy to the right of the box's column instead of at
	// the border. It does (aside) when that makes a better picture.
	past   *routeBox
	pastBy int
	aside  bool

	// order, on the page alone, makes its boxes stand in the order a layout found
	// (routeOrder); kids are the members then too, on and mid a box's lines and flow
	// the axis the layers of a group follow each other on. A bare box is there only to
	// keep room, or to keep its members together: it is not drawn, and no line minds it.
	order *routeOrder
	flow  int
	bare  bool
	extra [2][2]int // what a group keeps beyond its padding, before and after its members

	// ports, for a box a grid stretches, is where a line may meet each side of it
	// at a size; spans holds the answer for the size it has.
	ports func(w, h int) [4][]routeSpan

	rect  render.Rect    // the box, or the group's border
	title render.Rect    // a group's heading
	spans [4][]routeSpan // where a line may meet each side, from the side's start

	lo, hi [2]axisPos // the box's edges for the solver, by axis
}

// routeRow is one row of a group: its members, left to right, the gap above it
// and, unless the row is lined, the gap before each member. The members of lined
// rows stand in columns, all of them as far apart as the widest box needs.
type routeRow struct {
	lined bool
	items []*routeBox
	gap   int
	cols  []int
}

// each calls f with every box under k, a group before its members, in the order
// the diagram gives them.
func (k *routeBox) each(f func(it *routeBox)) {
	for _, row := range k.rows {
		for _, it := range row.items {
			f(it)
			it.each(f)
		}
	}
	if k.grid != nil {
		for _, c := range k.grid.cells {
			if c.box != nil {
				f(c.box)
				c.box.each(f)
			}
		}
	}
	for _, it := range k.kids {
		f(it)
		it.each(f)
	}
}

// within reports whether it is box or lies inside it.
func (it *routeBox) within(box *routeBox) bool {
	for p := it; p != nil; p = p.parent {
		if p == box {
			return true
		}
	}
	return false
}

// placeRows puts every box under k at the gaps the tree holds, the members of k
// from (x, y) on. With aligned, the first port of each row lies on the routing
// grid, which can put the row a few units past its gap.
func placeRows(k *routeBox, x, y int, sep routeSep, aligned bool) {
	align := func(top int) int {
		if !aligned {
			return top
		}
		return floorTo(top+sep.corner+sep.step-1, sep.step) - sep.corner
	}
	wide := 0
	for _, r := range k.rows {
		for _, it := range r.items {
			if r.lined {
				wide = max(wide, it.w)
			}
		}
	}
	colX := make([]int, len(k.cols))
	for j := range colX {
		if colX[j] = x; j > 0 {
			colX[j] = colX[j-1] + wide + k.cols[j]
		}
	}
	bottom := y
	for _, r := range k.rows {
		top := align(bottom + r.gap)
		cx := x
		for j, it := range r.items {
			if r.lined {
				it.rect = render.Rect{X: colX[j], Y: top, W: it.w, H: it.h}
			} else if cx += r.cols[j]; it.group {
				it.title = render.Rect{X: cx + sep.pad, Y: top + sep.pad, W: it.w, H: it.h}
				placeRows(it, it.title.X+it.inset, it.title.Bottom()+sep.head, sep, aligned)
				it.rect = it.frame(sep)
			} else {
				it.rect = render.Rect{X: cx, Y: top, W: it.w, H: it.h}
			}
			cx = it.rect.Right()
			bottom = max(bottom, it.rect.Bottom())
		}
	}
}

// frame is the border of a group round its heading and its members.
func (it *routeBox) frame(sep routeSep) render.Rect {
	r := it.title
	for _, row := range it.rows {
		for _, m := range row.items {
			r = r.Union(m.rect)
		}
	}
	return render.Rect{X: r.X - sep.pad, Y: r.Y - sep.pad, W: r.W + 2*sep.pad + it.side, H: r.H + 2*sep.pad + it.spare}
}

// outlinePorts is where a line may meet each side of a box of size w x h whose
// outline is poly (nil for the box itself): everywhere but the corners, and but
// the stretches where the outline falls away steeply, lies deep inside the box or
// has a part standing out that the line would graze. So a figure with a head is met at the
// head or the shoulders from above, and below the shoulders from the side.
func outlinePorts(poly [][2]float64, w, h int, sep routeSep) [4][]routeSpan {
	var out [4][]routeSpan
	for side := sideLeft; side <= sideBottom; side++ {
		n := h
		if side >= sideTop {
			n = w
		}
		margin := max(0, min(sep.corner, (n-sep.step)/2))
		depth := outlineDepths(poly, w, h, side)
		// A head is narrow, so on the top and foot a port may come nearer to
		// where the outline falls away than on the sides.
		edge := sep.corner
		if side >= sideTop {
			edge = sep.corner / 2
		}
		ok := func(t int) bool {
			if t < margin || t > n-margin {
				return false
			}
			if depth == nil {
				return true
			}
			if depth[t] > float64(2*sep.box) || (t > 0 && math.Abs(depth[t]-depth[t-1]) > 1) || (t < n && math.Abs(depth[t+1]-depth[t]) > 1) {
				return false
			}
			for u := max(0, t-sep.corner); u <= min(n, t+sep.corner); u++ {
				if d := depth[u] - depth[t]; d < -float64(sep.corner) || (d > float64(sep.corner) && abs(u-t) < edge) {
					return false
				}
			}
			return true
		}
		for t := 0; t <= n; t++ {
			if !ok(t) {
				continue
			}
			if k := len(out[side]) - 1; k >= 0 && out[side][k].hi == t-1 {
				out[side][k].hi = t
			} else {
				out[side] = append(out[side], routeSpan{t, t})
			}
		}
		if len(out[side]) == 0 {
			out[side] = []routeSpan{{n / 2, n / 2}}
		}
	}
	return out
}

// outlineDepths is how far inside its box the outline starts, at each unit along a
// side; nil when there is no outline.
func outlineDepths(poly [][2]float64, w, h int, side routeSide) []float64 {
	if len(poly) < 3 {
		return nil
	}
	along, into, n, far := 1, 0, h, float64(w)
	if side >= sideTop {
		along, into, n, far = 0, 1, w, float64(h)
	}
	out := make([]float64, n+1)
	for t := range out {
		out[t] = math.Inf(1)
		at := math.Min(math.Max(float64(t), 0.5), float64(n)-0.5)
		for i := range poly {
			a, b := poly[i], poly[(i+1)%len(poly)]
			if (a[along] < at) == (b[along] < at) {
				continue
			}
			v := a[into] + (b[into]-a[into])*(at-a[along])/(b[along]-a[along])
			if side == sideRight || side == sideBottom {
				v = far - v
			}
			out[t] = math.Min(out[t], v)
		}
	}
	return out
}
