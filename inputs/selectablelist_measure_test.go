package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// paintedLabelOptions are the labels that exposed the defect: short words whose
// proportional UI-face advance DrawUIText paints is wider than the monospace
// estimate Measure used to reserve, so the label clipped. "sum"/"max" reserve
// ~21px but paint ~24px; "Enabled" clips the same way.
var paintedLabelOptions = []string{"sum", "max", "Enabled"}

func assertRunsReservePaintedWidth(t *testing.T, runs []core.TextRun, what string) {
	t.Helper()
	if len(runs) == 0 {
		t.Fatalf("%s: no painted text runs", what)
	}
	for _, r := range runs {
		if r.Box.W < r.NaturalW {
			t.Errorf("%s: run %q Box.W %d < NaturalW %d", what, r.Text, r.Box.W, r.NaturalW)
		}
	}
}

// TestCheckboxReservesPaintedLabelWidth lays a Checkbox and a RadioButton out at
// their natural width and requires every PaintedText run's box to be at least
// as wide as the text actually paints (NaturalW).
func TestCheckboxReservesPaintedLabelWidth(t *testing.T) {
	installLookTheme(t, false)

	cb := NewCheckbox("cb", paintedLabelOptions)
	nat := cb.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	cb.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	assertRunsReservePaintedWidth(t, cb.PaintedText(), "Checkbox")

	rb := NewRadioButton("rb", paintedLabelOptions)
	natR := rb.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	rb.Layout(render.Rect{X: 0, Y: 0, W: natR.W, H: natR.H})
	assertRunsReservePaintedWidth(t, rb.PaintedText(), "RadioButton")
}

// TestCardReservesPaintedTitleWidth applies the same check to the Card variant:
// each tile's title box must reserve the title's painted width.
func TestCardReservesPaintedTitleWidth(t *testing.T) {
	installLookTheme(t, false)

	rb := NewRadioButton("rc", paintedLabelOptions)
	rb.Indicator = SelectableIndicatorCard
	nat := rb.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	rb.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	assertRunsReservePaintedWidth(t, rb.PaintedText(), "Card")
}

// TestSelectableMeasureNeverShrinks asserts the natural width Measure reserves
// after the fix is at least the width the old monospace estimate produced.
func TestSelectableMeasureNeverShrinks(t *testing.T) {
	installLookTheme(t, false)
	cs := render.Constraints{MaxW: 400, MaxH: 400}

	cb := NewCheckbox("cb", paintedLabelOptions)
	if got, want := cb.Measure(cs).W, oldBoxRingNaturalW(cb.SelectableList, cb.boxSize(), paintedLabelOptions); got < want {
		t.Errorf("Checkbox natural W %d < old monospace estimate %d", got, want)
	}

	rb := NewRadioButton("rb", paintedLabelOptions)
	if got, want := rb.Measure(cs).W, oldBoxRingNaturalW(rb.SelectableList, rb.outerD(), paintedLabelOptions); got < want {
		t.Errorf("RadioButton natural W %d < old monospace estimate %d", got, want)
	}
}

// oldBoxRingNaturalW reconstructs the natural width Measure reserved before the
// fix: the monospace label estimate (render.MaxOptionWidth) in place of the
// painted-width reservation, with the same indicator / gap / padding geometry.
func oldBoxRingNaturalW(sl *SelectableList, indicatorW int, opts []string) int {
	oldLabelW := render.MaxOptionWidth(opts)
	labelGap := 0
	if oldLabelW > 0 {
		labelGap = theme.Active().Tokens.Space(theme.GapUnitDefault)
	}
	st := sl.themedStyle()
	return indicatorW + labelGap + oldLabelW + st.Padding.Left + st.Padding.Right
}
