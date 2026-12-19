package inputs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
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
	if len(l.Runs) > 0 {
		return true
	}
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
		scale := float64(ea.FontSize) * render.UIScale() / float64(render.BasicTextHeight)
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

// wrapLineHeight is the wrapped path's per-line height and the lead its glyphs
// sit at: lineMetrics' natural height, spaced by the label's text role's
// LineSpacing when one applies. Spacing applies only without an explicit
// TextAttr — a label carrying its own face keeps natural spacing — and only
// when the role asks for more room than natural: Typography, Inherit
// resolving to Body, with LineSpacing > 1.0 (0 means unset → 1.0, and a value
// below 1.0 acts as 1.0 so glyphs never clip). lineH is round(natural ×
// LineSpacing); the lead is (lineH − natural) / 2 in integer division, so the
// odd pixel falls below the glyphs. lineMetrics itself is unchanged — it keeps
// returning the natural height, which the single-line path and the ascent
// scaling still read.
func (l *Label) wrapLineHeight() (lineH, lead int) {
	natural, _, _ := l.lineMetrics()
	if l.TextAttr != nil {
		return natural, 0
	}
	v := l.Typography
	if v == theme.UITextStyleInherit {
		v = theme.UITextStyleBody
	}
	if ls := theme.Active().Tokens.UITextStyles[v].LineSpacing; ls > 1.0 {
		lineH = int(math.Round(float64(natural) * ls))
		lead = (lineH - natural) / 2
		return lineH, lead
	}
	return natural, 0
}

// wrapRunes splits runes into display lines. The breaking rules live in
// render.WrapRunes (one exported breaker shared by Label/TextInput and, later,
// the styled-run layout); this wrapper keeps the unexported name inputs callers
// and tests use.
func wrapRunes(runes []rune, maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	return render.WrapRunes(runes, maxW, measure, offsets)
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
// because wrapActive short-circuits to here. Lines sit at wrapLineHeight's
// spaced height; a line's glyphs start lead below its top, so spacing widens
// the band without dragging the baseline down with it.
func (l *Label) drawWrapped(layer canvas.Surface, st *render.Style) {
	if len(l.Runs) > 0 {
		l.drawWrappedRuns(layer, st)
		return
	}
	natural, measure, offsets := l.lineMetrics()
	lineH, lead := l.wrapLineHeight()
	innerW := l.wrapInnerW(st)
	lines, starts := l.wrapLayoutLines(innerW, measure, offsets)
	col := l.resolvedTextColor(st)
	attr := l.effectiveAttr()
	// Baseline within each line, scaled with the font: the draw helpers place
	// the baseline at y, so a large (scaled) face needs a proportionally
	// larger ascent or its glyph tops clip above the line box. Reduces to the
	// UI baseline for unscaled text. The scale reads the natural height, not
	// the spaced lineH — the lead already centres the glyphs in the band.
	ascent := render.UITextBaseline
	if natural > render.UITextHeight {
		ascent = natural * render.UITextBaseline / render.UITextHeight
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
		y := lineTop + lead + ascent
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
