package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// AssertUndoBubblesWhenEmpty fires Ctrl+Z on w's OnKeyDown handler and
// asserts that the event is left unhandled (bubbles to the parent / page
// command). Use from each undo-capable widget's test file to verify the
// bubble-when-empty contract: a widget that has nothing to undo must NOT
// swallow Ctrl+Z, otherwise the page-level edit.undo command never fires
// for that widget's keyboard owner.
//
// Pre-condition: w.Base().OnKeyDown is set, the widget's local history
// (if any) is empty, and the widget is in a state that would normally
// receive keystrokes (focused / enabled).
func AssertUndoBubblesWhenEmpty(t *testing.T, w core.Widget) {
	t.Helper()
	handler := w.Base().OnKeyDown
	if handler == nil {
		t.Fatalf("widget %s has no OnKeyDown handler", w.ID())
	}
	ev := &core.KeyEvent{
		Key:       core.KeyZ,
		Modifiers: core.ModCtrl,
	}
	handler(ev)
	if ev.Handled {
		t.Errorf("widget %s swallowed Ctrl+Z with empty local history "+
			"(must leave Handled=false so page-level undo fires)", w.ID())
	}
}
