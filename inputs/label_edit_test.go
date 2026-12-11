package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// TestLabel_EditBuffer_TypeAppendsAfterCursorCollapse covers the happy
// path with the select-all state collapsed: BeginEdit selects the whole
// buffer, End collapses the selection to the end, OnTextInput appends.
// (The select-all behavior on its own — typing replaces — is covered by
// TestLabel_EditBuffer_SelectAllReplacesOnType.)
func TestLabel_EditBuffer_TypeAppendsAfterCursorCollapse(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetEditable(true)

	var committed string
	gotCount := 0
	l.SubscribeEdited(func(s string) { committed = s; gotCount++ })

	l.BeginEdit()
	if !l.IsEditing() {
		t.Fatalf("IsEditing false after BeginEdit")
	}
	// End collapses the BeginEdit select-all to the end of the buffer.
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	l.OnTextInput('1')
	l.OnTextInput('2')
	if got := string(l.editBuf); got != "abc12" {
		t.Errorf("after typing '12': editBuf = %q, want %q", got, "abc12")
	}
	if l.editCursor != 5 {
		t.Errorf("editCursor = %d, want 5 after typing 2 chars", l.editCursor)
	}

	l.CommitEdit()
	if l.IsEditing() {
		t.Errorf("IsEditing true after CommitEdit")
	}
	if l.Text != "abc12" {
		t.Errorf("Text = %q after commit, want %q", l.Text, "abc12")
	}
	if gotCount != 1 || committed != "abc12" {
		t.Errorf("Edited published %d times with %q, want 1 with %q", gotCount, committed, "abc12")
	}
}

// TestLabel_EditBuffer_SelectAllReplacesOnType covers the "double-click
// to rename, type to replace" pattern: BeginEdit puts the buffer in
// select-all; the first printable keystroke clears the buffer and
// becomes the new first character.
func TestLabel_EditBuffer_SelectAllReplacesOnType(t *testing.T) {
	l := NewLabel("l", "OldName")
	l.SetEditable(true)
	l.BeginEdit()
	if !l.selectAll {
		t.Fatalf("selectAll false after BeginEdit; want true (the rename-replace pattern)")
	}
	l.OnTextInput('X')
	if got := string(l.editBuf); got != "X" {
		t.Errorf("after first type in select-all: buf = %q, want %q (whole buffer replaced)", got, "X")
	}
	if l.selectAll {
		t.Errorf("selectAll still true after first type, want false")
	}
	l.OnTextInput('Y')
	if got := string(l.editBuf); got != "XY" {
		t.Errorf("after second type: buf = %q, want %q (append, no longer select-all)", got, "XY")
	}
}

// TestLabel_EditBuffer_SelectAllBackspaceClears covers Backspace while
// the buffer is "all selected" — the convention is to delete the whole
// selection, leaving an empty buffer ready for typing.
func TestLabel_EditBuffer_SelectAllBackspaceClears(t *testing.T) {
	l := NewLabel("l", "OldName")
	l.SetEditable(true)
	l.BeginEdit()
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if got := string(l.editBuf); got != "" {
		t.Errorf("after Backspace in select-all: buf = %q, want empty", got)
	}
	if l.selectAll {
		t.Errorf("selectAll still true after Backspace, want false")
	}
}

// TestLabel_EditBuffer_PasteInsertsAtCaret covers Ctrl+V: with the
// BeginEdit select-all collapsed to the end, the clipboard text is
// inserted at the caret and line breaks/tabs are stripped (single-line).
func TestLabel_EditBuffer_PasteInsertsAtCaret(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)
	_ = clipboard.SetClipboard("X\tY\nZ")

	l := NewLabel("l", "abc")
	l.SetEditable(true)
	l.BeginEdit()
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd}) // collapse select-all to end
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})

	if got := string(l.editBuf); got != "abcXYZ" {
		t.Errorf("after paste: buf = %q, want %q (tabs/newlines stripped)", got, "abcXYZ")
	}
	if l.editCursor != 6 {
		t.Errorf("after paste: cursor = %d, want 6", l.editCursor)
	}
}

// TestLabel_EditBuffer_PasteReplacesSelectAll covers the rename pattern:
// double-click selects all, Ctrl+V replaces the whole buffer.
func TestLabel_EditBuffer_PasteReplacesSelectAll(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)
	_ = clipboard.SetClipboard("pasted")

	l := NewLabel("l", "OldName")
	l.SetEditable(true)
	l.BeginEdit() // select-all
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})

	if got := string(l.editBuf); got != "pasted" {
		t.Errorf("after paste in select-all: buf = %q, want %q (whole buffer replaced)", got, "pasted")
	}
	if l.selectAll {
		t.Errorf("selectAll still true after paste, want false")
	}
}

// TestLabel_EditBuffer_CutCopiesAndClearsSelectAll covers Ctrl+X in
// select-all: the buffer is written to the clipboard and emptied.
func TestLabel_EditBuffer_CutCopiesAndClearsSelectAll(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)

	l := NewLabel("l", "cutme")
	l.SetEditable(true)
	l.BeginEdit() // select-all
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyX, Modifiers: core.ModCtrl})

	if got := string(l.editBuf); got != "" {
		t.Errorf("after cut: buf = %q, want empty", got)
	}
	if s, _ := clipboard.GetClipboard(); s != "cutme" {
		t.Errorf("clipboard = %q after cut, want %q", s, "cutme")
	}
}

// TestLabel_EditBuffer_CancelReverts confirms CancelEdit drops the
// working buffer without touching Text or firing Edited — the path
// taken on Escape and on SetEditable(false) while editing.
func TestLabel_EditBuffer_CancelReverts(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetEditable(true)

	gotCount := 0
	l.SubscribeEdited(func(string) { gotCount++ })

	l.BeginEdit()
	l.OnTextInput('X')
	l.CancelEdit()

	if l.IsEditing() {
		t.Errorf("IsEditing true after CancelEdit")
	}
	if l.Text != "abc" {
		t.Errorf("Text = %q after cancel, want %q (unchanged)", l.Text, "abc")
	}
	if gotCount != 0 {
		t.Errorf("Edited published %d times after CancelEdit, want 0", gotCount)
	}
}

// TestLabel_EditBuffer_KeyboardOps covers the per-key handlers (with
// the BeginEdit select-all already collapsed via End): Backspace deletes
// left of caret, Delete deletes right, Home/End move the caret to the
// bounds, arrows step one rune. Enter commits and Escape cancels
// (covered by adjacent tests).
func TestLabel_EditBuffer_KeyboardOps(t *testing.T) {
	l := NewLabel("l", "abcd")
	l.SetEditable(true)
	l.BeginEdit()
	// Collapse the BeginEdit select-all to end of buffer so per-key
	// handlers exercise their normal cursor-relative behaviour.
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if got := string(l.editBuf); got != "abc" {
		t.Errorf("after Backspace: buf = %q, want %q", got, "abc")
	}

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if l.editCursor != 0 {
		t.Errorf("after Home: cursor = %d, want 0", l.editCursor)
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if got := string(l.editBuf); got != "bc" {
		t.Errorf("after Delete from start: buf = %q, want %q", got, "bc")
	}

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if l.editCursor != 1 {
		t.Errorf("after ArrowRight: cursor = %d, want 1", l.editCursor)
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if l.editCursor != 2 {
		t.Errorf("after End: cursor = %d, want len(buf)=2", l.editCursor)
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
	if l.editCursor != 1 {
		t.Errorf("after ArrowLeft: cursor = %d, want 1", l.editCursor)
	}
}

// TestLabel_EditBuffer_BlurCommits proves the focus-loss path commits,
// matching the "click away to save" pattern users expect. With the
// BeginEdit select-all collapsed first (End key), the typed '!' is
// appended to "abc" rather than replacing it.
func TestLabel_EditBuffer_BlurCommits(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetEditable(true)

	got := ""
	l.SubscribeEdited(func(s string) { got = s })

	l.BeginEdit()
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	l.OnTextInput('!')
	l.OnFocus(&core.FocusEvent{Gained: false})

	if l.IsEditing() {
		t.Errorf("IsEditing true after blur, want false")
	}
	if l.Text != "abc!" {
		t.Errorf("Text after blur commit = %q, want %q", l.Text, "abc!")
	}
	if got != "abc!" {
		t.Errorf("Edited published %q on blur, want %q", got, "abc!")
	}
}

// TestLabel_EditBuffer_BeginEdit_NoOpWhenNotEditable confirms BeginEdit
// is gated by Editable — a direct call on a non-editable label is a
// silent no-op, so a stray call can't push the label into edit mode.
func TestLabel_EditBuffer_BeginEdit_NoOpWhenNotEditable(t *testing.T) {
	l := NewLabel("l", "abc")
	// Editable left false.
	l.BeginEdit()
	if l.IsEditing() {
		t.Errorf("IsEditing true after BeginEdit on non-editable label")
	}
}

// TestLabel_SetEditable_FalseCancelsInProgressEdit confirms switching
// Editable off while editing exits the mode without committing — keeps
// designer-mode toggling safe.
func TestLabel_SetEditable_FalseCancelsInProgressEdit(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetEditable(true)
	l.BeginEdit()
	l.OnTextInput('X')

	committed := false
	l.SubscribeEdited(func(string) { committed = true })

	l.SetEditable(false)
	if l.IsEditing() {
		t.Errorf("IsEditing true after SetEditable(false) on in-progress edit")
	}
	if l.Text != "abc" {
		t.Errorf("Text = %q after SetEditable(false), want %q (unchanged)", l.Text, "abc")
	}
	if committed {
		t.Errorf("Edited fired on SetEditable(false), want no commit")
	}
}

// TestLabel_SetEditable_TogglesFocusableAndHandler verifies the
// invariants SetEditable promises: enabling adds the double-click handler
// (focus is already there from selectable-by-default); disabling removes
// the handler but keeps focus while Selectable is alive, and only
// SetSelectable(false) fully defocuses.
func TestLabel_SetEditable_TogglesFocusableAndHandler(t *testing.T) {
	l := NewLabel("l", "abc")
	if !l.Focusable {
		t.Errorf("Focusable false on fresh label, want true (selectable by default)")
	}
	l.SetEditable(true)
	if !l.Focusable {
		t.Errorf("Focusable still false after SetEditable(true)")
	}
	if l.OnDoubleClick == nil {
		t.Errorf("OnDoubleClick still nil after SetEditable(true)")
	}
	l.SetEditable(false)
	if !l.Focusable {
		t.Errorf("Focusable lost after SetEditable(false) while Selectable is still on")
	}
	if l.OnDoubleClick != nil {
		t.Errorf("OnDoubleClick still wired after SetEditable(false)")
	}
	l.SetSelectable(false)
	if l.Focusable {
		t.Errorf("Focusable still true after SetSelectable(false) with Editable off")
	}
}

// TestLabel_EditMultiline_FirstLineOnly_TailPreserved is the regression for
// multi-line cell values garbling the inline editor: a non-wrapping label
// edits only its first line (the line the collapsed display shows), and the
// hidden remainder survives the commit verbatim — including the blur-commit
// of an edit that changed nothing.
func TestLabel_EditMultiline_FirstLineOnly_TailPreserved(t *testing.T) {
	l := NewLabel("l", "first line\nsecond line\nthird line")
	l.SetEditable(true)

	var committed string
	l.SubscribeEdited(func(s string) { committed = s })

	l.BeginEdit()
	if got := string(l.editBuf); got != "first line" {
		t.Fatalf("editBuf = %q, want first line only", got)
	}
	// Select-all replace: typing swaps out the first line, nothing else.
	l.OnTextInput('X')
	l.CommitEdit()
	want := "X\nsecond line\nthird line"
	if l.Text != want {
		t.Errorf("Text = %q after commit, want %q", l.Text, want)
	}
	if committed != want {
		t.Errorf("Edited published %q, want the full joined text %q", committed, want)
	}
}

func TestLabel_EditMultiline_UnchangedCommitRoundTrips(t *testing.T) {
	const text = "head\r\nbody keeps its CRLF\r\ntail\n"
	l := NewLabel("l", text)
	l.SetEditable(true)
	l.BeginEdit()
	// Blur-commit with no keystrokes (the accidental double-click case).
	l.CommitEdit()
	if l.Text != text {
		t.Errorf("unchanged commit mutated Text:\n got %q\nwant %q", l.Text, text)
	}
}

func TestLabel_EditMultiline_WrapKeepsFullBuffer(t *testing.T) {
	l := NewLabel("l", "first\nsecond")
	l.Wrap = true
	l.SetEditable(true)
	l.BeginEdit()
	// The wrapping editor is genuinely multi-line: it takes the whole value.
	if got := string(l.editBuf); got != "first\nsecond" {
		t.Errorf("wrap editBuf = %q, want the full text", got)
	}
	if l.editTail != "" {
		t.Errorf("wrap editTail = %q, want empty", l.editTail)
	}
}
