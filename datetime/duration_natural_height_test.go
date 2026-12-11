package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestDurationPickerHasFixedNaturalHeight pins the picker's bounded columns:
// whatever vertical room is offered, the natural height stays fixed (and well
// under the offered room), the way DigitalClock's column does — the options
// beyond the visible rows scroll inside each column's scroller.
func TestDurationPickerHasFixedNaturalHeight(t *testing.T) {
	p := NewDurationPicker("p")
	a := p.Measure(render.Constraints{MaxW: 600, MaxH: 1200})
	b := p.Measure(render.Constraints{MaxW: 600, MaxH: 3000})
	if a.H != b.H {
		t.Errorf("natural height varies with offered MaxH: %d at MaxH 1200 vs %d at MaxH 3000", a.H, b.H)
	}
	if a.H >= 1200 {
		t.Errorf("natural height = %d, want below 1200", a.H)
	}
}
