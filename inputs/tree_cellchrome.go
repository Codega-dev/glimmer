package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TreeCellBorder selects the Tree's per-cell border treatment — the uniform,
// host-visible half of the matrix look. Which cells FILL, and what glyph
// each wears, is per-cell data: declarative CondRules first, the
// CellStyleFor/CellGlyphFor code hooks for what rules can't express;
// whether cells wear borders at all, and what those borders look like, is
// chrome and lives here, settable by variants and the host.
type TreeCellBorder int

const (
	// CellBorderNone leaves cells borderless (the default): separation comes
	// from the row/column rules, if any.
	CellBorderNone TreeCellBorder = iota
	// CellBorderSolid outlines every body cell with a 1px rounded hairline in
	// the effective border color.
	CellBorderSolid
	// CellBorderDashed outlines every body cell with a 1px dashed rounded
	// hairline — the provisional-boundary read the strata matrix uses.
	CellBorderDashed
)

// cellBorderDash / cellBorderGap are the dash rhythm of a dashed cell border,
// in px. Fixed (not fields): the rhythm is part of what "dashed" MEANS here,
// the way the divider weight is fixed at 1dp — a caller that wants a different
// rhythm is asking for a different treatment, not a tuning of this one.
const (
	cellBorderDash = 5.0
	cellBorderGap  = 4.0
)

// TreeCellStyle is one cell's conditional-formatting result: the chrome
// overrides CellStyleFor returns for (node, col) at paint time. Every slot is
// optional — a zero slot keeps the uniform treatment — so a hook only names
// what its condition actually changes.
//
// The strata-matrix example: a count column fills populated cells pink and
// leaves empty ones transparent, while every cell keeps the uniform dashed
// border the variant sets:
//
//	tt.CellStyleFor = func(n *inputs.TreeNode, col int) inputs.TreeCellStyle {
//	    if col != countCol || inputs.CellText(n, col) == "" {
//	        return inputs.TreeCellStyle{} // uniform chrome: dashed border, no fill
//	    }
//	    tok := theme.Active().Tokens
//	    return inputs.TreeCellStyle{Fill: render.WithOpacity(tok.ErrorContainer, 0x60)}
//	}
//
// (CellText is a placeholder for however the host reads its value —
// CellRawValue for field-keyed rows, Texts/Label for positional ones.)
// Pair with CellGlyphFor for the matching "▼ populated / ○ empty" prefix.
type TreeCellStyle struct {
	// Fill paints the cell chip before its widget draws. Zero (transparent
	// black) means no fill — the row or page surface shows through. Derive
	// it from tokens (render.WithOpacity over a container role) so a theme edit
	// cascades; a literal bakes one theme in.
	Fill color.RGBA
	// Border re-inks this cell's border. Zero keeps the uniform
	// CellBorderColor. It never turns the border on or off — CellBorder
	// does that — it only recolors the ring CellBorder already draws.
	Border color.RGBA
	// NoBorder skips this cell's border ring while leaving the fill (when
	// set) in place. Row-header cells that sit outside the chip grid — the
	// strata matrix's operator labels — opt out this way; the variant keeps
	// drawing the uniform ring on every data cell.
	NoBorder bool
}

// effCellBorderColor resolves the per-cell border ink: the CellBorderColor
// override when set, else the derived default recovered as a token-bound
// value so the property panel shows a concrete swatch before anything is
// overridden.
func (tt *Tree) effCellBorderColor() theme.ColorValue {
	tok := theme.Active().Tokens
	return theme.ColorValueForColor(tt.CellBorderColor.Or(tok.Outline))
}

// cellGapPx resolves the inter-chip gap to px: CellGap Space multiples, with
// zero meaning flush (no fallback — unlike RowPadV there is no "default gap"
// to inherit; a grid table has none).
func (tt *Tree) cellGapPx() int {
	if tt.CellGap <= 0 {
		return 0
	}
	return theme.Active().Tokens.Space(float64(tt.CellGap))
}

// cellChromeRect returns the rounded-chip rect cell (node, col) in visible
// row paints behind its widget: the layout column rect (including the col-0
// hierarchy lead, so the chip hugs the content, not the caret gutter) inset
// by half the cell gap on every side so neighbouring chips separate. Empty
// when the gap swallows the rect.
func (tt *Tree) cellChromeRect(node *TreeNode, col, row int) render.Rect {
	rect := tt.columnRectInRow(col, row)
	if col == 0 {
		indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
		checkboxLead := tt.selectionSlot()
		lead := tt.col0LeadOffset(node, checkboxLead, indentCol0)
		rect.X += lead
		rect.W -= lead
	}
	if g := tt.cellGapPx() / 2; g > 0 {
		rect.X += g
		rect.Y += g
		rect.W -= 2 * g
		rect.H -= 2 * g
	}
	if rect.W <= 0 || rect.H <= 0 {
		return render.Rect{}
	}
	return rect
}

// cellStyle resolves the conditional format for (node, col): the first
// matching CondRules entry, overlaid per slot by the CellStyleFor hook's
// result when a hook is installed — rules carry the declarative formatting,
// the hook the predicates too complex for triples, and a hook returning
// TreeCellStyle{} keeps whatever the rules decided. Zero when neither is
// set. Non-header body cells only — callers never consult it for the
// header strip.
func (tt *Tree) cellStyle(node *TreeNode, col int) TreeCellStyle {
	base := tt.condRuleStyle(node, col)
	if tt.CellStyleFor == nil {
		return base
	}
	return overlayCellStyle(base, tt.CellStyleFor(node, col))
}

// condRuleStyle returns the first matching conditional-format rule's style
// for (node, col), or the zero style when no rule matches. Cells compare by
// their display text — the same text the funnel filters on — and every state
// the rule requires must hold (selected = the row in Selected, hovered = the
// hot row, disabled = the node flag). Cell chrome paints over the row washes
// (disabled / selected / hot row fills), so a state-matched cell fill covers
// its row's wash for that cell: the more specific surface wins.
func (tt *Tree) condRuleStyle(node *TreeNode, col int) TreeCellStyle {
	if len(tt.condCompiled) == 0 || node == nil {
		return TreeCellStyle{}
	}
	sel := tt.selected[node]
	hot := tt.hot == node
	dis := node.Disabled
	text := tt.cellDisplayText(node, col)
	resolve := func(ref string) any {
		switch ref {
		case "state.selected":
			return boolCellStr(sel)
		case "state.hovered":
			return boolCellStr(hot)
		case "state.disabled":
			return boolCellStr(dis)
		}
		if c2, ok := tt.columnByRef(ref); ok {
			return tt.cellDisplayText(node, c2)
		}
		return text
	}
	for _, r := range tt.condCompiled {
		if r.col != col {
			continue
		}
		if r.prog == nil {
			continue
		}
		if r.prog.Match(resolve) {
			return r.style
		}
	}
	return TreeCellStyle{}
}

// boolCellStr renders row state for predicate leaves, which compare
// strings: state.selected is "true" exactly when the row is selected.
func boolCellStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// paintCellChrome paints one body cell's behind-widget chrome: the
// conditional fill, then the uniform border ring (solid or dashed) in the
// per-cell ink when overridden, else the effective border color. No-op when
// the tree carries no cell chrome at all (no border treatment and no fill)
// so plain grid tables pay nothing per cell.
func (tt *Tree) paintCellChrome(target canvas.Surface, node *TreeNode, col, row int) {
	st := tt.cellStyle(node, col)
	if tt.CellBorder == CellBorderNone && st.Fill.A == 0 {
		return
	}
	cr := tt.cellChromeRect(node, col, row)
	if cr.W <= 0 || cr.H <= 0 {
		return
	}
	radius := theme.ShapeRadius(tt.Shape(), cr.W, cr.H)
	if st.Fill.A > 0 {
		render.DrawRoundedFilled(target, cr, radius, st.Fill)
	}
	if tt.CellBorder == CellBorderNone || st.NoBorder {
		return
	}
	ink := st.Border
	if ink.A == 0 {
		ink = tt.CellBorderColor.Or(theme.Active().Tokens.Outline)
	}
	// The ring strokes inside cr, so it touches no neighbour: no extra clip
	// is needed beyond the body clip the caller already paints through.
	switch tt.CellBorder {
	case CellBorderDashed:
		render.DrawDashedRoundedOutline(target, cr, radius, 1, cellBorderDash, cellBorderGap, ink)
	default: // CellBorderSolid
		render.DrawRoundedOutline(target, cr, radius, 1, ink)
	}
}

// cellGlyph prefixes the default label cell's text with the CellGlyphFor
// hook's glyph ("▼ 1", "○ —"): glyph plus space before non-empty text, the
// bare glyph when the cell is empty. Empty glyph returns text untouched.
func (tt *Tree) cellGlyph(text string, node *TreeNode, col int) string {
	if tt.CellGlyphFor == nil {
		return text
	}
	g := tt.CellGlyphFor(node, col)
	if g == "" {
		return text
	}
	if text == "" {
		return g
	}
	return g + " " + text
}
