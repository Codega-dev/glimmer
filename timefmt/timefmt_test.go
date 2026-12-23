package timefmt

import (
	"testing"
	"time"
)

func TestParseTimeLayouts(t *testing.T) {
	cases := []struct {
		name string
		in   string
		ok   bool
	}{
		{"rfc3339", "2024-01-02T15:04:05Z", true},
		{"rfc3339 nano", "2024-01-02T15:04:05.123456789Z", true},
		{"date-only", "2024-01-02", true},
		{"space separated", "2024-01-02 15:04:05", true},
		{"space separated with offset", "2024-01-02 15:04:05.5-07:00", true},
		{"no seconds", "2024-01-02T15:04:05", true},
		{"padded with space", "  2024-01-02  ", true},
		{"empty", "", false},
		{"not a date", "12abc", false},
		{"lowercase t and z must not parse", "2024-01-02t15:04:05z", false},
	}
	for _, tc := range cases {
		got, ok := ParseTime(tc.in)
		if ok != tc.ok {
			t.Errorf("%s: ParseTime(%q) ok = %v, want %v", tc.name, tc.in, ok, tc.ok)
			continue
		}
		if ok && got.IsZero() {
			t.Errorf("%s: ParseTime(%q) returned zero time with ok=true", tc.name, tc.in)
		}
	}
}

func TestParseTimeMostSpecificLayoutWins(t *testing.T) {
	got, ok := ParseTime("2024-01-02T15:04:05.5Z")
	if !ok {
		t.Fatal("expected RFC3339Nano to parse a fractional-second RFC3339 string")
	}
	want := time.Date(2024, 1, 2, 15, 4, 5, 5e8, time.UTC)
	if !got.Equal(want) {
		t.Errorf("ParseTime = %v, want %v", got, want)
	}
}

func TestParseTimeUTCUnchangedWhenLocalShifted(t *testing.T) {
	saved := time.Local
	time.Local = time.FixedZone("shift", -4*3600)
	t.Cleanup(func() { time.Local = saved })

	got, ok := ParseTime("2026-03-01 10:00:00")
	if !ok {
		t.Fatal("ParseTime failed")
	}
	want := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("ParseTime = %v, want %v (UTC unchanged)", got, want)
	}

	// ParseTimeIn with a zone reads zone-less text in that zone.
	loc := time.FixedZone("shift", -4*3600)
	got2, ok := ParseTimeIn("2026-03-01 10:00:00", loc)
	if !ok {
		t.Fatal("ParseTimeIn failed")
	}
	want2 := time.Date(2026, 3, 1, 10, 0, 0, 0, loc)
	if !got2.Equal(want2) {
		t.Errorf("ParseTimeIn = %v, want %v", got2, want2)
	}
	if !got2.Equal(time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC)) {
		t.Errorf("ParseTimeIn instant = %v, want 14:00 UTC", got2)
	}
}
