package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestHoverAvailableFollowsLastPointer(t *testing.T) {
	const w, h = 200, 200
	const touchX, touchY = 60, 80
	const mouseX, mouseY = 140, 40

	root := testutil.NewFakeLeaf("hoverroot", w, h)
	d, si := newTouchDispatcher(t)

	if !core.HoverAvailable() {
		t.Fatal("core.HoverAvailable before any input = false, want true")
	}

	type sample struct {
		hover bool
		gen   uint64
	}
	var frames []sample
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait},
		{Kind: testutil.GestureMove, X: mouseX, Y: mouseY},
		{Kind: testutil.GestureTouch, ID: 1, X: touchX, Y: touchY},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureMove, X: mouseX, Y: mouseY},
		{Kind: testutil.GestureMove, X: mouseX + 20, Y: mouseY},
	}}
	observe := func(frame testutil.Frame) {
		frames = append(frames, sample{hover: core.HoverAvailable(), gen: core.FrameGeneration()})
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}

	want := []bool{
		true,                              // no input yet
		true,                              // mouse move, still the mouse
		false,                             // the touch goes down: hover lost
		false,                             // the lift
		false, false, false, false, false, // 5 frames with no input
		false, // mouse position equals the touch-start position
		true,  // mouse position differs: reacquired
	}
	if len(frames) != len(want) {
		t.Fatalf("ran %d frames, want %d", len(frames), len(want))
	}
	for i, wantHover := range want {
		if frames[i].hover != wantHover {
			t.Errorf("frame %d: core.HoverAvailable() = %v, want %v", i, frames[i].hover, wantHover)
		}
	}
	for i := 1; i < len(frames); i++ {
		if frames[i].hover != frames[i-1].hover && frames[i].gen <= frames[i-1].gen {
			t.Errorf("frame %d flipped hover availability but FrameGeneration stayed at %d", i, frames[i-1].gen)
		}
	}
}

func TestHoverAvailableIsPerDispatcher(t *testing.T) {
	const w, h = 200, 200

	root := testutil.NewFakeLeaf("hoverroot2", w, h)
	first, si := newTouchDispatcher(t)

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 80},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	for _, p := range testutil.RunGesture(t, root, w, h, g, nil, first, si) {
		t.Error(p)
	}
	if core.HoverAvailable() {
		t.Error("core.HoverAvailable after the touch left the first dispatcher = true, want false")
	}

	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	if !core.HoverAvailable() {
		t.Error("core.HoverAvailable on the fresh dispatcher = false, want true")
	}

	dispatch.SetActiveDispatcher(first)
	if core.HoverAvailable() {
		t.Error("core.HoverAvailable back on the first dispatcher = true, want false")
	}
}
