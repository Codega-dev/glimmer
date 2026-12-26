package editors

import "slices"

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

// joinInto moves the runs of block to the end of holder, the paragraph at the end
// of the list or quote ahead of it. OpJoinNodes cannot say that: it joins two
// blocks side by side, and its inverse leaves the paragraph where it was joined.
func (e *Editor) joinInto(holder, block Node) {
	runs := block.Children()
	if leadingCheckboxEmbed(block) != nil {
		runs = runs[1:]
	}
	runs = slices.Clone(runs)
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if err := e.applyOp(&OpRemoveNode{NodeID: block.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
		return
	}
	for _, run := range runs {
		if isTextRun(run) && run.Text() == "" {
			continue
		}
		_ = e.applyOp(&OpInsertNode{ParentID: holder.NodeID(), Index: len(holder.Children()), Inserted: run.Clone(), AuthorID: e.Author, Stamp: nextLamportTS()})
		if _, code := holder.(*CodeBlockNode); code {
			_ = e.applyOp(&OpJoinRuns{LeftID: holder.Children()[0].NodeID(), RightID: run.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
		}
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
	if holder, _ := FindParent(left, caretTarget.NodeID); holder != nil {
		if _, code := holder.(*CodeBlockNode); code {
			// A code block has one plain run: what is behind the first would be lost.
			if slices.ContainsFunc(block.Children(), func(k Node) bool { return !isTextRun(k) }) {
				return
			}
			e.beginUndoGroup()
			defer e.endUndoGroup()
			e.oneRun(block)
		}
	}
	if holder, _ := FindParent(left, caretTarget.NodeID); holder != nil && holder != left {
		e.joinInto(holder, block)
		e.Selection = Range{Anchor: caretTarget, Focus: caretTarget}
		return
	}
	// OpJoinNodes adds the right block's first run to the left block's last
	// one. When only one of them is a suggestion (or they are different ones)
	// the text needs a run of its own to land in, or document text would
	// become part of a pending insertion.
	if last := leftLeaves[len(leftLeaves)-1]; isTextRun(last) {
		first := block.Children()[0]
		if leadingCheckboxEmbed(block) != nil && len(block.Children()) > 1 {
			first = block.Children()[1]
		}
		if isTextRun(first) && first.Text() != "" && !sameSuggestion(last, first) {
			e.beginUndoGroup()
			defer e.endUndoGroup()
			host := NewTextRunNode("")
			for k, v := range first.Attrs() {
				host.SetAttr(k, v)
			}
			if err := e.applyOp(&OpInsertNode{
				ParentID: left.NodeID(),
				Index:    len(left.Children()),
				Inserted: host,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			}); err != nil {
				return
			}
		}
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
