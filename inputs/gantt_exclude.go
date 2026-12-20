package inputs

import (
	"time"

	"github.com/ricochet2200/glimmer/theme"
)

// GanttExclusion names the days a timeline shades as excluded: weekends,
// chosen weekdays, listed dates, and whatever a caller's rule says. A day is
// excluded when any of them says so. It only shades; it moves no bar.
//
// Days are calendar days of the chart's own clock (see GanttTimescale), so a
// zone's clock change never shifts a band. Treat a value as immutable once it
// is installed on a scale: the timeline keeps what it worked out for it.
type GanttExclusion struct {
	// Weekends shades the weekend: WeekendDays, or Saturday and Sunday.
	Weekends    bool
	WeekendDays []time.Weekday

	// Weekdays shades these days of the week.
	Weekdays []time.Weekday

	// Dates shades these calendar days; the time of day is ignored.
	Dates []time.Time

	// Rule, when set, is asked about every other day: it gets the day at
	// 00:00 in the scale's zone and returns true to shade it.
	Rule func(day time.Time) bool

	// Fill is the band colour; zero derives a light wash of the text colour.
	Fill theme.ColorValue
}

// Excludes reports whether the calendar day of day is shaded.
func (e *GanttExclusion) Excludes(day time.Time) bool {
	if e == nil {
		return false
	}
	wd := day.Weekday()
	if e.Weekends {
		days := e.WeekendDays
		if len(days) == 0 {
			days = []time.Weekday{time.Saturday, time.Sunday}
		}
		for _, d := range days {
			if d == wd {
				return true
			}
		}
	}
	for _, d := range e.Weekdays {
		if d == wd {
			return true
		}
	}
	y, m, d := day.Date()
	for _, x := range e.Dates {
		if xy, xm, xd := x.Date(); xy == y && xm == m && xd == d {
			return true
		}
	}
	return e.Rule != nil && e.Rule(time.Date(y, m, d, 0, 0, 0, 0, day.Location()))
}

// GanttSpan is a horizontal run of the timeline in pixels from its origin.
type GanttSpan struct {
	X, W int
}

// ganttMaxExcludedDays bounds the days one window is walked over, so a
// zoomed-out chart cannot stall a frame.
const ganttMaxExcludedDays = 20000

// ExcludedSpans returns the shaded runs inside the pixel window [x0, x1),
// adjacent days merged into one. Nil when the scale shades nothing.
func (s *GanttTimescale) ExcludedSpans(x0, x1 int) []GanttSpan {
	if s == nil || s.Exclude == nil || s.PixelsPerDay <= 0 || x1 <= x0 {
		return nil
	}
	key := ganttExcludeKey{ex: s.Exclude, origin: ganttWall(s.Origin), ppd: s.PixelsPerDay, x0: x0, x1: x1}
	if c := s.exclCache; c != nil && c.key == key {
		return c.spans
	}
	loc := s.Origin.Location()
	day := ganttDay(s.wallFor(x0))
	var spans []GanttSpan
	open := -1
	for i := 0; i < ganttMaxExcludedDays; i++ {
		next := day.AddDate(0, 0, 1)
		cx := s.xForWall(day)
		if cx >= x1 {
			break
		}
		if s.Exclude.Excludes(ganttFromWall(day, loc)) {
			if open < 0 {
				open = cx
			}
		} else if open >= 0 {
			spans = append(spans, GanttSpan{X: open, W: cx - open})
			open = -1
		}
		day = next
	}
	if open >= 0 {
		spans = append(spans, GanttSpan{X: open, W: s.xForWall(day) - open})
	}
	s.exclCache = &ganttExcludeCache{key: key, spans: spans}
	return spans
}

// ganttExcludeKey is what a worked-out set of spans was computed against.
type ganttExcludeKey struct {
	ex     *GanttExclusion
	origin time.Time
	ppd    float64
	x0, x1 int
}

// ganttExcludeCache remembers the last window's spans: every row of a chart
// asks for the same window each frame.
type ganttExcludeCache struct {
	key   ganttExcludeKey
	spans []GanttSpan
}
