package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// wrappedLinesNow returns the painted rows at the current bounds width for
// a multiline field that has been laid out, with the display rune count for
// mapping. ok is false for single-line fields and before first layout —
// callers fall back to the logical model.
func (t *TextInput) wrappedLinesNow() (lines []textWrapLine, total int, ok bool) {
	if !t.Multiline {
		return nil, 0, false
	}
	st := t.themedStyle()
	if w := t.wrapWidthNow(st); w > 0 {
		return t.wrapLines(st, w), len([]rune(t.displayText())), true
	}
	return nil, 0, false
}

// caretAboveBelow returns the rune index for the caret moved up (-1) or
// down (+1) one line, preserving the column across the move. Multiline
// fields laid out at a known width travel painted (wrapped) rows keeping
// the px column, so Up/Down step through what the eye sees; otherwise the
// logical-line behaviour applies. Clamps to the destination line's length
// so a long line above doesn't push the caret past the shorter line below.
// The destination is snapped to a character boundary: a wrap, or a column
// count that straddles a cluster, never leaves the caret inside one.
func (t *TextInput) caretAboveBelow(dir int) int {
	if lines, total, ok := t.wrappedLinesNow(); ok {
		return render.SnapGrapheme(t.caretRunes(), t.caretAboveBelowVisual(lines, total, dir))
	}
	runes := t.caretRunes()
	curStart := t.lineStart(t.caretPos)
	col := t.caretPos - curStart
	if dir < 0 {
		if curStart == 0 {
			return 0
		}
		// Previous line ends at curStart-1 (the '\n'); its start is
		// lineStart(curStart-1).
		prevEnd := curStart - 1
		prevStart := t.lineStart(prevEnd)
		prevLen := prevEnd - prevStart
		if col > prevLen {
			col = prevLen
		}
		return render.SnapGrapheme(runes, prevStart+col)
	}
	// Next line: skip to after the next '\n'.
	curEnd := t.lineEnd(t.caretPos)
	if curEnd >= len(runes) {
		return len(runes)
	}
	nextStart := curEnd + 1
	nextEnd := t.lineEnd(nextStart)
	nextLen := nextEnd - nextStart
	if col > nextLen {
		col = nextLen
	}
	return render.SnapGrapheme(runes, nextStart+col)
}

// textContentBounds returns the horizontal extent [left, right] (relative to
// the field's X) available for the value text — after left/right padding, the
// content inset, and any start/end adornments. The single source of truth
// shared by Draw and the click-to-caret hit-test so they always agree.
func (t *TextInput) textContentBounds(st *render.Style) (left, right int) {
	return t.contentBoundsForWidth(st, t.Bounds().W, t.fieldHeight(st))
}

// contentBoundsForWidth is textContentBounds for an explicit total width and
// field height. The wrap model (textinput_wrap.go) computes its break width
// through here against the logical-row height, keeping width independent of
// the wrapped height. A multiline field with a row cap can overflow and show a
// scrollbar, so its right edge is clamped to leave the scrollbar's gutter —
// drawing, wrapping, the caret hit-test and chromeWidth all read this one
// source and agree on the narrowed edge. The clamp only bites when the field's
// right padding is narrower than the gutter.
func (t *TextInput) contentBoundsForWidth(st *render.Style, totalW, fieldH int) (left, right int) {
	left = st.Padding.Left
	right = totalW - st.Padding.Right
	if t.StartAdornment != nil {
		sz := t.StartAdornment.Measure(render.Constraints{})
		vMargin := (fieldH - sz.H) / 2
		if vMargin < 0 {
			vMargin = 0
		}
		gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
		if t.StartAdornmentFlush {
			gap = 0
		}
		left = vMargin + sz.W + gap
	}
	left += t.ContentInsetX
	if t.EndAdornment != nil {
		sz := t.EndAdornment.Measure(render.Constraints{})
		if t.EndAdornmentFlush {
			right = totalW - sz.W - 4
		} else {
			vMargin := (fieldH - sz.H) / 2
			if vMargin < 0 {
				vMargin = 0
			}
			right = totalW - sz.W - vMargin - 8
		}
	}
	if t.Multiline && t.MaxRows > 0 {
		tok := theme.Active().Tokens
		right = min(right, totalW-tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits)))
	}
	return left, right
}

// chromeWidth is the horizontal space the field spends on everything but its
// text: padding, the content inset, and each adornment with the gaps the draw
// path keeps around it. It is read off contentBoundsForWidth — the box Draw
// fits text into — so every natural width built as text + chromeWidth gives
// back a content box exactly as wide as that text. Measure (here and in
// ComboBox) must size through it, never re-add padding and adornment widths
// by hand: a hand sum that keeps fewer pixels than the draw path ellipsizes a
// field laid out at its own natural width.
func (t *TextInput) chromeWidth(st *render.Style) int {
	left, right := t.contentBoundsForWidth(st, 0, t.fieldHeight(st))
	return left - right
}

// naturalTextWidth is the widest single line the field must show without
// dropping anything: the displayed (masked) text and the placeholder. The
// placeholder counts even beside text, so a prompt holds the field open and
// typing into an empty field never shrinks it below the prompt.
func (t *TextInput) naturalTextWidth() int {
	w := render.MeasureUITextWidth(t.placeholder)
	lines := []string{t.displayText()}
	if t.Multiline {
		lines = strings.Split(lines[0], "\n")
	}
	for _, line := range lines {
		if lw := render.MeasureUITextWidth(line); lw > w {
			w = lw
		}
	}
	return w
}

// alignOffset returns the px to shift a line of width lineW rightward so it
// honours Align within the content box [left, right]. Zero (left-anchored)
// when the line doesn't fit — an overflowing field falls back to the start so
// the leading glyphs stay visible.
func (t *TextInput) alignOffset(left, right, lineW int) int {
	avail := right - left
	if t.Align == TextAlignLeft || avail <= lineW {
		return 0
	}
	if t.Align == TextAlignRight {
		return avail - lineW
	}
	return (avail - lineW) / 2 // center
}

// lineStartX is the x (relative to the field) where a line begins once Align
// is applied within the content box [left, right].
func (t *TextInput) lineStartX(left, right int, line string) int {
	return left + t.alignOffset(left, right, render.MeasureUITextWidth(line))
}

// caretFromXY converts an absolute screen point to a rune index, picking the
// line by Y first (multiline) and the column by X within that line. The
// column is hit-tested against the proportional UI face's per-glyph advance,
// offset by the line's alignment, so a click lands on the same glyph boundary
// DrawUIText paints.
//
// The face's column index is only a boundary for single-code-point clusters:
// a family emoji, a flag or a combining accent is several code points painted
// as one glyph, and a click on its second half would otherwise park the caret
// inside it. The result is snapped back to a character boundary, so a click
// and a drag both leave the caret on one the eye can see.
func (t *TextInput) caretFromXY(absX, absY int) int {
	st := t.themedStyle()
	left, right := t.textContentBounds(st)
	// Hit-test against the rendered glyphs: for Password fields that is
	// the bullet run, whose advances differ from the real characters.
	disp := t.displayText()

	if !t.Multiline {
		relX := absX - t.Bounds().X - t.lineStartX(left, right, disp)
		if relX < 0 {
			relX = 0
		}
		return render.SnapGrapheme(t.caretRunes(), render.UITextColumnAt(disp, relX))
	}

	// Multiline: pick the painted row from Y (offset by the scroll window —
	// rows above scrollLine paint off the top), then the column within it.
	// The row origin is shared with drawBody through valueBox: its Y already
	// includes the label row, verticalOffset and the Bare centring term.
	bodyTop := t.Bounds().Y + t.valueBox(st).Y + t.valuePadTop(st)
	relY := absY - bodyTop
	lineH := render.UITextHeight
	if lineH <= 0 {
		lineH = 16
	}
	lines := t.wrapLinesNow(st)
	vline := t.scrollLine + relY/lineH
	if vline < 0 {
		vline = 0
	}
	if vline >= len(lines) {
		vline = len(lines) - 1
	}
	relX := absX - t.Bounds().X - t.lineStartX(left, right, lines[vline].text)
	if relX < 0 {
		relX = 0
	}
	col := lines[vline].start + render.UITextColumnAt(lines[vline].text, relX)
	// A wrap can break inside a cluster; the caret stays on a boundary.
	return render.SnapGrapheme(t.caretRunes(), col)
}
