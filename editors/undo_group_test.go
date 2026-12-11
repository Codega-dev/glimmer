package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// paste drives the editor's real Ctrl+V handler with text in a stub
// clipboard, so the begin/endUndoGroup transaction around paste runs
// exactly as it does in the app.
func paste(e *Editor, text string) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	_ = clipboard.SetClipboard(text)
	e.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
}

// TestUndoGroup_PasteIsOneEntry asserts the core fix: a multi-line paste —
// which internally fires many ops (a split + insert per line) — lands as
// exactly ONE undo entry, and one Undo reverts the whole thing.
func TestUndoGroup_PasteIsOneEntry(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	// Clipboard text uses single newlines; each becomes a block split, so
	// the three lines serialize back as blank-line-separated paragraphs.
	paste(e, "alpha\nbeta\ngamma")
	if got := e.Source(); got != "alpha\n\nbeta\n\ngamma" {
		t.Fatalf("after paste Source = %q", got)
	}
	// Many internal ops, but a single undo entry.
	if !e.History.CanUndo(e.Author) {
		t.Fatal("expected an undo entry after paste")
	}
	if n := len(e.History.undos[e.Author]); n != 1 {
		t.Fatalf("paste should be ONE undo entry, got %d", n)
	}

	e.Undo()
	if got := e.Source(); got != "" {
		t.Fatalf("one Undo should revert the whole paste; Source = %q", got)
	}
	if e.History.CanUndo(e.Author) {
		t.Errorf("undo stack should be empty after reverting the single paste entry")
	}

	e.Redo()
	if got := e.Source(); got != "alpha\n\nbeta\n\ngamma" {
		t.Fatalf("one Redo should replay the whole paste; Source = %q", got)
	}
}

// TestUndoGroup_TwoPastesTwoEntries guards against the opposite failure —
// grouping must not swallow distinct gestures into one. Two separate
// pastes are two independent undo steps.
func TestUndoGroup_TwoPastesTwoEntries(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	paste(e, "first\nsecond")
	paste(e, "third\nfourth")
	if n := len(e.History.undos[e.Author]); n != 2 {
		t.Fatalf("two pastes should be two undo entries, got %d", n)
	}

	e.Undo() // reverts only the second paste
	if got := e.Source(); got != "first\n\nsecond" {
		t.Fatalf("first Undo should revert only the 2nd paste; Source = %q", got)
	}
	e.Undo() // reverts the first paste
	if got := e.Source(); got != "" {
		t.Fatalf("second Undo should revert the 1st paste; Source = %q", got)
	}
}

// TestUndoGroup_TypingStaysGranular confirms the grouping change didn't
// turn ordinary typing into one giant undo entry: a word and a
// whitespace-separated second word are separate undo steps (the existing
// typing-run coalescing + whitespace break still governs non-grouped
// edits).
func TestUndoGroup_TypingStaysGranular(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	for _, r := range "ab cd" {
		e.OnTextInput(r)
	}
	if got := e.Source(); got != "ab cd" {
		t.Fatalf("typed Source = %q", got)
	}
	// One Undo peels the second run ("cd"), not the whole line.
	e.Undo()
	if got := e.Source(); got != "ab " {
		t.Fatalf("one Undo should peel only the last run; Source = %q, want %q", got, "ab ")
	}
}
