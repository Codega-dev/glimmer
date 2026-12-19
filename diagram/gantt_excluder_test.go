package diagram

import (
	"testing"
	"time"
)

func TestDayExcluder(t *testing.T) {
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 13, 30, 0, 0, time.UTC) }
	g := &Gantt{DateFormat: "YYYY-MM-DD", Excludes: []string{"weekends", "2024-06-05"}, Includes: []string{"2024-06-08"}}
	ex := g.DayExcluder()
	for _, c := range []struct {
		d    time.Time
		want bool
	}{
		{day(2024, 6, 3), false}, // Monday
		{day(2024, 6, 5), true},  // a listed date
		{day(2024, 6, 7), false}, // Friday
		{day(2024, 6, 8), false}, // Saturday, put back by includes
		{day(2024, 6, 9), true},  // Sunday
	} {
		if got := ex(c.d); got != c.want {
			t.Errorf("%s excluded = %v, want %v", c.d.Format("Mon 2006-01-02"), got, c.want)
		}
	}
	// A week that ends on Friday and Saturday.
	g = &Gantt{DateFormat: "YYYY-MM-DD", Excludes: []string{"weekends"}, Weekend: "friday"}
	ex = g.DayExcluder()
	if !ex(day(2024, 6, 7)) || !ex(day(2024, 6, 8)) || ex(day(2024, 6, 9)) {
		t.Error("weekend=friday does not skip Friday and Saturday only")
	}
	// A date in the chart's own format.
	g = &Gantt{DateFormat: "DD/MM/YYYY", Excludes: []string{"24/12/2024", "monday"}}
	ex = g.DayExcluder()
	if !ex(day(2024, 12, 24)) || !ex(day(2024, 12, 23)) || ex(day(2024, 12, 25)) {
		t.Error("a date in the date format and a weekday name are not both skipped")
	}
	// No excludes: nothing is skipped, and there is no function to ask.
	if (&Gantt{Includes: []string{"2024-06-08"}}).DayExcluder() != nil {
		t.Error("a chart with no excludes has an excluder")
	}
}
