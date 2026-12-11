package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestSelectableList_OptionEditCommit covers the happy path: begin editing an
// option, type a replacement (select-all is armed on begin), commit, and the
// option label reflects the new text.
func TestSelectableList_OptionEditCommit(t *testing.T) {
	rb := NewRadioButton("r", []string{"A", "B", "C"})
	rb.BeginEditOption(1)
	if !rb.IsEditing() {
		t.Fatal("BeginEditOption did not enter edit mode")
	}
	if rb.EditingIndex() != 1 {
		t.Fatalf("EditingIndex = %d, want 1", rb.EditingIndex())
	}
	for _, r := range "Beta" {
		rb.OnTextInput(r)
	}
	rb.CommitEdit()
	if rb.IsEditing() {
		t.Error("CommitEdit should leave edit mode")
	}
	if rb.Options[1] != "Beta" {
		t.Errorf("Options[1] = %q, want %q", rb.Options[1], "Beta")
	}
	if rb.Options[0] != "A" || rb.Options[2] != "C" {
		t.Errorf("neighbouring options changed: %v", rb.Options)
	}
}

// TestSelectableList_OptionEditCancel verifies Escape/cancel discards the edit.
func TestSelectableList_OptionEditCancel(t *testing.T) {
	rb := NewRadioButton("r", []string{"A", "B"})
	rb.BeginEditOption(0)
	for _, r := range "zz" {
		rb.OnTextInput(r)
	}
	rb.CancelEdit()
	if rb.IsEditing() {
		t.Error("CancelEdit should leave edit mode")
	}
	if rb.Options[0] != "A" {
		t.Errorf("Options[0] = %q after cancel, want %q", rb.Options[0], "A")
	}
}

// TestSelectableList_OptionEditPublishes verifies the OptionsEdited signal fires
// once on commit and not at all on cancel — the contract the canvas relies on
// to persist edits back to the document.
func TestSelectableList_OptionEditPublishes(t *testing.T) {
	rb := NewRadioButton("r", []string{"A"})
	fired := 0
	rb.SubscribeOptionsEdited(func() { fired++ })

	rb.BeginEditOption(0)
	rb.OnTextInput('X')
	rb.CommitEdit()
	if fired != 1 {
		t.Fatalf("OptionsEdited fired %d times after commit, want 1", fired)
	}

	rb.BeginEditOption(0)
	rb.CancelEdit()
	if fired != 1 {
		t.Errorf("cancel must not publish; fired = %d, want 1", fired)
	}
}

// TestSelectableList_OptionEditCaretEditing exercises mid-buffer insertion after
// the select-all is dismissed with an arrow key, so the editor isn't only
// correct for whole-buffer replacement.
func TestSelectableList_OptionEditCaretEditing(t *testing.T) {
	rb := NewRadioButton("r", []string{"Cat"})
	rb.BeginEditOption(0)
	// ArrowRight collapses select-all and parks the caret at the end ("Cat|").
	rb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	rb.OnTextInput('s') // "Cats"
	rb.CommitEdit()
	if rb.Options[0] != "Cats" {
		t.Errorf("Options[0] = %q, want %q", rb.Options[0], "Cats")
	}
}
