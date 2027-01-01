package dispatch_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// fakePopup is a minimal popup.Popup implementation for dispatcher tests.
type fakePopup struct {
	*core.BaseWidget
	dismissCalls int
	clicks       int
}

func newFakePopup(id string, bounds render.Rect) *fakePopup {
	p := &fakePopup{BaseWidget: core.NewBaseWidget(id)}
	p.SetBounds(bounds)
	p.OnMouseDown = func(*core.MouseEvent) { p.clicks++ }
	return p
}

func (p *fakePopup) OnDismiss()            { p.dismissCalls++ }
func (p *fakePopup) Draw(_ canvas.Surface) {}

// newDispatcherWithPopup creates a fresh dispatcher with a popup layer
// wired up, returning the dispatcher and a cleanup function.
func newDispatcherWithPopup(t *testing.T) *dispatch.Dispatcher {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.GlobalDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	return d
}

// TestPopup_ClickInsideRoutesToPopup is the regression guard for the
// dispatcher's popup-layer hit-test: a click whose screen position
// lands inside a registered popup's bounds reaches the popup, NOT a
// sibling widget in the main tree that happens to share the screen
// rect underneath.
func TestPopup_ClickInsideRoutesToPopup(t *testing.T) {
	d := newDispatcherWithPopup(t)

	mainTree := core.NewBaseWidget("main")
	mainTree.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	mainClicks := 0
	mainTree.OnMouseDown = func(*core.MouseEvent) { mainClicks++ }

	p := newFakePopup("p", render.Rect{X: 100, Y: 100, W: 200, H: 100})
	popup.ShowPopup(p)

	d.SimulateMouseDown(mainTree, core.MouseButtonLeft, render.ScreenPoint{X: 150, Y: 150}, core.Modifiers(0), time.Now())
	if p.clicks != 1 {
		t.Errorf("click inside popup: popup got %d clicks, want 1", p.clicks)
	}
	if mainClicks != 0 {
		t.Errorf("click inside popup: main tree got %d clicks, want 0 (popup should shadow)", mainClicks)
	}
}

// TestPopup_ClickOutsideDismisses is the regression guard for the
// "click outside dismisses" convention: a click that misses every
// open popup closes them all, and still propagates to whatever
// widget it landed on (matching desktop menu behaviour).
func TestPopup_ClickOutsideDismisses(t *testing.T) {
	d := newDispatcherWithPopup(t)

	mainTree := core.NewBaseWidget("main")
	mainTree.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	mainClicks := 0
	mainTree.OnMouseDown = func(*core.MouseEvent) { mainClicks++ }

	p := newFakePopup("p", render.Rect{X: 100, Y: 100, W: 200, H: 100})
	popup.ShowPopup(p)

	d.SimulateMouseDown(mainTree, core.MouseButtonLeft, render.ScreenPoint{X: 500, Y: 500}, core.Modifiers(0), time.Now())

	if p.dismissCalls != 1 {
		t.Errorf("click outside should dismiss popup: dismissCalls=%d, want 1", p.dismissCalls)
	}
	if mainClicks != 1 {
		t.Errorf("click outside should ALSO reach main tree: mainClicks=%d, want 1", mainClicks)
	}
}

// TestPopup_RightClickOutsideDismisses is the regression guard for the
// "second context menu opens without closing the first" bug: right-
// clicking outside an open popup (e.g. on a different table row that is
// about to spawn its own context menu) must dismiss the first popup.
// Before the fix, missed-popup dismissal ran only for the left button,
// so context menus stacked up open on repeated right-clicks.
func TestPopup_RightClickOutsideDismisses(t *testing.T) {
	d := newDispatcherWithPopup(t)

	mainTree := core.NewBaseWidget("main")
	mainTree.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	p := newFakePopup("menu", render.Rect{X: 100, Y: 100, W: 200, H: 100})
	popup.ShowPopup(p)

	d.SimulateMouseDown(mainTree, core.MouseButtonRight, render.ScreenPoint{X: 500, Y: 500}, core.Modifiers(0), time.Now())

	if p.dismissCalls != 1 {
		t.Errorf("right-click outside should dismiss popup: dismissCalls=%d, want 1", p.dismissCalls)
	}
}

// TestPopup_ClickRoutesToPopupOverMouseCapture is the modal-dialog
// scenario: a dialog holds mouse capture and a ComboBox inside it opens
// a dropdown (a popup outside the dialog's widget subtree). A click on
// the dropdown must reach the popup, not the capturing dialog —
// otherwise every dropdown inside a modal is read-only.
func TestPopup_ClickRoutesToPopupOverMouseCapture(t *testing.T) {
	d := newDispatcherWithPopup(t)

	mainTree := core.NewBaseWidget("main")
	mainTree.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	modal := core.NewBaseWidget("modal")
	modal.SetBounds(render.Rect{X: 200, Y: 100, W: 400, H: 400})
	modalClicks := 0
	modal.OnMouseDown = func(*core.MouseEvent) { modalClicks++ }
	d.CaptureMouse(modal)

	// Dropdown overlapping the modal, the way a combo's popover does.
	p := newFakePopup("dropdown", render.Rect{X: 250, Y: 200, W: 200, H: 150})
	popup.ShowPopup(p)

	d.SimulateMouseDown(mainTree, core.MouseButtonLeft, render.ScreenPoint{X: 300, Y: 250}, core.Modifiers(0), time.Now())
	if p.clicks != 1 {
		t.Errorf("click on dropdown under capture: popup got %d clicks, want 1", p.clicks)
	}
	if modalClicks != 0 {
		t.Errorf("click on dropdown under capture: capturing modal got %d clicks, want 0", modalClicks)
	}

	// A click that misses the popup still resolves through the capture.
	d.SimulateMouseDown(mainTree, core.MouseButtonLeft, render.ScreenPoint{X: 550, Y: 450}, core.Modifiers(0), time.Now())
	if modalClicks != 1 {
		t.Errorf("click off the dropdown should reach the capturing modal: got %d, want 1", modalClicks)
	}
}

// TestPopup_DismissPopupIsIdempotent guards a pattern the ComboBox
// relies on: calling DismissPopup more than once must not double-fire
// OnDismiss and must not panic on the second call.
func TestPopup_DismissPopupIsIdempotent(t *testing.T) {
	newDispatcherWithPopup(t)

	p := newFakePopup("p", render.Rect{X: 0, Y: 0, W: 100, H: 100})
	popup.ShowPopup(p)
	popup.DismissPopup(p)
	popup.DismissPopup(p) // second call is a no-op

	if p.dismissCalls != 1 {
		t.Errorf("dismiss should fire exactly once across two calls: dismissCalls=%d", p.dismissCalls)
	}
}

// TestClosedByPress pins how long a press answers for the popups it closed: from
// the handlers of the press to those of its click, and no longer. A press that
// was cancelled ends too, and one that closed nothing answers for nothing.
func TestClosedByPress(t *testing.T) {
	d := newDispatcherWithPopup(t)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 200, H: 200})
	var seen []int
	note := func(*core.MouseEvent) { seen = append(seen, len(popup.ClosedByPress())) }
	root.OnMouseDown, root.OnMouseUp, root.OnClick = note, note, note
	at := render.ScreenPoint{X: 10, Y: 10}
	check := func(when string, want ...int) {
		t.Helper()
		if !slices.Equal(seen, want) {
			t.Errorf("%s: the handlers saw %v closed, want %v", when, seen, want)
		}
		if n := len(popup.ClosedByPress()); n != 0 {
			t.Errorf("%s: %d still count as closed by the press", when, n)
		}
		seen = nil
	}

	p := newFakePopup("p", render.Rect{X: 100, Y: 100, W: 50, H: 50})
	popup.ShowPopup(p)
	d.SimulateClick(root, core.MouseButtonLeft, at, 0, time.Now())
	check("a click beside the popup", 1, 1, 1)
	d.SimulateClick(root, core.MouseButtonLeft, at, 0, time.Now())
	check("the next click", 0, 0, 0)

	in := dispatch.NewScriptInput()
	prev := dispatch.SetInputSource(in)
	t.Cleanup(func() { dispatch.SetInputSource(prev) })
	popup.ShowPopup(p)
	in.Touch(1, at.X, at.Y)
	d.DispatchFrame(root)
	in.NextFrame()
	in.CancelTouch(1)
	d.DispatchFrame(root)
	check("a finger that was cancelled", 1, 1)

	popup.ShowPopup(p)
	d.SimulateMouseDown(root, core.MouseButtonLeft, at, 0, time.Now())
	popup.ClosedByPress()[0] = nil
	if got := popup.ClosedByPress(); len(got) != 1 || got[0] != popup.Popup(p) {
		t.Errorf("a caller changed the list: %v", got)
	}
	d.SimulateMouseUp(root, core.MouseButtonLeft, at, 0, time.Now())
	check("a press and its release", 1, 1, 1)
}

// A key ends what the press before it answers for, so that the key can open what
// the press closed, also when the release of the press never came. A modifier is
// part of the click it is held for.
func TestAKeyEndsClosedByPress(t *testing.T) {
	d := newDispatcherWithPopup(t)
	in := dispatch.NewScriptInput()
	prev := dispatch.SetInputSource(in)
	t.Cleanup(func() { dispatch.SetInputSource(prev) })
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 200, H: 200})
	p := newFakePopup("p", render.Rect{X: 100, Y: 100, W: 50, H: 50})
	popup.ShowPopup(p)
	d.SimulateMouseDown(root, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
	for _, c := range []struct {
		key  core.Key
		want int
	}{{core.KeyShift, 1}, {core.KeyEnter, 0}} {
		in.SetKey(c.key, true)
		d.DispatchFrame(root)
		in.NextFrame()
		if got := len(popup.ClosedByPress()); got != c.want {
			t.Errorf("after key %v: %d count as closed by the press, want %d", c.key, got, c.want)
		}
	}
}
