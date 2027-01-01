package dispatch

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestFocusVisible pins what shows the focus and what hides it, and that the
// focused widget is repainted exactly when that changes.
func TestFocusVisible(t *testing.T) {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 100, H: 100})
	w := core.NewBaseWidget("w")
	w.Focusable = true
	w.SetBounds(render.Rect{W: 50, H: 50})
	root.AddChild(w)

	d := NewDispatcher()
	d.SetFocus(w)
	if !d.FocusVisible() {
		t.Fatal("hidden before the first press, want shown")
	}
	press := func(b core.MouseButton) func() {
		return func() { d.SimulateClick(root, b, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now()) }
	}
	key := func(k core.Key, m core.Modifiers) func() { return func() { d.SimulateKeyDown(root, k, m) } }
	for _, step := range []struct {
		name string
		do   func()
		want bool
	}{
		{"click", press(core.MouseButtonLeft), false},
		{"Shift alone", key(core.KeyShift, core.ModShift), false},
		{"Ctrl+C", key(core.KeyC, core.ModCtrl), false},
		{"Cmd+C", key(core.KeyC, core.ModMeta), false},
		{"Alt+Left", key(core.KeyArrowLeft, core.ModAlt), false},
		{"Shift+Left", key(core.KeyArrowLeft, core.ModShift), true},
		{"Ctrl+C after a key", key(core.KeyC, core.ModCtrl), true},
		{"right click", press(core.MouseButtonRight), false},
		{"letter", key(core.KeyC, 0), true},
	} {
		before := d.FocusVisible()
		w.DrawCachedSelf(canvas.NewCPUSurface(100, 100), func(canvas.Surface) {}) // as painted
		step.do()
		if got := d.FocusVisible(); got != step.want {
			t.Errorf("after %s: shown %v, want %v", step.name, got, step.want)
		}
		if got := w.NeedsRepaint(); got != (before != step.want) {
			t.Errorf("after %s: focused widget repainted %v, want %v", step.name, got, before != step.want)
		}
		if d.Focused() != core.Widget(w) {
			t.Fatalf("after %s: the focus moved", step.name)
		}
	}
}

// A shortcut that moves the focus shows it, and the widget that gets it is told
// so in time: a ToolTip decides in OnFocus. One that takes the focus away, or that
// runs while the focus stays, shows nothing.
func TestShortcutThatMovesTheFocusShowsIt(t *testing.T) {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 100, H: 100})
	a, b := core.NewBaseWidget("a"), core.NewBaseWidget("b")
	for _, w := range []*core.BaseWidget{a, b} {
		w.Focusable = true
		root.AddChild(w)
	}
	a.SetBounds(render.Rect{W: 50, H: 50})

	for _, c := range []struct {
		name string
		key  core.Key
		mods core.Modifiers
		to   core.Widget
		want bool
	}{
		{"Ctrl+K to another widget", core.KeyK, core.ModCtrl, b, true},
		{"Cmd+K to another widget", core.KeyK, core.ModMeta, b, true},
		{"Ctrl+K to the same widget", core.KeyK, core.ModCtrl, a, false},
		{"Ctrl+K to nothing", core.KeyK, core.ModCtrl, nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := NewDispatcher()
			d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
			if d.Focused() != core.Widget(a) || d.FocusVisible() {
				t.Fatal("the click did not focus a, unmarked")
			}
			root.OnKeyDown = func(*core.KeyEvent) { d.SetFocus(c.to) }
			told := false
			b.OnFocus = func(ev *core.FocusEvent) { told = ev.Gained && d.FocusVisible() }
			d.SimulateKeyDown(root, c.key, c.mods)
			if got := d.FocusVisible(); got != c.want {
				t.Errorf("shown %v, want %v", got, c.want)
			}
			if told != c.want {
				t.Errorf("shown when the widget got the focus: %v, want %v", told, c.want)
			}
			// After the key a focus that the program moves follows the last press.
			d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
			d.SetFocus(b)
			if d.FocusVisible() {
				t.Error("a focus moved after a click is shown")
			}
		})
	}
}
