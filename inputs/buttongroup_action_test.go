package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestButtonGroup_ActionFiresCallbackInsteadOfSelecting(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonTab)
	bg.AddButton("a", "A") // rail 0, destination
	bg.AddSpacer()         // rail 1
	clicks := 0
	bg.AddActionButton("s", "Settings", func() { clicks++ }) // rail 2, action
	bg.Select(0)

	if !bg.IsAction(2) {
		t.Fatalf("IsAction(2) should be true")
	}
	if bg.IsDestination(2) {
		t.Errorf("IsDestination(2) should be false for an action button")
	}

	// Simulate the click — TriggerClick publishes to the Clicked subscriber
	// that AddActionButton wired to onClick.
	bg.Button(2).TriggerClick()
	if clicks != 1 {
		t.Errorf("action onClick should have fired once, got %d", clicks)
	}
	if bg.Active() != 0 {
		t.Errorf("Active should remain 0 after clicking an action; got %d", bg.Active())
	}
	if bg.Button(2).Checked() {
		t.Errorf("action button should never be checked")
	}
}

func TestButtonGroup_ActionExcludedFromStackIndex(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonTab)
	bg.AddButton("a", "A")                         // rail 0 → stack 0
	bg.AddActionButton("s", "Settings", func() {}) // rail 1 → no stack
	bg.AddButton("b", "B")                         // rail 2 → stack 1

	if got := bg.DestinationCount(); got != 2 {
		t.Errorf("DestinationCount: got %d, want 2", got)
	}
	if got := bg.StackIndex(0); got != 0 {
		t.Errorf("StackIndex(0): got %d, want 0", got)
	}
	if got := bg.StackIndex(1); got != -1 {
		t.Errorf("StackIndex(action): got %d, want -1", got)
	}
	if got := bg.StackIndex(2); got != 1 {
		t.Errorf("StackIndex(2): got %d, want 1", got)
	}
	if got := bg.RailIndex(1); got != 2 {
		t.Errorf("RailIndex(1) should skip the action and return 2, got %d", got)
	}
}

func TestButtonGroup_SelectIgnoresActionIndex(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonTab)
	bg.AddButton("a", "A")
	bg.AddActionButton("s", "Settings", func() {})
	bg.Select(0)

	bg.Select(1) // index of the action button
	if bg.Active() != 0 {
		t.Errorf("Select(actionIdx) should be a no-op; Active = %d, want 0", bg.Active())
	}
}
