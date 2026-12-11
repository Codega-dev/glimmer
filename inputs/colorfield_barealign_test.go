package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestColorField_BareAdornmentCentersInTallCell is the regression for the
// "crooked" bare cell: a Bare field stretched by a tall tree row re-centres its
// TEXT into the taller body, but the leading adornment (swatch + "#") used to
// stay pinned to the top — so the swatch and the hex digits landed on different
// lines. The adornment must ride the same vertical offset as the text and sit on
// the field's centre line.
func TestColorField_BareAdornmentCentersInTallCell(t *testing.T) {
	cf := NewColorField("cf")
	cf.SetVariant(theme.TextInputBare)

	// A row far taller than the field's natural height, as a tree cell hands down.
	const y, h = 100, 48
	cf.Measure(render.Constraints{MaxW: 400, MaxH: h})
	cf.Layout(render.Rect{X: 0, Y: y, W: 200, H: h})

	// Bare fields reserve no label/helper row, so the body box fills the bounds
	// and its centre line is the row centre.
	wantCenter := y + h/2
	sw := cf.swatch.Bounds()
	got := sw.Y + sw.H/2

	if diff := got - wantCenter; diff < -2 || diff > 2 {
		t.Errorf("swatch centre Y = %d, want ~%d (row centre); adornment not vertically centred with the text — off by %d",
			got, wantCenter, diff)
	}
}
