package action

import (
	"context"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestChordPrimary_FiresOnPlatformKey(t *testing.T) {
	cases := []struct {
		name     string
		platform core.Platform
		primary  core.Modifiers
		other    core.Modifiers
	}{
		{"mac", core.PlatformMac, core.ModMeta, core.ModCtrl},
		{"other", core.PlatformOther, core.ModCtrl, core.ModMeta},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(tc.platform))
			r := New()
			mustDeclare(t, r, Action{ID: "save", Label: "Save"})
			w := newChain("root")
			ran := 0
			if _, err := r.Handle(w[0], "save", Handler{Run: func(ctx context.Context, a Args) (Result, error) {
				ran++
				return Result{Message: "saved"}, nil
			}}); err != nil {
				t.Fatal(err)
			}
			if err := r.Bind(Chord{Key: core.KeyS, Mods: core.ModPrimary}, "save"); err != nil {
				t.Fatal(err)
			}
			if r.HandleKey(&core.KeyEvent{Key: core.KeyS, Modifiers: tc.other}, w[0]) {
				t.Fatal("the non-primary key must not fire a ModPrimary chord")
			}
			if !r.HandleKey(&core.KeyEvent{Key: core.KeyS, Modifiers: tc.primary}, w[0]) {
				t.Fatal("the platform primary key must fire a ModPrimary chord")
			}
			if ran != 1 {
				t.Fatalf("ran=%d, want 1", ran)
			}
			if r.HandleKey(&core.KeyEvent{Key: core.KeyS, Modifiers: tc.primary | core.ModShift}, w[0]) {
				t.Fatal("primary+Shift must not fire a ModPrimary chord")
			}
			if r.HandleKey(&core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl | core.ModShift}, w[0]) {
				t.Fatal("Ctrl+Shift must never fire a ModPrimary chord")
			}
			if ran != 1 {
				t.Fatalf("ran=%d after non-matching chords, want 1", ran)
			}
		})
	}
}

func TestChordPrimary_ExactChordWins(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	r := New()
	mustDeclare(t, r, Action{ID: "ctrl", Label: "Ctrl"})
	mustDeclare(t, r, Action{ID: "cmd", Label: "Cmd"})
	w := newChain("root")
	ran := map[string]int{}
	for _, id := range []string{"ctrl", "cmd"} {
		id := id
		if _, err := r.Handle(w[0], id, Handler{Run: func(ctx context.Context, a Args) (Result, error) {
			ran[id]++
			return Result{Message: id}, nil
		}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Bind(Chord{Key: core.KeyK, Mods: core.ModCtrl}, "ctrl"); err != nil {
		t.Fatal(err)
	}
	if err := r.Bind(Chord{Key: core.KeyK, Mods: core.ModPrimary}, "cmd"); err != nil {
		t.Fatal(err)
	}
	if !r.HandleKey(&core.KeyEvent{Key: core.KeyK, Modifiers: core.ModCtrl}, w[0]) {
		t.Fatal("Ctrl+K must run the exact Ctrl binding")
	}
	if !r.HandleKey(&core.KeyEvent{Key: core.KeyK, Modifiers: core.ModMeta}, w[0]) {
		t.Fatal("Cmd+K must run the ModPrimary binding")
	}
	if ran["ctrl"] != 1 || ran["cmd"] != 1 {
		t.Fatalf("ran=%v, want one run of each", ran)
	}
}

func TestRegistryBound(t *testing.T) {
	t.Run("other", func(t *testing.T) {
		t.Cleanup(core.SetPlatformForTest(core.PlatformOther))
		r := New()
		if err := r.Bind(Chord{Key: core.KeyS, Mods: core.ModPrimary}, "save"); err != nil {
			t.Fatal(err)
		}
		if err := r.Bind(Chord{Key: core.KeyC, Mods: core.ModCtrl}, "copy"); err != nil {
			t.Fatal(err)
		}
		if err := r.Bind(Chord{Key: core.KeyF5}, "refresh"); err != nil {
			t.Fatal(err)
		}
		if !r.Bound(core.KeyC, core.ModCtrl) {
			t.Fatal("bound exact chord should report true")
		}
		if !r.Bound(core.KeyS, core.ModCtrl) {
			t.Fatal("Ctrl against a ModPrimary chord should report true")
		}
		if r.Bound(core.KeyS, core.ModMeta) {
			t.Fatal("Meta against a ModPrimary chord should report false off a Mac")
		}
		if !r.Bound(core.KeyF5, 0) {
			t.Fatal("F5 with no modifier should report true")
		}
		if r.Bound(core.KeyQ, core.ModCtrl) {
			t.Fatal("unbound chord should report false")
		}
		if r.Bound(core.KeyC, core.ModCtrl|core.ModShift) {
			t.Fatal("chord with an extra modifier should report false")
		}
		var nilReg *Registry
		if nilReg.Bound(core.KeyF5, 0) {
			t.Fatal("nil registry should report false")
		}
	})
	t.Run("mac", func(t *testing.T) {
		t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
		r := New()
		if err := r.Bind(Chord{Key: core.KeyS, Mods: core.ModPrimary}, "save"); err != nil {
			t.Fatal(err)
		}
		if err := r.Bind(Chord{Key: core.KeyC, Mods: core.ModCtrl}, "copy"); err != nil {
			t.Fatal(err)
		}
		if !r.Bound(core.KeyS, core.ModMeta) {
			t.Fatal("Cmd against a ModPrimary chord should report true on a Mac")
		}
		if r.Bound(core.KeyS, core.ModCtrl) {
			t.Fatal("Ctrl against a ModPrimary chord should report false on a Mac")
		}
		if !r.Bound(core.KeyC, core.ModCtrl) {
			t.Fatal("bound exact Ctrl chord should still report true on a Mac")
		}
	})
}
