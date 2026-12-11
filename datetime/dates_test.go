package datetime

import (
	"testing"
	"time"
)

func TestDateOnly_StripsClockKeepsLocation(t *testing.T) {
	loc, _ := time.LoadLocation("UTC")
	in := time.Date(2026, time.May, 28, 13, 45, 22, 999, loc)
	got := DateOnly(in)
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 {
		t.Errorf("DateOnly should zero clock parts; got %v", got)
	}
	if got.Year() != 2026 || got.Month() != time.May || got.Day() != 28 {
		t.Errorf("DateOnly should preserve Y/M/D; got %v", got)
	}
	if got.Location() != loc {
		t.Errorf("DateOnly should preserve Location; got %v", got.Location())
	}
}

func TestDateOnly_ZeroStaysZero(t *testing.T) {
	if !DateOnly(time.Time{}).IsZero() {
		t.Error("DateOnly(zero) should be zero")
	}
}

func TestTimeOnly_YearTwoSentinel(t *testing.T) {
	in := time.Date(2026, time.May, 28, 14, 30, 15, 0, time.UTC)
	got := TimeOnly(in)
	if got.Year() != 2 {
		t.Errorf("TimeOnly should use year-2 sentinel; got year %d", got.Year())
	}
	if got.IsZero() {
		t.Error("TimeOnly(non-zero) must not be IsZero()")
	}
	if got.Hour() != 14 || got.Minute() != 30 || got.Second() != 15 {
		t.Errorf("TimeOnly should preserve H/M/S; got %v", got)
	}
}

func TestTimeOnly_MidnightStaysSet(t *testing.T) {
	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	got := TimeOnly(in)
	if got.IsZero() {
		t.Error("TimeOnly at midnight must not be IsZero() — year-2 sentinel needed")
	}
	if !IsSet(got) {
		t.Error("IsSet should return true for time-only midnight commit")
	}
}

func TestTimeOnly_ZeroStaysZero(t *testing.T) {
	if !TimeOnly(time.Time{}).IsZero() {
		t.Error("TimeOnly(zero) should be zero")
	}
}

func TestIsSet(t *testing.T) {
	if IsSet(time.Time{}) {
		t.Error("IsSet(zero) should be false")
	}
	if !IsSet(time.Now()) {
		t.Error("IsSet(now) should be true")
	}
	if !IsSet(TimeOnly(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))) {
		t.Error("IsSet(time-only midnight) should be true")
	}
}

func TestDateEqual_AcrossZones(t *testing.T) {
	// 2026-05-28 18:00 UTC = 2026-05-28 14:00 EDT
	utc := time.Date(2026, time.May, 28, 18, 0, 0, 0, time.UTC)
	edt := time.FixedZone("EDT", -4*3600)
	local := time.Date(2026, time.May, 28, 14, 0, 0, 0, edt)
	if !DateEqual(utc, local) {
		t.Errorf("DateEqual should treat same Y/M/D as equal across zones; %v vs %v", utc, local)
	}
}

func TestDateEqual_DifferentDate(t *testing.T) {
	a := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	b := time.Date(2026, time.May, 29, 0, 0, 0, 0, time.UTC)
	if DateEqual(a, b) {
		t.Error("DateEqual should distinguish consecutive days")
	}
}

func TestDateEqual_ZeroHandling(t *testing.T) {
	z := time.Time{}
	if !DateEqual(z, z) {
		t.Error("DateEqual(zero, zero) should be true")
	}
	if DateEqual(z, time.Now()) {
		t.Error("DateEqual(zero, now) should be false")
	}
}

func TestDateLess(t *testing.T) {
	a := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	b := time.Date(2026, time.May, 29, 0, 0, 0, 0, time.UTC)
	if !DateLess(a, b) {
		t.Error("DateLess should report a < b")
	}
	if DateLess(b, a) {
		t.Error("DateLess should not report b < a")
	}
	if DateLess(a, a) {
		t.Error("DateLess should be strict")
	}
}

func TestDateLess_AcrossMonth(t *testing.T) {
	a := time.Date(2026, time.May, 31, 23, 59, 59, 0, time.UTC)
	b := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	if !DateLess(a, b) {
		t.Error("DateLess should handle month boundary")
	}
}

func TestTimeLess(t *testing.T) {
	a := TimeOnly(time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC))
	b := TimeOnly(time.Date(0, 1, 1, 17, 0, 0, 0, time.UTC))
	if !TimeLess(a, b) {
		t.Error("TimeLess: 9:00 < 17:00")
	}
	if TimeLess(b, a) {
		t.Error("TimeLess: 17:00 not < 9:00")
	}
}

func TestDateParts_ZeroSafe(t *testing.T) {
	y, m, d := DateParts(time.Time{})
	if y != 0 || m != time.January || d != 0 {
		t.Errorf("DateParts(zero) should be (0, January, 0); got (%d, %v, %d)", y, m, d)
	}
}

func TestDayKey_ISOFormat(t *testing.T) {
	in := time.Date(2026, time.May, 28, 13, 0, 0, 0, time.UTC)
	if got := DayKey(in); got != "2026-05-28" {
		t.Errorf("DayKey should emit ISO date; got %q", got)
	}
}

func TestDayKey_ZeroEmpty(t *testing.T) {
	if got := DayKey(time.Time{}); got != "" {
		t.Errorf("DayKey(zero) should be empty; got %q", got)
	}
}

func TestDayKey_MapRoundTrip(t *testing.T) {
	// Two times same day, different clocks, same Location.
	a := time.Date(2026, time.May, 28, 9, 0, 0, 0, time.UTC)
	b := time.Date(2026, time.May, 28, 17, 30, 0, 0, time.UTC)
	m := DayDecorationMap{}
	m[DayKey(a)] = DayDecoration{Badge: 3}
	if got := m[DayKey(b)]; got.Badge != 3 {
		t.Errorf("DayKey should hash same calendar date identically; got %+v", got)
	}
}

func TestRange_Helpers(t *testing.T) {
	z := Range{}
	if !z.IsEmpty() {
		t.Error("zero Range should be empty")
	}
	if z.IsComplete() {
		t.Error("zero Range should not be complete")
	}
	half := Range{Start: time.Now()}
	if half.IsEmpty() {
		t.Error("half-set Range is not empty")
	}
	if half.IsComplete() {
		t.Error("half-set Range is not complete")
	}
	full := Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	if !full.IsComplete() {
		t.Error("two-endpoint Range should be complete")
	}
}

func TestRange_Contains(t *testing.T) {
	r := Range{
		Start: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC),
	}
	if !r.Contains(time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC)) {
		t.Error("Range should contain midpoint date")
	}
	if !r.Contains(r.Start) {
		t.Error("Range should contain Start (inclusive)")
	}
	if !r.Contains(r.End) {
		t.Error("Range should contain End (inclusive)")
	}
	if r.Contains(time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)) {
		t.Error("Range should not contain a date before Start")
	}
	if r.Contains(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("Range should not contain a date after End")
	}
	if r.Contains(time.Time{}) {
		t.Error("Range should never contain zero")
	}
}

func TestDurationRange(t *testing.T) {
	z := DurationRange{}
	if !z.IsEmpty() {
		t.Error("zero DurationRange should be empty")
	}
	r := DurationRange{Start: 1 * time.Hour, End: 8 * time.Hour}
	if r.IsEmpty() {
		t.Error("populated DurationRange should not be empty")
	}
}
