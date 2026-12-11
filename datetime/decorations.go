package datetime

import "image/color"

// DayDecoration paints supplementary information on a Calendar day
// cell — a numeric badge for "events today," a colored dot for
// holidays / availability, and a tooltip on hover. Zero values render
// nothing.
//
// The decoration map is the right shape for sparse signals (holidays,
// scheduled appointments, "items due"). For dense per-day rendering
// (heat-map shading, every-day annotation), callers should override
// the Calendar's per-day draw path instead — see Calendar.DayRenderer.
type DayDecoration struct {
	// Badge paints a small number bubble in the top-right corner of
	// the cell. Zero hides the badge. The bubble tint is theme-token
	// driven (Tokens.Primary by default) — only the count lives here.
	Badge int

	// DotColor paints a single dot at the bottom-center of the cell.
	// A zero-alpha colour hides the dot. Use a token from
	// theme.Active().Tokens — the Calendar passes the colour through
	// without further interpretation.
	DotColor color.RGBA

	// Tooltip is the text shown on hover. Empty disables the tooltip.
	Tooltip string
}

// DayDecorationMap is the Calendar's decoration source. Keys must come
// from [DayKey] — see the package doc for why string keys instead of
// time.Time.
type DayDecorationMap map[string]DayDecoration
