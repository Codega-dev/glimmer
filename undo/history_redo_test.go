package undo

import "testing"

func TestSubscriberApplyDuringRedoClearsRedoStack(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	fired := false
	h.SubscribeChanged(func() {
		if fired {
			return
		}
		fired = true
		_ = h.Apply(newSet(s, 9))
	})
	if !h.Redo() {
		t.Fatal("Redo returned false")
	}
	if h.CanRedo() {
		t.Error("subscriber Apply during Redo must clear the redo stack")
	}
}

func TestSubscriberPushDuringRedoClearsRedoStack(t *testing.T) {
	s := &counterState{}
	h := New(s)
	_ = h.Apply(newSet(s, 5))
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	fired := false
	h.SubscribeChanged(func() {
		if fired {
			return
		}
		fired = true
		h.Push(&opSetCounter{target: s, next: 9})
	})
	if !h.Redo() {
		t.Fatal("Redo returned false")
	}
	if h.CanRedo() {
		t.Error("subscriber Push during Redo must clear the redo stack")
	}
}

// opPushOnRedoApply is an op whose Inverse chain reaches a stage whose
// Apply calls History.Push on the same history, so it exercises a Push
// made by the replayed op itself.
type opPushOnRedoApply struct {
	target *counterState
	next   int
	prev   int
	h      *History
	stage  int
}

func (o *opPushOnRedoApply) Apply(_ any) error {
	o.target.n = o.next
	if o.stage >= 2 && o.h != nil {
		o.h.Push(newSet(o.target, o.target.n))
	}
	return nil
}

func (o *opPushOnRedoApply) Inverse(_ any) Op {
	return &opPushOnRedoApply{
		target: o.target,
		next:   o.prev,
		prev:   o.next,
		h:      o.h,
		stage:  o.stage + 1,
	}
}

func (o *opPushOnRedoApply) Label() string { return "push on redo apply" }

func TestOpPushDuringRedoKeepsRedoStack(t *testing.T) {
	s := &counterState{}
	h := New(s)
	first := &opPushOnRedoApply{target: s, next: 5, prev: s.n, h: h}
	if err := h.Apply(first); err != nil {
		t.Fatalf("Apply first: %v", err)
	}
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	if !h.Redo() {
		t.Fatal("Redo returned false")
	}
	if !h.CanRedo() {
		t.Error("Push by the replayed op must not clear the redo stack")
	}
}

// opPanicOnRedoApply is an op whose Inverse chain reaches a stage whose
// Apply panics, exercising the redo guard under a panic.
type opPanicOnRedoApply struct {
	target *counterState
	next   int
	prev   int
	stage  int
}

func (o *opPanicOnRedoApply) Apply(_ any) error {
	if o.stage >= 2 {
		panic("redo replay panic")
	}
	o.target.n = o.next
	return nil
}

func (o *opPanicOnRedoApply) Inverse(_ any) Op {
	return &opPanicOnRedoApply{
		target: o.target,
		next:   o.prev,
		prev:   o.next,
		stage:  o.stage + 1,
	}
}

func (o *opPanicOnRedoApply) Label() string { return "panic on redo apply" }

func TestRedoPanicResetsRedoGuard(t *testing.T) {
	s := &counterState{}
	h := New(s)
	if err := h.Apply(&opPanicOnRedoApply{target: s, next: 5, prev: s.n}); err != nil {
		t.Fatalf("Apply first: %v", err)
	}
	_ = h.Apply(newSet(s, 7))
	_ = h.Undo()
	_ = h.Undo()
	if !h.CanRedo() {
		t.Fatal("setup: expected CanRedo")
	}
	recovered := false
	func() {
		defer func() {
			if recover() != nil {
				recovered = true
			}
		}()
		h.Redo()
	}()
	if !recovered {
		t.Fatal("setup: expected Redo to panic")
	}
	if !h.CanRedo() {
		t.Fatal("setup: expected remaining redo entries after panic")
	}
	_ = h.Apply(newSet(s, 9))
	if h.CanRedo() {
		t.Error("fresh Apply after panicking Redo must clear the redo stack")
	}
}
