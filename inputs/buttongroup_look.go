package inputs

// ButtonGroupLook selects which look a ButtonGroup paints: an action bar,
// a segmented selector, a multi-state switch, or a navigation list. It
// replaces the Pill bool — the look is a named choice, not a flag — so a
// Filled group with a selection (an action bar whose members wear Variant)
// can never be mistaken for a segmented selector.
//
//   - ButtonGroupActions (the default): an action bar or toolbar whose members
//     wear Variant, connected when Gap == 0. Actions never select; destinations
//     may still single-select (a menu toolbar's 1-hot rail), but the look stays
//     the members' own chrome.
//
//   - ButtonGroupSegmented: the pick-one-or-several strip (Material 3 segmented
//     button): one outlined strip, the chosen option filled with the group's
//     selected pair. Gap is ignored by this look — a segmented strip is always
//     flush.
//
//   - ButtonGroupSwitch: the pill track + thumb (what Pill=true drew): one
//     track with a thumb over the active segment and equal-width segments.
//     Only on a horizontal flush rail; Vertical or gapped rails never pill.
//
//   - ButtonGroupNavigation: a navigation list (Material 3 navigation drawer):
//     vertical or horizontal, items are destinations, one is the current page.
//     No outline, no dividers; the current page reads by its pill alone.
//
//   - ButtonGroupSplit: one pill, a label segment plus a square chevron segment
//     with a hairline divider; the chevron opens a menu of the remaining
//     entries under the whole control. Every entry acts, none checks. Gap,
//     Vertical, CollapseToMenu, PinnedCount, spacers and dividers are ignored.
//
// A group that selects among options wears Segmented or Switch; a group that
// acts wears Actions; a group that navigates among pages wears Navigation.
// Segmented and Switch ignore CollapseToMenu, spacers and divider entries; an
// action entry in a Segmented strip is a segment that never checks.
type ButtonGroupLook int

const (
	// ButtonGroupActions is the default: an action bar or toolbar whose
	// members wear the group's Variant, connected when Gap == 0.
	ButtonGroupActions ButtonGroupLook = iota
	// ButtonGroupSegmented is the pick-one-or-several strip: one outlined
	// strip, the chosen option filled with the group's selected pair
	// (Material 3 segmented button).
	ButtonGroupSegmented
	// ButtonGroupSwitch is the multi-state switch: a pill track with a thumb
	// over the active segment.
	ButtonGroupSwitch
	// ButtonGroupNavigation is a navigation list: vertical or horizontal
	// items are destinations, one is the current page. No outline, no
	// dividers; the current page reads by its soft pill alone. Appended
	// last so stored Look values keep their meaning.
	ButtonGroupNavigation
	// ButtonGroupSplit is the split button: one pill made of a label
	// segment (entry 0) and a square chevron segment that opens a menu of
	// entries 1..n, anchored under the whole group. Appended after
	// Navigation so stored Look values keep their meaning.
	ButtonGroupSplit
)

// String names the look for the inspector.
func (l ButtonGroupLook) String() string {
	switch l {
	case ButtonGroupSegmented:
		return "Segmented"
	case ButtonGroupSwitch:
		return "Switch"
	case ButtonGroupNavigation:
		return "Navigation"
	case ButtonGroupSplit:
		return "Split"
	default:
		return "Actions"
	}
}

// SetActive selects destination idx without publishing Changed: the
// programmatic restore path (a form loading a saved value, a clock syncing
// its columns to SetValue). Use Select for a user-equivalent action that
// observers must see; use SetActive when the change originates from the model
// and re-publishing it would loop or double-handle. SetActive(-1) clears the
// rail to none: every member unchecked, Active() == -1.
func (bg *ButtonGroup) SetActive(idx int) {
	if idx < 0 {
		bg.active = -1
		for _, btn := range bg.buttons {
			if btn == nil {
				continue
			}
			btn.SetChecked(false)
		}
		return
	}
	bg.selectButtonSilent(idx)
}

// CheckedIndices returns the ascending destination indices whose member is
// checked. In single-select it is [Active()] or empty; in MultiToggle it
// names every toggled-on option.
func (bg *ButtonGroup) CheckedIndices() []int {
	var out []int
	for i := range bg.buttons {
		if bg.kindAt(i) != kindButton {
			continue
		}
		if btn := bg.buttons[i]; btn != nil && btn.Checked() {
			out = append(out, i)
		}
	}
	return out
}

// SetCheckedIndices checks exactly the given destinations, silently
// (publishes nothing): the programmatic restore path for several-of-N rails.
// Only meaningful on a MultiToggle group; on a single-select rail it is a
// no-op. Unknown or non-destination indices are ignored.
func (bg *ButtonGroup) SetCheckedIndices(idx []int) {
	if !bg.MultiToggle {
		return
	}
	want := make(map[int]bool, len(idx))
	for _, i := range idx {
		if bg.kindAt(i) == kindButton {
			want[i] = true
		}
	}
	for i := range bg.buttons {
		if bg.kindAt(i) != kindButton {
			continue
		}
		if btn := bg.buttons[i]; btn != nil {
			btn.SetChecked(want[i])
		}
	}
}
