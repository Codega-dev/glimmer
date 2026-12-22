package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
)

// TestRangeCalendarsShowConsecutiveMonths covers the month-end day-of-month:
// the range pickers stagger their calendars with AddDate, and AddDate
// normalises "31 January + 1 month" to 3 March, so on the 29th–31st the
// second calendar used to skip to the month after next (and the third repeat
// or skip with it). Every stagger is now counted from a first-of-month.
func TestRangeCalendarsShowConsecutiveMonths(t *testing.T) {
	for _, pin := range []time.Time{
		day(2026, time.January, 31),
		day(2026, time.March, 31),
		day(2026, time.May, 31),
		day(2026, time.August, 30),
	} {
		t.Run(pin.Format("2006-01-02"), func(t *testing.T) {
			t.Cleanup(clock.Set(clock.Fixed(pin)))
			eachToolbarTheme(t, func(t *testing.T) {
				now := clock.Now()
				for _, n := range []int{2, 3} {
					t.Run(staticName(n), func(t *testing.T) {
						// A brand-new picker with an empty value starts on
						// the pinned month.
						p := NewDateRangePickerStaticN("rm", n)
						assertConsecutiveMonths(t, "fresh", p, now)
						// The same after SetValue: a value that starts on a
						// month-end day (here the pinned now) must open on that
						// month and its consecutive neighbours.
						p.SetValue(Range{Start: now, End: now.AddDate(0, 0, 14)})
						assertConsecutiveMonths(t, "SetValue(month-end start)", p, firstOfMonth(now))
						// A range that starts on the 31st — whatever month it
						// sits in — anchors on that month and its consecutive
						// neighbours (the 2-calendar case: the second calendar
						// used to land on the month after next).
						janEnd := day(2026, time.January, 31).AddDate(0, 1, 14)
						p.SetValue(Range{Start: day(2026, time.January, 31), End: janEnd})
						assertConsecutiveMonths(t, "SetValue(31 Jan)", p, day(2026, time.January, 1))
						p.SetValue(Range{Start: day(2026, time.March, 31), End: day(2026, time.March, 31).AddDate(0, 1, 14)})
						assertConsecutiveMonths(t, "SetValue(31 Mar)", p, day(2026, time.March, 1))
					})
				}
				// The Toolbar popover's static body, opened on an empty draft.
				tb := NewDateRangePicker("rmtb").WithMode(Toolbar)
				tb.openToolbar()
				t.Cleanup(func() { tb.closeToolbar() })
				cals := tb.tb.static.cals
				if len(cals) != 2 {
					t.Fatalf("the toolbar body shows %d calendars, want 2", len(cals))
				}
				assertConsecutiveMonths(t, "toolbar", tb.tb.static, now)
				if !cals[1].Display().Equal(monthOffset(now, 1)) {
					t.Errorf("the toolbar's second calendar is not the month after %v", now.Format("January 2006"))
				}
				// The same body opened on a committed value: the range's own
				// first month, still staggered consecutively.
				tb.closeToolbar()
				tb.SetValue(Range{Start: now, End: now.AddDate(0, 0, 5)})
				tb.openToolbar()
				t.Cleanup(func() { tb.closeToolbar() })
				assertConsecutiveMonths(t, "toolbar valued", tb.tb.static, now)
			})
		})
	}
}

// assertConsecutiveMonths checks that p's calendars show the n months starting
// at want's month, in order.
func assertConsecutiveMonths(t *testing.T, what string, p *DateRangePicker, want time.Time) {
	t.Helper()
	base := firstOfMonth(want)
	for i, c := range p.cals {
		w := base.AddDate(0, i, 0)
		if got := c.Display(); !got.Equal(w) {
			t.Errorf("%s calendar %d shows %v, want %v", what, i, got.Format("January 2006"), w.Format("January 2006"))
		}
	}
}

func staticName(n int) string {
	switch n {
	case 2:
		return "2 calendars"
	default:
		return "3 calendars"
	}
}
