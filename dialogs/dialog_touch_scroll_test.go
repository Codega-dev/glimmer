package dialogs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func newDialogTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	d.AttachOverlayLayer(overlay.NewLayer())
	return d, si
}

func useLightThemeExt(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func dialogTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

func TestDialogBodySwipeScrolls(t *testing.T) {
	useLightThemeExt(t)

	t.Run("swipe moves dialog body", func(t *testing.T) {
		disp, si := newDialogTouchEnv(t)
		page := inputs.NewContainer("page-container")
		page.SetVariant(theme.ContainerPlain)
		page.OverflowX = inputs.OverflowVisible
		page.OverflowY = inputs.OverflowAuto
		page.AddChild(testutil.NewFakeLeaf("page-content", 100, 400))

		dlg := dialogs.NewDialog("dlg")
		dlg.SetContent(testutil.NewFakeLeaf("dialog-content", 100, 400))
		dlg.Show(240, 200)

		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 170},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 50},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		pts := dialogTouchPoints(g)
		observe := func(frame testutil.Frame) {
			testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		}
		for _, p := range testutil.RunGesture(t, page, 240, 200, g, observe, disp, si) {
			t.Error(p)
		}
		_, y := dlg.ScrollOffset()
		if y != 120 {
			t.Fatalf("dialog scroll offset y after swipe = %d, want 120", y)
		}
	})

	t.Run("swipe past end does not scroll page", func(t *testing.T) {
		disp, si := newDialogTouchEnv(t)
		page := inputs.NewContainer("page-container")
		page.SetVariant(theme.ContainerPlain)
		page.OverflowX = inputs.OverflowVisible
		page.OverflowY = inputs.OverflowAuto
		page.AddChild(testutil.NewFakeLeaf("page-content", 100, 400))

		dlg := dialogs.NewDialog("dlg")
		dlg.SetContent(testutil.NewFakeLeaf("dialog-content", 100, 400))
		dlg.Show(240, 200)

		beforeX, beforeY := page.ScrollOffset()
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 170},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: -200},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		pts := dialogTouchPoints(g)
		observe := func(frame testutil.Frame) {
			testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		}
		for _, p := range testutil.RunGesture(t, page, 240, 200, g, observe, disp, si) {
			t.Error(p)
		}
		afterX, afterY := page.ScrollOffset()
		if afterX != beforeX || afterY != beforeY {
			t.Fatalf("page scroll changed from (%d,%d) to (%d,%d), want unchanged", beforeX, beforeY, afterX, afterY)
		}
	})
}
