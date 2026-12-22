package action

import (
	"context"
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestHandleKeyPublishesFailure(t *testing.T) {
	r := New()
	boom := errors.New("boom")
	mustDeclare(t, r, Action{ID: "explode", Label: "Explode"})
	mustDeclare(t, r, Action{ID: "calm", Label: "Calm"})
	w := newChain("root", "leaf")
	if _, err := r.Handle(w[1], "explode", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{}, boom
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(w[1], "calm", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "fine"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(Chord{Key: core.KeyE, Mods: core.ModCtrl}, "explode"); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(Chord{Key: core.KeyL, Mods: core.ModCtrl}, "calm"); err != nil {
		t.Fatal(err)
	}

	var got []Failure
	r.SubscribeFailed(func(f Failure) { got = append(got, f) })

	// A second subscriber unsubscribes at once: it must receive none.
	unsubscribed := 0
	unsub := r.SubscribeFailed(func(f Failure) { unsubscribed++ })
	unsub()

	// A failed key-run action still reports the key as handled.
	if !r.HandleKey(&core.KeyEvent{Key: core.KeyE, Modifiers: core.ModCtrl}, w[1]) {
		t.Fatal("HandleKey should report true for a handled chord even when the handler failed")
	}
	if len(got) != 1 {
		t.Fatalf("want exactly one Failure, got %d: %v", len(got), got)
	}
	if got[0].ID != "explode" || !errors.Is(got[0].Err, boom) {
		t.Fatalf("Failure = %+v, want id explode and err %v", got[0], boom)
	}
	if unsubscribed != 0 {
		t.Fatalf("unsubscribed subscriber received %d failures", unsubscribed)
	}

	// A handler that returns nil publishes nothing.
	if !r.HandleKey(&core.KeyEvent{Key: core.KeyL, Modifiers: core.ModCtrl}, w[1]) {
		t.Fatal("HandleKey should run calm")
	}
	if len(got) != 1 {
		t.Fatalf("a nil error must not publish: got %d failures", len(got))
	}

	// A nil subscriber is a no-op handle, not a panic.
	r.SubscribeFailed(nil)()
}
