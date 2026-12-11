package timefmt

import (
	"testing"
	"time"
)

var est = time.FixedZone("EST", -5*3600)

// fixLocal pins time.Local for zone-less parse tests.
func fixLocal(t *testing.T, loc *time.Location) {
	t.Helper()
	saved := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = saved })
}

func TestAuto_TableEnUS(t *testing.T) {
	now := time.Date(2026, time.November, 14, 15, 4, 5, 0, est)
	tests := []struct {
		name string
		v    Value
		want string
	}{
		{"moment today", Value{T: time.Date(2026, time.November, 14, 10, 30, 0, 0, est)}, "10:30 AM"},
		{"moment today pm", Value{T: time.Date(2026, time.November, 14, 15, 4, 0, 0, est)}, "3:04 PM"},
		{"moment this year", Value{T: time.Date(2026, time.November, 12, 15, 4, 0, 0, est)}, "Nov 12, 3:04 PM"},
		{"moment later this year", Value{T: time.Date(2026, time.December, 25, 9, 5, 0, 0, est)}, "Dec 25, 9:05 AM"},
		{"moment other year", Value{T: time.Date(2025, time.November, 12, 15, 4, 0, 0, est)}, "Nov 12, 2025"},
		{"date-only this year", Value{T: time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC), DateOnly: true}, "Nov 12"},
		{"date-only other year", Value{T: time.Date(2025, time.November, 12, 0, 0, 0, 0, time.UTC), DateOnly: true}, "Nov 12, 2025"},
	}
	for _, tc := range tests {
		if got := Auto(tc.v, now); got != tc.want {
			t.Errorf("%s: Auto = %q; want %q", tc.name, got, tc.want)
		}
	}
}

func TestAuto_Clock24(t *testing.T) {
	saved := ActiveLocale()
	defer SetActiveLocale(saved)
	loc := LocaleEnglishUS
	loc.Clock24 = true
	SetActiveLocale(loc)

	now := time.Date(2026, time.November, 14, 15, 4, 5, 0, est)
	tests := []struct {
		name string
		v    Value
		want string
	}{
		{"moment today", Value{T: time.Date(2026, time.November, 14, 10, 30, 0, 0, est)}, "10:30"},
		{"moment today pm", Value{T: time.Date(2026, time.November, 14, 15, 4, 0, 0, est)}, "15:04"},
		{"moment this year", Value{T: time.Date(2026, time.November, 12, 15, 4, 0, 0, est)}, "Nov 12, 15:04"},
		{"moment other year", Value{T: time.Date(2025, time.November, 12, 15, 4, 0, 0, est)}, "Nov 12, 2025"},
		{"date-only this year", Value{T: time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC), DateOnly: true}, "Nov 12"},
		{"date-only other year", Value{T: time.Date(2025, time.November, 12, 0, 0, 0, 0, time.UTC), DateOnly: true}, "Nov 12, 2025"},
	}
	for _, tc := range tests {
		if got := Auto(tc.v, now); got != tc.want {
			t.Errorf("%s: Auto Clock24 = %q; want %q", tc.name, got, tc.want)
		}
	}
}

func TestAuto_UTCMomentDifferentLocalDay(t *testing.T) {
	// 02:00Z Nov 14 is 21:00 Nov 13 in EST — the local day wins.
	now := time.Date(2026, time.November, 13, 22, 0, 0, 0, est)
	v := Value{T: time.Date(2026, time.November, 14, 2, 0, 0, 0, time.UTC)}
	if got, want := Auto(v, now), "9:00 PM"; got != want {
		t.Errorf("Auto UTC moment = %q; want %q (local day)", got, want)
	}
	// A morning in EST is the same UTC morning — "today" holds
	// across the zone, and the clock reads in the viewer's zone.
	nowUTC := time.Date(2026, time.November, 14, 8, 0, 0, 0, time.UTC)
	estMorning := Value{T: time.Date(2026, time.November, 14, 3, 0, 0, 0, est)}
	if got, want := Auto(estMorning, nowUTC), "8:00 AM"; got != want {
		t.Errorf("Auto EST morning from UTC now = %q; want %q", got, want)
	}
	// The night before in UTC, the EST morning is already "tomorrow"
	// locally — the other-year branch is not needed, same-year suffices.
	nightBefore := time.Date(2026, time.November, 13, 22, 0, 0, 0, time.UTC)
	if got, want := Auto(estMorning, nightBefore), "Nov 14, 8:00 AM"; got != want {
		t.Errorf("Auto EST morning from night-before UTC now = %q; want %q", got, want)
	}
}

func TestAuto_DateOnlyNeverShifts(t *testing.T) {
	v := Value{T: time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC), DateOnly: true}
	for _, zone := range []*time.Location{
		time.FixedZone("Kiritimati", 14*3600),
		time.FixedZone("EST", -5*3600),
		time.UTC,
	} {
		now := time.Date(2026, time.November, 14, 12, 0, 0, 0, zone)
		if got := Auto(v, now); got != "Nov 14" {
			t.Errorf("Auto date-only in %v = %q; want %q", zone, got, "Nov 14")
		}
	}
	otherYear := Value{T: time.Date(2025, time.November, 14, 0, 0, 0, 0, time.UTC), DateOnly: true}
	now := time.Date(2026, time.January, 1, 0, 30, 0, 0, time.FixedZone("Kiritimati", 14*3600))
	if got := Auto(otherYear, now); got != "Nov 14, 2025" {
		t.Errorf("Auto date-only other year = %q; want %q", got, "Nov 14, 2025")
	}
}

func TestAuto_ZeroEmpty(t *testing.T) {
	now := time.Now()
	if got := Auto(Value{}, now); got != "" {
		t.Errorf("Auto(zero) = %q; want empty", got)
	}
	if got := Auto(Value{DateOnly: true}, now); got != "" {
		t.Errorf("Auto(zero date-only) = %q; want empty", got)
	}
	if got := FormatDate(Value{}, now); got != "" {
		t.Errorf("FormatDate(zero) = %q; want empty", got)
	}
	if got := FormatDateTime(Value{}, now); got != "" {
		t.Errorf("FormatDateTime(zero) = %q; want empty", got)
	}
}

func TestAuto_UsesActiveLocaleMonths(t *testing.T) {
	saved := ActiveLocale()
	defer SetActiveLocale(saved)
	fr := LocaleEnglishUS
	fr.MonthNamesShort = [12]string{
		"janv.", "févr.", "mars", "avr.", "mai", "juin",
		"juil.", "août", "sept.", "oct.", "nov.", "déc.",
	}
	SetActiveLocale(fr)
	now := time.Date(2026, time.November, 14, 15, 4, 5, 0, est)
	v := Value{T: time.Date(2026, time.November, 12, 15, 4, 0, 0, est)}
	if got, want := Auto(v, now), "nov. 12, 3:04 PM"; got != want {
		t.Errorf("Auto with French months = %q; want %q", got, want)
	}
}

func TestDetect_Accepts(t *testing.T) {
	fixLocal(t, time.UTC)
	tt := time.Date(2026, time.November, 14, 15, 4, 5, 0, time.UTC)
	if v, ok := Detect(tt); !ok || v.DateOnly || !v.T.Equal(tt) {
		t.Errorf("Detect(time.Time) = %+v, %v; want moment", v, ok)
	}
	if v, ok := Detect(&tt); !ok || v.DateOnly || !v.T.Equal(tt) {
		t.Errorf("Detect(*time.Time) = %+v, %v; want moment", v, ok)
	}
	midnight := time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
	if v, ok := Detect(midnight); !ok || v.DateOnly {
		t.Errorf("Detect(midnight) = %+v, %v; want moment, never date-only", v, ok)
	}
	if v, ok := Detect(time.Time{}); !ok || Auto(v, time.Now()) != "" {
		t.Errorf("Detect(zero) = %+v, %v; want detected, Auto empty", v, ok)
	}
	tests := []struct {
		name     string
		in       string
		dateOnly bool
	}{
		{"rfc3339", "2026-11-14T15:04:05Z", false},
		{"omni graphql datetime", "2026-11-14T15:04:05.123456Z", false},
		{"rfc3339 nanos", "2026-11-14T15:04:05.123456789Z", false},
		{"rfc3339 offset", "2026-11-14T15:04:05+02:00", false},
		{"postgres timestamptz", "2026-11-14 15:04:05.123456+00", false},
		{"postgres colon offset", "2026-11-14 15:04:05.123456+00:00", false},
		{"postgres no fraction", "2026-11-14 15:04:05+00:00", false},
		{"postgres no zone", "2026-11-14 15:04:05", false},
		{"zone-less iso", "2026-11-14T15:04:05", false},
		{"date-only", "2026-11-14", true},
		{"padded", "  2026-11-14  ", true},
	}
	for _, tc := range tests {
		v, ok := Detect(tc.in)
		if !ok {
			t.Errorf("%s: Detect(%q) = false; want true", tc.name, tc.in)
			continue
		}
		if v.DateOnly != tc.dateOnly {
			t.Errorf("%s: Detect(%q).DateOnly = %v; want %v", tc.name, tc.in, v.DateOnly, tc.dateOnly)
		}
		if v.T.IsZero() {
			t.Errorf("%s: Detect(%q) returned zero time", tc.name, tc.in)
		}
	}
}

func TestDetect_ZoneLessReadsLocal(t *testing.T) {
	fixLocal(t, time.UTC)
	v, ok := Detect("2026-11-14T15:04:05")
	if !ok {
		t.Fatal("Detect(zone-less) = false; want true")
	}
	want := time.Date(2026, time.November, 14, 15, 4, 5, 0, time.UTC)
	if !v.T.Equal(want) {
		t.Errorf("Detect(zone-less) = %v; want %v (local wall time)", v.T, want)
	}
}

func TestDetect_Rejects(t *testing.T) {
	fixLocal(t, time.UTC)
	for _, in := range []any{
		"2026", "12", "v2026-11",
		"meeting on 2026-11-14 at noon",
		"2026-11-14 is the date",
		"", "   ", "12abc",
		"2026-11-14T", "2026-11-14T15:04",
		"2026-11-14 15:04",
		"2026-13-01", "2026-11-32",
		"2026-1-2", "2024-01-02t15:04:05z",
		42, 4.5, true, nil,
		(*time.Time)(nil),
	} {
		if v, ok := Detect(in); ok {
			t.Errorf("Detect(%v) = %+v, true; want false", in, v)
		}
	}
}

func TestFormatDate_DateTime(t *testing.T) {
	now := time.Date(2026, time.November, 14, 15, 4, 5, 0, est)
	moment := Value{T: time.Date(2026, time.November, 14, 2, 0, 0, 0, time.UTC)}
	if got, want := FormatDate(moment, now), "Nov 13, 2026"; got != want {
		t.Errorf("FormatDate UTC moment = %q; want %q (local day)", got, want)
	}
	if got, want := FormatDateTime(moment, now), "Nov 13, 2026 9:00 PM"; got != want {
		t.Errorf("FormatDateTime UTC moment = %q; want %q", got, want)
	}
	dateOnly := Value{T: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC), DateOnly: true}
	if got, want := FormatDate(dateOnly, now), "Jan 15, 2024"; got != want {
		t.Errorf("FormatDate date-only = %q; want %q", got, want)
	}
	if got, want := FormatDateTime(dateOnly, now), "Jan 15, 2024"; got != want {
		t.Errorf("FormatDateTime date-only = %q; want %q (no fake midnight)", got, want)
	}
}
