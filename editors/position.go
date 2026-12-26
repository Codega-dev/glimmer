package editors

import "github.com/ricochet2200/glimmer/render"

// Position identifies a location inside the document tree by the stable ID of
// a leaf (typically a TextRunNode) plus a rune offset within that leaf's
// Text(). NodeIDs survive concurrent edits cleanly, which is what makes this
// shape collab-ready: a path-based position would shift every time a peer
// inserted a sibling block earlier in the doc.
type Position struct {
	NodeID string
	Offset int
}

// IsZero reports whether the Position has not been set. The zero value is
// never a valid Position because NodeIDs are never empty for live nodes.
func (p Position) IsZero() bool { return p.NodeID == "" }

// Range is a selection: an Anchor (where the selection started) and a Focus
// (where the cursor currently is). Anchor and Focus may be in either document
// order; callers needing min/max use Start / End.
type Range struct {
	Anchor Position
	Focus  Position
}

// IsCollapsed reports whether the range covers no characters. Caret-only
// "selections" are collapsed.
func (r Range) IsCollapsed() bool {
	return r.Anchor.NodeID == r.Focus.NodeID && r.Anchor.Offset == r.Focus.Offset
}

// Start returns the earlier of Anchor / Focus in document order.
func (r Range) Start(doc Node) Position {
	if comparePositions(r.Anchor, r.Focus, doc) <= 0 {
		return r.Anchor
	}
	return r.Focus
}

// End returns the later of Anchor / Focus in document order.
func (r Range) End(doc Node) Position {
	if comparePositions(r.Anchor, r.Focus, doc) >= 0 {
		return r.Anchor
	}
	return r.Focus
}

// comparePositions returns -1 if a precedes b, 1 if b precedes a, 0 if equal.
// Equal NodeIDs compare by Offset; otherwise we look up traversal order. This
// is O(n) in the worst case and is meant to be hoisted out of inner loops.
func comparePositions(a, b Position, doc Node) int {
	if a.NodeID == b.NodeID {
		switch {
		case a.Offset < b.Offset:
			return -1
		case a.Offset > b.Offset:
			return 1
		default:
			return 0
		}
	}
	idxA := traversalIndex(doc, a.NodeID)
	idxB := traversalIndex(doc, b.NodeID)
	switch {
	case idxA < idxB:
		return -1
	case idxA > idxB:
		return 1
	default:
		return 0
	}
}

// traversalIndex walks doc in pre-order and returns the index at which `id`
// is encountered, or -1 if not found. Cheap enough for keystroke-rate use on
// short docs.
func traversalIndex(doc Node, id string) int {
	idx := -1
	visited := 0
	walkNodes(doc, func(n Node) bool {
		if idx >= 0 {
			return false
		}
		if n.NodeID() == id {
			idx = visited
			return false
		}
		visited++
		return true
	})
	return idx
}

// FindNode returns the node with the given NodeID, or nil.
func FindNode(root Node, id string) Node {
	if root == nil {
		return nil
	}
	if root.NodeID() == id {
		return root
	}
	for _, ch := range root.Children() {
		if n := FindNode(ch, id); n != nil {
			return n
		}
	}
	return nil
}

// FindParent returns the parent of the node with the given NodeID and the
// child index. Returns (nil, -1) if not found or if id is the root.
func FindParent(root Node, id string) (Node, int) {
	if root == nil {
		return nil, -1
	}
	for i, ch := range root.Children() {
		if ch.NodeID() == id {
			return root, i
		}
		if p, idx := FindParent(ch, id); p != nil {
			return p, idx
		}
	}
	return nil, -1
}

// LeavesInOrder walks the tree pre-order and returns every leaf node. Used
// to compute next/prev caret positions and for selection iteration.
func LeavesInOrder(root Node) []Node {
	var out []Node
	walkNodes(root, func(n Node) bool {
		if n.IsLeaf() {
			out = append(out, n)
			return false
		}
		return true
	})
	return out
}

// navigableLeaves returns every leaf except HardBreakNodes — the leaves a
// caret may name. A hard break ends a visual line but is not a position.
func navigableLeaves(root Node) []Node {
	var out []Node
	walkNodes(root, func(n Node) bool {
		if !n.IsLeaf() {
			return true
		}
		if !isHardBreak(n) {
			out = append(out, n)
		}
		return false
	})
	return out
}

// NextPosition returns the position one visible character to the right of p,
// walking into the next leaf when at end-of-leaf. Inside a text run the step is
// a grapheme cluster (render.NextGrapheme), so a family emoji, a flag or a
// combining accent moves as one character; run boundaries stay a stop of their
// own, and a character split over two runs (an accent with another style) is
// crossed by two steps, one per run. Returns p unchanged when already at the
// end of the document. The rune stream's HardBreakNode slots have no caret
// position: (run before, len) steps straight to (run after, 0).
func NextPosition(doc Node, p Position) Position {
	p = normalizePosition(doc, p)
	leaf := FindNode(doc, p.NodeID)
	if leaf == nil {
		return p
	}
	if p.Offset < leaf.RuneCount() {
		return Position{NodeID: p.NodeID, Offset: nextGraphemeOffset(leaf, p.Offset)}
	}
	leaves := navigableLeaves(doc)
	for i, l := range leaves {
		if l.NodeID() == p.NodeID && i+1 < len(leaves) {
			next := Position{NodeID: leaves[i+1].NodeID(), Offset: 0}
			if joinedNeighbor(doc, l, leaves[i+1]) {
				return NextPosition(doc, next) // the same place: go on
			}
			return next
		}
	}
	return p
}

// PrevPosition is the inverse of NextPosition: one visible character to the
// left, a grapheme cluster inside a text run and a run boundary between runs.
// (run after, 0) steps straight to (run before, len), skipping the
// HardBreakNode between them.
func PrevPosition(doc Node, p Position) Position {
	p = normalizePosition(doc, p)
	if p.Offset > 0 {
		leaf := FindNode(doc, p.NodeID)
		if leaf == nil {
			return p
		}
		return Position{NodeID: p.NodeID, Offset: prevGraphemeOffset(leaf, p.Offset)}
	}
	leaf := FindNode(doc, p.NodeID)
	if leaf == nil {
		return p
	}
	leaves := navigableLeaves(doc)
	for i, l := range leaves {
		if l.NodeID() == p.NodeID && i > 0 {
			prev := Position{NodeID: leaves[i-1].NodeID(), Offset: leaves[i-1].RuneCount()}
			if joinedNeighbor(doc, l, leaves[i-1]) {
				return PrevPosition(doc, prev) // the same place: go on
			}
			return prev
		}
	}
	return p
}

// nextGraphemeOffset is the caret offset one visible character after off in
// leaf: a grapheme cluster step in a text run, one code point for any other
// leaf (an embed or a hard break is a single slot) and for an offset past the
// run's end (a stale position, taken as written).
func nextGraphemeOffset(leaf Node, off int) int {
	if leaf == nil || !isTextRun(leaf) || off >= leaf.RuneCount() {
		return off + 1
	}
	return render.NextGrapheme([]rune(leaf.Text()), off)
}

// prevGraphemeOffset is nextGraphemeOffset's backward twin.
func prevGraphemeOffset(leaf Node, off int) int {
	if leaf == nil || !isTextRun(leaf) || off > leaf.RuneCount() {
		return off - 1
	}
	return render.PrevGrapheme([]rune(leaf.Text()), off)
}

// snapPosition pulls a locally produced position (a click or a drag) back to
// the nearest visible-character boundary, so the caret never lands inside a
// grapheme cluster. It is applied to positions the editor derives from a
// mouse point, not to positions arriving from a peer or an operation: those
// are taken as written.
func snapPosition(doc Node, p Position) Position {
	if p.IsZero() {
		return p
	}
	leaf := FindNode(doc, p.NodeID)
	if leaf == nil || !isTextRun(leaf) || p.Offset <= 0 {
		return p
	}
	return Position{NodeID: p.NodeID, Offset: render.SnapGrapheme([]rune(leaf.Text()), p.Offset)}
}

// normalizePosition maps a Position that names a HardBreakNode to a canonical
// position in the adjacent run: offset 0 maps to (run before, len), offset 1
// maps to (run after, 0). Every other Position is returned unchanged.
// Positions from ops or peers can name a break even though the caret model
// never does.
func normalizePosition(doc Node, p Position) Position {
	if p.IsZero() {
		return p
	}
	leaf := FindNode(doc, p.NodeID)
	if _, ok := leaf.(*HardBreakNode); !ok {
		return p
	}
	switch p.Offset {
	case 0:
		if prev, ok := breakNeighborLeaf(doc, leaf.NodeID(), false); ok {
			return Position{NodeID: prev.NodeID(), Offset: prev.RuneCount()}
		}
	case 1:
		if next, ok := breakNeighborLeaf(doc, leaf.NodeID(), true); ok {
			return Position{NodeID: next.NodeID(), Offset: 0}
		}
	}
	return p
}

// breakNeighborLeaf finds the nearest visible leaf sibling on one side of a
// hard break. The paragraph invariant supplies a TextRunNode directly before
// and after; skipping consecutive breaks keeps a malformed tree from
// stranding a position on a break.
func breakNeighborLeaf(doc Node, breakID string, forward bool) (Node, bool) {
	parent, idx := FindParent(doc, breakID)
	if parent == nil {
		return nil, false
	}
	kids := parent.Children()
	step := -1
	if forward {
		step = 1
	}
	for i := idx + step; i >= 0 && i < len(kids); i += step {
		ch := kids[i]
		if isHardBreak(ch) {
			continue
		}
		if ch.IsLeaf() {
			return ch, true
		}
		return nil, false
	}
	return nil, false
}

// FirstPosition returns the position at the start of the first leaf, or zero
// if the doc has no leaves.
func FirstPosition(doc Node) Position {
	leaves := LeavesInOrder(doc)
	if len(leaves) == 0 {
		return Position{}
	}
	return Position{NodeID: leaves[0].NodeID(), Offset: 0}
}

// LastPosition returns the position at the end of the last leaf, or zero if
// the doc has no leaves.
func LastPosition(doc Node) Position {
	leaves := LeavesInOrder(doc)
	if len(leaves) == 0 {
		return Position{}
	}
	last := leaves[len(leaves)-1]
	return Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
}

// BlockOf returns the nearest enclosing block ancestor of nodeID, or doc if
// nodeID is the doc itself or has no block ancestor.
func BlockOf(doc Node, nodeID string) Node {
	target := FindNode(doc, nodeID)
	if target == nil {
		return doc
	}
	if target.IsBlock() {
		return target
	}
	// Walk up; FindParent gives us one level. Repeat until we hit a block.
	current := target
	for {
		p, _ := FindParent(doc, current.NodeID())
		if p == nil {
			return doc
		}
		if p.IsBlock() {
			return p
		}
		current = p
	}
}
