package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestDateRangePickerPickerModeRoundTrip pins the PickerMode/SetPickerMode
// pair: the setter followed by the getter returns the value, and the setter
// rebuilds through WithMode.
func TestDateRangePickerPickerModeRoundTrip(t *testing.T) {
	p := NewDateRangePicker("dr777")
	p.SetPickerMode(Toolbar)
	if got := p.PickerMode(); got != Toolbar {
		t.Fatalf("PickerMode() = %v, want Toolbar", got)
	}
	p.SetPickerMode(Desktop)
	if got := p.PickerMode(); got != Desktop {
		t.Fatalf("PickerMode() = %v, want Desktop", got)
	}
}

// TestDateRangePickerPickerModeCatalogAgrees pins that the catalog's
// PickerMode entry (label "Mode") agrees with the accessors.
func TestDateRangePickerPickerModeCatalogAgrees(t *testing.T) {
	w, ok := catalog.Get("DateRangePicker")
	if !ok {
		t.Fatal("DateRangePicker not registered")
	}
	spec, ok := w.LookupField("PickerMode")
	if !ok {
		t.Fatal("DateRangePicker catalog has no PickerMode")
	}
	if spec.Label != "Mode" {
		t.Errorf("PickerMode label = %q, want Mode", spec.Label)
	}
	if _, bad := w.LookupField("Mode"); bad {
		t.Error("catalog still declares Mode; want PickerMode only")
	}
	inst := w.New("dr777cat").(*DateRangePicker)
	inst.SetPickerMode(Toolbar)
	if got := spec.Get(inst); got != Toolbar {
		t.Errorf("catalog Get after accessor Set = %v, want Toolbar", got)
	}
	inst2 := w.New("dr777cat2").(*DateRangePicker)
	spec.Set(inst2, Mobile)
	if got := inst2.PickerMode(); got != Mobile {
		t.Errorf("accessor Get after catalog Set = %v, want Mobile", got)
	}
}
