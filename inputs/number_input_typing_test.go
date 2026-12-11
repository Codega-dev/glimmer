package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestNumberInput_PrefixBelowMinNoLiveError is the regression for "can't enter
// a value without an error": typing toward a valid value whose prefixes are
// below Min (e.g. 6 → 60 → 600 in a [100,900] weight field) must not flag the
// field red. Only an over-Max value errors live.
func TestNumberInput_PrefixBelowMinNoLiveError(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.SetRange(100, 900) // font-weight-like range

	for _, s := range []string{"6", "60", "600"} {
		n.input.SetText(s)
		if n.Error() {
			t.Errorf("typing %q (prefix toward 600) flagged an error; should not", s)
		}
	}
	n.input.SetText("950")
	if !n.Error() {
		t.Error("typing 950 (> Max 900) should error live")
	}
}

// TestNumberInput_BlurClampsAndClears confirms that committing a below-Min
// entry snaps to Min and clears any transient error.
func TestNumberInput_BlurClampsAndClears(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.SetRange(100, 900)

	n.input.SetText("60") // below Min; clamps to 100 internally
	n.input.OnFocus(&core.FocusEvent{Gained: false})

	if n.Error() {
		t.Error("blur should clear the transient typing error")
	}
	if n.Value() != 100 {
		t.Errorf("blur should clamp value to Min 100, got %v", n.Value())
	}
}

// TestNumberInput_FocusSelectsAllSoEditReplaces is the regression for "pasting
// 600 into the weight field errors": focusing a number field selects its value
// so typing (or pasting) replaces it rather than concatenating into it (400 +
// 600 → 400600, which exceeds Max and would error).
func TestNumberInput_FocusSelectsAllSoEditReplaces(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.SetRange(100, 900)
	n.SetValue(400) // existing "400"

	n.input.OnFocus(&core.FocusEvent{Gained: true}) // selects all
	for _, r := range "600" {
		n.input.OnTextInput(r)
	}
	if n.Error() {
		t.Errorf("editing 400→600 over a selected value errored; text=%q", n.input.Text())
	}
	if n.Value() != 600 {
		t.Errorf("value = %v, want 600 (replaced, not 400600)", n.Value())
	}
}
