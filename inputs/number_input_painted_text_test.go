package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestNumberInputPrefixReports(t *testing.T) {
	installLookTheme(t, false)
	n := NewNumberInput("n")
	n.SetPrefix("$")
	nat := n.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	n.Layout(render.Rect{X: 0, Y: 0, W: 240, H: nat.H})
	p, ok := n.input.StartAdornment.(*prefixAdornment)
	if !ok {
		t.Fatalf("StartAdornment = %T, want *prefixAdornment", n.input.StartAdornment)
	}
	runs := p.PaintedText()
	if len(runs) != 1 || runs[0].Text != "$" {
		t.Fatalf("runs = %+v, want one run \"$\"", runs)
	}
	if !boxInside(runs[0].Box, p.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, p.Bounds())
	}
	testutil.AssertRunsInked(t, p)
}
