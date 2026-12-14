package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestBadgeReportsCount(t *testing.T) {
	installLookTheme(t, false)
	b := NewBadge("b")
	b.SetCount(12)
	nat := b.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	b.Layout(render.Rect{X: 4, Y: 4, W: nat.W, H: nat.H})
	runs := b.PaintedText()
	if len(runs) != 1 || runs[0].Text != "12" {
		t.Fatalf("runs = %+v, want one run \"12\"", runs)
	}
	if !boxInside(runs[0].Box, b.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, b.Bounds())
	}
	if runs[0].Fill.A != 0xff {
		t.Fatalf("Fill %v, want the opaque badge fill", runs[0].Fill)
	}
	testutil.AssertRunsInked(t, b)
}
