package shots

import (
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/timefmt"
)

const (
	// PinnedTimeText documents the fixed instant the shot tool uses.
	PinnedTimeText = "2026-02-15 12:00 UTC"
	// ThemeName is recorded in every manifest input hash.
	ThemeName = "light"
	// RenderSettingsVersion identifies the rendering settings (surface size,
	// insets, seeding, animation settling) that affect every screenshot. Bump
	// it deliberately when those settings change, then regenerate and commit
	// the screenshots and manifest together.
	RenderSettingsVersion = "1"
)

// PinnedInstant is the fixed clock instant for screenshot rendering. February
// 2026 starts on Sunday and ends on Saturday (28 days, under the en-US
// Sunday-first locale), so a month view shows a full first and last week with
// no adjacent-month days. Mid-day UTC avoids date-boundary ambiguity.
var PinnedInstant = time.Date(2026, time.February, 15, 12, 0, 0, 0, time.UTC)

// PinEnvironment fixes every global the shot renderer reads: the clock
// (glimmer's clock seam), the local time zone, the active locale and the
// theme. It returns a restore function for callers in tests; the command-line
// tool may simply defer it.
func PinEnvironment() (restore func()) {
	restoreClock := clock.Set(clock.Fixed(PinnedInstant))
	prevLocal := time.Local
	time.Local = time.UTC
	prevLocale := timefmt.ActiveLocale()
	timefmt.SetActiveLocale(timefmt.LocaleEnglishUS)
	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	return func() {
		theme.SetTheme(prevTheme)
		timefmt.SetActiveLocale(prevLocale)
		time.Local = prevLocal
		restoreClock()
	}
}
