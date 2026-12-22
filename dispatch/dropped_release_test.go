package dispatch

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestDroppedMouseReleaseCancelsPress(t *testing.T) {
	for _, tc := range []struct {
		name string
		btn  core.MouseButton
	}{
		{"left", core.MouseButtonLeft},
		{"right", core.MouseButtonRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runDroppedMouseReleaseCancelsPress(t, tc.btn)
		})
	}
}

func runDroppedMouseReleaseCancelsPress(t *testing.T, btn core.MouseButton) {
	t.Helper()

	// A covers the left/middle area and contains B; C sits outside A so a
	// lingering capture on A would steal C's later click.
	root := testutil.NewFakeContainer("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	a := testutil.NewFakeContainer("a")
	a.SetBounds(render.Rect{X: 0, Y: 0, W: 250, H: 100})
	b := testutil.NewFakeLeaf("b", 100, 100)
	b.SetBounds(render.Rect{X: 100, Y: 0, W: 100, H: 100})
	c := testutil.NewFakeLeaf("c", 100, 100)
	c.SetBounds(render.Rect{X: 300, Y: 0, W: 100, H: 100})
	root.AddChild(a)
	a.AddChild(b)
	root.AddChild(c)

	d := NewDispatcher()
	in := NewScriptInput()
	prevIn := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prevIn) })

	const ax, ay = 50, 50
	const bx, by = 150, 50
	const cx, cy = 350, 50

	var aUps, aCancelled, aClicks, aDoubles int
	var cancelledButton core.MouseButton
	var cancelledPointer core.PointerKind
	a.OnMouseDown = func(*core.MouseEvent) {
		d.CaptureMouse(a)
	}
	a.OnMouseUp = func(ev *core.MouseEvent) {
		aUps++
		if ev.Canceled {
			aCancelled++
			cancelledButton = ev.Button
			cancelledPointer = ev.Pointer
		}
	}
	a.OnClick = func(*core.MouseEvent) { aClicks++ }
	a.OnDoubleClick = func(*core.MouseEvent) { aDoubles++ }

	var bDowns, bUps, bClicks int
	b.OnMouseDown = func(ev *core.MouseEvent) {
		bDowns++
		ev.Handled = true
	}
	b.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Canceled {
			t.Errorf("B received a cancelled mouse-up")
		} else {
			bUps++
		}
		ev.Handled = true
	}
	b.OnClick = func(*core.MouseEvent) { bClicks++ }

	var cClicks int
	c.OnClick = func(*core.MouseEvent) { cClicks++ }

	// Mouse-down on A, which captures the mouse.
	d.SimulateMouseDown(root, btn, render.ScreenPoint{X: ax, Y: ay}, 0, time.Now())
	if d.Captured() != a {
		t.Fatalf("setup: capture holder = %v, want A", d.Captured())
	}

	// A touch begins on B while the mouse press is still outstanding. B is
	// inside A's subtree, so A's capture still lets the touch reach B.
	in.MoveTo(ax, ay)
	in.Touch(1, bx, by)
	d.DispatchFrame(root)
	in.NextFrame()
	if bDowns != 1 {
		t.Fatalf("touch press on B delivered %d downs, want 1", bDowns)
	}

	// The mouse button is released while the touch is active. Prepare the
	// release edge without a preceding press edge so the touch can start
	// while the press is still recorded as outstanding.
	in.SetButton(btn, true)
	in.NextFrame()
	in.SetButton(btn, false)
	d.DispatchFrame(root)
	in.NextFrame()

	if aUps != 1 || aCancelled != 1 {
		t.Fatalf("A after dropped release: ups=%d cancelled=%d, want 1/1", aUps, aCancelled)
	}
	if cancelledButton != btn {
		t.Errorf("cancelled mouse-up Button = %v, want %v", cancelledButton, btn)
	}
	if cancelledPointer != core.PointerMouse {
		t.Errorf("cancelled mouse-up Pointer = %v, want PointerMouse", cancelledPointer)
	}
	if aClicks != 0 || aDoubles != 0 {
		t.Errorf("A after dropped release: clicks=%d doubles=%d, want 0/0", aClicks, aDoubles)
	}
	if d.Captured() != nil {
		t.Errorf("A still holds capture after dropped release: Captured() = %v", d.Captured())
	}
	if bUps != 0 || bClicks != 0 {
		t.Errorf("live touch on B ended early: ups=%d clicks=%d, want 0/0", bUps, bClicks)
	}

	// Lifting the touch delivers B's normal release and click.
	in.Lift(1)
	d.DispatchFrame(root)
	in.NextFrame()
	if bUps != 1 || bClicks != 1 {
		t.Errorf("after touch lift: B ups=%d clicks=%d, want 1/1", bUps, bClicks)
	}

	// A later mouse click on C reaches it because A's capture was released.
	in.MoveTo(cx, cy)
	d.DispatchFrame(root)
	in.NextFrame()
	in.SetButton(core.MouseButtonLeft, true)
	d.DispatchFrame(root)
	in.NextFrame()
	in.SetButton(core.MouseButtonLeft, false)
	d.DispatchFrame(root)
	in.NextFrame()
	if cClicks != 1 {
		t.Errorf("later mouse click on C fired %d clicks, want 1", cClicks)
	}
}
