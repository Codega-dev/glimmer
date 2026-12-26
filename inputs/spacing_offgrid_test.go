package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestOffGridSpacingSnapped pins the off-grid spacing values this plan snapped
// down to the 4px grid, at SpacingBase 4 (the owner-approved values) and shows
// each follows SpacingBase 5. The lead badge gap is a half unit, so it rounds
// the way Space rounds (2 at base 4, 3 at base 5).
func TestOffGridSpacingSnapped(t *testing.T) {
	for _, tc := range []struct {
		base            int
		numberEndGap    int
		chipGap         int
		badgeLead       int
		badgeTrail      int
		sliderBubbleGap int
	}{
		{base: 4, numberEndGap: 4, chipGap: 4, badgeLead: 2, badgeTrail: 4, sliderBubbleGap: 4},
		{base: 5, numberEndGap: 5, chipGap: 5, badgeLead: 3, badgeTrail: 5, sliderBubbleGap: 5},
	} {
		t.Run(fmt.Sprintf("base%d", tc.base), func(t *testing.T) {
			spacingRolesTheme(t, tc.base)

			if got := numberEndGap(); got != tc.numberEndGap {
				t.Errorf("numberEndGap() = %d, want %d", got, tc.numberEndGap)
			}

			c := NewChip("offgrid.chip", "label")
			c.ChipSize = ChipSizeMedium
			if got := c.dims().gap; got != tc.chipGap {
				t.Errorf("medium chip gap = %d, want %d", got, tc.chipGap)
			}

			tv := NewTabView("offgrid.tv")
			tv.AddTab("Inbox", core.NewBaseWidget("a"))
			tv.AddTab("Sent", core.NewBaseWidget("b"))
			b := NewBadge("offgrid.badge")
			b.SetCount(5)
			tv.SetTabBadge(0, b)
			tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})
			tv.Draw(canvas.NewCPUSurface(1000, 200))

			btn := tv.HeaderButton(0)
			textEnd := btn.Bounds().Right() - tabLabelPadRight(btn)
			bb := tv.TabBadge(0).Bounds()
			if got := bb.X - textEnd; got != tc.badgeLead {
				t.Errorf("badge lead gap = %d, want %d", got, tc.badgeLead)
			}
			next := tv.HeaderButton(1)
			if got := next.Bounds().X - bb.Right(); got != tc.badgeTrail {
				t.Errorf("badge trail gap = %d, want %d", got, tc.badgeTrail)
			}

			s := NewSlider("offgrid.slider")
			s.ValueLabelDisplay = SliderValueLabelOn
			if got := s.valueBubbleGap(); got != tc.sliderBubbleGap {
				t.Errorf("slider valueBubbleGap() = %d, want %d", got, tc.sliderBubbleGap)
			}
			// Measure reserves BasicTextHeight + valueBubbleGap above the
			// handle; the trackOffsetY site reads the same helper, so the two
			// cannot drift.
			m := s.Measure(render.Constraints{})
			if got, want := m.H, s.handlePx()+render.BasicTextHeight+tc.sliderBubbleGap; got != want {
				t.Errorf("slider Measure H = %d, want handle+BasicTextHeight+%d = %d", got, tc.sliderBubbleGap, want)
			}
		})
	}
}
