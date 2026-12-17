package dispatch_test

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func newTouchDispatcher(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

func touchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

func newTouchButton(id string, w, h int) *inputs.Button {
	btn := inputs.NewButton(id, "OK")
	btn.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	return btn
}

func TestTouchTapClicksOnce(t *testing.T) {
	const w, h = 200, 60
	btn := newTouchButton("tapbtn", w, h)
	b := btn.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2

	clicks := 0
	orig := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if ev.Pointer != core.PointerTouch {
			t.Errorf("OnClick Pointer = %v, want PointerTouch", ev.Pointer)
		}
		if orig != nil {
			orig(ev)
		}
	}

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: cx, Y: cy},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	problems := testutil.RunGesture(t, btn, w, h, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", clicks)
	}
}

func TestTouchDragMovesSlider(t *testing.T) {
	const w, h = 200, 40
	const startX, endX, y = 40, 140, 20

	run := func(touch bool) float64 {
		s := inputs.NewSlider("touchslider")
		s.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		d, si := newTouchDispatcher(t)
		var g testutil.Gesture
		if touch {
			g = testutil.Gesture{Steps: []testutil.Step{
				{Kind: testutil.GestureTouch, ID: 1, X: startX, Y: y},
				{Kind: testutil.GestureTouch, ID: 1, X: endX, Y: y},
				{Kind: testutil.GestureLift, ID: 1},
			}}
		} else {
			g = testutil.Gesture{Steps: []testutil.Step{
				{Kind: testutil.GestureMove, X: startX, Y: y},
				{Kind: testutil.GesturePress, Button: core.MouseButtonLeft, X: startX, Y: y},
				{Kind: testutil.GestureMove, X: endX, Y: y},
				{Kind: testutil.GestureRelease, Button: core.MouseButtonLeft, X: endX, Y: y},
			}}
		}
		if touch {
			pts := touchPoints(g)
			observe := func(frame testutil.Frame) {
				testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
			}
			problems := testutil.RunGesture(t, s, w, h, g, observe, d, si)
			for _, p := range problems {
				t.Error(p)
			}
		} else {
			problems := testutil.RunGesture(t, s, w, h, g, nil, d, si)
			for _, p := range problems {
				t.Error(p)
			}
		}
		return s.Value()
	}

	touchVal := run(true)
	mouseVal := run(false)
	if math.Abs(touchVal-mouseVal) > 1e-9 {
		t.Fatalf("touch drag value %v != mouse drag value %v", touchVal, mouseVal)
	}
	if touchVal <= 0 {
		t.Fatalf("touch drag did not move slider value: %v", touchVal)
	}
}

func TestStillTouchSendsNoMove(t *testing.T) {
	root := testutil.NewFakeLeaf("still", 200, 100)
	moves := 0
	root.OnMouseMove = func(*core.MouseMoveEvent) { moves++ }

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 40, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	problems := testutil.RunGesture(t, root, 200, 100, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if moves != 0 {
		t.Fatalf("still touch sent %d OnMouseMove events, want 0", moves)
	}
}

func TestTouchClearsHoverAfterLift(t *testing.T) {
	root := testutil.NewFakeLeaf("hover", 200, 100)
	hovered := false
	enters := 0
	root.OnHover = func(ev *core.HoverEvent) {
		hovered = ev.Entered
		if ev.Entered {
			enters++
		}
	}

	const tapX, tapY = 80, 40
	const mouseX, mouseY = 150, 70
	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: tapX, Y: tapY},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait},
		{Kind: testutil.GestureMove, X: mouseX, Y: mouseY},
	}}
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		switch frame.Index {
		case 1:
			if hovered {
				t.Errorf("after tap lift: widget still hovered")
			}
		case 2:
			if hovered {
				t.Errorf("idle frame after tap: widget hovered")
			}
			if enters != 1 {
				t.Errorf("hover enters after tap = %d, want 1", enters)
			}
			if px, py := d.PointerPosition(); px != tapX || py != tapY {
				t.Errorf("PointerPosition after tap = (%d,%d), want (%d,%d)", px, py, tapX, tapY)
			}
		case 3:
			if px, py := d.PointerPosition(); px != mouseX || py != mouseY {
				t.Errorf("PointerPosition after mouse move = (%d,%d), want (%d,%d)", px, py, mouseX, mouseY)
			}
		}
	}
	problems := testutil.RunGesture(t, root, 200, 100, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
}

func TestDoubleTapRadius(t *testing.T) {
	const w, h = 300, 100
	run := func(secondX int) int {
		root := testutil.NewFakeLeaf("dbltap", w, h)
		doubles := 0
		root.OnDoubleClick = func(*core.MouseEvent) { doubles++ }
		d, si := newTouchDispatcher(t)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 50},
			{Kind: testutil.GestureLift, ID: 1},
			{Kind: testutil.GestureTouch, ID: 1, X: secondX, Y: 50},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		pts := touchPoints(g)
		observe := func(frame testutil.Frame) {
			testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		}
		problems := testutil.RunGesture(t, root, w, h, g, observe, d, si)
		for _, p := range problems {
			t.Error(p)
		}
		return doubles
	}
	if got := run(60); got != 1 {
		t.Fatalf("two taps 10 px apart: OnDoubleClick fired %d times, want 1", got)
	}
	if got := run(90); got != 0 {
		t.Fatalf("two taps 40 px apart: OnDoubleClick fired %d times, want 0", got)
	}
}

func TestSecondFingerIgnored(t *testing.T) {
	const w, h = 200, 60
	btn := newTouchButton("secondbtn", w, h)
	downs, ups, clicks, moves := 0, 0, 0, 0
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
	origMove := btn.Base().OnMouseMove
	btn.Base().OnMouseMove = func(ev *core.MouseMoveEvent) {
		moves++
		if origMove != nil {
			origMove(ev)
		}
	}

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 30},
		{Kind: testutil.GestureTouch, ID: 2, X: 150, Y: 30},
		{Kind: testutil.GestureTouch, ID: 2, X: 160, Y: 30},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureTouch, ID: 2, X: 120, Y: 30},
		{Kind: testutil.GestureLift, ID: 2},
		{Kind: testutil.GestureTouch, ID: 3, X: 80, Y: 30},
		{Kind: testutil.GestureLift, ID: 3},
	}}
	pts := touchPoints(g)
	type counts struct{ downs, ups, clicks, moves int }
	snapshot := func() counts { return counts{downs, ups, clicks, moves} }
	var frozen counts
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		switch frame.Index {
		case 0:
			if downs != 1 || ups != 0 || clicks != 0 || moves != 0 {
				t.Errorf("first touch: downs=%d ups=%d clicks=%d moves=%d", downs, ups, clicks, moves)
			}
			frozen = snapshot()
		case 1, 2:
			if snapshot() != frozen {
				t.Errorf("second finger changed events at frame %d: %+v vs %+v", frame.Index, snapshot(), frozen)
			}
		case 3:
			if ups != 1 || clicks != 1 {
				t.Errorf("first lift: ups=%d clicks=%d, want 1/1", ups, clicks)
			}
			frozen = snapshot()
		case 4, 5:
			if snapshot() != frozen {
				t.Errorf("still-down second finger changed events at frame %d: %+v vs %+v", frame.Index, snapshot(), frozen)
			}
		case 6:
			if downs != 2 {
				t.Errorf("next touch after both lift: downs=%d, want 2", downs)
			}
		case 7:
			if ups != 2 || clicks != 2 {
				t.Errorf("final touch: ups=%d clicks=%d, want 2/2", ups, clicks)
			}
			if moves != 0 {
				t.Errorf("touch-only gesture sent %d OnMouseMove events, want 0", moves)
			}
		}
	}
	problems := testutil.RunGesture(t, btn, w, h, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
}

func TestTouchCancelFiresNoClick(t *testing.T) {
	const w, h = 200, 60
	btn := newTouchButton("cancelbtn", w, h)
	b := btn.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2

	downs, ups, clicks, doubles := 0, 0, 0, 0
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
	origDbl := btn.Base().OnDoubleClick
	btn.Base().OnDoubleClick = func(ev *core.MouseEvent) {
		doubles++
		if origDbl != nil {
			origDbl(ev)
		}
	}

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: cx, Y: cy},
		{Kind: testutil.GestureCancel, ID: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: cx, Y: cy},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		switch frame.Index {
		case 1:
			if downs != 1 || ups != 1 {
				t.Errorf("cancelled touch: downs=%d ups=%d, want 1/1", downs, ups)
			}
			if clicks != 0 || doubles != 0 {
				t.Errorf("cancelled touch: clicks=%d doubles=%d, want 0/0", clicks, doubles)
			}
		case 3:
			if ups != 2 || clicks != 1 {
				t.Errorf("tap after cancel: ups=%d clicks=%d, want 2/1", ups, clicks)
			}
			if doubles != 0 {
				t.Errorf("tap after cancelled touch paired into double-click: doubles=%d", doubles)
			}
		}
	}
	problems := testutil.RunGesture(t, btn, w, h, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
}

func TestMouseIgnoredWhileTouchDown(t *testing.T) {
	const w, h = 200, 100
	root := testutil.NewFakeLeaf("mouseignore", w, h)
	downs, ups, clicks, moves := 0, 0, 0, 0
	root.OnMouseDown = func(*core.MouseEvent) { downs++ }
	root.OnMouseUp = func(*core.MouseEvent) { ups++ }
	root.OnClick = func(*core.MouseEvent) { clicks++ }
	root.OnMouseMove = func(*core.MouseMoveEvent) { moves++ }

	const touchX, touchY = 50, 50
	const mouseX, mouseY = 150, 50
	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: touchX, Y: touchY},
		{Kind: testutil.GestureMove, X: mouseX, Y: mouseY},
		{Kind: testutil.GesturePress, Button: core.MouseButtonLeft, X: mouseX, Y: mouseY},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureRelease, Button: core.MouseButtonLeft, X: mouseX, Y: mouseY},
	}}
	pts := touchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		switch frame.Index {
		case 1:
			if downs != 1 || ups != 0 || clicks != 0 || moves != 0 {
				t.Errorf("mouse move during touch: downs=%d ups=%d clicks=%d moves=%d", downs, ups, clicks, moves)
			}
		case 2:
			if downs != 1 || ups != 0 || clicks != 0 || moves != 0 {
				t.Errorf("mouse press during touch: downs=%d ups=%d clicks=%d moves=%d", downs, ups, clicks, moves)
			}
		case 3:
			if downs != 1 || ups != 1 || clicks != 1 || moves != 0 {
				t.Errorf("touch lift: downs=%d ups=%d clicks=%d moves=%d, want 1/1/1/0", downs, ups, clicks, moves)
			}
		case 4:
			if downs != 1 || ups != 1 || clicks != 1 || moves != 0 {
				t.Errorf("ignored mouse release: downs=%d ups=%d clicks=%d moves=%d, want 1/1/1/0", downs, ups, clicks, moves)
			}
		}
	}
	problems := testutil.RunGesture(t, root, w, h, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
}

func TestTouchIgnoredWhileMouseHeld(t *testing.T) {
	const w, h = 200, 100
	root := testutil.NewFakeLeaf("touchignored", w, h)
	downs, ups, clicks, moves := 0, 0, 0, 0
	root.OnMouseDown = func(*core.MouseEvent) { downs++ }
	root.OnMouseUp = func(*core.MouseEvent) { ups++ }
	root.OnClick = func(*core.MouseEvent) { clicks++ }
	root.OnMouseMove = func(*core.MouseMoveEvent) { moves++ }

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: 50, Y: 50},
		{Kind: testutil.GesturePress, Button: core.MouseButtonLeft, X: 50, Y: 50},
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 50},
		{Kind: testutil.GestureTouch, ID: 1, X: 120, Y: 50},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	pts := touchPoints(g)
	type counts struct{ downs, ups, clicks, moves int }
	snapshot := func() counts { return counts{downs, ups, clicks, moves} }
	var frozen counts
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		switch frame.Index {
		case 1:
			if downs != 1 {
				t.Errorf("mouse press: downs=%d, want 1", downs)
			}
			frozen = snapshot()
		case 2, 3, 4:
			if snapshot() != frozen {
				t.Errorf("touch while mouse held changed events at frame %d: %+v vs %+v", frame.Index, snapshot(), frozen)
			}
		}
	}
	problems := testutil.RunGesture(t, root, w, h, g, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
}
