package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fakeOverlayLayer is a minimal OverlayLayer that reports a fixed set of
// widgets as registered overlays. It stands in for a shown, detached modal
// dialog on the overlay layer.
type fakeOverlayLayer struct {
	widgets []core.Widget
}

func (l *fakeOverlayLayer) Draw(canvas.Surface)                    {}
func (l *fakeOverlayLayer) HitTest(render.ScreenPoint) core.Widget { return nil }
func (l *fakeOverlayLayer) IsRegistered(w core.Widget) bool {
	for _, x := range l.widgets {
		if x == w {
			return true
		}
	}
	return false
}

// TestFocusClearedWhenWidgetRemoved pins that the dispatcher releases focus
// held by a widget removed from the tree: the removed widget receives
// OnFocus(Gained: false), Focused() is nil, and a key press afterwards starts
// from the root rather than from the removed subtree.
func TestFocusClearedWhenWidgetRemoved(t *testing.T) {
	in := NewScriptInput()
	prevIn := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prevIn) })

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	child := core.NewBaseWidget("child")
	child.SetBounds(render.Rect{X: 100, Y: 100, W: 100, H: 30})
	root.AddChild(child)

	var gained, lost int
	child.OnFocus = func(ev *core.FocusEvent) {
		if ev.Gained {
			gained++
		} else {
			lost++
		}
	}
	var childKeys, rootKeys int
	child.OnKeyDown = func(*core.KeyEvent) { childKeys++ }
	root.OnKeyDown = func(*core.KeyEvent) { rootKeys++ }

	d := NewDispatcher()
	d.SetFocus(child)
	if gained != 1 {
		t.Fatalf("focusing the child fired OnFocus(Gained: true) %d times, want 1", gained)
	}

	root.RemoveChild(child)
	in.MoveTo(390, 390)
	d.DispatchFrame(root)
	in.NextFrame()

	if got := d.Focused(); got != nil {
		t.Errorf("Focused() = %v after the focused widget was removed, want nil", got)
	}
	if lost != 1 {
		t.Errorf("removed focused widget got OnFocus(Gained: false) %d times, want 1", lost)
	}

	in.SetKey(core.KeyA, true)
	d.DispatchFrame(root)
	in.NextFrame()
	in.SetKey(core.KeyA, false)

	if childKeys != 0 {
		t.Errorf("removed child received %d key presses, want 0", childKeys)
	}
	if rootKeys != 1 {
		t.Errorf("root received %d key presses after the focused child was removed, want 1", rootKeys)
	}
}

// TestCaptureAndHoverClearedWhenWidgetRemoved pins that the dispatcher
// releases mouse capture held by a removed widget (restoring the entry below
// it), delivers the hover exit to a removed hovered widget, and keeps focus
// on a widget inside a shown, detached (overlay-registered) dialog.
func TestCaptureAndHoverClearedWhenWidgetRemoved(t *testing.T) {
	t.Run("capture restored to previous", func(t *testing.T) {
		in := NewScriptInput()
		prevIn := SetInputSource(in)
		t.Cleanup(func() { SetInputSource(prevIn) })

		root := core.NewBaseWidget("root")
		root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
		base := core.NewBaseWidget("base")
		base.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
		root.AddChild(base)
		capturer := core.NewBaseWidget("capturer")
		capturer.SetBounds(render.Rect{X: 100, Y: 100, W: 80, H: 80})
		root.AddChild(capturer)

		var baseDown, capturerDown int
		base.OnMouseDown = func(*core.MouseEvent) { baseDown++ }
		capturer.OnMouseDown = func(*core.MouseEvent) { capturerDown++ }

		d := NewDispatcher()
		d.CaptureMouse(base)
		d.CaptureMouse(capturer)
		if d.Captured() != capturer {
			t.Fatalf("Captured() = %v, want capturer", d.Captured())
		}

		root.RemoveChild(capturer)
		in.MoveTo(120, 120)
		d.DispatchFrame(root)
		in.NextFrame()

		if d.Captured() != base {
			t.Fatalf("Captured() = %v after the capturer was removed, want base", d.Captured())
		}

		in.SetButton(core.MouseButtonLeft, true)
		d.DispatchFrame(root)
		in.NextFrame()
		in.SetButton(core.MouseButtonLeft, false)
		d.DispatchFrame(root)
		in.NextFrame()

		if capturerDown != 0 {
			t.Errorf("removed capturer received %d mouse-downs, want 0", capturerDown)
		}
		if baseDown != 1 {
			t.Errorf("previous capturer received %d mouse-downs after regaining capture, want 1", baseDown)
		}
	})

	t.Run("hover exit delivered", func(t *testing.T) {
		in := NewScriptInput()
		prevIn := SetInputSource(in)
		t.Cleanup(func() { SetInputSource(prevIn) })

		root := core.NewBaseWidget("root")
		root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
		hovered := core.NewBaseWidget("hovered")
		hovered.SetBounds(render.Rect{X: 100, Y: 100, W: 80, H: 80})
		root.AddChild(hovered)

		var entered, exited int
		hovered.OnHover = func(ev *core.HoverEvent) {
			if ev.Entered {
				entered++
			} else {
				exited++
			}
		}

		d := NewDispatcher()
		in.MoveTo(120, 120)
		d.DispatchFrame(root)
		in.NextFrame()
		if entered != 1 {
			t.Fatalf("hovered widget got %d hover-enters, want 1", entered)
		}

		root.RemoveChild(hovered)
		d.DispatchFrame(root)
		in.NextFrame()

		if exited != 1 {
			t.Errorf("removed hovered widget got %d hover-exits, want 1", exited)
		}
	})

	t.Run("focus in detached dialog kept", func(t *testing.T) {
		in := NewScriptInput()
		prevIn := SetInputSource(in)
		t.Cleanup(func() { SetInputSource(prevIn) })

		root := core.NewBaseWidget("root")
		root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})

		// A shown modal dialog detaches from the page on Show and lives on
		// the overlay layer instead.
		dialog := core.NewBaseWidget("dialog")
		dialog.SetBounds(render.Rect{X: 50, Y: 50, W: 200, H: 200})
		content := core.NewBaseWidget("content")
		content.SetBounds(render.Rect{X: 60, Y: 60, W: 100, H: 30})
		dialog.AddChild(content)

		d := NewDispatcher()
		d.AttachOverlayLayer(&fakeOverlayLayer{widgets: []core.Widget{dialog}})

		var lost int
		content.OnFocus = func(ev *core.FocusEvent) {
			if !ev.Gained {
				lost++
			}
		}
		d.SetFocus(content)

		in.MoveTo(390, 390)
		d.DispatchFrame(root)
		in.NextFrame()
		d.DispatchFrame(root)
		in.NextFrame()

		if d.Focused() != content {
			t.Errorf("Focused() = %v after frames, want the dialog's content", d.Focused())
		}
		if lost != 0 {
			t.Errorf("focused widget inside a shown detached dialog got OnFocus(Gained: false) %d times, want 0", lost)
		}
	})
}
