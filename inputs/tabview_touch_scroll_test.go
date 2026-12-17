package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// useTabSwipeTheme installs a plain theme (headless renders need one) and
// restores whatever was active. It is hand-built rather than themes.Light()
// because themes blank-imports inputs for catalog registration, so an internal
// test importing it would be a cycle.
func useTabSwipeTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// newTabSwipeTabView builds a horizontal TabView whose strip overflows a
// narrow grant: twelve labelled tabs need far more than 240 px.
func newTabSwipeTabView(id string) *TabView {
	tv := NewTabView(id)
	for i := 0; i < 12; i++ {
		tv.AddTab(fmt.Sprintf("Tab %d", i), core.NewBaseWidget(fmt.Sprintf("page-%d", i)))
	}
	return tv
}

// newTabSwipeEnv installs a fresh dispatcher, script input and drag layer for a
// gesture run, restoring the previous ones on cleanup.
func newTabSwipeEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

// tabSwipeTouchPoints is every point the gesture's touch steps visit.
func tabSwipeTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runTabSwipeGesture runs g against root and asserts the hit-test property on
// every frame for every point the touch steps visit.
func runTabSwipeGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newTabSwipeEnv(t)
	pts := tabSwipeTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

// TestTabStripSwipeScrolls covers TabView as a core.Scroller: a swipe on the
// strip pans it, a swipe in the tab body does not, and the strip hands what it
// cannot take to an enclosing Container.
func TestTabStripSwipeScrolls(t *testing.T) {
	useTabSwipeTheme(t)

	t.Run("horizontal strip swipe moves scrollX and activates no tab", func(t *testing.T) {
		tv := newTabSwipeTabView("strip-swipe")
		const w, h = 240, 200
		tv.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		if tv.stripMaxScroll < 120 {
			t.Fatalf("strip must overflow by at least 120 px, got max=%d", tv.stripMaxScroll)
		}
		b := tv.Bounds()
		stripY := b.Y + tv.StripHeight/2
		changes := 0
		tv.SubscribeTabChanged(func(int) { changes++ })
		activeBefore := tv.Active()
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 200, Y: stripY},
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 80, Y: stripY},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTabSwipeGesture(t, tv, w, h, g)
		if tv.scrollX != 120 {
			t.Fatalf("scrollX after 120 px swipe = %d, want 120", tv.scrollX)
		}
		if changes != 0 || tv.Active() != activeBefore {
			t.Fatalf("swipe activated a tab: changes=%d active=%d, want 0 changes and active %d",
				changes, tv.Active(), activeBefore)
		}
	})

	t.Run("same swipe in the tab body leaves scrollX unchanged", func(t *testing.T) {
		tv := newTabSwipeTabView("body-swipe")
		const w, h = 240, 200
		tv.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		b := tv.Bounds()
		bodyY := b.Y + tv.StripHeight + 20
		changes := 0
		tv.SubscribeTabChanged(func(int) { changes++ })
		activeBefore := tv.Active()
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 200, Y: bodyY},
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 80, Y: bodyY},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTabSwipeGesture(t, tv, w, h, g)
		if tv.scrollX != 0 {
			t.Fatalf("swipe in the tab body moved scrollX to %d, want 0", tv.scrollX)
		}
		if changes != 0 || tv.Active() != activeBefore {
			t.Fatalf("swipe in the tab body activated a tab: changes=%d active=%d", changes, tv.Active())
		}
	})

	t.Run("vertical swipe on the strip scrolls an enclosing OverflowY Container", func(t *testing.T) {
		tv := newTabSwipeTabView("nested-y-swipe")
		box := NewContainer("outer-y")
		box.SetVariant(theme.ContainerPlain)
		box.OverflowX = OverflowVisible
		box.OverflowY = OverflowAuto
		box.SetLayout(layout.NewVerticalLayout(0))
		box.AddChild(tv)
		box.AddChild(testutil.NewFakeLeaf("tall-tail", 100, 400))
		const w, h = 240, 200
		box.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		b := tv.Bounds()
		stripY := b.Y + tv.StripHeight/2
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + b.W/2, Y: stripY},
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + b.W/2, Y: stripY - 120},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTabSwipeGesture(t, box, w, h, g)
		if _, y := box.ScrollOffset(); y != 120 {
			t.Fatalf("container ScrollOffset y after 120 px vertical swipe = %d, want 120", y)
		}
		if tv.scrollX != 0 {
			t.Fatalf("vertical swipe moved strip scrollX to %d, want 0", tv.scrollX)
		}
	})

	t.Run("swipe past the strip end moves an enclosing OverflowX Container", func(t *testing.T) {
		tv := newTabSwipeTabView("past-end-swipe")
		tv.SetMaxSize(200, 0)
		box := NewContainer("outer-x")
		box.SetVariant(theme.ContainerPlain)
		box.OverflowX = OverflowAuto
		box.OverflowY = OverflowVisible
		box.SetLayout(layout.NewHorizontalLayout(0))
		box.AddChild(tv)
		box.AddChild(testutil.NewFakeLeaf("wide-tail", 240, 120))
		const w, h = 240, 200
		box.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		if tv.stripMaxScroll <= 0 {
			t.Fatalf("strip should overflow at width %d (max=%d)", tv.Bounds().W, tv.stripMaxScroll)
		}
		// Park the strip at its end so the next swipe has nowhere to go and
		// must hand the whole delta outward.
		tv.scrollX = 1 << 20
		tv.Layout(tv.Bounds())
		wantStripX := tv.scrollX
		b := tv.Bounds()
		stripY := b.Y + tv.StripHeight/2
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + b.W - 20, Y: stripY},
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + b.W - 140, Y: stripY},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTabSwipeGesture(t, box, w, h, g)
		if x, _ := box.ScrollOffset(); x != 120 {
			t.Fatalf("container ScrollOffset x after swipe past strip end = %d, want 120", x)
		}
		if tv.scrollX != wantStripX {
			t.Fatalf("strip scrollX changed from %d to %d while at its end", wantStripX, tv.scrollX)
		}
	})
}
