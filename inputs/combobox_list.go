package inputs

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Row keys in the dropdown List: options are "opt<i>" (decoding straight
// to the option index), group subheaders "group#<n>", the create-new
// footer "create".
const createRowKey = RowKey("create")

// optKey returns the dropdown row key for option i.
func optKey(i int) RowKey { return RowKey("opt" + strconv.Itoa(i)) }

// keyOptionIndex resolves a dropdown row key to its option index.
// Subheaders, the create footer, and foreign keys miss.
func keyOptionIndex(key RowKey) (int, bool) {
	s, ok := strings.CutPrefix(string(key), "opt")
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(s)
	if err != nil || i < 0 {
		return 0, false
	}
	return i, true
}

// isCreateKey reports the create-new footer row.
func isCreateKey(key RowKey) bool { return key == createRowKey }

// buildListNodes rebuilds the dropdown List's rows from the current options +
// GroupBy (inserting a non-interactive subheader before each new group).
// Mirrors the old eachVisualRow grouping.
func (c *ComboBox) buildListNodes() {
	if c.waitingData() {
		c.content.list.SetSource(&SliceSource[Row]{
			Items: []Row{{Key: RowKey("loading"), Label: DataLoadingText}},
			Key:   func(r Row) RowKey { return r.Key },
			Row:   func(r Row) Row { return r },
		})
		return
	}
	var rows []Row
	prevGroup := ""
	groupNo := 0
	// Editable variants show only the options matching the current filter;
	// ComboSelect shows every option (visibleOptionIndices returns all).
	for _, i := range c.visibleOptionIndices() {
		opt := c.options[i]
		group := ""
		if c.GroupBy != nil {
			group = c.GroupBy(i, opt)
		}
		if group != "" && group != prevGroup {
			rows = append(rows, Row{Key: RowKey("group#" + strconv.Itoa(groupNo)), Label: group, Subheader: true})
			groupNo++
		}
		prevGroup = group
		row := Row{Key: optKey(i), Label: opt, Detail: c.optionDetailAt(i)}
		if st := c.optionStyleAt(i); !st.chip {
			row.Icon = st.icon
		}
		rows = append(rows, row)
	}
	if c.showCreateNew() {
		rows = append(rows, Row{Key: createRowKey, Label: c.createNewLabel()})
	}
	c.content.list.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
}

// optionNode returns the live dropdown node for option i, or nil when that
// row isn't currently paged (or the dropdown is closed). Replaces the old
// optionNode slice: keys resolve against the live tree, so no per-open map
// can go stale.
func (c *ComboBox) optionNode(idx int) *TreeNode {
	if c.content == nil || idx < 0 || idx >= len(c.options) {
		return nil
	}
	l := c.content.list
	want := optKey(idx)
	for _, n := range l.VisibleNodes() {
		if l.RowKeyOf(n) == want {
			return n
		}
	}
	return nil
}

// configureList sets the List's selection mode and click/activate wiring for
// single- vs multi-select, plus the RenderRow cell bridge when set.
func (c *ComboBox) configureList() {
	l := c.content.list
	if c.content.footer != nil {
		// A mouse selection in the option list supersedes a keyboard cursor
		// left on the pinned footer row — keep only one row highlighted.
		l.SubscribeSelectionChanged(func(*TreeNode) {
			ft := c.content.footer
			if ft == nil {
				return
			}
			ft.ClearSelection()
			if ft.hot != nil {
				ft.hot = nil
				ft.RepaintSelf()
			}
		})
	}
	switch {
	case c.Multiple && c.filtering:
		// Editable multi: a click ADDS the row's value (dropdown stays open);
		// picked values are hidden from the filtered list and shown as chips.
		l.Selection = SelectionSingle // highlight only, no checkboxes
		l.ClickTogglesRow = false
		l.activateOnClick = true
		l.SubscribeActivated(func(ev RowActivated) {
			n := ev.Node
			if isCreateKey(l.RowKeyOf(n)) {
				c.fireCreateNew()
				return
			}
			if i, ok := keyOptionIndex(l.RowKeyOf(n)); ok {
				c.addValue(c.optionValueAt(i))
			}
		})
	case c.Multiple:
		// ComboSelect multi: checkbox dropdown.
		l.Selection = SelectionMulti
		l.SelectionStyle = SelectionCheckbox
		l.ClickTogglesRow = true // plain click toggles a row, stays open
		l.activateOnClick = false
		l.SubscribeActivated(func(ev RowActivated) { // Enter / double-click toggles
			n := ev.Node
			if l.IsSelected(n) {
				l.Deselect(n)
			} else {
				l.Select(n)
			}
		})
	default:
		l.Selection = SelectionSingle
		l.ClickTogglesRow = false
		l.activateOnClick = true // single-click a row commits
		l.SubscribeActivated(func(ev RowActivated) {
			n := ev.Node
			if isCreateKey(l.RowKeyOf(n)) { // editable + CreateNew footer
				c.fireCreateNew()
				return
			}
			if i, ok := keyOptionIndex(l.RowKeyOf(n)); ok {
				c.commitIndex(i)
			}
		})
	}
	switch {
	case c.RenderRow != nil: // a host's own drawing wins over chip rows
		l.SetCellFor(func(n *TreeNode) core.Widget { return c.renderRowCell(n) })
	case c.anyChipOption():
		l.SetCellFor(func(n *TreeNode) core.Widget { return c.chipRowCell(n) })
	}
}

// seedSelection highlights the committed value (single) or checks every picked
// option (multi) so the open dropdown opens on the current state. Called before
// subscribing to selection changes so seeding doesn't publish a spurious event.
func (c *ComboBox) seedSelection() {
	l := c.content.list
	if c.Multiple {
		for i := range c.options {
			if n := c.optionNode(i); n != nil && c.isSelectedValue(c.optionValueAt(i)) {
				l.Select(n)
			}
		}
		return
	}
	if c.Selected >= 0 && c.Selected < len(c.options) {
		if n := c.optionNode(c.Selected); n != nil {
			l.Select(n)
		}
	}
}

// commitIndex commits single-select option i: records it, publishes the change,
// and closes the dropdown.
func (c *ComboBox) commitIndex(i int) {
	if i < 0 || i >= len(c.options) {
		return
	}
	c.Selected = i
	val := c.optionValueAt(i)
	c.committedValue = val
	if c.filtering {
		// Editable variants: the trigger shows the live text, so reflect the
		// committed LABEL there (the machine value is tracked in committedValue;
		// ComboSelect renders the label via triggerLabel instead).
		c.setTriggerText(c.options[i])
	}
	c.changed.Publish(ComboChangeEvent{Index: i, Value: val, Selected: []int{i}})
	c.collapse()
	c.revalidateAfterChange()
}

// onMultiSelectionChanged mirrors the List's checkbox set back into the
// selectedVals value set (ComboBox stays authoritative) and publishes both a
// ComboChangeEvent carrying the toggled value and the full set on
// SubscribeMultiChanged. The dropdown stays open.
// onMultiSelectionChanged ignores the single-node payload: a multi-select
// combobox needs the whole set, so it re-reads SelectedNodes().
func (c *ComboBox) onMultiSelectionChanged(*TreeNode) {
	var newVals []string
	for _, n := range c.content.list.SelectedNodes() {
		if i, ok := keyOptionIndex(c.content.list.RowKeyOf(n)); ok {
			newVals = append(newVals, c.optionValueAt(i))
		}
	}
	toggledVal := symmetricDiffOne(c.selectedVals, newVals)
	c.selectedVals = newVals
	c.changed.Publish(ComboChangeEvent{Index: c.indexOfValue(toggledVal), Value: toggledVal, Selected: c.Selection()})
	c.multiChanged.Publish(c.Values())
	c.RepaintSelf()
	c.revalidateAfterChange()
}

// symmetricDiffOne returns the single value that's in exactly one of a or b —
// the just-toggled option in a multi-select set change. "" when they're equal.
func symmetricDiffOne(a, b []string) string {
	inB := make(map[string]bool, len(b))
	for _, v := range b {
		inB[v] = true
	}
	for _, v := range a {
		if !inB[v] {
			return v // removed
		}
	}
	inA := make(map[string]bool, len(a))
	for _, v := range a {
		inA[v] = true
	}
	for _, v := range b {
		if !inA[v] {
			return v // added
		}
	}
	return ""
}

// chipRowCell is the dropdown List's cell function when any option is a Chip:
// a status chip for a chip option's row, nil (the default cell) for every
// other row — group headers, plain options and the create-new footer.
//
// The cell is a plain Container with the chip as its only child: no padding,
// the chip left-aligned and vertically centred, with a minimum height of the
// list's row height (a lone chip is shorter than a text row, and would
// otherwise shrink the row it sits in). The chip is display only; the row
// beneath it handles every click.
func (c *ComboBox) chipRowCell(n *TreeNode) core.Widget {
	if n.IsSubheader {
		return nil
	}
	i, ok := keyOptionIndex(c.content.list.RowKeyOf(n))
	if !ok || i >= len(c.options) {
		return nil
	}
	st := c.optionStyleAt(i)
	if !st.chip {
		return nil
	}
	chip := NewStatusChip(c.ID()+"_optchip"+strconv.Itoa(i), c.options[i], st.icon, st.tone)
	row := NewContainer(c.ID() + "_optrow" + strconv.Itoa(i))
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(0))
	row.SetLayoutCrossAlign(core.AlignCenter)
	row.AddChild(chip)
	row.SetMinSize(0, c.content.list.RowHeightPx())
	return row
}
