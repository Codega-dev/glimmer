package undo

import (
	"errors"
	"testing"
)

// counterState is a minimal Op state for testing: a single int that ops
// can set. Inverse captures the prior value.
type counterState struct{ n int }

type opSetCounter struct {
	target *counterState
	prev   int
	next   int
}

func (o *opSetCounter) Apply(_ any) error { o.target.n = o.next; return nil }
func (o *opSetCounter) Inverse(_ any) Op {
	return &opSetCounter{target: o.target, prev: o.next, next: o.prev}
}
func (o *opSetCounter) Label() string { return "set counter" }

func newSet(target *counterState, next int) *opSetCounter {
	return &opSetCounter{target: target, prev: target.n, next: next}
}

func TestApplyMutatesAndPushes(t *testing.T) {
	s := &counterState{}
	h := New(s)
	if err := h.Apply(newSet(s, 5)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if s.n != 5 {
		t.Errorf("state: got %d, want 5", s.n)
	}
	if !h.CanUndo() {
		t.Error("expected CanUndo after Apply")
	}
	if h.CanRedo() {
		t.Error("expected CanRedo false after fresh Apply")
	}
}

func TestUndoRestoresPriorState(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	if !h.Undo() {
		t.Fatal("Undo returned false")
	}
	if s.n != 5 {
		t.Errorf("after one Undo: got %d, want 5", s.n)
	}
	if !h.Undo() {
		t.Fatal("second Undo returned false")
	}
	if s.n != 0 {
		t.Errorf("after two Undos: got %d, want 0", s.n)
	}
	if h.Undo() {
		t.Error("third Undo should return false")
	}
}

func TestRedoReplaysUndoneOp(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	if !h.CanRedo() {
		t.Error("expected CanRedo after Undo")
	}
	if !h.Redo() {
		t.Fatal("Redo returned false")
	}
	if s.n != 7 {
		t.Errorf("after Redo: got %d, want 7", s.n)
	}
}

func TestFreshApplyClearsRedoStack(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	_ = h.Apply(newSet(s, 9))
	if h.CanRedo() {
		t.Error("expected redo stack cleared after fresh Apply")
	}
}

func TestRedoDoesNotClearRedoStack(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Undo()
	// Redo of the first undone op should leave the second still on
	// the redo stack.
	_ = h.Redo()
	if !h.CanRedo() {
		t.Error("Redo should not have cleared the redo stack")
	}
}

func TestMaxDepthEvictsOldest(t *testing.T) {
	s := &counterState{}
	h := New(s)
	h.SetMaxDepth(3)
	for i := 1; i <= 5; i++ {
		_ = h.Apply(newSet(s, i))
	}
	// Stack should hold inverses for transitions 2→3, 3→4, 4→5.
	// Undoing pops 4→5 first.
	if !h.Undo() || s.n != 4 {
		t.Errorf("undo 1: got %d, want 4", s.n)
	}
	if !h.Undo() || s.n != 3 {
		t.Errorf("undo 2: got %d, want 3", s.n)
	}
	if !h.Undo() || s.n != 2 {
		t.Errorf("undo 3: got %d, want 2", s.n)
	}
	if h.Undo() {
		t.Error("expected stack drained after maxDepth undos")
	}
}

func TestNilHistoryIsSafe(t *testing.T) {
	var h *History
	// All methods must be no-ops / return false.
	if err := h.Apply(&opSetCounter{}); err != nil {
		t.Errorf("nil Apply error: %v", err)
	}
	if h.Undo() || h.Redo() {
		t.Error("nil Undo/Redo should be false")
	}
	if h.CanUndo() || h.CanRedo() {
		t.Error("nil Can* should be false")
	}
	unsubscribe := h.SubscribeChanged(func() {})
	unsubscribe() // must not panic
	h.Clear()     // must not panic
	h.SetMaxDepth(10)
	if h.PeekUndo() != nil {
		t.Error("nil PeekUndo should be nil")
	}
	if h.ReplaceTop(&opSetCounter{}) {
		t.Error("nil ReplaceTop should be false")
	}
}

func TestSubscribeChangedFires(t *testing.T) {
	s := &counterState{}
	h := New(s)
	count := 0
	h.SubscribeChanged(func() { count++ })
	_ = h.Apply(newSet(s, 1)) // 1
	_ = h.Apply(newSet(s, 2)) // 2
	_ = h.Undo()              // 3
	_ = h.Redo()              // 4
	if count < 4 {
		t.Errorf("subscribe fired %d times, want >= 4", count)
	}
}

func TestReplaceTopCoalesces(t *testing.T) {
	s := &counterState{}
	h := New(s)
	// Run-start state: n = 0. First keystroke moves state 0→1 via
	// Apply. The pushed inverse on top is "set back to 0".
	_ = h.Apply(newSet(s, 1))
	// Second keystroke: widget mutates state directly to 5 (the
	// coalescer's job is to keep the stack as a single entry across
	// the run). It then calls ReplaceTop with an inverse that reverts
	// from the *new* current state (5) all the way back to the
	// run-start (0).
	s.n = 5
	combinedInverse := &opSetCounter{target: s, prev: 5, next: 0}
	if !h.ReplaceTop(combinedInverse) {
		t.Fatal("ReplaceTop returned false")
	}
	// One Undo should restore the run-start state.
	_ = h.Undo()
	if s.n != 0 {
		t.Errorf("coalesced Undo: got %d, want 0", s.n)
	}
	// And there should be no further undo to perform — the run was
	// represented by a single stack entry.
	if h.CanUndo() {
		t.Error("expected stack drained after coalesced Undo")
	}
}

func TestRoundTripPropertyApplyUndoRestoresState(t *testing.T) {
	s := &counterState{n: 42}
	h := New(s)
	original := s.n
	for _, v := range []int{1, 7, 13, -5, 99} {
		_ = h.Apply(newSet(s, v))
	}
	for h.CanUndo() {
		h.Undo()
	}
	if s.n != original {
		t.Errorf("after full undo: got %d, want %d", s.n, original)
	}
}

func TestClearEmptiesBothStacks(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 1))
	_ = h.Apply(newSet(s, 2))
	_ = h.Undo()
	h.Clear()
	if h.CanUndo() || h.CanRedo() {
		t.Error("Clear left non-empty stacks")
	}
}

// opReadInverse mirrors snapshot-style ops: it carries no prior knowledge
// and reads the live state inside Inverse. Correct undo depends on the
// framework capturing Inverse BEFORE Apply — if Apply ran first, the
// "inverse" would capture the post-state and Undo would be a no-op.
type opReadInverse struct {
	target *counterState
	next   int
}

func (o *opReadInverse) Apply(_ any) error { o.target.n = o.next; return nil }
func (o *opReadInverse) Inverse(_ any) Op {
	return &opSetCounter{target: o.target, next: o.target.n}
}
func (o *opReadInverse) Label() string { return "read inverse" }

func TestInverseSeesPreApplyState(t *testing.T) {
	s := &counterState{n: 1}
	h := New(s)
	if err := h.Apply(&opReadInverse{target: s, next: 9}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if s.n != 9 {
		t.Fatalf("state: got %d, want 9", s.n)
	}
	if !h.Undo() {
		t.Fatal("Undo returned false")
	}
	if s.n != 1 {
		t.Errorf("after Undo: got %d, want pre-apply 1", s.n)
	}
}

// opAlwaysFail applies with an error. Inverse is well-formed so failures
// exercise the framework's error paths, not the op's.
type opAlwaysFail struct{ target *counterState }

var errOpBoom = errors.New("boom")

func (o *opAlwaysFail) Apply(_ any) error { return errOpBoom }
func (o *opAlwaysFail) Inverse(_ any) Op {
	return &opSetCounter{target: o.target, next: o.target.n}
}
func (o *opAlwaysFail) Label() string { return "always fails" }

func TestApplyErrorPushesNothing(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	depth := len(h.undos)
	if err := h.Apply(&opAlwaysFail{target: s}); err == nil {
		t.Error("expected Apply to return the op error")
	}
	if len(h.undos) != depth {
		t.Errorf("failed Apply pushed: depth %d, want %d", len(h.undos), depth)
	}
	if s.n != 5 {
		t.Errorf("failed Apply mutated state: got %d, want 5", s.n)
	}
}

func TestUndoApplyErrorDropsEntryWithoutRedo(t *testing.T) {
	s := &counterState{n: 3}
	h := New(s)
	h.Push(&opAlwaysFail{target: s})
	if h.Undo() {
		t.Error("Undo of a failing entry should return false")
	}
	if h.CanRedo() {
		t.Error("failed Undo must not push a redo entry")
	}
	if h.CanUndo() {
		t.Error("failed Undo entry should be dropped, not retained")
	}
	if s.n != 3 {
		t.Errorf("state: got %d, want untouched 3", s.n)
	}
}

func TestPushRecordsExplicitInverseAndClearsRedo(t *testing.T) {
	s := &counterState{n: 7}
	h := New(s)
	_ = h.Apply(newSet(s, 1))
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	// Push records without applying: state is untouched, redo is gone.
	h.Push(&opSetCounter{target: s, next: 2})
	if s.n != 7 {
		t.Errorf("Push applied unexpectedly: got %d, want 7", s.n)
	}
	if h.CanRedo() {
		t.Error("Push must clear the redo stack like a fresh edit")
	}
	if !h.Undo() {
		t.Fatal("Undo of pushed entry returned false")
	}
	if s.n != 2 {
		t.Errorf("after Undo: got %d, want pushed 2", s.n)
	}
}

func TestPeekUndoDoesNotPop(t *testing.T) {
	s := &counterState{}
	h := New(s)
	if h.PeekUndo() != nil {
		t.Fatal("PeekUndo on empty history should be nil")
	}
	if h.ReplaceTop(newSet(s, 1)) {
		t.Error("ReplaceTop on empty history should be false")
	}
	_ = h.Apply(newSet(s, 1))
	if h.PeekUndo() == nil {
		t.Fatal("PeekUndo should return the top entry")
	}
	if !h.CanUndo() {
		t.Error("PeekUndo must not pop: expected CanUndo to stay true")
	}
}

func TestSetMaxDepthTrimsExistingAndIgnoresNonPositive(t *testing.T) {
	s := &counterState{}
	h := New(s)
	for i := 1; i <= 5; i++ {
		_ = h.Apply(newSet(s, i))
	}
	h.SetMaxDepth(2)
	for i, want := range []int{4, 3} {
		if !h.Undo() {
			t.Fatalf("undo %d returned false", i+1)
		}
		if s.n != want {
			t.Errorf("undo %d: got %d, want %d", i+1, s.n, want)
		}
	}
	if h.Undo() {
		t.Error("expected stack drained after trimming to depth 2")
	}
	// Non-positive depths are ignored, never widen or panic.
	h.SetMaxDepth(0)
	h.SetMaxDepth(-10)
	_ = h.Apply(newSet(s, 9))
	if !h.Undo() || s.n != 3 {
		t.Errorf("after ignored SetMaxDepth: got %d, want 3", s.n)
	}
}

func TestUndoAfterRedoReturnsToPrior(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Redo()
	if s.n != 7 {
		t.Fatalf("after redo: got %d, want 7", s.n)
	}
	if !h.Undo() {
		t.Fatal("Undo after Redo returned false")
	}
	if s.n != 5 {
		t.Errorf("after Undo of redo: got %d, want 5", s.n)
	}
	if !h.Redo() || s.n != 7 {
		t.Errorf("second Redo: got %d, want 7", s.n)
	}
}
