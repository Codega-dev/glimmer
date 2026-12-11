package inputs

import (
	"testing"
)

// TestImage_VariantDefaultsToContain pins the zero value: a fresh Image fits
// the whole source inside the bounds, and Variant() agrees with Fit.
func TestImage_VariantDefaultsToContain(t *testing.T) {
	img := NewImage("img", nil)
	if img.Variant() != FitContain {
		t.Errorf("default Variant: want FitContain, got %v", img.Variant())
	}
}

// TestImage_VariantMirrorsFitField covers both directions of the
// RadioButton-style pair: legacy field writes read back through Variant(),
// and SetVariant drives the render-path scale the field would select.
func TestImage_VariantMirrorsFitField(t *testing.T) {
	img := NewImage("img", nil)
	img.Fit = FitCover // legacy habit (garnish pages write .Fit directly)
	if img.Variant() != FitCover {
		t.Errorf("Variant after Fit=Cover: got %v", img.Variant())
	}
	img.SetVariant(FitFill)
	if img.Fit != FitFill {
		t.Errorf("Fit after SetVariant(Fill): got %v", img.Fit)
	}
	// Source 200x100 into a 100x100 box: Fill scales axes independently.
	if gx, gy := img.scaleFor(200, 100, 100, 100); gx != 0.5 || gy != 1.0 {
		t.Errorf("SetVariant(Fill) should drive Fill scaling, got (%v,%v)", gx, gy)
	}
}
