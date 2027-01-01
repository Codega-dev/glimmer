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
