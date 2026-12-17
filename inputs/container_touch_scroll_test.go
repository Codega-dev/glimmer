package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// newTouchScrollScroller builds a plain container that scrolls vertically and
// arranges its children in a stack, with no horizontal scrolling.
func newTouchScrollScroller(id string, kids ...core.Widget) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	c.OverflowX = inputs.OverflowVisible
	c.OverflowY = inputs.OverflowAuto
	for _, k := range kids {
		c.AddChild(k)
	}
	return c
}

func newContainerTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

// containerTouchPoints is every point the gesture's touch steps visit.
func containerTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runContainerTouchGesture runs g through a fresh dispatcher and checks the
// hit-test property on every frame for every point the touch steps visit.
func runContainerTouchGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newContainerTouchEnv(t)
	pts := containerTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

func TestSwipeScrollsContainerNotButton(t *testing.T) {
	useLightTheme(t)
	btn := inputs.NewButton("swipe-btn", "Press")
	downs, ups, clicks := 0, 0, 0
	origDown := btn.Base().OnMouseDown
	btn.Base().OnMouseDown = func(ev *core.MouseEvent) {
		downs++
		if origDown != nil {
			origDown(ev)
		}
	}
	origUp := btn.Base().OnMouseUp
	btn.Base().OnMouseUp = func(ev *core.MouseEvent) {
		ups++
		if origUp != nil {
			origUp(ev)
		}
	}
	origClick := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if origClick != nil {
			origClick(ev)
		}
	}
	c := newTouchScrollScroller("swipe-scroller",
		testutil.NewFakeLeaf("swipe-lead", 100, 150),
		btn,
		testutil.NewFakeLeaf("swipe-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 170},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 50},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runContainerTouchGesture(t, c, 240, 200, g)
	_, y := c.ScrollOffset()
	if y != 120 {
		t.Fatalf("ScrollOffset y after 120 px swipe = %d, want 120", y)
	}
	if downs != 0 || ups != 0 || clicks != 0 {
		t.Fatalf("Button events during pan: down=%d up=%d click=%d, want all 0", downs, ups, clicks)
	}
}

func TestTapInScrollerClicksOnce(t *testing.T) {
	useLightTheme(t)
	btn := inputs.NewButton("tap-scroller-btn", "Tap")
	clicks := 0
	origClick := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if origClick != nil {
			origClick(ev)
		}
	}
	c := newTouchScrollScroller("tap-scroller",
		btn,
		testutil.NewFakeLeaf("tap-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runContainerTouchGesture(t, c, 240, 200, g)
	if clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", clicks)
	}
}

func TestScrollByZeroChangesNothing(t *testing.T) {
	useLightTheme(t)
	child := testutil.NewFakeLeaf("zero-child", 100, 400)
	c := newTouchScrollScroller("zero-scroller", child)
	c.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	c.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	c.ScrollTo(0, 40)

	beforeX, beforeY := c.ScrollOffset()
	beforeBounds := child.Bounds()
	restX, restY := c.ScrollBy(0, 0)
	if restX != 0 || restY != 0 {
		t.Fatalf("ScrollBy(0, 0) returned (%d, %d), want (0, 0)", restX, restY)
	}
	afterX, afterY := c.ScrollOffset()
	if afterX != beforeX || afterY != beforeY {
		t.Fatalf("ScrollBy(0, 0) changed offset from (%d, %d) to (%d, %d)", beforeX, beforeY, afterX, afterY)
	}
	if child.Bounds() != beforeBounds {
		t.Fatalf("ScrollBy(0, 0) changed child bounds from %+v to %+v", beforeBounds, child.Bounds())
	}
}

// containerEmbedder is the embedding-type case: its promoted Container methods
// make it the Scroller the dispatcher's type assertion finds.
type containerEmbedder struct {
	*inputs.Container
}

func newContainerEmbedder(id string) *containerEmbedder {
	e := &containerEmbedder{Container: inputs.NewContainer(id)}
	e.SetSelf(e)
	return e
}

func TestContainerEmbedderTouch(t *testing.T) {
	useLightTheme(t)

	t.Run("no overflow delivers on touch-down frame", func(t *testing.T) {
		e := newContainerEmbedder("embed-no-overflow")
		btn := inputs.NewButton("embed-btn", "Go")
		e.AddChild(btn)

		lastObserved := -1
		downFrame := -1
		origDown := btn.Base().OnMouseDown
		btn.Base().OnMouseDown = func(ev *core.MouseEvent) {
			if downFrame < 0 {
				downFrame = lastObserved + 1
			}
			if origDown != nil {
				origDown(ev)
			}
		}
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 20, Y: 20},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		d, si := newContainerTouchEnv(t)
		pts := containerTouchPoints(g)
		observe := func(frame testutil.Frame) {
			testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
			lastObserved = frame.Index
		}
		for _, p := range testutil.RunGesture(t, e, 240, 100, g, observe, d, si) {
			t.Error(p)
		}
		if downFrame != 0 {
			t.Fatalf("OnMouseDown delivered at frame %d, want the touch-down frame 0", downFrame)
		}
	})

	t.Run("overflow swipe moves offset", func(t *testing.T) {
		e := newContainerEmbedder("embed-overflow")
		e.SetVariant(theme.ContainerPlain)
		e.OverflowX = inputs.OverflowVisible
		e.OverflowY = inputs.OverflowAuto
		btn := inputs.NewButton("embed-swipe-btn", "Press")
		e.AddChild(testutil.NewFakeLeaf("embed-lead", 100, 150))
		e.AddChild(btn)
		e.AddChild(testutil.NewFakeLeaf("embed-tail", 100, 400))

		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 170},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 50},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runContainerTouchGesture(t, e, 240, 200, g)
		_, y := e.ScrollOffset()
		if y != 120 {
			t.Fatalf("ScrollOffset y after 120 px swipe = %d, want 120", y)
		}
	})
}
