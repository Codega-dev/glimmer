package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
)

// pinClock pins the clock at 2026-05-28 12:00 UTC for the test.
func pinClock(t *testing.T) {
	t.Helper()
	pinned := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.Set(clock.Fixed(pinned)))
}

func TestCalendarDisplaysTheClockMonth(t *testing.T) {
	pinClock(t)
	c := NewCalendar("c")
	want := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	if !c.display.Equal(want) {
		t.Errorf("display = %v, want %v", c.display, want)
	}
}

func TestCalendarRingsTheClockDay(t *testing.T) {
	pinClock(t)
	c := NewCalendar("c")
	want := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	if got := c.todayFor(); !got.Equal(want) {
		t.Errorf("todayFor() = %v, want %v", got, want)
	}
}

func TestStaticRangePickerStaggersFromTheClock(t *testing.T) {
	pinClock(t)
	p := NewDateRangePickerStatic("r")
	if len(p.cals) != 2 {
		t.Fatalf("len(cals) = %d, want 2", len(p.cals))
	}
	wantMay := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	wantJune := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	if got := p.cals[0].display; !got.Equal(wantMay) {
		t.Errorf("cals[0].display = %v, want %v", got, wantMay)
	}
	if got := p.cals[1].display; !got.Equal(wantJune) {
		t.Errorf("cals[1].display = %v, want %v", got, wantJune)
	}
}

func TestToolbarShortcutsResolveAgainstTheClock(t *testing.T) {
	pinClock(t)
	shortcuts := ToolbarShortcuts()
	var last7 *PickerShortcut
	for i := range shortcuts {
		if shortcuts[i].Label == "Last 7 days" {
			last7 = &shortcuts[i]
			break
		}
	}
	if last7 == nil {
		t.Fatal("ToolbarShortcuts has no Last 7 days entry")
	}
	r := last7.Range(clock.Now())
	wantEnd := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	if !r.End.Equal(wantEnd) {
		t.Errorf("Last 7 days ends %v, want %v", r.End, wantEnd)
	}
}
