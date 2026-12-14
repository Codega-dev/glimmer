package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestAvatarReportsInitials(t *testing.T) {
	installLookTheme(t, false)
	a := NewAvatar("a", "RS")
	nat := a.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	a.Layout(render.Rect{X: 2, Y: 2, W: nat.W, H: nat.H})
	runs := a.PaintedText()
	if len(runs) != 1 || runs[0].Text != "RS" {
		t.Fatalf("runs = %+v, want one run \"RS\"", runs)
	}
	if !boxInside(runs[0].Box, a.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, a.Bounds())
	}
	testutil.AssertRunsInked(t, a)
}
