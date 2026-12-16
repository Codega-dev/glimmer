package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestSliderReportsMarksAndValue(t *testing.T) {
	installLookTheme(t, false)
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.SetValue(40)
	s.Marks = []SliderMark{{Value: 0, Label: "0"}, {Value: 100, Label: "100"}}
	s.ValueLabelDisplay = SliderValueLabelOn
	nat := s.Measure(render.Constraints{MaxW: 300, MaxH: 200})
	s.Layout(render.Rect{X: 0, Y: 0, W: 240, H: nat.H})
	var got []string
	for _, r := range s.PaintedText() {
		got = append(got, r.Text)
		if !boxInside(r.Box, s.Bounds()) {
			t.Errorf("run %q box %+v outside bounds %+v", r.Text, r.Box, s.Bounds())
		}
	}
	want := []string{"0", "100", s.formatValue(40)}
	if len(got) != len(want) {
		t.Fatalf("runs %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("run %d = %q, want %q", i, got[i], want[i])
		}
	}
	testutil.AssertRunsInked(t, s)
}

func TestSliderHiddenValueLabelNotReported(t *testing.T) {
	installLookTheme(t, false)
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.SetValue(40)
	s.ValueLabelDisplay = SliderValueLabelOff
	s.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 40})
	if runs := s.PaintedText(); len(runs) != 0 {
		t.Fatalf("runs = %+v, want none", runs)
	}
}
