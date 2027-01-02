package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// countingPopupLayer reports registration from its list and counts HitTest
// calls, so a test can prove the registration answer never hit-tests.
type countingPopupLayer struct {
	popups    []core.Widget
	hitCalls  int
	hitWidget core.Widget
}

func (l *countingPopupLayer) HitTest(p render.ScreenPoint) core.Widget {
	l.hitCalls++
	return l.hitWidget
}
func (l *countingPopupLayer) DismissMissed(render.ScreenPoint) {}
func (l *countingPopupLayer) Draw(canvas.Surface)              {}
func (l *countingPopupLayer) IsRegistered(w core.Widget) bool {
	for _, p := range l.popups {
		if p == w {
			return true
		}
	}
	return false
}

// TestPopupIsRegisteredByRegistrationNotHitTest: a popup whose centre is
// covered by a second registered popup is still reported registered, and the
// answer comes from registration — HitTest is never called.
func TestPopupIsRegisteredByRegistrationNotHitTest(t *testing.T) {
	first := core.NewBaseWidget("first")
	first.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	cover := core.NewBaseWidget("cover")
	cover.SetBounds(render.Rect{X: 90, Y: 90, W: 20, H: 20})
	layer := &countingPopupLayer{popups: []core.Widget{first, cover}, hitWidget: cover}

	d := NewDispatcher()
	d.AttachPopupLayer(layer)
	if !d.popupIsRegistered(first) {
		t.Fatal("registered popup with a covered centre reported not registered")
	}
	if layer.hitCalls != 0 {
		t.Fatalf("popupIsRegistered called HitTest %d times, want 0", layer.hitCalls)
	}
	if d.popupIsRegistered(core.NewBaseWidget("unregistered")) {
		t.Fatal("unregistered widget reported registered")
	}
}
