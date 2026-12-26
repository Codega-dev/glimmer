package inputs

import (
	"fmt"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file is the Tree's text-parts cell: a column whose TextParts list
// several row fields shows them on one line, each run in its own text role,
// composed from one Label per run the way detailCell composes its two lines.

// textPartGapMult is the gap between two runs with no separator, as a Space
// multiple (8dp at the default grid: the inbox mock's subject→snippet gap).
const textPartGapMult = 2

// textPartSeparatorGapMult is the gap either side of a run's separator, as a
// Space multiple.
const textPartSeparatorGapMult = 1

// textPartStyleOptions lists the four TextPartStyle roles by name, for tooling
// that offers a part's style as a pick list.
var textPartStyleOptions = []catalog.FieldOption{
	{Value: TextPartBody, Label: "Body"},
	{Value: TextPartStrong, Label: "Strong"},
	{Value: TextPartMuted, Label: "Muted"},
	{Value: TextPartCaption, Label: "Caption"},
}

// textPartKind is what one child of a text-parts cell is: a run in its role,
// or a separator (which wears the Muted look).
type textPartKind struct {
	style TextPartStyle
	sep   bool
}

// mutedTone reports whether the child's built colour is OnSurfaceVariant
// (Muted, Caption, a separator) rather than the Tree's text tone (Body,
// Strong) — the split the row tint and the disabled restore both read.
func (k textPartKind) mutedTone() bool {
	return k.sep || k.style == TextPartMuted || k.style == TextPartCaption
}

// textPartsCellWidget is the Tree's own one-line cell for a column with
// TextParts. It paints nothing itself — every glyph is one of its Labels —
// and only places them: each run before the last at its natural width, the
// last run in the remainder (ellipsized when short), all on the first run's
// baseline. When the leading runs alone overflow, the run that crosses the
// edge ellipsizes into what is left and every later child gets a zero-size
// rect, so it is neither drawn nor hit-tested. A separator never ends the
// line: one with no run shown after it is hidden too. It never wraps.
//
// **invariant:** its children are exactly the visible runs and separators,
// in order, and kinds is index-aligned with them.
// **invariant:** every child is a *Label.
type textPartsCellWidget struct {
	*textRunLine
	kinds []textPartKind
}

// add appends lbl as the next child, of kind k.
func (c *textPartsCellWidget) add(lbl *Label, k textPartKind) {
	c.AddChild(lbl)
	c.kinds = append(c.kinds, k)
}

// partGapBefore is the space between child i-1 and child i: Space(1) on either
// side of a separator, Space(2) between two runs.
func (c *textPartsCellWidget) partGapBefore(i int) int {
	tk := theme.Active().Tokens
	if c.kinds[i].sep || c.kinds[i-1].sep {
		return tk.Space(textPartSeparatorGapMult)
	}
	return tk.Space(textPartGapMult)
}

// textPartsOwnsCell reports whether (node, col) renders the Tree's own
// text-parts cell: no CellFor overrides it, the node is not the insert draft,
// no CellTemplate owns the cell, and the column lists at least one part.
// cellFor, usesNodeCell and the row-height probe all consult it so what is
// measured is what is drawn; a column with parts never consults ValueIcons.
func (tt *Tree) textPartsOwnsCell(node *TreeNode, col int) bool {
	if tt.CellFor != nil || node == nil || node == tt.draftNode {
		return false
	}
	if col < 0 || col >= len(tt.columns) || len(tt.columns[col].TextParts) == 0 {
		return false
	}
	return !tt.templateOwnsCell(node, col)
}

// textPartText is part i's display text on node: the record's value at the
// part's field path, stringified like any field-keyed cell. A positional row
// (no Record) has only the column's own text, which the first part shows.
func (tt *Tree) textPartText(node *TreeNode, col, i int, part TextPart) string {
	if node.Record == nil {
		if i == 0 {
			return tt.cellDisplayText(node, col)
		}
		return ""
	}
	v, ok := recordPathValue(node.Record, part.Field)
	if !ok {
		return ""
	}
	return cellValueString(v)
}

// textPartsCell builds the display-only text-parts cell for (node, col), or
// nil when textPartsOwnsCell says the column has none. One Label per part
// whose value is non-empty (id <cell>-p<i>), preceded by its separator Label
// (id <cell>-s<i>, the Muted look) when the part has one and an earlier run
// showed; an empty part drops together with its separator.
func (tt *Tree) textPartsCell(node *TreeNode, col int) core.Widget {
	if !tt.textPartsOwnsCell(node, col) {
		return nil
	}
	cell := &textPartsCellWidget{textRunLine: newTextRunLine(tt.cellID(node, col))}
	cell.SetSelf(cell)
	cell.gapBefore = cell.partGapBefore
	cell.dropTrailing = func(shown int) bool { return cell.kinds[shown-1].sep }
	shown := false
	for i, part := range tt.columns[col].TextParts {
		text := tt.textPartText(node, col, i, part)
		if text == "" {
			continue
		}
		if shown && part.Separator != "" {
			sep := NewLabel(fmt.Sprintf("%s-s%d", cell.ID(), i), part.Separator)
			sep.SetSelectable(false)
			tt.styleTextPartRun(sep, TextPartMuted)
			cell.add(sep, textPartKind{style: TextPartMuted, sep: true})
		}
		lbl := NewLabel(fmt.Sprintf("%s-p%d", cell.ID(), i), text)
		lbl.Truncate = TruncateEllipsis
		tt.styleTextPartRun(lbl, part.Style)
		cell.add(lbl, textPartKind{style: part.Style})
		shown = true
	}
	return cell
}

// styleTextPartRun gives lbl the look of style. Body is exactly the default
// cell's plain label (the Tree's text tone copied into an explicit style);
// Strong is the Strong role; Muted and Caption wear OnSurfaceVariant, and
// Caption the Caption role. An unknown style reads as Body.
func (tt *Tree) styleTextPartRun(lbl *Label, style TextPartStyle) {
	tok := theme.Active().Tokens
	switch style {
	case TextPartStrong:
		lbl.Typography = theme.UITextStyleStrong
		tt.restoreTreeTone(lbl)
	case TextPartCaption:
		lbl.Typography = theme.UITextStyleCaption
		lbl.SetTextColor(tok.OnSurfaceVariant)
	case TextPartMuted:
		lbl.Typography = theme.UITextStyleInherit
		lbl.SetTextColor(tok.OnSurfaceVariant)
	default:
		lbl.Typography = theme.UITextStyleInherit
		tt.restoreTreeTone(lbl)
	}
}

// restoreTreeTone puts lbl back on the Tree's text tone with no TextColor
// overlay: the host text tone copied into an explicit style, else none —
// the assignment defaultCellFor makes at build.
func (tt *Tree) restoreTreeTone(lbl *Label) {
	lbl.TextColor = theme.ColorValue{}
	if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		c := *st.TextColor
		lbl.SetStyle(&render.Style{TextColor: &c})
	} else {
		lbl.SetStyle(nil)
	}
}

// tintTextParts applies a row's text tint to the Body and Strong runs of the
// Tree's own parts cell; Muted, Caption and separators keep their tone. A
// disabled row is left to syncTextPartsDisabled, whose dim covers every run —
// tinting first would flip the runs between two colours every paint.
func (tt *Tree) tintTextParts(c *textPartsCellWidget, node *TreeNode, tint theme.ColorValue) {
	if node.Disabled {
		return
	}
	for i, ch := range c.Children() {
		if lbl, ok := ch.(*Label); ok && !c.kinds[i].mutedTone() {
			tt.tintTreeLabel(lbl, tint)
		}
	}
}

// syncTextPartsDisabled dims every child of the Tree's own parts cell on a
// disabled row and restores each one's built colour once the row is enabled
// again: OnSurfaceVariant for Muted, Caption and separators, the Tree's text
// tone for Body and Strong (whose live row tint tintTextParts re-applies
// before this runs on every paint, so only a leftover dim is undone here).
func (tt *Tree) syncTextPartsDisabled(c *textPartsCellWidget, disabled bool, tok theme.Tokens) {
	dim := disabledContentColor(tok)
	for i, ch := range c.Children() {
		lbl, ok := ch.(*Label)
		if !ok {
			continue
		}
		switch {
		case disabled:
			dimDisabledLabel(lbl, dim)
		case c.kinds[i].mutedTone():
			if !lbl.TextColor.IsZero() {
				lbl.TextColor = theme.ColorValue{}
				lbl.SetTextColor(tok.OnSurfaceVariant)
			}
		case lbl.TextColor == dim:
			tt.restoreTreeTone(lbl)
		}
	}
}

// TreeTextCell is implemented by a host's cell (Tree.CellFor) that shows text
// in its own way.
//
// **invariant:** the Tree pads the row of a cell that answers true like a row of
// Labels, and gives any other cell its own height.
type TreeTextCell interface{ IsTreeText() bool }

// treeTextCell reports whether a cell reads as text when the Tree sizes its
// row (text pads around its line, a control hugs its own height): a Label,
// the Tree's own text-parts cell, which is a line of Labels, or a TreeTextCell.
func treeTextCell(cell core.Widget) bool {
	switch cell := cell.(type) {
	case *Label, *textPartsCellWidget:
		return true
	case TreeTextCell:
		return cell.IsTreeText()
	}
	return false
}
