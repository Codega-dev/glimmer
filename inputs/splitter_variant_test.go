package inputs

import (
	"testing"
)

// TestSplitter_VariantMirrorsOrientation pins the pair: the constructor axis
// reads back through Variant(), and SetVariant flips the live axis that the
// layout branches on.
func TestSplitter_VariantMirrorsOrientation(t *testing.T) {
	s := NewSplitter("s", SplitterVertical)
	if s.Variant() != SplitterVariant(SplitterVertical) {
		t.Errorf("Variant should mirror the constructor axis, got %v", s.Variant())
	}
	s.SetVariant(SplitterHorizontal)
	if s.Orientation != SplitterHorizontal {
		t.Errorf("Orientation after SetVariant(Horizontal): got %v", s.Orientation)
	}
	// Setting the current axis is a no-op.
	s.SetVariant(SplitterHorizontal)
	if s.Orientation != SplitterHorizontal {
		t.Errorf("Orientation should stay Horizontal, got %v", s.Orientation)
	}
}

// TestSplitter_VariantAliasCompat pins that SplitterVariant is the identical
// type to SplitterOrientation, so axis names flow into Variant-typed slots
// without conversion.
func TestSplitter_VariantAliasCompat(t *testing.T) {
	var v SplitterVariant = SplitterVertical
	s := NewSplitter("s", SplitterHorizontal)
	s.SetVariant(v)
	if s.Variant() != SplitterVariant(SplitterVertical) {
		t.Errorf("alias-typed SetVariant should stick, got %v", s.Variant())
	}
}
