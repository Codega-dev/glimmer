package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/render"
)

// This file gives multiline TextInputs the word-wrap a multiline field is
// owed: a long typed line reflows inside the field's width instead of
// painting past its edge (which the bounds-sized paint layer clips, so the
// text simply vanished). Single-line fields never wrap — their width still
// grows with the text exactly as before.
//
// Wrapping reuses the greedy word wrapper the wrapping Label paints with
// (wrapRunes in label.go), so the two agree line for line. Everything that
// assumed one visual row per '\n' — height, scroll window, caret Up/Down and
// Home/End, click mapping, paint, selection — routes through the visual
// lines built here. The rune mapping stays exact because displayText
// preserves rune count and '\n' positions (password bullets are 1:1).

// textWrapLine is one painted row: the display substring with no line
// breaks, plus its rune offset in the display text. starts from wrapRunes
// already index source runes, so a (row, column) pair maps back to an exact
// text index; the single subtlety is the consumed break space — it belongs
// to no row's text but sits inside the upper row's rune range, so callers
// clamp the column to the row text length and the caret lands at the row end.
type textWrapLine struct {
	text  string
	start int
}

// logicalRows counts hard '\n' lines with the Min/MaxRows clamps — the
// pre-wrap row model, kept as the fallback before first layout (no width
// yet) and the single source of the wrap box (see wrapContentWidth).
func (t *TextInput) logicalRows() int {
	if !t.Multiline {
		return 1
	}
	min := t.MinRows
	if min < 1 {
		min = 1
	}
	got := strings.Count(t.text, "\n") + 1
	if got < min {
		got = min
	}
	if t.MaxRows > 0 && got > t.MaxRows {
		got = t.MaxRows
	}
	return got
}

// logicalFieldHeight is fieldHeight under the logical row model: the
// fieldBoxGeom box for the logical rows, floored on the tallest adornment.
// The wrap width derives from it rather than from the visual height: the
// drawn box's adornment margins grow with the visual height, so deriving the
// wrap width from them would feed height back into width.
func (t *TextInput) logicalFieldHeight(st *render.Style) int {
	h := fieldBoxGeom(t.size, t.variant, t.labelOnlyForGeom(), t.logicalRows()).boxH
	if a := t.adornmentHeight(); a > h {
		h = a
	}
	return h
}

// wrapContentWidth is the width soft lines break at for a widget totalW
// wide: the horizontal half of textContentBounds, computed against the
// logical-row height so width never depends on the wrapped height. The drawn
// box only ever insets further (its margins grow with the visual height), so
// it stays a subset of this box and wrapped lines always fit what Draw
// paints. Without adornments — the chat composer, plain form fields — the
// two boxes agree exactly.
func (t *TextInput) wrapContentWidth(st *render.Style, totalW int) int {
	left, right := t.contentBoundsForWidth(st, totalW, t.logicalFieldHeight(st))
	return right - left
}

// wrapLines splits the display text into painted rows at contentW: hard
// breaks always, greedy word-wraps when Multiline and a positive width is
// known. Single-line fields and unknown widths keep the hard-split-only
// path, which is exactly what every caller did before.
func (t *TextInput) wrapLines(st *render.Style, contentW int) []textWrapLine {
	disp := t.displayText()
	if !t.Multiline || contentW <= 0 {
		parts := strings.Split(disp, "\n")
		out := make([]textWrapLine, 0, len(parts))
		off := 0
		for _, p := range parts {
			out = append(out, textWrapLine{text: p, start: off})
			off += len([]rune(p)) + 1
		}
		return out
	}
	lines, starts := wrapRunes([]rune(disp), contentW, render.MeasureUITextWidth, render.UITextPrefixOffsets)
	out := make([]textWrapLine, 0, len(lines))
	for i := range lines {
		out = append(out, textWrapLine{text: lines[i], start: starts[i]})
	}
	return out
}

// visualRowsFor counts painted rows at totalW with the Min/MaxRows clamps.
// totalW <= 0 (no width yet) falls back to the logical count.
func (t *TextInput) visualRowsFor(st *render.Style, totalW int) int {
	if !t.Multiline {
		return 1
	}
	n := len(t.wrapLines(st, t.wrapContentWidth(st, totalW)))
	min := t.MinRows
	if min < 1 {
		min = 1
	}
	if n < min {
		n = min
	}
	if t.MaxRows > 0 && n > t.MaxRows {
		n = t.MaxRows
	}
	return n
}

// wrapWidthNow reports the wrap width at the current bounds, or <= 0 before
// first layout. Geometry that runs at layout/draw/interaction time wraps at
// this width; a non-positive result means "fall back to the logical model".
func (t *TextInput) wrapWidthNow(st *render.Style) int {
	if w := t.Bounds().W; w > 0 {
		return t.wrapContentWidth(st, w)
	}
	return 0
}

// wrapLinesNow wraps at the current bounds width, falling back to hard
// splits before first layout.
func (t *TextInput) wrapLinesNow(st *render.Style) []textWrapLine {
	return t.wrapLines(st, t.wrapWidthNow(st))
}

// wrapLineOf returns the visual row containing rune pos. A position on a
// consumed break space (or a hard '\n') belongs to the upper row and renders
// at its end; len(runes) belongs to the last row.
func wrapLineOf(lines []textWrapLine, totalRunes, pos int) int {
	if pos < 0 {
		pos = 0
	}
	if pos > totalRunes {
		pos = totalRunes
	}
	for i := range lines {
		end := totalRunes
		if i+1 < len(lines) {
			end = lines[i+1].start
		}
		if pos < end {
			return i
		}
	}
	return len(lines) - 1
}

// wrapCol clamps a flat rune index to a column inside row vi's text.
func wrapCol(lines []textWrapLine, vi, pos int) int {
	col := pos - lines[vi].start
	if col < 0 {
		col = 0
	}
	if max := len([]rune(lines[vi].text)); col > max {
		col = max
	}
	return col
}

// wrapCaretX is the px offset of column col inside the row text.
func wrapCaretX(rowText string, col int) int {
	offs := render.UITextCaretOffsets(rowText)
	if col < 0 {
		col = 0
	}
	if col > len(offs)-1 {
		col = len(offs) - 1
	}
	return offs[col]
}

// caretAboveBelowVisual moves the caret up (-1) or down (+1) one painted
// row, preserving the px column so a short row in between doesn't drag the
// caret left for the rest of the travel. At the first/last row it matches
// the logical model's edge behaviour: start/end of text.
func (t *TextInput) caretAboveBelowVisual(lines []textWrapLine, totalRunes, dir int) int {
	vi := wrapLineOf(lines, totalRunes, t.caretPos)
	ni := vi + dir
	if ni < 0 {
		return 0
	}
	if ni >= len(lines) {
		return totalRunes
	}
	x := wrapCaretX(lines[vi].text, wrapCol(lines, vi, t.caretPos))
	return lines[ni].start + render.UITextColumnAt(lines[ni].text, x)
}

// lineStartVisual is the first rune of the painted row holding pos.
func lineStartVisual(lines []textWrapLine, totalRunes, pos int) int {
	return lines[wrapLineOf(lines, totalRunes, pos)].start
}

// lineEndVisual is just past the last painted glyph of the row holding pos
// — the analogue of the logical model's "index of the '\n'".
func lineEndVisual(lines []textWrapLine, totalRunes, pos int) int {
	vi := wrapLineOf(lines, totalRunes, pos)
	end := lines[vi].start + len([]rune(lines[vi].text))
	if end > totalRunes {
		end = totalRunes
	}
	return end
}
