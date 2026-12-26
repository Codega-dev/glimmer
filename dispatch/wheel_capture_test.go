package dispatch

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestWheel_ReachesHoveredContentInsideACapturingModal is the regression for
// "you can't scroll the dialog unless you click something inside it first".
//
// A shown Dialog captures the mouse for its whole lifetime so the page behind
// it stays inert. dispatchWheel used to send the wheel straight to the
// capturing widget, so the dialog's own scrollable content never saw it — the
// wheel only started working once an unrelated click (a checkbox press, which
// captures and then releases) happened to leave the capture clear.
//
// The wheel belongs to what the cursor is over, scoped to the capture.
func TestWheel_ReachesHoveredContentInsideACapturingModal(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher

	modal := core.NewBaseWidget("modal")
	modal.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	content := core.NewBaseWidget("content")
	content.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	modal.AddChild(content)

	modalWheels, contentWheels := 0, 0
	modal.OnWheel = func(*core.WheelEvent) { modalWheels++ }
	content.OnWheel = func(ev *core.WheelEvent) { contentWheels++; ev.Handled = true }

	prevIn := SetInputSource(&ScriptInput{WheelY: -1})
	t.Cleanup(func() { SetInputSource(prevIn) })

	// The modal holds the capture (Dialog.Show does this) and the cursor is
	// over its content — exactly the state the wizard opens in.
	d.CaptureMouse(modal)
	d.hoverTarget = content
	d.dispatchWheel(render.ScreenPoint{X: 50, Y: 50}, time.Now())

	if contentWheels != 1 {
		t.Errorf("content under the cursor got %d wheel events, want 1 — a captured modal must not swallow the scroll", contentWheels)
	}
	if modalWheels != 0 {
		t.Errorf("content handled the wheel, so the modal should not also see it; got %d", modalWheels)
	}
}

// TestMouseMove_ReachesHoveredContentInsideACapturingModal is the regression
// for "hover on the dropdown doesn't change the colour". A list highlights its
// row from OnMouseMove; with a Dialog capturing for as long as it is shown,
// the move went to the dialog and bubbled upward, so the popup list under the
// cursor never saw it and no row ever lit up.
func TestMouseMove_ReachesHoveredContentInsideACapturingModal(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher

	modal := core.NewBaseWidget("modal")
	modal.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	list := core.NewBaseWidget("list")
	list.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	modal.AddChild(list)

	listMoves := 0
	list.OnMouseMove = func(*core.MouseMoveEvent) { listMoves++ }

	d.CaptureMouse(modal)
	d.hoverTarget = list
	d.cursorValid = true
	d.lastCursor = render.ScreenPoint{X: 10, Y: 10}
	d.dispatchMouseMove(modal, render.ScreenPoint{X: 50, Y: 50}, time.Now())

	if listMoves != 1 {
		t.Errorf("list under the cursor got %d moves, want 1 — without it the row never highlights", listMoves)
	}
}

// TestWheel_OutsideACapturingModalGoesToTheModal: the capture is still
// exclusive. With the cursor outside it, updateHover resolves hoverTarget to
// the capturing widget itself, so the wheel lands there and never reaches the
// inert page behind.
func TestWheel_OutsideACapturingModalGoesToTheModal(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher

	page := core.NewBaseWidget("page")
	page.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	modal := core.NewBaseWidget("modal")
	modal.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	pageWheels, modalWheels := 0, 0
	page.OnWheel = func(*core.WheelEvent) { pageWheels++ }
	modal.OnWheel = func(*core.WheelEvent) { modalWheels++ }

	prevIn := SetInputSource(&ScriptInput{WheelY: -1})
	t.Cleanup(func() { SetInputSource(prevIn) })

	d.CaptureMouse(modal)
	// Cursor well outside the modal: capturedOrHitTest finds no child hit, so
	// hover resolves to the capturing widget.
	d.updateHover(page, render.ScreenPoint{X: 300, Y: 300}, time.Now())
	d.dispatchWheel(render.ScreenPoint{X: 300, Y: 300}, time.Now())

	if modalWheels != 1 {
		t.Errorf("modal got %d wheel events, want 1", modalWheels)
	}
	if pageWheels != 0 {
		t.Errorf("page behind a modal must stay inert, got %d wheel events", pageWheels)
	}
}

// A device that reports no number, or an infinite one, moves nothing; its other
// axis still counts.
func TestWheel_BrokenMovementIsNone(t *testing.T) {
	prev := SetActiveDispatcher(NewDispatcher())
	t.Cleanup(func() { SetActiveDispatcher(prev) })
	d := globalDispatcher
	w := core.NewBaseWidget("w")
	w.SetBounds(render.Rect{W: 100, H: 100})
	var got []float64
	w.OnWheel = func(ev *core.WheelEvent) { got = append(got, ev.DX, ev.DY) }
	in := &ScriptInput{}
	prevIn := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prevIn) })
	d.hoverTarget = w
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		in.SetWheel(0, bad)
		d.dispatchWheel(render.ScreenPoint{X: 5, Y: 5}, time.Now())
		if len(got) != 0 {
			t.Errorf("a wheel of %v reached the widget: %v", bad, got)
		}
		in.SetWheel(bad, 2)
		d.dispatchWheel(render.ScreenPoint{X: 5, Y: 5}, time.Now())
		if !slices.Equal(got, []float64{0, 2}) {
			t.Errorf("a wheel of %v and 2 reached the widget as %v, want 0 and 2", bad, got)
		}
		got = nil
	}
}
