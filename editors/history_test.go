package editors

import "testing"

// stubOp is a minimal editors.Op for history tests: the stack never
// applies entries itself (the Editor does that around Pop/Push), so
// Apply/Inverse are inert and only group structure matters.
type stubOp struct{ name string }

func (o *stubOp) Type() string              { return "stub" }
func (o *stubOp) Author() string            { return "" }
func (o *stubOp) LTS() uint64               { return 0 }
func (o *stubOp) Base() map[string]uint64   { return nil }
func (o *stubOp) SetBase(map[string]uint64) {}
func (o *stubOp) Epoch() uint64             { return 0 }
func (o *stubOp) SetEpoch(uint64)           {}
func (o *stubOp) Apply(_ Node) error        { return nil }
func (o *stubOp) Inverse(_ Node) Op         { return o }

func delRange(node string, anchor, focus int) *OpDeleteRange {
	return &OpDeleteRange{
		Range: Range{
			Anchor: Position{NodeID: node, Offset: anchor},
			Focus:  Position{NodeID: node, Offset: focus},
		},
		AuthorID: "alice",
	}
}

func TestEditorHistory_PushPopLIFO(t *testing.T) {
	h := NewEditorHistory()
	if h.CanUndo("alice") || h.CanRedo("alice") {
		t.Fatal("fresh history should be empty")
	}
	h.Push("alice", &stubOp{"a"})
	h.PushBreak("alice", &stubOp{"b"})
	if !h.CanUndo("alice") {
		t.Fatal("expected CanUndo after pushes")
	}
	if got := h.PopUndo("alice"); len(got) != 1 || got[0].(*stubOp).name != "b" {
		t.Fatalf("first PopUndo should return [b], got %v", got)
	}
	if got := h.PopUndo("alice"); len(got) != 1 || got[0].(*stubOp).name != "a" {
		t.Fatalf("second PopUndo should return [a], got %v", got)
	}
	if h.PopUndo("alice") != nil {
		t.Error("PopUndo on empty stack should be nil")
	}
	if h.PopRedo("alice") != nil {
		t.Error("PopRedo on empty stack should be nil")
	}
}

func TestEditorHistory_PushClearsOnlyActingAuthorRedo(t *testing.T) {
	h := NewEditorHistory()
	h.Push("alice", &stubOp{"a"})
	h.Push("bob", &stubOp{"b"})
	// Simulate an undo cycle for alice: pop to undo, stage the redo.
	h.PopUndo("alice")
	h.PushRedo("alice", undoGroup{&stubOp{"a-redo"}})
	if !h.CanRedo("alice") {
		t.Fatal("setup: alice should have redo")
	}
	// Bob's fresh edit must not disturb alice's redo stack.
	h.Push("bob", &stubOp{"b2"})
	if !h.CanRedo("alice") {
		t.Error("bob's edit cleared alice's redo — stacks must be per-author")
	}
	// Alice's own edit clears hers.
	h.Push("alice", &stubOp{"a2"})
	if h.CanRedo("alice") {
		t.Error("alice's fresh edit should clear her redo")
	}
	if h.CanRedo("bob") {
		t.Error("bob should have no redo entries")
	}
}

func TestEditorHistory_PushGroupIsOneEntry(t *testing.T) {
	h := NewEditorHistory()
	h.PushGroup("alice", undoGroup{&stubOp{"g1"}, &stubOp{"g2"}, &stubOp{"g3"}})
	if n := len(h.undos["alice"]); n != 1 {
		t.Fatalf("PushGroup should be one entry, got %d", n)
	}
	if got := h.PopUndo("alice"); len(got) != 3 {
		t.Fatalf("PopUndo should return the 3-op group, got %d ops", len(got))
	}
	// Empty groups are ignored, not recorded.
	h.PushGroup("alice", nil)
	h.PushGroup("alice", undoGroup{})
	if h.CanUndo("alice") {
		t.Error("empty PushGroup must not record an entry")
	}
}

func TestEditorHistory_BreakPreventsTypingCoalesce(t *testing.T) {
	h := NewEditorHistory()
	// Adjacent delete-range inverses in the same leaf coalesce by default.
	h.Push("alice", delRange("leaf", 0, 1))
	h.Push("alice", delRange("leaf", 1, 2))
	if n := len(h.undos["alice"]); n != 1 {
		t.Fatalf("adjacent typing inverses should coalesce to 1 entry, got %d", n)
	}
	// PushBreak arms the boundary: the next adjacent inverse starts fresh.
	h2 := NewEditorHistory()
	h2.Push("alice", delRange("leaf", 0, 1))
	h2.PushBreak("alice", delRange("leaf", 1, 2))
	if n := len(h2.undos["alice"]); n != 2 {
		t.Fatalf("PushBreak should prevent coalescing: got %d entries, want 2", n)
	}
	// Non-adjacent inverses never coalesce, break or not.
	h3 := NewEditorHistory()
	h3.Push("alice", delRange("leaf", 0, 1))
	h3.Push("alice", delRange("leaf", 5, 6))
	if n := len(h3.undos["alice"]); n != 2 {
		t.Fatalf("non-adjacent inverses should stay separate: got %d, want 2", n)
	}
	// Different leaves never coalesce.
	h4 := NewEditorHistory()
	h4.Push("alice", delRange("leaf-a", 0, 1))
	h4.Push("alice", delRange("leaf-b", 0, 1))
	if n := len(h4.undos["alice"]); n != 2 {
		t.Fatalf("cross-leaf inverses should stay separate: got %d, want 2", n)
	}
}

func TestEditorHistory_MaxDepthEvictsOldestPerAuthor(t *testing.T) {
	h := NewEditorHistory()
	for i := 0; i < 205; i++ {
		h.PushBreak("alice", &stubOp{"x"})
	}
	if n := len(h.undos["alice"]); n != 200 {
		t.Fatalf("undos depth %d, want capped 200", n)
	}
	for i := 0; i < 200; i++ {
		if h.PopUndo("alice") == nil {
			t.Fatalf("pop %d returned nil with entries outstanding", i)
		}
	}
	if h.PopUndo("alice") != nil {
		t.Error("expected stack drained after 200 pops")
	}
	// Bob's stack is unaffected by alice's volume.
	if h.CanUndo("bob") {
		t.Error("bob should have no entries")
	}
}

func TestEditorHistory_PushUndoPreserveRedoKeepsStack(t *testing.T) {
	h := NewEditorHistory()
	h.Push("alice", &stubOp{"a"})
	h.PopUndo("alice")
	h.PushRedo("alice", undoGroup{&stubOp{"a-redo"}})
	h.PushRedo("alice", undoGroup{&stubOp{"a-redo-2"}})
	// Redo restores the gesture without dropping what remains.
	h.PushUndoPreserveRedo("alice", undoGroup{&stubOp{"a"}})
	if !h.CanUndo("alice") {
		t.Error("expected undo entry after PushUndoPreserveRedo")
	}
	if !h.CanRedo("alice") {
		t.Error("PushUndoPreserveRedo must not clear the redo stack")
	}
	if got := h.PopRedo("alice"); len(got) != 1 || got[0].(*stubOp).name != "a-redo-2" {
		t.Error("redo stack order disturbed by PushUndoPreserveRedo")
	}
}

// TestEditorHistory_CollabSession pins the KB's per-author story as one
// narrative: two authors edit independently, undo strictly their own
// entries, and neither author's redo invalidates the other's.
func TestEditorHistory_CollabSession(t *testing.T) {
	h := NewEditorHistory()
	h.Push("alice", &stubOp{"a1"})
	h.Push("bob", &stubOp{"b1"})
	h.PushGroup("alice", undoGroup{&stubOp{"a2"}, &stubOp{"a3"}})

	// Bob undoes only his entry; alice's two entries stand.
	if got := h.PopUndo("bob"); len(got) != 1 {
		t.Fatalf("bob PopUndo should return his 1-op entry, got %v", got)
	}
	h.PushRedo("bob", undoGroup{&stubOp{"b1"}})
	if n := len(h.undos["alice"]); n != 2 {
		t.Fatalf("alice should still hold 2 entries, got %d", n)
	}
	// Alice undoes her group first (LIFO), then her single.
	if got := h.PopUndo("alice"); len(got) != 2 {
		t.Fatalf("alice first PopUndo should return her group, got %d ops", len(got))
	}
	h.PushRedo("alice", undoGroup{&stubOp{"a2"}, &stubOp{"a3"}})
	if got := h.PopUndo("alice"); len(got) != 1 {
		t.Fatalf("alice second PopUndo should return [a1], got %v", got)
	}
	if h.CanUndo("alice") {
		t.Error("alice's stack should be drained")
	}
	if !h.CanRedo("alice") || !h.CanRedo("bob") {
		t.Error("both authors should hold redo entries")
	}
}
