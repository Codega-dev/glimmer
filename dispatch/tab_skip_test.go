package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestTabOrder_SkipsLabels verifies that selectable labels stay out of the
// Tab cycle: text on screen is copyable after click-focus, but tabbing
// through every caption would stall keyboard navigation. Clearing
// SkipTabStop opts back into the order.
func TestTabOrder_SkipsLabels(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := core.NewBaseWidget("root")
	first := testutil.NewFakeLeaf("first", 60, 20)
	first.Base().Focusable = true
	middle := testutil.NewFakeLeaf("middle", 60, 20)
	middle.Base().Focusable = true
	middle.Base().SkipTabStop = true
	last := testutil.NewFakeLeaf("last", 60, 20)
	last.Base().Focusable = true
	root.AddChild(first)
	root.AddChild(middle)
	root.AddChild(last)

	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != first {
		t.Fatalf("first Tab focused %v, want first", idOf(d.Focused()))
	}
	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != last {
		t.Fatalf("second Tab focused %v, want last past the skipped leaf", idOf(d.Focused()))
	}

	middle.Base().SkipTabStop = false
	d.SetFocus(nil)
	d.SimulateKeyDown(root, core.KeyTab, 0)
	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != middle {
		t.Fatalf("leaf without SkipTabStop should join the order, focused %v", idOf(d.Focused()))
	}
}

func idOf(w core.Widget) string {
	if w == nil {
		return "<nil>"
	}
	return w.ID()
}
