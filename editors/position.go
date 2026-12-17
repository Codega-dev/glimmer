package editors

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

// NextPosition returns the position one rune to the right of p, walking into
// the next leaf when at end-of-leaf. Returns p unchanged when already at the
// end of the document. When at the end of a run that precedes a HardBreakNode,
// the break is skipped and navigation continues to the run after it.
func NextPosition(doc Node, p Position) Position {
	leaf := FindNode(doc, p.NodeID)
	if leaf == nil {
		return p
	}
	// If this leaf is a HardBreakNode at offset 0, skip to the run after it.
	if isHardBreakLeaf(doc, leaf, p.Offset) {
		return skipOverHardBreak(doc, p, 1)
	}
	if p.Offset < leaf.RuneCount() {
		return Position{NodeID: p.NodeID, Offset: p.Offset + 1}
	}
	// At end of this leaf: jump to start of next leaf.
	leaves := LeavesInOrder(doc)
	for i, l := range leaves {
		if l.NodeID() == p.NodeID && i+1 < len(leaves) {
			nextLeaf := leaves[i+1]
			// If the next leaf is a HardBreakNode, skip past it.
			if isHardBreakLeaf(doc, nextLeaf, 0) {
				return skipOverHardBreak(doc, Position{NodeID: nextLeaf.NodeID(), Offset: 0}, 1)
			}
			return Position{NodeID: leaves[i+1].NodeID(), Offset: 0}
		}
	}
	return p
}

// PrevPosition is the inverse of NextPosition. When at the start of a run that
// follows a HardBreakNode, the break is skipped and navigation continues from
// the run before it.
func PrevPosition(doc Node, p Position) Position {
	if p.Offset > 0 {
		return Position{NodeID: p.NodeID, Offset: p.Offset - 1}
	}
	// At offset 0: jump to end of previous leaf.
	leaves := LeavesInOrder(doc)
	for i, l := range leaves {
		if l.NodeID() == p.NodeID && i > 0 {
			prev := leaves[i-1]
			// If the previous leaf is a HardBreakNode, skip over it.
			if isHardBreakLeaf(doc, prev, 0) {
				return skipOverHardBreak(doc, Position{NodeID: prev.NodeID(), Offset: 0}, -1)
			}
			return Position{NodeID: prev.NodeID(), Offset: prev.RuneCount()}
		}
	}
	return p
}

// normalizePosition maps a Position that names a HardBreakNode to a
// canonical position in the adjacent run. A break at offset 0 maps to
// (run before, len), and offset 1 maps to (run after, 0). All other
// positions are returned unchanged.
func normalizePosition(doc Node, p Position) Position {
	// Check if p names a HardBreakNode at offset 0 or 1.
	if p.Offset == 0 || p.Offset == 1 {
		// Find the HardBreakNode by traversing the tree.
		var hardBreak Node
		walkNodes(doc, func(n Node) bool {
			if hb, ok := n.(*HardBreakNode); ok {
				hardBreak = hb
				return false
			}
			return true
		})
		if hardBreak != nil {
			// Find the parent paragraph.
			parent, _ := FindParent(doc, hardBreak.NodeID())
			if parent != nil {
				// Get the run before the break.
				prevSiblings := []Node{}
				idx := -1
				for i, ch := range parent.Children() {
					if ch.NodeID() == hardBreak.NodeID() {
						idx = i
						break
					}
					prevSiblings = append(prevSiblings, ch)
				}
				if idx > 0 {
					prev := parent.Children()[idx-1]
					if prev.RuneCount() > 0 {
						return Position{NodeID: prev.NodeID(), Offset: prev.RuneCount()}
					}
				}
				// Get the run after the break.
				if idx+1 < len(parent.Children()) {
					next := parent.Children()[idx+1]
					if next.RuneCount() > 0 {
						return Position{NodeID: next.NodeID(), Offset: 0}
					}
				}
			}
		}
	}
	return p
}

// isHardBreakLeaf reports whether the given leaf node is a HardBreakNode at
// the given offset. offset 0 means the position is at the start of the break,
// offset 1 means at the end (after the break's single rune).
func isHardBreakLeaf(doc Node, leaf Node, offset int) bool {
	_, ok := leaf.(*HardBreakNode)
	if !ok {
		return false
	}
	return offset == 0 || offset == 1
}

// skipOverHardBreak moves past a HardBreakNode in the given direction.
// direction > 0: skip forward (to run after the break)
// direction < 0: skip backward (to run before the break)
func skipOverHardBreak(doc Node, p Position, direction int) Position {
	// Find the HardBreakNode's parent paragraph.
	var parent Node
	walkNodes(doc, func(n Node) bool {
		for _, ch := range n.Children() {
			if isHardBreakLeaf(doc, ch, 0) {
				parent = n
				return false
			}
		}
		return true
	})
	if parent == nil {
		return p
	}
	// Find the HardBreakNode's index among siblings.
	hbIdx := -1
	for i, ch := range parent.Children() {
		if isHardBreakLeaf(doc, ch, 0) {
			hbIdx = i
			break
		}
	}
	if hbIdx < 0 {
		return p
	}
	// Get the run before (if direction < 0) or after (if direction > 0).
	if direction < 0 && hbIdx > 0 {
		prev := parent.Children()[hbIdx-1]
		if prev.RuneCount() > 0 {
			return Position{NodeID: prev.NodeID(), Offset: prev.RuneCount()}
		}
	}
	if direction > 0 && hbIdx+1 < len(parent.Children()) {
		next := parent.Children()[hbIdx+1]
		if next.RuneCount() > 0 {
			return Position{NodeID: next.NodeID(), Offset: 0}
		}
	}
	return p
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
