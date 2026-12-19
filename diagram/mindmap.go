package diagram

import "fmt"

// The mindmap kind keeps its tree in the graph: a node per box and an edge
// from each parent to each child, in the order the text gave them. Where a
// child goes among its siblings is the order of the edges that leave its
// parent, and the root is the one node no edge enters.

// Mindmap colouring modes of [MindSettings.ColorBy].
const (
	// MindColorByBranch gives each first-level branch a colour of its own and
	// every descendant of it that colour. It is the default.
	MindColorByBranch = "branch"
	// MindColorByDepth gives every node at one depth one colour, across all
	// branches.
	MindColorByDepth = "depth"
)

// MindSettings are the mindmap options a document may set in front matter or
// an init directive. A nil or empty field is unset: the renderer's default.
// They are read-only: a codec never writes them back.
type MindSettings struct {
	// ColorBy is MindColorByBranch or MindColorByDepth, or "" for the default.
	ColorBy string
	// Padding is the room inside a node, in the renderer's own unit (10 by
	// default).
	Padding *float64
	// MaxNodeWidth is the width a label wraps at, in the renderer's own unit
	// (200 by default).
	MaxNodeWidth *float64
}

func (s MindSettings) clone() MindSettings {
	s.Padding = cloneFloat(s.Padding)
	s.MaxNodeWidth = cloneFloat(s.MaxNodeWidth)
	return s
}

// MindTree reads the tree out of a mindmap's graph.
//
// **Requires:** g is non-nil.
// **Ensures:** Root is the first node no edge enters, "" when there is none;
// Children[id] are the ids of the nodes an edge from id leads to, in edge
// order; Parent[id] is the id an edge into id leaves from; Depth[id] is the
// number of edges between the root and id for every node reachable from it, and
// Order lists those nodes parent-first in the order a reader meets them in the
// text (a node, then its first child's subtree, and so on). A node an edge
// names that the graph does not hold is skipped. A node entered by more than
// one edge keeps the first.
func MindTree(g *GraphData) MindTreeView {
	t := MindTreeView{Parent: map[string]string{}, Children: map[string][]string{}, Depth: map[string]int{}}
	have := map[string]bool{}
	for _, n := range g.Nodes {
		if n != nil {
			have[n.ID] = true
		}
	}
	for _, e := range g.Edges {
		if e == nil || !have[e.From] || !have[e.To] || e.From == e.To {
			continue
		}
		if _, dup := t.Parent[e.To]; dup {
			continue
		}
		t.Parent[e.To] = e.From
		t.Children[e.From] = append(t.Children[e.From], e.To)
	}
	for _, n := range g.Nodes {
		if n != nil {
			if _, entered := t.Parent[n.ID]; !entered {
				t.Root = n.ID
				break
			}
		}
	}
	if t.Root == "" {
		return t
	}
	// Iterative: a document can be thousands of levels deep.
	type frame struct {
		id   string
		next int
	}
	t.Depth[t.Root] = 0
	t.Order = append(t.Order, t.Root)
	stack := []frame{{id: t.Root}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		kids := t.Children[top.id]
		if top.next >= len(kids) {
			stack = stack[:len(stack)-1]
			continue
		}
		c := kids[top.next]
		top.next++
		if _, seen := t.Depth[c]; seen {
			continue
		}
		t.Depth[c] = t.Depth[top.id] + 1
		t.Order = append(t.Order, c)
		stack = append(stack, frame{id: c})
	}
	return t
}

// MindTreeView is the tree of a mindmap; see [MindTree].
type MindTreeView struct {
	Root     string
	Parent   map[string]string
	Children map[string][]string
	Depth    map[string]int
	Order    []string
}

// validateMindmap checks that the graph of a mindmap is one tree: no group, no
// edge that is not from a parent to a child, at most one root, every other
// node entered by exactly one edge, and every node reachable from the root.
func (g *GraphData) validateMindmap() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	if len(g.Groups) > 0 {
		add("a mindmap has no groups")
	}
	have := map[string]bool{}
	for _, n := range g.Nodes {
		if n != nil {
			have[n.ID] = true
		}
	}
	entered := map[string]int{}
	for i, e := range g.Edges {
		if e == nil || !have[e.From] || !have[e.To] {
			continue // reported by the graph's own check
		}
		if e.From == e.To {
			add("mindmap edge %d joins %q to itself", i, e.From)
		}
		entered[e.To]++
	}
	roots := 0
	for _, n := range g.Nodes {
		if n == nil {
			continue
		}
		switch entered[n.ID] {
		case 0:
			roots++
		case 1:
		default:
			add("mindmap node %q has %d parents", n.ID, entered[n.ID])
		}
	}
	if len(g.Nodes) > 0 && roots != 1 {
		add("a mindmap has one root, this one has %d nodes with no parent", roots)
	}
	if len(g.Nodes) > 0 && roots == 1 {
		if t := MindTree(g); len(t.Order) != len(have) {
			add("mindmap holds a cycle: %d of %d nodes are reachable from the root", len(t.Order), len(have))
		}
	}
	return errs
}
