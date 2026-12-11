package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// Sanity tests that the wrapped TextInput inside NumberInput and
// Autocomplete picks up local undo from typing — i.e. the OnTextInput
// path of the embedded TextInput funnels through the same coalescer
// and Ctrl+Z works while focused on the wrapped input.
//
// Stepper-initiated value changes on NumberInput, autocomplete-pick
// commits, and any other programmatic `input.Text = ...` assignment
// are NOT covered: those bypass replaceSelection by design (they are
// the consumer's commit path, not a keystroke). If user-visible
// undo is wanted for those, the wrapping widget should add its own
// per-value Op (like Slider's opSetSliderValue).

func TestNumberInputTypingHasLocalUndo(t *testing.T) {
	n := NewNumberInput("ni")
	in := n.Input()
	in.SetFocused(true)
	// Default value renders as "0"; clear the local history (the
	// initial render's prior state isn't a user edit) and select-all
	// so typing replaces.
	in.localHistory.Clear()
	in.SelectAll()
	in.OnTextInput('1')
	in.OnTextInput('2')
	in.OnTextInput('3')
	// Selection-replace by '1' is one entry (insertedLen=1, but
	// removedLen>0 so isTypingRun=false), then '2' and '3' coalesce.
	// What we care about: typing produces undo entries that, walked
	// back, restore the prior state.
	if in.Text() != "123" {
		t.Fatalf("typed text: got %q, want %q", in.Text(), "123")
	}
	// Walk all undo entries.
	for in.localHistory.CanUndo() {
		in.localHistory.Undo()
	}
	if in.Text() != "0" {
		t.Errorf("after full Undo: got %q, want %q", in.Text(), "0")
	}
	// Now stack is empty; Ctrl+Z bubbles.
	ev := &core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl}
	in.OnKeyDown(ev)
	if ev.Handled {
		t.Error("Ctrl+Z with empty stack must bubble")
	}
}

func TestComboAutocompleteTypingHasLocalUndo(t *testing.T) {
	ac := NewComboBox("ac", []string{"alpha", "beta"})
	ac.SetComboVariant(ComboAutocomplete)
	in := ac.Trigger()
	in.SetFocused(true)
	in.OnTextInput('a')
	in.OnTextInput('b')
	if in.Text() != "ab" {
		t.Fatalf("typed: got %q, want %q", in.Text(), "ab")
	}
	in.localHistory.Undo()
	if in.Text() != "" {
		t.Errorf("after Undo: got %q, want empty", in.Text())
	}
}
