package appshellshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestOneShotPerNavVariant: the six chromes each have exactly one shot, named
// appshell-<slug>, and each builds an AppShell in its own Nav value.
func TestOneShotPerNavVariant(t *testing.T) {
	want := map[string]inputs.ShellNav{
		"appshell-rail":          inputs.ShellRail,
		"appshell-top-tabs":      inputs.ShellTopTabs,
		"appshell-drawer":        inputs.ShellDrawer,
		"appshell-sidebar":       inputs.ShellSidebar,
		"appshell-search-header": inputs.ShellSearchHeader,
		"appshell-top-bar":       inputs.ShellTopBar,
	}
	seen := map[string]bool{}
	for _, s := range All() {
		nav, ok := want[s.Name]
		if !ok {
			t.Errorf("unexpected shot %q", s.Name)
			continue
		}
		seen[s.Name] = true
		if got := s.Make().NavOf(); got != nav {
			t.Errorf("%s: NavOf() = %v, want %v", s.Name, got, nav)
		}
		if s.W != canvasW || s.H != canvasH {
			t.Errorf("%s: canvas %dx%d, want the shared %dx%d", s.Name, s.W, s.H, canvasW, canvasH)
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("no shot named %q", name)
		}
	}
}

// TestShotsStayInTheCanvas: every shot renders with its subject off the
// canvas edge, so the committed PNGs have no clipped chrome.
func TestShotsStayInTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim
	for _, s := range All() {
		s := s
		t.Run(s.Name, func(t *testing.T) {
			img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
			if got := scenes.TouchedEdges(img, bg); got != "" {
				t.Errorf("TouchedEdges = %q, want empty (canvas %dx%d)", got, s.W, s.H)
			}
		})
	}
}
