package editors

import "github.com/ricochet2200/glimmer/core"

// insertHardBreak handles Shift+Enter: it ends the current visual line
// without starting a new block by inserting a HardBreakNode at the caret.
// It reports whether the key was handled; false lets the key reach the host.
func (e *Editor) insertHardBreak() bool {
	if !e.effectiveEditable() {
		return false
	}
	// A code block holds literal newlines in one run; Shift+Enter is just
	// another newline there.
	if e.insertNewlineInCodeBlock() {
		return true
	}
	p := normalizePosition(e.Doc, e.Selection.Focus)
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return false
	}
	// An embed that fills its whole block has no text position to break
	// at; decline so the host still sees the key.
	if eb, ok := leaf.(*EmbedNode); ok {
		if block := BlockOf(e.Doc, eb.NodeID()); block != nil && block != e.Doc && len(block.Children()) == 1 {
			return false
		}
	}
	// H3-H6 are ATX-only and cannot hold a hard break. Consume the key so
	// nothing changes and no undo entry is recorded.
	if block := BlockOf(e.Doc, p.NodeID); block != nil {
		if lvl, _ := block.Attr("headerLevel").(int); lvl >= 3 && lvl <= 6 {
			return true
		}
	}
	switch leaf.(type) {
	case *TextRunNode, *EmbedNode:
	default:
		return false
	}

	e.beginUndoGroup()
	defer e.endUndoGroup()

	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	p = normalizePosition(e.Doc, e.Selection.Focus)
	leaf = FindNode(e.Doc, p.NodeID)
	switch leaf.(type) {
	case *TextRunNode:
		e.splitRunAtHardBreak(leaf, p.Offset)
		return true
	case *EmbedNode:
		e.insertHardBreakBesideEmbed(leaf, p.Offset)
		return true
	default:
		return false
	}
}

// enterAfterHardBreak handles Enter at the start of the line a hard break
// just ended: after Shift+Enter the writer who presses Enter means a new
// paragraph, so the break is dropped and the paragraph splits instead of
// leaving a break with a trailing remainder behind. It declines (false, no
// op) unless the editor is editable, the selection is collapsed, and the
// caret sits at offset 0 of a text run directly after a hard break, so Enter
// keeps its default binding everywhere else.
func (e *Editor) enterAfterHardBreak() bool {
	if !e.effectiveEditable() || !e.Selection.IsCollapsed() {
		return false
	}
	p := normalizePosition(e.Doc, e.Selection.Focus)
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil || !isTextRun(leaf) || p.Offset != 0 {
		return false
	}
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil || idx == 0 || !isHardBreak(parent.Children()[idx-1]) {
		return false
	}
	breakID := parent.Children()[idx-1].NodeID()

	e.beginUndoGroup()
	defer e.endUndoGroup()
	// Suggesting mode applies directly, as Shift+Enter does: dropping a break
	// and splitting a block are structure, not text, so there is nothing to
	// mark up as an insertion or deletion.
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()

	pos := e.removeInlineLeaf(breakID)
	// Enter splits at the start of the line the break ended, not at the
	// break's own slot: removeInlineLeaf returns the end of the run before
	// it (the Backspace caret), and OpSplitNode moves only the tail of the
	// leaf it splits, so splitting there would leave the rest of the line in
	// the first block. When the caret's run survived the removal, its start
	// is the split point; when it was an empty neighbour that got dropped,
	// the returned position already sits at the end of the line above.
	if run := FindNode(e.Doc, p.NodeID); run != nil && isTextRun(run) {
		pos = Position{NodeID: run.NodeID(), Offset: 0}
	}
	if !pos.IsZero() {
		e.Selection = Range{Anchor: pos, Focus: pos}
	}
	defaultEditorKeymap.Match(core.KeyEnter, 0, e)
	return true
}

// splitRunAtHardBreak splits leaf's text at offset, keeping the head half's
// NodeID, and inserts a hard break plus a tail run after it. The tail run
// inherits the head's attrs (so bold, links and the like survive the split)
// and any stored marks queued at the caret (so Ctrl+B, Shift+Enter, typing
// gives bold text).
func (e *Editor) splitRunAtHardBreak(leaf Node, offset int) {
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return
	}
	runes := []rune(leaf.Text())
	k := offset
	if k < 0 {
		k = 0
	}
	if k > len(runes) {
		k = len(runes)
	}
	marks := e.takeStoredMarks(Position{NodeID: leaf.NodeID(), Offset: k})
	tailText := string(runes[k:])
	if k < len(runes) {
		if err := e.applyOp(&OpDeleteRange{
			Range: Range{
				Anchor: Position{NodeID: leaf.NodeID(), Offset: k},
				Focus:  Position{NodeID: leaf.NodeID(), Offset: len(runes)},
			},
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			return
		}
	}
	if err := e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    idx + 1,
		Inserted: NewHardBreakNode(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return
	}
	tail := NewTextRunNode(tailText)
	if attrs := leaf.Attrs(); attrs != nil {
		for key, value := range attrs {
			tail.SetAttr(key, value)
		}
	}
	for key, value := range marks {
		tail.SetAttr(key, value)
	}
	if err := e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    idx + 2,
		Inserted: tail,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return
	}
	e.Selection = Range{
		Anchor: Position{NodeID: tail.NodeID(), Offset: 0},
		Focus:  Position{NodeID: tail.NodeID(), Offset: 0},
	}
}

// insertHardBreakBesideEmbed inserts a hard break before (offset 0) or after
// (otherwise) an inline embed, adding an empty text run wherever the break
// would otherwise lack a TextRunNode neighbour so the paragraph invariant
// holds. The caret parks at the start of the run after the break.
func (e *Editor) insertHardBreakBesideEmbed(embed Node, offset int) {
	parent, idx := FindParent(e.Doc, embed.NodeID())
	if parent == nil {
		return
	}
	children := parent.Children()
	at := idx
	if offset > 0 {
		at = idx + 1
	}
	var pred, succ Node
	if at > 0 {
		pred = children[at-1]
	}
	if at < len(children) {
		succ = children[at]
	}
	insertNode := func(index int, n Node) bool {
		err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    index,
			Inserted: n,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		return err == nil
	}
	if !isTextRun(pred) {
		if !insertNode(at, NewTextRunNode("")) {
			return
		}
		at++
	}
	if !insertNode(at, NewHardBreakNode()) {
		return
	}
	at++
	caretRun := succ
	if !isTextRun(succ) {
		empty := NewTextRunNode("")
		if !insertNode(at, empty) {
			return
		}
		caretRun = empty
	}
	if caretRun != nil {
		e.Selection = Range{
			Anchor: Position{NodeID: caretRun.NodeID(), Offset: 0},
			Focus:  Position{NodeID: caretRun.NodeID(), Offset: 0},
		}
	}
}
