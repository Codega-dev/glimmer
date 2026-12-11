package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// These are the regressions for containers whose unmount skipped a widget
// they own. The skipped widget kept its theme-change hook, the hook kept the
// widget, and the widget's parent pointer kept the container and everything
// above it: garnish's app shell holds ten TabViews and five Trees, and no
// shell was ever freed after it was unmounted.
//
// The rule (docs/kb/core-widget-model.md): a widget that keeps children in
// its own fields makes subtree walks reach every one of them.

// TestTabView_UnmountReachesItsTabGroup: the rail is a ButtonGroup the
// TabView owns. AllChildren used to hand walkers the group's buttons and not
// the group, so the group itself was never unmounted.
func TestTabView_UnmountReachesItsTabGroup(t *testing.T) {
	before := theme.LiveThemeChangeHooks()
	tv := NewTabView("tv")
	tv.AddTab("One", NewLabel("p1", "one"))
	tv.AddTab("Two", NewLabel("p2", "two"))
	if theme.LiveThemeChangeHooks() == before {
		t.Fatal("building a TabView registered no theme hook — the test would prove nothing")
	}

	found := false
	for _, c := range tv.AllChildren() {
		if c == core.Widget(tv.group) {
			found = true
		}
	}
	if !found {
		t.Error("AllChildren does not list the tab group the TabView owns")
	}
	// Walkers still reach the tab buttons, now through the group.
	for _, b := range tv.group.Children() {
		if core.FindByID(tv, b.ID()) == nil {
			t.Errorf("FindByID no longer reaches tab button %q", b.ID())
		}
	}

	core.FireUnmount(tv)
	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Errorf("unmounting the TabView left %d theme hook(s) registered", got-before)
	}
}

// TestTree_UnmountReachesWhatItHides: Children lists only what the dispatcher
// should route to, so the trailing action group of a band with no room for it
// (an unlaid-out tree, here) is left out. The Tree had no AllChildren, so
// unmount stopped at Children and never reached it.
func TestTree_UnmountReachesWhatItHides(t *testing.T) {
	before := theme.LiveThemeChangeHooks()
	tt := NewTree("tree")
	g := tt.trailingGroupFor()
	if theme.LiveThemeChangeHooks() == before {
		t.Fatal("building the trailing group registered no theme hook — the test would prove nothing")
	}
	for _, c := range tt.Children() {
		if c == core.Widget(g) {
			t.Fatal("the trailing group is in Children on an unlaid-out tree — the test would prove nothing")
		}
	}

	found := false
	for _, c := range tt.AllChildren() {
		if c == core.Widget(g) {
			found = true
		}
	}
	if !found {
		t.Error("AllChildren does not list the trailing group the Tree owns")
	}

	core.FireUnmount(tt)
	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Errorf("unmounting the Tree left %d theme hook(s) registered", got-before)
	}
}
