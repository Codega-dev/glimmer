package action

import (
	"context"
	"testing"
)

func TestAvailableIgnoresFallbacks(t *testing.T) {
	// (a) Two declared actions, one with a bound handler at a parent widget,
	// plus a fallback at a child scope: Available(child) lists only the bound one.
	r := New()
	mustDeclare(t, r, Action{ID: "bound", Label: "Bound"})
	mustDeclare(t, r, Action{ID: "unbound", Label: "Unbound"})
	w := newChain("parent", "child")
	mk := func(m string) Handler {
		return Handler{Run: func(ctx context.Context, a Args) (Result, error) {
			return Result{Message: m}, nil
		}}
	}
	if _, err := r.Handle(w[0], "bound", mk("bound")); err != nil {
		t.Fatal(err)
	}
	r.HandleFallback(w[1], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		return Result{Message: "fb"}, true, nil
	})
	got := r.Available(w[1])
	if len(got) != 1 || got[0].ID != "bound" {
		t.Fatalf("available (a): %v", got)
	}

	// (b) An application-wide fallback alone with no bound handler: empty.
	r2 := New()
	mustDeclare(t, r2, Action{ID: "x", Label: "X"})
	r2.HandleFallback(nil, func(ctx context.Context, id string, a Args) (Result, bool, error) {
		return Result{Message: "app-fb"}, true, nil
	})
	w2 := newChain("root")
	if av := r2.Available(w2[0]); len(av) != 0 {
		t.Fatalf("available (b): %v", av)
	}

	// (c) A bound handler whose Enabled returns false: not listed.
	r3 := New()
	mustDeclare(t, r3, Action{ID: "off", Label: "Off"})
	w3 := newChain("root")
	if _, err := r3.Handle(w3[0], "off", Handler{
		Run:     mk("off").Run,
		Enabled: func() bool { return false },
	}); err != nil {
		t.Fatal(err)
	}
	if av := r3.Available(w3[0]); len(av) != 0 {
		t.Fatalf("available (c): %v", av)
	}

	// (d) A bound handler above a sealed scope: not listed from below the seal.
	r4 := New()
	mustDeclare(t, r4, Action{ID: "save", Label: "Save"})
	w4 := newChain("root", "mid", "leaf")
	if _, err := r4.Handle(w4[0], "save", mk("root")); err != nil {
		t.Fatal(err)
	}
	r4.Seal(w4[1])
	if av := r4.Available(w4[2]); len(av) != 0 {
		t.Fatalf("available (d): %v", av)
	}

	// (e) Run of the unbound declared id from the child still reaches the fallback.
	res, err := r.Run(context.Background(), w[1], "unbound", EmptyArgs())
	if err != nil {
		t.Fatalf("run (e): %v", err)
	}
	if res.Message != "fb" {
		t.Fatalf("run (e): got %q want fb", res.Message)
	}
}
