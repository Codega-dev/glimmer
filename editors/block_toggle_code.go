package editors

import "slices"

// codeBlockActiveAtCaret reports whether the block containing the caret's
// focus leaf is a code block.
func codeBlockActiveAtCaret(e *Editor) bool {
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	_, ok := block.(*CodeBlockNode)
	return ok
}

// ToggleCodeBlock converts the selected paragraphs into a single code block,
// or — when the selection sits inside one code block — splits it back into
// one paragraph per line. Code holds plain text only, so inline marks and
// heading levels on the converted paragraphs are dropped. A paragraph that
// holds a non-text leaf (e.g. an embed) is never converted.
func (e *Editor) ToggleCodeBlock() {
	if !e.effectiveEditable() {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()

	start := e.Selection.Start(e.Doc)
	end := e.Selection.End(e.Doc)
	startBlock := BlockOf(e.Doc, start.NodeID)
	endBlock := BlockOf(e.Doc, end.NodeID)

	// Unconvert: selection stays inside one code block.
	if cb, ok := startBlock.(*CodeBlockNode); ok && startBlock == endBlock {
		parent, idx := FindParent(e.Doc, cb.NodeID())
		if parent == nil {
			return
		}
		e.codeToParagraphs(parent, idx, cb)
		return
	}

	// Convert.
	a := startBlock
	b := endBlock
	if a == nil || b == nil {
		return
	}
	parentA, _ := FindParent(e.Doc, a.NodeID())
	parentB, _ := FindParent(e.Doc, b.NodeID())
	if parentA == nil || parentA != parentB {
		return
	}
	idxA, idxB := -1, -1
	for i, ch := range parentA.Children() {
		if ch.NodeID() == a.NodeID() {
			idxA = i
		}
		if ch.NodeID() == b.NodeID() {
			idxB = i
		}
	}
	if idxA < 0 || idxB < 0 || idxA > idxB {
		return
	}

	paras := slices.Clone(parentA.Children()[idxA : idxB+1])
	for _, para := range paras {
		if _, ok := para.(*ParagraphNode); !ok || len(para.Children()) == 0 {
			return
		}
		for _, leaf := range LeavesInOrder(para) {
			if !isTextRun(leaf) {
				return
			}
		}
	}

	// The text moves into the block as it is, in the run it is in: another person may
	// be typing there.
	code := e.oneRun(paras[0])
	for _, para := range paras[1:] {
		line := e.oneRun(para)
		_ = e.applyOp(&OpInsertText{NodeID: code.NodeID(), Offset: code.RuneCount(), Text: "\n", AuthorID: e.Author, Stamp: nextLamportTS()})
		_ = e.applyOp(&OpRemoveNode{NodeID: para.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
		_ = e.applyOp(&OpInsertNode{ParentID: paras[0].NodeID(), Index: 1, Inserted: line.Clone(), AuthorID: e.Author, Stamp: nextLamportTS()})
		_ = e.applyOp(&OpJoinRuns{LeftID: code.NodeID(), RightID: line.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	cb := NewCodeBlockNode("", "")
	cb.SetChildren([]Node{code.Clone()})
	_ = e.applyOp(&OpRemoveNode{NodeID: paras[0].NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	_ = e.applyOp(&OpInsertNode{
		ParentID: parentA.NodeID(),
		Index:    idxA,
		Inserted: cb,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	if leaf := FindNode(e.Doc, code.NodeID()); leaf != nil {
		e.Selection = Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
		}
	}
}

// codeToParagraphs makes cb, child idx of parent, a paragraph for each of its lines.
func (e *Editor) codeToParagraphs(parent Node, idx int, cb *CodeBlockNode) {
	if len(cb.Children()) > 1 {
		e.oneRun(cb)
	}
	first := cb.Children()[0].Clone()
	baseOf(first).attrs = nil // its colours
	para := NewParagraphNode()
	para.AppendChild(first)
	_ = e.applyOp(&OpRemoveNode{NodeID: cb.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx, Inserted: para, AuthorID: e.Author, Stamp: nextLamportTS()})
	lastID := first.NodeID()
	text := []rune(first.Text())
	for i := len(text) - 1; i >= 0; i-- { // the last line first, so that places stay
		if text[i] != '\n' {
			continue
		}
		id := nextNodeID()
		_ = e.applyOp(&OpSplitNode{LeafID: first.NodeID(), Offset: i + 1, NewBlockID: nextNodeID(), NewLeafID: id, AuthorID: e.Author, Stamp: nextLamportTS()})
		_ = e.applyOp(&OpDeleteRange{Range: Range{Anchor: Position{NodeID: first.NodeID(), Offset: i}, Focus: Position{NodeID: first.NodeID(), Offset: i + 1}}, AuthorID: e.Author, Stamp: nextLamportTS()})
		if lastID == first.NodeID() {
			lastID = id
		}
	}
	if last := FindNode(e.Doc, lastID); last != nil {
		e.Selection = Range{
			Anchor: Position{NodeID: first.NodeID(), Offset: 0},
			Focus:  Position{NodeID: lastID, Offset: last.RuneCount()},
		}
	}
}

// oneRun makes the text runs of block, which holds nothing else, one plain run and
// returns that. It is what a code block takes.
func (e *Editor) oneRun(block Node) Node {
	runs := slices.Clone(block.Children())
	for _, run := range runs {
		look := map[string]any{}
		for k := range run.Attrs() {
			look[k] = nil
		}
		e.setLook(run.NodeID(), look)
	}
	for _, run := range runs[1:] {
		_ = e.applyOp(&OpJoinRuns{LeftID: runs[0].NodeID(), RightID: run.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	return FindNode(e.Doc, runs[0].NodeID())
}
