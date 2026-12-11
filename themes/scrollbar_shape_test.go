package themes

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Every scrollbar thumb takes its radius from the theme's global shape role:
// round under Soft and Pill (clamped to half the 6px width), square under Sharp.
func TestScrollbarThumbRadius_FollowsShapeRole(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, tc := range []struct {
		role render.ShapeRole
		want int
	}{{render.Soft, 3}, {render.Sharp, 0}, {render.Pill, 3}} {
		th := Light()
		th.Tokens.Shape = tc.role
		theme.SetTheme(th)
		if got := theme.ScrollbarThumbRadius(6, 40); got != tc.want {
			t.Errorf("role %v: radius(6, 40) = %d, want %d", tc.role, got, tc.want)
		}
	}
	theme.SetTheme(Light())
	for _, sz := range [][2]int{{0, 40}, {6, 0}, {-1, 5}} {
		if got := theme.ScrollbarThumbRadius(sz[0], sz[1]); got != 0 {
			t.Errorf("radius(%d, %d) = %d, want 0", sz[0], sz[1], got)
		}
	}
}
