package editors

import "github.com/ricochet2200/glimmer/dispatch"

// EmbedEdge identifies an edge of a block-level interactive embed, used by
// the directional focus-handoff protocol: the editor tells a FocusableEmbed
// which edge the document caret entered from, and the embed reports which
// edge its own cursor left through.
type EmbedEdge int

const (
	// EmbedEdgeTop is the embed's top edge — the caret entered moving down
	// into the embed, or the embed's cursor left moving up out of it.
	EmbedEdgeTop EmbedEdge = iota
	EmbedEdgeBottom
	EmbedEdgeLeft
	EmbedEdgeRight
)

// FocusableEmbed is the optional extension implemented by an InteractiveEmbed
// whose widget runs its own internal cursor and joins the editor's
// directional focus-handoff protocol. A block-level embed (table, code
// block) implements it so the document caret can walk into the embed with an
// arrow key, the embed's cursor takes over, and when that cursor walks off an
// edge the embed hands the caret back to the document.
//
// The protocol generalises the Esc-only handoff of WireEmbedEsc: instead of a
// single "give focus back" signal it carries direction, so the caret leaves
// the embed on the side the user navigated toward.
//
// **invariant:** EnterFromEdge and the handler installed by SetExitHandler
// are only meaningful while the embed widget holds dispatcher focus; the
// editor focuses the widget immediately before calling EnterFromEdge.
type FocusableEmbed interface {
	InteractiveEmbed
	// EnterFromEdge places the embed's internal cursor as if the document
	// caret crossed into the embed through edge.
	EnterFromEdge(edge EmbedEdge)
	// SetExitHandler installs the callback the embed invokes when its
	// internal cursor leaves through an edge. The editor uses it to place
	// the document caret just before/after the embed and reclaim focus.
	SetExitHandler(func(EmbedEdge))
}

// focusableEmbedByID returns the FocusableEmbed renderer for the embed node
// embedID, or nil when embedID is not a focusable embed.
func (e *Editor) focusableEmbedByID(embedID string) FocusableEmbed {
	if e.Doc == nil {
		return nil
	}
	eb, ok := FindNode(e.Doc, embedID).(*EmbedNode)
	if !ok || eb.Renderer == nil {
		return nil
	}
	fe, _ := eb.Renderer.(FocusableEmbed)
	return fe
}

// focusEmbed hands keyboard control to the FocusableEmbed identified by
// embedID: it installs the exit handler, moves dispatcher focus to the
// embed's widget, and tells the embed which edge the caret entered from.
// Returns false when embedID is not a focusable embed.
func (e *Editor) focusEmbed(embedID string, edge EmbedEdge) bool {
	fe := e.focusableEmbedByID(embedID)
	if fe == nil {
		return false
	}
	fe.SetExitHandler(func(exit EmbedEdge) {
		e.placeCaretAdjacentToEmbed(embedID, exit)
	})
	if w := fe.Widget(); w != nil {
		dispatch.SetFocus(w)
	}
	fe.EnterFromEdge(edge)
	return true
}

// placeCaretAdjacentToEmbed is the exit handler installed by focusEmbed: it
// moves the document caret just before (EmbedEdgeTop/EmbedEdgeLeft) or just
// after (EmbedEdgeBottom/EmbedEdgeRight) the embed's block and returns focus
// to the editor. When the embed sits at the document edge the cursor exits
// toward, an empty paragraph is created so there is somewhere to land.
func (e *Editor) placeCaretAdjacentToEmbed(embedID string, exit EmbedEdge) {
	after := exit == EmbedEdgeBottom || exit == EmbedEdgeRight
	block := BlockOf(e.Doc, embedID)
	if block == nil || block == e.Doc {
		return
	}
	siblings := e.Doc.Children()
	idx := -1
	for i, b := range siblings {
		if b.NodeID() == block.NodeID() {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	target := idx - 1
	if after {
		target = idx + 1
	}
	if target < 0 || target >= len(siblings) {
		// The embed sits at the document edge — make a paragraph to land in.
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(""))
		insertIdx := idx
		if after {
			insertIdx = idx + 1
		}
		_ = e.applyOp(&OpInsertNode{
			ParentID: e.Doc.NodeID(),
			Index:    insertIdx,
			Inserted: para,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		e.moveAndCollapse(FirstPosition(para))
		e.AcceptFocus()
		return
	}
	tb := siblings[target]
	pos := LastPosition(tb) // exiting up — land at the end of the block above
	if after {
		pos = FirstPosition(tb)
	}
	e.moveAndCollapse(pos)
	e.AcceptFocus()
}

// tryEnterEmbedVertical checks whether an Up/Down arrow from caret p would
// land on a block that is a focusable embed; if so it hands focus to that
// embed and returns true. dir = -1 for Up, +1 for Down. Wired ahead of
// movePositionVertical in the Up/Down keymap entries.
func (e *Editor) tryEnterEmbedVertical(p Position, dir int) bool {
	if e.Doc == nil {
		return false
	}
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil || block == e.Doc {
		return false
	}
	siblings := e.Doc.Children()
	idx := -1
	for i, b := range siblings {
		if b.NodeID() == block.NodeID() {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	target := idx + dir
	if target < 0 || target >= len(siblings) {
		return false
	}
	embedID, ok := soleFocusableEmbed(siblings[target])
	if !ok {
		return false
	}
	edge := EmbedEdgeTop // moving down → enter through the top
	if dir < 0 {
		edge = EmbedEdgeBottom // moving up → enter through the bottom
	}
	return e.focusEmbed(embedID, edge)
}

// soleFocusableEmbed reports the NodeID of block's embed when block is a
// paragraph whose only child is a single EmbedNode whose renderer is a
// FocusableEmbed. A table embed is authored as exactly such a paragraph.
func soleFocusableEmbed(block Node) (string, bool) {
	kids := block.Children()
	if len(kids) != 1 {
		return "", false
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok || eb.Renderer == nil {
		return "", false
	}
	if _, ok := eb.Renderer.(FocusableEmbed); !ok {
		return "", false
	}
	return eb.NodeID(), true
}
