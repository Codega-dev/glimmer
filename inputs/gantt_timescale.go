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
// NewGanttTimescale or GanttAutoTimescale.
//
// **invariant:** PixelsPerDay is always > 0; XFor is monotonic in time.
type GanttTimescale struct {
	Origin       time.Time
	PixelsPerDay float64
	SnapUnit     GanttSnapUnit
	SnapValue    int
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
	days := end.Sub(ganttDay(start)).Hours() / 24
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
	days := date.Sub(s.Origin).Hours() / 24
	return int(days * s.PixelsPerDay)
}

// DateFor maps a pixel offset back to a timestamp.
func (s *GanttTimescale) DateFor(x int) time.Time {
	if s == nil || s.PixelsPerDay <= 0 {
		return time.Time{}
	}
	return s.Origin.Add(time.Duration(float64(x) / s.PixelsPerDay * float64(24*time.Hour)))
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

// GanttTick is one header cell: its pixel span plus the label painted
// inside it. Major marks the upper-tier grouping boundary (month turn).
type GanttTick struct {
	X     int
	W     int
	Label string
	Major bool
}

// HeaderTiers returns the (upper, lower) header cells covering the pixel
// window [x0, x1). The lower tier picks day / week / month / year cells
// from the zoom; the upper tier groups them into months / quarters /
// years. Both derive from Origin, so caller scroll offsets apply by
// passing the scrolled window.
func (s *GanttTimescale) HeaderTiers(x0, x1 int) (upper, lower []GanttTick) {
	if s == nil || x1 <= x0 {
		return nil, nil
	}
	ppd := s.PixelsPerDay
	// Lower-tier cells target 30–200px: day cells at day zoom, week
	// cells at week zoom, month cells through month/quarter, years
	// beyond that — the Apex rung semantics (80/25.7/4.9/1.6/0.5).
	switch {
	case ppd >= 40:
		return s.tiered(x0, x1, ganttTierDay)
	case ppd >= 8:
		return s.tiered(x0, x1, ganttTierWeek)
	case ppd >= 0.8:
		return s.tiered(x0, x1, ganttTierMonth)
	default:
		return s.tiered(x0, x1, ganttTierYear)
	}
}

type ganttTier int

const (
	ganttTierDay ganttTier = iota
	ganttTierWeek
	ganttTierMonth
	ganttTierYear
)

// tierStart snaps t back to the start of its cell in the tier.
func tierStart(t time.Time, tier ganttTier) time.Time {
	day := ganttDay(t)
	switch tier {
	case ganttTierWeek:
		// Monday-start weeks.
		dow := (int(day.Weekday()) + 6) % 7
		return day.AddDate(0, 0, -dow)
	case ganttTierMonth:
		return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
	case ganttTierYear:
		return time.Date(day.Year(), 1, 1, 0, 0, 0, 0, day.Location())
	default:
		return day
	}
}

// tierEnd returns the exclusive end of the cell starting at cur.
func tierEnd(cur time.Time, tier ganttTier) time.Time {
	switch tier {
	case ganttTierWeek:
		return cur.AddDate(0, 0, 7)
	case ganttTierMonth:
		return time.Date(cur.Year(), cur.Month()+1, 1, 0, 0, 0, 0, cur.Location())
	case ganttTierYear:
		return time.Date(cur.Year()+1, 1, 1, 0, 0, 0, 0, cur.Location())
	default:
		return cur.AddDate(0, 0, 1)
	}
}

func tierLowerLabel(t time.Time, tier ganttTier) string {
	switch tier {
	case ganttTierMonth:
		return t.Format("Jan")
	case ganttTierYear:
		return t.Format("2006")
	default:
		return t.Format("1/2")
	}
}

func tierGroup(t time.Time, tier ganttTier) (key, label string) {
	switch tier {
	case ganttTierDay, ganttTierWeek:
		return t.Format("2006-01"), t.Format("January")
	case ganttTierMonth:
		q := (int(t.Month())-1)/3 + 1
		return t.Format("2006") + string(rune('0'+q)), "Q" + string(rune('0'+q)) + " " + t.Format("2006")
	default:
		return t.Format("2006"), t.Format("2006")
	}
}

func (s *GanttTimescale) tiered(x0, x1 int, tier ganttTier) ([]GanttTick, []GanttTick) {
	cur := tierStart(s.DateFor(x0), tier)
	var lower []GanttTick
	var upper []GanttTick
	var lastKey string
	var ux, uw int
	ulabel := ""
	for i := 0; i < 1024; i++ {
		end := tierEnd(cur, tier)
		cx := s.XFor(cur)
		cw := s.XFor(end) - cx
		if cw <= 0 {
			cw = 1
		}
		if cx >= x1 {
			break
		}
		if cx+cw > x0 {
			major := cur.Day() == 1 && tier == ganttTierDay
			lower = append(lower, GanttTick{X: cx, W: cw, Label: tierLowerLabel(cur, tier), Major: major})
			key, label := tierGroup(cur, tier)
			if key != lastKey {
				if lastKey != "" {
					upper = append(upper, GanttTick{X: ux, W: uw, Label: ulabel, Major: true})
				}
				lastKey, ulabel, ux, uw = key, label, cx, 0
			}
			uw = cx + cw - ux
		}
		cur = end
	}
	if lastKey != "" {
		upper = append(upper, GanttTick{X: ux, W: uw, Label: ulabel, Major: true})
	}
	return upper, lower
}
