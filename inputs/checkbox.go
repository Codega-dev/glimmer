package inputs

import (
	"github.com/ricochet2200/glimmer/selection"
)

// Checkbox is a multi-select option list rendered with the Material 3 box
// indicator. It is a thin facade over [SelectableList] that fixes
// Indicator = SelectableIndicatorBox and Mode = SelectionMulti.
//
// Variants supported (mirrors https://mui.com/material-ui/react-checkbox/):
//   - Size: Medium (18dp box, 24dp row) or Small (14dp box, 20dp row).
//   - Color: tints the checked-state fill (defaults to Primary).
//   - Checkbox (built-in catalog variant): the standard face —
//     StrikeOnComplete off, so a checked option's label renders plain.
//   - CheckboxTask (built-in catalog variant): flips StrikeOnComplete, so a
//     checked option's label renders struck-through in the disabled tone — the
//     Material 3 completed-task treatment.
//
// **invariant:** the embedded SelectableList's Indicator is SelectableIndicatorBox
// and Mode is selection.Multi; mutating those fields directly
// switches the render path and is unsupported.
type Checkbox struct {
	*SelectableList
}

// NewCheckbox returns a multi-select Checkbox backed by a
// [SelectableList]. At read access (core.AccessRead, own or inherited) the
// checked marks show at full strength, clicks and hover change nothing and
// fire no change event, and no state layer paints; a disabled widget that is
// also read looks disabled.
func NewCheckbox(id string, options []string) *Checkbox {
	sl := NewSelectableList(id, options)
	sl.readGated = true
	sl.Indicator = SelectableIndicatorBox
	sl.Orientation = SelectableOrientationVertical
	sl.Mode = selection.Multi
	return &Checkbox{SelectableList: sl}
}

// SetChecked sets the first option's checked state and repaints. This is the
// uniform setter a data binding's value-sink writes through: a bool record
// field drives a single-option checkbox (the common data-bound shape). Multi-
// option groups still toggle per-option via user clicks.
func (c *Checkbox) SetChecked(b bool) {
	if c.Selected == nil {
		c.Selected = map[int]bool{}
	}
	c.Selected[0] = b
	c.Repaint()
}

// Checked reports the first option's checked state — the bindable checkedness
// a field condition reads as `<id>.checked`. False when there are no options.
func (c *Checkbox) Checked() bool {
	if len(c.Options) == 0 {
		return false
	}
	return c.Selected[0]
}
