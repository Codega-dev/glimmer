package inputs

import (
	"image/color"
	"time"

	"github.com/ricochet2200/glimmer/catalog"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file is the Tree's half of per-row field conditions (catalog
// FieldSpec.PerRow): RowFill, RowTextColor and RowVisible take an ordered
// condition → value list, evaluated per row — first match wins, the field's
// own value is the otherwise. Lists arrive whole through SetRowConditionals,
// from a variant (catalog.ApplyVariant) or an instance (a host's binding).

// rowConditional is one per-row field's compiled conditions.
//
// **invariant:** progs and values are index-aligned; a condition that failed
// to parse, compile or decode never reaches them.
type rowConditional struct {
	rows   []catalog.Conditional // as given, for RowConditionals
	progs  []*predicate.Program
	values []any
}

// SetRowConditionals installs field's per-row conditions (RowFill,
// RowTextColor or RowVisible). Values decode through the Tree's catalog
// FieldSpec; a condition that does not parse or decode is skipped. An empty
// list clears the field's conditions. Visibility changes re-flatten the rows.
func (tt *Tree) SetRowConditionals(field string, rows []catalog.Conditional) {
	spec, ok := catalog.FieldSpecFor("Tree", field)
	if !ok || !spec.PerRow {
		return
	}
	if tt.rowConds == nil {
		tt.rowConds = map[string]rowConditional{}
	}
	if len(rows) == 0 {
		delete(tt.rowConds, field)
	} else {
		rc := rowConditional{rows: append([]catalog.Conditional(nil), rows...)}
		for _, r := range rows {
			n, err := predicate.Decode(r.When)
			if err != nil {
				continue
			}
			prog, err := predicate.CompileIn(n, time.Local)
			if err != nil {
				continue
			}
			v, err := catalog.DecodeFieldValue(spec, r.Value)
			if err != nil {
				continue
			}
			rc.progs = append(rc.progs, prog)
			rc.values = append(rc.values, v)
		}
		tt.rowConds[field] = rc
	}
	if field == "RowVisible" {
		tt.refresh()
	}
	tt.Repaint()
}

// RowConditionals returns a copy of field's per-row conditions, as installed.
func (tt *Tree) RowConditionals(field string) []catalog.Conditional {
	return append([]catalog.Conditional(nil), tt.rowConds[field].rows...)
}

// rowValue picks field's value for node: the first matching condition's, or
// ok=false when none matches (the caller then uses the field's own value).
// live resolves state.hovered against the hot row — paint passes true;
// visibility, which never runs inside a hover, passes false.
func (tt *Tree) rowValue(field string, node *TreeNode, live bool) (any, bool) {
	rc, ok := tt.rowConds[field]
	if !ok || node == nil || len(rc.progs) == 0 {
		return nil, false
	}
	resolve := tt.ruleResolver(node)
	if live {
		base := resolve
		hot := tt.hot == node
		resolve = func(ref string) any {
			if ref == "state.hovered" {
				return boolCellStr(hot)
			}
			return base(ref)
		}
	}
	for i, p := range rc.progs {
		if p.Match(resolve) {
			return rc.values[i], true
		}
	}
	return nil, false
}

// rowFillFor resolves node's row fill; transparent means none.
func (tt *Tree) rowFillFor(node *TreeNode) color.RGBA {
	fill := tt.RowFill
	if v, ok := tt.rowValue("RowFill", node, true); ok {
		fill, _ = v.(theme.ColorValue)
	}
	if fill.IsZero() {
		return color.RGBA{}
	}
	return fill.Resolve(theme.Active().Tokens)
}

// rowTextColorFor resolves node's text colour; zero keeps the cell's own. A
// Dimmed node with no row text colour takes the theme's muted one. A Disabled
// node is left to syncDisabledCell: tinting it too would have the two
// repaint each other on every frame.
func (tt *Tree) rowTextColorFor(node *TreeNode) theme.ColorValue {
	c := tt.RowTextColor
	if v, ok := tt.rowValue("RowTextColor", node, true); ok {
		c, _ = v.(theme.ColorValue)
	}
	if c.IsZero() && node.Dimmed && !node.Disabled {
		return theme.TokenColor(theme.ColorOnSurfaceVariant)
	}
	return c
}

// rowShown reports whether node passes RowVisible.
func (tt *Tree) rowShown(node *TreeNode) bool {
	if v, ok := tt.rowValue("RowVisible", node, false); ok {
		b, _ := v.(bool)
		return b
	}
	return tt.RowVisible
}

// tintDefaultCell applies node's row text colour to a cell the Tree built
// itself (its id is the Tree's cell id); authored cells keep their styling.
// A value-icon cell keeps its entry's colour contract (a token resolved at
// draw time, or the column's text tone when unset): the row tone must not
// flatten it, or a selected row would repaint every icon in the text tone.
// The Tree's own text-parts cell takes the tint on its Body and Strong runs
// only; its Muted and Caption runs keep their tone.
func (tt *Tree) tintDefaultCell(cell any, node *TreeNode, col int, tint theme.ColorValue) {
	if pc, ok := cell.(*textPartsCellWidget); ok && pc.ID() == tt.cellID(node, col) {
		tt.tintTextParts(pc, node, tint)
		return
	}
	lbl, ok := cell.(*Label)
	if !ok || lbl.ID() != tt.cellID(node, col) {
		return
	}
	if tt.valueIconOwnsCell(node, col) {
		return
	}
	tt.tintTreeLabel(lbl, tint)
}

// tintTreeLabel gives one Tree-built label the row text tint, or its Tree
// text tone back when tint is zero.
func (tt *Tree) tintTreeLabel(lbl *Label, tint theme.ColorValue) {
	if lbl.TextColor == tint {
		if !tint.IsToken() {
			return
		}
		// A token re-resolves: cached cells outlive a theme change.
		if st := lbl.Style(); st != nil && st.TextColor != nil && *st.TextColor == tint.Resolve(theme.Active().Tokens) {
			return
		}
	}
	lbl.TextColor = tint
	// The Tree hands its default cells an explicit style colour (its own
	// Style.TextColor, see defaultCellFor), and an explicit style wins over
	// the TextColor field — so the tint goes into the style too, and clearing
	// it restores the Tree's colour.
	var c color.RGBA
	switch {
	case !tint.IsZero():
		c = tint.Resolve(theme.Active().Tokens)
	default:
		if st := tt.themedStyle(); st != nil && st.TextColor != nil {
			c = *st.TextColor
		} else {
			c = theme.Active().Tokens.OnSurface
		}
	}
	lbl.SetStyle(&render.Style{TextColor: &c})
	lbl.Repaint()
}

// RowSchema is the ref provider for per-row conditions: every column (by
// Field, else Title) with its kind and value options, plus the row-state
// flags. It is what a host offers when a per-row field takes conditions.
func (tt *Tree) RowSchema() predicate.Schema {
	var fields, state []predicate.Field
	seen := map[string]bool{}
	for col := range tt.columns {
		for _, f := range tt.ColumnSchema(col).Fields() {
			if seen[f.Ref] || f.Ref == "" {
				continue
			}
			seen[f.Ref] = true
			if f.Group == "Row" {
				state = append(state, f)
			} else {
				fields = append(fields, f)
			}
		}
	}
	return predicate.SliceSchema(append(fields, state...))
}

func (tt *Tree) effRowFill() theme.ColorValue { return tt.RowFill }

func (tt *Tree) effRowTextColor() theme.ColorValue {
	if !tt.RowTextColor.IsZero() {
		return tt.RowTextColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OnSurface)
}
