package dispatch_test

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestPinchScaleAndPan(t *testing.T) {
	d, si := newTouchDispatcher(t)
	root := testutil.NewFakeLeaf("pinch-scale-leaf", 400, 100)
	var scales []float64
	var pans []render.Point
	root.Base().OnPinch = func(ev *core.PinchEvent) {
		if ev.Pointer != core.PointerTouch {
			t.Errorf("PinchEvent Pointer = %v, want PointerTouch", ev.Pointer)
		}
		scales = append(scales, ev.Scale)
		pans = append(pans, ev.Pan)
	}
	root.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	step := func() {
		d.DispatchFrame(root)
		si.NextFrame()
	}

	// Primary down, then the second finger.
	si.Touch(1, 100, 50)
	step()
	si.Touch(2, 200, 50)
	step()

	// Spread from distance 100 to distance 200 over 4 frames.
	left := []int{88, 75, 63, 50}
	right := []int{212, 225, 237, 250}
	for i := 0; i < 4; i++ {
		si.Touch(1, left[i], 50)
		si.Touch(2, right[i], 50)
		step()
	}

	// Move both fingers 50 px right over 5 frames.
	xl, xr := 50, 250
	for i := 0; i < 5; i++ {
		xl += 10
		xr += 10
		si.Touch(1, xl, 50)
		si.Touch(2, xr, 50)
		step()
	}

	if len(scales) == 0 {
		t.Fatal("no PinchEvent delivered")
	}
	product := 1.0
	panSum := 0
	for i := range scales {
		product *= scales[i]
		panSum += pans[i].X
		if pans[i].X != 0 && math.Abs(scales[i]-1) > 1e-9 {
			t.Errorf("pan frame %d: Scale = %v, want 1", i, scales[i])
		}
	}
	if math.Abs(product-2) > 1e-9 {
		t.Errorf("product of Scales = %v, want 2", product)
	}
	if panSum != 50 {
		t.Errorf("sum of Pan.X = %d, want 50", panSum)
	}
}

func TestPinchHeldPressNeverDelivered(t *testing.T) {
	usePanLightTheme(t)
	leaf := testutil.NewFakeLeaf("pinch-held-leaf", 200, 80)
	events := watchPanEvents(leaf)
	pinches := 0
	leaf.Base().OnPinch = func(ev *core.PinchEvent) {
		pinches++
	}
	c := newPanContainer("pinch-held-scroller", false, true,
		leaf,
		testutil.NewFakeLeaf("pinch-held-tail", 200, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 40},
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 2, X: 160, Y: 40},
		{Kind: testutil.GestureTouch, ID: 1, X: 80, Y: 40},
		{Kind: testutil.GestureTouch, ID: 2, X: 180, Y: 40},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureLift, ID: 2},
	}}
	runTouchPanGesture(t, c, 240, 200, g, nil)
	if events.down != 0 || events.up != 0 || events.click != 0 {
		t.Errorf("held press during pinch: down=%d up=%d click=%d, want all 0",
			events.down, events.up, events.click)
	}
	if pinches == 0 {
		t.Error("no PinchEvent delivered while pinching a held press")
	}
}

func TestPinchCancelsDeliveredPress(t *testing.T) {
	d, si := newTouchDispatcher(t)
	root := testutil.NewFakeLeaf("pinch-cancel-leaf", 200, 100)
	root.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	type upRec struct {
		frame    int
		canceled bool
	}
	var ups []upRec
	clicks := 0
	pinches := 0
	frame := 0
	root.Base().OnPinch = func(ev *core.PinchEvent) { pinches++ }
	root.Base().OnMouseUp = func(ev *core.MouseEvent) {
		ups = append(ups, upRec{frame: frame, canceled: ev.Canceled})
	}
	root.Base().OnClick = func(ev *core.MouseEvent) { clicks++ }
	step := func() {
		d.DispatchFrame(root)
		si.NextFrame()
		frame++
	}

	si.Touch(1, 80, 50)
	step()
	step()
	step()
	// Frame 3: the second finger goes down and starts the pinch.
	si.Touch(2, 120, 50)
	step()
	// Move both so a pinch event is delivered, then lift both.
	si.Touch(1, 60, 50)
	si.Touch(2, 140, 50)
	step()
	si.Lift(1)
	step()
	si.Lift(2)
	step()

	if len(ups) != 1 {
		t.Fatalf("OnMouseUp fired %d times, want 1: %+v", len(ups), ups)
	}
	if ups[0].frame != 3 || !ups[0].canceled {
		t.Errorf("OnMouseUp = frame %d canceled=%v, want frame 3 canceled=true", ups[0].frame, ups[0].canceled)
	}
	if clicks != 0 {
		t.Errorf("OnClick fired %d times, want 0", clicks)
	}
	if pinches == 0 {
		t.Error("no PinchEvent delivered after the pinch started")
	}
}

func TestTouchCancelUpIsCanceled(t *testing.T) {
	var ups []bool
	clicks := 0
	root := testutil.NewFakeLeaf("cancel-canceled-leaf", 200, 100)
	root.Base().OnMouseUp = func(ev *core.MouseEvent) { ups = append(ups, ev.Canceled) }
	root.Base().OnClick = func(ev *core.MouseEvent) { clicks++ }
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 50},
		{Kind: testutil.GestureCancel, ID: 1},
	}}
	runTouchPanGesture(t, root, 200, 100, g, nil)
	if len(ups) != 1 {
		t.Fatalf("OnMouseUp fired %d times, want 1", len(ups))
	}
	if !ups[0] {
		t.Error("cancelled touch's OnMouseUp had Canceled = false, want true")
	}
	if clicks != 0 {
		t.Errorf("OnClick fired %d times, want 0", clicks)
	}
}
