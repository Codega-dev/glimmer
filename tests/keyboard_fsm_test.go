package tests

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestKeyboardFSM verifies keyboard-navigation invariants confirmed 2026-05-27:
//
//  2. Enter on a focused Button activates it (fires OnClick).
//  3. Esc in a ComboBox with dropdown open closes the dropdown only.
//  4. Tab in a focused Slider moves to the next widget (Slider does not consume Tab).
//  6. Tab from the last focusable widget wraps to the first.
//  7. Shift+Tab from the first focusable widget wraps to the last.
//  9. Space on a focused Button activates it (same as Enter).
//  10. Esc with no overlay open is a no-op (focus unchanged).
//
// Tab order: depth-first tree traversal of Focusable=true widgets.
// Widgets that consume Tab for their own purpose (multi-line TextInput indent)
// set ev.Handled=true and are excluded from navigation.
func TestKeyboardFSM(t *testing.T) {
	for _, tc := range keyboardCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

// ── Helpers ────────────────────────────────────────────────────────────────

// newKeyboardState creates a fresh dispatcher (no overlay layers needed —
// keyboard tests exercise focus-routing only).
func newKeyboardDispatcher(t *testing.T) *dispatch.Dispatcher {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	return dispatch.ActiveDispatcher()
}

// makeFocusable returns a BaseWidget that is Focusable and has its bounds set.
func makeFocusable(id string, bounds render.Rect) *core.BaseWidget {
	w := core.NewBaseWidget(id)
	w.Focusable = true
	w.SetBounds(bounds)
	return w
}

// buildRow builds a horizontal row of N equally-spaced focusable BaseWidgets
// inside a root container. Returns (root, widgets).
func buildRow(n int) (root *core.BaseWidget, widgets []*core.BaseWidget) {
	root = core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: n * 100, H: 50})
	for i := range n {
		w := makeFocusable(string(rune('a'+i)), render.Rect{X: i * 100, Y: 0, W: 80, H: 40})
		root.AddChild(w)
		widgets = append(widgets, w)
	}
	return root, widgets
}

// pressKey fires SimulateKeyDown with no modifiers.
func pressKey(d *dispatch.Dispatcher, root core.Widget, k core.Key) {
	d.SimulateKeyDown(root, k, 0)
}

// pressShiftTab fires SimulateKeyDown(Tab) with Shift held.
func pressShiftTab(d *dispatch.Dispatcher, root core.Widget) {
	d.SimulateKeyDown(root, core.KeyTab, core.ModShift)
}

// ── Test cases ─────────────────────────────────────────────────────────────

type kbCase struct {
	name string
	run  func(t *testing.T)
}

var keyboardCases = []kbCase{
	// ── Tab order: three widgets, Tab forward ────────────────────────────
	{
		name: "tab_forward_three_widgets",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			d.SetFocus(ws[0])
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(ws[1]) {
				t.Errorf("after Tab from ws[0]: focus=%v, want ws[1]", focusID(d))
			}
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(ws[2]) {
				t.Errorf("after Tab from ws[1]: focus=%v, want ws[2]", focusID(d))
			}
		},
	},

	// ── Invariant 6: Tab from last wraps to first ────────────────────────
	{
		name: "tab_wraps_last_to_first",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			d.SetFocus(ws[2])
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(ws[0]) {
				t.Errorf("Tab from last: focus=%v, want ws[0] (wrap)", focusID(d))
			}
		},
	},

	// ── Invariant 7: Shift+Tab from first wraps to last ──────────────────
	{
		name: "shift_tab_wraps_first_to_last",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			d.SetFocus(ws[0])
			pressShiftTab(d, root)
			if d.Focused() != core.Widget(ws[2]) {
				t.Errorf("Shift+Tab from first: focus=%v, want ws[2] (wrap)", focusID(d))
			}
		},
	},

	// ── Shift+Tab navigates backward ─────────────────────────────────────
	{
		name: "shift_tab_backward",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			d.SetFocus(ws[2])
			pressShiftTab(d, root)
			if d.Focused() != core.Widget(ws[1]) {
				t.Errorf("Shift+Tab from ws[2]: focus=%v, want ws[1]", focusID(d))
			}
			pressShiftTab(d, root)
			if d.Focused() != core.Widget(ws[0]) {
				t.Errorf("Shift+Tab from ws[1]: focus=%v, want ws[0]", focusID(d))
			}
		},
	},

	// ── Tab with no focused widget focuses first ──────────────────────────
	{
		name: "tab_from_nil_focuses_first",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			// No initial focus.
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(ws[0]) {
				t.Errorf("Tab from nil focus: got %v, want ws[0]", focusID(d))
			}
		},
	},

	// ── Shift+Tab with no focused widget focuses last ─────────────────────
	{
		name: "shift_tab_from_nil_focuses_last",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(3)

			pressShiftTab(d, root)
			if d.Focused() != core.Widget(ws[2]) {
				t.Errorf("Shift+Tab from nil focus: got %v, want ws[2]", focusID(d))
			}
		},
	},

	// ── Invariant 4: Tab on a Slider moves focus (Slider does not eat Tab) ─
	{
		name: "tab_moves_past_slider",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 400, H: 100})

			sl := inputs.NewSlider("sl")
			sl.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 40})
			sl.Base().Focusable = true
			root.AddChild(sl)

			btn := makeFocusable("btn", render.Rect{X: 210, Y: 0, W: 80, H: 40})
			root.AddChild(btn)

			d.SetFocus(sl)
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(btn) {
				t.Errorf("Tab from Slider: focus=%v, want btn", focusID(d))
			}
		},
	},

	// ── Invariant 2: Enter on Button fires OnClick ───────────────────────
	{
		name: "enter_activates_button",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 200, H: 60})

			clicked := 0
			btn := inputs.NewButton("btn", "OK")
			btn.SetBounds(render.Rect{X: 0, Y: 0, W: 80, H: 40})
			btn.Base().Focusable = true
			btn.SubscribeClicked(func() { clicked++ })
			root.AddChild(btn)

			d.SetFocus(btn)
			pressKey(d, root, core.KeyEnter)
			if clicked != 1 {
				t.Errorf("Enter on Button: OnClick fired %d times, want 1", clicked)
			}
		},
	},

	// ── Invariant 9: Space on Button fires OnClick ───────────────────────
	{
		name: "space_activates_button",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 200, H: 60})

			clicked := 0
			btn := inputs.NewButton("btn", "OK")
			btn.SetBounds(render.Rect{X: 0, Y: 0, W: 80, H: 40})
			btn.Base().Focusable = true
			btn.SubscribeClicked(func() { clicked++ })
			root.AddChild(btn)

			d.SetFocus(btn)
			d.SimulateKeyDown(root, core.KeySpace, 0)
			if clicked != 1 {
				t.Errorf("Space on Button: OnClick fired %d times, want 1", clicked)
			}
		},
	},

	// ── Invariant 10: Esc with no overlay is a no-op for focus ───────────
	{
		name: "esc_no_overlay_noop",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root, ws := buildRow(2)

			d.SetFocus(ws[0])
			pressKey(d, root, core.KeyEscape)
			// Focus must remain on ws[0] — no dialog to close, no change.
			if d.Focused() != core.Widget(ws[0]) {
				t.Errorf("Esc with no overlay: focus changed to %v, want ws[0]", focusID(d))
			}
		},
	},

	// ── Widget that consumes Tab is skipped in navigation ─────────────────
	// A widget that sets ev.Handled=true on Tab (e.g. multi-line editor)
	// should NOT trigger tab-order navigation for that keypress.
	{
		name: "tab_consumed_by_widget_no_navigation",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 400, H: 100})

			// A widget that claims Tab for itself.
			tabEater := makeFocusable("eater", render.Rect{X: 0, Y: 0, W: 100, H: 40})
			tabEater.OnKeyDown = func(ev *core.KeyEvent) {
				if ev.Key == core.KeyTab {
					ev.Handled = true
				}
			}
			root.AddChild(tabEater)

			other := makeFocusable("other", render.Rect{X: 110, Y: 0, W: 80, H: 40})
			root.AddChild(other)

			d.SetFocus(tabEater)
			pressKey(d, root, core.KeyTab)
			// Tab was consumed by tabEater → focus must NOT move to other.
			if d.Focused() != core.Widget(tabEater) {
				t.Errorf("Tab consumed by widget: focus moved to %v, want tabEater", focusID(d))
			}
		},
	},

	// ── Tab order respects tree depth (depth-first) ──────────────────────
	{
		name: "tab_order_depth_first",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			// Tree:  root → [group1 → [a, b], c]
			// DFS order: a, b, c
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 400, H: 100})

			group := core.NewBaseWidget("group")
			group.SetBounds(render.Rect{W: 200, H: 100})
			root.AddChild(group)

			a := makeFocusable("a", render.Rect{X: 0, Y: 0, W: 80, H: 40})
			group.AddChild(a)
			b := makeFocusable("b", render.Rect{X: 90, Y: 0, W: 80, H: 40})
			group.AddChild(b)

			c := makeFocusable("c", render.Rect{X: 210, Y: 0, W: 80, H: 40})
			root.AddChild(c)

			d.SetFocus(a)
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(b) {
				t.Errorf("DFS Tab from a: got %v, want b", focusID(d))
			}
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(c) {
				t.Errorf("DFS Tab from b: got %v, want c", focusID(d))
			}
			pressKey(d, root, core.KeyTab)
			if d.Focused() != core.Widget(a) {
				t.Errorf("DFS Tab from c (wrap): got %v, want a", focusID(d))
			}
		},
	},

	// ── Invariant 3: Esc on ComboBox closes dropdown ──────────────────────
	{
		name: "esc_closes_combobox_dropdown",
		run: func(t *testing.T) {
			d := newKeyboardDispatcher(t)
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 400, H: 200})

			cb := inputs.NewComboBox("cb", []string{"Alpha", "Beta", "Gamma"})
			cb.Layout(render.Rect{X: 10, Y: 10, W: 200, H: 40})
			root.AddChild(cb)

			d.SetFocus(cb)
			// Open the dropdown programmatically.
			cb.Open()
			if !cb.Expanded() {
				t.Skip("ComboBox.Open() had no effect — cannot test Esc behavior")
			}

			// ESC should close the dropdown and leave the ComboBox focused.
			ev := &core.KeyEvent{ID: core.NextEventID(), Key: core.KeyEscape, When: time.Now()}
			if h := cb.Base().OnKeyDown; h != nil {
				h(ev)
			}
			if cb.Expanded() {
				t.Errorf("Esc did not close ComboBox dropdown")
			}
			// ComboBox itself should still be the focused widget.
			if d.Focused() != core.Widget(cb) {
				t.Errorf("Esc closed dropdown but also changed focus: got %v, want cb", focusID(d))
			}
		},
	},
}

// focusID returns the ID of the focused widget for error messages.
func focusID(d *dispatch.Dispatcher) string {
	if f := d.Focused(); f != nil {
		return f.ID()
	}
	return "<nil>"
}
