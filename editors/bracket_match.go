package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bracketPair maps each bracket rune to its match. Direction is implicit:
// `(` `[` `{` are openers (scan forward), `)` `]` `}` are closers (scan
// backward).
var bracketPair = map[rune]rune{
	'(': ')',
	'[': ']',
	'{': '}',
	')': '(',
	']': '[',
	'}': '{',
}

func bracketIsOpener(r rune) bool { return r == '(' || r == '[' || r == '{' }

// findBracketAtCaret returns the bracket rune adjacent to the caret and
// the position it lives at. Prefers the rune to the LEFT of the caret
// (matching most editors); falls back to the rune to the right. Returns
// 0 + zero Position when neither side has a bracket.
func findBracketAtCaret(doc Node, caret Position) (rune, Position, bool) {
	if caret.NodeID == "" {
		return 0, Position{}, false
	}
	leaf := FindNode(doc, caret.NodeID)
	if leaf == nil {
		return 0, Position{}, false
	}
	runes := []rune(leaf.Text())
	// Look left first.
	if caret.Offset > 0 && caret.Offset-1 < len(runes) {
		r := runes[caret.Offset-1]
		if _, ok := bracketPair[r]; ok {
			return r, Position{NodeID: caret.NodeID, Offset: caret.Offset - 1}, true
		}
	}
	// Then right.
	if caret.Offset < len(runes) {
		r := runes[caret.Offset]
		if _, ok := bracketPair[r]; ok {
			return r, Position{NodeID: caret.NodeID, Offset: caret.Offset}, true
		}
	}
	return 0, Position{}, false
}

// findMatchingBracket walks the doc looking for the matching bracket
// to the one at startPos. opener determines scan direction. Respects
// nesting. Returns false if no match is found before the doc ends.
//
// Best-effort: ignores string / comment context. Works for plain code
// most of the time; misleading inside `"foo}bar"` style literals. The
// fix lives behind a flavor-aware skip predicate (deferred).
func findMatchingBracket(doc Node, startPos Position, openRune rune) (Position, bool) {
	closeRune, ok := bracketPair[openRune]
	if !ok {
		return Position{}, false
	}
	forward := bracketIsOpener(openRune)
	depth := 1
	if forward {
		return scanBracketForward(doc, startPos, openRune, closeRune, &depth)
	}
	return scanBracketBackward(doc, startPos, closeRune, openRune, &depth)
}

func scanBracketForward(doc Node, startPos Position, opener, closer rune, depth *int) (Position, bool) {
	blocks := doc.Children()
	startBlockID := blockIDOf(doc, startPos.NodeID)
	scanning := false
	for _, block := range blocks {
		if !scanning && block.NodeID() != startBlockID {
			continue
		}
		leaves := LeavesInOrder(block)
		if len(leaves) == 0 {
			scanning = true
			continue
		}
		leaf := leaves[0]
		runes := []rune(leaf.Text())
		startOff := 0
		if !scanning && leaf.NodeID() == startPos.NodeID {
			startOff = startPos.Offset + 1
		}
		scanning = true
		for i := startOff; i < len(runes); i++ {
			r := runes[i]
			if r == opener {
				*depth++
			} else if r == closer {
				*depth--
				if *depth == 0 {
					return Position{NodeID: leaf.NodeID(), Offset: i}, true
				}
			}
		}
	}
	return Position{}, false
}

func scanBracketBackward(doc Node, startPos Position, opener, closer rune, depth *int) (Position, bool) {
	blocks := doc.Children()
	startBlockID := blockIDOf(doc, startPos.NodeID)
	// Walk blocks in reverse, starting at startBlockID.
	startIdx := -1
	for i, block := range blocks {
		if block.NodeID() == startBlockID {
			startIdx = i
			break
		}
	}
	if startIdx < 0 {
		return Position{}, false
	}
	for i := startIdx; i >= 0; i-- {
		leaves := LeavesInOrder(blocks[i])
		if len(leaves) == 0 {
			continue
		}
		leaf := leaves[0]
		runes := []rune(leaf.Text())
		endOff := len(runes)
		if leaf.NodeID() == startPos.NodeID {
			endOff = startPos.Offset
		}
		for j := endOff - 1; j >= 0; j-- {
			r := runes[j]
			if r == closer {
				// Walking backward we see closers as new nesting levels.
				*depth++
			} else if r == opener {
				*depth--
				if *depth == 0 {
					return Position{NodeID: leaf.NodeID(), Offset: j}, true
				}
			}
		}
	}
	return Position{}, false
}

// blockIDOf returns the ID of the block that contains nodeID. Falls
// back to the doc's ID when no enclosing block exists.
func blockIDOf(doc Node, nodeID string) string {
	if b := BlockOf(doc, nodeID); b != nil {
		return b.NodeID()
	}
	return doc.NodeID()
}

// paintBracketMatch overlays a soft background on the bracket pair
// adjacent to the caret. No-op when the caret isn't next to a bracket
// or the match isn't found (unbalanced source).
//
// Invariant: bracket matching is an editing affordance, so it paints
// under exactly the caret's own gate. A read-only or unfocused editor
// still holds a Selection (offset 0 on a fresh document), but has no
// caret to anchor the match to and never shows one.
func (e *Editor) paintBracketMatch(layer canvas.Surface) {
	if !e.effectiveEditable() || !e.focused {
		return
	}
	r, pos, ok := findBracketAtCaret(e.Doc, e.Selection.Focus)
	if !ok {
		return
	}
	match, found := findMatchingBracket(e.Doc, pos, r)
	if !found {
		return
	}
	// Editor convention (VS Code, IntelliJ, Sublime): a thin outline rather
	// than a fill. A tinted fill at low alpha washes out against light
	// surfaces; at high alpha it dims the glyph itself. The outline color
	// uses Primary so the accent still reads as a brand-aligned highlight.
	paintBracketCellOutline(layer, e, pos, theme.Active().Tokens.Primary)
	paintBracketCellOutline(layer, e, match, theme.Active().Tokens.Primary)
}

// bracketCellRect returns the viewport rectangle of the single bracket
// rune at p. The X span is the gap between the caret points of p and
// p+1, so it matches the painted glyph in both monospace and
// proportional flavors; a wrap between the two falls back to the scaled
// glyph advance. ok is false when p doesn't address a real rune.
func (e *Editor) bracketCellRect(p Position) (x, y, w, h int, ok bool) {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return 0, 0, 0, 0, false
	}
	runes := []rune(leaf.Text())
	if p.Offset < 0 || p.Offset >= len(runes) {
		return 0, 0, 0, 0, false
	}
	a := e.pointForPosition(p)
	b := e.pointForPosition(Position{NodeID: p.NodeID, Offset: p.Offset + 1})
	scale := 1.0
	if block := BlockOf(e.Doc, p.NodeID); block != nil {
		scale = e.blockRenderScale(block)
	}
	cw := b.X - a.X
	if b.Y != a.Y || cw < 1 {
		cw = render.MainGlyphAdvanceAtScale(scale)
	}
	return a.X, a.Y, cw, metricsFor(e.Flavor).lineHeight(scale), true
}

func paintBracketCellOutline(layer canvas.Surface, e *Editor, p Position, col color.RGBA) {
	xi, yi, wi, hi, ok := e.bracketCellRect(p)
	if !ok {
		return
	}
	x, y, w, h := float64(xi), float64(yi), float64(wi), float64(hi)
	fillRect(layer, x, y, w, 1, col)
	fillRect(layer, x, y+h-1, w, 1, col)
	fillRect(layer, x, y, 1, h, col)
	fillRect(layer, x+w-1, y, 1, h, col)
}
