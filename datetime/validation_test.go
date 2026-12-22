package datetime

import (
	"testing"
	"time"
)

func TestValidateDate_InvalidOnZero(t *testing.T) {
	if got := ValidateDate(time.Time{}, Constraints{}); got != ErrInvalid {
		t.Errorf("zero value should be ErrInvalid; got %v", got)
	}
}

func TestValidateDate_Min(t *testing.T) {
	c := Constraints{Min: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)}
	if got := ValidateDate(time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC), c); got != ErrMin {
		t.Errorf("before Min should be ErrMin; got %v", got)
	}
	// Boundary inclusive: equal to Min is valid.
	if got := ValidateDate(time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), c); got != ErrNone {
		t.Errorf("equal to Min should be valid; got %v", got)
	}
	if got := ValidateDate(time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC), c); got != ErrNone {
		t.Errorf("after Min should be valid; got %v", got)
	}
}

func TestValidateDate_Max(t *testing.T) {
	c := Constraints{Max: time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)}
	if got := ValidateDate(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), c); got != ErrMax {
		t.Errorf("after Max should be ErrMax; got %v", got)
	}
	if got := ValidateDate(time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC), c); got != ErrNone {
		t.Errorf("equal to Max should be valid; got %v", got)
	}
}

func TestValidateDate_DisablePast(t *testing.T) {
	yesterday := time.Now().AddDate(0, 0, -1)
	c := Constraints{DisablePast: true}
	if got := ValidateDate(yesterday, c); got != ErrPast {
		t.Errorf("yesterday with DisablePast should be ErrPast; got %v", got)
	}
}

func TestValidateDate_DisableFuture(t *testing.T) {
	tomorrow := time.Now().AddDate(0, 0, 1)
	c := Constraints{DisableFuture: true}
	if got := ValidateDate(tomorrow, c); got != ErrFuture {
		t.Errorf("tomorrow with DisableFuture should be ErrFuture; got %v", got)
	}
}

func TestValidateDate_ShouldDisableDay(t *testing.T) {
	target := time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC)
	c := Constraints{
		ShouldDisableDay: func(d time.Time) bool {
			return DateEqual(d, target)
		},
	}
	if got := ValidateDate(target, c); got != ErrDisabled {
		t.Errorf("ShouldDisableDay match should be ErrDisabled; got %v", got)
	}
	if got := ValidateDate(time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC), c); got != ErrNone {
		t.Errorf("ShouldDisableDay non-match should be valid; got %v", got)
	}
}

func TestValidateDate_ShouldDisableMonth(t *testing.T) {
	c := Constraints{
		ShouldDisableMonth: func(m time.Month, y int) bool {
			return m == time.December && y == 2026
		},
	}
	if got := ValidateDate(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), c); got != ErrDisabled {
		t.Errorf("disabled month should be ErrDisabled; got %v", got)
	}
}

func TestValidateDate_ShouldDisableYear(t *testing.T) {
	c := Constraints{
		ShouldDisableYear: func(y int) bool { return y == 2027 },
	}
	if got := ValidateDate(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), c); got != ErrDisabled {
		t.Errorf("disabled year should be ErrDisabled; got %v", got)
	}
}

func TestValidateTime_BasicBounds(t *testing.T) {
	min := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	max := time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC)
	c := Constraints{Min: min, Max: max}

	earlier := time.Date(2026, 6, 15, 8, 30, 0, 0, time.UTC) // different date, but H/M/S only matters
	if got := ValidateTime(earlier, c); got != ErrMin {
		t.Errorf("8:30 should be ErrMin; got %v", got)
	}
	mid := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	if got := ValidateTime(mid, c); got != ErrNone {
		t.Errorf("12:00 should be valid; got %v", got)
	}
	later := time.Date(2026, 6, 15, 18, 0, 0, 0, time.UTC)
	if got := ValidateTime(later, c); got != ErrMax {
		t.Errorf("18:00 should be ErrMax; got %v", got)
	}
}

func TestValidateTime_DateIgnored(t *testing.T) {
	// Min on 2026-01-01 09:00 should still reject 1999-12-31 08:00 — only
	// the clock matters.
	c := Constraints{Min: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	old := time.Date(1999, 12, 31, 8, 0, 0, 0, time.UTC)
	if got := ValidateTime(old, c); got != ErrMin {
		t.Errorf("date should be ignored in time-only validation; got %v", got)
	}
}

func TestValidateTime_ShouldDisableTime(t *testing.T) {
	c := Constraints{
		ShouldDisableTime: func(t time.Time) bool {
			h, _, _ := t.Clock()
			return h == 12
		},
	}
	if got := ValidateTime(time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC), c); got != ErrDisabled {
		t.Errorf("disabled hour should be ErrDisabled; got %v", got)
	}
}

func TestValidateDateTime_FullSemantics(t *testing.T) {
	min := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	max := time.Date(2026, 5, 31, 17, 0, 0, 0, time.UTC)
	c := Constraints{Min: min, Max: max}

	// At-min boundary OK.
	if got := ValidateDateTime(min, c); got != ErrNone {
		t.Errorf("at Min boundary should be valid; got %v", got)
	}
	// One second before min: ErrMin.
	beforeMin := min.Add(-1 * time.Second)
	if got := ValidateDateTime(beforeMin, c); got != ErrMin {
		t.Errorf("one second before Min should be ErrMin; got %v", got)
	}
	// After max: ErrMax.
	afterMax := max.Add(1 * time.Second)
	if got := ValidateDateTime(afterMax, c); got != ErrMax {
		t.Errorf("after Max should be ErrMax; got %v", got)
	}
}

func TestValidateDuration(t *testing.T) {
	c := DurationConstraints{Min: 1 * time.Hour, Max: 8 * time.Hour}
	if got := ValidateDuration(30*time.Minute, c); got != ErrMin {
		t.Errorf("30min should be ErrMin; got %v", got)
	}
	if got := ValidateDuration(4*time.Hour, c); got != ErrNone {
		t.Errorf("4h should be valid; got %v", got)
	}
	if got := ValidateDuration(12*time.Hour, c); got != ErrMax {
		t.Errorf("12h should be ErrMax; got %v", got)
	}
}

func TestValidateDuration_Disabled(t *testing.T) {
	c := DurationConstraints{
		ShouldDisable: func(d time.Duration) bool { return d == 5*time.Minute },
	}
	if got := ValidateDuration(5*time.Minute, c); got != ErrDisabled {
		t.Errorf("disabled duration should be ErrDisabled; got %v", got)
	}
}

func TestTemporalError_String(t *testing.T) {
	cases := map[TemporalError]string{
		ErrNone:       "none",
		ErrInvalid:    "invalid",
		ErrMin:        "min",
		ErrMax:        "max",
		ErrDisabled:   "disabled",
		ErrPast:       "past",
		ErrFuture:     "future",
		ErrNoSuchDate: "no-such-date",
	}
	for e, want := range cases {
		if got := e.String(); got != want {
			t.Errorf("TemporalError(%d).String() = %q; want %q", e, got, want)
		}
	}
}
