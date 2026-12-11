package badgeshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func findShot(name string) (Shot, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Shot{}, false
}

func TestBadgeShotsUseThemeTokens(t *testing.T) {
	s, ok := findShot("badge-dot-error")
	if !ok {
		t.Fatal("badge-dot-error shot not found")
	}
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	lightImg := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
	lightDot := lightImg.RGBAAt(s.W/2, s.H/2)
	theme.SetTheme(themes.Dark())
	darkImg := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
	darkDot := darkImg.RGBAAt(s.W/2, s.H/2)
	if lightDot == darkDot {
		t.Errorf("error-dot centre colour identical under both themes (%v); want theme-resolved Error to differ between Light and Dark", lightDot)
	}
}
