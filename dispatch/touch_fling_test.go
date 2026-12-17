package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// runFlingGesture runs g with a fresh dispatcher, checks the hit-test property
// on every frame for every point the gesture's touch steps visit, and records
// each frame's callback.
func runFlingGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture, observeFrame func(testutil.Frame)) {
	t.Helper()
	d, si := newTouchDispatcher(t)
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		if observeFrame != nil {
			observeFrame(frame)
		}
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

// gestureStepFrame returns the frame index on which step index starts.
func gestureStepFrame(g testutil.Gesture, index int) int {
	frame := 0
	for i := 0; i < index; i++ {
		n := g.Steps[i].Frames
		if n <= 0 {
			n = 1
		}
		frame += n
	}
	return frame
}

func TestFlingDecaysAndStops(t *testing.T) {
	usePanLightTheme(t)
	c := newPanContainer("fling-decay", false, true,
		testutil.NewFakeLeaf("fling-decay-body", 100, 800),
	)
	const w, h = 240, 200
	c.Measure(render.Constraints{MaxW: w, MaxH: h})
	c.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	c.ScrollTo(0, 1<<20)
	_, maxY := c.ScrollOffset()
	c.ScrollTo(0, 0)

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 120},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 90},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait, Frames: 60},
	}}
	liftIndex := gestureStepFrame(g, 3)
	var ys []int
	runFlingGesture(t, c, w, h, g, func(frame testutil.Frame) {
		_, y := c.ScrollOffset()
		ys = append(ys, y)
	})

	changes := 0
	for i := liftIndex + 1; i < len(ys); i++ {
		if ys[i] > ys[i-1] {
			changes++
		}
	}
	if changes < 3 {
		t.Fatalf("offset changed on %d frames after the lift, want at least 3 (offsets %v)", changes, ys)
	}
	for i := liftIndex + 1; i < len(ys); i++ {
		if ys[i] < ys[i-1] {
			t.Fatalf("offset moved backwards at frame %d: %d -> %d", i, ys[i-1], ys[i])
		}
	}
	for i := liftIndex + 2; i < len(ys); i++ {
		prev := ys[i-1] - ys[i-2]
		step := ys[i] - ys[i-1]
		if step > prev+1 {
			t.Fatalf("step at frame %d grew from %d to %d, want at most 1 px larger", i, prev, step)
		}
	}
	if got := ys[len(ys)-1]; got != maxY {
		t.Fatalf("final offset %d, want the maximum %d", got, maxY)
	}
}

func TestNewTouchStopsFling(t *testing.T) {
	usePanLightTheme(t)
	btn := inputs.NewButton("fling-stop-btn", "Stop")
	btn.SetFixedSize(240, 400)
	events := watchPanEvents(btn)
	c := newPanContainer("fling-stop", false, true,
		btn,
		testutil.NewFakeLeaf("fling-stop-tail", 100, 800),
	)
	const w, h = 240, 200
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 120},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 90},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait, Frames: 2},
		{Kind: testutil.GestureTouch, ID: 2, X: 60, Y: 100},
		{Kind: testutil.GestureWait, Frames: 2},
		{Kind: testutil.GestureLift, ID: 2},
		{Kind: testutil.GestureWait, Frames: 4},
	}}
	liftIndex := gestureStepFrame(g, 3)
	touchIndex := gestureStepFrame(g, 5)
	var ys []int
	hitButton := false
	runFlingGesture(t, c, w, h, g, func(frame testutil.Frame) {
		_, y := c.ScrollOffset()
		ys = append(ys, y)
		if frame.Index == touchIndex {
			hit := dispatch.HitTest(frame.Root, render.Point{X: 60, Y: 100})
			hitButton = hit == core.Widget(btn)
		}
	})
	if ys[liftIndex+1] <= ys[liftIndex] {
		t.Fatalf("fling did not move after the lift: %d -> %d", ys[liftIndex], ys[liftIndex+1])
	}
	if !hitButton {
		t.Fatalf("stopping touch at frame %d did not land on the Button", touchIndex)
	}
	for i := touchIndex; i < len(ys); i++ {
		if ys[i] != ys[touchIndex-1] {
			t.Fatalf("offset at frame %d = %d, want it stopped at %d on the stopping touch frame",
				i, ys[i], ys[touchIndex-1])
		}
	}
	if events.down != 0 || events.up != 0 || events.click != 0 {
		t.Fatalf("swallowed touch delivered down=%d up=%d click=%d, want all 0",
			events.down, events.up, events.click)
	}
}

func TestRestBeforeLiftNoFling(t *testing.T) {
	usePanLightTheme(t)
	c := newPanContainer("fling-rest", false, true,
		testutil.NewFakeLeaf("fling-rest-body", 100, 800),
	)
	const w, h = 240, 200
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 90},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait, Frames: 10},
	}}
	liftIndex := gestureStepFrame(g, 3)
	var ys []int
	runFlingGesture(t, c, w, h, g, func(frame testutil.Frame) {
		_, y := c.ScrollOffset()
		ys = append(ys, y)
	})
	if ys[liftIndex] == 0 {
		t.Fatalf("pan did not scroll before the lift: offset %d", ys[liftIndex])
	}
	for i := liftIndex + 1; i < len(ys); i++ {
		if ys[i] != ys[liftIndex] {
			t.Fatalf("offset changed after the lift at frame %d: %d -> %d", i, ys[liftIndex], ys[i])
		}
	}
}

func TestCancelledPanNoFling(t *testing.T) {
	usePanLightTheme(t)
	c := newPanContainer("fling-cancel", false, true,
		testutil.NewFakeLeaf("fling-cancel-body", 100, 800),
	)
	const w, h = 240, 200
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 100},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 70},
		{Kind: testutil.GestureCancel, ID: 1},
		{Kind: testutil.GestureWait, Frames: 10},
	}}
	cancelIndex := gestureStepFrame(g, 3)
	var ys []int
	runFlingGesture(t, c, w, h, g, func(frame testutil.Frame) {
		_, y := c.ScrollOffset()
		ys = append(ys, y)
	})
	if ys[cancelIndex-1] == 0 {
		t.Fatalf("pan did not scroll before the cancel: offset %d", ys[cancelIndex-1])
	}
	for i := cancelIndex; i < len(ys); i++ {
		if ys[i] != ys[cancelIndex-1] {
			t.Fatalf("offset at frame %d = %d, want unchanged at %d after the cancel",
				i, ys[i], ys[cancelIndex-1])
		}
	}
}

func TestFlingIsDeterministic(t *testing.T) {
	usePanLightTheme(t)
	run := func() []int {
		c := newPanContainer("fling-deterministic", false, true,
			testutil.NewFakeLeaf("fling-deterministic-body", 100, 1200),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 160},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 130},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 100},
			{Kind: testutil.GestureLift, ID: 1},
			{Kind: testutil.GestureWait, Frames: 30},
		}}
		var ys []int
		runFlingGesture(t, c, 240, 200, g, func(frame testutil.Frame) {
			_, y := c.ScrollOffset()
			ys = append(ys, y)
		})
		return ys
	}
	first := run()
	second := run()
	if len(first) != len(second) {
		t.Fatalf("runs produced %d and %d frames", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("offset at frame %d differed between runs: %d vs %d", i, first[i], second[i])
		}
	}
}
