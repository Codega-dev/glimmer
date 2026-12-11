package undo

import "testing"

// TestHistory_SessionScript is a characterization walkthrough of the
// documented contract: a scripted edit session asserting the exact state
// and both stack flags after every step. It pins the KB claims — fresh
// edits clear redo, redo preserves the remaining stack, and the stacks
// drain symmetrically — as one narrative rather than isolated units.
func TestHistory_SessionScript(t *testing.T) {
	if DefaultMaxDepth != 200 {
		t.Fatalf("DefaultMaxDepth = %d, want 200 (the documented cap)", DefaultMaxDepth)
	}
	s := &counterState{}
	h := New(s)

	type step struct {
		action   string // apply:N, undo, redo
		value    int    // apply payload
		wantN    int
		wantUndo bool
		wantRedo bool
	}
	script := []step{
		{"apply", 1, 1, true, false},
		{"apply", 2, 2, true, false},
		{"apply", 3, 3, true, false},
		{"undo", 0, 2, true, true},
		{"undo", 0, 1, true, true},
		// Fresh edit from mid-history: redo for "3" dies here.
		{"apply", 9, 9, true, false},
		{"undo", 0, 1, true, true},
		{"redo", 0, 9, true, false},
		{"undo", 0, 1, true, true},
		{"undo", 0, 0, false, true},
		{"redo", 0, 1, true, true},
		{"redo", 0, 9, true, false},
	}
	for i, st := range script {
		switch st.action {
		case "apply":
			if err := h.Apply(newSet(s, st.value)); err != nil {
				t.Fatalf("step %d: Apply: %v", i, err)
			}
		case "undo":
			if !h.Undo() {
				t.Fatalf("step %d: Undo returned false", i)
			}
		case "redo":
			if !h.Redo() {
				t.Fatalf("step %d: Redo returned false", i)
			}
		}
		if s.n != st.wantN {
			t.Errorf("step %d (%s): state %d, want %d", i, st.action, s.n, st.wantN)
		}
		if h.CanUndo() != st.wantUndo {
			t.Errorf("step %d (%s): CanUndo %v, want %v", i, st.action, h.CanUndo(), st.wantUndo)
		}
		if h.CanRedo() != st.wantRedo {
			t.Errorf("step %d (%s): CanRedo %v, want %v", i, st.action, h.CanRedo(), st.wantRedo)
		}
	}
}

// TestHistory_PushRetrofitNarrative covers the second entry shape: a
// widget whose mutation primitive predates the History records explicit
// inverses around work it already performed. The stack can't tell the
// difference — undo, redo-clearing, and draining all behave identically.
func TestHistory_PushRetrofitNarrative(t *testing.T) {
	s := &counterState{}
	h := New(s)

	// The widget mutates first (existing primitive), then records.
	s.n = 10
	h.Push(&opSetCounter{target: s, next: 0})
	s.n = 20
	h.Push(&opSetCounter{target: s, next: 10})

	if !h.Undo() || s.n != 10 {
		t.Fatalf("first Undo: got %d, want 10", s.n)
	}
	if !h.Undo() || s.n != 0 {
		t.Fatalf("second Undo: got %d, want 0", s.n)
	}
	if h.CanUndo() {
		t.Error("expected stack drained after two undos")
	}
	if !h.CanRedo() {
		t.Error("expected redo entries after undos")
	}
}
