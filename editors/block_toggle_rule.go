package editors

// topLevelIndex returns the index in e.Doc of the top-level block that
// contains the caret's leaf, or -1 when the caret isn't in the document.
// The caret may sit inside a nested list or blockquote item, so we search
// each document child rather than matching the enclosing block directly.
func topLevelIndex(e *Editor) int {
	for i, b := range e.Doc.Children() {
		if FindNode(b, e.Selection.Focus.NodeID) != nil {
			return i
		}
	}
	return -1
}

// ruleAfterCaretBlock reports whether the document child directly after the
// caret's top-level block is a horizontal rule, which is the state ToggleRule
// flips back off.
func ruleAfterCaretBlock(e *Editor) bool {
	idx := topLevelIndex(e)
	if idx < 0 || idx+1 >= len(e.Doc.Children()) {
		return false
	}
	_, ok := e.Doc.Children()[idx+1].(*ThematicBreakNode)
	return ok
}

// isEmptyParagraph reports whether n is a paragraph holding a single empty
// text run — the placeholder ToggleRule appends below a trailing rule.
func isEmptyParagraph(n Node) bool {
	p, ok := n.(*ParagraphNode)
	if !ok {
		return false
	}
	kids := p.Children()
	if len(kids) != 1 {
		return false
	}
	run, ok := kids[0].(*TextRunNode)
	return ok && run.Text() == ""
}

// ToggleRule inserts a horizontal rule directly after the caret's top-level
// block, or removes the one already there. A rule inserted at the end of the
// document gets an empty paragraph below it so the caret has somewhere to go.
// Both directions run as a single undo step and leave the caret where it was.
func (e *Editor) ToggleRule() {
	if !e.effectiveEditable() {
		return
	}
	idx := topLevelIndex(e)
	if idx < 0 {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()

	if !ruleAfterCaretBlock(e) {
		insertAt := idx + 1
		rule := NewThematicBreakNode()
		if err := e.applyOp(&OpInsertNode{
			ParentID: e.Doc.NodeID(),
			Index:    insertAt,
			Inserted: rule,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			return
		}
		// A rule that ends the document would leave nowhere to put the caret
		// below it, so give it a blank paragraph to land in.
		children := e.Doc.Children()
		if insertAt == len(children)-1 {
			para := NewParagraphNode()
			para.AppendChild(NewTextRunNode(""))
			_ = e.applyOp(&OpInsertNode{
				ParentID: e.Doc.NodeID(),
				Index:    insertAt + 1,
				Inserted: para,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
		}
		return
	}

	ruleIdx := idx + 1
	children := e.Doc.Children()
	ruleID := children[ruleIdx].NodeID()
	// Capture the placeholder paragraph's ID up front: once the rule is gone,
	// the trailing paragraph is still there, and the empty check must use the
	// pre-removal document shape.
	trailingParaID := ""
	if ruleIdx+1 == len(children)-1 && isEmptyParagraph(children[ruleIdx+1]) {
		trailingParaID = children[ruleIdx+1].NodeID()
	}
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   ruleID,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return
	}
	if trailingParaID != "" {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   trailingParaID,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
}
