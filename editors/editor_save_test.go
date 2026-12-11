package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestEditor_IsDirty_StartsFalse(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	if e.IsDirty() {
		t.Fatal("freshly constructed editor should not be dirty")
	}

	e = NewEditorFromSource("e", "hello\nworld", PlainTextFlavor{})
	if e.IsDirty() {
		t.Fatal("NewEditorFromSource should set baseline so editor is not dirty")
	}
}

func TestEditor_IsDirty_FlipsOnMutation(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	if !e.IsDirty() {
		t.Fatal("editor should be dirty after InsertText")
	}
}

func TestEditor_MarkSaved_ClearsDirty(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	if !e.IsDirty() {
		t.Fatal("precondition: editor must be dirty before MarkSaved")
	}
	e.MarkSaved()
	if e.IsDirty() {
		t.Fatal("editor should not be dirty after MarkSaved")
	}
	// Further mutation re-flips dirty.
	leaf2 := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf2.NodeID(), Offset: 0}, "Y")
	if !e.IsDirty() {
		t.Fatal("editor should be dirty again after subsequent edit")
	}
}

func TestEditor_SubscribeDirtyChanged_FiresOnTransitionsOnly(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	var transitions []bool
	e.SubscribeDirtyChanged(func(d bool) { transitions = append(transitions, d) })

	// Three consecutive mutations should produce exactly one false→true
	// transition. The dirty publisher is the load-bearing API hosts use to
	// drive tab dirty-dots without re-running the baseline diff per keystroke.
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	leaf = LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 1}, "Y")
	leaf = LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 2}, "Z")
	if len(transitions) != 1 || transitions[0] != true {
		t.Fatalf("expected single true transition; got %v", transitions)
	}

	// MarkSaved fires the true→false transition.
	e.MarkSaved()
	if len(transitions) != 2 || transitions[1] != false {
		t.Fatalf("expected false transition after MarkSaved; got %v", transitions)
	}

	// A second MarkSaved on an already-clean editor must not re-fire.
	e.MarkSaved()
	if len(transitions) != 2 {
		t.Fatalf("MarkSaved on clean editor should not fire; got %v", transitions)
	}
}

func TestEditor_CtrlS_InvokesOnSaveWithPathAndSource(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	e.Path = "memory://buf-1"
	var gotPath, gotSrc string
	var calls int
	e.OnSave = func(path, src string) {
		calls++
		gotPath = path
		gotSrc = src
		e.MarkSaved()
	}

	// Make the editor dirty so the save fires.
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")

	if !defaultEditorKeymap.Match(core.KeyS, core.ModCtrl, e) {
		t.Fatal("Ctrl+S did not match in defaultEditorKeymap")
	}
	if calls != 1 {
		t.Fatalf("OnSave should fire exactly once; got %d", calls)
	}
	if gotPath != "memory://buf-1" {
		t.Fatalf("OnSave path: got %q want %q", gotPath, "memory://buf-1")
	}
	if gotSrc != "Xabc" {
		t.Fatalf("OnSave src: got %q want %q", gotSrc, "Xabc")
	}
	if e.IsDirty() {
		t.Fatal("editor should be clean after OnSave called MarkSaved")
	}

	// Second Ctrl+S with no further edits is a no-op: the IsDirty gate in
	// requestSave protects against spurious writes (e.g. user mashing
	// Ctrl+S after a successful save).
	if !defaultEditorKeymap.Match(core.KeyS, core.ModCtrl, e) {
		t.Fatal("second Ctrl+S did not match")
	}
	if calls != 1 {
		t.Fatalf("OnSave should not re-fire on clean editor; got %d calls", calls)
	}
}

// An editor with no OnSave has no document to persist — a design-time node on
// a host's canvas, a preview, an embedded snippet. It must decline Ctrl+S so
// the key bubbles to the host's own save shortcut; claiming it swallowed the
// host's save with nothing written and nothing reported.
//
// Declining costs the host nothing when the editor DOES own a save: that case
// is covered above, and still reports handled (dirty or clean), so a host with
// a root-level Ctrl+S can't double-save a real editor.
func TestEditor_CtrlS_NilOnSaveBubblesToHost(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	if defaultEditorKeymap.Match(core.KeyS, core.ModCtrl, e) {
		t.Fatal("Ctrl+S with nil OnSave must report unhandled so the host's save runs")
	}
}

// Same contract for undo/redo: an editor with an empty history must not eat
// Ctrl+Z, or a host whose own undo stack has the user's real edit never sees
// the key. Once the editor has something of its own to undo, it claims it.
func TestEditor_CtrlZ_EmptyHistoryBubblesToHost(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	if defaultEditorKeymap.Match(core.KeyZ, core.ModCtrl, e) {
		t.Fatal("Ctrl+Z on an empty history must report unhandled")
	}
	if defaultEditorKeymap.Match(core.KeyY, core.ModCtrl, e) {
		t.Fatal("Ctrl+Y with nothing to redo must report unhandled")
	}

	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	if !defaultEditorKeymap.Match(core.KeyZ, core.ModCtrl, e) {
		t.Fatal("Ctrl+Z after an edit must undo and report handled")
	}
	if got := e.Source(); got != "abc" {
		t.Fatalf("undo did not revert the insert: source = %q, want %q", got, "abc")
	}
	if !defaultEditorKeymap.Match(core.KeyY, core.ModCtrl, e) {
		t.Fatal("Ctrl+Y after an undo must redo and report handled")
	}
	if got := e.Source(); got != "Xabc" {
		t.Fatalf("redo did not replay the insert: source = %q, want %q", got, "Xabc")
	}
}
