package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func TestGesture_TouchTapFiresButton(t *testing.T) {
	btn := inputs.NewButton("gtouchbtn", "OK")
	clicks := 0
	orig := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if orig != nil {
			orig(ev)
		}
	}
	const w, h = 200, 60
	btn.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	b := btn.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2

	d, si := newGestureDispatcher(t)
	pts := []render.Point{{X: cx, Y: cy}}
	observe := func(frame Frame) {
		AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	problems := RunGesture(t, btn, w, h, Gesture{Steps: []Step{
		{Kind: GestureTouch, ID: 1, X: cx, Y: cy},
		{Kind: GestureLift, ID: 1},
	}}, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", clicks)
	}
}
