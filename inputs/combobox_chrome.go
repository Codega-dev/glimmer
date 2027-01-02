package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// collapse closes the dropdown by dismissing the popover. onPopDismiss is
// the single place that clears the live popover + content — both the
// programmatic close path (this function) and the dispatcher-driven
// dismissal (click outside, Escape via the Popover's OnDismiss hook) route
// through it, so combo state and dispatcher state can't diverge.
//
// We invoke onPopDismiss directly after asking the dispatcher to drop the
// popover so headless tests (no MainWindow / no dispatcher) still see the
// close run. onPopDismiss is idempotent — it self-guards against the
// dispatcher having already fired it.
//
// Housekeeping closes (this function) never settle trigger text: refilter
// collapses a dropdown the user's keystrokes just emptied, and settling
// there would commit half-typed filter text mid-composition. Only a real
// user dismissal (onUserDismiss) settles.
func (c *ComboBox) collapse() {
	if c.pop == nil {
		return
	}
	c.quietDismiss = true
	c.pop.Dismiss()
	c.onPopDismiss()
	c.quietDismiss = false
	c.Repaint()
}

// onPopDismiss clears the live popover + content and refreshes trigger
// focus. Wired as the Popover's OnDismiss hook (click-outside) and called
// directly by collapse(). Idempotent: a no-op once the popover is cleared.
func (c *ComboBox) onPopDismiss() {
	if c.pop == nil {
		return
	}
	c.pop = nil
	c.content = nil
	c.browsing = false // next open re-decides browse vs filter
	c.syncTriggerFocus()
	c.Repaint()
}

// onUserDismiss is the Popover's OnDismiss hook: a real user dismissal
// (click outside) settles pending trigger text before clearing, while a
// programmatic collapse (quietDismiss) just clears. Click-outside lands
// here before the click itself routes, so an Apply-style button pressed
// with typed text reads settled values.
func (c *ComboBox) onUserDismiss() {
	if c.quietDismiss {
		c.quietDismiss = false
	} else {
		c.settleTriggerText()
	}
	c.onPopDismiss()
}

// effFill / effText / effBorderColor / effBorderWidth report what the
// property panel shows for the style fields: the trigger TextInput's own,
// because that is what the Fill / TextColor / BorderColor / BorderWidth
// catalog fields write and what the frame draws (the override when set,
// else the variant- and state-derived default recovered to its token).
func (c *ComboBox) effFill() theme.ColorValue        { return c.input.effFill() }
func (c *ComboBox) effText() theme.ColorValue        { return c.input.effText() }
func (c *ComboBox) effBorderColor() theme.ColorValue { return c.input.effBorderColor() }
func (c *ComboBox) effBorderWidth() theme.DimValue   { return c.input.effBorderWidth() }

// comboMinWidth() is a sane floor so a combobox with only short options still
// reads as a control rather than a stub.
const comboMinWidthMult = 45

// activeChips returns the pill list to render in the trigger: either the
// caller's static Chips slice, or — when ChipDisplay+Multiple — chips derived
// from the selected value set (one pill per value, showing its label).
func (c *ComboBox) activeChips() []ComboChip {
	if c.chipsCarrySelection() {
		out := make([]ComboChip, 0, len(c.selectedVals))
		for _, v := range c.selectedVals {
			ch := ComboChip{Text: c.labelForValue(v), value: v}
			if i := c.indexOfValue(v); i >= 0 {
				if st := c.optionStyleAt(i); st.chip {
					ch.IconName, ch.status, ch.tone = st.icon, true, st.tone
				}
			}
			out = append(out, ch)
		}
		return out
	}
	if st, i := c.selectedChipOption(); st.chip {
		return append(append([]ComboChip(nil), c.Chips...),
			ComboChip{IconName: st.icon, Text: c.options[i], status: true, tone: st.tone})
	}
	return c.Chips
}

// chipsCarrySelection reports whether the trigger's chips are the multi-select
// value set (one removable chip per value) rather than the caller's static
// Chips. Editable multi always shows its picked values as chips (it has no
// checkbox dropdown to read them from); ComboSelect multi shows them when
// ChipDisplay is opted in.
func (c *ComboBox) chipsCarrySelection() bool {
	return c.Multiple && (c.ChipDisplay || c.filtering)
}

// clearsAll reports whether the trailing clear-all ✕ applies. It does not when
// the chips carry the selection: each chip removes its own value on hover, so a
// field-wide ✕ would be a second, blunter way to do the same thing.
func (c *ComboBox) clearsAll() bool {
	return c.Clearable && !c.chipsCarrySelection()
}

// syncAdornments wires StartAdornment (chips strip) on/off based on the
// current chip list (from activeChips); the EndAdornment (chevron) is
// registered once in NewComboBox and never changes. Also forces the
// trigger's label into the floated position when chips fill the value
// area (the idle-position label would otherwise collide with the first
// chip pill). Called from Measure / Layout / Draw so the input reflects
// the latest configuration without ComboBox needing a setter.
// syncAdornments aligns the trigger input's chrome with the current
// selection: the chip strip adornment, the floating label, and the hover
// overflow text. Reports whether anything changed, so Layout can repaint
// exactly when the chrome actually moved — a steady-state Layout must stay
// side-effect free, or every layout pass re-rasterises the whole tree.
func (c *ComboBox) syncAdornments() (changed bool) {
	// A Small chip field keeps its strip with no chip too: the strip holds
	// the 32px chip row open (see smallChipRow).
	any := c.smallChipRow()
	for _, chip := range c.activeChips() {
		if chip.IconName != "" || chip.Text != "" {
			any = true
			break
		}
	}
	if any {
		if c.chipAdorn == nil {
			c.chipAdorn = newComboChipAdornment(c)
		}
		if c.input.StartAdornment != core.Widget(c.chipAdorn) {
			c.input.setStartAdornment(c.chipAdorn)
			changed = true
		}
	} else if c.chipAdorn != nil && c.input.StartAdornment == core.Widget(c.chipAdorn) {
		// Drop only the chip strip this method installed: a leading
		// adornment the caller set on Trigger() is theirs to keep.
		c.input.setStartAdornment(nil)
		changed = true
	}
	if want := c.ChipDisplay && c.Multiple && len(c.Selection()) > 0; c.input.FloatLabel != want {
		c.input.FloatLabel = want
		changed = true
	}
	// When the chip strip carries the selection (auto-derived chips), the
	// trigger's text no longer names it — feed the joined selection to the
	// trigger's overflow seam so hovering the chips still shows the whole
	// set. Otherwise the seam tracks the trigger text as usual.
	var seam string
	if c.chipsCarrySelection() {
		seam = c.selectionSummary()
	}
	if c.input.overflowFull != seam {
		c.input.overflowFull = seam
		changed = true
	}
	return changed
}

// selectedChipOption returns the selected option's style and index when a
// single-select, non-editable trigger shows it as one chip (the option has
// Chip set and no RenderValue overrides the text); else a zero style.
func (c *ComboBox) selectedChipOption() (optionStyle, int) {
	if c.Multiple || c.filtering || c.RenderValue != nil || c.Selected < 0 || c.Selected >= len(c.options) {
		return optionStyle{}, -1
	}
	return c.optionStyleAt(c.Selected), c.Selected
}
