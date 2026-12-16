package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestSelectableListReportsOptions(t *testing.T) {
	installLookTheme(t, false)
	cb := NewCheckbox("cb", []string{"Apples", "Pears", "Plums"})
	nat := cb.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	cb.Layout(render.Rect{X: 10, Y: 10, W: nat.W, H: nat.H})
	runs := cb.PaintedText()
	want := []string{"Apples", "Pears", "Plums"}
	if len(runs) != len(want) {
		t.Fatalf("runs = %+v, want %v", runs, want)
	}
	for i, r := range runs {
		if r.Text != want[i] {
			t.Errorf("run %d = %q, want %q", i, r.Text, want[i])
		}
		if !boxInside(r.Box, cb.Bounds()) {
			t.Errorf("run %d box %+v outside bounds %+v", i, r.Box, cb.Bounds())
		}
	}
	testutil.AssertRunsInked(t, cb)
}

func TestSelectableListSqueezedOptionReportsShortBox(t *testing.T) {
	installLookTheme(t, false)
	cb := NewCheckbox("cb", []string{"A rather long option label"})
	nat := cb.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	cb.Layout(render.Rect{X: 0, Y: 0, W: 80, H: nat.H})
	runs := cb.PaintedText()
	if len(runs) != 1 {
		t.Fatalf("runs = %+v", runs)
	}
	if runs[0].NaturalW <= runs[0].Box.W {
		t.Fatalf("NaturalW %d <= Box.W %d", runs[0].NaturalW, runs[0].Box.W)
	}
}
