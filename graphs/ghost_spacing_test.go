package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestGhostPillPadSnappedToGrid pins the drag ghost pill to the spacing grid:
// its horizontal pad is the compact-surface inset role (InsetUnitSm) — 8 at
// base 4, 10 at base 5 — so the pill is the measured label plus twice the pad.
func TestGhostPillPadSnappedToGrid(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, tc := range []struct {
		base int
		pad  int
	}{
		{base: 4, pad: 8},
		{base: 5, pad: 10},
	} {
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: tc.base}})
		if got := ghostPillHPad(); got != tc.pad {
			t.Errorf("base %d: ghost pill hpad = %d, want %d (InsetUnitSm)", tc.base, got, tc.pad)
		}
		label := "hidden-table"
		rect := ghostPillRect(render.Point{X: 200, Y: 100}, label)
		wantW := render.MeasureUITextWidth(label) + 2*tc.pad
		if rect.W != wantW {
			t.Errorf("base %d: ghost pill width = %d, want text %d + 2*%d = %d",
				tc.base, rect.W, render.MeasureUITextWidth(label), tc.pad, wantW)
		}
		if rect.H != ghostPillH {
			t.Errorf("base %d: ghost pill height = %d, want %d (a size, not spacing)", tc.base, rect.H, ghostPillH)
		}
	}
}
