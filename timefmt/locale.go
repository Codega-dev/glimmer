package timefmt

import (
	"strings"
	"time"
)

// Locale carries the names and conventions a calendar / clock face / field
// renders. The struct is exported so consumer apps can register
// locales beyond English — call [SetActiveLocale] to swap the active
// one. Glimmer ships only [LocaleEnglishUS] to keep the TinyGo bundle
// small; downstream consumers populate the others.
//
// Name conventions follow the MUI / Material 3 calendar header pattern:
//
//   - MonthNames / MonthNamesShort drive the calendar header label
//     ("January 2026" vs "Jan 2026").
//   - WeekdayNames / Short / Narrow drive the day-of-week header row in
//     the calendar; Narrow is the single-letter form ("S M T W T F S").
//   - AMText / PMText drive the meridiem segment in 12-hour TimeField
//     and the AM/PM toggle on TimePickerMobile.
//   - Clock24 picks the 24-hour clock ("15:04") over the 12-hour one
//     ("3:04 PM") in the adaptive renderers ([Auto]).
//   - DateTimeHeaderLayout is the Go reference layout of a date-time
//     picker's headline; name tokens (`Mon`, `Jan`) are localised by
//     [Render]. Empty means the US-English default.
//
// All slices are fixed-length arrays so we never index out of range
// after a config swap.
//
// **invariant:** every Locale used at runtime has populated MonthNames
// [0..11], WeekdayNames [0..6] (Sunday=0), and non-empty AM/PM text.
// Consumers that build a custom Locale must fill all 7×3 weekday
// arrays and both 12-entry month arrays — the calendar header walks
// them unconditionally.
type Locale struct {
	// FirstDayOfWeek picks the leftmost column of the calendar day-grid.
	// Sunday-first is the US default; ISO-8601 locales use Monday.
	FirstDayOfWeek time.Weekday

	MonthNames      [12]string
	MonthNamesShort [12]string

	// Weekday arrays are indexed by time.Weekday (Sunday = 0).
	WeekdayNames       [7]string
	WeekdayNamesShort  [7]string
	WeekdayNamesNarrow [7]string

	AMText, PMText string

	// Clock24 renders times on the 24-hour clock ("15:04") instead of
	// the 12-hour clock with meridiem ("3:04 PM"). False is the
	// US-English default.
	Clock24 bool

	// DateTimeHeaderLayout is the Go reference layout for a date-time
	// picker's headline in the header band; name tokens (Mon, Jan) are
	// localised by Render via active Locale. Empty means the US-English
	// default.
	DateTimeHeaderLayout string
}

// LocaleEnglishUS is the US-English default. FirstDayOfWeek is
// Sunday per US convention; ISO callers swap to a Monday-first
// locale.
var LocaleEnglishUS = Locale{
	FirstDayOfWeek: time.Sunday,
	MonthNames: [12]string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	},
	MonthNamesShort: [12]string{
		"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	},
	WeekdayNames: [7]string{
		"Sunday", "Monday", "Tuesday", "Wednesday",
		"Thursday", "Friday", "Saturday",
	},
	WeekdayNamesShort: [7]string{
		"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat",
	},
	WeekdayNamesNarrow: [7]string{
		"S", "M", "T", "W", "T", "F", "S",
	},
	AMText:               "AM",
	PMText:               "PM",
	DateTimeHeaderLayout: "Mon, Jan 2, 3:04 PM",
}

var activeLocale = LocaleEnglishUS

// ActiveLocale returns the locale that calendar headers, fields, and
// clocks render against. Defaults to [LocaleEnglishUS].
func ActiveLocale() Locale { return activeLocale }

// DateTimeHeaderLayout returns the date-time picker header layout for
// the active locale, or a fallback from [LocaleEnglishUS] if unset.
// This provides a per-locale override mechanism that consumers can
// set through their custom Locale definition; the fallback ensures
// backwards compatibility with pre-field custom Locales.
func DateTimeHeaderLayout() string {
	layout := ActiveLocale().DateTimeHeaderLayout
	if layout == "" {
		return LocaleEnglishUS.DateTimeHeaderLayout
	}
	return layout
}

// SetActiveLocale swaps the active locale. Existing widgets pick up
// the change on their next paint frame — there is no separate
// invalidation step. Callers that need to react to the swap (e.g.
// re-measure a calendar) should register a theme-change hook.
func SetActiveLocale(l Locale) { activeLocale = l }

// Render formats t under layout in t's own Location, then post-
// processes month and weekday names through the active Locale. Empty
// when t is zero.
//
// The renderer assumes the layout uses Go reference-time tokens
// (`January`, `Jan`, `Monday`, `Mon`) for human-readable name fields;
// numeric / 12-or-24-hour fields pass through unchanged. Layouts
// without any name tokens skip the post-processing entirely.
func Render(t time.Time, layout string) string {
	if t.IsZero() {
		return ""
	}
	s := t.Format(layout)
	if needsLocale(layout) {
		loc := ActiveLocale()
		s = LocalizeMonth(s, loc)
		s = LocalizeWeekday(s, loc)
	}
	return s
}

// LocalizeMonth swaps any English month names (long and short) inside
// s for the matching entries from loc. Used to post-process
// `time.Format` output for layouts that include `January` / `Jan`.
// Walks both the short and long arrays; long first so "January" wins
// over "Jan".
func LocalizeMonth(s string, loc Locale) string {
	for i, name := range englishMonthLong {
		if loc.MonthNames[i] != "" && loc.MonthNames[i] != name {
			s = strings.ReplaceAll(s, name, loc.MonthNames[i])
		}
	}
	for i, name := range englishMonthShort {
		if loc.MonthNamesShort[i] != "" && loc.MonthNamesShort[i] != name {
			s = strings.ReplaceAll(s, name, loc.MonthNamesShort[i])
		}
	}
	return s
}

// LocalizeWeekday swaps any English weekday names (long and short)
// inside s for the matching entries from loc. Long-first ordering so
// "Monday" wins over "Mon".
func LocalizeWeekday(s string, loc Locale) string {
	for i, name := range englishWeekdayLong {
		if loc.WeekdayNames[i] != "" && loc.WeekdayNames[i] != name {
			s = strings.ReplaceAll(s, name, loc.WeekdayNames[i])
		}
	}
	for i, name := range englishWeekdayShort {
		if loc.WeekdayNamesShort[i] != "" && loc.WeekdayNamesShort[i] != name {
			s = strings.ReplaceAll(s, name, loc.WeekdayNamesShort[i])
		}
	}
	return s
}

// needsLocale returns true when layout contains a month or weekday
// name token that the localiser would substitute. Skipping the locale
// pass for purely-numeric layouts saves a handful of string scans per
// paint frame.
func needsLocale(layout string) bool {
	for _, tok := range []string{"January", "Jan", "Monday", "Mon"} {
		if strings.Contains(layout, tok) {
			return true
		}
	}
	return false
}

// English month / weekday names baked into time.Format. Used as the
// LHS of the localiser substitution tables.
var englishMonthLong = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var englishMonthShort = [12]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

var englishWeekdayLong = [7]string{
	"Sunday", "Monday", "Tuesday", "Wednesday",
	"Thursday", "Friday", "Saturday",
}

var englishWeekdayShort = [7]string{
	"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat",
}
