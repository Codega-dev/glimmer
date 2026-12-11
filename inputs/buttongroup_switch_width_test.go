package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestSwitchMeasureFitsWidestSegment pins the switch measure contract: a
// switch is n equal segments, each as wide as its widest label, so Measure
// returns n × the widest member and a layout at the measured size leaves
// every segment at least its label's natural width.
func TestSwitchMeasureFitsWidestSegment(t *testing.T) {
	installPolishTheme(t)
	for _, labels := range [][]string{
		{"Off", "On"},
		{"Linear", "Log", "Diverging"},
	} {
		g := NewSwitchGroup("sw", labels...)
		sz := g.Measure(render.Constraints{})
		g.Layout(render.Rect{W: sz.W, H: sz.H})
		widest := 0
		wants := make([]int, len(labels))
		for i := range labels {
			wants[i] = g.Button(i).Measure(render.Constraints{MaxH: sz.H}).W
			if wants[i] > widest {
				widest = wants[i]
			}
		}
		for i := range labels {
			if got := g.EntryBounds(i).W; got < wants[i] {
				t.Errorf("labels %q: segment %d slot width %d, want >= natural %d",
					labels, i, got, wants[i])
			}
		}
		if sz.W != len(labels)*widest {
			t.Errorf("labels %q: measure width %d, want %d (n × widest)",
				labels, sz.W, len(labels)*widest)
		}
	}
}
