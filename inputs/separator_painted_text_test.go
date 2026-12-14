package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestSeparatorReportsText(t *testing.T) {
	installLookTheme(t, false)
	s := NewSeparator("s")
	s.Text = "or"
	nat := s.Measure(render.Constraints{MaxW: 200, MaxH: 100})
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: nat.H})
	runs := s.PaintedText()
	if len(runs) != 1 || runs[0].Text != "or" {
		t.Fatalf("runs = %+v, want one run \"or\"", runs)
	}
	if !boxInside(runs[0].Box, s.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, s.Bounds())
	}
	testutil.AssertRunsInked(t, s)
}
