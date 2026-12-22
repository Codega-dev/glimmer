package core

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestClearChildrenUnmounts verifies ClearChildren is terminal: every dropped
// child gets OnUnmount in child order, loses its parent link, and stops
// re-resolving theme color bindings.
func TestClearChildrenUnmounts(t *testing.T) {
	parent := NewBaseWidget("p")
	var kids []*BaseWidget
	var unmounted []string
	for _, id := range []string{"a", "b", "c"} {
		id := id
		w := NewBaseWidget(id)
		w.OnUnmount = func() { unmounted = append(unmounted, id) }
		parent.AddChild(w)
		kids = append(kids, w)
	}
	t.Cleanup(func() { theme.SetTheme(theme.Active()) })
	before := theme.LiveThemeChangeHooks()
	kids[0].BindColor(func(color.RGBA) {}, theme.EncodeColorRef(theme.ThemePaletteName, "Primary"))
	if theme.LiveThemeChangeHooks() <= before {
		t.Fatal("BindColor registered no theme hook — the test would prove nothing")
	}

	parent.ClearChildren()

	if len(unmounted) != 3 || unmounted[0] != "a" || unmounted[1] != "b" || unmounted[2] != "c" {
		t.Fatalf("OnUnmount calls = %v, want [a b c]", unmounted)
	}
	for _, w := range kids {
		if w.Parent() != nil {
			t.Errorf("child %s still parented to %v after ClearChildren", w.ID(), w.Parent())
		}
	}
	if got := len(parent.Children()); got != 0 {
		t.Errorf("children = %d after ClearChildren, want 0", got)
	}
	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Errorf("theme hooks = %d after ClearChildren, want %d (binding not cancelled)", got, before)
	}
}

// TestSetChildrenUnmountsLeavers verifies SetChildren keeps a child present in
// both slices mounted and unmounts a child that only appeared in the old slice
// exactly once.
func TestSetChildrenUnmountsLeavers(t *testing.T) {
	parent := NewBaseWidget("p")
	keep := NewBaseWidget("keep")
	leave := NewBaseWidget("leave")
	add := NewBaseWidget("add")
	// Pre-attach both to the parent and also count unmount calls.
	parent.AddChild(keep)
	parent.AddChild(leave)
	keepUnmounted, leaveUnmounted := 0, 0
	keep.OnUnmount = func() { keepUnmounted++ }
	leave.OnUnmount = func() { leaveUnmounted++ }

	parent.SetChildren([]Widget{keep, add})

	if keepUnmounted != 0 {
		t.Errorf("child in both slices was unmounted %d times, want 0", keepUnmounted)
	}
	if leaveUnmounted != 1 {
		t.Errorf("leaving child was unmounted %d times, want 1", leaveUnmounted)
	}
	if leave.Parent() != nil {
		t.Errorf("leaving child parent = %v, want nil", leave.Parent())
	}
	got := parent.Children()
	if len(got) != 2 || got[0] != keep || got[1] != add {
		t.Fatalf("children = %v, want [keep add]", got)
	}
	if keep.Parent() != parent || add.Parent() != parent {
		t.Errorf("kept/added parents = %v/%v, want parent", keep.Parent(), add.Parent())
	}
}

// TestDetachChildKeepsWidgetMounted verifies DetachChild moves a widget without
// firing FireUnmount, so re-attaching it under another parent keeps its
// OnUnmount silent and its color binding live.
func TestDetachChildKeepsWidgetMounted(t *testing.T) {
	a := NewBaseWidget("a")
	b := NewBaseWidget("b")
	w := NewBaseWidget("w")
	unmounted := 0
	w.OnUnmount = func() { unmounted++ }
	a.AddChild(w)

	before := theme.LiveThemeChangeHooks()
	w.BindColor(func(color.RGBA) {}, theme.EncodeColorRef(theme.ThemePaletteName, "Primary"))
	bound := theme.LiveThemeChangeHooks()
	if bound <= before {
		t.Fatal("BindColor registered no theme hook — the test would prove nothing")
	}
	t.Cleanup(func() { theme.SetTheme(theme.Active()) }) // compacts after cancel
	t.Cleanup(func() { FireUnmount(w) })

	a.DetachChild(w)
	if w.Parent() != nil {
		t.Fatalf("parent after DetachChild = %v, want nil", w.Parent())
	}
	if got := len(a.Children()); got != 0 {
		t.Fatalf("old parent children = %d, want 0", got)
	}

	b.AddChild(w)
	if w.Parent() != b {
		t.Fatalf("new parent = %v, want b", w.Parent())
	}
	if unmounted != 0 {
		t.Fatalf("OnUnmount ran %d times on detach+re-attach, want 0", unmounted)
	}
	if got := theme.LiveThemeChangeHooks(); got != bound {
		t.Fatalf("theme hooks %d after detach+re-attach, want still %d (binding cancelled)", got, bound)
	}
}
