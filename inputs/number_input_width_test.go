package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestNumberInputWidthStableAcrossValues asserts that the measured width of a
// NumberInput is a pure function of Digits — typing a long value into the
// embedded TextInput must NOT widen the box. Mirrors HTML `<input size>` /
// QSpinBox / GTK `width-chars` semantics; the bouncing behaviour that this
// test guards against is exactly the inspector-panel inconsistency we set
// out to fix.
func TestNumberInputWidthStableAcrossValues(t *testing.T) {
	installNumberTheme(t)

	n := NewNumberInput("nw")
	n.Digits = 3
	base := n.Measure(render.Constraints{}).W

	for _, v := range []float64{0, 1, 99, 1234567890, -1234567890} {
		n.SetValue(v)
		got := n.Measure(render.Constraints{}).W
		if got != base {
			t.Errorf("width changed with Value=%v: got %d, want %d", v, got, base)
		}
	}
}

// TestNumberInputWidthScalesWithDigits asserts that increasing Digits grows
// the intrinsic width and decreasing it shrinks the intrinsic width. This is
// the capacity knob — callers reach for it instead of SetMinSize when they
// want a wider/narrower field.
func TestNumberInputWidthScalesWithDigits(t *testing.T) {
	installNumberTheme(t)

	n := NewNumberInput("nd")

	n.Digits = 2
	small := n.Measure(render.Constraints{}).W

	n.Digits = 5
	large := n.Measure(render.Constraints{}).W

	if !(small < large) {
		t.Errorf("expected Digits=2 width (%d) < Digits=5 width (%d)", small, large)
	}
	if got := n.DigitsWidth(); got != large {
		t.Errorf("DigitsWidth() = %d, want %d (matches Measure width)", got, large)
	}
}
