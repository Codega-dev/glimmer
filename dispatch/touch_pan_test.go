package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func usePanLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// newPanContainer builds a plain Container with the requested scroll axes.
func newPanContainer(id string, horizontal, vertical bool, kids ...core.Widget) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	if horizontal {
		c.OverflowX = inputs.OverflowAuto
	} else {
		c.OverflowX = inputs.OverflowVisible
	}
	if vertical {
		c.OverflowY = inputs.OverflowAuto
	} else {
		c.OverflowY = inputs.OverflowVisible
	}
	for _, k := range kids {
		c.AddChild(k)
	}
	return c
}

// runTouchPanGesture runs g through a fresh dispatcher, checks the hit-test
// property on every frame for every point the touch steps visit, and runs
// extra after that check when supplied.
func runTouchPanGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture, extra func(testutil.Frame)) {
	t.Helper()
	d, si := newTouchDispatcher(t)
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		if extra != nil {
			extra(frame)
		}
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

type panEvents struct {
	down, up, click, move int
}

// watchPanEvents wraps w's pointer callbacks with counters, still calling the
// original handlers.
func watchPanEvents(w core.Widget) *panEvents {
	ev := &panEvents{}
	b := w.Base()
	origDown := b.OnMouseDown
	b.OnMouseDown = func(e *core.MouseEvent) {
		ev.down++
		if origDown != nil {
			origDown(e)
		}
	}
	origUp := b.OnMouseUp
	b.OnMouseUp = func(e *core.MouseEvent) {
		ev.up++
		if origUp != nil {
			origUp(e)
		}
	}
	origClick := b.OnClick
	b.OnClick = func(e *core.MouseEvent) {
		ev.click++
		if origClick != nil {
			origClick(e)
		}
	}
	origMove := b.OnMouseMove
	b.OnMouseMove = func(e *core.MouseMoveEvent) {
		ev.move++
		if origMove != nil {
			origMove(e)
		}
	}
	return ev
}

func TestCrossAxisDragReachesSlider(t *testing.T) {
	usePanLightTheme(t)
	slider := inputs.NewSlider("cross-slider")
	initial := slider.Value()
	c := newPanContainer("cross-scroller", false, true,
		slider,
		testutil.NewFakeLeaf("cross-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 20, Y: 10},
		{Kind: testutil.GestureTouch, ID: 1, X: 120, Y: 10},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, nil)
	if slider.Value() == initial {
		t.Fatalf("Slider value %v unchanged by horizontal drag inside vertical scroller", slider.Value())
	}
}

func TestPanChainsToOuterScroller(t *testing.T) {
	usePanLightTheme(t)
	inner := newPanContainer("chain-inner", false, true,
		testutil.NewFakeLeaf("chain-inner-body", 100, 500),
	)
	inner.SetFixedSize(200, 100)
	outer := newPanContainer("chain-outer", false, true,
		inner,
		testutil.NewFakeLeaf("chain-outer-tail", 100, 400),
	)
	// Lay out once so the inner scroller reaches its scroll range, then pin it
	// at its end.
	outer.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	outer.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	inner.ScrollTo(0, 1000)
	_, innerBefore := inner.ScrollOffset()

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 80},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, outer, 240, 200, g, nil)
	_, innerAfter := inner.ScrollOffset()
	outerX, outerY := outer.ScrollOffset()
	if outerX != 0 || outerY != 60 {
		t.Fatalf("outer ScrollOffset = (%d, %d), want (0, 60) chained from inner at its end", outerX, outerY)
	}
	if innerAfter != innerBefore {
		t.Fatalf("inner offset moved from %d to %d while at its end", innerBefore, innerAfter)
	}
}

func TestVerticalSwipeOnHorizontalScrollerScrollsPage(t *testing.T) {
	usePanLightTheme(t)
	inner := newPanContainer("nested-h", true, false,
		testutil.NewFakeLeaf("nested-h-wide", 600, 120),
	)
	inner.SetFixedSize(220, 120)
	outer := newPanContainer("nested-v", false, true,
		inner,
		testutil.NewFakeLeaf("nested-v-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 80},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, outer, 240, 200, g, nil)
	outerX, outerY := outer.ScrollOffset()
	if outerX != 0 || outerY != 60 {
		t.Fatalf("outer ScrollOffset = (%d, %d), want (0, 60)", outerX, outerY)
	}
	innerX, innerY := inner.ScrollOffset()
	if innerX != 0 || innerY != 0 {
		t.Fatalf("inner horizontal scroller moved to (%d, %d), want (0, 0)", innerX, innerY)
	}
}

func TestPanLocksToScrollerAxis(t *testing.T) {
	usePanLightTheme(t)
	inner := newPanContainer("lock-inner", false, true,
		testutil.NewFakeLeaf("lock-inner-body", 100, 600),
	)
	inner.SetFixedSize(200, 150)
	outer := newPanContainer("lock-outer", true, false,
		inner,
		testutil.NewFakeLeaf("lock-outer-wide", 600, 100),
	)
	outer.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	outer.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	inner.ScrollTo(0, 150)
	_, innerBefore := inner.ScrollOffset()
	outerXBefore, _ := outer.ScrollOffset()

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 40},
		{Kind: testutil.GestureTouch, ID: 1, X: 90, Y: 140},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, outer, 240, 200, g, nil)
	innerX, innerAfter := inner.ScrollOffset()
	if innerX != 0 || innerBefore-innerAfter != 100 {
		t.Fatalf("inner ScrollOffset = (%d, %d) from y %d, want y 100 lower", innerX, innerAfter, innerBefore)
	}
	outerXAfter, _ := outer.ScrollOffset()
	if outerXAfter != outerXBefore {
		t.Fatalf("outer ScrollOffset x changed from %d to %d on a locked vertical pan", outerXBefore, outerXAfter)
	}
}

func TestNoMovesWhileHeldOrPanning(t *testing.T) {
	usePanLightTheme(t)
	probe := testutil.NewFakeLeaf("no-moves-probe", 100, 150)
	events := watchPanEvents(probe)
	c := newPanContainer("no-moves", false, true,
		probe,
		testutil.NewFakeLeaf("no-moves-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 120},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 115},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, nil)
	if events.move != 0 {
		t.Fatalf("probe received %d OnMouseMove events while held/panning, want 0", events.move)
	}
	if events.down != 0 || events.up != 0 || events.click != 0 {
		t.Fatalf("probe received press events during pan: down=%d up=%d click=%d", events.down, events.up, events.click)
	}
}

func TestDeliveredPressNeverPans(t *testing.T) {
	usePanLightTheme(t)
	slider := inputs.NewSlider("deliver-slider")
	events := watchPanEvents(slider)
	c := newPanContainer("deliver-scroller", false, true,
		slider,
		testutil.NewFakeLeaf("deliver-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 20, Y: 10},
		{Kind: testutil.GestureTouch, ID: 1, X: 120, Y: 10},
		{Kind: testutil.GestureTouch, ID: 1, X: 120, Y: 180},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, nil)
	if events.move < 2 {
		t.Fatalf("Slider received %d OnMouseMove events, want the delivery move and the later vertical move", events.move)
	}
	x, y := c.ScrollOffset()
	if x != 0 || y != 0 {
		t.Fatalf("scroller moved to (%d, %d) after a delivered press, want (0, 0)", x, y)
	}
}

func TestScrollbarThumbDragByTouch(t *testing.T) {
	usePanLightTheme(t)
	c := newPanContainer("thumb-scroller", false, true,
		testutil.NewFakeLeaf("thumb-body", 100, 600),
	)
	const w, h = 240, 200
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: w - 3, Y: 10},
		{Kind: testutil.GestureTouch, ID: 1, X: w - 3, Y: 60},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, w, h, g, nil)
	x, y := c.ScrollOffset()
	if x != 0 || y <= 0 {
		t.Fatalf("ScrollOffset after thumb drag = (%d, %d), want x 0 and y > 0", x, y)
	}
}

func TestHoldDeliversPressAtHoldFrame(t *testing.T) {
	usePanLightTheme(t)
	btn := inputs.NewButton("hold-btn", "Hold")
	lastObserved := -1
	downFrames := make([]int, 0, 2)
	origDown := btn.Base().OnMouseDown
	btn.Base().OnMouseDown = func(ev *core.MouseEvent) {
		downFrames = append(downFrames, lastObserved+1)
		if origDown != nil {
			origDown(ev)
		}
	}
	c := newPanContainer("hold-scroller", false, true,
		btn,
		testutil.NewFakeLeaf("hold-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
		{Kind: testutil.GestureWait, Frames: 10},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	extra := func(frame testutil.Frame) { lastObserved = frame.Index }
	runTouchPanGesture(t, c, 240, 200, g, extra)
	if len(downFrames) != 1 || downFrames[0] != dispatch.TouchHoldFrames {
		t.Fatalf("OnMouseDown delivered at frames %v, want [%d]", downFrames, dispatch.TouchHoldFrames)
	}
}

func TestCancelDuringHoldOrPanDeliversNothing(t *testing.T) {
	usePanLightTheme(t)

	t.Run("hold", func(t *testing.T) {
		btn := inputs.NewButton("cancel-hold-btn", "Cancel")
		events := watchPanEvents(btn)
		c := newPanContainer("cancel-hold", false, true,
			btn,
			testutil.NewFakeLeaf("cancel-hold-tail", 100, 400),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 20},
			{Kind: testutil.GestureCancel, ID: 1},
		}}
		runTouchPanGesture(t, c, 240, 200, g, nil)
		if events.down != 0 || events.up != 0 || events.click != 0 {
			t.Fatalf("cancelled hold delivered down=%d up=%d click=%d, want all 0", events.down, events.up, events.click)
		}
	})

	t.Run("pan", func(t *testing.T) {
		btn := inputs.NewButton("cancel-pan-btn", "Cancel")
		events := watchPanEvents(btn)
		c := newPanContainer("cancel-pan", false, true,
			testutil.NewFakeLeaf("cancel-pan-lead", 100, 100),
			btn,
			testutil.NewFakeLeaf("cancel-pan-tail", 100, 400),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 120},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 60},
			{Kind: testutil.GestureCancel, ID: 1},
		}}
		runTouchPanGesture(t, c, 240, 200, g, nil)
		_, y := c.ScrollOffset()
		if y != 60 {
			t.Fatalf("ScrollOffset y after cancelled pan = %d, want the last pan frame's 60", y)
		}
		if events.down != 0 || events.up != 0 || events.click != 0 {
			t.Fatalf("cancelled pan delivered down=%d up=%d click=%d, want all 0", events.down, events.up, events.click)
		}
	})
}

func TestSecondFingerAndMouseIgnoredDuringPan(t *testing.T) {
	usePanLightTheme(t)
	btn := inputs.NewButton("ignored-btn", "Ignored")
	events := watchPanEvents(btn)
	c := newPanContainer("ignored-scroller", false, true,
		testutil.NewFakeLeaf("ignored-lead", 100, 100),
		btn,
		testutil.NewFakeLeaf("ignored-tail", 100, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 120},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 60},
		{Kind: testutil.GestureTouch, ID: 2, X: 30, Y: 150},
		{Kind: testutil.GestureMove, X: 120, Y: 80},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureLift, ID: 2},
	}}
	extra := func(frame testutil.Frame) {
		if frame.Index >= 1 {
			if _, y := c.ScrollOffset(); y != 60 {
				t.Errorf("frame %d: ScrollOffset y = %d, want 60 while panning", frame.Index, y)
			}
		}
	}
	runTouchPanGesture(t, c, 240, 200, g, extra)
	if _, y := c.ScrollOffset(); y != 60 {
		t.Fatalf("final ScrollOffset y = %d, want 60", y)
	}
	if events.down != 0 || events.up != 0 || events.click != 0 || events.move != 0 {
		t.Fatalf("widget events during pan: down=%d up=%d click=%d move=%d, want all 0",
			events.down, events.up, events.click, events.move)
	}
}
