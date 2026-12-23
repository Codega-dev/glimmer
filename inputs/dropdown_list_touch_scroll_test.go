package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// newDropdownTouchEnv builds the dispatcher + script input pair the dropdown
// touch tests drive, installed as active (both restored on cleanup).
func newDropdownTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

// dropdownTouchPoints is every point the gesture's touch steps visit.
func dropdownTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runDropdownTouchGesture runs g through a fresh dispatcher and checks the
// hit-test property on every frame for every point the touch steps visit.
func runDropdownTouchGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newDropdownTouchEnv(t)
	pts := dropdownTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

// TestDropdownListSwipeScrolls scripts swipes through core.Scroller. The pan
// reaches dropdownList — the list Tree declines (it scrolls no axis of its
// own), so the classifier walks up to the body — and the offset moves by
// exactly the finger distance, read after the lift: every scripted swipe rests
// the finger still for 5 frames before lifting, so the pan's last frame
// deltas are (0, 0) and no fling starts. A panning touch never delivers its
// press, so nothing is clicked or activated. The second swipe runs past the
// end of the list: the offset clamps at maxScroll and the remainder is
// dropped — the popup body has no scrolling ancestor for it to chain to — and
// the rows still see no press or activation.
func TestDropdownListSwipeScrolls(t *testing.T) {
	d := newDropdownList("dl-swipe")
	setRowsFor(d.list, 100)
	d.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	rh := d.rowHeight()
	if rh <= 0 {
		t.Fatalf("rowHeight=%d, want > 0", rh)
	}
	bodyH := 100*rh - 60 // maxScroll = 60 px: a swipe inside the body can run past the end

	// The list Tree declines the swipe's direction; the body accepts it.
	at := render.Point{X: 60, Y: 150}
	if d.list.CanScroll(at, 0, 1) {
		t.Fatal("list Tree CanScroll(0, 1) = true, want false — the pan would not reach dropdownList")
	}
	if !d.CanScroll(at, 0, 1) {
		t.Fatal("dropdownList CanScroll(0, 1) = false at the top of the body, want true")
	}
	if d.CanScroll(at, 0, 0) {
		t.Fatal("CanScroll(at, 0, 0) = true, want false")
	}
	if rx, ry := d.ScrollBy(0, 0); rx != 0 || ry != 0 {
		t.Fatalf("ScrollBy(0, 0) = (%d, %d), want (0, 0)", rx, ry)
	}
	if d.scrollY != 0 || d.list.ScrollY != 0 {
		t.Fatalf("ScrollBy(0, 0) moved the offset: scrollY=%d list.ScrollY=%d", d.scrollY, d.list.ScrollY)
	}

	activations := 0
	d.list.activateOnClick = true
	d.list.SubscribeActivated(func(ev RowActivated) { activations++ })
	downs, ups, clicks := 0, 0, 0
	origDown := d.list.OnMouseDown
	d.list.OnMouseDown = func(ev *core.MouseEvent) {
		downs++
		if origDown != nil {
			origDown(ev)
		}
	}
	origUp := d.list.OnMouseUp
	d.list.OnMouseUp = func(ev *core.MouseEvent) {
		ups++
		if origUp != nil {
			origUp(ev)
		}
	}
	origClick := d.list.OnClick
	d.list.OnClick = func(ev *core.MouseEvent) {
		clicks++
		if origClick != nil {
			origClick(ev)
		}
	}
	noEvents := func(what string) {
		t.Helper()
		if downs != 0 || ups != 0 || clicks != 0 || activations != 0 {
			t.Fatalf("%s: down=%d up=%d click=%d activated=%d, want all 0", what, downs, ups, clicks, activations)
		}
	}

	// Swipe 1: finger up 20 px from the top — exactly the offset change.
	g1 := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 130},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runDropdownTouchGesture(t, d, 240, bodyH, g1)
	if d.scrollY != 20 {
		t.Fatalf("scrollY after a 20 px swipe = %d, want 20", d.scrollY)
	}
	if d.list.ScrollY != d.scrollY {
		t.Fatalf("List.ScrollY=%d not synced to dropdownList.scrollY=%d", d.list.ScrollY, d.scrollY)
	}
	noEvents("during the 20 px swipe")

	// Swipe 2: finger up 90 px from scrollY=20 — past the end (maxScroll=60).
	// The offset clamps at 60; the 50 px remainder has no scroller to chain to
	// and is dropped, and the popup stays open (no press or activation).
	g2 := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 60},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runDropdownTouchGesture(t, d, 240, bodyH, g2)
	if d.scrollY != 60 {
		t.Fatalf("scrollY after a swipe past the end = %d, want maxScroll 60", d.scrollY)
	}
	if d.list.ScrollY != d.scrollY {
		t.Fatalf("List.ScrollY=%d not synced to dropdownList.scrollY=%d", d.list.ScrollY, d.scrollY)
	}
	noEvents("during the past-the-end swipe")
}
