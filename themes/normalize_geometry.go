package themes

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// normalizeGeometryTokens installs density, shape, motion, tooltip, and
// datetime defaults.
func normalizeGeometryTokens(t theme.Tokens) theme.Tokens {
	// Spacing grid unit — the single density lever; every Space(n) resolves against
	// it. Default 4dp when a recipe leaves it unset (must precede the spacing-derived
	// component sizing below).
	if t.SpacingBase == 0 {
		t.SpacingBase = 4
	}
	// ── Shape ────────────────────────────────────────────────────────────────
	// App-wide default corner family for general widgets. The zero value is
	// ShapeInherit ("unset"), which we resolve to Soft; an explicit Sharp/Pill
	// from the theme editor is non-zero and preserved.
	if t.Shape == render.ShapeInherit {
		t.Shape = render.Soft
	}
	if t.SkeletonOpacityMin == 0 {
		t.SkeletonOpacityMin = 0.24
	}
	if t.SkeletonOpacityMax == 0 {
		t.SkeletonOpacityMax = 0.36
	}
	if t.ChatBubbleMaxWidthPct == 0 {
		t.ChatBubbleMaxWidthPct = 80 // bubble hugs text, wraps before the full row
	}
	if t.ChatInputMaxRows == 0 {
		t.ChatInputMaxRows = 4
	}
	// ── Motion (Material 3 spec at 60fps) ───────────────────────────────────────────
	if t.MotionDurationShort == 0 {
		t.MotionDurationShort = 6 // 100ms
	}
	if t.MotionDurationMedium == 0 {
		t.MotionDurationMedium = 15 // 250ms
	}
	if t.MotionDurationLong == 0 {
		t.MotionDurationLong = 30 // 500ms
	}
	if t.UndoCoalesceWindow == 0 {
		t.UndoCoalesceWindow = 30 // 500ms — typing-run coalescer
	}
	// ── Tooltip ─────────────────────────────────────────────────────────────
	if t.TooltipMaxWidth == 0 {
		t.TooltipMaxWidth = 300 // Material 3 / MUI Tooltip default
	}
	if t.TooltipRichMaxWidth == 0 {
		t.TooltipRichMaxWidth = 320 // Material 3 rich tooltip max width
	}
	if t.TooltipArrowSize == 0 {
		t.TooltipArrowSize = t.Space(1)
	}
	if t.TooltipAnchorGap == 0 {
		t.TooltipAnchorGap = t.Space(theme.GapUnitTight)
	}
	// TooltipLeaveDelay defaults to 0 (immediate dismiss); callers opt into
	// a delay for interactive tooltips.
	// ── Datetime primitives (Material 3 / MUI date-picker spec) ─────────────────────
	if t.CalendarCellSize == 0 {
		t.CalendarCellSize = 40
	}
	// CalendarCellGap defaults to 0 — cells touch unless a theme bumps it.
	if t.CalendarHeaderHeight == 0 {
		t.CalendarHeaderHeight = 40
	}
	if t.CalendarMonthGap == 0 {
		t.CalendarMonthGap = t.Space(6)
	}
	if t.ClockFaceSize == 0 {
		t.ClockFaceSize = 256
	}
	if t.ClockHandWidth == 0 {
		t.ClockHandWidth = 3
	}
	if t.ClockHubRadius == 0 {
		t.ClockHubRadius = 6
	}
	if t.DigitalClockRowHeight == 0 {
		t.DigitalClockRowHeight = 36
	}
	if t.DigitalClockMinWidth == 0 {
		t.DigitalClockMinWidth = 88
	}
	if t.DigitalClockSectionWidth == 0 {
		t.DigitalClockSectionWidth = 56
	}
	if t.PickerToolbarHeight == 0 {
		t.PickerToolbarHeight = 72 // roomy enough for the Headline-role title
	}
	if t.PickerActionsHeight == 0 {
		t.PickerActionsHeight = 52
	}
	if t.PickerSurfaceMaxHeight == 0 {
		t.PickerSurfaceMaxHeight = 456
	}
	return t
}
