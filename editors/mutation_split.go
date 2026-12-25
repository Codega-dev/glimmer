package editors

// SplitNode splits the block containing p at p. For plain text this is
// "insert a paragraph break at the caret".
func (e *Editor) SplitNode(p Position) {
	if !e.effectiveEditable() || p.NodeID == "" {
		return
	}
	// The caret sits on an atomic embed (or inside an atomic block): there
	// is no text to split, so Enter inserts a fresh empty paragraph beside
	// the block — before it at offset 0, after it otherwise — and parks
	// the caret there. Checkbox-led blocks keep the legacy continuation
	// path below. Mirrors the InsertText embed redirect above.
	if leaf := FindNode(e.Doc, p.NodeID); leaf != nil {
		if _, ok := leaf.(*EmbedNode); ok {
			if block := BlockOf(e.Doc, p.NodeID); block != nil && block != e.Doc &&
				leadingCheckboxEmbed(block) == nil {
				e.insertParagraphBeside(block, p.Offset == 0)
				return
			}
		}
	}
	op := &OpSplitNode{
		LeafID:     p.NodeID,
		Offset:     p.Offset,
		NewBlockID: nextNodeID(),
		NewLeafID:  nextNodeID(),
		AuthorID:   e.Author,
		Stamp:      nextLamportTS(),
	}
	// Continue a checklist: if the caret's block starts with a checkbox
	// embed, the new block gets its own fresh unchecked checkbox.
	if block := BlockOf(e.Doc, p.NodeID); block != nil && leadingCheckboxEmbed(block) != nil {
		op.ContinueCheckbox = true
		op.NewEmbedID = nextNodeID()
	}
	if err := e.applyOp(op); err != nil {
		return
	}
	// Caret moves to the start of the new block's first leaf.
	e.Selection = Range{
		Anchor: Position{NodeID: op.NewLeafID, Offset: 0},
		Focus:  Position{NodeID: op.NewLeafID, Offset: 0},
	}
}

// insertParagraphBeside inserts a fresh empty paragraph immediately before
// (when before is true) or after block, and parks a collapsed caret at its
// start. Used by SplitNode on atomic blocks, which cannot split.
func (e *Editor) insertParagraphBeside(block Node, before bool) {
	parent, idx := FindParent(e.Doc, block.NodeID())
	if parent == nil {
		return
	}
	at := idx + 1
	if before {
		at = idx
	}
	fresh := NewParagraphNode()
	fresh.AppendChild(NewTextRunNode(""))
	if err := e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    at,
		Inserted: fresh,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return
	}
	nl := LeavesInOrder(fresh)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: nl.NodeID(), Offset: 0},
		Focus:  Position{NodeID: nl.NodeID(), Offset: 0},
	}
}

// JoinNodes joins the block containing nodeID with its previous sibling.
// Used by Backspace at offset 0 of a paragraph's first leaf.
func (e *Editor) JoinNodes(nodeID string) {
	if !e.effectiveEditable() || nodeID == "" {
		return
	}
	block := BlockOf(e.Doc, nodeID)
	if block == nil || block == e.Doc {
		return
	}
	parent, idx := FindParent(e.Doc, block.NodeID())
	if parent == nil || idx <= 0 {
		return
	}
	left := parent.Children()[idx-1]
	// Either side atomic (and not a legacy checkbox-led line, which keeps
	// its indicator-drop merge): joining would fold the embed's U+FFFC
	// slot into a text run or drop the embed, so the join is a no-op and
	// the caret stays put. Select across the block to remove it.
	if (blockIsAtomic(left) && leadingCheckboxEmbed(left) == nil) ||
		(blockIsAtomic(block) && leadingCheckboxEmbed(block) == nil) {
		return
	}
	leftLeaves := LeavesInOrder(left)
	if len(leftLeaves) == 0 {
		return
	}
	// Caret target: end of the left block's last leaf, just before we join.
	caretTarget := Position{
		NodeID: leftLeaves[len(leftLeaves)-1].NodeID(),
		Offset: len([]rune(leftLeaves[len(leftLeaves)-1].Text())),
	}
	op := &OpJoinNodes{
		LeftBlockID:  left.NodeID(),
		RightBlockID: block.NodeID(),
		AuthorID:     e.Author,
		Stamp:        nextLamportTS(),
	}
	if err := e.applyOp(op); err != nil {
		return
	}
	e.Selection = Range{Anchor: caretTarget, Focus: caretTarget}
}
