package golang

import "unicode"
import "github.com/ricochet2200/glimmer/editors"

// OnTextInput implements bracket / quote auto-close. Returns true when the
// flavor handled the rune (caller skips default insertion). Conservative:
// declines auto-close when the next char is part of an identifier, so
// typing inside `foo|bar` (caret between `o` and `b`) doesn't insert a
// `)` between them.
func (GoFlavor) OnTextInput(e *editors.Editor, r rune) bool {
	if !e.Editable() {
		return false
	}
	switch r {
	case '(':
		return goAutoClosePair(e, '(', ')')
	case '[':
		return goAutoClosePair(e, '[', ']')
	case '{':
		return goAutoClosePair(e, '{', '}')
	case '"':
		return goAutoCloseQuote(e, '"')
	case '`':
		return goAutoCloseQuote(e, '`')
	case ')', ']', '}':
		return goSkipOverCloser(e, r)
	}
	return false
}

// goAutoClosePair inserts opener+closer when the next character isn't
// alphanumeric, then moves the caret between them. Returning false lets
// the editor fall through to a normal opener insert.
func goAutoClosePair(e *editors.Editor, opener, closer rune) bool {
	if isIdentRune(goPeekRune(e)) {
		return false
	}
	pos := e.Selection.Focus
	e.InsertText(pos, string(opener)+string(closer))
	// e.InsertText advances the caret by 2; pull it back to sit between
	// the brackets.
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
		Focus:  editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
	}
	return true
}

// goAutoCloseQuote handles `"` and back-tick. Skip-over when the next
// char already matches; otherwise pair-insert unless the previous char
// looks like an identifier (avoids interfering with raw-string typing
// like `s := "foo"` flowing).
func goAutoCloseQuote(e *editors.Editor, q rune) bool {
	next := goPeekRune(e)
	if next == q {
		// Closing an existing string: just step over it.
		pos := e.Selection.Focus
		e.Selection = editors.Range{
			Anchor: editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
			Focus:  editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
		}
		return true
	}
	if isIdentRune(goPeekPrevRune(e)) || isIdentRune(next) {
		return false
	}
	pos := e.Selection.Focus
	e.InsertText(pos, string(q)+string(q))
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
		Focus:  editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
	}
	return true
}

// goSkipOverCloser moves the caret past a closing bracket if one is
// already present; otherwise lets the rune pass through for normal
// insertion.
func goSkipOverCloser(e *editors.Editor, closer rune) bool {
	if goPeekRune(e) != closer {
		return false
	}
	pos := e.Selection.Focus
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
		Focus:  editors.Position{NodeID: pos.NodeID, Offset: pos.Offset + 1},
	}
	return true
}

// goPeekRune returns the rune at the caret, or 0 when the caret is at
// end of leaf.
func goPeekRune(e *editors.Editor) rune {
	leaf := editors.FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return 0
	}
	runes := []rune(leaf.Text())
	off := e.Selection.Focus.Offset
	if off < 0 || off >= len(runes) {
		return 0
	}
	return runes[off]
}

// goPeekPrevRune returns the rune immediately before the caret, or 0
// when the caret is at offset 0.
func goPeekPrevRune(e *editors.Editor) rune {
	leaf := editors.FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return 0
	}
	runes := []rune(leaf.Text())
	off := e.Selection.Focus.Offset
	if off <= 0 || off > len(runes) {
		return 0
	}
	return runes[off-1]
}

// isIdentRune reports whether r could be part of a Go identifier.
// Returns false for r == 0 (no rune at peek position).
func isIdentRune(r rune) bool {
	if r == 0 {
		return false
	}
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
