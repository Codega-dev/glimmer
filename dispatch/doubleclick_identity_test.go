package dispatch_test

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// swapContainer is a root holding a single, replaceable child — a stand-in for
// any list/tree that rebuilds its row/cell widgets between clicks.
type swapContainer struct {
	*core.BaseWidget
	child core.Widget
}

func (c *swapContainer) Children() []core.Widget { return []core.Widget{c.child} }

func newLeaf(id string, bounds render.Rect, onDbl func()) *testutil.FakeLeaf {
	l := testutil.NewFakeLeaf(id, bounds.W, bounds.H)
	l.Layout(bounds)
	l.OnDoubleClick = func(*core.MouseEvent) { onDbl() }
	return l
}

// TestDoubleClick_SurvivesTargetRecreation is the general regression test for
// "clicking sometimes does nothing": when the widget under the cursor is
// recreated between the two clicks of a double-click (a background refresh /
// data reload / virtualized recycle), the fresh instance keeps its stable ID,
// so the dispatcher still pairs the two clicks into a double-click.
func TestDoubleClick_SurvivesTargetRecreation(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	bounds := render.Rect{X: 0, Y: 0, W: 100, H: 40}
	dbl := 0
	root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
	root.SetBounds(bounds)
	root.child = newLeaf("row-a", bounds, func() { dbl++ })

	p := render.ScreenPoint{X: 50, Y: 20}
	now := time.Now()
	d.SimulateMouseDown(root, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(root, core.MouseButtonLeft, p, 0, now)

	// Recreate the row in place — same ID, new pointer — as a refresh would.
	root.child = newLeaf("row-a", bounds, func() { dbl++ })

	now = now.Add(120 * time.Millisecond)
	d.SimulateMouseDown(root, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(root, core.MouseButtonLeft, p, 0, now)

	if dbl != 1 {
		t.Fatalf("double-click across a recreated (same-id) target: want 1, got %d", dbl)
	}
}

// TestDoubleClick_PositionGuards proves the "same target" guarantee is now
// positional: two clicks that land more than doubleClickRadius apart, or more
// than doubleClickWindow apart in time, do NOT pair — even on the very same
// widget. The radius is what keeps a double-click on one row/control instead of
// bleeding across neighbours.
func TestDoubleClick_PositionGuards(t *testing.T) {
	bounds := render.Rect{X: 0, Y: 0, W: 400, H: 400}

	run := func(secondPos render.ScreenPoint, gap time.Duration) int {
		d := dispatch.NewDispatcher()
		prev := dispatch.SetActiveDispatcher(d)
		defer dispatch.SetActiveDispatcher(prev)

		dbl := 0
		root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
		root.SetBounds(bounds)
		root.child = newLeaf("body", bounds, func() { dbl++ })

		first := render.ScreenPoint{X: 50, Y: 50}
		now := time.Now()
		d.SimulateMouseDown(root, core.MouseButtonLeft, first, 0, now)
		d.SimulateMouseUp(root, core.MouseButtonLeft, first, 0, now)
		now = now.Add(gap)
		d.SimulateMouseDown(root, core.MouseButtonLeft, secondPos, 0, now)
		d.SimulateMouseUp(root, core.MouseButtonLeft, secondPos, 0, now)
		return dbl
	}

	if got := run(render.ScreenPoint{X: 50, Y: 50}, 120*time.Millisecond); got != 1 {
		t.Fatalf("same spot within window: want 1 double-click, got %d", got)
	}
	if got := run(render.ScreenPoint{X: 90, Y: 50}, 120*time.Millisecond); got != 0 {
		t.Fatalf("second click 40px away must not pair, got %d", got)
	}
	if got := run(render.ScreenPoint{X: 50, Y: 50}, 500*time.Millisecond); got != 0 {
		t.Fatalf("second click after the window must not pair, got %d", got)
	}
}
