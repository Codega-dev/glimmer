package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// This file holds the editable-variant behavior (ComboAutocomplete /
// ComboFreeSolo) folded in from the former Autocomplete widget. Everything here
// is gated on c.filtering, so a ComboSelect (read-only) combo never enters these
// paths. See combo_variant.go for the variant flags.

// wireFilterInput attaches the trigger-input subscriptions the editable variants
// need: type-to-filter, Enter-to-commit, and Up/Down/Esc dropdown nav. All
// handlers no-op while !c.filtering (ComboSelect), so this is wired once in the
// constructor regardless of variant. Because ComboSelect's trigger is ReadOnly,
// its text only changes via the direct-field value sync (which never publishes),
// so the SubscribeChanged handler simply never fires there.
func (c *ComboBox) wireFilterInput() {
	c.input.SubscribeChanged(func(string) {
		if c.filtering {
			c.browsing = false // a keystroke ends browse mode: filter live again
			c.refilterAndOpen()
		}
	})
	c.input.SubscribeSubmitted(func() {
		if c.filtering {
			c.acceptEditable()
		}
	})
	// Text that matches no option has no open list whose dismissal would settle
	// it, so leaving the field commits it. An open list settles for itself: a
	// press on one of its rows takes the focus too.
	c.input.SubscribeBlurred(func() {
		if c.freeSolo && !c.Expanded() {
			c.settleTriggerText()
		}
	})
	origKey := c.input.OnKeyDown
	c.input.OnKeyDown = func(ev *core.KeyEvent) {
		if c.inert() {
			// Read-only / disabled: arrows never open the popup.
			if ev.Key == core.KeyArrowDown || ev.Key == core.KeyArrowUp ||
				ev.Key == core.KeyEnter || ev.Key == core.KeySpace {
				return
			}
		}
		if c.filtering {
			switch ev.Key {
			case core.KeyArrowDown:
				if !c.Expanded() {
					c.browsing = true // open-to-browse: show the whole list
					c.refilterAndOpen()
				} else {
					c.moveEditableHot(1)
				}
				ev.Handled = true
				return
			case core.KeyArrowUp:
				if c.Expanded() {
					c.moveEditableHot(-1)
					ev.Handled = true
					return
				}
			case core.KeyEscape:
				if c.Expanded() {
					// Escape abandons the typing: restore the committed
					// display first so dismissal finds nothing pending.
					c.revertTriggerText()
					c.collapse()
					ev.Handled = true
					return
				}
				// With no list open the key goes on to whatever it closes, and
				// losing the focus to that must not commit the typing.
				if c.freeSolo {
					c.revertTriggerText()
				}
			case core.KeyTab:
				// Tab leaves the field, so it dismisses an open list as a
				// click outside does; the key itself still moves the focus.
				if c.Expanded() {
					c.settleTriggerText()
					c.collapse()
				}
			case core.KeyBackspace:
				// Multi: Backspace on an empty field removes the last chip.
				if c.Multiple && c.input.Text() == "" && len(c.selectedVals) > 0 {
					c.removeLastValue()
					ev.Handled = true
					return
				}
			}
		}
		if origKey != nil {
			origKey(ev)
		}
	}
}

// notifyCursorMoved runs the cursor-moved hook (if any) after the open
// dropdown's highlight changed, so pinned footer content can follow it.
func (c *ComboBox) notifyCursorMoved() {
	if c.onCursorMoved != nil {
		c.onCursorMoved()
	}
}

// visibleOptionIndices is the ordered set of option indices the dropdown shows:
// the filter matches for the editable variants, every option for ComboSelect,
// in label order when SortOptions is set (see combobox_sort.go). It is the one
// place the dropdown's contents and the keyboard cursor's travel order are
// decided, so the rows a user sees and the rows the arrow keys walk cannot
// disagree.
func (c *ComboBox) visibleOptionIndices() []int {
	idx := c.filtered
	if !c.filtering || c.browsing {
		// Browsing shows every option: a fresh open() builds its rows before
		// refilter ever runs, and c.filtered is empty then.
		idx = make([]int, len(c.options))
		for i := range c.options {
			idx[i] = i
		}
	}
	if c.SortOptions {
		return c.sortedOrder(idx)
	}
	return idx
}

// refilter recomputes c.filtered from the trigger text (case-insensitive
// substring) and, when the dropdown is open, rebuilds its rows + re-seeds the
// highlight. Collapses an open dropdown that filtered down to nothing (and has
// no create-new footer) rather than leave an empty paper floating.
func (c *ComboBox) refilter() {
	c.filtered = c.filtered[:0]
	q := strings.ToLower(c.input.Text())
	// Browsing: an open list being reseeded from the committed display must
	// show every option — the committed label is not a filter query. The
	// browse flag alone cannot be trusted here: a first open() calls
	// refilter indirectly through the trigger subscription with the
	// committed text already in place and browsing unset.
	if !c.browsing && c.Expanded() {
		// A just-opened list whose trigger still shows the committed value
		// (no keystroke yet) is browsing too: the user opened to look, not
		// to filter. Detect it by the committed value being on screen.
		if c.committedValue != "" && strings.EqualFold(c.input.Text(), c.committedValue) {
			c.browsing = true
		}
	}
	if c.browsing {
		q = "" // browse-open: the committed label in the trigger is not a filter
	}
	for i, o := range c.options {
		if c.Multiple && c.isSelectedValue(c.optionValueAt(i)) {
			continue // editable multi hides values already picked (shown as chips)
		}
		// Supporting text is matched too: it is displayed, so a user who can
		// read "wires this page's datasets" expects to be able to search it.
		if q == "" || strings.Contains(strings.ToLower(o), q) ||
			strings.Contains(strings.ToLower(c.optionDetailAt(i)), q) {
			c.filtered = append(c.filtered, i)
		}
	}
	if c.content != nil {
		if len(c.filtered) == 0 && !c.showCreateNew() && !c.hasFooterAction() && !c.hasFooterContent() {
			c.collapse()
			return
		}
		c.buildListNodes()
		c.seedEditableHot()
		c.notifyCursorMoved()
	}
}

// refilterAndOpen filters against the current text and opens the dropdown when
// there's anything to show (matches or the create-new footer). Used by the
// keystroke subscription, ArrowDown, and the editable trigger click.
func (c *ComboBox) refilterAndOpen() {
	c.refilter()
	if len(c.filtered) == 0 && !c.showCreateNew() && !c.hasFooterAction() && !c.hasFooterContent() {
		c.collapse()
		return
	}
	if !c.Expanded() {
		c.open() // seeds + scrolls to the committed selection
		if !c.browsing {
			// Filtering: highlight the first match so Enter has an obvious target.
			// Browsing keeps open()'s highlight on the current selection instead.
			c.seedEditableHot()
		}
	}
	c.Repaint()
}

// seedEditableHot highlights the first selectable row so Enter has an obvious
// target. Single-select uses the List's selection as the highlight.
func (c *ComboBox) seedEditableHot() {
	if c.content == nil {
		return
	}
	l := c.content.list
	for i, n := range l.VisibleNodes() {
		if !n.IsSubheader {
			c.content.focusListRow(i)
			c.content.scrollToRow(i)
			c.content.RepaintSelf()
			return
		}
	}
	if c.content.footer != nil {
		c.content.focusFooter()
	}
	c.content.RepaintSelf()
}

// moveEditableHot steps the highlighted row by delta over the selectable rows
// (options + create-new footer + pinned footer action, skipping group
// subheaders), wrapping at the ends.
func (c *ComboBox) moveEditableHot(delta int) {
	if c.content == nil {
		return
	}
	l := c.content.list
	vis := l.VisibleNodes()
	var rows []int
	for i, n := range vis {
		if !n.IsSubheader {
			rows = append(rows, i)
		}
	}
	if c.content.footer != nil {
		// len(vis) is the synthetic row position of the pinned footer, just
		// below the list's rows.
		rows = append(rows, len(vis))
	}
	if len(rows) == 0 {
		return
	}
	cur := l.firstSelected()
	if c.content.footerCursor() {
		cur = len(vis)
	}
	pos := -1
	for i, r := range rows {
		if r == cur {
			pos = i
			break
		}
	}
	next := (pos + delta + len(rows)) % len(rows)
	target := rows[next]
	if c.content.footer != nil && target == len(vis) {
		c.content.focusFooter()
	} else {
		c.content.focusListRow(target)
		c.content.scrollToRow(target)
	}
	c.content.RepaintSelf()
	c.notifyCursorMoved()
}

// acceptEditable handles Enter in an editable variant: commit the highlighted
// row (an option, or the create-new footer), else — for FreeSolo — commit the
// typed text verbatim, else just close.
func (c *ComboBox) acceptEditable() {
	if c.content != nil && c.content.footerCursor() {
		c.fireFooterAction()
		return
	}
	if c.content != nil {
		if n := c.hotEditableNode(); n != nil {
			if isCreateKey(c.content.list.RowKeyOf(n)) {
				c.fireCreateNew()
				return
			}
			if i, ok := keyOptionIndex(c.content.list.RowKeyOf(n)); ok {
				if c.Multiple {
					c.addValue(c.optionValueAt(i)) // multi: add a chip, stay open
					return
				}
				c.commitIndex(i)
				return
			}
		}
	}
	if c.freeSolo {
		// No matching option highlighted → the typed text is itself the value
		// (free-solo: value == display for off-list entries).
		txt := c.input.Text()
		if c.Multiple {
			if txt != "" && !c.isSelectedValue(txt) {
				c.addValue(txt) // free-solo multi: add the typed text as a chip
			}
			return
		}
		c.committedValue = txt
		c.Selected = c.indexOfValue(txt)
		c.changed.Publish(ComboChangeEvent{Index: c.Selected, Value: txt, Selected: c.Selection()})
	}
	c.collapse()
	c.revalidateAfterChange()
}

// addValue toggles v into the editable-multi value set (re-adding a picked value
// removes it), clears the filter, refilters (hiding picked values), and
// publishes. The dropdown stays open so the user can keep picking.
func (c *ComboBox) addValue(v string) {
	if c.isSelectedValue(v) {
		c.selectedVals = removeValue(c.selectedVals, v)
	} else {
		c.selectedVals = append(c.selectedVals, v)
	}
	c.setTriggerText("") // clear the filter after a pick (MUI Autocomplete)
	c.refilter()
	c.changed.Publish(ComboChangeEvent{Index: c.indexOfValue(v), Value: v, Selected: c.Selection()})
	c.multiChanged.Publish(c.Values())
	c.Repaint()
	c.revalidateAfterChange()
}

// removeLastValue drops the most-recently-added value — Backspace on an empty
// editable-multi field. No-op when the set is empty.
func (c *ComboBox) removeLastValue() {
	if len(c.selectedVals) == 0 {
		return
	}
	c.selectedVals = c.selectedVals[:len(c.selectedVals)-1]
	c.refilter()
	c.multiChanged.Publish(c.Values())
	c.Repaint()
	c.revalidateAfterChange()
}

// hotEditableNode returns the currently-highlighted dropdown node, or nil.
func (c *ComboBox) hotEditableNode() *TreeNode {
	l := c.content.list
	row := l.firstSelected()
	vis := l.VisibleNodes()
	if row < 0 || row >= len(vis) {
		return nil
	}
	return vis[row]
}

// showCreateNew reports whether the "+ Create new …" footer should appear: only
// when CreateNew is on, the user has typed something, and that text isn't
// already an exact (case-insensitive) match for an option. An empty filter
// offers nothing to name, so the footer stays hidden rather than presenting a
// dead affordance that would create an unnamed entry.
func (c *ComboBox) showCreateNew() bool {
	if !c.CreateNew {
		return false
	}
	txt := strings.TrimSpace(c.input.Text())
	if txt == "" {
		return false
	}
	for _, o := range c.options {
		if strings.EqualFold(o, txt) {
			return false
		}
	}
	return true
}

// createNewLabel is the footer row's text — "+ Create new "<typed>"". Only
// reached when showCreateNew is true, so the filter text is always non-empty.
func (c *ComboBox) createNewLabel() string {
	return "+ Create new \"" + strings.TrimSpace(c.input.Text()) + "\""
}

// fireCreateNew publishes the trimmed typed text on createRequested and closes
// the dropdown. The subscriber decides what to do (spawn a create-flow, refresh
// Options, then SetValue to pre-select). Shared by the click + Enter paths.
func (c *ComboBox) fireCreateNew() {
	c.createRequested.Publish(strings.TrimSpace(c.input.Text()))
	c.collapse()
}

// SubscribeCreateRequested fires when the user selects the "+ Create new …"
// footer (click or Enter) in a CreateNew editable variant. Mutually exclusive
// with SubscribeChanged for a given commit gesture.
func (c *ComboBox) SubscribeCreateRequested(fn func(string)) func() {
	return c.createRequested.Subscribe(fn)
}

// setTriggerText writes the trigger field directly (no changed publish, so it
// can't re-enter the filter/open path) and parks the caret at the end. Used by
// the editable commit paths to reflect the chosen value.
func (c *ComboBox) setTriggerText(s string) {
	c.input.text = s
	c.input.SetCaretPosition(len([]rune(s)))
	c.input.RepaintSelf()
}

// indexOfValue returns the index of the option whose machine value equals s, or
// -1. Matches on value (optionValueAt), not label, so a value≠display combo
// resolves SetValue / free-solo commits correctly.
func (c *ComboBox) indexOfValue(s string) int {
	for i := range c.options {
		if c.optionValueAt(i) == s {
			return i
		}
	}
	return -1
}

// settleTriggerText reconciles what the trigger shows with what is
// committed, once the user is done with the text (the list is dismissed, or a
// FreeSolo field is left):
//   - FreeSolo keeps an open value domain, so pending trigger text commits
//     (mirroring Enter with no highlight: single takes the text, multi
//     chips it when new).
//   - Autocomplete adopts an exact option match (typed the full label or
//     value, never picked it), else reverts to the committed display:
//     filter text is a search query, never a value — but an exact match
//     is unambiguous intent, not a half-typed query.
//
// Non-filtering (Select) triggers cannot lie — Draw syncs them — so only
// the editable variants settle.
func (c *ComboBox) settleTriggerText() {
	if !c.filtering {
		return
	}
	txt := c.input.Text()
	if c.Multiple {
		if txt != "" && !c.isSelectedValue(txt) {
			if c.freeSolo {
				c.addValue(txt)
			} else if i, ok := c.matchOption(txt); ok {
				c.addValue(c.optionValueAt(i))
			} else {
				c.setTriggerText("")
			}
		} else if txt != "" && c.isSelectedValue(txt) {
			c.setTriggerText("")
		}
		return
	}
	if txt == c.labelForValue(c.committedValue) {
		return
	}
	if c.freeSolo {
		if txt == c.committedValue {
			return // set before its option's label was known; nothing was typed
		}
		c.committedValue = txt
		c.Selected = c.indexOfValue(txt)
		c.changed.Publish(ComboChangeEvent{Index: c.Selected, Value: txt, Selected: c.Selection()})
		return
	}
	if i, ok := c.matchOption(txt); ok {
		c.commitIndex(i)
		return
	}
	c.setTriggerText(c.labelForValue(c.committedValue))
}

// matchOption resolves typed text to an option index by exact label or
// value (case-insensitive): abandoning an exact match would discard what
// the user plainly meant, while anything else stays a search query.
func (c *ComboBox) matchOption(txt string) (int, bool) {
	for i := range c.options {
		if strings.EqualFold(c.options[i], txt) || strings.EqualFold(c.optionValueAt(i), txt) {
			return i, true
		}
	}
	return -1, false
}

// revertTriggerText restores the committed display without publishing —
// Escape abandons the typing, so dismissal must find nothing pending.
func (c *ComboBox) revertTriggerText() {
	if !c.filtering {
		return
	}
	if c.Multiple {
		c.setTriggerText("")
		return
	}
	c.setTriggerText(c.labelForValue(c.committedValue))
}

// CommitPendingText settles pending trigger text (free-solo commits,
// closed combos adopt exact matches else revert), so a commit button
// pressed with typed text reads what the user sees. No-op for read-only
// combos. Hosts call this before reading Value/Values on commit.
func (c *ComboBox) CommitPendingText() {
	c.settleTriggerText()
}

// Value returns the committed machine value: committedValue for the editable
// variants (which may be a free-solo value not in Options), or the selected
// option's value for ComboSelect. Empty when nothing is selected.
func (c *ComboBox) Value() string {
	if c.filtering {
		return c.committedValue
	}
	if c.Selected >= 0 && c.Selected < len(c.options) {
		return c.optionValueAt(c.Selected)
	}
	return ""
}

// SetValue programmatically sets the committed value (a machine value): records
// the matching option index (or -1 for a free-solo value) and, for editable
// variants, shows that option's LABEL in the trigger (or the raw value when
// off-list) and re-filters. Does not fire SubscribeChanged.
func (c *ComboBox) SetValue(s string) {
	c.committedValue = s
	c.Selected = c.indexOfValue(s)
	if c.filtering {
		disp := s
		if c.Selected >= 0 {
			disp = c.options[c.Selected]
		}
		c.setTriggerText(disp)
		c.refilter()
	}
	c.Repaint()
	c.revalidateAfterChange()
}
