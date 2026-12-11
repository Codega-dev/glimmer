package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestTextInput_SetSelection_TypeReplaces locks in the contract behind the
// FileExplorer rename dialog: SetSelection lets a caller pre-select a
// substring (here, the filename stem), and the next keystroke replaces
// the selected range so the user can type a new value over it.
func TestTextInput_SetSelection_TypeReplaces(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("report.pdf")
	ti.SetFocused(true) // OnTextInput / replaceSelection don't gate on focus, but this matches realistic state
	// Pre-select "report" — i.e. the stem before ".pdf".
	ti.SetSelection(0, len("report"))

	a, b := ti.SelectionRange()
	if a != 0 || b != 6 {
		t.Fatalf("selection range: got [%d,%d), want [0,6)", a, b)
	}
	if got := ti.SelectedText(); got != "report" {
		t.Fatalf("SelectedText: got %q, want %q", got, "report")
	}

	// Type a single character — should replace the selection, not insert.
	ti.OnTextInput('x')
	if ti.Text() != "x.pdf" {
		t.Fatalf("after typing 'x' over selection: got %q, want %q", ti.Text(), "x.pdf")
	}

	// Now type 'y' with no selection — should insert at the caret (after 'x').
	ti.OnTextInput('y')
	if ti.Text() != "xy.pdf" {
		t.Fatalf("after typing 'y' with no selection: got %q, want %q", ti.Text(), "xy.pdf")
	}
}

// TestTextInput_SetSelection_ClampsOutOfRange checks that SetSelection
// stays inside the text rather than panicking, so callers don't have to
// know the rune length up front.
func TestTextInput_SetSelection_ClampsOutOfRange(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("abc")
	ti.SetSelection(-5, 999)
	a, b := ti.SelectionRange()
	if a != 0 || b != 3 {
		t.Fatalf("clamped range: got [%d,%d), want [0,3)", a, b)
	}
}

// TestTextInput_OnSubmit fires on Enter so a parent dialog can commit
// without having to override OnKeyDown on the input.
func TestTextInput_OnSubmit(t *testing.T) {
	ti := NewTextInput("ti")
	calls := 0
	ti.SubscribeSubmitted(func() { calls++ })
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if calls != 1 {
		t.Fatalf("OnSubmit calls: got %d, want 1", calls)
	}
	// A character key shouldn't fire it.
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
	if calls != 1 {
		t.Fatalf("OnSubmit fired on non-Enter; calls=%d", calls)
	}
}
