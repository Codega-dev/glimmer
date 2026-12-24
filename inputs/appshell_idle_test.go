package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestAppShell_RelayoutIsQuiet pins that laying out an unchanged shell
// invalidates nothing, in every Nav. The window lays out each invalidated
// frame, so a shell that marks itself from Layout redraws forever.
func TestAppShell_RelayoutIsQuiet(t *testing.T) {
	for _, nav := range []ShellNav{ShellRail, ShellTopTabs, ShellDrawer, ShellSidebar, ShellSearchHeader, ShellTopBar} {
		s := NewAppShell("shell")
		s.Nav = nav
		r := render.Rect{W: 1200, H: 800}
		s.Layout(r)
		s.Layout(r)
		gen := core.FrameGeneration()
		s.Layout(r)
		if core.FrameGeneration() != gen {
			t.Errorf("nav %v: an unchanged relayout invalidated the frame", nav)
		}
	}
}
