package colorpickershots

import (
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestThemeSwatchesShotFits requires the Themes tab body to hold its
// subject: nothing may touch the canvas edge.
func TestThemeSwatchesShotFits(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	for _, s := range All() {
		if s.Name != "colorpicker-theme-swatches" {
			continue
		}
		if s.W != shotW || s.H != shotH {
			t.Errorf("%s: canvas %dx%d, want the family canvas %dx%d", s.Name, s.W, s.H, shotW, shotH)
		}
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: touches canvas edge(s) %q, want the swatch list fully inside", s.Name, got)
		}
	}
}

// TestFamilySharesOneCanvas requires every colour-picker scene to sit on the
// same canvas: the review card shows these shots side by side, so a second
// size would rescale one side. The dialog-wrapped shots are scrim shots and
// touch the edge by design (see the shotW/shotH comment); they share the
// canvas all the same.
func TestFamilySharesOneCanvas(t *testing.T) {
	for _, s := range All() {
		if s.W != shotW || s.H != shotH {
			t.Errorf("%s: canvas %dx%d, want the family canvas %dx%d", s.Name, s.W, s.H, shotW, shotH)
		}
	}
}
