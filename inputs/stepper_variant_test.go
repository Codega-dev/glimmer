package inputs

import (
	"testing"
)

// TestStepper_VariantMirrorsOrientation pins the pair: the default axis reads
// back through Variant(), and SetVariant flips the live axis the layout
// branches on.
func TestStepper_VariantMirrorsOrientation(t *testing.T) {
	s := NewStepper("s")
	if s.Variant() != StepperVariant(StepperHorizontal) {
		t.Errorf("default Variant should be Horizontal, got %v", s.Variant())
	}
	s.SetVariant(StepperVertical)
	if s.Orientation != StepperVertical {
		t.Errorf("Orientation after SetVariant(Vertical): got %v", s.Orientation)
	}
	if s.Variant() != StepperVariant(StepperVertical) {
		t.Errorf("Variant after SetVariant(Vertical): got %v", s.Variant())
	}
}

// TestStepper_VariantAliasCompat pins that StepperVariant is the identical
// type to StepperOrientation, so axis names flow into Variant-typed slots
// without conversion.
func TestStepper_VariantAliasCompat(t *testing.T) {
	var v StepperVariant = StepperVertical
	s := NewStepper("s")
	s.SetVariant(v)
	if s.Orientation != StepperVertical {
		t.Errorf("alias-typed SetVariant should stick, got %v", s.Orientation)
	}
}
