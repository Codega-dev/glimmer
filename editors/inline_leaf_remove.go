package editors

// isAtomicInlineLeaf reports whether n is an inline leaf that a boundary
// Backspace or Delete removes whole instead of one rune at a time. A hard
// break is always atomic, and an embed counts as atomic whenever it shares a
// block with a caret's text run — callers only reach this check while scanning
// siblings of that run, so a block whose only leaf is an embed never has a
// caret inside it and never takes this path.
func isAtomicInlineLeaf(n Node) bool {
	switch n.(type) {
	case *HardBreakNode, *EmbedNode:
		return true
	}
	return false
}

// inlineLeafNeighbor returns the nearest leaf before (forward=false) or after
// (forward=true) the caret's run inside the same block, skipping empty text
// runs. Empty runs are placeholders around breaks and embeds, not characters
// the user can see, so a boundary press must look past them to the visible
// neighbour.
func inlineLeafNeighbor(doc Node, p Position, forward bool) (Node, bool) {
	block := BlockOf(doc, p.NodeID)
	if block == nil || block == doc {
		return nil, false
	}
	kids := block.Children()
	idx := -1
	for i, ch := range kids {
		if ch.NodeID() == p.NodeID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, false
	}
	step := -1
	if forward {
		step = 1
	}
	for i := idx + step; i >= 0 && i < len(kids); i += step {
		ch := kids[i]
		if !ch.IsLeaf() {
			return nil, false
		}
		if isTextRun(ch) && ch.RuneCount() == 0 {
			continue
		}
		return ch, true
	}
	return nil, false
}

// removeInlineLeaf removes leafID from its block through the op log, then
// drops an empty text run that became a neighbour so a remaining break keeps
// a text run on each side and no two empty runs sit side by side. Runs are
// never merged because each carries its own marks; when both neighbours are
// empty the later one goes, keeping the caret next to earlier content. The
// caller holds the undo group so a two-op removal still undoes as one gesture.
//
// It returns the caret position where the leaf was: the end of the surviving
// text run before that point, or offset 0 of the surviving run after it when
// no run remains before it.
func (e *Editor) removeInlineLeaf(leafID string) Position {
	parent, idx := FindParent(e.Doc, leafID)
	if parent == nil || idx < 0 || idx >= len(parent.Children()) {
		return Position{}
	}
	kids := parent.Children()
	var left, right Node
	if idx > 0 {
		left = kids[idx-1]
	}
	if idx+1 < len(kids) {
		right = kids[idx+1]
	}
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   leafID,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return Position{}
	}
	boundary := idx
	// Never leave a block with no leaves: an empty run that is already the
	// block's only leaf stays as the block's caret host.
	if len(parent.Children()) > 1 {
		emptyLeft := isTextRun(left) && left.RuneCount() == 0
		emptyRight := isTextRun(right) && right.RuneCount() == 0
		var drop Node
		switch {
		case emptyLeft && emptyRight:
			drop = right
		case emptyLeft:
			drop = left
		case emptyRight:
			drop = right
		}
		if drop != nil {
			err := e.applyOp(&OpRemoveNode{
				NodeID:   drop.NodeID(),
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
			if err == nil && drop == left {
				boundary = idx - 1
			}
		}
	}
	cur := parent.Children()
	if boundary > len(cur) {
		boundary = len(cur)
	}
	for i := boundary - 1; i >= 0; i-- {
		if isTextRun(cur[i]) {
			return Position{NodeID: cur[i].NodeID(), Offset: cur[i].RuneCount()}
		}
	}
	for i := boundary; i < len(cur); i++ {
		if isTextRun(cur[i]) {
			return Position{NodeID: cur[i].NodeID(), Offset: 0}
		}
	}
	// No text run survives on either side (only possible for a block of
	// embeds); park the caret on a live leaf rather than a dead NodeID.
	if len(cur) == 0 {
		return Position{}
	}
	if boundary >= len(cur) {
		last := cur[len(cur)-1]
		return Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
	}
	return Position{NodeID: cur[boundary].NodeID(), Offset: 0}
}
