package inputs

import (
	"time"

	"github.com/ricochet2200/glimmer/theme"
)

// GanttFit is the date range a Tree's timeline spans across its column: see
// Tree.TimelineFit.
type GanttFit struct {
	Start, End time.Time
}

// Fit sets Origin and PixelsPerDay so [start, end] spans width pixels, and
// leaves every other field alone. A chart with no time of day is cut back to
// whole days on both sides so a day cell starts at the column's left edge; one
// with a time of day (SubDay) keeps the exact times, with a fiftieth of the
// range as margin each side. No clock is read. A width or range that cannot be
// fitted leaves the scale as it is.
func (s *GanttTimescale) Fit(start, end time.Time, width int) {
	if s == nil || width <= 0 {
		return
	}
	span := ganttWall(end).Sub(ganttWall(start))
	if span < 0 {
		return
	}
	loc := start.Location()
	// A fiftieth of the range each side, but never less than room for a
	// milestone's diamond, so a task on the first or last instant is not cut by
	// the frame.
	pad := span / 50
	spanDays := span.Hours() / 24
	if spanDays < 1.0/24 {
		spanDays = 1.0 / 24
	}
	room := float64(theme.Active().Tokens.Space(ganttFitMarginUnits))
	if avail := float64(width) - 2*room; avail > 0 {
		if need := time.Duration(room / (avail / spanDays) * 24 * float64(time.Hour)); need > pad {
			pad = need
		}
	}
	from := ganttWall(start).Add(-pad)
	to := ganttWall(end).Add(pad)
	if !s.SubDay {
		from = ganttDay(from)
		to = ganttDay(to).AddDate(0, 0, 1)
	}
	days := to.Sub(from).Hours() / 24
	if days <= 0 {
		return
	}
	s.Origin = ganttFromWall(from, loc)
	s.PixelsPerDay = float64(width) / days
}

// fitTimeline refits the timeline scale to the column's current width. It runs
// at the top of Layout, after the bounds are set and before anything reads a
// position, so the header, the bars and the overlay see one scale.
func (tt *Tree) fitTimeline() {
	f, scale := tt.TimelineFit, tt.TimelineScale
	if f == nil || scale == nil || tt.TimelineCol < 0 || tt.TimelineCol >= len(tt.columns) {
		return
	}
	widths := tt.columnWidths()
	if tt.TimelineCol >= len(widths) {
		return
	}
	scale.Fit(f.Start, f.End, widths[tt.TimelineCol])
}

// ganttFitMarginUnits is the least margin, in Space units, a fitted timeline
// leaves either side of its first and last date.
const ganttFitMarginUnits = 3

// fittedNaturalW is the width a Tree with a fitted timeline asks for: the
// width on offer, or without one a room for the timeline of Space(100), and
// never less than the sum of the columns' floors.
func (tt *Tree) fittedNaturalW(offered int) int {
	floor := tt.trailingReserveW()
	for i := range tt.columns {
		floor += tt.effMinWidth(i)
	}
	if offered <= 0 {
		offered = floor + theme.Active().Tokens.Space(ganttFitNaturalUnits)
	}
	return max(offered, floor)
}

// ganttFitNaturalUnits is the timeline's share of a fitted Tree's natural width
// when no width is on offer.
const ganttFitNaturalUnits = 100
