package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Bulk edit panel geometry, as Space multiples.
const (
	bulkEditWidthMult     = 85.0
	bulkEditPadMult       = theme.InsetUnitSm
	bulkEditGapMult       = theme.GapUnitDefault
	bulkEditFieldGapMult  = theme.GapUnitTight
	bulkEditFieldHMult    = 9.0
	bulkEditFooterGapMult = theme.GapUnitDefault
)

const (
	bulkEditMixedText      = "Mixed"
	bulkEditNoCommonText   = "No common option"
	bulkEditEmptyValueText = "—"
)

// bulkEditRow is one editable column of the current selection. Options are
// keyed by label because the rows of a selection can reach the same choice
// through different machine values: a workflow verb leads to a different target
// from each state it leaves.
type bulkEditRow struct {
	col     int
	title   string
	current string // shared display text; "" when the selection disagrees
	mixed   bool
	prompt  string
	none    string
	options []string
}

// bulkEditRows derives the panel's rows from the per-cell dropdowns. A
// column is included only when every selected row offers a dropdown for it
// — resolved through cellDropdown, so a declared Choice Editor joins with
// no host hook; a column some rows cannot edit would otherwise apply to
// only part of what the panel's footer promises.
func (tt *Tree) bulkEditRows(nodes []*TreeNode) []bulkEditRow {
	if len(nodes) == 0 {
		return nil
	}
	var rows []bulkEditRow
	for col := range tt.columns {
		dds := make([]*CellDropdown, 0, len(nodes))
		for _, n := range nodes {
			if !tt.cellWritable(n, col) {
				dds = dds[:0]
				break
			}
			dd := tt.cellDropdown(n, col)
			if dd == nil {
				break
			}
			dds = append(dds, dd)
		}
		if len(dds) != len(nodes) {
			continue
		}
		rows = append(rows, newBulkEditRow(col, tt.columns[col].Title, dds))
	}
	return rows
}

func newBulkEditRow(col int, title string, dds []*CellDropdown) bulkEditRow {
	first := dds[0]
	row := bulkEditRow{col: col, title: title, prompt: first.BulkPrompt, none: first.BulkNone}
	if row.none == "" {
		row.none = bulkEditNoCommonText
	}
	for _, dd := range dds[1:] {
		if dd.Value != first.Value {
			row.mixed = true
			break
		}
	}
	if !row.mixed {
		row.current = dropdownDisplayText(first)
		if row.current == "" {
			row.current = bulkEditEmptyValueText
		}
	}
	row.options = commonOptionLabels(dds)
	return row
}

// commonOptionLabels is the intersection of the rows' option labels, in the
// first row's order. A disabled dropdown, or one with no options, has nothing
// it can commit, so it empties the intersection: the panel never offers a pick
// a row cannot take. A label that names two different values within one row is
// left out: the panel could not tell which one the person meant.
func commonOptionLabels(dds []*CellDropdown) []string {
	maps := make([]map[string]string, len(dds))
	for i, dd := range dds {
		if dd.Disabled || len(dd.Options) == 0 {
			return nil
		}
		maps[i] = optionValuesByLabel(dd.Options)
	}
	var out []string
	seen := map[string]bool{}
	for _, o := range dds[0].Options {
		if seen[o.Label] {
			continue
		}
		seen[o.Label] = true
		common := true
		for _, m := range maps {
			if _, ok := m[o.Label]; !ok {
				common = false
				break
			}
		}
		if common {
			out = append(out, o.Label)
		}
	}
	return out
}

// optionValuesByLabel maps each unambiguous option label to its machine value.
func optionValuesByLabel(opts []ComboOption) map[string]string {
	out := make(map[string]string, len(opts))
	ambiguous := map[string]bool{}
	for _, o := range opts {
		if v, ok := out[o.Label]; ok && v != o.Value {
			ambiguous[o.Label] = true
		}
		out[o.Label] = o.Value
	}
	for l := range ambiguous {
		delete(out, l)
	}
	return out
}

// hasBulkEdit reports whether the Edit action has anything to offer: rows are
// selected, writes have somewhere to go, and at least one column still has a
// choice common to the whole selection. It is the show/hide rule for Edit.
func (tt *Tree) hasBulkEdit() bool {
	if tt.accessRead() || tt.Selection != SelectionMulti || len(tt.selected) == 0 || tt.activeMutator() == nil {
		return false
	}
	for _, r := range tt.bulkEditRows(tt.SelectedNodes()) {
		if len(r.options) > 0 {
			return true
		}
	}
	return false
}

// applyBulkEdit commits picks (column to option label) to the live selection,
// resolving each row's own machine value at execution time. Every write goes
// through the shared commitCell gate an in-cell dropdown uses, so each row
// refuses exactly as a single edit would — a refused row is skipped and left
// unchanged. A row already on the picked value is skipped. The selection
// clears afterwards because a write can move rows out of the Tree's filtered
// set.
func (tt *Tree) applyBulkEdit(picks map[int]string) {
	if tt.activeMutator() == nil || len(picks) == 0 {
		return
	}
	nodes := tt.SelectedNodes()
	wrote := false
	for col := range tt.columns {
		label, ok := picks[col]
		if !ok {
			continue
		}
		for _, n := range nodes {
			dd := tt.cellDropdown(n, col)
			if dd == nil {
				continue
			}
			if v, ok := optionValuesByLabel(dd.Options)[label]; ok && v != dd.Value {
				if tt.commitCell(n, col, v) {
					wrote = true
				}
			}
		}
		tt.InvalidateColumnCells(col)
	}
	if wrote {
		tt.staleTotals() // a committed value may be counted by the totals row
	}
	tt.clearSelectionAndRepaint()
	tt.Reload()
}

// clearSelectionAndRepaint clears the selection and requests a full repaint so
// the row checkboxes and the band's selection actions re-sync in the next pass.
func (tt *Tree) clearSelectionAndRepaint() {
	tt.ClearSelection()
	tt.Repaint()
}

// treeBulkEditPopup is the bulk edit panel's content: one field per editable
// column, then Apply and Cancel. Apply shows only once a pick would change
// something, so the panel never offers a button that does nothing.
type treeBulkEditPopup struct {
	*core.BaseWidget
	tt       *Tree
	picks    map[int]string
	onClose  func()
	applyBtn *Button
}

func newTreeBulkEditPopup(id string, tt *Tree, rows []bulkEditRow, count int, onClose func()) *treeBulkEditPopup {
	tok := theme.Active().Tokens
	p := &treeBulkEditPopup{
		BaseWidget: core.NewBaseWidget(id),
		tt:         tt,
		picks:      map[int]string{},
		onClose:    onClose,
	}
	pad := tok.Space(bulkEditPadMult)
	p.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
	p.SetLayout(layout.NewVerticalLayout(tok.Space(bulkEditGapMult)))
	p.SetStretch(0, 0)

	countText := strconv.Itoa(count)
	title := NewLabel(id+"-title", "Edit "+countText+" selected")
	title.TextAttr = bulkEditTitleAttr()
	p.AddChild(title)
	for _, r := range rows {
		p.AddChild(p.buildField(r))
	}

	btns := NewButtonGroup(id+"-btns", theme.ButtonText)
	btns.Gap = tok.Space(bulkEditFooterGapMult)
	// Size before members: a size change rebuilds member styles and would
	// drop Cancel's muted tone.
	btns.SetSize(theme.ButtonSizeSmall)
	p.applyBtn = btns.AddActionButton(id+"-apply", "Apply to "+countText, func() {
		picks := p.picks
		p.onClose()
		tt.applyBulkEdit(picks)
	})
	btns.SetButtonVariant(p.applyBtn, theme.ButtonFilled)
	p.applyBtn.Base().SetVisible(false)
	cancel := btns.AddActionButton(id+"-cancel", "Cancel", func() { p.onClose() })
	cancel.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	btns.RefreshConnectedStyles() // a field write does not re-resolve the cached style
	p.AddChild(btns)
	return p
}

// bulkEditTitleAttr is the Subtitle role at bold weight: the panel's heading
// outranks its field captions without moving up to the larger Title role.
func bulkEditTitleAttr() *render.TextAttr {
	attr := UITextAttr(theme.UITextStyleSubtitle)
	if attr == nil {
		return nil
	}
	bold := *attr
	bold.Bold = true
	return &bold
}

// buildField is one column's label over its choice: a dropdown of the common
// options, or the read-only text saying there are none.
func (p *treeBulkEditPopup) buildField(r bulkEditRow) core.Widget {
	tok := theme.Active().Tokens
	id := p.ID() + "-col" + strconv.Itoa(r.col)
	field := core.NewBaseWidget(id)
	field.SetLayout(layout.NewVerticalLayout(tok.Space(bulkEditFieldGapMult)))
	field.SetStretch(1, 0)

	caption := NewLabel(id+"-label", r.title)
	caption.Typography = theme.UITextStyleLabel
	caption.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	field.AddChild(caption)

	if len(r.options) == 0 {
		none := NewLabel(id+"-none", r.none)
		none.TextAttr = &render.TextAttr{FontSize: tok.UITextStyles[theme.UITextStyleBody].FontSize, Italic: true, Proportional: true}
		none.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
		none.SetMinSize(0, tok.Space(bulkEditFieldHMult))
		field.AddChild(none)
		return field
	}
	field.AddChild(p.buildCombo(id+"-combo", r))
	return field
}

// buildCombo seeds the dropdown so nothing is a pick until the person makes
// one: a shared value that is also a choice starts selected, and everything
// else shows as the placeholder.
func (p *treeBulkEditPopup) buildCombo(id string, r bulkEditRow) core.Widget {
	combo := NewComboBox(id, nil)
	pairs := make([]ComboOption, len(r.options))
	seeded := false
	for i, l := range r.options {
		pairs[i] = ComboOption{Value: l, Label: l}
		seeded = seeded || (!r.mixed && r.prompt == "" && l == r.current)
	}
	combo.SetOptionPairs(pairs)
	combo.SetVariant(theme.TextInputOutlined)
	combo.SetStretch(1, 0)
	// A ComboBox starts on its first option, so an unseeded field must be
	// cleared explicitly or it would read as if that option were already chosen.
	combo.SetValue("")
	switch {
	case seeded:
		combo.SetValue(r.current)
	case r.prompt != "":
		combo.SetPlaceholder(r.prompt)
	case r.mixed:
		combo.SetPlaceholder(bulkEditMixedText)
	default:
		combo.SetPlaceholder(r.current)
	}
	baseline := ""
	if seeded {
		baseline = r.current
	}
	col := r.col
	combo.SubscribeChanged(func(ev ComboChangeEvent) {
		if ev.Value == baseline {
			delete(p.picks, col)
		} else {
			p.picks[col] = ev.Value
		}
		p.syncApply()
	})
	return combo
}

func (p *treeBulkEditPopup) syncApply() {
	p.applyBtn.Base().SetVisible(len(p.picks) > 0)
	p.Repaint()
}

// OpenBulkEdit opens the bulk edit panel for the current selection. It is the
// exported equivalent of the Edit action, exposed for testing and the
// widget-shots tooling.
func (tt *Tree) OpenBulkEdit() { tt.openBulkEdit() }

// openBulkEdit mounts the panel in a [Popover] on the popup layer, anchored
// beneath the Edit action, the same way the column filter editor is hosted.
func (tt *Tree) openBulkEdit() {
	id := tt.ID() + "-bulkeditpop"
	if tt.accessRead() || PopoverClosedByPress(id, tt.trailingEditBtn) {
		return
	}
	tt.closeBulkEdit()
	nodes := tt.SelectedNodes()
	rows := tt.bulkEditRows(nodes)
	if len(rows) == 0 || tt.trailingEditBtn == nil {
		return
	}
	content := newTreeBulkEditPopup(tt.ID()+"-bulkedit", tt, rows, len(nodes), tt.closeBulkEdit)
	tt.bulkEdit = content
	pop := NewPopover(id, tt.trailingEditBtn, content)
	pop.Fixed = true // an editor panel must not crop to the room below
	pop.MinWidth = theme.Active().Tokens.Space(bulkEditWidthMult)
	pop.SetOnDismiss(func() {
		tt.bulkEdit = nil
		tt.bulkEditPop = nil
		core.FireUnmount(pop)
	})
	tt.bulkEditPop = pop
	pop.Show()
	tt.Repaint()
}

// closeBulkEdit dismisses the panel when one is open (idempotent).
func (tt *Tree) closeBulkEdit() {
	if tt.bulkEditPop != nil {
		tt.bulkEditPop.Dismiss() // OnDismiss clears the fields below
	}
	tt.bulkEdit = nil
	tt.bulkEditPop = nil
	tt.Repaint()
}
