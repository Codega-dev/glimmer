package mainwindow

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
)

// tickWidget counts the per-frame Update calls it receives.
type tickWidget struct {
	*core.BaseWidget
	ticks int
}

func newTickWidget(id string) *tickWidget {
	w := &tickWidget{BaseWidget: core.NewBaseWidget(id)}
	w.SetSelf(w)
	return w
}

func (w *tickWidget) Update() { w.ticks++ }

// testOverlay is a widget that also registers as an overlay, the shape a
// Dialog takes once shown.
type testOverlay struct {
	*core.BaseWidget
}

func (o *testOverlay) DrawOverlay(canvas.Surface) {}

// testPopup is a widget that also satisfies popup.Popup, the shape a Popover
// takes once shown.
type testPopup struct {
	*core.BaseWidget
}

func (p *testPopup) OnDismiss() {}

// TestUpdateRoot_ReachesDetachedOverlaysAndPopups is the regression for
// "clicking a control inside a dialog does nothing visible". An animating
// control renders from a fraction that only advances in Update. Showing a
// Dialog or a Popover DETACHES it from Root, so the Update walk never reached
// its content: the click flipped the state and nothing moved on screen, which
// reads as a control that does not work at all.
func TestUpdateRoot_ReachesDetachedOverlaysAndPopups(t *testing.T) {
	root := core.NewBaseWidget("root")
	m := NewMainWindow(root)

	inOverlay := newTickWidget("in-overlay")
	ov := &testOverlay{BaseWidget: core.NewBaseWidget("overlay")}
	ov.SetSelf(ov)
	ov.AddChild(inOverlay)
	overlay.PushOverlay(ov)
	t.Cleanup(func() { overlay.PopOverlay(ov) })

	inPopup := newTickWidget("in-popup")
	pu := &testPopup{BaseWidget: core.NewBaseWidget("popup")}
	pu.SetSelf(pu)
	pu.AddChild(inPopup)
	popup.ShowPopup(pu)
	t.Cleanup(func() { popup.DismissPopup(pu) })

	m.UpdateRoot()

	if inOverlay.ticks == 0 {
		t.Error("a widget inside a shown overlay never got Update — its animations are frozen")
	}
	if inPopup.ticks == 0 {
		t.Error("a widget inside a shown popup never got Update — its animations are frozen")
	}
}
