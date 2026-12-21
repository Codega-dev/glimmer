package view

import (
	"math"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindArchitecture, buildArchitecture) }

// Distances of an architecture diagram, as Space multiples, at Mermaid's default
// options.
const (
	archPadMult = 4
	archGapMult = 10
	// archMaxScale is the most an option makes of a distance.
	archMaxScale = 8.0
)

// buildArchitecture turns an architecture diagram into its figure.
//
// Services and junctions stand in columns and rows (archPlace), each group is a
// dashed frame round what is in it, and the edges come from the line router,
// which leaves and enters on the sides they name and sizes the gaps.
//
// **Requires:** d.Kind is KindArchitecture; d.Graph may be nil (an empty figure).
// **Ensures:** one graph node per service, junction and group and one edge per
// model edge; an end written `{group}` is on the frame of its node's group, beside
// the node; the arrangement is the same on every call for the same document. Raw
// statements are not drawn and change nothing else.
func buildArchitecture(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.architecture", archGraph(d), Summary(d))
}

// archScale is what an option makes of a distance: its value over its default,
// within reason.
func archScale(v, def float64) float64 {
	if !(v > 0) { // zero, less, or not a number
		return 1
	}
	return min(v/def, archMaxScale)
}

// archSizes are the distances of a diagram: the side of a tile, and what the router
// keeps. `iconSize` scales the tile, `padding` the padding of a group and
// `idealEdgeLengthMultiplier` the gap.
func archSizes(d *diagram.Doc) (tile int, sep routeSep, padMult float64) {
	tk := theme.Active().Tokens
	var s *diagram.ArchSettings
	if d.Graph != nil {
		s = d.Graph.Arch
	}
	even := func(v float64) int { n := int(math.Round(v)); return n + n%2 }
	icon := archScale(s.EffIconSize(), diagram.ArchDefaultIconSize)
	tile = min(max(even(float64(tk.Space(archTileMult))*icon), tk.Space(archTileMinMult)), tk.Space(archTileMaxMult))
	padMult = archPadMult
	if pad := s.EffPadding(); pad >= 0 {
		padMult = max(1, math.Round(archPadMult*min(pad/diagram.ArchDefaultPadding, archMaxScale)))
	}
	long := 1.0
	if s != nil && s.IdealEdgeLengthMultiplier != nil {
		long = archScale(*s.IdealEdgeLengthMultiplier, diagram.ArchDefaultIdealMult)
	}
	sep = routeSeps(tk)
	gap := max(even(float64(tk.Space(archGapMult))*long), tk.Space(archPadMult))
	sep.pad, sep.head, sep.gx, sep.gy = tk.Space(padMult), tk.Space(2), gap, gap
	return tile, sep, padMult
}

// archEnd is the node of g that an end of an edge is drawn at: the node itself,
// or, for an end written `{group}`, the group it is in.
func archEnd(n *diagram.Node, group bool, have map[string]bool) string {
	if group && have[n.Group] {
		return n.Group
	}
	return n.ID
}

// archHeadings moves the heading of a group past the column of a node under it, when
// a line from above the group comes down to the top of the node and the heading
// would be in its way: the line has its straight way and the heading the room
// beside it.
func archHeadings(g *diagram.GraphData, t *routeLattice, boxes map[string]*routeBox, sep routeSep) {
	enter := func(up, b *routeBox, lines int) { // a line from above up, the box it leaves
		for in, k := 0, b.parent; k.parent != nil; k = k.parent {
			in += sep.pad // from the border of k to the members at its left
			if up.within(k) {
				return
			}
			first := b.on[0]
			k.each(func(m *routeBox) {
				if !m.group {
					first = min(first, m.on[0])
				}
			})
			at := in - sep.pad + b.mid[0] // of the line, from where the heading starts
			for j := first + 1; j <= b.on[0]; j++ {
				at += t.least[0][j]
			}
			if by := sep.title + lines/2*sep.step; k.w > 0 && k.w+by > at && (k.past == nil || k.past.on[0] < b.on[0]) {
				k.past, k.pastBy = b, by
			}
		}
	}
	into := map[string]int{}
	for _, e := range g.Edges {
		if e.FromSide == diagram.SideTop && !e.FromGroup {
			into[e.From]++
		}
		if e.ToSide == diagram.SideTop && !e.ToGroup {
			into[e.To]++
		}
	}
	for _, e := range g.Edges {
		a, b := boxes[e.From], boxes[e.To]
		if a == nil || b == nil || a == b || e.FromSide == e.ToSide {
			continue
		}
		if e.ToSide == diagram.SideTop && !e.ToGroup && a.on[1] < b.on[1] {
			enter(a, b, into[e.To])
		}
		if e.FromSide == diagram.SideTop && !e.FromGroup && b.on[1] < a.on[1] {
			enter(b, a, into[e.From])
		}
	}
}

// archReach is how long a stretch the lines that meet the busiest side of each node
// need, along the top and foot and along the sides, to end a step apart. A line
// that ends at the border of the group counts too, for it ends beside the node. A
// line from a side back to the same side needs its label between its two ends.
func archReach(g *diagram.GraphData, nodes map[string]*diagram.Node, sep routeSep) map[string][2]int {
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	ends, loops := map[string][4]int{}, map[string][4]int{}
	add := func(to map[string][4]int, id string, s diagram.Side, n int) {
		if side, ok := archSide[s]; ok {
			v := to[id]
			v[side] += n
			to[id] = v
		}
	}
	for _, e := range g.Edges {
		a, b := nodes[e.From], nodes[e.To]
		if a == nil || b == nil {
			continue
		}
		add(ends, a.ID, e.FromSide, 1)
		add(ends, b.ID, e.ToSide, 1)
		if a == b && e.FromSide == e.ToSide {
			w, h := 0, 0
			if label := e.Label.Plain(); label != "" {
				w, h = labelRoomFor(label, lineH)
			}
			if axis, _ := sideAxis(archSide[e.FromSide]); axis == 0 {
				w = h
			}
			add(loops, a.ID, e.FromSide, w+2*sep.endBend)
		}
	}
	out := map[string][2]int{}
	for id, n := range ends {
		long := func(side routeSide) int { return max(n[side]-1, 0)*sep.step + loops[id][side] }
		out[id] = [2]int{max(long(sideTop), long(sideBottom)), max(long(sideLeft), long(sideRight))}
	}
	return out
}

var archGraphSide = map[diagram.Side]graphs.EdgeSide{diagram.SideLeft: graphs.EdgeSideLeft, diagram.SideRight: graphs.EdgeSideRight,
	diagram.SideTop: graphs.EdgeSideTop, diagram.SideBottom: graphs.EdgeSideBottom}

// archGraph is the Figure graph of d, laid out.
func archGraph(d *diagram.Doc) *graphs.Graph {
	gid := "architecture"
	g := newFigureGraph(gid)
	tk := theme.Active().Tokens
	data := d.Graph
	if data == nil || len(data.Nodes)+len(data.Groups) == 0 {
		return g
	}
	tile, sep, padMult := archSizes(d)
	g.SetGraphContainerPadding(padMult)
	groups := parentFirst(data.Groups)
	have, full := map[string]bool{}, map[string]bool{}
	for _, gr := range groups {
		have[gr.ID] = true
		full[gr.Parent] = true
	}
	for _, n := range data.Nodes {
		full[n.Group] = true
	}

	page := &routeBox{lattice: &routeLattice{}}
	boxes := map[string]*routeBox{"": page}
	hang := func(id, parent string, w core.Widget) *routeBox {
		if boxes[parent] == nil {
			parent = ""
		}
		up := boxes[parent]
		sz := w.Measure(render.Constraints{})
		b := &routeBox{id: id, parent: up, w: sz.W, h: sz.H}
		up.kids = append(up.kids, b)
		boxes[id] = b
		return b
	}
	for _, gr := range groups {
		frame := 0
		if !full[gr.ID] {
			frame = sep.pad
		}
		w := newArchHeading(gid+".group."+gr.ID, gr, frame)
		b := hang(gr.ID, gr.Parent, w)
		gn := &graphs.GraphNode{NodeID: gr.ID, Widget: w, ParentID: b.parent.id, ZBack: true, ChromeDash: true}
		if b.group = full[gr.ID]; b.group {
			gn.W, gn.H = max(b.w, 1), max(b.h, 1)
		} else {
			b.mid = [2]int{b.w / 2, b.h / 2}
			b.spans = portsOfWidget(w, sep)(b.w, b.h)
		}
		_ = g.AddNode(gn)
	}

	nodes := map[string]*diagram.Node{}
	for _, n := range data.Nodes {
		nodes[n.ID] = n
	}
	reach := archReach(data, nodes, sep)
	half := map[string][2]int{}
	for _, n := range data.Nodes {
		across, down := reach[n.ID][0], reach[n.ID][1]
		var w core.Widget
		mid := [2]int{}
		if n.Arch != nil && n.Arch.Junction {
			p := newArchPoint(gid+"."+n.ID, across, down)
			w, mid = p, p.mid(sep)
			half[n.ID] = mid
		} else {
			// A tile has room for the lines of its busiest sides on both sides of its
			// middle.
			need := func(long int) int { return 2*(-floorTo(-long/2, sep.step)) + 2*sep.corner }
			sz := render.Size{W: max(tile, need(across)), H: max(tile, need(down))}
			s := newArchNode(gid+"."+n.ID, n, sz, int(archWrap*float64(sz.W)))
			w, mid = s, [2]int{s.Measure(render.Constraints{}).W / 2, sz.H / 2}
			half[n.ID] = [2]int{sz.W / 2, sz.H / 2}
		}
		b := hang(n.ID, n.Group, w)
		b.mid, b.spans = mid, portsOfWidget(w, sep)(b.w, b.h)
		_ = g.AddNode(&graphs.GraphNode{NodeID: n.ID, Widget: w, ParentID: b.parent.id})
	}

	// The lines of the lattice are as far apart as the tiles on them need, so the
	// columns of a page are even where nothing asks for more.
	plan := archPlace(data)
	var most [2][]int
	for axis := range most {
		most[axis] = make([]int, plan.n[axis])
		page.lattice.least[axis] = make([]int, plan.n[axis])
	}
	for id, c := range plan.cell {
		b := boxes[id]
		b.on = c
		h, ok := half[id]
		if !ok {
			h = b.mid
		}
		for axis := range most {
			most[axis][c[axis]] = max(most[axis][c[axis]], h[axis])
		}
	}
	for axis := range most {
		for j := 1; j < plan.n[axis]; j++ {
			page.lattice.least[axis][j] = most[axis][j-1] + sep.gapOf(axis) + most[axis][j]
		}
	}

	archHeadings(data, page.lattice, boxes, sep)
	for i, e := range data.Edges {
		a, b := nodes[e.From], nodes[e.To]
		if a == nil || b == nil {
			continue
		}
		ge := graphEdge(d, e, i, tk)
		ge.FromID, ge.ToID = archEnd(a, e.FromGroup, have), archEnd(b, e.ToGroup, have)
		ge.FromSide, ge.ToSide = archGraphSide[e.FromSide], archGraphSide[e.ToSide]
		ge.UserData = e
		_ = g.AddEdge(ge)
	}
	lines, edges := graphLines(g, boxes)
	for i, l := range lines {
		e := edges[i].UserData.(*diagram.Edge)
		if l.from.group {
			l.beside[0] = boxes[e.From]
		}
		if l.to.group {
			l.beside[1] = boxes[e.To]
		}
	}
	routeDiagram(routeInput{sep: sep, page: page, lines: lines})
	takeRoutes(lines, edges)
	page.each(func(b *routeBox) {
		n := g.Node(b.id)
		if !b.group {
			n.X, n.Y = b.rect.X, b.rect.Y
			return
		}
		n.X, n.Y, n.HeaderX = b.title.X, b.title.Y, b.title.X-b.rect.X-sep.pad
		n.ChromeW, n.ChromeH = b.rect.W, b.rect.H
	})
	return g
}
