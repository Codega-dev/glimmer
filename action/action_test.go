package action

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func newChain(ids ...string) []core.Widget {
	out := make([]core.Widget, len(ids))
	for i, id := range ids {
		out[i] = core.NewBaseWidget(id)
		if i > 0 {
			out[i-1].AddChild(out[i])
		}
	}
	return out
}

func mustDeclare(t *testing.T, r *Registry, a Action) {
	t.Helper()
	if err := r.Declare(a); err != nil {
		t.Fatalf("Declare %q: %v", a.ID, err)
	}
}

func runMsg(t *testing.T, r *Registry, from core.Widget, id string, args Args) string {
	t.Helper()
	res, err := r.Run(context.Background(), from, id, args)
	if err != nil {
		t.Fatalf("Run %q: %v", id, err)
	}
	return res.Message
}

func TestNearestWins(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "save", Label: "Save"})
	w := newChain("root", "mid", "leaf")
	if _, err := r.Handle(nil, "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "app"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(w[1], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "mid"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(w[2], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "leaf"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if got := runMsg(t, r, w[2], "save", EmptyArgs()); got != "leaf" {
		t.Fatalf("leaf scope: got %q want leaf", got)
	}
	if got := runMsg(t, r, w[1], "save", EmptyArgs()); got != "mid" {
		t.Fatalf("mid scope: got %q want mid", got)
	}
	if got := runMsg(t, r, w[0], "save", EmptyArgs()); got != "app" {
		t.Fatalf("root scope: got %q want app", got)
	}
}

func TestDisabledFallsThrough(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "save", Label: "Save"})
	w := newChain("root", "leaf")
	off := false
	if _, err := r.Handle(w[1], "save", Handler{
		Run: func(ctx context.Context, a Args) (Result, error) {
			return Result{Message: "leaf"}, nil
		},
		Enabled: func() bool { return off },
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(nil, "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "app"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if got := runMsg(t, r, w[1], "save", EmptyArgs()); got != "app" {
		t.Fatalf("disabled leaf: got %q want app", got)
	}
	// Resolve also skips the disabled handler.
	if h, ok := r.Resolve(w[1], "save"); !ok || h.Run == nil {
		t.Fatal("Resolve should find app handler past disabled leaf")
	} else {
		res, err := h.Run(context.Background(), EmptyArgs())
		if err != nil || res.Message != "app" {
			t.Fatalf("resolved handler: got %v, %v", res, err)
		}
	}
}

func TestSealedHidesParentAndApp(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "save", Label: "Save"})
	w := newChain("root", "mid", "leaf")
	if _, err := r.Handle(nil, "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "app"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(w[0], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "root"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	unseal := r.Seal(w[1])
	// From below the seal nothing above resolves.
	if _, err := r.Run(context.Background(), w[2], "save", EmptyArgs()); err == nil {
		t.Fatal("sealed: expected unresolved from leaf")
	} else {
		var un UnresolvedError
		if !errors.As(err, &un) {
			t.Fatalf("sealed: want UnresolvedError, got %T", err)
		}
	}
	// The sealed scope's own handler still resolves.
	if _, err := r.Handle(w[1], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "mid"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if got := runMsg(t, r, w[2], "save", EmptyArgs()); got != "mid" {
		t.Fatalf("sealed own handler: got %q want mid", got)
	}
	// The sealed scope's own fallback still resolves.
	r2 := New()
	mustDeclare(t, r2, Action{ID: "x", Label: "X"})
	w2 := newChain("root", "mid", "leaf")
	r2.Seal(w2[1])
	r2.HandleFallback(w2[1], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		return Result{Message: "mid-fb"}, true, nil
	})
	if got := runMsg(t, r2, w2[2], "x", EmptyArgs()); got != "mid-fb" {
		t.Fatalf("sealed own fallback: got %q", got)
	}
	// Lifting the seal restores the parent.
	unseal()
	if got := runMsg(t, r, w[2], "save", EmptyArgs()); got != "mid" {
		t.Fatalf("after unseal leaf still sees mid: got %q", got)
	}
}

func TestFallbackOrder(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "save", Label: "Save"})
	w := newChain("root", "leaf")
	var order []string
	r.HandleFallback(w[1], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		order = append(order, "first")
		return Result{}, false, nil
	})
	r.HandleFallback(w[1], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		order = append(order, "second")
		return Result{Message: "second"}, true, nil
	})
	if got := runMsg(t, r, w[1], "save", EmptyArgs()); got != "second" {
		t.Fatalf("got %q want second", got)
	}
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("fallback order: %v", order)
	}
	// A nearer fallback wins over a farther bound handler.
	r2 := New()
	mustDeclare(t, r2, Action{ID: "save", Label: "Save"})
	w2 := newChain("root", "leaf")
	if _, err := r2.Handle(w2[0], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "root"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	r2.HandleFallback(w2[1], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		return Result{Message: "leaf-fb"}, true, nil
	})
	if got := runMsg(t, r2, w2[1], "save", EmptyArgs()); got != "leaf-fb" {
		t.Fatalf("nearer fallback: got %q", got)
	}
	// Application-wide fallback answers undeclared ids.
	r3 := New()
	w3 := newChain("root")
	r3.HandleFallback(nil, func(ctx context.Context, id string, a Args) (Result, bool, error) {
		if id == "unknown" {
			return Result{Message: "forwarded"}, true, nil
		}
		return Result{}, false, nil
	})
	if got := runMsg(t, r3, w3[0], "unknown", EmptyArgs()); got != "forwarded" {
		t.Fatalf("app fallback: got %q", got)
	}
}

func TestAvailableOrderAndCopies(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "b", Label: "B"})
	mustDeclare(t, r, Action{ID: "a", Label: "A"})
	mustDeclare(t, r, Action{ID: "c", Label: "C", Params: []Param{{Name: "x", Type: catalog.FieldString}}})
	w := newChain("root")
	mk := func(m string) Handler {
		return Handler{Run: func(ctx context.Context, a Args) (Result, error) {
			return Result{Message: m}, nil
		}}
	}
	if _, err := r.Handle(w[0], "c", mk("c")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Handle(w[0], "b", mk("b")); err != nil {
		t.Fatal(err)
	}
	got := r.Available(w[0])
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "c" {
		t.Fatalf("Available order: %v", got)
	}
	// Copies: mutating the result must not affect the registry.
	got[0].Label = "MUT"
	got[0].Params = append(got[0].Params, Param{Name: "zzz"})
	again := r.Available(w[0])
	if again[0].Label == "MUT" || len(again[0].Params) != 0 {
		t.Fatal("Available did not return copies")
	}
	// Disabled handlers are excluded.
	r2 := New()
	mustDeclare(t, r2, Action{ID: "on", Label: "On"})
	mustDeclare(t, r2, Action{ID: "off", Label: "Off"})
	w2 := newChain("root")
	if _, err := r2.Handle(w2[0], "on", mk("on")); err != nil {
		t.Fatal(err)
	}
	if _, err := r2.Handle(w2[0], "off", Handler{
		Run:     mk("off").Run,
		Enabled: func() bool { return false },
	}); err != nil {
		t.Fatal(err)
	}
	av := r2.Available(w2[0])
	if len(av) != 1 || av[0].ID != "on" {
		t.Fatalf("Available with disabled: %v", av)
	}
}

func TestDuplicateDeclaration(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "a", Label: "A"})
	if err := r.Declare(Action{ID: "a", Label: "A2"}); err == nil {
		t.Fatal("second declaration of same id should fail")
	}
}

func TestDeclareRejectsBadType(t *testing.T) {
	r := New()
	if err := r.Declare(Action{ID: "a", Label: "A", Params: []Param{{Name: "c", Type: catalog.FieldColor}}}); err == nil {
		t.Fatal("FieldColor param should be rejected")
	}
	if err := r.Declare(Action{ID: "b", Label: "B", Params: []Param{{Name: "f", Type: catalog.FieldFunc}}}); err == nil {
		t.Fatal("FieldFunc param should be rejected")
	}
}

func TestHandleUndeclaredIsError(t *testing.T) {
	r := New()
	w := newChain("root")
	if _, err := r.Handle(w[0], "nope", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{}, nil
	}}); err == nil {
		t.Fatal("Handle of undeclared id should error")
	}
	if _, err := r.Handle(nil, "nope", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{}, nil
	}}); err == nil {
		t.Fatal("app-wide Handle of undeclared id should error")
	}
}

func TestRunUnresolvedIsTyped(t *testing.T) {
	r := New()
	w := newChain("root")
	_, err := r.Run(context.Background(), w[0], "missing", EmptyArgs())
	var un UnresolvedError
	if !errors.As(err, &un) || un.ID != "missing" {
		t.Fatalf("want UnresolvedError{missing}, got %v", err)
	}
}

func TestParseArgs(t *testing.T) {
	strParam := func(name string, req bool) Param {
		return Param{Name: name, Type: catalog.FieldString, Required: req}
	}
	t.Run("positional", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{strParam("to", true), {Name: "n", Type: catalog.FieldInt}}}
		args, err := ParseArgs(a, "bob 3")
		if err != nil {
			t.Fatal(err)
		}
		if s, ok := args.String("to"); !ok || s != "bob" {
			t.Fatalf("to=%q,%v", s, ok)
		}
		if n, ok := args.Int("n"); !ok || n != 3 {
			t.Fatalf("n=%d,%v", n, ok)
		}
	})
	t.Run("quoted spaces", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{strParam("to", true), strParam("body", false)}}
		args, err := ParseArgs(a, `"bob smith" hello`)
		if err != nil {
			t.Fatal(err)
		}
		if s, _ := args.String("to"); s != "bob smith" {
			t.Fatalf("quoted: %q", s)
		}
	})
	t.Run("last string takes rest", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{strParam("cmd", true), strParam("rest", false)}}
		args, err := ParseArgs(a, "run a b c")
		if err != nil {
			t.Fatal(err)
		}
		if s, _ := args.String("rest"); s != "a b c" {
			t.Fatalf("rest=%q", s)
		}
	})
	t.Run("missing required", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{strParam("to", true)}}
		_, err := ParseArgs(a, "")
		if err == nil || !strings.Contains(err.Error(), `"to"`) {
			t.Fatalf("want error naming to, got %v", err)
		}
	})
	t.Run("bad int names param", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{{Name: "n", Type: catalog.FieldInt, Required: true}}}
		_, err := ParseArgs(a, "abc")
		if err == nil || !strings.Contains(err.Error(), `"n"`) {
			t.Fatalf("want error naming n, got %v", err)
		}
	})
	t.Run("bool and float", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{{Name: "flag", Type: catalog.FieldBool}, {Name: "x", Type: catalog.FieldFloat}}}
		args, err := ParseArgs(a, "true 1.5")
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := args.Bool("flag"); !b {
			t.Fatal("flag")
		}
		if f, _ := args.Float("x"); f != 1.5 {
			t.Fatalf("x=%v", f)
		}
	})
	t.Run("enum label", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{{Name: "mode", Type: catalog.FieldEnum, Options: func() []catalog.FieldOption {
			return []catalog.FieldOption{{Value: 1, Label: "Fast"}, {Value: 2, Label: "Slow"}}
		}}}}
		args, err := ParseArgs(a, "Fast")
		if err != nil {
			t.Fatal(err)
		}
		v, ok := args.Value("mode")
		if !ok || v != 1 {
			t.Fatalf("mode=%v,%v", v, ok)
		}
		if _, err := ParseArgs(a, "Medium"); err == nil {
			t.Fatal("invalid enum should fail")
		}
	})
	t.Run("too many without trailing string", func(t *testing.T) {
		a := Action{ID: "m", Params: []Param{{Name: "n", Type: catalog.FieldInt}}}
		if _, err := ParseArgs(a, "1 2"); err == nil {
			t.Fatal("expected too-many error")
		}
	})
}

func TestChordString(t *testing.T) {
	c := Chord{Key: core.KeyS, Mods: core.ModCtrl | core.ModShift}
	if got := c.String(); got != "Ctrl+Shift+S" {
		t.Fatalf("got %q", got)
	}
	if got := (Chord{Key: core.KeyF5}).String(); got != "F5" {
		t.Fatalf("F5: %q", got)
	}
	if got := (Chord{Key: core.KeyEnter, Mods: core.ModCtrl}).String(); got != "Ctrl+Enter" {
		t.Fatalf("Ctrl+Enter: %q", got)
	}
}

func TestHandleKey(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "save", Label: "Save"})
	mustDeclare(t, r, Action{ID: "rename", Label: "Rename", Params: []Param{{Name: "to", Type: catalog.FieldString, Required: true}}})
	w := newChain("root", "leaf")
	ran := 0
	if _, err := r.Handle(w[1], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		ran++
		return Result{Message: "saved"}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(Chord{Key: core.KeyS, Mods: core.ModCtrl}, "save"); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(Chord{Key: core.KeyR, Mods: core.ModCtrl}, "rename"); err != nil {
		t.Fatal(err)
	}
	if c, ok := r.ChordFor("save"); !ok || c.Key != core.KeyS {
		t.Fatalf("ChordFor: %v %v", c, ok)
	}
	ev := &core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl}
	if !r.HandleKey(ev, w[1]) {
		t.Fatal("HandleKey should run save")
	}
	if ran != 1 {
		t.Fatalf("ran=%d", ran)
	}
	// Required parameter blocks HandleKey.
	if r.HandleKey(&core.KeyEvent{Key: core.KeyR, Modifiers: core.ModCtrl}, w[1]) {
		t.Fatal("HandleKey must not run an action with a required param")
	}
	// Unbound chord.
	if r.HandleKey(&core.KeyEvent{Key: core.KeyQ, Modifiers: core.ModCtrl}, w[1]) {
		t.Fatal("unbound chord should report false")
	}
}

func TestSubscribeChanged(t *testing.T) {
	r := New()
	fires := 0
	unsub := r.SubscribeChanged(func() { fires++ })
	mustDeclare(t, r, Action{ID: "a", Label: "A"})
	if fires < 1 {
		t.Fatal("Declare should fire")
	}
	n := fires
	w := newChain("root")
	remove, err := r.Handle(w[0], "a", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if fires == n {
		t.Fatal("Handle should fire")
	}
	n = fires
	remove()
	if fires == n {
		t.Fatal("Handle remove should fire")
	}
	n = fires
	unseal := r.Seal(w[0])
	if fires == n {
		t.Fatal("Seal should fire")
	}
	n = fires
	unseal()
	if fires == n {
		t.Fatal("Seal remove should fire")
	}
	n = fires
	rmFb := r.HandleFallback(w[0], func(ctx context.Context, id string, a Args) (Result, bool, error) {
		return Result{}, false, nil
	})
	if fires == n {
		t.Fatal("HandleFallback should fire")
	}
	n = fires
	rmFb()
	if fires == n {
		t.Fatal("Fallback remove should fire")
	}
	n = fires
	if err := r.Bind(Chord{Key: core.KeyS, Mods: core.ModCtrl}, "a"); err != nil {
		t.Fatal(err)
	}
	if fires == n {
		t.Fatal("Bind should fire")
	}
	n = fires
	r.Unbind(Chord{Key: core.KeyS, Mods: core.ModCtrl})
	if fires == n {
		t.Fatal("Unbind should fire")
	}
	n = fires
	unsub()
	mustDeclare(t, r, Action{ID: "b", Label: "B"})
	if fires != n {
		t.Fatal("unsubscribed listener fired")
	}
}

func TestRemoveHandler(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "a", Label: "A"})
	w := newChain("root")
	remove, err := r.Handle(w[0], "a", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
		return Result{Message: "x"}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	remove()
	if _, err := r.Run(context.Background(), w[0], "a", EmptyArgs()); err == nil {
		t.Fatal("removed handler should not resolve")
	}
}

func TestBindReplaces(t *testing.T) {
	r := New()
	mustDeclare(t, r, Action{ID: "a", Label: "A"})
	mustDeclare(t, r, Action{ID: "b", Label: "B"})
	c := Chord{Key: core.KeyS, Mods: core.ModCtrl}
	if err := r.Bind(c, "a"); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(c, "b"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.ChordFor("a"); ok {
		t.Fatal("rebinding chord should move it off a")
	}
	if got, ok := r.ChordFor("b"); !ok || got != c {
		t.Fatalf("ChordFor b: %v %v", got, ok)
	}
}
