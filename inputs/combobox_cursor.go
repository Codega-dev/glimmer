package inputs

import (
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

// optionRow returns the visible List-row index of option i (-1 when the combo
// is closed, i is out of range, or the row isn't paged). Accounts for group
// subheader rows.
func (c *ComboBox) optionRow(i int) int {
	if c.content == nil || i < 0 || i >= len(c.options) {
		return -1
	}
	n := c.optionNode(i)
	if n == nil {
		return -1
	}
	return c.content.list.indexOf(n)
}

// hotOption returns the option index under the keyboard cursor while open:
// for single-select the List's highlighted (selected) row; for multi-select
// the separately-tracked hot row. -1 when none.
func (c *ComboBox) hotOption() int {
	if c.content == nil {
		return -1
	}
	l := c.content.list
	if c.Multiple {
		if l.hot != nil {
			if i, ok := keyOptionIndex(l.RowKeyOf(l.hot)); ok {
				return i
			}
		}
		return -1
	}
	row := l.firstSelected()
	vis := l.VisibleNodes()
	if row < 0 || row >= len(vis) {
		return -1
	}
	if i, ok := keyOptionIndex(l.RowKeyOf(vis[row])); ok {
		return i
	}
	return -1
}

// cursorIndex returns the index the keyboard cursor sits on: the dropdown's hot
// option when open (or Selected if none), otherwise Selected.
func (c *ComboBox) cursorIndex() int {
	if c.content != nil {
		if c.content.footerCursor() {
			return -1
		}
		if i := c.hotOption(); i >= 0 {
			return i
		}
	}
	return c.Selected
}

// setCursor moves the keyboard cursor to idx (clamped). Open + single-select
// moves the List highlight; open + multi-select moves the separate hot row;
// closed changes the committed selection and publishes a change.
func (c *ComboBox) setCursor(idx int) {
	if len(c.options) == 0 || idx < 0 {
		return
	}
	if idx >= len(c.options) {
		idx = len(c.options) - 1
	}
	if c.content != nil {
		if c.content.footer != nil {
			c.content.clearFooterFocus()
		}
		row := c.optionRow(idx)
		if row < 0 {
			return
		}
		if c.Multiple {
			if n := c.optionNode(idx); n != nil {
				c.content.list.hot = n // highlight only; checkbox set untouched
			}
		} else {
			c.content.list.selectIndex(row) // single: highlight == selection
		}
		c.content.scrollToRow(row)
		c.content.RepaintSelf()
		return
	}
	if idx == c.Selected || c.Multiple {
		return
	}
	c.Selected = idx
	c.committedValue = c.optionValueAt(idx)
	c.changed.Publish(ComboChangeEvent{Index: idx, Value: c.optionValueAt(idx), Selected: []int{idx}})
	c.RepaintSelf()
}

// moveCursor steps the keyboard cursor by delta with no wrap. It steps through
// the DISPLAY order (visibleOptionIndices), not through option indices: under
// SortOptions those differ, and arrow keys have to walk the rows the user can
// see. A cursor that isn't on a visible option enters from the near edge.
func (c *ComboBox) moveCursor(delta int) {
	order := c.visibleOptionIndices()
	hasFooter := c.content != nil && c.content.footer != nil
	if hasFooter && c.content.footerCursor() {
		if delta < 0 && len(order) > 0 {
			c.setCursor(order[len(order)-1]) // setCursor clears the footer focus
		}
		return
	}
	if len(order) == 0 {
		if hasFooter && delta > 0 {
			c.content.focusFooter()
			c.content.RepaintSelf()
		}
		return
	}
	pos := displayPos(order, c.cursorIndex())
	if pos < 0 {
		if delta >= 0 {
			pos = -1
		} else {
			pos = len(order)
		}
	}
	pos += delta
	if pos < 0 {
		pos = 0
	}
	if pos >= len(order) {
		if hasFooter && delta > 0 {
			c.content.focusFooter()
			c.content.RepaintSelf()
			return
		}
		pos = len(order) - 1
	}
	c.setCursor(order[pos])
}

// firstVisible / lastVisible are the Home / End targets: the first and last
// rows of the dropdown as displayed. -1 when nothing is shown.
func (c *ComboBox) firstVisible() int {
	if order := c.visibleOptionIndices(); len(order) > 0 {
		return order[0]
	}
	return -1
}
func (c *ComboBox) lastVisible() int {
	if order := c.visibleOptionIndices(); len(order) > 0 {
		return order[len(order)-1]
	}
	return -1
}

// commitCursor commits the option under the keyboard cursor: multi-select
// toggles its checkbox (stays open); single-select records it and closes.
// No-op when the cursor isn't on a real option.
func (c *ComboBox) commitCursor() {
	if c.content != nil && c.content.footerCursor() {
		c.fireFooterAction()
		return
	}
	idx := c.cursorIndex()
	if idx < 0 || idx >= len(c.options) {
		return
	}
	if c.Multiple {
		n := c.optionNode(idx)
		if n == nil {
			return
		}
		if c.content.list.IsSelected(n) {
			c.content.list.Deselect(n)
		} else {
			c.content.list.Select(n) // → onMultiSelectionChanged mirrors + publishes
		}
		return
	}
	c.commitIndex(idx)
}

// typeahead moves the keyboard cursor to the next option whose first
// letter matches r (case-insensitive), searching forward in DISPLAY order from
// the row after the current cursor and wrapping. Repeated presses of the same
// letter step through every match in turn. No-op when nothing matches.
func (c *ComboBox) typeahead(r rune) {
	order := c.visibleOptionIndices()
	if len(order) == 0 {
		return
	}
	want := unicode.ToLower(r)
	start := displayPos(order, c.cursorIndex()) // -1 when the cursor isn't shown
	for off := 1; off <= len(order); off++ {
		i := order[(start+off)%len(order)]
		opt := c.options[i]
		if opt == "" {
			continue
		}
		if unicode.ToLower([]rune(opt)[0]) == want {
			c.setCursor(i)
			return
		}
	}
}

// comboRowCell is a leaf List cell that delegates its paint to ComboBox's
// RenderRow callback, bridging that immediate-mode hook onto the List's
// retained cell model. The List paints the row's hover/selection background
// first, then this cell over the row's content area.
type comboRowCell struct {
	*core.BaseWidget
	cb  *ComboBox
	idx int
}

func (rc *comboRowCell) Draw(s canvas.Surface) {
	if rc.cb.RenderRow != nil && rc.idx >= 0 && rc.idx < len(rc.cb.options) {
		rc.cb.RenderRow(s, rc.Bounds(), rc.idx, rc.cb.options[rc.idx])
	}
}

// renderRowCell builds the per-row delegate cell for the List's SetCellFor.
// Subheaders fall through to the List's default subheader rendering (nil).
func (c *ComboBox) renderRowCell(n *TreeNode) core.Widget {
	if n.IsSubheader {
		return nil
	}
	idx := -1
	if i, ok := keyOptionIndex(c.content.list.RowKeyOf(n)); ok {
		idx = i
	}
	cell := &comboRowCell{BaseWidget: core.NewBaseWidget(c.ID() + "_rrcell"), cb: c, idx: idx}
	cell.SetSelf(cell)
	return cell
}
