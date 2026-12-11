package datetime

import "time"

// timeOnlySentinelYear is the year used by [TimeOnly] commits. Year 2 is
// chosen deliberately: year-1 January 1 00:00:00 UTC IS time.Time{}, so
// a midnight commit at year 1 would falsely satisfy IsZero(). Year 2
// sidesteps that trap and stays well clear of any plausible real date.
const timeOnlySentinelYear = 2

// DateOnly returns t with the clock portion (H/M/S/ns) zeroed, in t's
// own Location. The calendar date the caller sees in t is preserved
// exactly; no zone conversion happens.
//
// Use as the normalised form for Y/M/D comparisons and as the on-commit
// emit for DatePicker-shaped widgets. When t.IsZero(), the zero value
// is returned unchanged so "unset" stays "unset".
func DateOnly(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// TimeOnly returns the time-of-day sentinel: year 2, January 1, UTC,
// with t's H/M/S/ns copied over. The year-2 sentinel guarantees
// IsZero() returns false even when t is at 00:00:00 — see
// [timeOnlySentinelYear].
//
// Use as the normalised form for H/M/S comparisons and as the on-commit
// emit for TimePicker-shaped widgets. When t.IsZero(), the zero value
// is returned unchanged.
func TimeOnly(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	h, m, s := t.Clock()
	return time.Date(timeOnlySentinelYear, 1, 1, h, m, s, t.Nanosecond(), time.UTC)
}

// DateEqual reports whether a and b refer to the same calendar date —
// same year, month, and day — as each value's own Location sees it.
// Clock parts are ignored. Two zero values compare equal; a zero on
// either side with the other non-zero is unequal.
func DateEqual(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// DateLess reports whether a's calendar date is strictly before b's.
// Clock parts are ignored. A zero a with non-zero b is treated as less;
// a non-zero a with zero b is not less; two zeros are equal (not less).
func DateLess(a, b time.Time) bool {
	if a.IsZero() {
		return !b.IsZero()
	}
	if b.IsZero() {
		return false
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	if ay != by {
		return ay < by
	}
	if am != bm {
		return am < bm
	}
	return ad < bd
}

// TimeLess reports whether a's time-of-day (H/M/S/ns) is strictly
// before b's. Date parts are ignored. Zero handling matches [DateLess].
func TimeLess(a, b time.Time) bool {
	if a.IsZero() {
		return !b.IsZero()
	}
	if b.IsZero() {
		return false
	}
	ah, am, as := a.Clock()
	bh, bm, bs := b.Clock()
	if ah != bh {
		return ah < bh
	}
	if am != bm {
		return am < bm
	}
	if as != bs {
		return as < bs
	}
	return a.Nanosecond() < b.Nanosecond()
}

// IsSet reports whether t represents a real selection. Returns false
// for time.Time{}. Use this instead of t.IsZero() across the datetime
// API — the year-2 sentinel chosen by [TimeOnly] is the only edge that
// matters for time-only widgets, and IsZero() handles it correctly
// today, but [IsSet] documents intent and survives future sentinel
// changes.
func IsSet(t time.Time) bool { return !t.IsZero() }

// DateParts returns (year, month, day) from t.Location() — the
// calendar fields the user picked. Consumers downstream of OnChange
// should prefer this over t.Year()/t.Month()/t.Day() directly so a
// value created in one zone and inspected in another doesn't drift.
// For a zero t, returns (0, time.January, 0).
func DateParts(t time.Time) (year int, month time.Month, day int) {
	if t.IsZero() {
		return 0, time.January, 0
	}
	return t.Date()
}

// TimeParts returns (hour, minute, second) from t.Clock(). For a zero
// t, returns (0, 0, 0).
func TimeParts(t time.Time) (hour, minute, second int) {
	if t.IsZero() {
		return 0, 0, 0
	}
	return t.Clock()
}

// DayKey is the canonical key builder for [DayDecorationMap]. Returns
// t.Format("2006-01-02") evaluated in t.Location(). Two times with the
// same calendar date but different Locations may still collide
// (intentionally — the map's "this day" key is per-calendar-day, not
// per-instant), but two times that don't share a Y/M/D in their own
// zones will always differ.
//
// The map's value type is intentionally string (not time.Time) because
// time.Time's unexported fields (monotonic clock, *Location pointer)
// break Go's `==` even for values that ostensibly mean the same day.
// See the package doc for the trap.
func DayKey(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// Range is the Publisher payload emitted by range pickers
// (DateRangePicker, TimeRangePicker, DateTimeRangePicker). Start and
// End are interpreted by the emitting widget — date-only,
// time-of-day, or full datetime — per the package conventions. Start
// is always ≤ End at commit time; widgets reorder on the fly so the
// user can drag either endpoint.
type Range struct {
	Start, End time.Time
}

// IsEmpty reports whether neither endpoint is set. A half-set range
// (one endpoint set, the other zero) is not empty — it's in-progress.
func (r Range) IsEmpty() bool { return r.Start.IsZero() && r.End.IsZero() }

// IsComplete reports whether both endpoints are set.
func (r Range) IsComplete() bool { return !r.Start.IsZero() && !r.End.IsZero() }

// Contains reports whether t falls within [Start, End] inclusive,
// interpreting both endpoints and t under the widget's normaliser
// (DateOnly for date ranges, TimeOnly for time ranges, etc.). When the
// range is half-set, only the set endpoint is checked.
//
// The check uses [DateLess] for the date-only case; callers that want
// time-of-day-only semantics should pre-strip with [TimeOnly] before
// calling.
func (r Range) Contains(t time.Time) bool {
	if t.IsZero() {
		return false
	}
	if !r.Start.IsZero() && DateLess(t, r.Start) {
		return false
	}
	if !r.End.IsZero() && DateLess(r.End, t) {
		return false
	}
	return true
}

// DurationRange is the Publisher payload for duration range widgets.
type DurationRange struct {
	Start, End time.Duration
}

// IsEmpty reports whether both endpoints are zero.
func (r DurationRange) IsEmpty() bool { return r.Start == 0 && r.End == 0 }
