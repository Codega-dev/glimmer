package popup

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// fakePopup is a minimal Popup: fixed screen rect plus a dismiss counter.
type fakePopup struct {
	*core.BaseWidget
	dismissed int
}

func newFakePopup(id string, r render.Rect) *fakePopup {
	p := &fakePopup{BaseWidget: core.NewBaseWidget(id)}
	p.SetBounds(r)
	return p
}

func (p *fakePopup) OnDismiss() { p.dismissed++ }

// openFakes attaches a fresh layer to a fresh active dispatcher and shows the
// popups on it, returning the layer.
func openFakes(t *testing.T, ids ...*fakePopup) dispatch.PopupLayer {
	t.Helper()
	d := dispatch.NewDispatcher()
	layer := NewLayer()
	d.AttachPopupLayer(layer)
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	for _, p := range ids {
		ShowPopup(p)
	}
	return layer
}

func livePopups() int { return len(Widgets()) }

// TestDismissMissedKeepsStackedPopups: a click inside a dropdown stacked
// above a popover must not dismiss the popover below it — the combo field
// picker would otherwise close the whole filter dialog whenever its
// option list spills past the paper edge.
func TestDismissMissedKeepsStackedPopups(t *testing.T) {
	lower := newFakePopup("filter", render.Rect{X: 100, Y: 100, W: 200, H: 200})
	upper := newFakePopup("dropdown", render.Rect{X: 120, Y: 250, W: 160, H: 160})
	layer := openFakes(t, lower, upper)
	// Click inside the dropdown but outside the filter paper.
	layer.DismissMissed(render.ScreenPoint{X: 200, Y: 350})
	if livePopups() != 2 {
		t.Fatalf("popups live = %d, want 2 (neither may dismiss)", livePopups())
	}
	if lower.dismissed != 0 || upper.dismissed != 0 {
		t.Errorf("dismiss counts = %d/%d, want 0/0", lower.dismissed, upper.dismissed)
	}
}

// TestDismissMissedOutsideAllClosesAll: a click outside every popup still
// dismisses the whole stack, as before.
func TestDismissMissedOutsideAllClosesAll(t *testing.T) {
	lower := newFakePopup("filter", render.Rect{X: 100, Y: 100, W: 200, H: 200})
	upper := newFakePopup("dropdown", render.Rect{X: 120, Y: 250, W: 160, H: 160})
	layer := openFakes(t, lower, upper)
	layer.DismissMissed(render.ScreenPoint{X: 10, Y: 10})
	if livePopups() != 0 {
		t.Errorf("popups live = %d, want 0", livePopups())
	}
	if lower.dismissed != 1 || upper.dismissed != 1 {
		t.Errorf("dismiss counts = %d/%d, want 1/1", lower.dismissed, upper.dismissed)
	}
}

// TestDismissMissedLowerOnlyClosesUpper: clicking the lower paper (outside
// an open dropdown elsewhere) drops the dropdown and keeps the paper —
// focus transfers down the stack in LIFO order.
func TestDismissMissedLowerOnlyClosesUpper(t *testing.T) {
	lower := newFakePopup("filter", render.Rect{X: 100, Y: 100, W: 200, H: 200})
	upper := newFakePopup("elsewhere", render.Rect{X: 400, Y: 400, W: 100, H: 100})
	layer := openFakes(t, lower, upper)
	layer.DismissMissed(render.ScreenPoint{X: 150, Y: 150})
	if livePopups() != 1 {
		t.Fatalf("popups live = %d, want 1 (the lower paper)", livePopups())
	}
	if lower.dismissed != 0 || upper.dismissed != 1 {
		t.Errorf("dismiss counts = %d/%d, want 0/1", lower.dismissed, upper.dismissed)
	}
}
