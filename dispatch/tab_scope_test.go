package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestTabStaysInsideOpenDialog verifies that Tab/Shift+Tab stay inside the
// tree the focused widget belongs to: a detached overlay tree (a shown
// dialog's content) does not leak focus to the page behind it.
func TestTabStaysInsideOpenDialog(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := core.NewBaseWidget("root")
	pageA := testutil.NewFakeLeaf("pageA", 60, 20)
	pageA.Base().Focusable = true
	pageB := testutil.NewFakeLeaf("pageB", 60, 20)
	pageB.Base().Focusable = true
	root.AddChild(pageA)
	root.AddChild(pageB)

	// Detached overlay tree (a shown dialog is parented to nil).
	overlay := core.NewBaseWidget("overlay")
	ovA := testutil.NewFakeLeaf("ovA", 60, 20)
	ovA.Base().Focusable = true
	ovB := testutil.NewFakeLeaf("ovB", 60, 20)
	ovB.Base().Focusable = true
	overlay.AddChild(ovA)
	overlay.AddChild(ovB)
	// detached: leave Parent nil

	d.SetFocus(ovA)

	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != ovB {
		t.Fatalf("Tab focused %v, want ovB", idOf(d.Focused()))
	}
	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != ovA {
		t.Fatalf("Tab (wrap) focused %v, want ovA", idOf(d.Focused()))
	}
	// Shift+Tab reverses.
	d.SimulateKeyDown(root, core.KeyTab, core.ModShift)
	if d.Focused() != ovB {
		t.Fatalf("Shift+Tab focused %v, want ovB", idOf(d.Focused()))
	}

	// Page widgets must never be reached.
	for i := 0; i < 5; i++ {
		d.SimulateKeyDown(root, core.KeyTab, 0)
		if d.Focused() == pageA || d.Focused() == pageB {
			t.Fatalf("Tab escaped to page widget %v", idOf(d.Focused()))
		}
	}
}
