package view

import (
	"math"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layeredSeps are the distances of a layered diagram (a flowchart, a state, class or
// entity relationship diagram), from the theme's spacing. The triangles of a class
// diagram are wider than an arrowhead, and a crow's foot longer, so with those lines
// stand further apart and bend further from a box.
func layeredSeps(edges []*graphs.GraphEdge) routeSep {
	tk := theme.Active().Tokens
	s := routeSeps(tk)
	s.pad, s.head, s.gx, s.gy, s.cross = tk.Space(3), tk.Space(3), tk.Space(12), tk.Space(12), tk.Space(8)
	for _, e := range edges {
		for _, m := range [2]graphs.EdgeMarker{e.SourceMarker, e.TargetMarker} {
			if reach, half := graphs.MarkerExtent(m, e.Width); !e.Hidden {
				// The extents come at the UI scale, as the grid does; the pixel of room
				// beside each is the scale's too.
				s.box = max(s.box, tk.Space(math.Ceil((reach+ui(1))/float64(tk.Space(1)))+1))
				s.step = max(s.step, tk.Space(math.Ceil((2*half+ui(1))/float64(tk.Space(1)))))
				s.labelLine = max(s.labelLine, tk.Space(math.Ceil((half+ui(2))/float64(tk.Space(1)))))
			}
		}
	}
	return s
}

// growHubs makes a box that more lines meet than its sides have places for as wide as
// they need, across the flow: room for those that leave it, or those that come to it, on
// one side and the two beside it, and for all of them all round. A shape that is not a
// plain box grows as a whole, when there are more than it has places for all round; a dot
// stays a dot.
func growHubs(g *graphs.Graph, sep routeSep, flow func(group string) int) {
	out, in := map[string]int{}, map[string]int{}
	for _, e := range g.Edges() {
		if !e.Hidden {
			out[e.FromID]++
			in[e.ToID]++
		}
	}
	group := map[string]bool{}
	for _, n := range g.Nodes() {
		group[n.ParentID] = true
	}
	for _, n := range g.Nodes() {
		most := max(out[n.NodeID], in[n.NodeID])
		if most < 2 || group[n.NodeID] || n.Container || n.Widget == nil {
			continue
		}
		w, h := sizeOfNode(n)
		axis := 1 - flow(n.ParentID)
		size := [2]int{w, h}
		// A shape that is no plain box shows it at a size with room for that.
		large := 8 * sep.step
		for side, spans := range portsOfWidget(n.Widget, sep)(w+large, h+large) {
			n := size[1-side/2] + large
			if len(spans) != 1 || spans[0].lo > sep.corner || spans[0].hi < n-sep.corner {
				axis = -1
			}
		}
		if axis < 0 {
			if ends := out[n.NodeID] + in[n.NodeID]; ends > 4 && min(w, h) >= 2*sep.step {
				n.W, n.H = grownShape(portsOfWidget(n.Widget, sep), w, h, ends, sep)
			}
			continue
		}
		// Lines stand about the middle of a side.
		places := func(n int) int { return 2*(max(n/2-sep.corner, 0)/sep.step) + 1 }
		beside := 2 * places(size[1-axis])
		need := max(most-beside, (out[n.NodeID]+in[n.NodeID]-beside+1)/2)
		width := func(places int) int { return places/2*2*sep.step + 2*sep.corner }
		if axis == 0 && width(most)-size[axis] <= 2*sep.step {
			// A little more, and all of them leave by the side they go to. Boxes of one row
			// that differ in height would look odd; in width they always do.
			need = max(need, most)
		}
		if need > places(size[axis]) {
			size[axis] = width(need)
			n.W, n.H = size[0], size[1]
		}
	}
}

// grownShape is the size, w by h or the least larger one of the same proportions, at which
// a shape has places for ends lines a step apart about the middles of its sides.
func grownShape(ports func(w, h int) [4][]routeSpan, w, h, ends int, sep routeSep) (int, int) {
	places := func(w, h int) (all int) {
		for side, spans := range ports(w, h) {
			mid := [2]int{h, w}[side/2] / 2
			for _, sp := range spans {
				for at := mid % sep.step; at <= sp.hi; at += sep.step {
					if at >= sp.lo {
						all++
					}
				}
			}
		}
		return all
	}
	for grow := 0; grow <= 4; grow++ {
		if gw, gh := w+w*grow/4, h+h*grow/4; places(gw, gh) >= ends {
			return gw + gw%2, gh + gh%2
		}
	}
	return 2 * w, 2 * h
}

// sizeOfNode is the size n is drawn at.
func sizeOfNode(n *graphs.GraphNode) (w, h int) {
	if w, h = n.W, n.H; w == 0 && n.Widget != nil {
		sz := n.Widget.Measure(render.Constraints{MaxW: uiInt(1024), MaxH: uiInt(1024)})
		w, h = sz.W, sz.H
	}
	return w, h
}

// arrangeLayered lays g out: the layered layout of the graph finds the layers and the
// order in them, at the top level in dir and in a group in the direction groupDir names,
// and routeDiagram the gaps, the lines and the places of their labels. The nodes in
// pinned keep their place; then no box makes room for a line.
func arrangeLayered(g *graphs.Graph, dir graphs.ArrangeDirection, groupDir map[string]graphs.ArrangeDirection, pinned map[string]bool) {
	if len(g.Nodes()) == 0 {
		return
	}
	sep := layeredSeps(g.Edges())
	flow := func(group string) int {
		d := dir
		for id := group; id != ""; id = g.Node(id).ParentID {
			if own, ok := groupDir[id]; ok {
				d = own
				break
			}
		}
		if d == graphs.ArrangeLR || d == graphs.ArrangeRL {
			return 0
		}
		return 1
	}
	growHubs(g, sep, flow)
	g.AutoArrangeNested(graphs.NestedArrange{
		Base:      layered.Options{NodeSep: sep.gx, LayerSep: sep.gy, ComponentSep: sep.gy, Pinned: pinned},
		Direction: dir, GroupDirection: groupDir,
	})
	page := orderTree(g, sep, flow)
	byID := boxesByID(page)
	in := routeInput{sep: sep, page: page}
	if len(pinned) > 0 {
		in.pinned = map[*routeBox]render.Point{page: {}}
	}
	for _, e := range g.Edges() {
		if a, b := byID[e.FromID], byID[e.ToID]; a != nil && b != nil {
			in.links = append(in.links, [2]*routeBox{a, b})
		}
	}
	var edges []*graphs.GraphEdge
	in.lines, edges = graphLines(g, byID)
	routeDiagram(in)
	page.each(func(it *routeBox) {
		n := g.Node(it.id)
		switch {
		case it.group && !it.bare:
			n.X, n.Y = it.title.X, it.title.Y
			n.ChromeW, n.ChromeH = it.rect.W, it.rect.H
		case n.Container: // an empty one is a box round its heading
			n.X, n.Y = it.rect.X+sep.pad, it.rect.Y+sep.pad
		default:
			n.X, n.Y = it.rect.X, it.rect.Y
		}
	})
	takeRoutes(in.lines, edges)
}

// orderTree reads the nodes of g, placed by its layered layout, into the boxes of a page
// in an order. flow is the axis the layers in a group follow each other on.
func orderTree(g *graphs.Graph, sep routeSep, flow func(group string) int) *routeBox {
	kids := map[string][]*graphs.GraphNode{}
	for _, n := range g.Nodes() {
		kids[n.ParentID] = append(kids[n.ParentID], n)
	}
	var fill func(k *routeBox)
	fill = func(k *routeBox) {
		k.flow = flow(k.id)
		for _, n := range kids[k.id] {
			it := &routeBox{id: n.NodeID, bare: n.Phantom || n.Frameless}
			k.kids = append(k.kids, it)
			it.w, it.h = sizeOfNode(n)
			if len(kids[n.NodeID]) > 0 {
				it.group = true
				fill(it)
				continue
			}
			it.rect = render.Rect{X: n.X, Y: n.Y, W: it.w, H: it.h}
			ports := portsOfWidget(n.Widget, sep)
			if n.Container {
				it.w, it.h = it.w+2*sep.pad, it.h+2*sep.pad
				it.rect = render.Rect{X: n.X - sep.pad, Y: n.Y - sep.pad, W: it.w, H: it.h}
				ports = portsOfWidget(nil, sep)
			}
			it.spans = ports(it.w, it.h)
		}
	}
	page := &routeBox{order: &routeOrder{}}
	fill(page)
	return page
}
