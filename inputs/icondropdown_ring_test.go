package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The read-access ring follows the trigger's corners: it reaches the corner
// pixel of a square button and stays clear of it on a round one.
func TestIconDropdown_ReadRingFollowsTheTrigger(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, tc := range []struct {
		name          string
		theme, button render.ShapeRole
		corner        bool
	}{
		{"sharp theme", render.Sharp, render.ShapeInherit, true},
		{"pill theme", render.Pill, render.ShapeInherit, false},
		{"sharp button", render.Soft, render.Sharp, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
				SpacingBase: 4, Shape: tc.theme,
				OutlineVariant: color.RGBA{R: 0xc4, G: 0xc6, B: 0xd0, A: 0xff},
			}})
			d := NewIconDropdown("dd")
			d.button.SetShape(tc.button)
			d.SetAccess(core.AccessRead)
			d.Layout(render.Rect{W: 40, H: 40})
			surf := canvas.NewCPUSurface(40, 40)
			d.Draw(surf)
			if _, _, _, a := surf.Image().At(0, 0).RGBA(); (a > 0) != tc.corner {
				t.Errorf("corner pixel alpha %d, want inked %v", a>>8, tc.corner)
			}
		})
	}
}
