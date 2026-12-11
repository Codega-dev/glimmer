package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInput_FloatLabelSnapsOnFirstLayoutAfterUpdate guards the
// user-reported "Adding a row, animates all of the number inputs,
// moving the label up to the top border" regression. The dispatcher
// runs Update before Layout on a freshly-mounted widget, so Update
// nudges floatTick to 1 before Layout's old "snap when floatTick==0"
// check fires — which then skipped the snap and let the label animate
// over the next ~6 frames. The fix gates the snap on a separate
// floatSnapped flag so it always runs once per widget lifetime.
func TestTextInput_FloatLabelSnapsOnFirstLayoutAfterUpdate(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("snap")
	ti.SetLabel("Spacing")
	ti.SetText("0") // non-empty: floating-label target = 1 immediately

	// Simulate the dispatcher's normal frame order: Update fires before
	// Layout on a newly-mounted widget. Without the fix this left
	// floatTick == 1 (already nudged), and the Layout snap's
	// `floatTick == 0` precondition silently skipped.
	ti.Update()
	ti.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 56})

	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	if ti.floatTick != dur {
		t.Errorf("floatTick after first Layout: want %d (snapped), got %d (animating)", dur, ti.floatTick)
	}
}

// TestTextInput_LabelFloatsWhenPlaceholderPresent guards the reported overlap
// bug: a field (notably a ComboBox trigger) with BOTH a Label and a Placeholder
// painted the resting label directly on top of the placeholder text — both live
// at the value baseline. MUI shrinks the label when a placeholder is set so the
// placeholder stays legible; the label must float even for an empty, unfocused
// field.
func TestTextInput_LabelFloatsWhenPlaceholderPresent(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("combo_trigger")
	ti.SetLabel("Server Table")
	ti.SetPlaceholder("Select a table")
	// Empty + unfocused: without the placeholder the label would rest at the
	// value baseline (the empty-field case above). The placeholder forces it up.
	if !ti.labelShouldFloat() {
		t.Fatalf("labelShouldFloat should be true when a placeholder is set")
	}
	ti.Update()
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 56})

	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	if ti.floatTick != dur {
		t.Errorf("label + placeholder should snap floated (floatTick=%d), got %d", dur, ti.floatTick)
	}
}

// TestTextInput_SmallFilledLabelReservesFloatRoom guards the reported
// "combobox label overlaps its value for some variants" regression: a Small
// Filled field cannot hold two rows in its 24px box, so a labelled one shows
// its label as a fixed Caption row ABOVE the box (never floating, never
// inside) while the box keeps the dense unlabelled pads. Assert at the
// geometry level, the root of the layout.
func TestTextInput_SmallFilledLabelReservesFloatRoom(t *testing.T) {
	applyDefaultTheme(t)
	tok := theme.Active().Tokens
	floatH := fieldCaptionLineHeight()

	labelled := NewTextInput("small_filled_labelled")
	labelled.SetVariant(theme.TextInputFilled)
	labelled.SetSize(theme.TextInputSizeSmall)
	labelled.SetLabel("Category")
	labelled.SetText("None")
	if got, want := labelled.naturalLabelRow(), floatH+tok.Space(0.5); got != want {
		t.Errorf("Small Filled labelled label row = %d, want cap + Space(0.5) = %d", got, want)
	}
	unlabelled := NewTextInput("small_filled_unlabelled")
	unlabelled.SetVariant(theme.TextInputFilled)
	unlabelled.SetSize(theme.TextInputSizeSmall)
	upad := unlabelled.themedStyle().Padding
	lpad := labelled.themedStyle().Padding
	if upad != lpad {
		t.Errorf("Small Filled box pads differ with a label: labelled %+v, unlabelled %+v (box stays 24)", lpad, upad)
	}

	// Scoped: an UNLABELLED Small Filled field keeps no label row.
	if got := unlabelled.naturalLabelRow(); got != 0 {
		t.Errorf("unlabelled Small Filled label row = %d, want 0", got)
	}
}

// TestTextInput_FloatLabelStillSnapsForEmptyThenFilled confirms the
// reverse: an empty-text field's label stays down (floatTick=0) after
// Layout, and only animates when the user focuses or types — the
// floatSnapped guard must not trap floatTick at 0 forever.
func TestTextInput_FloatLabelStaysDownForEmptyField(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("empty")
	ti.SetLabel("Spacing")
	// no Text, no focus: target = 0
	ti.Update()
	ti.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 56})

	if ti.floatTick != 0 {
		t.Errorf("empty-field floatTick after first Layout: want 0 (label down), got %d", ti.floatTick)
	}

	// Subsequent text entry must let Update animate up normally.
	ti.SetText("hi")
	prev := ti.floatTick
	ti.Update()
	if ti.floatTick <= prev {
		t.Errorf("post-fill Update should advance floatTick; was %d, now %d", prev, ti.floatTick)
	}
}
