package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Ensure render is used (it's referenced in Pos fields below).
var _ = render.Point{}

// layout gives a label a fixed set of bounds so textLayout() and
// caretFromAbsX() have meaningful geometry to work with.
func layoutLabel(l *Label, w, h int) {
	l.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
}

// TestLabel_SetSelectable_WiresFocusableAndHandlers verifies that
// a fresh label arrives selectable (text on screen is copyable), with
// Focusable set and the four handler slots installed — and outside the
// Tab order — and that SetSelectable(false) reverses all of it.
func TestLabel_SetSelectable_WiresFocusableAndHandlers(t *testing.T) {
	l := NewLabel("l", "hello")
	if !l.Selectable {
		t.Fatal("Selectable false on fresh label")
	}
	if !l.Focusable {
		t.Fatal("Focusable false on fresh label")
	}
	if !l.SkipTabStop {
		t.Fatal("SkipTabStop false on fresh label: every caption would become a tab stop")
	}

	if l.OnMouseDown == nil {
		t.Error("OnMouseDown nil on fresh selectable label")
	}
	if l.OnMouseMove == nil {
		t.Error("OnMouseMove nil on fresh selectable label")
	}
	if l.OnMouseUp == nil {
		t.Error("OnMouseUp nil on fresh selectable label")
	}
	if l.OnKeyDown == nil {
		t.Error("OnKeyDown nil on fresh selectable label")
	}
	if l.OnFocus == nil {
		t.Error("OnFocus nil on fresh selectable label")
	}

	l.SetSelectable(false)
	if l.Focusable {
		t.Error("Focusable still true after SetSelectable(false)")
	}
	if l.OnMouseDown != nil {
		t.Error("OnMouseDown still wired after SetSelectable(false)")
	}
	if l.OnKeyDown != nil {
		t.Error("OnKeyDown still wired after SetSelectable(false)")
	}
}

// TestLabel_SetSelectable_KeepsFocusableWhenEditableAlsoTrue verifies that
// disabling Selectable does not clear Focusable when Editable is also true.
func TestLabel_SetSelectable_KeepsFocusableWhenEditableAlsoTrue(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetEditable(true)
	l.SetSelectable(true)

	l.SetSelectable(false)
	if !l.Focusable {
		t.Error("Focusable cleared after SetSelectable(false) even though Editable is true")
	}
}

// TestLabel_SetEditable_KeepsFocusableWhenSelectableAlsoTrue is the mirror
// of the previous test: disabling Editable should not clear Focusable while
// Selectable is still active.
func TestLabel_SetEditable_KeepsFocusableWhenSelectableAlsoTrue(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetSelectable(true)
	l.SetEditable(true)

	l.SetEditable(false)
	if !l.Focusable {
		t.Error("Focusable cleared after SetEditable(false) even though Selectable is true")
	}
}

// TestLabel_SetSelectable_Idempotent verifies calling SetSelectable(true)
// twice doesn't double-wire or panic, and false twice is equally safe.
func TestLabel_SetSelectable_Idempotent(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetSelectable(true)
	l.SetSelectable(true) // should be a no-op
	l.SetSelectable(false)
	l.SetSelectable(false) // should be a no-op
}

// TestLabel_MouseDrag_UpdatesSelection simulates a mouse-down at rune 0
// then a move to a later position. After the drag the selection range
// should cover the spanned runes.
func TestLabel_MouseDrag_UpdatesSelection(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	// Simulate mouse-down at the start of the text.
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 0, Y: 0}})
	if l.selAnchor != 0 {
		t.Fatalf("selAnchor after down = %d, want 0", l.selAnchor)
	}

	// Simulate dragging right — an X larger than the first glyph boundary.
	// We don't hardcode pixel offsets; just verify the range grew.
	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: 200, Y: 0},
		Buttons: core.MouseButtonMask(1), // left button held
	})
	a, b := l.selectionRange()
	if b <= a {
		t.Errorf("selection range after drag = [%d,%d), want b > a", a, b)
	}

	// Mouse-up ends the drag.
	l.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft})
	if l.selDragging {
		t.Error("selDragging still true after OnMouseUp")
	}
}

// TestLabel_MouseMove_IgnoredWithoutDrag verifies that a mouse-move without
// a preceding mouse-down does not alter the selection.
func TestLabel_MouseMove_IgnoredWithoutDrag(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: 100, Y: 0},
		Buttons: core.MouseButtonMask(1),
	})
	if l.selAnchor != 0 || l.selHead != 0 {
		t.Error("selection changed from mouse-move without prior mouse-down")
	}
}

// TestLabel_CtrlA_SelectsAll verifies that Ctrl+A sets the full rune range.
func TestLabel_CtrlA_SelectsAll(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	l.OnKeyDown(&core.KeyEvent{
		Key:       core.KeyA,
		Modifiers: core.ModCtrl,
	})
	a, b := l.selectionRange()
	if a != 0 {
		t.Errorf("after Ctrl+A: selAnchor = %d, want 0", a)
	}
	want := len([]rune("Hello"))
	if b != want {
		t.Errorf("after Ctrl+A: selHead = %d, want %d", b, want)
	}
}

// TestLabel_CtrlC_CopiesSelectedText exercises the full copy path:
// select all via Ctrl+A, then copy via Ctrl+C, then read from the stub
// clipboard.
func TestLabel_CtrlC_CopiesSelectedText(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})

	got, err := stub.Get()
	if err != nil {
		t.Fatalf("clipboard.Get error: %v", err)
	}
	if got != "Hello" {
		t.Errorf("clipboard = %q, want %q", got, "Hello")
	}
}

// TestLabel_CtrlC_NoopWhenNothingSelected verifies Ctrl+C is a no-op when
// the selection is empty (anchor == head), leaving the clipboard unchanged.
func TestLabel_CtrlC_NoopWhenNothingSelected(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	_ = stub.Set("prior content")
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	// Don't select anything; just Ctrl+C.
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})

	got, _ := stub.Get()
	if got != "prior content" {
		t.Errorf("clipboard changed when nothing was selected: got %q", got)
	}
}

// TestLabel_FocusLoss_ClearsSelection verifies that OnFocus(Gained=false)
// collapses the selection range to zero.
func TestLabel_FocusLoss_ClearsSelection(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)

	// Build a selection via Ctrl+A.
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	if a, b := l.selectionRange(); a == b {
		t.Fatal("Ctrl+A did not create a selection; can't test focus-loss clear")
	}

	l.OnFocus(&core.FocusEvent{Gained: false})
	a, b := l.selectionRange()
	if a != 0 || b != 0 {
		t.Errorf("selection not cleared on blur: [%d,%d)", a, b)
	}
}

// TestLabel_SelectedText_ReturnsSubstring verifies that SelectedText extracts
// the correct substring for a partial selection.
func TestLabel_SelectedText_ReturnsSubstring(t *testing.T) {
	l := NewLabel("l", "Hello, World!")
	l.SetSelectable(true)
	layoutLabel(l, 400, 24)

	// Manually set the anchor/head to cover "World".
	// "Hello, " is 7 runes, "World" is 5 runes → [7, 12).
	l.selAnchor = 7
	l.selHead = 12

	got := l.SelectedText()
	if got != "World" {
		t.Errorf("SelectedText = %q, want %q", got, "World")
	}
}

// TestLabel_SelectedText_EmptyWhenNoSelection verifies that SelectedText
// returns "" when anchor == head.
func TestLabel_SelectedText_EmptyWhenNoSelection(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	if got := l.SelectedText(); got != "" {
		t.Errorf("SelectedText = %q on fresh label, want empty", got)
	}
}

// TestLabel_ClearSelection_CollapsesRange verifies ClearSelection resets
// both anchor and head to zero.
func TestLabel_ClearSelection_CollapsesRange(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.SetSelectable(true)
	layoutLabel(l, 200, 24)
	l.selAnchor = 1
	l.selHead = 4

	l.ClearSelection()
	a, b := l.selectionRange()
	if a != 0 || b != 0 {
		t.Errorf("after ClearSelection: range = [%d,%d), want [0,0)", a, b)
	}
}

// TestLabel_SelectableEditableCoexist verifies that a label can have both
// features enabled simultaneously: Selectable before edit, edit takes over,
// then Selectable resumes after commit.
func TestLabel_SelectableEditableCoexist(t *testing.T) {
	l := NewLabel("l", "abc")
	l.SetSelectable(true)
	l.SetEditable(true)

	if !l.Focusable {
		t.Fatal("Focusable should be true with both Selectable and Editable")
	}

	// Selection should work before edit.
	layoutLabel(l, 200, 24)
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	if _, b := l.selectionRange(); b == 0 {
		t.Error("Ctrl+A did not select when both Selectable and Editable are true")
	}

	// Enter edit — selection OnKeyDown is overwritten by BeginEdit.
	l.BeginEdit()
	if !l.editing {
		t.Fatal("not editing after BeginEdit")
	}

	// Commit — exitEdit should restore selection handlers.
	l.CommitEdit()
	if l.editing {
		t.Fatal("still editing after CommitEdit")
	}
	if l.OnKeyDown == nil {
		t.Error("OnKeyDown nil after CommitEdit on Selectable+Editable label")
	}

	// Ctrl+A should work again after edit ends.
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	if _, b := l.selectionRange(); b == 0 {
		t.Error("Ctrl+A did not work after CommitEdit restored selection handlers")
	}
}
