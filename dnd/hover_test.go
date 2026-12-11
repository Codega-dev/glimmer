package dnd

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// hoverObserver records drag-hover notifications without accepting any
// payload — the shape a TabView takes on the hover path.
type hoverObserver struct {
	*core.BaseWidget
	calls       int
	lastPayload string
}

func (o *hoverObserver) OnDragHover(at render.Point, payloadType string, _ time.Time) {
	o.calls++
	o.lastPayload = payloadType
}

func TestDragController_NotifiesHoverObserversOffTarget(t *testing.T) {
	tgt := newFakeTarget("hover-tgt", render.Rect{X: 0, Y: 0, W: 1000, H: 1000},
		[]string{"x-hover"}, true)
	obsBase := core.NewBaseWidget("hover-obs")
	obsBase.SetBounds(render.Rect{X: 100, Y: 100, W: 200, H: 32})
	obs := &hoverObserver{BaseWidget: obsBase}
	src := newFakeSource("hover-src", render.Rect{X: 0, Y: 900, W: 50, H: 50},
		&Payload{Type: "x-hover"})
	root := makeRootWith(tgt, src)
	tgt.AddChild(obs)
	obs.SetParent(tgt)

	c := NewController()
	now := time.Now()
	c.OnMouseDown(src, render.Point{X: 10, Y: 910})
	c.OnMouseMove(root, render.Point{X: 30, Y: 910}, now)
	if !c.Active() {
		t.Fatal("setup: drag did not activate past threshold")
	}
	// Hovering the observer must notify it while the drop target stays
	// the outer target — observation never steals the drop.
	c.OnMouseMove(root, render.Point{X: 150, Y: 110}, now)
	if obs.calls != 1 {
		t.Fatalf("observer calls = %d, want 1", obs.calls)
	}
	if obs.lastPayload != "x-hover" {
		t.Fatalf("observer payload = %q, want %q", obs.lastPayload, "x-hover")
	}
	if c.CurrentTarget() != core.Widget(tgt) {
		t.Fatalf("drop target = %v, want the outer target", c.CurrentTarget())
	}
	// Moving off the observer notifies nothing new on it.
	before := obs.calls
	c.OnMouseMove(root, render.Point{X: 500, Y: 500}, now)
	if obs.calls != before {
		t.Fatalf("observer calls grew off-target (%d → %d)", before, obs.calls)
	}
	if c.CurrentTarget() != core.Widget(tgt) {
		t.Fatalf("drop target = %v after moving off observer, want the outer target", c.CurrentTarget())
	}
}

// TestDragController_CancelStopsHoverNotifications is the stale-dwell
// regression: Esc mid-drag must end observation, so a later drag over
// the same observer starts a fresh dwell instead of continuing the
// cancelled one.
func TestDragController_CancelStopsHoverNotifications(t *testing.T) {
	tgt := newFakeTarget("hover-cancel-tgt", render.Rect{X: 0, Y: 0, W: 1000, H: 1000},
		[]string{"x-hover"}, true)
	obsBase := core.NewBaseWidget("hover-cancel-obs")
	obsBase.SetBounds(render.Rect{X: 100, Y: 100, W: 200, H: 32})
	obs := &hoverObserver{BaseWidget: obsBase}
	src := newFakeSource("hover-cancel-src", render.Rect{X: 0, Y: 900, W: 50, H: 50},
		&Payload{Type: "x-hover"})
	root := makeRootWith(tgt, src)
	tgt.AddChild(obs)
	obs.SetParent(tgt)

	c := NewController()
	now := time.Now()
	c.OnMouseDown(src, render.Point{X: 10, Y: 910})
	c.OnMouseMove(root, render.Point{X: 30, Y: 910}, now)
	if !c.Active() {
		t.Fatal("setup: drag did not activate past threshold")
	}
	c.OnMouseMove(root, render.Point{X: 150, Y: 110}, now)
	if obs.calls != 1 {
		t.Fatalf("observer calls = %d, want 1", obs.calls)
	}
	c.Cancel()
	if c.Active() {
		t.Fatal("controller still active after Cancel")
	}
	callsAfterCancel := obs.calls
	c.OnMouseMove(root, render.Point{X: 160, Y: 110}, now)
	if obs.calls != callsAfterCancel {
		t.Fatalf("observer notified after cancel (%d → %d)", callsAfterCancel, obs.calls)
	}
	if c.CurrentTarget() != nil {
		t.Fatalf("current target = %v after cancel, want nil", c.CurrentTarget())
	}
}
