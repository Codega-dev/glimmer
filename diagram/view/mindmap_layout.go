package view

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
)

// This file lays a mindmap out: a pure, deterministic, two-sided tidy tree
// from the root, with no widget and no theme in it. The figure (mindmap.go)
// measures its nodes, hands their sizes in, and paints what comes back.
//
// Where Mermaid puts the nodes is a force-directed layout (cose-bilkent), which
// has no order to keep and gives a different picture on each run of a layout
// engine; its optional tidy-tree layout alternates the root's children between
// the two sides. Neither reads as an outline. This layout does:
//
//   - The root's children are split into a right group and a left group at the
//     point that makes the two stacks of subtrees closest in height, keeping the
//     text order: the first children are the right group, top to bottom, and the
//     rest the left group, which reads from the bottom up. The text therefore runs
//     clockwise from the top right, round the root.
//   - Below the first level every node's children stand in a column beside it,
//     on the side the node is on, in text order from top to bottom.
//   - A subtree takes the vertical room of its tallest part (a node taller than
//     the children stacked beside it takes its own height), and a node stands at
//     the middle of that room, so subtrees never share a row and a branch never
//     leaves the room of the subtree it belongs to.
//   - A branch is a cubic curve with a horizontal tangent at each end, from the
//     middle of the parent's side facing the child to the middle of the child's
//     side facing the parent.
//
// Time and space are linear in the number of nodes; nothing recurses, so a
// chain of any depth is as safe as a fan.

// mindIn is what the layout needs of a node. Nodes are given parent first
// (a parent has a smaller index than its children), index 0 is the root.
type mindIn struct {
	Size   render.Size
	Parent int // -1 for the root
	// Children are indices, in text order.
	Children []int
}

// mindOptions are the gaps of a layout, in pixels.
type mindOptions struct {
	// LevelGap is the space between a node and the column of its children.
	LevelGap int
	// RootGap is the same for the root, which has more branches leaving it than
	// any other node, and whose curves need the room to part.
	RootGap int
	// SiblingGap is the space between two sibling subtrees.
	SiblingGap int
	// Margin surrounds everything.
	Margin int
}

// mindPlaced is where a node goes and where it stands in the tree.
type mindPlaced struct {
	Rect render.Rect
	// Side is -1 for the left of the root, 1 for the right and 0 for the root.
	Side int
	// Depth is the number of branches between the node and the root.
	Depth int
	// Trunk is the index, in text order, of the root's child this node is or
	// descends from; -1 for the root.
	Trunk int
}

// mindBranch is the curve from a parent to a child: a cubic Bezier from P0 to P1
// with control points C1 and C2.
type mindBranch struct {
	From, To   int
	P0, C1, C2 [2]float64
	P1         [2]float64
}

// At is the point of the branch at t, from 0 (the parent) to 1 (the child).
func (b mindBranch) At(t float64) [2]float64 {
	u := 1 - t
	a, c, d, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return [2]float64{a*b.P0[0] + c*b.C1[0] + d*b.C2[0] + e*b.P1[0], a*b.P0[1] + c*b.C1[1] + d*b.C2[1] + e*b.P1[1]}
}

// mindLayout is the geometry of a mindmap, in a pixel space whose origin is the
// top left corner of the picture.
//
// **invariant:** no node's rectangle meets another's; the rectangles of a
// subtree lie in a band of rows that no node outside it uses.
// **invariant:** a branch runs from the side of its parent that faces the child
// to the side of the child that faces the parent, between the two, and meets no
// node's rectangle but those two, and no branch except at a shared end.
// **invariant:** a child stands LevelGap (RootGap for the root's) beyond its parent on the parent's side
// (the root's children on the side the split gave them) and the children of one
// parent are in text order from top to bottom, except the root's left group,
// which reads from the bottom up.
// **invariant:** every rectangle and every branch lies inside Size with
// Margin around it, and every number is finite.
type mindLayout struct {
	Size     render.Size
	Nodes    []mindPlaced
	Branches []mindBranch
}

// layoutMindmap lays out nodes.
//
// **Requires:** in[0] is the root, and every other node's Parent is the index of
// a node before it that lists it among its Children, in the order given.
// **Ensures:** the same input gives the same layout; a nil or empty input gives
// an empty layout.
func layoutMindmap(in []mindIn, opt mindOptions) *mindLayout {
	n := len(in)
	if n == 0 {
		return &mindLayout{}
	}
	lay := &mindLayout{Nodes: make([]mindPlaced, n)}

	// room[i] is the height of the band the subtree of node i takes.
	room := make([]int, n)
	stack := func(kids []int) int {
		if len(kids) == 0 {
			return 0
		}
		h := (len(kids) - 1) * opt.SiblingGap
		for _, k := range kids {
			h += room[k]
		}
		return h
	}
	for i := n - 1; i >= 1; i-- {
		room[i] = max(in[i].Size.H, stack(in[i].Children))
	}
	// The root's children go to the right until the two stacks are as even as
	// the order allows.
	kids := in[0].Children
	split := splitHeights(kids, room, opt.SiblingGap)
	right, left := kids[:split], kids[split:]
	rightH, leftH := stack(right), stack(left)
	total := max(in[0].Size.H, rightH, leftH)

	// Top of each node's band, and its centre line.
	top := make([]int, n)
	side := make([]int, n)
	rootCY := total / 2
	lay.Nodes[0] = mindPlaced{Side: 0, Depth: 0, Trunk: -1}
	x := make([]int, n) // left edge
	x[0] = 0
	place := func(group []int, s int, y0 int, reverse bool) {
		y := y0
		for j := range group {
			c := group[j]
			if reverse {
				c = group[len(group)-1-j]
			}
			top[c], side[c] = y, s
			y += room[c] + opt.SiblingGap
		}
	}
	place(right, 1, rootCY-rightH/2, false)
	place(left, -1, rootCY-leftH/2, true)
	for ti, c := range kids {
		lay.Nodes[c].Trunk = ti
	}

	centre := make([]int, n) // centre line of each node
	centre[0] = rootCY
	for i := 1; i < n; i++ {
		p := in[i].Parent
		s := side[i]
		w, h := in[i].Size.W, in[i].Size.H
		centre[i] = top[i] + room[i]/2
		gap := opt.LevelGap
		if p == 0 {
			gap = opt.RootGap
		}
		if s > 0 {
			x[i] = x[p] + in[p].Size.W + gap
		} else {
			x[i] = x[p] - gap - w
		}
		lay.Nodes[i].Rect = render.Rect{X: x[i], Y: centre[i] - h/2, W: w, H: h}
		lay.Nodes[i].Side = s
		lay.Nodes[i].Depth = lay.Nodes[p].Depth + 1
		if p != 0 {
			lay.Nodes[i].Trunk = lay.Nodes[p].Trunk
		}
		// This node's own children go in a column beside it, top to bottom,
		// centred on its centre line.
		if len(in[i].Children) > 0 {
			y := centre[i] - stack(in[i].Children)/2
			for _, c := range in[i].Children {
				top[c], side[c] = y, s
				y += room[c] + opt.SiblingGap
			}
		}
	}
	w0, h0 := in[0].Size.W, in[0].Size.H
	lay.Nodes[0].Rect = render.Rect{X: 0, Y: rootCY - h0/2, W: w0, H: h0}

	// Shift everything into the margin.
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for _, p := range lay.Nodes {
		r := p.Rect
		minX, minY = min(minX, r.X), min(minY, r.Y)
		maxX, maxY = max(maxX, r.X+r.W), max(maxY, r.Y+r.H)
	}
	dx, dy := opt.Margin-minX, opt.Margin-minY
	for i := range lay.Nodes {
		lay.Nodes[i].Rect.X += dx
		lay.Nodes[i].Rect.Y += dy
	}
	lay.Size = render.Size{W: maxX - minX + 2*opt.Margin, H: maxY - minY + 2*opt.Margin}

	lay.Branches = make([]mindBranch, 0, n-1)
	for i := 1; i < n; i++ {
		p := in[i].Parent
		pr, cr := lay.Nodes[p].Rect, lay.Nodes[i].Rect
		b := mindBranch{From: p, To: i}
		py, cy := float64(pr.Y)+float64(pr.H)/2, float64(cr.Y)+float64(cr.H)/2
		if lay.Nodes[i].Side > 0 {
			b.P0, b.P1 = [2]float64{float64(pr.X + pr.W), py}, [2]float64{float64(cr.X), cy}
		} else {
			b.P0, b.P1 = [2]float64{float64(pr.X), py}, [2]float64{float64(cr.X + cr.W), cy}
		}
		half := (b.P1[0] - b.P0[0]) / 2
		b.C1, b.C2 = [2]float64{b.P0[0] + half, b.P0[1]}, [2]float64{b.P1[0] - half, b.P1[1]}
		lay.Branches = append(lay.Branches, b)
	}
	return lay
}

// splitHeights is how many of the root's children, from the first, go to the
// right: the count that makes the heights of the two stacks (the first count,
// and the rest) most nearly equal. Ties go to the larger right stack, so a root
// with one child puts it on the right.
func splitHeights(kids []int, room []int, gap int) int {
	n := len(kids)
	if n == 0 {
		return 0
	}
	sum := 0
	for _, k := range kids {
		sum += room[k]
	}
	height := func(from, to, total int) int {
		if to <= from {
			return 0
		}
		return total + (to-from-1)*gap
	}
	best, bestDiff := n, math.MaxInt
	pre := 0
	for k := 0; k <= n; k++ {
		if k > 0 {
			pre += room[kids[k-1]]
		}
		diff := height(0, k, pre) - height(k, n, sum-pre)
		if diff < 0 {
			diff = -diff
		}
		// Later k means more on the right, which wins a tie; a stack of nothing
		// against all of them is the worst split and only wins when nothing is better.
		if diff <= bestDiff {
			best, bestDiff = k, diff
		}
	}
	if best == 0 && n > 0 {
		best = 1 // never leave the whole picture on the left
	}
	return best
}
