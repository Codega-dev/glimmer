package menushots

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestCompleteCommandShotsStayInTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim
	for _, s := range All() {
		if s.Name != "menu-complete-command" && s.Name != "menu-complete-command-highlight" {
			continue
		}
		s := s
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: TouchedEdges=%q, want empty (canvas %dx%d)", s.Name, got, s.W, s.H)
		}
	}
}
