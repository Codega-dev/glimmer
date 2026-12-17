package popup

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// recordingPopup records the order and number of its dismissals.
type recordingPopup struct {
	*core.BaseWidget
	name  string
	order *[]string
	count int
}

func newRecordingPopup(name string, order *[]string) *recordingPopup {
	return &recordingPopup{BaseWidget: core.NewBaseWidget(name), name: name, order: order}
}

func (p *recordingPopup) OnDismiss() {
	p.count++
	*p.order = append(*p.order, p.name)
}

// openLayer attaches a fresh layer to a fresh active dispatcher and shows the
// popups on it, returning the concrete layer so depth methods are reachable.
func openLayer(t *testing.T, popups ...Popup) *popupLayer {
	t.Helper()
	d := dispatch.NewDispatcher()
	layer := NewLayer()
	d.AttachPopupLayer(layer)
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	for _, p := range popups {
		ShowPopup(p)
	}
	return layer.(*popupLayer)
}

// TestDismissAboveClosesNewestFirst: DismissAbove(n) closes the popups at
// index n and above, newest first, each exactly once, and leaves the ones
// below untouched.
func TestDismissAboveClosesNewestFirst(t *testing.T) {
	var order []string
	first := newRecordingPopup("first", &order)
	second := newRecordingPopup("second", &order)
	third := newRecordingPopup("third", &order)

	layer := openLayer(t, first, second, third)
	if got := layer.Depth(); got != 3 {
		t.Fatalf("Depth() = %d, want 3", got)
	}

	layer.DismissAbove(1)
	if got := layer.Depth(); got != 1 {
		t.Fatalf("Depth() after DismissAbove(1) = %d, want 1", got)
	}
	if want := []string{"third", "second"}; !reflect.DeepEqual(order, want) {
		t.Errorf("dismiss order = %v, want %v", order, want)
	}
	if first.count != 0 || second.count != 1 || third.count != 1 {
		t.Errorf("dismiss counts = %d/%d/%d, want 0/1/1", first.count, second.count, third.count)
	}

	order = nil
	layer.DismissAbove(5)
	if got := layer.Depth(); got != 1 {
		t.Errorf("Depth() after DismissAbove(5) = %d, want 1", got)
	}
	if len(order) != 0 || first.count != 0 {
		t.Errorf("DismissAbove(5) dismissed %v, want nothing", order)
	}

	layer.DismissAbove(0)
	if got := layer.Depth(); got != 0 {
		t.Errorf("Depth() after DismissAbove(0) = %d, want 0", got)
	}
	if want := []string{"first"}; !reflect.DeepEqual(order, want) {
		t.Errorf("final dismiss order = %v, want %v", order, want)
	}
}
