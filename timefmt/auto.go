package timefmt

import (
	"fmt"
	"strings"
	"time"
)

// Value is a timestamp Detect recognised: the instant, plus whether it
// is date-only (a calendar day with no time of day and no zone).
// Date-only values never convert zones — formatting reads their stored
// Y/M/D as-is, so they cannot drift across midnight.
type Value struct {
	T time.Time
	// DateOnly is true for a bare "YYYY-MM-DD" (and nothing else):
	// time.Time inputs are never date-only.
	DateOnly bool
}

// momentLayout pairs a layout with whether it carries its own zone.
// Zone-less layouts parse in time.Local: a "YYYY-MM-DDTHH:MM:SS"
// without zone is local wall time, not UTC.
type momentLayout struct {
	layout string
	// zoned is false for the zone-less forms, which read in time.Local.
	zoned bool
}

// momentLayouts are the zoned string forms Detect accepts, most
// specific first. A fractional-seconds field parses even when the
// layout does not name one — time.Parse allows it after the seconds
// field — so the fraction-less rows below also cover ".fff" inputs.
var momentLayouts = []momentLayout{
	{time.RFC3339Nano, true},
	{time.RFC3339, true},
	{"2006-01-02T15:04:05", false},
	{"2006-01-02 15:04:05.999999999Z07:00", true},
	{"2006-01-02 15:04:05.999999999-0700", true},
	{"2006-01-02 15:04:05.999999999-07", true},
	{"2006-01-02 15:04:05Z07:00", true},
	{"2006-01-02 15:04:05-0700", true},
	{"2006-01-02 15:04:05-07", true},
	{"2006-01-02 15:04:05", false},
}

// dateOnlyLayout is the one date-only form Detect accepts.
const dateOnlyLayout = "2006-01-02"

// hasDatePrefix reports whether s starts with a 4-2-2 digit date
// ("2026-11-14"). The gate that keeps look-alikes out: "2026", "12",
// "v2026-11" and sentences containing a date never reach the parser.
func hasDatePrefix(s string) bool {
	if len(s) < 10 {
		return false
	}
	for _, i := range []int{0, 1, 2, 3, 5, 6, 8, 9} {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s[4] == '-' && s[7] == '-'
}

// Detect recognises a timestamp in raw cell data:
//
//   - time.Time and *time.Time (a nil pointer is not a time), never
//     date-only — even a midnight instant is a moment. The zero time
//     detects (so a Tree cell shows "" via Auto rather than Go's
//     "0001-01-01 …" dump), and Auto renders it as "".
//   - strings that are entirely one of: RFC 3339 with or without
//     fractional seconds (this is the form omni's GraphQL DateTime
//     scalar emits, e.g. "2026-11-14T15:04:05.123456Z"); the
//     "YYYY-MM-DD HH:MM:SS[.fff][±zz[:zz]]" text Postgres emits for
//     timestamptz; "YYYY-MM-DDTHH:MM:SS" with no zone, read as local
//     wall time; "YYYY-MM-DD", which is date-only.
//
// Anything else — "2026", "12", "v2026-11", a sentence containing a
// date — is not a time.
func Detect(raw any) (Value, bool) {
	switch v := raw.(type) {
	case nil:
		return Value{}, false
	case time.Time:
		return Value{T: v}, true
	case *time.Time:
		if v == nil {
			return Value{}, false
		}
		return Value{T: *v}, true
	case string:
		return detectString(v)
	case []byte:
		return detectString(string(v))
	}
	return Value{}, false
}

// detectString parses one trimmed string against the accepted forms.
func detectString(s string) (Value, bool) {
	s = strings.TrimSpace(s)
	if !hasDatePrefix(s) {
		return Value{}, false
	}
	for _, ml := range momentLayouts {
		var t time.Time
		var err error
		if ml.zoned {
			t, err = time.Parse(ml.layout, s)
		} else {
			t, err = time.ParseInLocation(ml.layout, s, time.Local)
		}
		if err == nil {
			return Value{T: t}, true
		}
	}
	if t, err := time.Parse(dateOnlyLayout, s); err == nil {
		return Value{T: t, DateOnly: true}, true
	}
	return Value{}, false
}

// Auto renders v for a read-only cell, adapting to how recent the
// value is, in local (now's) time:
//
//   - a moment today: "3:04 PM" ("15:04" with Clock24)
//   - a moment earlier or later this year: "Nov 12, 3:04 PM"
//   - a moment in another year: "Nov 12, 2025"
//   - a date-only value this year: "Nov 12"
//   - a date-only value in another year: "Nov 12, 2025"
//
// Moments convert to now.Location() before the same-day / same-year
// comparisons and before formatting, so a UTC instant that is a
// different local day reads under the local day. Date-only values
// never convert. Month names go through the active locale. The zero
// time renders as "".
//
// It never renders a relative form like "2h ago": that would go stale
// without a repaint timer, and the shell must go idle.
func Auto(v Value, now time.Time) string {
	if v.T.IsZero() {
		return ""
	}
	loc := ActiveLocale()
	if v.DateOnly {
		return autoDate(v.T.Year(), v.T.Month(), v.T.Day(), now.Year(), loc)
	}
	t := v.T.In(now.Location())
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	if y == ny && m == nm && d == nd {
		return clockString(t, loc)
	}
	if y == ny {
		return monthDay(m, d, loc) + ", " + clockString(t, loc)
	}
	return monthDayYear(y, m, d, loc)
}

// FormatDate renders v as a calendar date ("Jan 2, 2006") for an
// explicit CellType "date" cell: moments convert to now.Location()
// first, date-only values render as stored. Month names go through
// the active locale. The zero time renders as "".
func FormatDate(v Value, now time.Time) string {
	if v.T.IsZero() {
		return ""
	}
	if v.DateOnly {
		return monthDayYear(v.T.Year(), v.T.Month(), v.T.Day(), ActiveLocale())
	}
	t := v.T.In(now.Location())
	y, m, d := t.Date()
	return monthDayYear(y, m, d, ActiveLocale())
}

// FormatDateTime renders v as a date plus time ("Jan 2, 2006 3:04 PM",
// "Jan 2, 2006 15:04" with Clock24) for an explicit CellType
// "datetime" cell: moments convert to now.Location() first. A
// date-only value renders as the date alone — there is no time of day
// to show, and midnight would be a lie. The zero time renders as "".
func FormatDateTime(v Value, now time.Time) string {
	if v.T.IsZero() {
		return ""
	}
	loc := ActiveLocale()
	if v.DateOnly {
		return monthDayYear(v.T.Year(), v.T.Month(), v.T.Day(), loc)
	}
	t := v.T.In(now.Location())
	y, m, d := t.Date()
	return monthDayYear(y, m, d, loc) + " " + clockString(t, loc)
}

// autoDate renders a date-only Y/M/D against now's year.
func autoDate(y int, m time.Month, d, nowYear int, loc Locale) string {
	if y == nowYear {
		return monthDay(m, d, loc)
	}
	return monthDayYear(y, m, d, loc)
}

// clockString renders t's time of day: "3:04 PM" on the 12-hour clock
// (meridiem from the locale), "15:04" with Clock24.
func clockString(t time.Time, loc Locale) string {
	if loc.Clock24 {
		return t.Format("15:04")
	}
	h, min, _ := t.Clock()
	mer := loc.AMText
	if mer == "" {
		mer = "AM"
	}
	if h >= 12 {
		mer = loc.PMText
		if mer == "" {
			mer = "PM"
		}
	}
	hh := h % 12
	if hh == 0 {
		hh = 12
	}
	return fmt.Sprintf("%d:%02d %s", hh, min, mer)
}

// monthDay renders "Nov 12" through the locale's short month names.
func monthDay(m time.Month, d int, loc Locale) string {
	return fmt.Sprintf("%s %d", monthNameShort(m, loc), d)
}

// monthDayYear renders "Nov 12, 2025" through the locale's short
// month names.
func monthDayYear(y int, m time.Month, d int, loc Locale) string {
	return fmt.Sprintf("%s %d, %d", monthNameShort(m, loc), d, y)
}

// monthNameShort reads the locale's short month name, falling back to
// English when the locale leaves the slot empty.
func monthNameShort(m time.Month, loc Locale) string {
	if i := int(m) - 1; i >= 0 && i < 12 && loc.MonthNamesShort[i] != "" {
		return loc.MonthNamesShort[i]
	}
	return englishMonthShort[int(m)-1]
}
