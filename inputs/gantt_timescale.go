package inputs

import (
	"github.com/ricochet2200/glimmer/clock"
	"time"
)

// GanttTimescale is the shared date→x mapping the timeline header and
// every GanttBar cell read, so ticks and bars can never disagree. X grows
// rightward from Origin at PixelsPerDay; the header tier (day / week /
// month / year cells) derives from the zoom, while drag/resize commit
// granularity comes from SnapUnit × SnapValue independently.
//
// The zero value is unusable (no origin, no scale) — build one with
// NewGanttTimescale, GanttAutoTimescale or GanttFitTimescale.
//
// Positions follow the wall clock of the times the caller gives, never the
// elapsed time between them: 03:00 is two hours after 01:00 on a day whose
// clock skips 02:00, and a calendar day is always one day wide. So a zone
// that changes its clock inside the range moves no bar.
//
// SubDay, Tick, TickFormat and Exclude are the options a chart opts into; the
// zero values keep a whole-day chart exactly as it always drew.
//
// **invariant:** PixelsPerDay is always > 0; XFor is monotonic in time.
// **invariant:** XFor, DateFor and the header read only the times they are
// given and the fields below, never the clock or the time zone's offset.
type GanttTimescale struct {
	Origin       time.Time
	PixelsPerDay float64
	SnapUnit     GanttSnapUnit
	SnapValue    int

	// SubDay lets the header use minute and hour cells, picking the finest
	// whose labels fit. Off, the header keeps the day, week, month and year
	// cells it has always had, whatever the zoom.
	SubDay bool

	// Tick fixes the lower header cells to every Count units (every 2 days,
	// every 6 hours). The zero value picks the cells from the zoom. A
	// request that would need more than a screenful of cells (every minute
	// over ten years) is ignored and the zoom picks.
	Tick GanttInterval

	// TickFormat is a Go time layout for the lower header labels
	// ("Mon 02", "2006-01-02"), empty for the default for the cell size. The
	// header drops a label that does not fit its cell rather than overlap
	// its neighbour.
	TickFormat string

	// TickLabel writes the lower header labels itself, for a format a Go layout
	// cannot spell (d3's "%b %e", "%U"). It wins over TickFormat, and like it
	// makes the header pick its cells by the room their labels need. It gets the
	// start of the cell on the chart's own clock.
	TickLabel func(t time.Time) string

	// WeekStartsOn is the day a week cell of the header begins on; nil is
	// Monday.
	WeekStartsOn *time.Weekday

	// NoHeader leaves the date header blank: for a chart that has no date to
	// show.
	NoHeader bool

	// Exclude shades the days it excludes in the timeline. Treat it as
	// immutable once installed: replace the pointer to change it.
	Exclude *GanttExclusion

	// exclCache is the last ExcludedSpans answer.
	exclCache *ganttExcludeCache
}

// GanttSnapUnit selects the commit granularity for drag, resize, and
// inline date edits. Day is the project-management default; hour/minute
// pair with an input format carrying time tokens for sub-day scheduling.
type GanttSnapUnit int

const (
	GanttSnapDay GanttSnapUnit = iota
	GanttSnapHour
	GanttSnapMinute
)

// GanttZoom presets name the Apex-calibrated zoom rungs these resolve
// to in pixels-per-day. Continuous zoom stays available — presets are
// just named stops on the same axis.
type GanttZoom int

const (
	GanttZoomDay GanttZoom = iota
	GanttZoomWeek
	GanttZoomMonth
	GanttZoomQuarter
	GanttZoomYear
)

// GanttZoomPixels resolves a preset to its reference pixels-per-day.
func GanttZoomPixels(z GanttZoom) float64 {
	switch z {
	case GanttZoomDay:
		return 80
	case GanttZoomWeek:
		return 25.7
	case GanttZoomMonth:
		return 4.9
	case GanttZoomQuarter:
		return 1.6
	default:
		return 0.5
	}
}

// NewGanttTimescale builds a scale with day snapping. PixelsPerDay <= 0
// falls back to the week rung rather than producing a dead scale.
func NewGanttTimescale(origin time.Time, pixelsPerDay float64) *GanttTimescale {
	if pixelsPerDay <= 0 {
		pixelsPerDay = GanttZoomPixels(GanttZoomWeek)
	}
	return &GanttTimescale{
		Origin:       ganttDay(origin),
		PixelsPerDay: pixelsPerDay,
		SnapUnit:     GanttSnapDay,
		SnapValue:    1,
	}
}

// GanttAutoTimescale fits [start, end] into width pixels with a day of
// padding on each side, returning a scale whose Origin sits one padded
// day before start. Zero width or an inverted range yields the week
// default over today.
func GanttAutoTimescale(start, end time.Time, width int) *GanttTimescale {
	if width <= 0 || !end.After(start) {
		now := ganttDay(clock.Now())
		return NewGanttTimescale(now, GanttZoomPixels(GanttZoomWeek))
	}
	days := ganttWall(end).Sub(ganttWall(ganttDay(start))).Hours() / 24
	if days < 1 {
		days = 1
	}
	ppd := float64(width) / (days + 2)
	if ppd <= 0 {
		ppd = GanttZoomPixels(GanttZoomWeek)
	}
	return NewGanttTimescale(ganttDay(start).AddDate(0, 0, -1), ppd)
}

func ganttDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// XFor maps a date to its pixel offset from the origin. Times within a
// day resolve fractionally (an 18:00 timestamp sits 3/4 through its
// cell) so sub-day edits still move the bar.
func (s *GanttTimescale) XFor(date time.Time) int {
	if s == nil || s.PixelsPerDay <= 0 {
		return 0
	}
	return s.xForWall(ganttWall(date))
}

// xForWall is XFor for a time already read as wall clock (see ganttWall).
func (s *GanttTimescale) xForWall(wall time.Time) int {
	return int(s.xFloatWall(wall))
}

// xFloatWall is the unrounded x of a wall-clock reading.
func (s *GanttTimescale) xFloatWall(wall time.Time) float64 {
	days := wall.Sub(ganttWall(s.Origin)).Hours() / 24
	return days * s.PixelsPerDay
}

// XFloat is XFor without the truncation to whole pixels, for placing a mark
// that may be narrower than one.
func (s *GanttTimescale) XFloat(date time.Time) float64 {
	if s == nil || s.PixelsPerDay <= 0 {
		return 0
	}
	return s.xFloatWall(ganttWall(date))
}

// DateFor maps a pixel offset back to a timestamp.
func (s *GanttTimescale) DateFor(x int) time.Time {
	if s == nil || s.PixelsPerDay <= 0 {
		return time.Time{}
	}
	return ganttFromWall(s.wallFor(x), s.Origin.Location())
}

// wallFor is DateFor as wall clock: it never lands in a gap the zone skips,
// so the header can walk the axis without a cell moving.
func (s *GanttTimescale) wallFor(x int) time.Time {
	return ganttWall(s.Origin).Add(time.Duration(float64(x) / s.PixelsPerDay * float64(24*time.Hour)))
}

// ganttWall reads t's wall clock as a UTC time, so that subtracting two of
// them gives the time between the readings on the clock, whatever the zone
// did in between. A time already in UTC maps to itself.
func ganttWall(t time.Time) time.Time {
	y, mo, d := t.Date()
	h, mi, sec := t.Clock()
	return time.Date(y, mo, d, h, mi, sec, t.Nanosecond(), time.UTC)
}

// ganttFromWall turns a wall-clock reading back into a time in loc.
func ganttFromWall(w time.Time, loc *time.Location) time.Time {
	y, mo, d := w.Date()
	h, mi, sec := w.Clock()
	return time.Date(y, mo, d, h, mi, sec, w.Nanosecond(), loc)
}

// WidthFor returns the pixel span covering [start, end).
func (s *GanttTimescale) WidthFor(start, end time.Time) int {
	return s.XFor(end) - s.XFor(start)
}

// Snap rounds a timestamp to the scale's commit granularity.
func (s *GanttTimescale) Snap(date time.Time) time.Time {
	if s == nil {
		return date
	}
	step := s.SnapValue
	if step <= 0 {
		step = 1
	}
	switch s.SnapUnit {
	case GanttSnapHour:
		tr := date.Truncate(time.Hour)
		extra := (tr.Hour() % step) * int(time.Hour)
		out := tr.Add(-time.Duration(extra))
		if date.Sub(out) >= time.Duration(step)*time.Hour/2 {
			out = out.Add(time.Duration(step) * time.Hour)
		}
		return out
	case GanttSnapMinute:
		tr := date.Truncate(time.Minute)
		extraMin := tr.Minute() % step
		out := tr.Add(-time.Duration(extraMin) * time.Minute)
		if date.Sub(out) >= time.Duration(step)*time.Minute/2 {
			out = out.Add(time.Duration(step) * time.Minute)
		}
		return out
	default:
		day := ganttDay(date)
		if date.Sub(day) >= 12*time.Hour {
			day = day.AddDate(0, 0, 1)
		}
		return day
	}
}

// GanttFitTimescale fits [start, end] into width pixels for a chart whose
// tasks carry a time of day: the origin is not cut back to midnight, a fiftieth
// of the range is left on each side, and SubDay is on so the header can show
// hours and minutes. A range from 30 minutes to many years fits. No clock is
// read: an empty, inverted or unmeasured range yields the week rung from start.
func GanttFitTimescale(start, end time.Time, width int) *GanttTimescale {
	span := ganttWall(end).Sub(ganttWall(start))
	if width <= 0 || span <= 0 {
		s := NewGanttTimescale(start, GanttZoomPixels(GanttZoomWeek))
		s.Origin, s.SubDay = start, true
		return s
	}
	pad := span / 50
	total := span + 2*pad
	s := &GanttTimescale{
		Origin:       ganttFromWall(ganttWall(start).Add(-pad), start.Location()),
		PixelsPerDay: float64(width) / (total.Hours() / 24),
		SnapUnit:     GanttSnapMinute,
		SnapValue:    1,
		SubDay:       true,
	}
	if s.PixelsPerDay <= 0 {
		s.PixelsPerDay = GanttZoomPixels(GanttZoomWeek)
	}
	return s
}
