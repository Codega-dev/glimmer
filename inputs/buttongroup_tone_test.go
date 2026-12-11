package inputs_test

// TestButtonGroup_PerButtonToneSurvivesConnectedStyles pins the snapshot
// fix: connected-style snapshots must derive from the resolved (toned)
// styles, not the raw variant table — otherwise any per-button tone set
// after AddActionButton is shadowed forever and every grouped glyph
// paints the variant's Primary. Draws headless on a CPU surface and
// demands green pixels.
import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestButtonGroup_PerButtonToneSurvivesConnectedStyles(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	grp := inputs.NewButtonGroup("toneprobe", theme.ButtonText)
	grp.SetSize(theme.ButtonSizeSmall)
	btn := grp.AddActionButton("toneprobe-tone", "", func() {})
	btn.Flat = true
	btn.SetStartIcon(theme.IconCheck)
	btn.TextColor = theme.TokenColor(theme.ColorSuccess)
	btn.SetVariant(theme.ButtonText)

	grp.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	surf := canvas.NewCPUSurface(400, 100)
	grp.Draw(surf)
	img := surf.Image()

	green := theme.TokenColor(theme.ColorSuccess).Resolve(theme.Active().Tokens)
	var greenN, totalN int
	for y := 0; y < 100; y++ {
		for x := 0; x < 400; x++ {
			px := img.RGBAAt(x, y)
			if px.A < 0x80 {
				continue
			}
			totalN++
			px.A = 255
			dr := int(px.R) - int(green.R)
			dg := int(px.G) - int(green.G)
			db := int(px.B) - int(green.B)
			if dr*dr+dg*dg+db*db < 40*40 {
				greenN++
			}
		}
	}
	if greenN == 0 {
		t.Errorf("no toned pixels painted (total opaque=%d)", totalN)
	}
}
