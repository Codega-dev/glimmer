package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestFireUnmount_RemoveChild verifies RemoveChild fires OnUnmount down the
// whole removed subtree, so a detached widget can release resources (stop a
// goroutine, close a handle) without the caller remembering to tear it down.
func TestFireUnmount_RemoveChild(t *testing.T) {
	parent := NewBaseWidget("p")
	child := NewBaseWidget("c")
	grand := NewBaseWidget("g")
	child.AddChild(grand)
	parent.AddChild(child)

	var got []string
	child.OnUnmount = func() { got = append(got, "child") }
	grand.OnUnmount = func() { got = append(got, "grand") }

	parent.RemoveChild(child)
	if len(got) != 2 {
		t.Fatalf("RemoveChild should unmount the whole detached subtree; got %v", got)
	}
}

// TestFireDisappear_Symmetric verifies OnDisappear fires as the counterpart to
// OnAppear, so a widget can pause transient work when hidden and resume on show.
func TestFireDisappear_Symmetric(t *testing.T) {
	root := NewBaseWidget("r")
	child := NewBaseWidget("c")
	root.AddChild(child)

	appeared, disappeared := false, false
	child.OnAppear = func() { appeared = true }
	child.OnDisappear = func() { disappeared = true }

	FireAppear(root)
	FireDisappear(root)
	if !appeared || !disappeared {
		t.Fatalf("appear=%v disappear=%v, want both true (symmetric signals)", appeared, disappeared)
	}
}

// TestRemoveChild_StopsThemeHookReResolving is the regression for a widget
// (e.g. a Button-style control) that subscribes a theme-change hook via
// AddUnmountCancel in its constructor, the way most widgets now do: once it
// is permanently removed from the tree, RemoveChild's FireUnmount must cancel
// that subscription so a later SetTheme does not keep re-resolving — and
// keep the removed widget reachable — forever.
func TestRemoveChild_StopsThemeHookReResolving(t *testing.T) {
	parent := NewBaseWidget("p")
	child := NewBaseWidget("c")
	parent.AddChild(child)

	calls := 0
	child.AddUnmountCancel(theme.SubscribeThemeChange(func() { calls++ }))

	theme.SetTheme(&theme.Theme{})
	if calls != 1 {
		t.Fatalf("hook fired %d times before removal, want 1", calls)
	}

	parent.RemoveChild(child)

	theme.SetTheme(&theme.Theme{})
	if calls != 1 {
		t.Fatalf("hook fired %d times after RemoveChild, want still 1 (not re-resolved)", calls)
	}
}
