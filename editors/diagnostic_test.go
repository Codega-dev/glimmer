package editors

import (
	"context"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// trailingWhitespaceValidator flags any leaf whose text ends with a space.
// Used as a tiny worked-example validator in tests; the real spell-check
// validator lives in the showcase.
func trailingWhitespaceValidator(ctx context.Context, root Node) []Diagnostic {
	_ = ctx
	var out []Diagnostic
	for _, leaf := range LeavesInOrder(root) {
		runes := []rune(leaf.Text())
		if len(runes) == 0 {
			continue
		}
		if runes[len(runes)-1] != ' ' {
			continue
		}
		// Find the last run of trailing space.
		i := len(runes)
		for i > 0 && runes[i-1] == ' ' {
			i--
		}
		out = append(out, Diagnostic{
			Range: Range{
				Anchor: Position{NodeID: leaf.NodeID(), Offset: i},
				Focus:  Position{NodeID: leaf.NodeID(), Offset: len(runes)},
			},
			Severity: SeverityInfo,
			Message:  "trailing whitespace",
			Source:   "test",
			Fixes: []Fix{{
				Label: "Remove trailing whitespace",
				Apply: func(e *Editor) {
					e.DeleteRange(Range{
						Anchor: Position{NodeID: leaf.NodeID(), Offset: i},
						Focus:  Position{NodeID: leaf.NodeID(), Offset: len(runes)},
					})
				},
			}},
		})
	}
	return out
}

func TestEditor_ValidateNow(t *testing.T) {
	e := NewEditorFromSource("e", "hello \nworld", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	if len(e.Diagnostics) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(e.Diagnostics))
	}
	if e.Diagnostics[0].Severity != SeverityInfo {
		t.Errorf("severity should be Info, got %v", e.Diagnostics[0].Severity)
	}
	if e.Diagnostics[0].Message != "trailing whitespace" {
		t.Errorf("wrong message: %q", e.Diagnostics[0].Message)
	}
}

func TestEditor_DiagnosticsAt_AndQuickFixesAt(t *testing.T) {
	e := NewEditorFromSource("e", "abc ", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	leaf := LeavesInOrder(e.Doc)[0]
	// Caret at offset 4 (the space).
	pos := Position{NodeID: leaf.NodeID(), Offset: 3}
	if got := e.DiagnosticsAt(pos); len(got) != 1 {
		t.Fatalf("expected 1 diagnostic at caret, got %d", len(got))
	}
	fixes := e.QuickFixesAt(pos)
	if len(fixes) != 1 {
		t.Fatalf("expected 1 fix, got %d", len(fixes))
	}
}

func TestEditor_FixApply_RemovesDiagnostic(t *testing.T) {
	e := NewEditorFromSource("e", "abc ", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	if len(e.Diagnostics) != 1 {
		t.Fatalf("setup: expected 1 diagnostic, got %d", len(e.Diagnostics))
	}
	fix := e.Diagnostics[0].Fixes[0]
	fix.Apply(e)
	e.ValidateNow()
	if len(e.Diagnostics) != 0 {
		t.Fatalf("after fix: expected 0 diagnostics, got %d", len(e.Diagnostics))
	}
	if e.Source() != "abc" {
		t.Fatalf("after fix source = %q want %q", e.Source(), "abc")
	}
}

func TestEditor_MutationClearsDiagnostics(t *testing.T) {
	e := NewEditorFromSource("e", "abc ", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	if len(e.Diagnostics) != 1 {
		t.Fatalf("setup: expected 1 diagnostic, got %d", len(e.Diagnostics))
	}
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	if len(e.Diagnostics) != 0 {
		t.Fatalf("after mutation Diagnostics should clear immediately, got %d", len(e.Diagnostics))
	}
}

func TestClipboard_StubRoundtrip(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	defer clipboard.SetClipboardAPI(nil)
	if err := clipboard.SetClipboard("hello"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != "hello" {
		t.Fatalf("clipboard contents = %q want %q", got, "hello")
	}
}

func TestClipboard_NoAdapter_ReadsError(t *testing.T) {
	clipboard.SetClipboardAPI(nil) // resets to fresh stub
	if _, err := clipboard.GetClipboard(); err == nil {
		t.Fatalf("reading from fresh stub should error")
	}
}

func TestEditor_CopyPasteViaKeymap(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)

	e := NewEditorFromSource("e", "hello world", PlainTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	// Select "hello".
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	}
	if !defaultEditorKeymap.Match(core.KeyC, core.ModCtrl, e) {
		t.Fatalf("Ctrl+C binding not matched")
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("clipboard read: %v", err)
	}
	if got != "hello" {
		t.Fatalf("clipboard contents = %q want %q", got, "hello")
	}

	// Move caret to end and paste.
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 11},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	}
	if !defaultEditorKeymap.Match(core.KeyV, core.ModCtrl, e) {
		t.Fatalf("Ctrl+V binding not matched")
	}
	if e.Source() != "hello worldhello" {
		t.Fatalf("after paste: %q", e.Source())
	}
}

func TestEditor_CutViaKeymap(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)

	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
	}
	if !defaultEditorKeymap.Match(core.KeyX, core.ModCtrl, e) {
		t.Fatalf("Ctrl+X binding not matched")
	}
	if e.Source() != "aef" {
		t.Fatalf("after cut: %q", e.Source())
	}
	got, _ := clipboard.GetClipboard()
	if got != "bcd" {
		t.Fatalf("clipboard after cut = %q", got)
	}
}

func TestEditor_SelectAll(t *testing.T) {
	e := NewEditorFromSource("e", "abc\ndef", PlainTextFlavor{})
	defer e.Close()
	if !defaultEditorKeymap.Match(core.KeyA, core.ModCtrl, e) {
		t.Fatalf("Ctrl+A binding not matched")
	}
	leaves := LeavesInOrder(e.Doc)
	if e.Selection.Anchor.NodeID != leaves[0].NodeID() || e.Selection.Anchor.Offset != 0 {
		t.Errorf("anchor: %+v", e.Selection.Anchor)
	}
	if e.Selection.Focus.NodeID != leaves[1].NodeID() || e.Selection.Focus.Offset != 3 {
		t.Errorf("focus: %+v", e.Selection.Focus)
	}
}

func TestEditor_ShiftArrowExtendsSelection(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	if !defaultEditorKeymap.Match(core.KeyArrowRight, core.ModShift, e) {
		t.Fatalf("Shift+Right binding not matched")
	}
	if e.Selection.Anchor.Offset != 0 || e.Selection.Focus.Offset != 1 {
		t.Fatalf("selection should be (0..1), got %+v", e.Selection)
	}
}

func TestEditor_JumpToDiagnostic(t *testing.T) {
	e := NewEditorFromSource("e", "abc \ndef ", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	if len(e.Diagnostics) != 2 {
		t.Fatalf("expected 2 diagnostics, got %d", len(e.Diagnostics))
	}
	leaves := LeavesInOrder(e.Doc)
	// Place caret at start, jump forward.
	e.Selection = Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaves[0].NodeID(), Offset: 0},
	}
	e.JumpToDiagnostic(+1)
	if e.Selection.Focus.NodeID != leaves[0].NodeID() || e.Selection.Focus.Offset != 3 {
		t.Errorf("first jump: %+v want leaf0 offset 3", e.Selection.Focus)
	}
	e.JumpToDiagnostic(+1)
	if e.Selection.Focus.NodeID != leaves[1].NodeID() || e.Selection.Focus.Offset != 3 {
		t.Errorf("second jump: %+v want leaf1 offset 3", e.Selection.Focus)
	}
}

// TestEditor_ValidatorPanicDoesntKillWorker confirms that a buggy validator
// panicking inside ValidateNow doesn't crash the test (and by extension,
// wouldn't kill the worker goroutine in the async path).
func TestEditor_ValidatorPanicDoesntKillWorker(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	var reported []string
	e.OnValidatorError = func(name string, recovered any) {
		reported = append(reported, name)
		if recovered != "boom" {
			t.Errorf("recovered: got %v want %q", recovered, "boom")
		}
	}
	e.AddValidator(func(ctx context.Context, root Node) []Diagnostic {
		panic("boom")
	})
	e.AddValidator(trailingWhitespaceValidator)
	// Force a doc with trailing space.
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "x ")
	e.ValidateNow()
	// Panicking validator returns nothing; trailing-whitespace one should
	// still report.
	if len(e.Diagnostics) != 1 {
		t.Fatalf("expected 1 diagnostic from non-panicking validator, got %d", len(e.Diagnostics))
	}
	if len(reported) != 1 {
		t.Fatalf("expected OnValidatorError called once, got %d: %v", len(reported), reported)
	}
	if reported[0] != "validator#0" {
		t.Errorf("reported name: got %q want %q", reported[0], "validator#0")
	}
}
