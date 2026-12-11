package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// valueIconFor reports which icon a value-icon column draws for (node, col).
// text is the cell's display text; the match compares it with each entry's
// Value the way the Tree's "is" filter compares (ignoring case, trimmed),
// reusing that comparison so the two never disagree. The first matching
// entry wins: the returned entry is the cell's colour source (see
// valueIconCell), icon its name. ok is true when the winning entry names a
// non-empty Icon; an unknown name draws the missing-icon glyph through the
// Label seam instead of falling back to text.
func (tt *Tree) valueIconFor(node *TreeNode, col int) (icon, text string, entry ValueIcon, ok bool) {
	if node == nil || col < 0 || col >= len(tt.columns) || len(tt.columns[col].ValueIcons) == 0 {
		return "", "", ValueIcon{}, false
	}
	text = tt.cellDisplayText(node, col)
	for _, e := range tt.columns[col].ValueIcons {
		f := ColumnFilter{Op: FilterEquals, Value: e.Value}
		if !f.matches(text) {
			continue
		}
		if e.Icon == "" {
			return "", text, ValueIcon{}, false
		}
		return e.Icon, text, e, true
	}
	return "", text, ValueIcon{}, false
}

// valueIconOwnsCell reports whether (node, col) renders from its column's
// ValueIcons: no CellFor overrides it, the node is not the insert draft, no
// CellTemplate owns the cell, the column has no TextParts (a column with parts
// never consults its ValueIcons), and the column's ValueStyle resolves a cell:
// an icon column when valueIconFor resolves an icon, a chip column
// (ValueStyleChip) whenever the display text is non-empty after trimming.
// cellFor, usesNodeCell, the disabled-cell sync, the bool ownership check, the
// row-height probe and the row-condition tint all consult it, so what is
// measured is what is drawn.
//
// A chip column whose Editor.Kind is not EditNone is not owned here: it keeps
// the editor's own cell (Plan 716's path), and how an EditChoice cell wears
// the chip look belongs to the chip-options work, not to this predicate.
func (tt *Tree) valueIconOwnsCell(node *TreeNode, col int) bool {
	if tt.CellFor != nil || node == nil || node == tt.draftNode {
		return false
	}
	if tt.templateOwnsCell(node, col) || tt.textPartsOwnsCell(node, col) {
		return false
	}
	if col >= 0 && col < len(tt.columns) && tt.columns[col].ValueStyle == ValueStyleChip {
		if tt.columns[col].Editor.Kind != EditNone {
			return false
		}
		return strings.TrimSpace(tt.cellDisplayText(node, col)) != ""
	}
	_, _, _, ok := tt.valueIconFor(node, col)
	return ok
}

// valueCell builds the display-only cell a column with ValueIcons draws for
// (node, col): the status chip in a chip column, the icon cell otherwise. It
// returns nil when the value falls back to the ordinary text cell.
func (tt *Tree) valueCell(node *TreeNode, col int) core.Widget {
	if !tt.valueIconOwnsCell(node, col) {
		return nil
	}
	if tt.columns[col].ValueStyle == ValueStyleChip {
		return tt.valueChipCell(node, col)
	}
	return tt.valueIconCell(node, col)
}

// valueChipCell builds the status chip for a chip column's non-empty value:
// the first matching entry's Icon, Tone and Label (else the raw text), or a
// neutral icon-less chip of the raw text when no entry matches. The chip is
// display only. When its text differs from the raw value, the raw value is its
// tooltip. The entry's Color is ignored: the tone is the colour.
func (tt *Tree) valueChipCell(node *TreeNode, col int) core.Widget {
	raw := strings.TrimSpace(tt.cellDisplayText(node, col))
	if raw == "" {
		return nil
	}
	text, icon, tone := raw, "", ToneNeutral
	for _, e := range tt.columns[col].ValueIcons {
		f := ColumnFilter{Op: FilterEquals, Value: e.Value}
		if !f.matches(raw) {
			continue
		}
		icon, tone = e.Icon, e.Tone
		if e.Label != "" {
			text = e.Label
		}
		break
	}
	chip := NewStatusChip(tt.cellID(node, col), text, icon, tone)
	if text != raw {
		chip.AddChild(AttachToolTip(chip, raw))
	}
	return chip
}

// valueIconCell builds the display-only icon cell for (node, col) when
// valueIconFor resolves one, or nil when the value falls back to text.
// Composed from a Label and a ToolTip; no painting of its own. The tooltip
// reads the entry's Label when set, else the value. The cell's minimum width
// is the icon, so a squeezed table never collapses the column to nothing.
//
// The entry's Color, when set, becomes the Label's TextColor, which
// Label.themedStyle resolves against the active theme on every draw — so
// the icon follows a light/dark switch without a rebuild, and wins over
// the Tree's text tone the cell otherwise copies into its explicit Style
// (an explicit Style.TextColor would shadow TextColor, so the copy is
// skipped for a coloured entry). A zero Color and a non-neutral Tone
// resolves the tone's On*Container token through a theme.ColorValue so the
// icon follows theme switches; ToneNeutral keeps exactly today's path:
// the Tree's text tone copied in, TextColor untouched.
func (tt *Tree) valueIconCell(node *TreeNode, col int) core.Widget {
	if node == nil || node == tt.draftNode {
		return nil
	}
	if tt.templateOwnsCell(node, col) || tt.textPartsOwnsCell(node, col) {
		return nil
	}
	icon, text, entry, ok := tt.valueIconFor(node, col)
	if !ok {
		return nil
	}
	size := theme.Active().Tokens.Space(theme.IconUnitSm)
	lbl := NewLabel(tt.cellID(node, col), "")
	lbl.IconName = icon
	lbl.IconSize = size
	// An icon cannot ellipsize the way text does, so the cell owns the icon
	// as its minimum width: a narrow table squeezes the text columns, never
	// this one down to nothing.
	lbl.SetMinSize(size, 0)
	if !entry.Color.IsZero() {
		lbl.TextColor = entry.Color
	} else if entry.Tone != ToneNeutral {
		if entry.Tone == TonePrimary {
			_, _, onSoft := toneColors(theme.Active().Tokens, TonePrimary)
			lbl.TextColor = theme.ColorValue{Literal: onSoft}
		} else {
			var tok theme.ColorToken
			switch entry.Tone {
			case ToneInfo:
				tok = theme.ColorOnInfoContainer
			case ToneSuccess:
				tok = theme.ColorOnSuccessContainer
			case ToneWarning:
				tok = theme.ColorOnWarningContainer
			case ToneError:
				tok = theme.ColorOnErrorContainer
			}
			lbl.TextColor = theme.ColorValue{Token: tok}
		}
	} else if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		c := *st.TextColor
		lbl.SetStyle(&render.Style{TextColor: &c})
	}
	lbl.SetSelectable(false)
	tip := text
	if entry.Label != "" {
		tip = entry.Label
	}
	lbl.AddChild(AttachToolTip(lbl, tip))
	return lbl
}

// valueOption is the option a column offers for value: its ValueIcons entry's
// Label (else the value), Icon and Tone, and Chip when the column draws chips.
// The single place an option list takes its look from the column, so the cell,
// the Choice editor and the filter cannot disagree. An unmapped value in a chip
// column is a neutral, icon-less chip option.
func (tt *Tree) valueOption(col int, value string) ComboOption {
	return tt.decorateOption(col, ComboOption{Value: value, Label: value})
}

// decorateOption styles opt from col's ValueIcons the way valueOption does. A
// non-empty opt.Label that differs from the Value (a host's real display label)
// is kept; only an empty Label or one equal to the Value takes the entry's.
func (tt *Tree) decorateOption(col int, opt ComboOption) ComboOption {
	if col < 0 || col >= len(tt.columns) {
		return opt
	}
	c := &tt.columns[col]
	if opt.Label == "" {
		opt.Label = opt.Value
	}
	if e, ok := valueIconEntry(c.ValueIcons, opt.Value); ok {
		if e.Label != "" && opt.Label == opt.Value {
			opt.Label = e.Label
		}
		opt.Icon, opt.Tone = e.Icon, e.Tone
	}
	opt.Chip = c.ValueStyle == ValueStyleChip
	return opt
}

// valueIconEntry returns the first entry whose Value matches value the way the
// Tree's "is" filter compares (ignoring case, trimmed), and its index in the
// slice order through valueIconIndex.
func valueIconEntry(icons []ValueIcon, value string) (ValueIcon, bool) {
	i := valueIconIndex(icons, value)
	if i < 0 {
		return ValueIcon{}, false
	}
	return icons[i], true
}

// valueIconIndex is the index of the first entry matching value, or -1.
func valueIconIndex(icons []ValueIcon, value string) int {
	for i, e := range icons {
		f := ColumnFilter{Op: FilterEquals, Value: e.Value}
		if f.matches(strings.TrimSpace(value)) {
			return i
		}
	}
	return -1
}
