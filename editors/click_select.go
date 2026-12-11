package editors

import (
	"unicode"

	"github.com/ricochet2200/glimmer/render"
)

// isWordRune reports whether r belongs to an identifier-like word boundary.
// Matches Go identifiers: letters, digits, underscore.
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// SelectWordAtPoint maps a bounds-local point to the word under it and
// selects it, reporting whether anything resolved. It runs the same
// caretFromPoint + selectWordAt path as the editor's own double-click
// handler for hosts that own the gesture while the editor can't receive
// it (a design surface routing the entry double-click through the node
// because the editor is hit-transparent until the session opens).
func (e *Editor) SelectWordAtPoint(local render.Point) bool {
	pos := e.caretFromPoint(local)
	if pos.IsZero() {
		return false
	}
	e.selectWordAt(pos)
	return true
}

// CaretAtPoint collapses the selection onto the document position under
// a bounds-local point. Same programmatic-entry use as SelectWordAtPoint,
// for single-click entry (caret placement rather than word selection).
func (e *Editor) CaretAtPoint(local render.Point) bool {
	pos := e.caretFromPoint(local)
	if pos.IsZero() {
		return false
	}
	e.Selection = Range{Anchor: pos, Focus: pos}
	e.blinkCounter = 0
	e.caretVisible = true
	e.Repaint()
	return true
}

// selectWordAt sets the editor's selection to the word (or single character)
// under pos. If pos is inside or adjacent to a run of word-runes the whole
// run is selected; if it is on a non-word character only that character is
// selected. Does nothing if pos doesn't resolve to a leaf.
func (e *Editor) selectWordAt(pos Position) {
	leaf := FindNode(e.Doc, pos.NodeID)
	if leaf == nil {
		return
	}
	runes := []rune(leaf.Text())
	n := len(runes)
	off := pos.Offset
	if off < 0 {
		off = 0
	}
	if off > n {
		off = n
	}

	// Resolve the rune the cursor is "on". Prefer the rune to the left
	// (caret sits between characters) but fall back to the right.
	idx := off - 1
	if idx < 0 {
		idx = 0
	}
	if n == 0 {
		return
	}

	var start, end int
	if off > 0 && isWordRune(runes[off-1]) {
		// Extend left from off-1, then right from off-1.
		start = off - 1
		for start > 0 && isWordRune(runes[start-1]) {
			start--
		}
		end = off
		for end < n && isWordRune(runes[end]) {
			end++
		}
	} else if off < n && isWordRune(runes[off]) {
		// Cursor is before a word rune.
		start = off
		for start > 0 && isWordRune(runes[start-1]) {
			start--
		}
		end = off + 1
		for end < n && isWordRune(runes[end]) {
			end++
		}
	} else {
		// Non-word character: select just that one character.
		start = idx
		if start >= n {
			start = n - 1
		}
		end = start + 1
	}

	e.Selection = Range{
		Anchor: Position{NodeID: pos.NodeID, Offset: start},
		Focus:  Position{NodeID: pos.NodeID, Offset: end},
	}
	e.blinkCounter = 0
	e.caretVisible = true
	e.broadcastAwareness()
	e.Repaint()
}

// selectLineAt sets the editor's selection to the entire line (block) that
// contains pos. Anchor lands at the first rune of the first leaf; Focus lands
// at the last rune of the last leaf.
func (e *Editor) selectLineAt(pos Position) {
	block := BlockOf(e.Doc, pos.NodeID)
	if block == nil || block == e.Doc {
		return
	}
	leaves := LeavesInOrder(block)
	if len(leaves) == 0 {
		return
	}
	first := leaves[0]
	last := leaves[len(leaves)-1]
	e.Selection = Range{
		Anchor: Position{NodeID: first.NodeID(), Offset: 0},
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}
	e.blinkCounter = 0
	e.caretVisible = true
	e.broadcastAwareness()
	e.Repaint()
}
