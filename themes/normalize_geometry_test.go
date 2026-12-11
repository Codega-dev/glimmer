package themes

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestTooltipAndCalendarDefaultsAreSpaceMultiples pins the Space-derived
// geometry defaults: at base 4 the arrow is 4 (was a 6px literal), the anchor
// gap is 4 and the month gap is 24; at base 5 they scale to 5, 5 and 30.
func TestTooltipAndCalendarDefaultsAreSpaceMultiples(t *testing.T) {
	got := normalizeGeometryTokens(theme.Tokens{})
	if got.TooltipArrowSize != 4 {
		t.Errorf("TooltipArrowSize at base 4 = %d, want 4", got.TooltipArrowSize)
	}
	if got.TooltipAnchorGap != 4 {
		t.Errorf("TooltipAnchorGap at base 4 = %d, want 4", got.TooltipAnchorGap)
	}
	if got.CalendarMonthGap != 24 {
		t.Errorf("CalendarMonthGap at base 4 = %d, want 24", got.CalendarMonthGap)
	}

	got = normalizeGeometryTokens(theme.Tokens{SpacingBase: 5})
	if got.TooltipArrowSize != 5 {
		t.Errorf("TooltipArrowSize at base 5 = %d, want 5", got.TooltipArrowSize)
	}
	if got.TooltipAnchorGap != 5 {
		t.Errorf("TooltipAnchorGap at base 5 = %d, want 5", got.TooltipAnchorGap)
	}
	if got.CalendarMonthGap != 30 {
		t.Errorf("CalendarMonthGap at base 5 = %d, want 30", got.CalendarMonthGap)
	}
}
