package dispatch

import (
	"context"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// actionTestSetup builds root > child, focuses child, declares "save" with
// a scoped handler, and binds Ctrl+S to it. It installs the registry and
// restores a nil one on cleanup.
func actionTestSetup(t *testing.T) (*Dispatcher, core.Widget, core.Widget, *int) {
	t.Helper()
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	child := core.NewBaseWidget("child")
	child.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	root.AddChild(child)

	d := NewDispatcher()
	prevActive := SetActiveDispatcher(d)
	t.Cleanup(func() { SetActiveDispatcher(prevActive) })
	d.SetFocus(child)

	reg := action.New()
	if err := reg.Declare(action.Action{ID: "save", Label: "Save"}); err != nil {
		t.Fatal(err)
	}
	ran := 0
	if _, err := reg.Handle(child, "save", action.Handler{Run: func(context.Context, action.Args) (action.Result, error) {
		ran++
		return action.Result{}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Bind(action.Chord{Key: core.KeyS, Mods: core.ModCtrl}, "save"); err != nil {
		t.Fatal(err)
	}
	SetActions(reg)
	t.Cleanup(func() { SetActions(nil) })
	return d, root, child, &ran
}

// A bound chord fires when nothing handles the key, from the focused widget.
func TestActionKey_FiresUnhandledChord(t *testing.T) {
	d, root, _, ran := actionTestSetup(t)
	ev := &core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl, When: time.Now()}
	d.handleKeyDown(root, ev)
	if *ran != 1 {
		t.Fatalf("bound chord should fire once, ran %d", *ran)
	}
	if !ev.Handled {
		t.Error("fired action key should mark the event handled")
	}
}

// With nothing focused, the chord fires from the root (app-wide handlers).
func TestActionKey_FiresFromRootWithoutFocus(t *testing.T) {
	d, root, _, ran := actionTestSetup(t)
	_ = ran
	d.SetFocus(nil)
	SetActions(nil)

	reg := action.New()
	if err := reg.Declare(action.Action{ID: "save", Label: "Save"}); err != nil {
		t.Fatal(err)
	}
	appRan := 0
	if _, err := reg.Handle(nil, "save", action.Handler{Run: func(context.Context, action.Args) (action.Result, error) {
		appRan++
		return action.Result{}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Bind(action.Chord{Key: core.KeyS, Mods: core.ModCtrl}, "save"); err != nil {
		t.Fatal(err)
	}
	SetActions(reg)

	ev := &core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl, When: time.Now()}
	d.handleKeyDown(root, ev)
	if appRan != 1 {
		t.Fatalf("app-wide chord with no focus should fire once, ran %d", appRan)
	}
	if !ev.Handled {
		t.Error("fired action key should mark the event handled")
	}
}

// A widget that handles the key first wins: the action does not run.
func TestActionKey_WidgetHandlesFirst(t *testing.T) {
	d, root, child, ran := actionTestSetup(t)
	child.Base().OnKeyDown = func(ev *core.KeyEvent) { ev.Handled = true }
	ev := &core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl, When: time.Now()}
	d.handleKeyDown(root, ev)
	if *ran != 0 {
		t.Fatalf("handled key must not fire the action, ran %d", *ran)
	}
	if !ev.Handled {
		t.Error("event should stay handled by the widget")
	}
}

// Repeat events never fire actions.
func TestActionKey_RepeatDoesNotFire(t *testing.T) {
	d, root, _, ran := actionTestSetup(t)
	ev := &core.KeyEvent{Key: core.KeyS, Modifiers: core.ModCtrl, Repeat: true, When: time.Now()}
	d.handleKeyDown(root, ev)
	if *ran != 0 {
		t.Fatalf("repeat key must not fire the action, ran %d", *ran)
	}
	if ev.Handled {
		t.Error("unfired repeat should leave the event unhandled for Tab/Escape handling")
	}
}

// An unbound key leaves the event alone for the built-in handling.
func TestActionKey_UnboundKeyUnhandled(t *testing.T) {
	d, root, _, ran := actionTestSetup(t)
	ev := &core.KeyEvent{Key: core.KeyQ, Modifiers: core.ModCtrl, When: time.Now()}
	d.handleKeyDown(root, ev)
	if *ran != 0 {
		t.Fatalf("unbound key must not fire the action, ran %d", *ran)
	}
	if ev.Handled {
		t.Error("unbound key should stay unhandled")
	}
}
