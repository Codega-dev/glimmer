package datetime

import (
	"testing"
	"time"
)

func TestParse_RoundTrip(t *testing.T) {
	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	rendered := in.Format(LayoutISODate)
	parsed, err := Parse(LayoutISODate, rendered)
	if err != ErrNone {
		t.Fatalf("Parse round-trip should succeed; got %v", err)
	}
	if !parsed.Equal(in) {
		t.Errorf("Parse round-trip mismatch: %v != %v", parsed, in)
	}
}

func TestParse_InvalidReturnsErrInvalid(t *testing.T) {
	_, err := Parse(LayoutISODate, "not-a-date")
	if err != ErrInvalid {
		t.Errorf("Parse(garbage) should return ErrInvalid; got %v", err)
	}
}

func TestParseInLocation_PreservesZone(t *testing.T) {
	loc := time.FixedZone("TestZone", 3*3600)
	parsed, err := ParseInLocation(LayoutISODate, "2026-05-28", loc)
	if err != ErrNone {
		t.Fatalf("ParseInLocation should succeed; got %v", err)
	}
	if parsed.Location() != loc {
		t.Errorf("ParseInLocation should land in supplied Location; got %v", parsed.Location())
	}
}
