package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestSwatchPickerMeasureHeightMatchesLayout: the height Measure reports must
// be the height Layout flows at the width it hands back, even when the offered
// width is wider than the picker's natural width.
func TestSwatchPickerMeasureHeightMatchesLayout(t *testing.T) {
	s := NewSwatchPicker("s")
	s.SetShowNames(true)
	sz := s.Measure(render.Constraints{MaxW: 1000, MaxH: 2000})
	_, _, h := s.flow(0, 0, sz.W)
	if sz.H != h {
		t.Fatalf("Measure height %d, flow height at its own width %d", sz.H, h)
	}
}
