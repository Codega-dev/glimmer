package golang

import (
	"github.com/ricochet2200/glimmer/editors"
	"go/format"
)

// goFormat runs go/format.Source on the editor's current text and, on
// success, replaces the doc with the formatted output. Caret is preserved
// by (line, column); when reformatting changes line counts the caret
// clamps to the nearest valid position.
//
// On parse error, the doc is left untouched — the analyzer/parser pass
// will already be surfacing the syntax error as a diagnostic, so the
// format command failing silently is the right UX.
func goFormat(e *editors.Editor) bool {
	if !e.Editable() || e.Flavor == nil {
		return true
	}
	src := e.Flavor.Serialize(e.Doc)
	if src == "" {
		return true
	}
	out, err := format.Source([]byte(src))
	if err != nil {
		return true
	}
	formatted := string(out)
	if formatted == src {
		return true
	}

	// Capture caret position by (line, column).
	caretLine, caretCol := goCaretLineCol(e)

	// Swap in the formatted text through the editor's own load path so
	// the OpLog repoints and the layout cache invalidates, then restore
	// the caret (SetSource collapses to the document start) and drop
	// parser diagnostics computed against the pre-format text.
	e.SetSource(formatted)

	// Restore caret. Clamp line + col to the bounds of the new doc.
	newPos := goPositionFromLineCol(e.Doc, caretLine, caretCol)
	e.Selection = editors.Range{Anchor: newPos, Focus: newPos}
	e.Diagnostics = nil
	return true
}

// goCaretLineCol returns the caret's (line, column). Line is the block
// index in doc.Children(); column is the rune offset into the leaf.
// Both are zero-based.
func goCaretLineCol(e *editors.Editor) (int, int) {
	caret := e.Selection.Focus
	if caret.NodeID == "" {
		return 0, 0
	}
	for i, block := range e.Doc.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			if leaf.NodeID() == caret.NodeID {
				return i, caret.Offset
			}
		}
	}
	return 0, 0
}

// goPositionFromLineCol resolves (line, column) to a Position in doc,
// clamping to the doc's bounds.
func goPositionFromLineCol(doc editors.Node, line, col int) editors.Position {
	blocks := doc.Children()
	if len(blocks) == 0 {
		return editors.FirstPosition(doc)
	}
	if line < 0 {
		line = 0
	}
	if line >= len(blocks) {
		line = len(blocks) - 1
	}
	leaves := editors.LeavesInOrder(blocks[line])
	if len(leaves) == 0 {
		return editors.FirstPosition(doc)
	}
	leaf := leaves[0]
	if col < 0 {
		col = 0
	}
	if col > leaf.RuneCount() {
		col = leaf.RuneCount()
	}
	return editors.Position{NodeID: leaf.NodeID(), Offset: col}
}
