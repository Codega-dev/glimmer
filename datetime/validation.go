package datetime

import (
	"github.com/ricochet2200/glimmer/clock"
	"time"
)

// TemporalError is the typed validation outcome for every datetime
// widget. Returned by [ValidateDate], [ValidateTime], [ValidateDateTime],
// and [ValidateDuration]; published via the per-widget OnError
// Publisher when a typed value first becomes invalid.
//
// A single enum spans date / time / datetime / duration paths so a
// form that mixes field kinds reports through one type. The
// date-vs-time split that an earlier draft used (ErrMinTime / ErrMaxTime)
// is collapsed: Min / Max mean whatever the widget said they meant
// (date-only, time-only, or full), and the widget already documents
// which.
type TemporalError int

const (
	// ErrNone is the success state — the value satisfies every
	// constraint.
	ErrNone TemporalError = iota

	// ErrInvalid is returned when the input couldn't be parsed at all
	// (e.g. a half-typed DateField value before all segments are
	// filled). Distinct from ErrDisabled (parsed but rejected).
	ErrInvalid

	// ErrMin is returned when the value is strictly before
	// Constraints.Min (under the widget's normaliser — DateOnly for
	// date widgets, TimeOnly for time widgets, identity for
	// datetime widgets).
	ErrMin

	// ErrMax is returned when the value is strictly after
	// Constraints.Max (under the widget's normaliser).
	ErrMax

	// ErrDisabled is returned when a ShouldDisable* predicate rejected
	// the value.
	ErrDisabled

	// ErrPast is returned when DisablePast is set and the value is
	// strictly before "now" under the widget's normaliser.
	ErrPast

	// ErrFuture is returned when DisableFuture is set and the value is
	// strictly after "now" under the widget's normaliser.
	ErrFuture

	// ErrNoSuchDate is returned when a segmented field's typed day does
	// not exist in its month and year (e.g. 31 February). It is a real
	// validation error, not an incomplete value.
	ErrNoSuchDate
)

// String returns a stable identifier for the error, suitable for use as
// a key in error-message tables or for log scraping. Not user-facing.
func (e TemporalError) String() string {
	switch e {
	case ErrNone:
		return "none"
	case ErrInvalid:
		return "invalid"
	case ErrMin:
		return "min"
	case ErrMax:
		return "max"
	case ErrDisabled:
		return "disabled"
	case ErrPast:
		return "past"
	case ErrFuture:
		return "future"
	case ErrNoSuchDate:
		return "no-such-date"
	}
	return "unknown"
}

// Constraints carries every temporal validation knob a date / time /
// datetime widget honors. Each widget documents which fields it reads:
//
//   - Date widgets (DateField, Calendar, DatePicker*) honor Min, Max,
//     DisablePast, DisableFuture, ShouldDisableDay, ShouldDisableMonth,
//     ShouldDisableYear.
//   - Time widgets (TimeField, *Clock, TimePicker*) honor Min, Max,
//     DisablePast, DisableFuture, ShouldDisableTime.
//   - DateTime widgets honor every field.
//
// Min / Max are interpreted under the widget's normaliser — a date
// widget compares Min via [DateOnly], a time widget via [TimeOnly], a
// datetime widget under full identity.
type Constraints struct {
	Min, Max time.Time

	DisablePast   bool
	DisableFuture bool

	// ShouldDisableDay rejects an individual day. Called with the day
	// at midnight in its own Location.
	ShouldDisableDay func(time.Time) bool
	// ShouldDisableMonth rejects an entire month (month-grid view).
	// Called with the month number and full year.
	ShouldDisableMonth func(month time.Month, year int) bool
	// ShouldDisableYear rejects an entire year (year-grid view).
	ShouldDisableYear func(year int) bool
	// ShouldDisableTime rejects an individual time-of-day. Called with
	// the time-only sentinel form ([TimeOnly]).
	ShouldDisableTime func(time.Time) bool
}

// DurationConstraints carries the validation knobs for DurationField /
// DurationPicker.
type DurationConstraints struct {
	Min, Max      time.Duration
	ShouldDisable func(time.Duration) bool
}

// ValidateDate runs c against t under date-only semantics: Min / Max
// are compared via [DateLess] after normalisation, DisablePast /
// DisableFuture compare against clock.Now reduced to its date,
// ShouldDisableDay is given the day-only form of t. A zero t returns
// ErrInvalid; otherwise it walks the rules in declaration order and
// returns the first failure.
func ValidateDate(t time.Time, c Constraints) TemporalError {
	if t.IsZero() {
		return ErrInvalid
	}
	d := DateOnly(t)
	if !c.Min.IsZero() && DateLess(d, DateOnly(c.Min)) {
		return ErrMin
	}
	if !c.Max.IsZero() && DateLess(DateOnly(c.Max), d) {
		return ErrMax
	}
	if c.DisablePast {
		today := DateOnly(clock.Now().In(t.Location()))
		if DateLess(d, today) {
			return ErrPast
		}
	}
	if c.DisableFuture {
		today := DateOnly(clock.Now().In(t.Location()))
		if DateLess(today, d) {
			return ErrFuture
		}
	}
	if c.ShouldDisableYear != nil && c.ShouldDisableYear(d.Year()) {
		return ErrDisabled
	}
	if c.ShouldDisableMonth != nil && c.ShouldDisableMonth(d.Month(), d.Year()) {
		return ErrDisabled
	}
	if c.ShouldDisableDay != nil && c.ShouldDisableDay(d) {
		return ErrDisabled
	}
	return ErrNone
}

// ValidateTime runs c against t under time-only semantics: Min / Max
// are compared via [TimeLess] after normalisation to the year-2
// sentinel, ShouldDisableTime is given the sentinel form.
// DisablePast / DisableFuture are ignored — they're a date concept and
// have no meaning for a time-of-day. A zero t returns ErrInvalid.
func ValidateTime(t time.Time, c Constraints) TemporalError {
	if t.IsZero() {
		return ErrInvalid
	}
	v := TimeOnly(t)
	if !c.Min.IsZero() && TimeLess(v, TimeOnly(c.Min)) {
		return ErrMin
	}
	if !c.Max.IsZero() && TimeLess(TimeOnly(c.Max), v) {
		return ErrMax
	}
	if c.ShouldDisableTime != nil && c.ShouldDisableTime(v) {
		return ErrDisabled
	}
	return ErrNone
}

// ValidateDateTime runs c against t under full-meaning semantics: Min
// / Max are compared with t.Before / t.After directly, DisablePast /
// DisableFuture compare against clock.Now (no normalisation), and every
// ShouldDisable* callback applies in turn. A zero t returns
// ErrInvalid.
func ValidateDateTime(t time.Time, c Constraints) TemporalError {
	if t.IsZero() {
		return ErrInvalid
	}
	if !c.Min.IsZero() && t.Before(c.Min) {
		return ErrMin
	}
	if !c.Max.IsZero() && t.After(c.Max) {
		return ErrMax
	}
	now := clock.Now()
	if c.DisablePast && t.Before(now) {
		return ErrPast
	}
	if c.DisableFuture && t.After(now) {
		return ErrFuture
	}
	if c.ShouldDisableYear != nil && c.ShouldDisableYear(t.Year()) {
		return ErrDisabled
	}
	if c.ShouldDisableMonth != nil && c.ShouldDisableMonth(t.Month(), t.Year()) {
		return ErrDisabled
	}
	if c.ShouldDisableDay != nil && c.ShouldDisableDay(DateOnly(t)) {
		return ErrDisabled
	}
	if c.ShouldDisableTime != nil && c.ShouldDisableTime(TimeOnly(t)) {
		return ErrDisabled
	}
	return ErrNone
}

// ValidateDuration runs c against d. Negative durations are allowed at
// this layer; widgets that don't want them clamp via Min = 0.
func ValidateDuration(d time.Duration, c DurationConstraints) TemporalError {
	if c.Min != 0 && d < c.Min {
		return ErrMin
	}
	if c.Max != 0 && d > c.Max {
		return ErrMax
	}
	if c.ShouldDisable != nil && c.ShouldDisable(d) {
		return ErrDisabled
	}
	return ErrNone
}
