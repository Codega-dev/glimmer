package inputs

import (
	"github.com/ricochet2200/glimmer/selection"
)

// RadioChangeEvent carries the index and value of a RadioButton
// selection change.
type RadioChangeEvent struct {
	Index int
	Value string
}

// RadioVariant selects how the radio group renders. Ring is the classic
// ring+dot list; Card renders each option as an outlined tile with a title,
// optional description (Descriptions), and optional trailing value (Trailing);
// for a segmented one-of-N strip use a Segmented [ButtonGroup]. It maps onto
// the embedded SelectableList's Indicator.
type RadioVariant int

const (
	RadioRing RadioVariant = iota // ring + dot rows (default)
	RadioCard                     // outlined radio-card tiles
)

// RadioButton is a single-select option list rendered with the Material 3 ring
// indicator. It is a thin facade over [SelectableList] that fixes
// Mode = SelectionSingle and RequireSelection = true (a radio is never
// deselectable).
//
// Variants supported (mirrors https://mui.com/material-ui/react-radio-button/):
//   - Variant: Ring (ring + dot rows, default) or Card (outlined radio-card
//     tiles with title / description / trailing value).
//   - Size: Medium (20dp ring, 24dp row) or Small (16dp ring, 20dp row).
//   - Color: tints the selected ring + dot (defaults to Primary).
//
// **invariant:** the embedded SelectableList's Indicator is SelectableIndicatorRing
// or SelectableIndicatorCard; Mode is selection.Single and
// RequireSelection is true; SelectedIndex is the canonical state and Selected
// mirrors it.
type RadioButton struct {
	*SelectableList
}

// NewRadioButton returns a single-select RadioButton backed by a
// [SelectableList]. At read access (core.AccessRead, own or inherited) the
// selected ring and dot show at full strength, clicks and hover change
// nothing and fire no change event, and no state layer paints; a disabled
// widget that is also read looks disabled.
func NewRadioButton(id string, options []string) *RadioButton {
	sl := NewSelectableList(id, options)
	sl.readGated = true
	sl.Indicator = SelectableIndicatorRing
	sl.Orientation = SelectableOrientationVertical
	sl.Mode = selection.Single
	sl.RequireSelection = true
	return &RadioButton{SelectableList: sl}
}

// Variant reports how the group renders (Ring rows or Card tiles),
// derived from the embedded SelectableList's Indicator.
func (r *RadioButton) Variant() RadioVariant {
	if r.Indicator == SelectableIndicatorCard {
		return RadioCard
	}
	return RadioRing
}

// SetVariant switches the rendering by setting the embedded SelectableList's
// Indicator (Mode / RequireSelection stay fixed). Both variants stack
// vertically.
func (r *RadioButton) SetVariant(v RadioVariant) {
	if v == RadioCard {
		r.Indicator = SelectableIndicatorCard
	} else {
		r.Indicator = SelectableIndicatorRing
	}
	r.Orientation = SelectableOrientationVertical
	r.RepaintSelf()
}

// Value returns the selected option's text — the bindable value a field
// condition reads as `<id>.value`. Empty when nothing is selected.
func (r *RadioButton) Value() string {
	if r.SelectedIndex >= 0 && r.SelectedIndex < len(r.Options) {
		return r.Options[r.SelectedIndex]
	}
	return ""
}

// radioNoSelection is the SelectedIndex a fresh [NewSelectableList] starts
// with: no option picked. SetValue falls back to it for a value that is not
// an option.
const radioNoSelection = -1

// SetValue selects the option whose text is v, without publishing Changed; a v
// that is not an option clears the selection to what a fresh group shows.
// Options must be bound before Value: a host binds a row's fields in declared
// order, so Value is declared after Options.
func (r *RadioButton) SetValue(v string) {
	idx := radioNoSelection
	for i, o := range r.Options {
		if o == v {
			idx = i
			break
		}
	}
	if idx >= 0 {
		r.Selected = map[int]bool{idx: true}
	} else {
		r.Selected = map[int]bool{}
	}
	r.SelectedIndex = idx
	r.RepaintSelf()
}

// SubscribeChanged registers fn to be called when the selected option
// changes. The payload carries the index and the corresponding option
// value, matching the historical RadioButton signature.
func (r *RadioButton) SubscribeChanged(fn func(RadioChangeEvent)) func() {
	return r.SelectableList.SubscribeChanged(func(sel []int) {
		ev := RadioChangeEvent{Index: -1}
		if len(sel) > 0 {
			ev.Index = sel[0]
			if ev.Index >= 0 && ev.Index < len(r.Options) {
				ev.Value = r.Options[ev.Index]
			}
		}
		fn(ev)
	})
}
