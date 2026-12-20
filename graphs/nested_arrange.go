package graphs

import (
	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ArrangeDirection is the way a layered level grows: the side its first layer
// sits on. ariadne lays out top-down and left-to-right only, so the other two
// are those results mirrored.
type ArrangeDirection int

const (
	// ArrangeTB grows downward; the zero value, like layered's default.
	ArrangeTB ArrangeDirection = iota
	// ArrangeBT grows upward.
	ArrangeBT
	// ArrangeLR grows rightward.
	ArrangeLR
	// ArrangeRL grows leftward.
	ArrangeRL
)

// NestedArrange configures [Graph.AutoArrangeNested].
type NestedArrange struct {
	// Base carries the layered tuning (NodeSep, LayerSep, ComponentSep,
	// ReverseEdges, Spine, Clusters, ClusterSep) used at every level; Spine
	// and Clusters apply at the levels whose members they name. Its Direction
	// is ignored (Direction below picks it). Its Pinned names nodes that keep
	// their position at whatever level they sit; a pinned group keeps its
	// whole subtree where it is.
	Base layered.Options
	// Direction is the direction of the top level and of every group not
	// named in GroupDirection or below a group that is.
	Direction ArrangeDirection
	// GroupDirection overrides the direction of one group's members, and of
	// the groups inside it that name none of their own.
	GroupDirection map[string]ArrangeDirection
}

// AutoArrangeNested arranges a graph that has groups (nodes with members, see
// GraphNode.ParentID) so that every group's chrome encloses its members and no
// group overlaps a node or group it does not contain. [Graph.AutoArrange]
// flattens everything into one layered run and so cannot do that; it is
// unchanged.
//
// It works bottom-up. The members of a group, with member groups standing in
// as single boxes the size of their own arranged chrome, are one layered
// problem in that group's direction. An edge that crosses a group's boundary
// is lifted to the pair of ancestors that are siblings at each level, so it
// still pulls its two ends toward each other. An edge that ends on a group
// takes part at the level where that group is a member. Once every level is
// sized the result is placed top-down, a group's header at the top-left of its
// chrome with its members below.
//
// **Requires:** nothing beyond a valid graph.
// **Ensures:** each arranged group's auto-expanded chrome (see [Graph.Layout])
// contains its members' chromes, and sibling chromes are disjoint, apart from
// nodes the caller pinned; arranging twice gives the same result; a graph with
// no groups lands where [Graph.AutoArrange] with the same Base puts it for
// ArrangeTB; waypoints are cleared as AutoArrange clears them.
// **Notes:** ArrangeLR and ArrangeRL measure each box the right way round;
// AutoArrange's LeftRight does not (ariadne rotates the finished layout
// without turning the boxes), so the two differ there for boxes that are not
// square. FixedChrome nodes are not groups here: they keep their declared
// box and their members are left alone. Strategy is ignored, since containment
// needs the layered placer. Pinned nodes publish no move event and are not
// avoided by the free nodes, as with AutoArrange.
func (g *Graph) AutoArrangeNested(o NestedArrange) {
	g.ClearEdgeWaypoints()
	g.spineOrder = nil
	a := &nestedArranger{
		g:      g,
		o:      o,
		pad:    theme.Active().Tokens.Space(g.containerPaddingMult),
		size:   map[string]render.Size{},
		offset: map[string]map[string]render.Point{},
	}
	var root []string
	for _, n := range g.nodes {
		if n.ParentID == "" {
			root = append(root, n.NodeID)
		}
	}
	rootOffsets, _ := a.layoutLevel("", root)
	a.place("", render.Point{}, rootOffsets)
	for _, id := range a.moved {
		n := g.nodeIdx[id]
		g.nodeMoved.Publish(NodeMoveEvent{NodeID: id, X: n.X, Y: n.Y})
	}
	g.invalidateRoutes()
	g.relayout()
}

// nestedArranger is one AutoArrangeNested run.
type nestedArranger struct {
	g   *Graph
	o   NestedArrange
	pad int
	// size is the box each arranged item occupies at its level: a leaf's own
	// size, a group's chrome.
	size map[string]render.Size
	// offset is, per arranged group, where each free member's box starts
	// relative to the group's chrome origin.
	offset map[string]map[string]render.Point
	moved  []string
}

// arrangedGroup reports whether id is a group this run lays out.
func (a *nestedArranger) arrangedGroup(id string) bool {
	return a.g.isGroup(a.g.nodeIdx[id]) && !a.o.Base.Pinned[id]
}

// direction is the effective direction of group id's members ("" is the top level).
func (a *nestedArranger) direction(id string) ArrangeDirection {
	for cur := id; cur != ""; cur = a.g.nodeIdx[cur].ParentID {
		if d, ok := a.o.GroupDirection[cur]; ok {
			return d
		}
	}
	return a.o.Direction
}

// lift returns the ancestor-or-self of id that is a direct member of parent,
// or "" when id is not under parent (or is parent itself).
func (a *nestedArranger) lift(parent, id string) string {
	for cur := id; cur != ""; {
		n := a.g.nodeIdx[cur]
		if n == nil {
			return ""
		}
		if n.ParentID == parent {
			return cur
		}
		cur = n.ParentID
	}
	return ""
}

// layoutLevel arranges the free members of parent and returns each member's
// offset from the level's top-left corner and the level's size. Pinned members
// are left out.
func (a *nestedArranger) layoutLevel(parent string, members []string) (map[string]render.Point, render.Size) {
	g := a.g
	var free []string
	for _, id := range members {
		if a.o.Base.Pinned[id] {
			continue
		}
		free = append(free, id)
		if a.arrangedGroup(id) {
			a.sizeGroup(id)
		} else {
			w, h := nodeSize(g.nodeIdx[id])
			a.size[id] = render.Size{W: w, H: h}
		}
	}
	if len(free) == 0 {
		return nil, render.Size{}
	}
	isFree := make(map[string]bool, len(free))
	dir := a.direction(parent)
	sideways := dir == ArrangeLR || dir == ArrangeRL
	nodes := make([]layered.Node, len(free))
	for i, id := range free {
		isFree[id] = true
		w, h := a.size[id].W, a.size[id].H
		if sideways {
			// layered's LeftRight rotates the finished top-down result without
			// turning the boxes, so a layer's thickness along x would be read
			// from the heights. Hand it the boxes turned, and it hands back
			// true top-left corners.
			w, h = h, w
		}
		nodes[i] = layered.Node{ID: id, W: w, H: h}
	}
	var edges []layered.Edge
	seen := map[[2]string]bool{}
	for _, e := range g.edges {
		from, to := a.lift(parent, e.FromID), a.lift(parent, e.ToID)
		if from == "" || to == "" || from == to || !isFree[from] || !isFree[to] {
			continue
		}
		if k := [2]string{from, to}; !seen[k] {
			seen[k] = true
			edges = append(edges, layered.Edge{From: from, To: to})
		}
	}
	opts := a.o.Base
	opts.Pinned = nil
	opts.Direction = layered.TopDown
	if sideways {
		opts.Direction = layered.LeftRight
	}
	opts.Spine = filterIDs(a.o.Base.Spine, isFree)
	opts.Clusters = nil
	for _, c := range a.o.Base.Clusters {
		if kept := filterIDs(c, isFree); len(kept) > 0 {
			opts.Clusters = append(opts.Clusters, kept)
		}
	}
	layout := layered.Arrange(nodes, edges, opts)

	pos := make(map[string]render.Point, len(free))
	minX, minY := 1<<30, 1<<30
	for _, np := range layout.Nodes {
		if !isFree[np.ID] {
			continue
		}
		pos[np.ID] = render.Point{X: np.X, Y: np.Y}
		minX, minY = min(minX, np.X), min(minY, np.Y)
	}
	var total render.Size
	for id, p := range pos {
		p.X -= minX
		p.Y -= minY
		pos[id] = p
		total.W = max(total.W, p.X+a.size[id].W)
		total.H = max(total.H, p.Y+a.size[id].H)
	}
	for id, p := range pos {
		switch dir {
		case ArrangeBT:
			p.Y = total.H - p.Y - a.size[id].H
		case ArrangeRL:
			p.X = total.W - p.X - a.size[id].W
		}
		pos[id] = p
	}
	return pos, total
}

// sizeGroup arranges group id's members and records its chrome size and the
// offsets of its members within that chrome.
func (a *nestedArranger) sizeGroup(id string) {
	g := a.g
	n := g.nodeIdx[id]
	hw, hh := nodeSize(n)
	offs, content := a.layoutLevel(id, g.childrenOf[id])
	// A frameless group has no header row to clear: its members start where
	// its header point is.
	headRow, gap := hh, a.pad
	if n.Frameless {
		hw, headRow, gap = 0, 0, 0
	}
	inner := max(hw, content.W)
	chrome := render.Size{W: inner + 2*a.pad, H: a.pad + headRow + a.pad}
	rel := make(map[string]render.Point, len(offs))
	if len(offs) > 0 {
		chrome.H += gap + content.H
		for m, p := range offs {
			rel[m] = render.Point{
				X: a.pad + (inner-content.W)/2 + p.X,
				Y: a.pad + headRow + gap + p.Y,
			}
		}
	}
	a.size[id] = chrome
	a.offset[id] = rel
}

// place writes positions top-down. origin is the world point the level's
// offsets are measured from.
func (a *nestedArranger) place(parent string, origin render.Point, offs map[string]render.Point) {
	for _, id := range a.g.childrenOrRoot(parent) {
		off, ok := offs[id]
		if !ok {
			continue
		}
		n := a.g.nodeIdx[id]
		at := render.Point{X: origin.X + off.X, Y: origin.Y + off.Y}
		a.moved = append(a.moved, id)
		if a.arrangedGroup(id) {
			n.X, n.Y = at.X+a.pad, at.Y+a.pad
			a.place(id, at, a.offset[id])
			continue
		}
		n.X, n.Y = at.X, at.Y
	}
}

// childrenOrRoot lists the members of parent in model order; "" is the top level.
func (g *Graph) childrenOrRoot(parent string) []string {
	if parent != "" {
		return g.childrenOf[parent]
	}
	var out []string
	for _, n := range g.nodes {
		if n.ParentID == "" {
			out = append(out, n.NodeID)
		}
	}
	return out
}

// filterIDs keeps the ids in keep, in order.
func filterIDs(ids []string, keep map[string]bool) []string {
	var out []string
	for _, id := range ids {
		if keep[id] {
			out = append(out, id)
		}
	}
	return out
}
