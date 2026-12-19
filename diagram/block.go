package diagram

import (
	"fmt"
	"sort"
)

// The block kind is a grid of boxes. A block is a [Node], a nested block is a
// [Group] (role [GroupBlock]) and a `space` is a [Node] with [BlockData.Space]
// set; the text puts them in a row-by-row order, which is the order of
// [BlockData.Seq], and the grid that order makes is the layout's business.

// BlockColumnsAuto is the value of [BlockData.Columns] and
// [BlockSettings.Columns] for `columns auto`: as many columns as the block has
// children.
const BlockColumnsAuto = -1

// BlockDirections are the words a block arrow's direction list may hold.
var BlockDirections = []string{"right", "left", "up", "down", "x", "y"}

// BlockData is the block-diagram payload of a node or of a nested block (a
// [Group]).
type BlockData struct {
	// Span is the number of columns the block takes (`id:2`); 0 means the text
	// gave none, which reads as 1.
	Span int
	// Columns is the `columns` statement in the body of a nested block: 0 for
	// none, [BlockColumnsAuto] for `columns auto`, else the count.
	Columns int
	// Space marks a node that is a `space` block: an empty cell, [BlockData.Span]
	// wide, with no label and no name.
	Space bool
	// Anon marks a nested block written `block` with no id. Its Group.ID is the
	// reader's own and cannot be written.
	Anon bool
	// Dirs are the directions of a block arrow, as written, in order.
	Dirs []string
	// Seq is where the block stands among all blocks of the document, counted
	// from 1 in the order the text first names them; 0 means placed after every
	// numbered block, in the order the nodes and groups are listed. A block's
	// siblings are ordered by it.
	Seq int
}

func (b BlockData) clone() BlockData {
	b.Dirs = cloneStrings(b.Dirs)
	return b
}

// BlockSpan is the number of columns a block takes, at least 1.
func (b *BlockData) BlockSpan() int {
	if b == nil || b.Span < 1 {
		return 1
	}
	return b.Span
}

// BlockSettings are the facts of a block diagram that belong to the whole
// document: the `columns` statement at the top level and the options its
// configuration may set. Nil on a diagram that sets none.
type BlockSettings struct {
	// Columns is the top-level `columns` statement: 0 for none,
	// [BlockColumnsAuto] for `columns auto`, else the count.
	Columns int
	// Padding is the space between blocks, in the renderer's own unit (8 by
	// default).
	Padding *float64
}

func (s BlockSettings) clone() BlockSettings {
	s.Padding = cloneFloat(s.Padding)
	return s
}

// BlockChild is one block of a row: exactly one of Node and Group is set.
type BlockChild struct {
	Node  *Node
	Group *Group
}

// ID is the id of the node or the group.
func (c BlockChild) ID() string {
	if c.Group != nil {
		return c.Group.ID
	}
	return c.Node.ID
}

func (c BlockChild) seq() int {
	var b *BlockData
	if c.Group != nil {
		b = c.Group.Block
	} else {
		b = c.Node.Block
	}
	if b == nil || b.Seq < 1 {
		return int(^uint(0) >> 1)
	}
	return b.Seq
}

// BlockTree groups the blocks of a block diagram by their parent: the key ""
// holds the blocks at the top level.
//
// **Requires:** g is non-nil.
// **Ensures:** every non-nil node and group appears once, under its parent, and
// the children of a parent are in the order of [BlockData.Seq]; blocks with no
// Seq (or the same one) keep the order of Nodes, then Groups. A node or group
// whose parent is not in the graph is listed under that missing id. The result
// is the same for the same graph.
func BlockTree(g *GraphData) map[string][]BlockChild {
	out := map[string][]BlockChild{}
	for _, n := range g.Nodes {
		if n != nil {
			out[n.Group] = append(out[n.Group], BlockChild{Node: n})
		}
	}
	for _, gr := range g.Groups {
		if gr != nil {
			out[gr.Parent] = append(out[gr.Parent], BlockChild{Group: gr})
		}
	}
	for _, kids := range out {
		sort.SliceStable(kids, func(i, j int) bool { return kids[i].seq() < kids[j].seq() })
	}
	return out
}

// validateBlock checks what only a block diagram has: its groups are blocks,
// the numbers make sense, and nothing an author cannot name is joined by an
// edge.
func (g *GraphData) validateBlock() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	nameless := map[string]bool{}
	dirs := map[string]bool{}
	for _, d := range BlockDirections {
		dirs[d] = true
	}
	check := func(what, id string, b *BlockData) {
		if b == nil {
			return
		}
		switch {
		case b.Span < 0:
			add("%s %q has a negative span", what, id)
		case b.Columns < BlockColumnsAuto:
			add("%s %q has %d columns", what, id, b.Columns)
		case b.Seq < 0:
			add("%s %q has a negative Seq", what, id)
		}
		for _, d := range b.Dirs {
			if !dirs[d] {
				add("%s %q has the arrow direction %q", what, id, d)
			}
		}
	}
	for _, n := range g.Nodes {
		if n == nil {
			continue
		}
		check("block", n.ID, n.Block)
		if n.Block == nil {
			continue
		}
		if n.Block.Space {
			nameless[n.ID] = true
			if n.Label.Raw != "" || n.Shape != "" {
				add("space block %q has a label or a shape", n.ID)
			}
			if n.Block.Columns != 0 || n.Block.Anon || len(n.Block.Dirs) > 0 {
				add("space block %q holds columns, anon or directions", n.ID)
			}
		} else if n.Block.Columns != 0 || n.Block.Anon {
			add("block %q is a node and holds columns or anon", n.ID)
		}
	}
	for _, gr := range g.Groups {
		if gr == nil {
			continue
		}
		if gr.Role != GroupBlock {
			add("group %q of a block diagram is not a block", gr.ID)
		}
		check("nested block", gr.ID, gr.Block)
		if gr.Block != nil {
			if gr.Block.Anon {
				nameless[gr.ID] = true
			}
			if gr.Block.Space || len(gr.Block.Dirs) > 0 {
				add("nested block %q is a space or an arrow", gr.ID)
			}
		}
	}
	if g.Block != nil && g.Block.Columns < BlockColumnsAuto {
		add("the diagram has %d columns", g.Block.Columns)
	}
	for i, e := range g.Edges {
		if e == nil {
			continue
		}
		if nameless[e.From] || nameless[e.To] {
			add("edge %d joins a block that has no name", i)
		}
	}
	return errs
}
