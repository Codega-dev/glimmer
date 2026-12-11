package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/testutil"
)

// typeRune feeds a rune through OnTextInput as if the user typed it.
func typeRune(t *TextInput, r rune) {
	t.OnTextInput(r)
}

// pressKey fires an OnKeyDown event with the given key + modifiers.
func pressKey(t *TextInput, key core.Key, mods core.Modifiers) *core.KeyEvent {
	ev := &core.KeyEvent{Key: key, Modifiers: mods}
	t.OnKeyDown(ev)
	return ev
}

func TestTextInputBubblesUndoWhenEmpty(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	testutil.AssertUndoBubblesWhenEmpty(t, w)
}

func TestTextInputCoalescesTypingRun(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	// Frame counter is at 0; with the default UndoCoalesceWindow=30,
	// no Update calls in between means lastEditTick stays 0 and we
	// stay within the window for every keystroke.
	typeRune(w, 'a')
	typeRune(w, 'b')
	typeRune(w, 'c')
	if w.Text() != "abc" {
		t.Fatalf("text after typing: got %q, want %q", w.Text(), "abc")
	}
	// Single Undo should restore empty (one coalesced run, not three).
	if !w.localHistory.Undo() {
		t.Fatal("Undo returned false")
	}
	if w.Text() != "" {
		t.Errorf("after coalesced Undo: got %q, want empty", w.Text())
	}
	if w.localHistory.CanUndo() {
		t.Error("expected single coalesced entry; stack should now be empty")
	}
}

func TestTextInputCaretJumpBreaksCoalescing(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	typeRune(w, 'b')
	// Caret jump: arrow-left.
	pressKey(w, core.KeyArrowLeft, 0)
	typeRune(w, 'X')
	if w.Text() != "aXb" {
		t.Fatalf("setup: got %q, want %q", w.Text(), "aXb")
	}
	// First Undo undoes the 'X' (post-jump entry).
	w.localHistory.Undo()
	if w.Text() != "ab" {
		t.Errorf("Undo 1: got %q, want %q", w.Text(), "ab")
	}
	// Second Undo undoes the "ab" run.
	w.localHistory.Undo()
	if w.Text() != "" {
		t.Errorf("Undo 2: got %q, want empty", w.Text())
	}
}

func TestTextInputBackspaceIsItsOwnEntry(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	typeRune(w, 'b')
	pressKey(w, core.KeyBackspace, 0)
	if w.Text() != "a" {
		t.Fatalf("setup: got %q, want %q", w.Text(), "a")
	}
	// Backspace removes one char and isn't a typing-run insert, so it
	// pushes a fresh entry. First Undo restores "ab".
	w.localHistory.Undo()
	if w.Text() != "ab" {
		t.Errorf("Undo 1: got %q, want %q", w.Text(), "ab")
	}
	// Second Undo undoes the typing run "ab".
	w.localHistory.Undo()
	if w.Text() != "" {
		t.Errorf("Undo 2: got %q, want empty", w.Text())
	}
}

func TestTextInputRedoReplaysCoalescedRun(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	typeRune(w, 'b')
	typeRune(w, 'c')
	w.localHistory.Undo()
	if w.Text() != "" {
		t.Fatal("setup: undo should empty text")
	}
	w.localHistory.Redo()
	if w.Text() != "abc" {
		t.Errorf("after Redo: got %q, want %q", w.Text(), "abc")
	}
}

func TestTextInputCtrlZRoutedToLocalHistory(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	ev := pressKey(w, core.KeyZ, core.ModCtrl)
	if !ev.Handled {
		t.Error("Ctrl+Z with non-empty stack should be Handled")
	}
	if w.Text() != "" {
		t.Errorf("after Ctrl+Z: got %q, want empty", w.Text())
	}
	// Now stack is empty; Ctrl+Z should NOT be Handled (bubble to page).
	ev = pressKey(w, core.KeyZ, core.ModCtrl)
	if ev.Handled {
		t.Error("Ctrl+Z with empty stack must bubble (Handled=false)")
	}
}

func TestTextInputCtrlYRedoes(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	pressKey(w, core.KeyZ, core.ModCtrl)
	if w.Text() != "" {
		t.Fatal("setup")
	}
	ev := pressKey(w, core.KeyY, core.ModCtrl)
	if !ev.Handled {
		t.Error("Ctrl+Y with non-empty redo should be Handled")
	}
	if w.Text() != "a" {
		t.Errorf("after Ctrl+Y: got %q, want %q", w.Text(), "a")
	}
}

func TestTextInputFocusLossBreaksCoalescing(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	typeRune(w, 'b')
	// Lose focus, regain, type again.
	w.OnFocus(&core.FocusEvent{Gained: false})
	w.OnFocus(&core.FocusEvent{Gained: true})
	typeRune(w, 'c')
	// Two undo entries: "ab" run, then "c" run separately.
	w.localHistory.Undo()
	if w.Text() != "ab" {
		t.Errorf("Undo 1: got %q, want %q", w.Text(), "ab")
	}
	w.localHistory.Undo()
	if w.Text() != "" {
		t.Errorf("Undo 2: got %q, want empty", w.Text())
	}
}

func TestTextInputCtrlShiftZRedoes(t *testing.T) {
	w := NewTextInput("ti")
	w.SetFocused(true)
	typeRune(w, 'a')
	pressKey(w, core.KeyZ, core.ModCtrl)
	if w.Text() != "" {
		t.Fatal("setup")
	}
	ev := pressKey(w, core.KeyZ, core.ModCtrl|core.ModShift)
	if !ev.Handled {
		t.Error("Ctrl+Shift+Z with non-empty redo should be Handled")
	}
	if w.Text() != "a" {
		t.Errorf("after Ctrl+Shift+Z: got %q, want %q", w.Text(), "a")
	}
}

func TestTextInputSelectionReplaceRoundTrip(t *testing.T) {
	w := NewTextInput("ti")
	w.SetText("hello")
	w.SetFocused(true)
	w.SetSelection(0, 5) // select all
	typeRune(w, 'X')
	if w.Text() != "X" {
		t.Fatalf("setup: got %q, want %q", w.Text(), "X")
	}
	w.localHistory.Undo()
	if w.Text() != "hello" {
		t.Errorf("after Undo: got %q, want %q", w.Text(), "hello")
	}
}
