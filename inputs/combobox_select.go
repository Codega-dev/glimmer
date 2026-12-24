package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/theme"
)

// Values returns a copy of the multi-select value set (machine values), in the
// order added. Empty when single-select or nothing is picked. Companion to
// SetValues / SubscribeMultiChanged — the unified value-based multi API.
func (c *ComboBox) Values() []string {
	return append([]string(nil), c.selectedVals...)
}

// SetValues replaces the multi-select set programmatically (machine values).
// Reflects into an open dropdown's checkboxes. Does not fire subscribers.
func (c *ComboBox) SetValues(vals []string) {
	c.selectedVals = append([]string(nil), vals...)
	if c.content != nil {
		c.content.list.ClearSelection()
		c.seedSelection()
		c.content.RepaintSelf()
	}
	c.Repaint()
	c.revalidateAfterChange()
}

// SubscribeMultiChanged fires with the full selected value set after any
// multi-select change (toggle, chip add/remove). Use this instead of
// SubscribeChanged when Multiple is true and you want the whole set.
func (c *ComboBox) SubscribeMultiChanged(fn func([]string)) func() {
	return c.multiChanged.Subscribe(fn)
}

// isSelectedValue reports whether v is in the multi-select set.
func (c *ComboBox) isSelectedValue(v string) bool {
	for _, s := range c.selectedVals {
		if s == v {
			return true
		}
	}
	return false
}

// labelForValue returns the display label for a machine value (the matching
// option's label, or the value itself for an off-list free-solo value).
func (c *ComboBox) labelForValue(v string) string {
	if i := c.indexOfValue(v); i >= 0 {
		return c.options[i]
	}
	return v
}

// Selection returns the option indices currently selected, ascending.
// Single-select returns a one-element slice (or empty when Selected==-1);
// multi-select returns every option index whose value is in the set (off-list
// free-solo values have no index and are omitted — use Values for those).
func (c *ComboBox) Selection() []int {
	if c.Multiple {
		out := make([]int, 0, len(c.selectedVals))
		for i := range c.options {
			if c.isSelectedValue(c.optionValueAt(i)) {
				out = append(out, i)
			}
		}
		return out
	}
	if c.Selected < 0 || c.Selected >= len(c.options) {
		return nil
	}
	return []int{c.Selected}
}

// hasSelection reports whether there's anything to clear — drives the clear ✕'s
// visibility and the ClearSelection no-op guard. Multi: a non-empty value set.
// Editable (filtering): a committed value, or pending filter text — an
// Autocomplete with only its implicit index-0 default and an empty trigger
// reads as "nothing to clear", but typed-to-filter text without a commit (the
// search-field pattern) must still offer the ✕ or the filter strands with no
// way to reset it.
// Select: a valid selected index (the trigger always shows that option).
func (c *ComboBox) hasSelection() bool {
	if c.Multiple {
		return len(c.selectedVals) > 0
	}
	if c.filtering {
		if c.committedValue != "" {
			return true
		}
		if c.input != nil && strings.TrimSpace(c.input.Text()) != "" {
			return true
		}
		return false
	}
	return c.Selected >= 0 && c.Selected < len(c.options)
}

// ClearSelection resets the combo to no selection: the index/value set is
// emptied, the trigger blanks, and Changed fires with an empty event (and
// SubscribeMultiChanged with an empty set for multi-select) so subscribers
// react. The clear ✕ (shown when Clearable and there is a selection or pending
// filter text) calls this; callers may invoke it directly to reset
// programmatically. No-op when already empty.
func (c *ComboBox) ClearSelection() {
	if !c.hasSelection() {
		return
	}
	if c.Multiple {
		c.selectedVals = nil
	} else {
		c.Selected = -1
	}
	c.committedValue = ""
	c.setTriggerText("") // editable trigger shows live text; blank it explicitly
	c.changed.Publish(ComboChangeEvent{Index: -1, Value: "", Selected: nil})
	if c.Multiple {
		c.multiChanged.Publish(nil)
	}
	c.RepaintSelf()
	c.revalidateAfterChange()
}

// deselectValue drops v from the multi-select set — the path a selection chip's
// ✕ takes — and publishes like a dropdown toggle (Changed with the removed
// value, then the full set on SubscribeMultiChanged). An open dropdown re-reads
// the set: editable multi re-lists the value it had hidden, a checkbox list
// unticks it. No-op when v is not selected.
func (c *ComboBox) deselectValue(v string) {
	if !c.isSelectedValue(v) {
		return
	}
	c.selectedVals = removeValue(c.selectedVals, v)
	if c.filtering {
		c.refilter()
	} else if c.content != nil {
		c.content.list.ClearSelection()
		c.seedSelection()
		c.content.RepaintSelf()
	}
	c.changed.Publish(ComboChangeEvent{Index: c.indexOfValue(v), Value: v, Selected: c.Selection()})
	c.multiChanged.Publish(c.Values())
	c.Repaint()
}

// SetSelected toggles a specific option index. For single-select sets Selected;
// for multi-select adds/removes the option's value in the set. Out-of-range is
// a no-op.
func (c *ComboBox) SetSelected(idx int, v bool) {
	if idx < 0 || idx >= len(c.options) {
		return
	}
	if c.Multiple {
		val := c.optionValueAt(idx)
		if v {
			if !c.isSelectedValue(val) {
				c.selectedVals = append(c.selectedVals, val)
			}
		} else {
			c.selectedVals = removeValue(c.selectedVals, val)
		}
	} else if v {
		c.Selected = idx
		// Editable variants (Autocomplete / FreeSolo) paint the trigger from the
		// live filter text, not triggerLabel(), so a programmatic SetSelected must
		// also push the chosen label into the field — otherwise the trigger renders
		// blank even though Selected is correct (e.g. a FontPicker re-seeded from a
		// persisted value on restart looked "no longer selected"). commitIndex does
		// the same on a user pick.
		if c.filtering {
			c.committedValue = c.optionValueAt(idx)
			c.setTriggerText(c.options[idx])
		}
	} else if c.Selected == idx {
		c.Selected = -1
	}
	c.RepaintSelf()
	c.revalidateAfterChange()
}

// removeValue returns vals with the first occurrence of v removed.
func removeValue(vals []string, v string) []string {
	for i, s := range vals {
		if s == v {
			return append(vals[:i:i], vals[i+1:]...)
		}
	}
	return vals
}
func (c *ComboBox) SubscribeChanged(fn func(ComboChangeEvent)) func() {
	return c.changed.Subscribe(fn)
}

// Trigger returns the embedded TextInput backing the trigger field so
// callers can tune surface-level knobs (Variant, Size, Enabled, ReadOnly,
// adornments) without ComboBox having to forward every property.
func (c *ComboBox) Trigger() *TextInput { return c.input }

// Variant returns the trigger field's MUI TextField variant (Filled /
// Outlined / Bare). Forwards to the embedded trigger so the field
// is discoverable as a top-level ComboBox property — notably by the host's
// widget-schema generator and property panel, which key off exported
// Variant()/SetVariant() pairs.
func (c *ComboBox) Variant() theme.TextInputVariant { return c.input.Variant() }

// SetVariant changes the trigger field's visual variant. Companion to
// Variant; see that method for why this is forwarded rather than reached
// through Trigger().
func (c *ComboBox) SetVariant(v theme.TextInputVariant) { c.input.SetVariant(v) }

// Size returns the trigger field's Material 3 density (Medium / Small). Forwards to
// the embedded trigger so the density is discoverable as a top-level
// ComboBox property — notably by the host's widget-schema generator and
// property panel, which key off exported Size()/SetSize() pairs.
func (c *ComboBox) Size() theme.TextInputSize { return c.input.Size() }

// SetSize changes the trigger field's density. Companion to Size; see that
// method for why this is forwarded rather than reached through Trigger().
func (c *ComboBox) SetSize(s theme.TextInputSize) { c.input.SetSize(s) }

// Fill returns the trigger field's effective fill: the authored Fill override
// when set, else the variant- and state-derived default recovered to its
// theme token (what the property panel shows and the frame draws).
func (c *ComboBox) Fill() theme.ColorValue { return c.effFill() }

// SetFill sets the trigger field's Fill override (zero follows the theme),
// clearing the cached chrome so the frame redraws with it.
func (c *ComboBox) SetFill(v theme.ColorValue) {
	c.input.Fill = v
	c.input.chromeStyle = nil
	c.input.Repaint()
}

// TextColor returns the trigger field's effective text color: the authored
// TextColor override when set, else the variant- and state-derived default
// recovered to its theme token.
func (c *ComboBox) TextColor() theme.ColorValue { return c.effText() }

// SetTextColor sets the trigger field's TextColor override (zero follows the
// theme), clearing the cached chrome so the frame redraws with it.
func (c *ComboBox) SetTextColor(v theme.ColorValue) {
	c.input.TextColor = v
	c.input.chromeStyle = nil
	c.input.Repaint()
}

// BorderColor returns the trigger field's effective border color: the authored
// BorderColor override when set, else the variant- and state-derived default
// recovered to its theme token.
func (c *ComboBox) BorderColor() theme.ColorValue { return c.effBorderColor() }

// SetBorderColor sets the trigger field's BorderColor override (zero follows
// the theme), clearing the cached chrome so the frame redraws with it.
func (c *ComboBox) SetBorderColor(v theme.ColorValue) {
	c.input.BorderColor = v
	c.input.chromeStyle = nil
	c.input.Repaint()
}

// BorderWidth returns the trigger field's effective border width: the authored
// BorderWidth override when set, else the variant-derived default.
func (c *ComboBox) BorderWidth() theme.DimValue { return c.effBorderWidth() }

// SetBorderWidth sets the trigger field's BorderWidth override (zero follows
// the theme), clearing the cached chrome so the frame redraws with it.
func (c *ComboBox) SetBorderWidth(v theme.DimValue) {
	c.input.BorderWidth = v
	c.input.chromeStyle = nil
	c.input.Repaint()
}

// UseCellVariant bares the trigger field when the Tree mounts the combo as a
// cell, so it sits flush in the grid. Satisfies the tree's TreeCellVariant
// interface.
func (c *ComboBox) UseCellVariant() { c.SetVariant(theme.TextInputBare) }

// ConsumesCellClick marks the combo as owning its click when it sits in a tree
// cell, so opening the dropdown doesn't also select the row. Satisfies the
// tree's CellClickConsumer interface.
func (c *ComboBox) ConsumesCellClick() bool { return true }

// Label / Placeholder / HelperText / Required / ErrorText / Error forward the trigger field's MUI
// TextField chrome. They exist as direct ComboBox methods — not just via
// Trigger() — for the same reason Variant does: the schema generator and
// property panel key off exported X()/SetX() pairs on the widget itself, so without
// these the catalog's Label/Placeholder/HelperText/ErrorText/Error entries silently never
// render (it can't see Trigger()'s accessors).
func (c *ComboBox) Label() string           { return c.input.Label() }
func (c *ComboBox) SetLabel(s string)       { c.input.SetLabel(s) }
func (c *ComboBox) Placeholder() string     { return c.input.Placeholder() }
func (c *ComboBox) SetPlaceholder(s string) { c.input.SetPlaceholder(s) }
func (c *ComboBox) HelperText() string      { return c.input.HelperText() }
func (c *ComboBox) SetHelperText(s string)  { c.input.SetHelperText(s) }
func (c *ComboBox) Required() bool          { return c.input.Required }
func (c *ComboBox) SetRequired(v bool)      { c.input.SetRequired(v) }

// Enabled reports whether the trigger field is enabled (true by default).
func (c *ComboBox) Enabled() bool { return c.input.Enabled }

// SetEnabled toggles the trigger field's enabled state. A disabled combo
// paints the frame's disabled tones, never opens (mouse, keyboard or
// SetExpanded), and hides its chevron, clear ✕ and chip ✕ — none can act.
func (c *ComboBox) SetEnabled(v bool) {
	c.input.SetEnabled(v)
	c.syncInert()
}

// ReadOnly reports whether the trigger field is read-only.
func (c *ComboBox) ReadOnly() bool { return c.input.ReadOnly }

// SetReadOnly toggles the trigger field's read-only state: the frame's faint
// read-only ring, the value selectable and copyable, and — like a disabled
// combo — no opening and no chevron, clear ✕ or chip ✕.
func (c *ComboBox) SetReadOnly(v bool) {
	c.input.SetReadOnly(v)
	c.syncInert()
}

// inert reports whether the combo cannot act: its trigger is disabled or
// read-only.
func (c *ComboBox) inert() bool { return !c.input.Enabled || c.input.ReadOnlyEffective() }

// syncInert follows a change to the trigger's Enabled / ReadOnly (a setter
// above, or a catalog FieldSpec writing the trigger directly): an inert combo
// closes its popup, and the typing seam is re-derived — a read-only trigger
// lifts typingOff so its value can be selected and copied (the frame's
// read-only behaviour), while Select keeps typing off otherwise.
func (c *ComboBox) syncInert() {
	if c.inert() {
		c.collapse()
	}
	c.syncTriggerTyping()
	c.input.Repaint()
	c.Repaint()
}

// syncTriggerTyping derives the trigger's typing-off seam: off for the
// editable variants (they type to filter) and for a read-only trigger (its
// ReadOnly already refuses edits but keeps selection and copy); on for a
// Select trigger, which shows its value as static text.
func (c *ComboBox) syncTriggerTyping() {
	c.input.typingOff = !c.filtering && !c.input.ReadOnlyEffective()
}

// ErrorText returns the trigger field's error supporting text.
func (c *ComboBox) ErrorText() string { return c.input.ErrorText() }

// SetErrorText updates the trigger field's error supporting text.
func (c *ComboBox) SetErrorText(s string) { c.input.SetErrorText(s) }

// Error reports whether the trigger field is showing its error visual state.
func (c *ComboBox) Error() bool { return c.input.Error() }

// SetError toggles the trigger field's error visual state.
func (c *ComboBox) SetError(v bool) { c.input.SetError(v) }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses the required message.
func (c *ComboBox) ValidationMessage() string { return c.input.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the default.
func (c *ComboBox) SetValidationMessage(s string) { c.input.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss.
func (c *ComboBox) ValidateOn() ValidateTrigger { return c.input.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (c *ComboBox) SetValidateOn(v ValidateTrigger) { c.input.SetValidateOn(v) }

// Validate runs the field's checks: a required field may not be empty
// (single-select: no committed value; Multiple: no selected values). On a
// failure it shows the failure (sets the error and its text —
// ValidationMessage, or "{Label} is required" when empty) and reports false;
// on a pass it clears only an error it showed itself (restoring the host's
// error text) and reports true, leaving a host-set error untouched. The
// error, its text and the owned-error bookkeeping all live on the trigger.
func (c *ComboBox) Validate() bool {
	empty := c.Value() == ""
	if c.Multiple {
		empty = len(c.Values()) == 0
	}
	if empty && c.Required() {
		c.input.showValidationError(c.input.requiredMessage())
		return false
	}
	c.input.clearValidationError()
	return true
}

// revalidateAfterChange re-runs Validate once a validation error has shown,
// so the error clears as soon as the value is fixed (the Material
// behaviour), whatever ValidateOn says.
func (c *ComboBox) revalidateAfterChange() {
	if c.input.ownsError {
		c.Validate()
	}
}

// SetContentInsetX forwards a horizontal content inset to the trigger
// TextInput so a ComboBox dropped in a Tree cell lays out edge-to-edge
// (filled-cell focus outline) while its label stays aligned with plain
// cells. Implements the same inset-editor interface as TextInput.
func (c *ComboBox) SetContentInsetX(px int) { c.input.ContentInsetX = px }

// retainSelectionOnOptionChange keeps the combo's selection across an option-list
// replacement (called by SetOptions / SetOptionPairs after the new list is in
// place). oldSingle is the previously reported single value ("" when nothing was
// selected); oldMulti is the previous multi-select value set.
func (c *ComboBox) retainSelectionOnOptionChange(oldSingle string, oldMulti []string) {
	if c.Multiple {
		newVals := make([]string, 0, len(oldMulti))
		removed := ""
		removedFound := false
		for _, v := range oldMulti {
			if c.freeSolo && c.indexOfValue(v) < 0 {
				newVals = append(newVals, v)
				continue
			}
			if c.indexOfValue(v) >= 0 {
				newVals = append(newVals, v)
			} else if !removedFound {
				removed = v
				removedFound = true
			}
		}
		shrunk := len(newVals) < len(oldMulti)
		c.selectedVals = newVals
		if shrunk {
			c.changed.Publish(ComboChangeEvent{Index: c.indexOfValue(removed), Value: removed, Selected: c.Selection()})
			c.multiChanged.Publish(c.Values())
			c.revalidateAfterChange()
		}
		return
	}
	c.selectedVals = nil
	if oldSingle == "" {
		// nothing was selected: keep today's clamp-only behavior
		if c.Selected >= len(c.options) {
			c.Selected = len(c.options) - 1
		}
		return
	}
	if c.filtering {
		if idx := c.indexOfValue(oldSingle); idx >= 0 {
			c.Selected = idx
			c.committedValue = oldSingle
			return
		}
		if c.freeSolo {
			c.Selected = -1
			c.committedValue = oldSingle
			return
		}
		// Autocomplete without freeSolo: clear
		c.committedValue = ""
		c.setTriggerText("")
		c.Selected = -1
		c.changed.Publish(ComboChangeEvent{Index: -1, Value: "", Selected: nil})
		c.revalidateAfterChange()
		return
	}
	// ComboSelect
	if idx := c.indexOfValue(oldSingle); idx >= 0 {
		c.Selected = idx
		return
	}
	// missing: clear
	c.Selected = -1
	c.committedValue = ""
	c.setTriggerText("")
	c.changed.Publish(ComboChangeEvent{Index: -1, Value: "", Selected: nil})
	c.revalidateAfterChange()
}
