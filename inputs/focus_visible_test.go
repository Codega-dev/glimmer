package inputs

import (
	"bytes"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
)

// openerRig is a button that opens a menu, and has a tooltip, above another
// button. There is room around each for its ring.
type openerRig struct {
	*pickRig
	opener, next *Button
	tip          *ToolTip
	rest         []byte
}

func newOpenerRig(t *testing.T) *openerRig {
	t.Helper()
	applyDefaultTheme(t)
	box := NewContainer("box")
	o := &openerRig{opener: NewButton("opener", "More"), next: NewButton("next", "Next")}
	for _, b := range []*Button{o.opener, o.next} {
		pad := NewContainer(b.ID() + "_pad")
		pad.SetStyle(&render.Style{Padding: render.Box{Top: 16, Right: 16, Bottom: 16, Left: 16}})
		pad.AddChild(b)
		box.AddChild(pad)
	}
	o.tip = AttachToolTip(o.opener, "More actions")
	o.opener.Menu = []menus.MenuItem{{Label: "Rename"}, {Label: "Delete"}}
	o.pickRig = newPickRig(t, box, 400, 400)
	o.rest = o.page()
	return o
}

// page is the page as drawn, without what floats above it.
func (o *openerRig) page() []byte {
	s := canvas.NewCPUSurface(o.w, o.h)
	o.root.Draw(s)
	return bytes.Clone(s.Image().Pix)
}

// leave takes the mouse off every widget, so that nothing shows it hovered.
func (o *openerRig) leave() {
	o.in.MoveTo(o.w-1, o.h-1)
	o.frame()
}

func (o *openerRig) clickOpener() {
	b := o.opener.Bounds()
	o.in.MoveTo(b.X+b.W/2, b.Y+b.H/2)
	o.frame()
	o.in.SetButton(core.MouseButtonLeft, true)
	o.frame()
	o.in.SetButton(core.MouseButtonLeft, false)
	o.frame()
}

func (o *openerRig) tapOpener() {
	b := o.opener.Bounds()
	o.in.Touch(1, b.X+b.W/2, b.Y+b.H/2)
	o.frame()
	o.in.Lift(1)
	o.frame()
}

func (o *openerRig) keyOpener() {
	dispatch.SetFocus(nil)
	o.press(core.KeyTab)
	o.press(core.KeyEnter)
}

// A menu gives the focus back to the button that opened it. The button marks it,
// with its ring and its tooltip, when a key closed the menu and not when the
// pointer did. What opened the menu makes no difference, and the focus is there
// each time: Tab goes on from it.
func TestMenuOpenerShowsFocusOnlyAfterAKey(t *testing.T) {
	opens := []struct {
		name string
		open func(o *openerRig)
	}{
		{"click", (*openerRig).clickOpener},
		{"touch", (*openerRig).tapOpener},
		{"key", (*openerRig).keyOpener},
	}
	closes := []struct {
		name  string
		close func(o *openerRig)
		shown bool
	}{
		{"click", func(o *openerRig) { o.click(0) }, false},
		{"touch", func(o *openerRig) { o.tap(0) }, false},
		{"enter", func(o *openerRig) { o.press(core.KeyArrowDown); o.press(core.KeyEnter) }, true},
		{"escape", func(o *openerRig) { o.press(core.KeyEscape) }, true},
	}
	for _, op := range opens {
		for _, cl := range closes {
			t.Run(op.name+" then "+cl.name, func(t *testing.T) {
				o := newOpenerRig(t)
				op.open(o)
				if !o.opener.menu.IsOpen() {
					t.Fatal("the menu did not open")
				}
				o.leave()
				cl.close(o)
				o.leave()
				if o.opener.menu.IsOpen() || dispatch.Focused() != core.Widget(o.opener) {
					t.Fatalf("menu open %v, opener focused %v, want it closed and the focus back", o.opener.menu.IsOpen(), dispatch.Focused() == core.Widget(o.opener))
				}
				if got := !bytes.Equal(o.page(), o.rest); got != cl.shown {
					t.Errorf("the opener looks other than at rest: %v, want %v", got, cl.shown)
				}
				if got := o.tip.Visible(); got != cl.shown {
					t.Errorf("tooltip shown: %v, want %v", got, cl.shown)
				}
				o.press(core.KeyTab)
				if dispatch.Focused() != core.Widget(o.next) {
					t.Error("Tab did not go to the button after the opener")
				}
				if bytes.Equal(o.page(), o.rest) {
					t.Error("Tab moved the focus and nothing shows it")
				}
			})
		}
	}
}

// The focus a click gave is marked from the next key on, without moving.
func TestClickedButtonShowsFocusAtTheNextKey(t *testing.T) {
	o := newOpenerRig(t)
	o.opener.Menu = nil
	o.clickOpener()
	o.leave()
	if dispatch.Focused() != core.Widget(o.opener) || !bytes.Equal(o.page(), o.rest) {
		t.Fatalf("after a click: button focused %v, want it focused and drawn as at rest", dispatch.Focused() == core.Widget(o.opener))
	}
	o.press(core.KeyArrowDown)
	if bytes.Equal(o.page(), o.rest) {
		t.Error("a key was pressed and the focused button shows no ring")
	}
}

// Every widget that marks its focus marks it after a key only.
func TestFocusMarksFollowTheLastPress(t *testing.T) {
	applyDefaultTheme(t)
	for name, w := range map[string]core.Widget{
		"Button":       NewButton("b", "Save"),
		"SwatchPicker": NewSwatchPicker("sw"),
		"Slider value label": func() core.Widget {
			s := NewSlider("s")
			s.ValueLabelDisplay = SliderValueLabelAuto
			return s
		}(),
		"Label with a link": func() core.Widget {
			l := NewLabel("l", "")
			l.Runs = []LabelRun{{Text: "Docs", Link: "/docs"}}
			return l
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			r := newPickRig(t, w, 200, 80)
			draw := func() []byte {
				r.frame()
				s := canvas.NewCPUSurface(r.w, r.h)
				w.Layout(render.Rect{X: 20, Y: 30, W: 160, H: 40})
				w.Draw(s)
				return bytes.Clone(s.Image().Pix)
			}
			r.in.MoveTo(r.w+50, r.h+50) // over nothing
			rest := draw()
			r.in.SetButton(core.MouseButtonRight, true) // moves no focus
			r.frame()
			r.in.SetButton(core.MouseButtonRight, false)
			r.frame()
			dispatch.SetFocus(w)
			if !bytes.Equal(draw(), rest) {
				t.Error("the focus is marked after a press of the pointer")
			}
			r.press(core.KeyF1)
			if bytes.Equal(draw(), rest) {
				t.Error("the focus is not marked after a key")
			}
		})
	}
}

// A dialog gives the focus back to the button that opened it, whichever way it
// closes. The button marks it after a key and not after a press of the pointer.
func TestDialogOpenerShowsFocusOnlyAfterAKey(t *testing.T) {
	for _, byKey := range []bool{false, true} {
		d := dispatch.NewDispatcher()
		prev := dispatch.SetActiveDispatcher(d)
		t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
		d.AttachOverlayLayer(overlay.NewLayer())

		root := core.NewBaseWidget("root")
		root.SetBounds(render.Rect{W: 800, H: 600})
		opener := NewButton("opener", "Open")
		opener.Layout(render.Rect{X: 20, Y: 20, W: 80, H: 40})
		tip := AttachToolTip(opener, "Opens it")
		root.AddChild(opener)
		d.SetFocus(opener)

		dlg := dialogs.NewDialog("dlg")
		dlg.Show(800, 600)
		tip.Close()
		if byKey {
			d.SimulateKeyDown(root, core.KeyEscape, 0)
		} else {
			b := dlg.Bounds()
			d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, time.Now())
		}
		dlg.Close()
		if d.Focused() != core.Widget(opener) {
			t.Fatalf("by key %v: the focus did not go back to the opener", byKey)
		}
		if tip.Visible() != byKey {
			t.Errorf("by key %v: tooltip shown %v", byKey, tip.Visible())
		}
	}
}

// A Tree that gets the focus back from a context menu marks the cursor row after
// a key and not after a press of the pointer, and marks it again from the next
// move of the cursor.
func TestTreeCursorRingAfterAContextMenu(t *testing.T) {
	for _, byKey := range []bool{false, true} {
		applyDefaultTheme(t)
		tt, _ := multiKindTree(t)
		r := newPickRig(t, tt, 300, 400)
		dispatch.SetFocus(tt)
		r.press(core.KeyHome)
		if !tt.cursorRingVisible() {
			t.Fatal("no ring after Home")
		}
		r.in.MoveTo(50, r.h-10) // below the rows
		r.in.SetButton(core.MouseButtonRight, true)
		r.frame()
		r.in.SetButton(core.MouseButtonRight, false)
		r.frame()
		m := NewMenu("m", []menus.MenuItem{{Label: "Rename"}, {Label: "Delete"}})
		m.Show(render.Point{X: 50, Y: 20})
		r.frame()
		if byKey {
			r.press(core.KeyEscape)
		} else {
			r.click(0)
		}
		if m.IsOpen() || dispatch.Focused() != core.Widget(tt) {
			t.Fatalf("by key %v: menu open %v, tree focused %v, want it closed and the focus back", byKey, m.IsOpen(), dispatch.Focused() == core.Widget(tt))
		}
		if got := tt.cursorRingVisible(); got != byKey {
			t.Errorf("by key %v: ring shown %v", byKey, got)
		}
		r.press(core.KeyArrowDown)
		if !tt.cursorRingVisible() {
			t.Errorf("by key %v: no ring after an arrow", byKey)
		}
	}
}
