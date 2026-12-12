package scenes

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestPlacePinsTheClock(t *testing.T) {
	var seen time.Time
	Place(Scene{Name: "clock-probe", W: 40, H: 40, Make: func() core.Widget {
		seen = clock.Now()
		return testutil.NewFakeLeaf("x", 10, 10)
	}})
	if !seen.Equal(pinnedNow) {
		t.Errorf("clock seen during Place = %v, want %v", seen, pinnedNow)
	}
	if got := clock.Now(); got.Equal(pinnedNow) {
		t.Errorf("clock after Place = %v, want the caller's clock restored", got)
	}
}

func TestRenderPinsTheClock(t *testing.T) {
	prevTheme := theme.Active()
	defer theme.SetTheme(prevTheme)
	theme.SetTheme(themes.Light())

	var seen time.Time
	Render(Scene{Name: "clock-probe", W: 40, H: 40, Make: func() core.Widget {
		seen = clock.Now()
		return testutil.NewFakeLeaf("x", 10, 10)
	}})
	if !seen.Equal(pinnedNow) {
		t.Errorf("clock seen during Render = %v, want %v", seen, pinnedNow)
	}
	if got := clock.Now(); got.Equal(pinnedNow) {
		t.Errorf("clock after Render = %v, want the caller's clock restored", got)
	}
}
