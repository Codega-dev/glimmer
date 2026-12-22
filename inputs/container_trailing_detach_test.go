package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/theme"
)

// TestContainerTrailingSurvivesReattach verifies the pinned trailing widget
// stays last across row binds and reloads without being unmounted, and that
// replacing it still unmounts the old widget exactly once.
func TestContainerTrailingSurvivesReattach(t *testing.T) {
	c := NewContainer("cards")
	t.Cleanup(func() { theme.SetTheme(theme.Active()) }) // compacts cancelled hooks
	trail := core.NewBaseWidget("composer")
	trailUnmounted := 0
	trail.OnUnmount = func() { trailUnmounted++ }
	before := theme.LiveThemeChangeHooks()
	trail.AddUnmountCancel(theme.SubscribeThemeChange(func() {}))
	bound := theme.LiveThemeChangeHooks()
	if bound <= before {
		t.Fatal("trailing theme hook not registered — the test would prove nothing")
	}

	c.SetTrailing(trail)
	src := &fakeRowSource{rows: makeRows(3)}
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))

	last := func(where string) core.Widget {
		t.Helper()
		kids := c.Children()
		if len(kids) != 4 {
			t.Fatalf("%s: children = %d, want 4 (3 rows + trailing)", where, len(kids))
		}
		return kids[len(kids)-1]
	}
	if got := last("after bind"); got != trail {
		t.Fatalf("after bind last child = %s, want trailing composer", got.ID())
	}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
	if got := last("after reload"); got != trail {
		t.Fatalf("after reload last child = %s, want trailing composer", got.ID())
	}
	if trailUnmounted != 0 {
		t.Fatalf("trailing unmounted %d times during bind/reload, want 0", trailUnmounted)
	}
	if got := theme.LiveThemeChangeHooks(); got != bound {
		t.Fatalf("trailing theme hook cancelled (%d -> %d)", bound, got)
	}

	// Manual mode: adding a row after SetTrailing and re-pinning moves the
	// trailing widget last without unmounting it either.
	manual := NewContainer("manual")
	mTrail := core.NewBaseWidget("manual-composer")
	mUnmounted := 0
	mTrail.OnUnmount = func() { mUnmounted++ }
	manual.SetTrailing(mTrail)
	manual.AddChild(core.NewBaseWidget("row"))
	manual.SetTrailing(mTrail)
	kids := manual.Children()
	if len(kids) != 2 || kids[1] != mTrail {
		t.Fatalf("manual reattach children = %v, want [row trailing]", kids)
	}
	if mUnmounted != 0 {
		t.Fatalf("manual trailing unmounted %d times on reattach, want 0", mUnmounted)
	}

	next := core.NewBaseWidget("next")
	nextUnmounted := 0
	next.OnUnmount = func() { nextUnmounted++ }
	c.SetTrailing(next)
	if trailUnmounted != 1 {
		t.Fatalf("replaced trailing unmounted %d times, want 1", trailUnmounted)
	}
	if nextUnmounted != 0 {
		t.Fatalf("replacement trailing unmounted %d times, want 0", nextUnmounted)
	}
	if got := last("after replace"); got != next {
		t.Fatalf("after replace last child = %s, want next", got.ID())
	}
	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Fatalf("old trailing theme hook still live after replace: %d, want %d", got, before)
	}
}
