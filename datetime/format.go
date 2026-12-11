package datetime

import (
	"time"
)

// Layout presets are plain Go reference-time strings — `time.Format` /
// `time.Parse` already do the work, and every Go reader recognises the
// 2006-01-02 reference at a glance. Callers may pass their own layout.
const (
	LayoutShortDate = "1/2/2006"
	LayoutLongDate  = "Monday, January 2, 2006"
	LayoutISODate   = "2006-01-02"
	LayoutTime12    = "3:04 PM"
	LayoutTime24    = "15:04"
	LayoutTime24Sec = "15:04:05"
	// LayoutDateTime is the default DateTimeField layout: DateField's short
	// date and TimeField's 12-hour time joined, so the three fields read
	// alike.
	LayoutDateTime = LayoutShortDate + " " + LayoutTime12
)

// Parse runs `time.Parse(layout, s)` and translates a non-nil
// *time.ParseError into [ErrInvalid] so callers don't have to type-
// assert into stdlib internals. Successful parses return ErrNone.
//
// For layouts containing localised month / weekday names from a
// non-English locale, callers must reverse-localise before calling
// Parse — `time.Parse` only recognises English month and weekday
// strings. The DateField segmented editor sidesteps the issue by
// composing values from numeric segments and a separate month
// segment that owns the locale lookup.
func Parse(layout, s string) (time.Time, TemporalError) {
	t, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, ErrInvalid
	}
	return t, ErrNone
}

// ParseInLocation is like [Parse] but uses [time.ParseInLocation] so
// "no-zone" layouts (e.g. LayoutShortDate, LayoutDateTime) come back
// in loc instead of UTC. Use when the receiving widget wants the
// parsed value in the caller's zone.
func ParseInLocation(layout, s string, loc *time.Location) (time.Time, TemporalError) {
	t, err := time.ParseInLocation(layout, s, loc)
	if err != nil {
		return time.Time{}, ErrInvalid
	}
	return t, ErrNone
}
