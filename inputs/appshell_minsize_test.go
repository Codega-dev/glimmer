package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestAppShellMinSize pins that an AppShell owns a real minimum size derived
// from theme tokens, so a shrinking parent cannot crush it to 1x1. For each
// of the six chrome variants it seeds a single page and checks both the tight
// 1x1 Measure (at least 8 on each axis) and that the floor never exceeds the
// shell's natural measured size.
func TestAppShellMinSize(t *testing.T) {
	for _, v := range allShellNavs {
		t.Run(v.String(), func(t *testing.T) {
			sh := inputs.NewAppShell("shell")
			sh.AddPage("Home", "home", shellPage("p0", "Home"))
			sh.SetNav(v)

			floor := sh.Base().Hints.Min
			if floor.W <= 0 || floor.H <= 0 {
				t.Fatalf("AppShell declared no intrinsic minimum (Hints.Min=%v)", floor)
			}

			tight := sh.Measure(render.Constraints{MaxW: 1, MaxH: 1})
			if tight.W < 8 || tight.H < 8 {
				t.Errorf("tight Measure = %v, want at least 8x8", tight)
			}
			if tight.W < floor.W || tight.H < floor.H {
				t.Errorf("tight Measure = %v, below declared floor %v", tight, floor)
			}

			natural := sh.Measure(render.Constraints{})
			if natural.W < floor.W || natural.H < floor.H {
				t.Errorf("natural Measure = %v, below floor %v", natural, floor)
			}
		})
	}
}
