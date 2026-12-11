package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestClampSize_NoHintsNoConstraintsReturnsNatural(t *testing.T) {
	got := ClampSize(render.Size{W: 50, H: 30}, SizeHints{}, render.Constraints{})
	if got != (render.Size{W: 50, H: 30}) {
		t.Fatalf("expected natural size unchanged, got %+v", got)
	}
}

func TestClampSize_PreferredRaisesNaturalWhenSmaller(t *testing.T) {
	hints := SizeHints{Preferred: render.Size{W: 100, H: 40}}
	got := ClampSize(render.Size{W: 50, H: 20}, hints, render.Constraints{})
	if got != (render.Size{W: 100, H: 40}) {
		t.Fatalf("expected preferred to win, got %+v", got)
	}
}

func TestClampSize_PreferredIgnoredWhenNaturalLarger(t *testing.T) {
	hints := SizeHints{Preferred: render.Size{W: 100, H: 40}}
	got := ClampSize(render.Size{W: 200, H: 60}, hints, render.Constraints{})
	if got != (render.Size{W: 200, H: 60}) {
		t.Fatalf("expected natural to remain when bigger than preferred, got %+v", got)
	}
}

func TestClampSize_MinFloors(t *testing.T) {
	hints := SizeHints{Min: render.Size{W: 80, H: 25}}
	got := ClampSize(render.Size{W: 10, H: 10}, hints, render.Constraints{})
	if got != (render.Size{W: 80, H: 25}) {
		t.Fatalf("min should floor: got %+v", got)
	}
}

func TestClampSize_MaxCaps(t *testing.T) {
	hints := SizeHints{Max: render.Size{W: 60, H: 20}}
	got := ClampSize(render.Size{W: 200, H: 80}, hints, render.Constraints{})
	if got != (render.Size{W: 60, H: 20}) {
		t.Fatalf("max should cap: got %+v", got)
	}
}

func TestClampSize_ConstraintsCap(t *testing.T) {
	got := ClampSize(render.Size{W: 500, H: 500}, SizeHints{}, render.Constraints{MaxW: 100, MaxH: 80})
	if got != (render.Size{W: 100, H: 80}) {
		t.Fatalf("constraint MaxW/MaxH should cap: got %+v", got)
	}
}

// TestClampSize_HintsMinBeatsConstraintMax encodes the layout-model rule:
// a widget's declared Hints.Min is a hard floor that the parent's MaxW/MaxH
// can't violate. A child squeezed below its declared minimum has to surface
// that fact upward (this test) so the chain has a chance to grow or — at
// worst — visibly overflow rather than silently render at the wrong size.
func TestClampSize_HintsMinBeatsConstraintMax(t *testing.T) {
	hints := SizeHints{Min: render.Size{W: 200, H: 80}}
	got := ClampSize(render.Size{W: 50, H: 30}, hints, render.Constraints{MaxW: 100, MaxH: 40})
	if got != (render.Size{W: 200, H: 80}) {
		t.Fatalf("Hints.Min should win over constraint MaxW/MaxH: got %+v", got)
	}
}

// TestClampSize_ConstraintMaxStillCapsWithoutHintsMin keeps the flexible
// case working: a widget without an explicit Hints.Min still adapts to
// the parent's bounds. Pairs with HintsMinBeatsConstraintMax above.
func TestClampSize_ConstraintMaxStillCapsWithoutHintsMin(t *testing.T) {
	got := ClampSize(render.Size{W: 500, H: 500}, SizeHints{}, render.Constraints{MaxW: 100, MaxH: 80})
	if got != (render.Size{W: 100, H: 80}) {
		t.Fatalf("without Hints.Min, constraint should still cap: got %+v", got)
	}
}

func TestClampSize_ConstraintMinFloors(t *testing.T) {
	got := ClampSize(render.Size{W: 10, H: 10}, SizeHints{}, render.Constraints{MinW: 50, MinH: 40})
	if got != (render.Size{W: 50, H: 40}) {
		t.Fatalf("constraint MinW/MinH should floor: got %+v", got)
	}
}

func TestClampSize_ZeroMaxIsUnbounded(t *testing.T) {
	got := ClampSize(render.Size{W: 5000, H: 5000}, SizeHints{}, render.Constraints{})
	if got != (render.Size{W: 5000, H: 5000}) {
		t.Fatalf("zero Max in constraints should be unbounded: got %+v", got)
	}
}

func TestClampSize_StretchIgnoredAtMeasure(t *testing.T) {
	// Stretch is a layout-time concern; ClampSize must not inflate to consume
	// available constraint space just because a stretch value is set.
	hints := SizeHints{StretchH: 99, StretchV: 99}
	got := ClampSize(render.Size{W: 40, H: 20}, hints, render.Constraints{MaxW: 800, MaxH: 600})
	if got != (render.Size{W: 40, H: 20}) {
		t.Fatalf("stretch should not affect measured size: got %+v", got)
	}
}

func TestBaseWidgetMeasure_AppliesHints(t *testing.T) {
	bw := NewBaseWidget("x")
	bw.SetMinSize(40, 20)
	got := bw.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	if got != (render.Size{W: 40, H: 20}) {
		t.Fatalf("expected min hints to lift natural zero: got %+v", got)
	}
}

func TestBreakpointFor(t *testing.T) {
	cases := []struct {
		name string
		c    render.Constraints
		want Breakpoint
	}{
		{"unbounded", render.Constraints{MaxW: 0}, BpXl},
		{"xsLow", render.Constraints{MaxW: 320}, BpXs},
		{"xsHigh", render.Constraints{MaxW: BreakpointSm - 1}, BpXs},
		{"smLow", render.Constraints{MaxW: BreakpointSm}, BpSm},
		{"smHigh", render.Constraints{MaxW: BreakpointMd - 1}, BpSm},
		{"mdLow", render.Constraints{MaxW: BreakpointMd}, BpMd},
		{"mdHigh", render.Constraints{MaxW: BreakpointLg - 1}, BpMd},
		{"lgLow", render.Constraints{MaxW: BreakpointLg}, BpLg},
		{"lgHigh", render.Constraints{MaxW: BreakpointXl - 1}, BpLg},
		{"xl", render.Constraints{MaxW: BreakpointXl}, BpXl},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BreakpointFor(tc.c); got != tc.want {
				t.Errorf("BreakpointFor(%+v) = %v, want %v", tc.c, got, tc.want)
			}
		})
	}
}

func TestIsBelowAndAtLeast(t *testing.T) {
	c := render.Constraints{MaxW: BreakpointMd} // resolves to BpMd
	if !IsBelow(c, BpLg) {
		t.Errorf("IsBelow(BpMd, BpLg) should be true")
	}
	if IsBelow(c, BpMd) {
		t.Errorf("IsBelow(BpMd, BpMd) should be false")
	}
	if !IsAtLeast(c, BpMd) {
		t.Errorf("IsAtLeast(BpMd, BpMd) should be true")
	}
	if IsAtLeast(c, BpLg) {
		t.Errorf("IsAtLeast(BpMd, BpLg) should be false")
	}
}
