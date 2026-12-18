package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// longPressEvents records the pointer callbacks a long-press test observes.
// frame is the last observed frame index; an event delivered during the next
// DispatchFrame reports frame+1 as its frame.
type longPressEvents struct {
	frame          int
	contextMenu    int
	longPress      int
	mouseUp        int
	click          int
	doubleClick    int
	contextFrame   int
	longPressFrame int
	contextEv      *core.MouseEvent
	longPressEv    *core.MouseEvent
}

func watchLongPress(w core.Widget, handleContext bool) *longPressEvents {
	e := &longPressEvents{frame: -1}
	b := w.Base()
	b.OnContextMenu = func(ev *core.MouseEvent) {
		e.contextMenu++
		e.contextFrame = e.frame + 1
		e.contextEv = ev
		if handleContext {
			ev.Handled = true
		}
	}
	b.OnLongPress = func(ev *core.MouseEvent) {
		e.longPress++
		e.longPressFrame = e.frame + 1
		e.longPressEv = ev
	}
	b.OnMouseUp = func(*core.MouseEvent) { e.mouseUp++ }
	b.OnClick = func(*core.MouseEvent) { e.click++ }
	b.OnDoubleClick = func(*core.MouseEvent) { e.doubleClick++ }
	return e
}

func (e *longPressEvents) observe(f testutil.Frame) { e.frame = f.Index }

func assertContextLongPress(t *testing.T, ev *longPressEvents) {
	t.Helper()
	if ev.contextMenu != 1 {
		t.Fatalf("OnContextMenu fired %d times, want 1", ev.contextMenu)
	}
	if ev.contextFrame != dispatch.LongPressFrames {
		t.Fatalf("OnContextMenu fired in frame %d, want %d", ev.contextFrame, dispatch.LongPressFrames)
	}
	if ev.contextEv == nil {
		t.Fatal("OnContextMenu event is nil")
	}
	if ev.contextEv.Pointer != core.PointerTouch {
		t.Fatalf("OnContextMenu Pointer = %v, want PointerTouch", ev.contextEv.Pointer)
	}
	if ev.contextEv.Button != core.MouseButtonRight {
		t.Fatalf("OnContextMenu Button = %v, want MouseButtonRight", ev.contextEv.Button)
	}
	if ev.mouseUp != 1 {
		t.Fatalf("OnMouseUp fired %d times, want 1", ev.mouseUp)
	}
	if ev.click != 0 || ev.doubleClick != 0 {
		t.Fatalf("after a long-press: OnClick=%d OnDoubleClick=%d, want 0 and 0", ev.click, ev.doubleClick)
	}
}

func TestLongPressOpensContextMenu(t *testing.T) {
	usePanLightTheme(t)
	leaf := testutil.NewFakeLeaf("lp-scroll-leaf", 200, 80)
	ev := watchLongPress(leaf, true)
	c := newPanContainer("lp-scroller", false, true,
		leaf,
		testutil.NewFakeLeaf("lp-scroller-tail", 200, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, ev.observe)
	assertContextLongPress(t, ev)
}

func TestLongPressWithoutScroller(t *testing.T) {
	leaf := testutil.NewFakeLeaf("lp-no-scroll-leaf", 200, 100)
	ev := watchLongPress(leaf, true)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, leaf, 200, 100, g, ev.observe)
	assertContextLongPress(t, ev)
}

func TestShortHoldIsTap(t *testing.T) {
	usePanLightTheme(t)
	leaf := testutil.NewFakeLeaf("lp-tap-leaf", 200, 80)
	ev := watchLongPress(leaf, true)
	c := newPanContainer("lp-tap-scroller", false, true,
		leaf,
		testutil.NewFakeLeaf("lp-tap-tail", 200, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames - 1},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, ev.observe)
	if ev.click != 1 {
		t.Fatalf("lifted in frame %d: OnClick fired %d times, want 1", dispatch.LongPressFrames, ev.click)
	}
	if ev.contextMenu != 0 || ev.longPress != 0 {
		t.Fatalf("short hold fired OnContextMenu=%d OnLongPress=%d, want 0 and 0", ev.contextMenu, ev.longPress)
	}
}

func TestLongPressPreventedBySlopSecondFingerOrCancel(t *testing.T) {
	t.Run("Slop", func(t *testing.T) {
		usePanLightTheme(t)
		leaf := testutil.NewFakeLeaf("lp-slop-leaf", 200, 80)
		ev := watchLongPress(leaf, true)
		c := newPanContainer("lp-slop-scroller", false, true,
			leaf,
			testutil.NewFakeLeaf("lp-slop-tail", 200, 400),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
			{Kind: testutil.GestureWait, Frames: 9},
			{Kind: testutil.GestureTouch, ID: 1, X: 59, Y: 20},
			{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
			{Kind: testutil.GestureWait, Frames: 25},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTouchPanGesture(t, c, 240, 200, g, ev.observe)
		if ev.contextMenu != 0 || ev.longPress != 0 {
			t.Fatalf("slop-past touch fired OnContextMenu=%d OnLongPress=%d, want 0 and 0", ev.contextMenu, ev.longPress)
		}
	})

	t.Run("SecondFinger", func(t *testing.T) {
		usePanLightTheme(t)
		leaf := testutil.NewFakeLeaf("lp-second-leaf", 200, 80)
		ev := watchLongPress(leaf, true)
		c := newPanContainer("lp-second-scroller", false, true,
			leaf,
			testutil.NewFakeLeaf("lp-second-tail", 200, 400),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
			{Kind: testutil.GestureWait, Frames: 9},
			{Kind: testutil.GestureTouch, ID: 2, X: 100, Y: 20},
			{Kind: testutil.GestureWait, Frames: 25},
			{Kind: testutil.GestureLift, ID: 2},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runTouchPanGesture(t, c, 240, 200, g, ev.observe)
		if ev.contextMenu != 0 || ev.longPress != 0 {
			t.Fatalf("second-finger touch fired OnContextMenu=%d OnLongPress=%d, want 0 and 0", ev.contextMenu, ev.longPress)
		}
	})

	t.Run("Cancel", func(t *testing.T) {
		usePanLightTheme(t)
		leaf := testutil.NewFakeLeaf("lp-cancel-leaf", 200, 80)
		ev := watchLongPress(leaf, true)
		c := newPanContainer("lp-cancel-scroller", false, true,
			leaf,
			testutil.NewFakeLeaf("lp-cancel-tail", 200, 400),
		)
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 20},
			{Kind: testutil.GestureWait, Frames: 19},
			{Kind: testutil.GestureCancel, ID: 1},
			{Kind: testutil.GestureWait, Frames: 15},
		}}
		runTouchPanGesture(t, c, 240, 200, g, ev.observe)
		if ev.contextMenu != 0 || ev.longPress != 0 {
			t.Fatalf("cancelled touch fired OnContextMenu=%d OnLongPress=%d, want 0 and 0", ev.contextMenu, ev.longPress)
		}
	})
}

func TestEarlyMovePansNoMenu(t *testing.T) {
	usePanLightTheme(t)
	leaf := testutil.NewFakeLeaf("lp-early-leaf", 200, 150)
	ev := watchLongPress(leaf, true)
	c := newPanContainer("lp-early-scroller", false, true,
		leaf,
		testutil.NewFakeLeaf("lp-early-tail", 200, 400),
	)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 100},
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 96},
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 92},
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 88},
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 84},
		{Kind: testutil.GestureTouch, ID: 1, X: 50, Y: 80},
		{Kind: testutil.GestureWait, Frames: 30},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTouchPanGesture(t, c, 240, 200, g, ev.observe)
	if _, y := c.ScrollOffset(); y != 20 {
		t.Fatalf("early move scrolled to y=%d, want 20", y)
	}
	if ev.contextMenu != 0 || ev.longPress != 0 || ev.click != 0 {
		t.Fatalf("early move fired OnContextMenu=%d OnLongPress=%d OnClick=%d, want 0", ev.contextMenu, ev.longPress, ev.click)
	}
}

func TestLongPressMoveClosesOnlyItsMenu(t *testing.T) {
	d := newDispatcherWithPopup(t)
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })

	first := newFakePopup("lp-popup-first", render.Rect{X: 100, Y: 100, W: 200, H: 100})
	var second *fakePopup
	ctxCount := 0
	first.OnContextMenu = func(ev *core.MouseEvent) {
		ctxCount++
		second = newFakePopup("lp-popup-second", render.Rect{X: 320, Y: 100, W: 120, H: 60})
		popup.ShowPopup(second)
		ev.Handled = true
	}
	popup.ShowPopup(first)

	root := testutil.NewFakeLeaf("lp-popup-main", 600, 400)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 150, Y: 150},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureTouch, ID: 1, X: 170, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 190, Y: 150},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	for _, p := range testutil.RunGesture(t, root, 600, 400, g, nil, d, si) {
		t.Error(p)
	}
	if ctxCount != 1 {
		t.Fatalf("OnContextMenu fired %d times, want 1", ctxCount)
	}
	if second == nil {
		t.Fatal("the long-press did not show the second popup")
	}
	if second.dismissCalls != 1 {
		t.Fatalf("second popup dismissed %d times, want 1", second.dismissCalls)
	}
	if first.dismissCalls != 0 {
		t.Fatalf("first popup dismissed %d times, want 0 (only the second should close)", first.dismissCalls)
	}
}

func TestLongPressShowsTooltipWithoutMenu(t *testing.T) {
	usePanLightTheme(t)
	btn := inputs.NewButton("lp-tip-btn", "")
	btn.SetVariant(theme.ButtonIcon)
	btn.SetIconName("info")
	tip := inputs.AttachToolTip(btn, "tip")
	tip.HoverDelay = 5

	d, si := newTouchDispatcher(t)
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 30},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	observe := func(f testutil.Frame) {
		tip.Update()
		want := f.Index == dispatch.LongPressFrames
		if tip.Visible() != want {
			t.Errorf("frame %d: tooltip Visible() = %v, want %v", f.Index, tip.Visible(), want)
		}
	}
	for _, p := range testutil.RunGesture(t, btn, 120, 60, g, observe, d, si) {
		t.Error(p)
	}
}
