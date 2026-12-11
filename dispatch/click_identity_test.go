package dispatch_test

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func newClickLeaf(id string, bounds render.Rect, onClick func()) *testutil.FakeLeaf {
	l := testutil.NewFakeLeaf(id, bounds.W, bounds.H)
	l.Layout(bounds)
	l.OnClick = func(*core.MouseEvent) { onClick() }
	return l
}

// TestClick_SurvivesTargetChangeUnderStationaryCursor is the single-click
// analogue of TestDoubleClick_SurvivesTargetRecreation. When the widget under a
// STATIONARY cursor changes between mouse-down and mouse-up — an inspector
// header refresh that nudges its gear, a list rebuilding its rows — a hit-test
// at release resolves to a different widget than the one pressed. The click must
// still fire on the widget that was pressed (downTarget), because the cursor
// never moved: the user pressed and released in place. Requiring
// downTarget == upTarget silently dropped these clicks ("the gear does nothing").
func TestClick_SurvivesTargetChangeUnderStationaryCursor(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	bounds := render.Rect{X: 0, Y: 0, W: 100, H: 40}
	pressedClicks, intruderClicks := 0, 0
	root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
	root.SetBounds(bounds)
	root.child = newClickLeaf("gear", bounds, func() { pressedClicks++ })

	p := render.ScreenPoint{X: 50, Y: 20}
	now := time.Now()
	d.SimulateMouseDown(root, core.MouseButtonLeft, p, 0, now)

	// Between down and up, a different widget slides under the (unmoved) cursor.
	root.child = newClickLeaf("intruder", bounds, func() { intruderClicks++ })

	d.SimulateMouseUp(root, core.MouseButtonLeft, p, 0, now)

	if pressedClicks != 1 {
		t.Fatalf("click on the pressed widget: want 1, got %d", pressedClicks)
	}
	if intruderClicks != 0 {
		t.Fatalf("the widget that slid under the cursor must NOT receive the click, got %d", intruderClicks)
	}
}

// TestClick_CancelledByDragOff proves drag-off-to-cancel survives: pressing a
// widget and releasing away from it — off the widget AND past the radius — is a
// drag, not a click, and fires nothing.
func TestClick_CancelledByDragOff(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	clicks := 0
	root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	root.child = newClickLeaf("button", render.Rect{X: 0, Y: 0, W: 100, H: 40}, func() { clicks++ })

	down := render.ScreenPoint{X: 50, Y: 20} // on the button
	up := render.ScreenPoint{X: 250, Y: 300} // slid off it entirely
	now := time.Now()
	d.SimulateMouseDown(root, core.MouseButtonLeft, down, 0, now)
	d.SimulateMouseUp(root, core.MouseButtonLeft, up, 0, now)

	if clicks != 0 {
		t.Fatalf("press then release off the widget must cancel the click, got %d", clicks)
	}
}

// TestClick_HandDriftInsideTargetFires is the regression for "I click the gear
// in the inspector and it rarely opens the first time — I have to click until I
// get lucky". A hand drifts a few pixels between press and release; the cursor
// and widget bounds are in PHYSICAL pixels, so on a high-DPI display that drift
// is double what the user perceives. Press and release both landing on the
// control IS a click, whatever the travel between them — the desktop rule.
func TestClick_HandDriftInsideTargetFires(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	clicks := 0
	root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	// A 36px icon button — the inspector header's gear.
	root.child = newClickLeaf("gear", render.Rect{X: 100, Y: 100, W: 36, H: 36}, func() { clicks++ })

	down := render.ScreenPoint{X: 118, Y: 118} // dead centre
	up := render.ScreenPoint{X: 126, Y: 122}   // drifted 8px, still on the gear
	now := time.Now()
	d.SimulateMouseDown(root, core.MouseButtonLeft, down, 0, now)
	d.SimulateMouseUp(root, core.MouseButtonLeft, up, 0, now)

	if clicks != 1 {
		t.Fatalf("press and release both on the gear: want 1 click, got %d", clicks)
	}
}

// TestClick_InPlaceFires is the baseline: press and release on the same spot and
// the same widget fires exactly one click.
func TestClick_InPlaceFires(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	bounds := render.Rect{X: 0, Y: 0, W: 100, H: 40}
	clicks := 0
	root := &swapContainer{BaseWidget: core.NewBaseWidget("root")}
	root.SetBounds(bounds)
	root.child = newClickLeaf("body", bounds, func() { clicks++ })

	p := render.ScreenPoint{X: 50, Y: 20}
	now := time.Now()
	d.SimulateMouseDown(root, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(root, core.MouseButtonLeft, p, 0, now)

	if clicks != 1 {
		t.Fatalf("in-place press+release: want 1 click, got %d", clicks)
	}
}
