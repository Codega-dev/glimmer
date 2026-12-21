package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestAppShellMinSize pins that an AppShell owns a real minimum size derived
// from theme tokens, so a shrinking parent cannot crush it to 1x1. For each
// of the six chrome variants it seeds a single page and checks:
//   - the tight 1x1 Measure is at least 8 on both axes (the declared floor),
//   - the floor is no larger than the shell's natural (unfloored) size, so a
//     floor that exceeded the natural size would be caught rather than masked
//     by ClampToHints, and
//   - restoring the floor does not inflate the unconstrained Measure.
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

			// Measure the natural size with the floor removed, so the floor
			// cannot mask an oversized declaration through ClampToHints.
			sh.SetMinSize(0, 0)
			natural := sh.Measure(render.Constraints{})
			sh.SetMinSize(floor.W, floor.H)

			if natural.W < floor.W || natural.H < floor.H {
				t.Errorf("natural Measure %v is below the declared floor %v", natural, floor)
			}

			restored := sh.Measure(render.Constraints{})
			if restored != natural {
				t.Errorf("unconstrained Measure with floor restored = %v, want %v (floor inflated the size)", restored, natural)
			}
		})
	}
}
