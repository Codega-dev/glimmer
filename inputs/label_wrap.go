package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// emptyLabelW is the width a label with nothing to show still asks for, so a
// placeholder — a data-bound caption before its first value, a fresh drop in the
// host — occupies a visible box instead of collapsing to a hairline. Both
// the wrapped and unwrapped measures apply it, or turning Wrap on would make an
// empty label vanish.
const emptyLabelW = 80

// wrapActive reports whether the multi-line wrapping path applies: wrapping is
// asked for and the text-only layout holds (no icons). Icon + Wrap is not
// supported — iconed labels stay single-line via the path below. The path stays
// active while editing so a wrapping label keeps its multi-line shape (and a
// correctly-placed caret) in place of collapsing to one overflowing line.
//
// TruncationMode's own TruncateWrap counts as asking: it documents itself as
// "wrap to multiple lines", and reading it here is what makes that true. Before,
// every caller had to notice the field did nothing and set Wrap itself.
func (l *Label) wrapActive() bool {
	wrap := l.Wrap || l.Truncate == TruncateWrap
	return wrap && l.Icon == nil && l.IconName == "" &&
		l.EndIcon == nil && l.EndIconName == ""
}

// textWidth measures s in the same face Draw paints this label's text: the
// effective text style variant's face (custom family / weight / em) when one
// applies, else the default UI face. Caret and click geometry route through
// it so they stay aligned with the drawn glyphs — measuring a variant-styled
// label with the default UI face drifts the caret ahead of the last glyph.
func (l *Label) textWidth(s string) int {
	if attr := l.effectiveAttr(); attr != nil {
		return render.MeasureRichText(s, render.EnsureAttrDefaults(*attr))
	}
	return render.MeasureUITextWidth(s)
}

// lineMetrics returns the per-line height, a width measurer, and a prefix-offset
// provider — all honouring the label's effective TextAttr (scaled face) or the
// default UI face. offsets answers the same question measure does, for every
// prefix of a string at once, and exists so wrapping doesn't re-shape one
// substring per rune; the two must resolve the SAME face or a wrapped line would
// break at a width it isn't drawn at.
func (l *Label) lineMetrics() (lineH int, measure func(string) int, offsets func(string) []int) {
	if attr := l.effectiveAttr(); attr != nil {
		ea := render.EnsureAttrDefaults(*attr)
		scale := float64(ea.FontSize) / float64(render.BasicTextHeight)
		if scale <= 0 {
			scale = 1
		}
		h := int(float64(render.BasicTextHeight) * scale)
		if h < render.BasicTextHeight {
			h = render.BasicTextHeight
		}
		// Measure with the exact face/em DrawRichStyledText paints this attr
		// in, so the label's width matches what's drawn and the last glyph
		// isn't clipped (MeasureTextWidthScaled's fixed monospace cell drifts
		// from the real shaped advance).
		return h,
			func(s string) int { return render.MeasureRichText(s, ea) },
			func(s string) []int { return render.RichTextPrefixOffsets(s, ea) }
	}
	return render.UITextHeight, render.MeasureUITextWidth, render.UITextPrefixOffsets
}

// wrapRunes splits runes into display lines: hard breaks at '\n' always, plus
// greedy word-wrapping to maxW when maxW > 0. With maxW <= 0 (no width
// constraint) only the hard breaks apply. Soft breaks happen at the last space
// that fits; that break space is consumed between the two lines. A word wider
// than maxW hard-breaks mid-word.
//
// Every other rune is preserved and starts[i] is the source rune offset where
// line i begins, so a (line, column) pair maps back to an exact index in the
// text. Both the in-place editor's caret and read-only selection need that
// mapping, and both must wrap exactly as Draw paints or the caret / highlight
// drifts off its glyphs — which is why the read-only path shares this wrapper
// instead of a whitespace-collapsing one of its own.
// wrapEstimateSlack is the half-width of the band around the wrap width in
// which a prefix-offset estimate is not trusted to decide a line break on its
// own. Two cumulative offsets are each rounded to a whole pixel independently,
// and shaping a span in isolation can kern its edges differently than the same
// span inside its paragraph — so the estimate can sit a pixel or two either
// side of the true advance. Outside the band that cannot flip the comparison;
// inside it, the break is decided by a real measurement. The band makes the
// fast path exact rather than merely close, which is what lets a wrapped line
// stay a fixed point of its own measured width.
const wrapEstimateSlack = 8

// offsets, when non-nil, supplies cumulative prefix widths for a whole
// paragraph from one shaping pass, and every width question below is answered
// by subtracting two of them. Without it each question re-shapes a fresh
// substring, which makes wrapping quadratic in the paragraph length — the cost
// that made a 100-row dropdown of two-line list items take seconds to open. It
// is an optimisation only: the fallback measures exactly the same spans, and
// wrapEquivalence_test asserts the two agree line for line.
func wrapRunes(runes []rune, maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	flush := func(lo, hi int) {
		lines = append(lines, string(runes[lo:hi]))
		starts = append(starts, lo)
	}
	emitPara := func(pStart, pEnd int) {
		if maxW <= 0 || pEnd <= pStart {
			flush(pStart, pEnd)
			return
		}
		exactWidth := func(lo, hi int) int { return measure(string(runes[lo:hi])) }
		widthOf := exactWidth
		if offsets != nil {
			// A face that normalises (tab expansion, line collapsing) returns a
			// different rune count than it was handed; its offsets can't be
			// indexed by our rune positions, so fall back rather than mis-wrap.
			if off := offsets(string(runes[pStart:pEnd])); len(off) == pEnd-pStart+1 {
				widthOf = func(lo, hi int) int {
					est := off[hi-pStart] - off[lo-pStart]
					if est > maxW-wrapEstimateSlack && est < maxW+wrapEstimateSlack {
						return exactWidth(lo, hi)
					}
					return est
				}
			}
		}
		lineBegin := pStart
		lastSpace := -1
		for j := pStart; j < pEnd; {
			// A break space is consumed between the two lines, so it must not
			// be what pushes the line over: charging the line for a space it
			// will never paint makes the emitted width smaller than the width
			// it was tested at. That gap matters because the natural width
			// Measure reports is the widest emitted line — a caller that lays
			// the label out at that width (shrink-to-fit, as Tree does for a
			// cell) would re-wrap one word earlier and paint more lines than
			// the height it was given accounts for. Skipping the test on a
			// space makes the reported width a fixed point of the wrap.
			if j > lineBegin && runes[j] != ' ' && widthOf(lineBegin, j+1) > maxW {
				if lastSpace > lineBegin {
					flush(lineBegin, lastSpace) // drop the break space from the line
					lineBegin = lastSpace + 1
					lastSpace = -1
					continue // retest j against the new line start
				}
				flush(lineBegin, j) // unbreakable word: hard break
				lineBegin = j
				lastSpace = -1
				continue
			}
			if runes[j] == ' ' {
				lastSpace = j
			}
			j++
		}
		flush(lineBegin, pEnd)
	}
	paraStart := 0
	for i := 0; i <= len(runes); i++ {
		if i == len(runes) || runes[i] == '\n' {
			emitPara(paraStart, i)
			paraStart = i + 1
		}
	}
	return lines, starts
}

// wrapEditLines wraps the live edit buffer for the in-place wrapped editor.
func (l *Label) wrapEditLines(maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	return wrapRunes(l.editBuf, maxW, measure, offsets)
}

// wrapDisplayLines wraps the read-only display text. Offsets index the same
// string SelectedText slices from, so a selection made by clicking a wrapped
// line copies exactly the runes under the highlight.
//
// The wrap is memoised for the UI face (no TextAttr): Measure, Draw and the
// selection geometry each ask for it, and a host relaying out a table measures
// every wrapping cell several times a pass. The UI face depends only on the
// UI scale, so (text, width, scale) is the whole key; a rich-attr face resolves
// through the host's font registry and is wrapped fresh each time.
//
// **invariant:** callers treat the returned slices as read-only.
func (l *Label) wrapDisplayLines(maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	text := l.displayText()
	if l.effectiveAttr() != nil {
		return wrapRunes([]rune(text), maxW, measure, offsets)
	}
	m := &l.wrapMemo
	scale := render.UIScale()
	if m.ok && m.maxW == maxW && m.scale == scale && m.text == text {
		return m.lines, m.starts
	}
	lines, starts = wrapRunes([]rune(text), maxW, measure, offsets)
	*m = labelWrapMemo{ok: true, text: text, maxW: maxW, scale: scale, lines: lines, starts: starts}
	return lines, starts
}

// labelWrapMemo is one memoised wrap of a Label's display text in the UI face.
type labelWrapMemo struct {
	ok     bool
	text   string
	maxW   int
	scale  float64
	lines  []string
	starts []int
}

// wrapLayoutLines returns the lines the wrapped path currently paints — the
// live edit buffer while editing, the display text otherwise.
func (l *Label) wrapLayoutLines(maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	if l.editing {
		return l.wrapEditLines(maxW, measure, offsets)
	}
	return l.wrapDisplayLines(maxW, measure, offsets)
}

// wrapInnerW is the width the wrapped path breaks lines at: the padded bounds
// width, capped by an explicit max-width hint (a wrapping label inside a
// flexible parent is often measured with the parent's full width before a
// fixed-width sibling narrows it). Measure, Draw, and the selection geometry
// all wrap at this width, or the measured line count and the painted one
// disagree.
func (l *Label) wrapInnerW(st *render.Style) int {
	innerW := l.Bounds().W - st.Padding.Left - st.Padding.Right
	if mx := l.Hints.Max.W; mx > 0 {
		if capped := mx - st.Padding.Left - st.Padding.Right; capped < innerW {
			innerW = capped
		}
	}
	return innerW
}

// wrapLineX is the layer-local left edge line ln paints at, honouring Align.
func (l *Label) wrapLineX(ln string, st *render.Style, innerW int, measure func(string) int) int {
	if l.Align == TextAlignLeft || innerW <= 0 {
		return st.Padding.Left
	}
	lw := measure(ln)
	switch l.Align {
	case TextAlignCenter:
		return st.Padding.Left + (innerW-lw)/2
	case TextAlignRight:
		return l.Bounds().W - st.Padding.Right - lw
	}
	return st.Padding.Left
}

// caretLineCol maps an editBuf rune index to a (line, column) over the wrapped
// edit lines: the last line whose start offset is <= cursor, then the column
// within it. A caret at a soft break sits at the end of the upper line; the
// trailing position lands on the final line.
func caretLineCol(starts []int, lines []string, cursor int) (line, col int) {
	for i, s := range starts {
		if s <= cursor {
			line = i
		} else {
			break
		}
	}
	col = cursor - starts[line]
	if n := len([]rune(lines[line])); col > n {
		col = n
	}
	return line, col
}

// drawWrapped paints the wrapped text lines top-down into layer, honouring
// Align per line. Used only when wrapActive() (text-only, no icons). While
// editing it wraps the live buffer (wrapEditLines) and paints the caret /
// select-all highlight on the correct line; read-only it paints the
// click-drag selection highlight, which Draw's single-line path never reaches
// because wrapActive short-circuits to here.
func (l *Label) drawWrapped(layer canvas.Surface, st *render.Style) {
	lineH, measure, offsets := l.lineMetrics()
	innerW := l.wrapInnerW(st)
	lines, starts := l.wrapLayoutLines(innerW, measure, offsets)
	col := l.resolvedTextColor(st)
	attr := l.effectiveAttr()
	// Baseline within each line, scaled with the font: the draw helpers place
	// the baseline at y, so a large (scaled) face needs a proportionally
	// larger ascent or its glyph tops clip above the line box. Reduces to the
	// UI baseline for unscaled text.
	ascent := render.UITextBaseline
	if lineH > render.UITextHeight {
		ascent = lineH * render.UITextBaseline / render.UITextHeight
	}
	selA, selB := 0, 0
	if l.Selectable && !l.editing {
		selA, selB = l.selectionRange()
	}
	for i, ln := range lines {
		x := l.wrapLineX(ln, st, innerW, measure)
		lineTop := st.Padding.Top + i*lineH
		// Select-all highlight (the BeginEdit state) behind each line's text,
		// so the next keystroke visibly replaces the whole buffer.
		if l.editing && l.selectAll && ln != "" {
			if rc, ok := col.(color.RGBA); ok {
				rc = render.WithOpacity(rc, render.SelectionWashOpacity)
				layer.FillRect(image.Rect(x, lineTop+2, x+measure(ln), lineTop+2+lineH-4), rc)
			}
		}
		if selA < selB {
			l.drawWrapSelectionLine(layer, ln, starts[i], x, lineTop, lineH, measure, selA, selB)
		}
		y := lineTop + ascent
		if attr != nil {
			render.DrawRichStyledText(layer, ln, x, y, col, render.EnsureAttrDefaults(*attr))
		} else {
			render.DrawUIText(layer, ln, x, y, col)
		}
	}
	if l.editing && !l.selectAll && len(lines) > 0 {
		cl, cc := caretLineCol(starts, lines, l.editCursor)
		runes := []rune(lines[cl])
		cx := l.wrapLineX(lines[cl], st, innerW, measure) + measure(string(runes[:cc]))
		cyTop := st.Padding.Top + cl*lineH + 2
		layer.FillRect(image.Rect(cx, cyTop, cx+caretWidth, cyTop+lineH-4), col)
	}
}
