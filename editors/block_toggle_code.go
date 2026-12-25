package editors

import "strings"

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
		lines := strings.Split(cb.CodeText(), "\n")
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   cb.NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		firstLeafID := ""
		lastLeafID := ""
		lastLine := ""
		for i, line := range lines {
			para := NewParagraphNode()
			run := NewTextRunNode(line)
			para.AppendChild(run)
			_ = e.applyOp(&OpInsertNode{
				ParentID: parent.NodeID(),
				Index:    idx + i,
				Inserted: para,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
			if i == 0 {
				firstLeafID = run.NodeID()
			}
			lastLeafID = run.NodeID()
			lastLine = line
		}
		e.Selection = Range{
			Anchor: Position{NodeID: firstLeafID, Offset: 0},
			Focus:  Position{NodeID: lastLeafID, Offset: len([]rune(lastLine))},
		}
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

	lines := make([]string, 0, idxB-idxA+1)
	for i := idxA; i <= idxB; i++ {
		para, ok := parentA.Children()[i].(*ParagraphNode)
		if !ok {
			return
		}
		for _, leaf := range LeavesInOrder(para) {
			if _, ok := leaf.(*TextRunNode); !ok {
				return
			}
		}
		var text string
		for _, leaf := range LeavesInOrder(para) {
			text += leaf.Text()
		}
		lines = append(lines, text)
	}

	for i := idxB; i >= idxA; i-- {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   parentA.Children()[i].NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	cb := NewCodeBlockNode(strings.Join(lines, "\n"), "")
	_ = e.applyOp(&OpInsertNode{
		ParentID: parentA.NodeID(),
		Index:    idxA,
		Inserted: cb,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	leaf := LeavesInOrder(cb)[0]
	codeLen := len([]rune(cb.CodeText()))
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: codeLen},
	}
}
