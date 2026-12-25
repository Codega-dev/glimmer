package editors

import (
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// gutterPaddingLeftDefault and gutterPaddingRightDefault pad the gutter
// contents away from the gutter edges: one grid unit each, resolved at use
// so SpacingBase changes follow. Theme.Editor.Gutter.Padding overrides these.
func gutterPaddingLeftDefault() int { return theme.Active().Tokens.Space(1) }
func gutterPaddingRightDefault() int {
	return theme.Active().Tokens.Space(1)
}

// gutterMarkerSize is the diagnostic marker dot: a size, not spacing, so it
// stays a fixed 4px and does not follow SpacingBase.
const gutterMarkerSize = 4 // conformance:ignore custom-spacing -- diagnostic marker dot size, not spacing

// hasGutter reports whether the active flavor advertises a gutter.
func (e *Editor) hasGutter() bool {
	return e.Flavor != nil && e.Flavor.HasGutter()
}

// gutterWidth returns the pixel width of the gutter strip, or 0 if no
// gutter is active. Width is sized to fit the highest line number plus
// the gutter's padding plus space for a diagnostic marker dot at the
// leftmost edge.
func (e *Editor) gutterWidth() int {
	if !e.hasGutter() {
		return 0
	}
	maxLine := len(e.Doc.Children())
	if maxLine < 1 {
		maxLine = 1
	}
	digits := len(strconv.Itoa(maxLine))
	padL, padR := gutterPaddingLeftDefault(), gutterPaddingRightDefault()
	if g := theme.Active().Editor.Gutter; g != nil {
		padL = g.Padding.Left
		padR = g.Padding.Right
		if padL == 0 {
			padL = gutterPaddingLeftDefault()
		}
		if padR == 0 {
			padR = gutterPaddingRightDefault()
		}
	}
	// Reserve a marker column equal in width to ~one glyph so diagnostics
	// can render without overlapping line numbers.
	return padL + gutterMarkerSize + 2 + digits*render.BasicGlyphAdvance + padR
}

// paintGutter fills the gutter strip and draws line numbers + diagnostic
// markers. Coordinates are bounds-local (the same space drawCachedSelf
// gives Draw).
func (e *Editor) paintGutter(layer canvas.Surface) {
	if !e.hasGutter() {
		return
	}
	st := e.themedStyle()
	gw := e.gutterWidth()
	if gw <= 0 {
		return
	}
	es := theme.Active().Editor

	// Background strip — Editor.Gutter style overrides the GutterBackground token.
	bg := es.GutterBackground
	if es.Gutter != nil && es.Gutter.BackgroundColor != nil {
		bg = *es.Gutter.BackgroundColor
	}
	fillRect(layer, float64(st.Padding.Left), 0,
		float64(gw), float64(e.Bounds().H), bg)

	// Number color — Editor.LineNumber style overrides the GutterText token.
	numCol := es.GutterText
	if es.LineNumber != nil && es.LineNumber.TextColor != nil {
		numCol = *es.LineNumber.TextColor
	}

	// Diagnostic markers indexed by line. A read-only editor paints no
	// lint marks — the dot is an edit affordance — but Diagnostics stays
	// computed and readable by code either way.
	var severityByLine map[int]Severity
	if e.effectiveEditable() {
		severityByLine = e.diagnosticSeverityByLine()
	}

	// Active line index gets a brighter, bold line number so the caret's
	// row stays visually anchored without painting a background stripe.
	activeLine := e.activeLineIndex()
	activeCol := es.GutterActiveText

	padL := gutterPaddingLeftDefault()
	padR := gutterPaddingRightDefault()
	if es.Gutter != nil {
		if es.Gutter.Padding.Left != 0 {
			padL = es.Gutter.Padding.Left
		}
		if es.Gutter.Padding.Right != 0 {
			padR = es.Gutter.Padding.Right
		}
	}
	textRightEdge := st.Padding.Left + gw - padR

	viewportTop := 0
	viewportBottom := e.Bounds().H
	for i, block := range e.Doc.Children() {
		lo, ok := e.layoutCache[block.NodeID()]
		if !ok {
			continue
		}
		// Skip lines entirely outside the visible band; cheap optimization
		// for big files where most lines never reach the screen.
		yTop := lo.Origin.Y - e.offsetY
		if yTop+lo.Size.H < viewportTop || yTop > viewportBottom {
			continue
		}
		baseY := yTop + render.BasicTextBaseline
		// Right-align line number within [padL+marker, textRightEdge].
		label := e.Flavor.GutterText(i)
		if label != "" {
			tw := render.MeasureTextWidth(label)
			if i == activeLine {
				render.DrawRichStyledText(layer, label, textRightEdge-tw, baseY, activeCol, render.TextAttr{Bold: true})
			} else {
				render.DrawBasicText(layer, label, textRightEdge-tw, baseY, numCol)
			}
		}
		// Diagnostic marker (dot) at the leftmost gutter column.
		if sev, ok := severityByLine[i]; ok {
			markerX := st.Padding.Left + padL
			markerY := yTop + (render.BasicTextHeight-gutterMarkerSize)/2
			fillRect(layer, float64(markerX), float64(markerY),
				gutterMarkerSize, gutterMarkerSize, diagnosticColor(sev))
		}
	}
}

// activeLineIndex returns the block index containing the caret, or -1
// if there's no caret or the caret isn't inside any block. Used by the
// gutter painter to render that line's number in a brighter / bold
// style so the caret row reads at a glance without a background fill.
func (e *Editor) activeLineIndex() int {
	if e.Selection.Focus.IsZero() {
		return -1
	}
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil || block == e.Doc {
		return -1
	}
	for i, b := range e.Doc.Children() {
		if b.NodeID() == block.NodeID() {
			return i
		}
	}
	return -1
}

// paintCurrentLine is intentionally a no-op. The active line is now
// indicated by bolding/brightening its gutter number in paintGutter,
// which avoids the "looks like a selection" problem of a translucent
// background stripe.
func (e *Editor) paintCurrentLine(layer canvas.Surface) {}

// diagnosticSeverityByLine returns the highest-severity diagnostic per
// line index. Lines with no diagnostic are absent. Severity ordering:
// Error < Warning < Info < Hint (lowest int wins).
func (e *Editor) diagnosticSeverityByLine() map[int]Severity {
	if len(e.Diagnostics) == 0 {
		return nil
	}
	// Build NodeID → block index lookup for the current doc.
	blockIdx := map[string]int{}
	for i, block := range e.Doc.Children() {
		for _, leaf := range LeavesInOrder(block) {
			blockIdx[leaf.NodeID()] = i
		}
		blockIdx[block.NodeID()] = i
	}
	out := map[int]Severity{}
	for _, d := range e.Diagnostics {
		if !d.InBody() {
			continue
		}
		idx, ok := blockIdx[d.Range.Anchor.NodeID]
		if !ok {
			continue
		}
		if cur, exists := out[idx]; !exists || d.Severity < cur {
			out[idx] = d.Severity
		}
	}
	return out
}
