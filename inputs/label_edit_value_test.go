package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestLabel_EditValue_SeedsBufferKeepsDisplay covers the formatting seam:
// with an edit value set, BeginEdit seeds the buffer from it while the
// display (Text) is untouched — a host shows "Oct 27, 2025" but the edit
// box starts from the raw ISO string.
func TestLabel_EditValue_SeedsBufferKeepsDisplay(t *testing.T) {
	l := NewLabel("l", "Oct 27, 2025")
	l.SetEditable(true)
	l.SetEditValue("2026-10-27T11:18:03.987023-04:00")

	if got := l.EditValue(); got != "2026-10-27T11:18:03.987023-04:00" {
		t.Fatalf("EditValue = %q, want the raw string", got)
	}
	if !l.HasEditValue() {
		t.Fatalf("HasEditValue false after SetEditValue")
	}

	l.BeginEdit()
	if got := string(l.editBuf); got != "2026-10-27T11:18:03.987023-04:00" {
		t.Errorf("editBuf = %q, want the edit value, not the display", got)
	}
	if l.Text != "Oct 27, 2025" {
		t.Errorf("Text = %q after BeginEdit, want the display untouched", l.Text)
	}
	if l.editCursor != len(l.editBuf) {
		t.Errorf("editCursor = %d, want end of buffer %d", l.editCursor, len(l.editBuf))
	}
}

// TestLabel_EditValue_CommitUnchangedPublishesRaw: committing without
// typing publishes the edit value (the raw string), not the display.
func TestLabel_EditValue_CommitUnchangedPublishesRaw(t *testing.T) {
	l := NewLabel("l", "Oct 27, 2025")
	l.SetEditable(true)
	l.SetEditValue("2026-10-27T11:18:03.987023-04:00")

	var committed string
	gotCount := 0
	l.SubscribeEdited(func(s string) { committed = s; gotCount++ })

	l.BeginEdit()
	l.CommitEdit()

	if gotCount != 1 || committed != "2026-10-27T11:18:03.987023-04:00" {
		t.Errorf("Edited published %d times with %q, want 1 with the raw value", gotCount, committed)
	}
}

// TestLabel_EditValue_CancelRestoresDisplay: cancelling drops the buffer
// and leaves both Text and the edit value untouched for the next edit.
func TestLabel_EditValue_CancelRestoresDisplay(t *testing.T) {
	l := NewLabel("l", "Oct 27, 2025")
	l.SetEditable(true)
	l.SetEditValue("2026-10-27T11:18:03.987023-04:00")

	gotCount := 0
	l.SubscribeEdited(func(string) { gotCount++ })

	l.BeginEdit()
	l.OnTextInput('X')
	l.CancelEdit()

	if l.IsEditing() {
		t.Errorf("IsEditing true after CancelEdit")
	}
	if l.Text != "Oct 27, 2025" {
		t.Errorf("Text = %q after cancel, want the display %q", l.Text, "Oct 27, 2025")
	}
	if got := l.EditValue(); got != "2026-10-27T11:18:03.987023-04:00" {
		t.Errorf("EditValue = %q after cancel, want the raw value kept", got)
	}
	if gotCount != 0 {
		t.Errorf("Edited published %d times after CancelEdit, want 0", gotCount)
	}

	// The next edit still seeds from the kept edit value.
	l.BeginEdit()
	if got := string(l.editBuf); got != "2026-10-27T11:18:03.987023-04:00" {
		t.Errorf("second editBuf = %q, want the kept edit value", got)
	}
	l.CancelEdit()
}

// TestLabel_EditValue_UnsetBehavesAsBefore: a label that never sets an
// edit value edits Text exactly like before the seam existed.
func TestLabel_EditValue_UnsetBehavesAsBefore(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetEditable(true)

	if l.HasEditValue() {
		t.Errorf("HasEditValue true on a fresh label")
	}
	if got := l.EditValue(); got != "" {
		t.Errorf("EditValue = %q on a fresh label, want empty", got)
	}

	var committed string
	l.SubscribeEdited(func(s string) { committed = s })
	l.BeginEdit()
	if got := string(l.editBuf); got != "abc" {
		t.Fatalf("editBuf = %q, want Text %q", got, "abc")
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	l.OnTextInput('!')
	l.CommitEdit()
	if l.Text != "abc!" || committed != "abc!" {
		t.Errorf("Text = %q committed = %q, want %q", l.Text, committed, "abc!")
	}
}

// TestLabel_EditValue_MultilineSeedsFirstLine: the editTail split applies
// to the edit value too — a non-wrapping label edits only its first raw
// line and the hidden remainder survives the commit verbatim.
func TestLabel_EditValue_MultilineSeedsFirstLine(t *testing.T) {
	l := NewLabel("l", "shown")
	l.SetEditable(true)
	l.SetEditValue("head\nbody keeps its CRLF\r\ntail\n")

	var committed string
	l.SubscribeEdited(func(s string) { committed = s })

	l.BeginEdit()
	if got := string(l.editBuf); got != "head" {
		t.Fatalf("editBuf = %q, want the first raw line", got)
	}
	// Unchanged commit re-joins the untouched tail.
	l.CommitEdit()
	want := "head\nbody keeps its CRLF\r\ntail\n"
	if l.Text != want {
		t.Errorf("Text = %q after commit, want %q", l.Text, want)
	}
	if committed != want {
		t.Errorf("Edited published %q, want %q", committed, want)
	}
}

// TestLabel_EditValue_ClearRestoresTextEditing: ClearEditValue drops the
// seam so the next edit seeds from Text again.
func TestLabel_EditValue_ClearRestoresTextEditing(t *testing.T) {
	l := NewLabel("l", "shown")
	l.SetEditable(true)
	l.SetEditValue("raw")
	l.ClearEditValue()
	if l.HasEditValue() {
		t.Errorf("HasEditValue true after ClearEditValue")
	}
	l.BeginEdit()
	if got := string(l.editBuf); got != "shown" {
		t.Errorf("editBuf = %q after clear, want Text %q", got, "shown")
	}
	l.CancelEdit()
}
