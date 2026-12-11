package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTabView_NavRailUsesNavCells verifies the NavigationRail variant: a
// vertical TabView with NavRail set restyles its destination tabs as M3
// nav-rail cells (theme.ButtonNav: icon-above with a SecondaryContainer pill),
// so the TabView can stand in for the old NavigationRail widget.
func TestTabView_NavRailUsesNavCells(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	tv.AddTab("Search", testutil.NewFakeLeaf("p1", 10, 10))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	for i := 0; i < 2; i++ {
		btn := tv.HeaderButton(i)
		if btn.Variant != theme.ButtonNav {
			t.Errorf("tab %d variant = %v, want ButtonNav (nav-rail cell)", i, btn.Variant)
		}
		if !btn.Label.IconAbove {
			t.Errorf("tab %d should render icon-above (nav cell)", i)
		}
	}
}

// TestTabView_VerticalWithoutNavRailKeepsTextTabs guards the opt-in: a plain
// vertical TabView (the SidebarTabs preset) keeps its full-width text tabs +
// side-bar indicator and must NOT silently adopt nav cells.
func TestTabView_VerticalWithoutNavRailKeepsTextTabs(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true // SidebarTabs, NavRail unset
	tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	if tv.HeaderButton(0).Variant == theme.ButtonNav {
		t.Error("a vertical TabView without NavRail should not use ButtonNav cells")
	}
}
