package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestStepperVariantsAreRegistered pins the Stepper's named variants. Until they
// existed the widget had none at all, so the designer's inspector had nothing to
// filter against and offered the raw field set — including AlternativeLabel on a
// Vertical stepper, which ignores it.
func TestStepperVariantsAreRegistered(t *testing.T) {
	got := map[string]bool{}
	for _, name := range catalog.Variants("Stepper") {
		got[name] = true
	}
	for _, want := range []string{"Horizontal", "Vertical", "AlternativeLabel", "NonLinear"} {
		if !got[want] {
			t.Errorf("Stepper is missing the %q variant (registered: %v)", want, catalog.Variants("Stepper"))
		}
	}
}

// TestStepperVariantsApplyAndFilter checks both halves of a variant: the field
// overrides really configure the widget, and the inspector allow-list leaves out
// what the variant already decided.
func TestStepperVariantsApplyAndFilter(t *testing.T) {
	cases := []struct {
		variant      string
		wantOrient   StepperOrientation
		wantAltLabel bool
		wantNonLin   bool
		show         []string
		hide         []string
	}{
		{"Horizontal", StepperHorizontal, false, false, []string{"NonLinear"}, []string{"Orientation", "AlternativeLabel"}},
		// Vertical hides AlternativeLabel too: the flag is horizontal-only, so on
		// a vertical rail it would be a control that changes nothing.
		{"Vertical", StepperVertical, false, false, []string{"NonLinear", "RailWidth"}, []string{"Orientation", "AlternativeLabel"}},
		{"AlternativeLabel", StepperHorizontal, true, false, []string{"NonLinear"}, []string{"Orientation", "AlternativeLabel"}},
		{"NonLinear", StepperHorizontal, false, true, []string{"Orientation", "AlternativeLabel"}, []string{"NonLinear"}},
	}
	for _, tc := range cases {
		t.Run(tc.variant, func(t *testing.T) {
			v, ok := catalog.LookupVariant("Stepper", tc.variant)
			if !ok {
				t.Fatalf("no %q variant", tc.variant)
			}
			s := NewStepper("s")
			catalog.ApplyVariant(s, "Stepper", tc.variant)
			if s.Orientation != tc.wantOrient {
				t.Errorf("Orientation = %v, want %v", s.Orientation, tc.wantOrient)
			}
			if s.AlternativeLabel != tc.wantAltLabel {
				t.Errorf("AlternativeLabel = %v, want %v", s.AlternativeLabel, tc.wantAltLabel)
			}
			if s.NonLinear != tc.wantNonLin {
				t.Errorf("NonLinear = %v, want %v", s.NonLinear, tc.wantNonLin)
			}

			shown := map[string]bool{}
			for _, f := range v.InspectorFields {
				shown[f] = true
			}
			for _, f := range tc.show {
				if !shown[f] {
					t.Errorf("%q should leave %s for the designer to set", tc.variant, f)
				}
			}
			for _, f := range tc.hide {
				if shown[f] {
					t.Errorf("%q surfaces %s, which the variant already decides", tc.variant, f)
				}
			}
		})
	}
}
