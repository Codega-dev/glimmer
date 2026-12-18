package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// defaultEditorKeymap is the editor's built-in bindings. Flavors layer
// their own ahead of this list.
var defaultEditorKeymap = Keymap{
	{Key: core.KeyArrowLeft, Run: func(e *Editor) bool {
		// Arrow with an active selection collapses to the relevant
		// edge (left → start, right → end) without moving further;
		// matches Word / Google Docs / browsers. Without this, the
		// caret would shrink the selection by one rune from focus
		// rather than collapsing it, which is the behaviour most
		// users mistake for "left didn't work".
		if !e.Selection.IsCollapsed() {
			e.moveAndCollapse(e.Selection.Start(e.Doc))
			return true
		}
		e.moveAndCollapse(PrevPosition(e.Doc, e.Selection.Focus))
		return true
	}},
	{Key: core.KeyArrowLeft, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(PrevPosition(e.Doc, e.Selection.Focus))
		return true
	}},
	{Key: core.KeyArrowRight, Run: func(e *Editor) bool {
		if !e.Selection.IsCollapsed() {
			e.moveAndCollapse(e.Selection.End(e.Doc))
			return true
		}
		e.moveAndCollapse(NextPosition(e.Doc, e.Selection.Focus))
		return true
	}},
	{Key: core.KeyArrowRight, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(NextPosition(e.Doc, e.Selection.Focus))
		return true
	}},
	{Key: core.KeyArrowUp, Run: func(e *Editor) bool {
		if e.tryEnterEmbedVertical(e.Selection.Focus, -1) {
			return true
		}
		e.moveAndCollapse(e.movePositionVertical(e.Selection.Focus, -1))
		return true
	}},
	{Key: core.KeyArrowUp, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.movePositionVertical(e.Selection.Focus, -1))
		return true
	}},
	{Key: core.KeyArrowDown, Run: func(e *Editor) bool {
		if e.tryEnterEmbedVertical(e.Selection.Focus, +1) {
			return true
		}
		e.moveAndCollapse(e.movePositionVertical(e.Selection.Focus, +1))
		return true
	}},
	{Key: core.KeyArrowDown, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.movePositionVertical(e.Selection.Focus, +1))
		return true
	}},
	{Key: core.KeyEnter, Run: func(e *Editor) bool {
		// A code block takes literal newlines. Splitting it the way Enter
		// splits a paragraph tore the caret out of the fence and left the next
		// line as a paragraph BELOW the block, so a user could not type a
		// second line of code at all.
		if e.insertNewlineInCodeBlock() {
			e.blinkCounter = 0
			e.Repaint()
			return true
		}
		// Enter on an empty list item exits the list rather than
		// creating a fresh empty item the user would then need a
		// second Backspace to escape from. Matches Notion / Google
		// Docs / Typora.
		if e.exitEmptyListItem(e.Selection.Focus) {
			e.blinkCounter = 0
			e.Repaint()
			return true
		}
		// Enter inside a non-empty list item continues the list with a
		// new item (carrying the tail of a mid-item split), rather than
		// adding a second paragraph inside the same bullet.
		if list, item, idx, _ := e.listItemContext(e.Selection.Focus); list != nil && item != nil && idx >= 0 {
			e.splitListItem(list, item, idx, e.Selection.Focus)
			e.blinkCounter = 0
			e.Repaint()
			return true
		}
		e.SplitNode(e.Selection.Focus)
		e.blinkCounter = 0
		e.Repaint()
		return true
	}},
	{Key: core.KeyBackspace, Run: func(e *Editor) bool {
		if !e.Selection.IsCollapsed() {
			e.DeleteRange(e.Selection)
		} else {
			p := e.Selection.Focus
			if p.Offset > 0 {
				e.DeleteRange(Range{
					Anchor: Position{NodeID: p.NodeID, Offset: p.Offset - 1},
					Focus:  p,
				})
			} else if prev, ok := inlineLeafNeighbor(e.Doc, p, false); ok && e.editable {
				// Offset 0 of a run that still has a previous leaf in
				// its block: delete that neighbour (one rune from the
				// text run, or the whole atomic leaf) instead of
				// demoting or joining blocks, which would drop the
				// caret run's marks.
				e.beginUndoGroup()
				if isAtomicInlineLeaf(prev) {
					pos := e.removeInlineLeaf(prev.NodeID())
					e.endUndoGroup()
					if !pos.IsZero() {
						e.Selection = Range{Anchor: pos, Focus: pos}
					}
				} else {
					n := prev.RuneCount()
					e.DeleteRange(Range{
						Anchor: Position{NodeID: prev.NodeID(), Offset: n - 1},
						Focus:  Position{NodeID: prev.NodeID(), Offset: n},
					})
					e.endUndoGroup()
				}
			} else if e.demoteBlockAtCaret(p) {
				// Heading or list item at offset 0: first Backspace
				// demotes to a plain paragraph rather than merging with
				// the previous block. Matches Notion / Google Docs /
				// Typora — the user almost always wants "make this
				// not a heading" before "join into the previous block".
				// A second Backspace falls through to the join path.
			} else {
				e.JoinNodes(p.NodeID)
			}
		}
		e.blinkCounter = 0
		e.Repaint()
		return true
	}},
	{Key: core.KeyDelete, Run: func(e *Editor) bool {
		if !e.Selection.IsCollapsed() {
			e.DeleteRange(e.Selection)
		} else {
			p := e.Selection.Focus
			leaf := FindNode(e.Doc, p.NodeID)
			if leaf != nil && p.Offset < leaf.RuneCount() {
				e.DeleteRange(Range{
					Anchor: p,
					Focus:  Position{NodeID: p.NodeID, Offset: p.Offset + 1},
				})
			} else if leaf != nil && p.Offset == leaf.RuneCount() {
				if next, ok := inlineLeafNeighbor(e.Doc, p, true); ok && e.editable {
					// End of a run that still has a next leaf in its
					// block: delete that neighbour (the first rune of
					// the next text run, or the whole atomic leaf)
					// instead of joining the next block.
					e.beginUndoGroup()
					if isAtomicInlineLeaf(next) {
						pos := e.removeInlineLeaf(next.NodeID())
						e.endUndoGroup()
						if !pos.IsZero() {
							e.Selection = Range{Anchor: pos, Focus: pos}
						}
					} else {
						e.DeleteRange(Range{
							Anchor: Position{NodeID: next.NodeID(), Offset: 0},
							Focus:  Position{NodeID: next.NodeID(), Offset: 1},
						})
						e.endUndoGroup()
					}
				} else if block := BlockOf(e.Doc, p.NodeID); block != nil {
					// Forward Delete at end of leaf: if a next block exists
					// AND this is the block's last leaf, pull the next block
					// up into this one. Mirrors Backspace's cross-block
					// join at the other edge. Without this, Delete at EOL
					// is a silent no-op — the symmetric counterpart to
					// Backspace at SOL.
					blockLeaves := LeavesInOrder(block)
					isLastLeaf := len(blockLeaves) > 0 &&
						blockLeaves[len(blockLeaves)-1].NodeID() == p.NodeID
					if isLastLeaf {
						parent, blockIdx := FindParent(e.Doc, block.NodeID())
						if parent != nil && blockIdx >= 0 && blockIdx+1 < len(parent.Children()) {
							next := parent.Children()[blockIdx+1]
							nextLeaves := LeavesInOrder(next)
							if len(nextLeaves) > 0 {
								e.JoinNodes(nextLeaves[0].NodeID())
							}
						}
					}
				}
			}
		}
		e.blinkCounter = 0
		e.Repaint()
		return true
	}},
	{Key: core.KeyHome, Run: func(e *Editor) bool {
		e.moveAndCollapse(e.lineBoundary(e.Selection.Focus, false))
		return true
	}},
	{Key: core.KeyHome, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.lineBoundary(e.Selection.Focus, false))
		return true
	}},
	{Key: core.KeyEnd, Run: func(e *Editor) bool {
		e.moveAndCollapse(e.lineBoundary(e.Selection.Focus, true))
		return true
	}},
	{Key: core.KeyEnd, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.lineBoundary(e.Selection.Focus, true))
		return true
	}},
	{Key: core.KeyHome, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.moveAndCollapse(FirstPosition(e.Doc))
		return true
	}},
	{Key: core.KeyHome, Mods: core.ModCtrl | core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(FirstPosition(e.Doc))
		return true
	}},
	{Key: core.KeyEnd, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.moveAndCollapse(LastPosition(e.Doc))
		return true
	}},
	{Key: core.KeyEnd, Mods: core.ModCtrl | core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(LastPosition(e.Doc))
		return true
	}},
	{Key: core.KeyArrowLeft, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.moveAndCollapse(e.wordBoundary(e.Selection.Focus, false))
		return true
	}},
	{Key: core.KeyArrowLeft, Mods: core.ModCtrl | core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.wordBoundary(e.Selection.Focus, false))
		return true
	}},
	{Key: core.KeyArrowRight, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.moveAndCollapse(e.wordBoundary(e.Selection.Focus, true))
		return true
	}},
	{Key: core.KeyArrowRight, Mods: core.ModCtrl | core.ModShift, Run: func(e *Editor) bool {
		e.extendFocus(e.wordBoundary(e.Selection.Focus, true))
		return true
	}},
	// Undo/Redo report handled only when they actually moved history: an
	// editor with nothing of its own to undo must let Ctrl+Z reach the host
	// rather than eat it (same reason as the Ctrl+S binding below).
	{Key: core.KeyZ, Mods: core.ModCtrl, Run: (*Editor).Undo},
	{Key: core.KeyY, Mods: core.ModCtrl, Run: (*Editor).Redo},
	{Key: core.KeyS, Mods: core.ModCtrl, Run: (*Editor).requestSave},
	{Key: core.KeyA, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.Selection = Range{
			Anchor: FirstPosition(e.Doc),
			Focus:  LastPosition(e.Doc),
		}
		e.Repaint()
		return true
	}},
	{Key: core.KeyC, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		// Use the flavor-aware serializer so embeds copy as their text
		// form (e.g. ![alt](url)) instead of the U+FFFC placeholder.
		if text := e.SelectedSerialized(); text != "" {
			_ = clipboard.SetClipboard(text)
		}
		return true
	}},
	{Key: core.KeyX, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		if text := e.SelectedSerialized(); text != "" && e.editable {
			_ = clipboard.SetClipboard(text)
			e.DeleteRange(e.Selection)
		}
		return true
	}},
	{Key: core.KeyV, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		if !e.editable {
			return true
		}
		// Image on the clipboard wins over text — pasting a screenshot or
		// a copied image inserts an image embed (stored via OnInsertImage).
		if e.pasteClipboardImage() {
			return true
		}
		text, err := clipboard.GetClipboard()
		if err != nil || text == "" {
			return true
		}
		// A paste is one user action: deleting any selection plus every
		// per-line insert/split collapses into a single undo group, so
		// one Ctrl+Z reverts the whole paste.
		e.beginUndoGroup()
		if !e.Selection.IsCollapsed() {
			e.DeleteRange(e.Selection)
		}
		// Paste may contain newlines; intra-leaf insert plus split per \n.
		insertWithNewlines(e, text)
		e.endUndoGroup()
		return true
	}},
	{Key: core.KeyPeriod, Mods: core.ModCtrl, Run: func(e *Editor) bool {
		e.ShowQuickFixMenu()
		return true
	}},
	{Key: core.KeyF8, Run: func(e *Editor) bool {
		e.JumpToDiagnostic(+1)
		return true
	}},
	{Key: core.KeyF8, Mods: core.ModShift, Run: func(e *Editor) bool {
		e.JumpToDiagnostic(-1)
		return true
	}},
}

// insertWithNewlines pastes text that may contain '\n', splitting blocks at
// each newline. Mirrors how a user would type the text manually. In the
// markdown family a markdown hard-break line end ("\" or two or more trailing
// spaces before a non-empty line) pastes as a HardBreakNode instead of a block
// split, so copied line breaks round-trip as the break the user sees.
func insertWithNewlines(e *Editor, text string) {
	lines := splitOnNewline(text)
	markdown := isMarkdownFamilyFlavor(e.Flavor)
	for i, line := range lines {
		if i > 0 {
			if !markdown || !pasteHardBreakAtNewline(e, lines[i-1], line) {
				e.SplitNode(e.Selection.Focus)
			}
		}
		if line != "" {
			e.InsertText(e.Selection.Focus, line)
		}
	}
}

// isMarkdownFamilyFlavor reports whether the flavor's copy/serialize path is
// MarkdownFlavor's, whose hard breaks are written as "\"+newline and parse
// back as HardBreakNode. Other flavors keep literal newlines.
func isMarkdownFamilyFlavor(f Flavor) bool {
	if f == nil {
		return false
	}
	switch f.Name() {
	case "markdown", "glimmerdoc", "docx":
		return true
	}
	return false
}

// pasteHardBreakAtNewline turns the newline between pasted lines prev and next
// into a hard break when the markdown text calls for one, reporting whether it
// did. The qualifying marker at the end of prev is removed from the document
// before the break goes in.
func pasteHardBreakAtNewline(e *Editor, prev, next string) bool {
	if next == "" {
		return false
	}
	marker := pasteHardBreakMarker(prev)
	if marker == "" || pasteHardBreakBlocked(e) {
		return false
	}
	caret := e.Selection.Focus
	n := len([]rune(marker))
	if caret.Offset < n {
		return false
	}
	e.DeleteRange(Range{
		Anchor: Position{NodeID: caret.NodeID, Offset: caret.Offset - n},
		Focus:  caret,
	})
	if !e.insertHardBreak() {
		// The block refused the break mid-way: restore today's exact split
		// result by putting the stripped marker back before the newline.
		e.InsertText(e.Selection.Focus, marker)
		return false
	}
	return true
}

// pasteHardBreakMarker returns the trailing marker to drop from a line whose
// newline should become a hard break: the last backslash of an odd trailing
// backslash run, or the whole trailing run of two or more spaces.
func pasteHardBreakMarker(line string) string {
	runes := []rune(line)
	if len(runes) == 0 {
		return ""
	}
	last := runes[len(runes)-1]
	if last == ' ' {
		n := 0
		for i := len(runes) - 1; i >= 0 && runes[i] == ' '; i-- {
			n++
		}
		if n >= 2 {
			return string(runes[len(runes)-n:])
		}
		return ""
	}
	if last == '\\' {
		n := 0
		for i := len(runes) - 1; i >= 0 && runes[i] == '\\'; i-- {
			n++
		}
		if n%2 == 1 {
			return `\`
		}
	}
	return ""
}

// pasteHardBreakBlocked reports whether the caret's block cannot hold a hard
// break, so the newline must split as before: a code block holds literal
// newlines in its run, and H3-H6 are ATX-only (insertHardBreak consumes those
// keys without inserting anything).
func pasteHardBreakBlocked(e *Editor) bool {
	p := normalizePosition(e.Doc, e.Selection.Focus)
	if parent, _ := FindParent(e.Doc, p.NodeID); parent != nil {
		if _, ok := parent.(*CodeBlockNode); ok {
			return true
		}
	}
	if block := BlockOf(e.Doc, p.NodeID); block != nil {
		if lvl, _ := block.Attr("headerLevel").(int); lvl >= 3 && lvl <= 6 {
			return true
		}
	}
	return false
}

func splitOnNewline(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
}
