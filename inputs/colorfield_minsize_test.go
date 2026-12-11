package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestColorField_DeclaresIntrinsicMin is the regression for the crushed color
// cell: ColorField delegates Measure to its inner TextInput, which floors ITS
// OWN Hints.Min — a floor that never reached the wrapper's Base. A Tree row /
// column min probe and a squeezing inspector layout read the WRAPPER's Base, so
// the field reported a zero min and could be crushed below its swatch+hex. The
// wrapper must now floor its own Hints.Min from the field's natural size.
func TestColorField_DeclaresIntrinsicMin(t *testing.T) {
	cf := NewColorField("cf")
	cf.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})

	if got := cf.Base().Hints.Min.H; got <= 0 {
		t.Errorf("ColorField declared no intrinsic min height (Hints.Min.H=%d); "+
			"a tree row / inspector layout would crush the swatch+hex", got)
	}
	if got := cf.Base().Hints.Min.W; got <= 0 {
		t.Errorf("ColorField declared no intrinsic min width (Hints.Min.W=%d)", got)
	}
}

// TestColorField_MinNotCrushedByTightConstraint pins that the declared min is
// taken from the natural size, not a clamped Measure result — a parent handing
// down a tiny constraint must not lower the field's own floor.
func TestColorField_MinNotCrushedByTightConstraint(t *testing.T) {
	cf := NewColorField("cf")
	cf.Measure(render.Constraints{MaxW: 4, MaxH: 4})

	if got := cf.Base().Hints.Min.H; got <= 4 {
		t.Errorf("tight constraint lowered the declared min height to %d", got)
	}
}

// TestColorField_BareVariant covers the tree-cell chrome: the Bare variant drops
// the field outline (forwarded to the inner input) while still declaring a min
// height so the swatch isn't crushed.
func TestColorField_BareVariant(t *testing.T) {
	cf := NewColorField("cf")
	cf.SetVariant(theme.TextInputBare)

	if cf.Variant() != theme.TextInputBare {
		t.Fatalf("Variant() = %v, want Bare", cf.Variant())
	}
	if cf.input.Variant() != theme.TextInputBare {
		t.Errorf("inner field variant = %v, want Bare (outline not dropped)", cf.input.Variant())
	}

	cf.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	if got := cf.Base().Hints.Min.H; got <= 0 {
		t.Errorf("Bare ColorField declared no min height (Hints.Min.H=%d); swatch can be crushed", got)
	}
}
