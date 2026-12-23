package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroup_GapSetAfterButtonsUnpinsCorners pins that assigning Gap once
// the members exist, the order a .glimmer.go file writes it in, gives every
// member its own full rounding, and that going back to 0 joins them again.
func TestButtonGroup_GapSetAfterButtonsUnpinsCorners(t *testing.T) {
	light, _ := staleTestThemes()
	useStaleTestTheme(t, light)
	bg := NewButtonGroup("g", theme.ButtonOutlined)
	for _, l := range []string{"Start", "Stop", "Restart"} {
		bg.AddButton(l, l)
	}
	check := func(wantPinned bool) {
		t.Helper()
		bg.Layout(render.Rect{W: 400, H: 40})
		for i, b := range bg.buttons {
			if b.pinnedCorners != wantPinned {
				t.Errorf("gap %d, button %d: pinnedCorners = %v, want %v", bg.Gap, i, b.pinnedCorners, wantPinned)
			}
			if pinned := b.NormalStyle != nil; pinned != wantPinned {
				t.Errorf("gap %d, button %d: corner snapshot present = %v, want %v", bg.Gap, i, pinned, wantPinned)
			}
		}
	}
	check(true)
	bg.Gap = 4
	check(false)
	bg.Gap = 0
	check(true)
}
