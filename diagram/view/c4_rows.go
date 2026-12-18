package view

import (
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Mermaid's defaults for UpdateLayoutConfig.
const (
	c4DefaultShapesPerRow     = 4
	c4DefaultBoundariesPerRow = 2
)

// c4PerRow reads the document's shapes and boundaries per row.
func c4PerRow(d *diagram.Doc) (shapes, bounds int) {
	shapes, bounds = c4DefaultShapesPerRow, c4DefaultBoundariesPerRow
	if v, ok := d.Extras.Get(diagram.C4Namespace, diagram.C4ShapesPerRowKey); ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			shapes = n
		}
	}
	if v, ok := d.Extras.Get(diagram.C4Namespace, diagram.C4BoundariesPerRowKey); ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			bounds = n
		}
	}
	return
}

// c4Sep is every distance the placement and the routes of a C4 diagram keep,
// in world units, from the theme's spacing.
type c4Sep struct {
	step   int // between two lines side by side, and the pitch of the routing grid
	card   int // from a line to a card beside it, and the straight stub at a card's side
	title  int // from a line to a boundary's heading
	border int // from a line to a boundary's border beside it

	labelLine, labelBorder, labelTitle, labelCard, labelLabel int // from a label's box

	endHead, endPlain, endBend int // of line between a label and an arrowhead's tip, a bare end, a bend

	pad, head int // a boundary's padding, and the gap under its heading
	gx, gy    int // the least gap between cards in a row, and between rows
	corner    int // from a port to the corner of a card
	group     int // from a port to the corner of a boundary
}

func c4Seps() c4Sep {
	tk := theme.Active().Tokens
	return c4Sep{
		step: tk.Space(4), card: tk.Space(6), title: tk.Space(2), border: tk.Space(3),
		labelLine: tk.Space(2), labelBorder: tk.Space(2), labelTitle: tk.Space(2), labelCard: tk.Space(3), labelLabel: tk.Space(4),
		endHead: tk.Space(6), endPlain: tk.Space(4), endBend: tk.Space(3),
		pad: tk.Space(3), head: tk.Space(2), gx: tk.Space(16), gy: tk.Space(24),
		corner: tk.Space(2), group: tk.Space(4),
	}
}

// c4Side names a side of a box.
type c4Side int

const (
	c4Left c4Side = iota
	c4Right
	c4Top
	c4Bottom
)

// c4Span is a stretch of coordinates, both ends in it.
type c4Span struct{ lo, hi int }

// c4Item is a box of the placement: a card, a boundary with its members, or an
// empty boundary, which draws as its bare heading and is placed as a card.
type c4Item struct {
	id     string
	parent *c4Item // nil for the page, which is an item with no box of its own
	group  bool    // has members: draws a border round them
	w, h   int     // a card's size, or the size of a boundary's heading
	// rows are the members as Mermaid wraps them: rows of shapes, then rows of
	// boundaries. cols are the gaps between the columns the shape rows share.
	// inset, side and spare are the room for lines and labels between the members
	// and the left, the right and the lower border.
	rows  []*c4Row
	cols  []int
	inset int
	side  int
	spare int

	rect  render.Rect // the card, or the boundary's border
	title render.Rect // a boundary's heading
	spans [4][]c4Span // where a line may meet each side, from the side's start

	lo, hi [2]c4Pos // the box's edges for the solver, by axis
}

// c4Row is one row of a boundary: its members, left to right, the gap above it
// and, in a row of boundaries, the gap before each member.
type c4Row struct {
	shapes bool
	items  []*c4Item
	gap    int
	cols   []int
}

// within reports whether it is box or lies inside it.
func (it *c4Item) within(box *c4Item) bool {
	for p := it; p != nil; p = p.parent {
		if p == box {
			return true
		}
	}
	return false
}

// c4Tree reads the boxes of d, sized by their widgets in g, into Mermaid's
// rows. It returns the page and every box under it, a boundary before its
// members.
func c4Tree(g *graphs.Graph, d *diagram.Doc, sep c4Sep) (*c4Item, []*c4Item) {
	shapes, bounds := c4PerRow(d)
	members, kids := map[string][]*c4Item{}, map[string][]*c4Item{}
	for _, n := range d.Graph.Nodes {
		members[n.Group] = append(members[n.Group], &c4Item{id: n.ID})
	}
	for _, gr := range d.Graph.Groups {
		it := &c4Item{id: gr.ID}
		kids[gr.Parent] = append(kids[gr.Parent], it)
	}
	var all []*c4Item
	var fill func(k *c4Item)
	fill = func(k *c4Item) {
		add := func(items []*c4Item, per int, sh bool) {
			for i := 0; i < len(items); i += per {
				r := &c4Row{shapes: sh, items: items[i:min(i+per, len(items))]}
				r.cols = make([]int, len(r.items))
				k.rows = append(k.rows, r)
			}
		}
		add(members[k.id], shapes, true)
		add(kids[k.id], bounds, false)
		k.cols = make([]int, min(shapes, len(members[k.id])))
		for _, r := range k.rows {
			for _, it := range r.items {
				it.parent = k
				n := g.Node(it.id)
				sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
				it.w, it.h = sz.W, sz.H
				it.group = !r.shapes && len(members[it.id])+len(kids[it.id]) > 0
				all = append(all, it)
				if it.group {
					fill(it)
				} else {
					var poly [][2]float64
					if o, ok := n.Widget.(graphs.Outliner); ok {
						poly = o.Outline(render.Rect{W: it.w, H: it.h})
					}
					it.spans = c4Ports(poly, it.w, it.h, sep)
				}
			}
		}
	}
	page := &c4Item{group: true}
	fill(page)
	return page, all
}

// c4Place puts every box under k at the gaps the tree holds, the members of k
// from (x, y) on. With aligned, the first port of each row lies on the routing
// grid, which can put the row a few units past its gap.
func c4Place(k *c4Item, x, y int, sep c4Sep, aligned bool) {
	align := func(top int) int {
		if !aligned {
			return top
		}
		return floorTo(top+sep.corner+sep.step-1, sep.step) - sep.corner
	}
	wide := 0
	for _, r := range k.rows {
		for _, it := range r.items {
			if r.shapes {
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
			if r.shapes {
				it.rect = render.Rect{X: colX[j], Y: top, W: it.w, H: it.h}
			} else if cx += r.cols[j]; it.group {
				it.title = render.Rect{X: cx + sep.pad, Y: top + sep.pad, W: it.w, H: it.h}
				c4Place(it, it.title.X+it.inset, it.title.Bottom()+sep.head, sep, aligned)
				it.rect = it.frame(sep)
			} else {
				it.rect = render.Rect{X: cx, Y: top, W: it.w, H: it.h}
			}
			cx = it.rect.Right()
			bottom = max(bottom, it.rect.Bottom())
		}
	}
}

// frame is the border of a boundary round its heading and its members.
func (it *c4Item) frame(sep c4Sep) render.Rect {
	r := it.title
	for _, row := range it.rows {
		for _, m := range row.items {
			r = r.Union(m.rect)
		}
	}
	return render.Rect{X: r.X - sep.pad, Y: r.Y - sep.pad, W: r.W + 2*sep.pad + it.side, H: r.H + 2*sep.pad + it.spare}
}

// c4Ports is where a line may meet each side of a card of size w x h whose
// outline is poly (nil for the box itself): everywhere but the corners, and but
// the stretches where the outline falls away steeply, lies deep inside the box or
// has a part standing out that the line would graze. So a person is met at the
// head or the shoulders from above, and below the shoulders from the side.
func c4Ports(poly [][2]float64, w, h int, sep c4Sep) [4][]c4Span {
	var out [4][]c4Span
	for side := c4Left; side <= c4Bottom; side++ {
		n := h
		if side >= c4Top {
			n = w
		}
		margin := max(0, min(sep.corner, (n-sep.step)/2))
		depth := c4Depths(poly, w, h, side)
		// A head is narrow, so on the top and foot a port may come nearer to
		// where the outline falls away than on the sides.
		edge := sep.corner
		if side >= c4Top {
			edge = sep.corner / 2
		}
		ok := func(t int) bool {
			if t < margin || t > n-margin {
				return false
			}
			if depth == nil {
				return true
			}
			if depth[t] > float64(2*sep.card) || (t > 0 && math.Abs(depth[t]-depth[t-1]) > 1) || (t < n && math.Abs(depth[t+1]-depth[t]) > 1) {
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
				out[side] = append(out[side], c4Span{t, t})
			}
		}
		if len(out[side]) == 0 {
			out[side] = []c4Span{{n / 2, n / 2}}
		}
	}
	return out
}

// c4Depths is how far inside its box the outline starts, at each unit along a
// side; nil when there is no outline.
func c4Depths(poly [][2]float64, w, h int, side c4Side) []float64 {
	if len(poly) < 3 {
		return nil
	}
	along, into, n, far := 1, 0, h, float64(w)
	if side >= c4Top {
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
			if side == c4Right || side == c4Bottom {
				v = far - v
			}
			out[t] = math.Min(out[t], v)
		}
	}
	return out
}
