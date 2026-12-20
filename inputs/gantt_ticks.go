package inputs

import (
	"time"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// GanttUnit is a calendar unit of the timeline header, finest first.
type GanttUnit int

const (
	GanttUnitMinute GanttUnit = iota
	GanttUnitHour
	GanttUnitDay
	GanttUnitWeek
	GanttUnitMonth
	GanttUnitYear
)

// GanttInterval is "every Count Units": a fixed tick interval. A Count of
// zero or less means none, the header picks its own.
//
// Cells restart at the boundary of the next larger unit, as a calendar does:
// every 5 hours is 00:00, 05:00, 10:00, 15:00, 20:00 and then 00:00 again, so
// the last cell of a day is shorter. Weeks start on Monday
// unless the scale's WeekStartsOn says another day.
type GanttInterval struct {
	Count int
	Unit  GanttUnit
}

// GanttTick is one header cell: its pixel span plus the label painted
// inside it. Major marks the upper-tier grouping boundary (month turn).
type GanttTick struct {
	X     int
	W     int
	Label string
	Major bool
}

// ganttLabelPadUnits is the room, in Space units, kept either side of a header
// label.
const ganttLabelPadUnits = 1

func ganttLabelPad() int { return theme.Active().Tokens.Space(ganttLabelPadUnits) }

// Fits reports whether a label textW pixels wide, drawn the label pad in from
// the cell's left edge, stays inside the cell with the same room on the right.
// The header paints only labels that fit, so two labels never overlap.
func (t GanttTick) Fits(textW int) bool { return textW+2*ganttLabelPad() <= t.W }

type ganttRung struct {
	unit GanttUnit
	step int
}

// ganttAdaptiveRungs is the ladder the header climbs when it picks cells by
// the room their labels need (SubDay or a TickFormat): the finest cell whose
// label fits wins.
var ganttAdaptiveRungs = []ganttRung{
	{GanttUnitMinute, 1}, {GanttUnitMinute, 5}, {GanttUnitMinute, 15}, {GanttUnitMinute, 30},
	{GanttUnitHour, 1}, {GanttUnitHour, 3}, {GanttUnitHour, 6}, {GanttUnitHour, 12},
	{GanttUnitDay, 1}, {GanttUnitDay, 2},
	{GanttUnitWeek, 1}, {GanttUnitWeek, 2},
	{GanttUnitMonth, 1}, {GanttUnitMonth, 3}, {GanttUnitMonth, 6},
	{GanttUnitYear, 1}, {GanttUnitYear, 2}, {GanttUnitYear, 5}, {GanttUnitYear, 10},
}

func (u GanttUnit) days() float64 {
	switch u {
	case GanttUnitMinute:
		return 1.0 / 1440
	case GanttUnitHour:
		return 1.0 / 24
	case GanttUnitDay:
		return 1
	case GanttUnitWeek:
		return 7
	case GanttUnitMonth:
		return 30.4375
	default:
		return 365.25
	}
}

func (r ganttRung) cellPx(ppd float64) float64 { return float64(r.step) * r.unit.days() * ppd }

// adaptive reports whether the header picks its cells by label room.
func (s *GanttTimescale) adaptive() bool {
	return s.SubDay || s.TickFormat != "" || s.TickLabel != nil
}

// rung picks the lower header cells: the caller's fixed interval when it is
// sane, else a rung by zoom. A chart that opted into nothing keeps the rung
// thresholds it has always had (day cells from 40 px per day, week from 8,
// month from 0.8, year beyond). Those are pixels at UI scale 1: on a dense
// screen or on paper the labels grow with the scale, and so must the cells.
func (s *GanttTimescale) rung(x0, x1 int) ganttRung {
	ppd := s.PixelsPerDay
	if iv := s.Tick; iv.Count > 0 {
		r := ganttRung{iv.Unit, iv.Count}
		if cells := float64(x1-x0) / r.cellPx(ppd); cells <= ganttMaxCells {
			return r
		}
	}
	if !s.adaptive() {
		switch ppd := ppd / render.UIScale(); {
		case ppd >= 40:
			return ganttRung{GanttUnitDay, 1}
		case ppd >= 8:
			return ganttRung{GanttUnitWeek, 1}
		case ppd >= 0.8:
			return ganttRung{GanttUnitMonth, 1}
		default:
			return ganttRung{GanttUnitYear, 1}
		}
	}
	for _, r := range ganttAdaptiveRungs {
		if !s.SubDay && r.unit < GanttUnitDay {
			continue
		}
		if r.cellPx(ppd) >= float64(s.labelRoom(r)) {
			return s.withDayNumbers(r, x0, x1)
		}
	}
	return ganttAdaptiveRungs[len(ganttAdaptiveRungs)-1]
}

// ganttDayNumberSteps are the day counts a header with narrow cells may put
// between two day numbers, the nearest first.
var ganttDayNumberSteps = []int{2, 5, 7}

// ganttDayNumberMinLabels is the fewest labels a window must show for its
// cells to stand; under it a month or two of days is read by its day numbers.
const ganttDayNumberMinLabels = 3

// withDayNumbers keeps r, the rung the label room gave a chart that fixed no
// interval, unless r is week cells or larger that would paint fewer than
// ganttDayNumberMinLabels labels in the window [x0, x1): the labels of its days
// were too wide, and the lower header would show a month name and next to no
// date. It returns cells of every second, fifth or seventh day, the nearest
// whose number fits (the number alone, see cellLabel), or r when none does. A
// chart that writes its labels itself (TickLabel) keeps them.
func (s *GanttTimescale) withDayNumbers(r ganttRung, x0, x1 int) ganttRung {
	if r.unit < GanttUnitWeek || s.TickLabel != nil {
		return r
	}
	if s.paintedCells(r, x0, x1) >= ganttDayNumberMinLabels {
		return r
	}
	for _, n := range ganttDayNumberSteps {
		if c := (ganttRung{GanttUnitDay, n}); c.cellPx(s.PixelsPerDay) >= float64(s.numberRoom()) {
			return c
		}
	}
	return r
}

// paintedCells counts the cells of r that start in [x0, x1) with room for
// their label in the part of them the window shows: the labels the header
// would paint.
func (s *GanttTimescale) paintedCells(r ganttRung, x0, x1 int) int {
	room := s.labelRoom(r)
	n := 0
	cur := ganttRungStart(s.wallFor(x0), r, s.weekStart())
	for i := 0; i < 1024; i++ {
		end := ganttRungEnd(cur, r)
		cx := s.xForWall(cur)
		if cx >= x1 {
			break
		}
		if cx >= x0 && min(s.xForWall(end), x1)-cx >= room {
			n++
		}
		cur = end
	}
	return n
}

// numberRoom is the width a cell needs for a day number alone.
func (s *GanttTimescale) numberRoom() int {
	return render.MeasureUITextWidthSmall("27") + 2*ganttLabelPad()
}

// weekStart is the day week cells begin on: WeekStartsOn, else Monday.
func (s *GanttTimescale) weekStart() time.Weekday {
	if s.WeekStartsOn != nil {
		return *s.WeekStartsOn
	}
	return time.Monday
}

// ganttMaxCells caps the cells one header window may need, which is also the
// loop bound.
const ganttMaxCells = 600

// labelRoom is the width a cell of rung r needs for its widest label.
func (s *GanttTimescale) labelRoom(r ganttRung) int {
	// A Wednesday in September is about as wide as any day or month gets.
	sample := time.Date(2023, time.September, 27, 22, 38, 0, 0, time.UTC)
	return render.MeasureUITextWidthSmall(s.lowerLabel(sample, r.unit)) + 2*ganttLabelPad()
}

// cellLabel is the label of the cell of rung r starting at t: lowerLabel, but
// the day's number alone for the multi-day cells withDayNumbers picks, when the
// chart's own label would not fit them. A fixed interval keeps its labels.
func (s *GanttTimescale) cellLabel(t time.Time, r ganttRung) string {
	if s.Tick.Count <= 0 && r.unit == GanttUnitDay && r.step > 1 && r.cellPx(s.PixelsPerDay) < float64(s.labelRoom(r)) {
		return t.Format("2")
	}
	return s.lowerLabel(t, r.unit)
}

func (s *GanttTimescale) lowerLabel(t time.Time, u GanttUnit) string {
	if s.TickLabel != nil {
		return s.TickLabel(t)
	}
	if s.TickFormat != "" {
		return t.Format(s.TickFormat)
	}
	switch u {
	case GanttUnitMinute, GanttUnitHour:
		return t.Format("15:04")
	case GanttUnitMonth:
		return t.Format("Jan")
	case GanttUnitYear:
		return t.Format("2006")
	default:
		return t.Format("1/2")
	}
}

// ganttGroup names the upper-tier group a cell belongs to.
func (s *GanttTimescale) ganttGroup(t time.Time, r ganttRung) (key, label string) {
	u := r.unit
	if u == GanttUnitMonth && r.step > 1 {
		// Cells of a quarter or more are grouped by the year, not the quarter.
		u = GanttUnitYear
		if !s.adaptive() {
			u = GanttUnitMonth
		}
	}
	switch u {
	case GanttUnitMinute, GanttUnitHour:
		return t.Format("2006-01-02"), t.Format("Mon Jan 2, 2006")
	case GanttUnitDay, GanttUnitWeek:
		return t.Format("2006-01"), t.Format("January")
	case GanttUnitMonth:
		q := (int(t.Month())-1)/3 + 1
		return t.Format("2006") + string(rune('0'+q)), "Q" + string(rune('0'+q)) + " " + t.Format("2006")
	default:
		if s.adaptive() && r.unit == GanttUnitYear {
			decade := t.Year() / 10 * 10
			return time.Date(decade, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006"), time.Date(decade, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006") + "s"
		}
		return t.Format("2006"), t.Format("2006")
	}
}

// ganttRungStart floors w (a wall-clock reading, see ganttWall) to the start
// of its cell: cells restart at the next larger unit's boundary.
func ganttRungStart(w time.Time, r ganttRung, weekStart time.Weekday) time.Time {
	y, mo, d := w.Date()
	n := r.step
	if n < 1 {
		n = 1
	}
	switch r.unit {
	case GanttUnitMinute:
		return time.Date(y, mo, d, w.Hour(), w.Minute()/n*n, 0, 0, time.UTC)
	case GanttUnitHour:
		return time.Date(y, mo, d, w.Hour()/n*n, 0, 0, 0, time.UTC)
	case GanttUnitDay:
		return time.Date(y, mo, 1+(d-1)/n*n, 0, 0, 0, 0, time.UTC)
	case GanttUnitWeek:
		// 1970-01-01 is a Thursday, so counting whole weeks from the first
		// weekStart after it starts every week on that day. (Not Duration
		// arithmetic: it saturates past 292 years.)
		day := time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
		days := int(floorDiv(day.Unix(), 86400)) - (int(weekStart)-int(time.Thursday)+7)%7
		span := 7 * n
		return day.AddDate(0, 0, -(((days % span) + span) % span))
	case GanttUnitMonth:
		return time.Date(y, time.Month(1+(int(mo)-1)/n*n), 1, 0, 0, 0, 0, time.UTC)
	default:
		return time.Date(y/n*n, 1, 1, 0, 0, 0, 0, time.UTC)
	}
}

// ganttRungEnd is the exclusive end of the cell starting at cur.
func ganttRungEnd(cur time.Time, r ganttRung) time.Time {
	n := r.step
	if n < 1 {
		n = 1
	}
	y, mo, d := cur.Date()
	switch r.unit {
	case GanttUnitMinute:
		return minTime(cur.Add(time.Duration(n)*time.Minute), time.Date(y, mo, d, cur.Hour()+1, 0, 0, 0, time.UTC))
	case GanttUnitHour:
		return minTime(cur.Add(time.Duration(n)*time.Hour), time.Date(y, mo, d+1, 0, 0, 0, 0, time.UTC))
	case GanttUnitDay:
		return minTime(time.Date(y, mo, d+n, 0, 0, 0, 0, time.UTC), time.Date(y, mo+1, 1, 0, 0, 0, 0, time.UTC))
	case GanttUnitWeek:
		return cur.AddDate(0, 0, 7*n)
	case GanttUnitMonth:
		return minTime(time.Date(y, mo+time.Month(n), 1, 0, 0, 0, 0, time.UTC), time.Date(y+1, 1, 1, 0, 0, 0, 0, time.UTC))
	default:
		return time.Date(y+n, 1, 1, 0, 0, 0, 0, time.UTC)
	}
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// HeaderTiers returns the (upper, lower) header cells covering the pixel
// window [x0, x1). The lower tier picks its cells from the zoom (or the Tick
// interval): minutes and hours when SubDay is on and they fit, else day, week,
// month and year cells; the upper tier groups them into days, months, quarters
// or years. Both derive from Origin, so caller scroll offsets apply by passing
// the scrolled window. Cells follow the wall clock, so a zone's clock change
// never makes one a different width.
func (s *GanttTimescale) HeaderTiers(x0, x1 int) (upper, lower []GanttTick) {
	if s == nil || x1 <= x0 || s.PixelsPerDay <= 0 {
		return nil, nil
	}
	r := s.rung(x0, x1)
	cur := ganttRungStart(s.wallFor(x0), r, s.weekStart())
	var lastKey string
	var ux, uw int
	ulabel := ""
	for i := 0; i < 1024; i++ {
		end := ganttRungEnd(cur, r)
		cx := s.xForWall(cur)
		cw := s.xForWall(end) - cx
		if cw <= 0 {
			cw = 1
		}
		if cx >= x1 {
			break
		}
		if cx+cw > x0 {
			major := r.unit == GanttUnitDay && cur.Day() == 1 ||
				r.unit == GanttUnitHour && cur.Hour() == 0 ||
				r.unit == GanttUnitMinute && cur.Minute() == 0
			lower = append(lower, GanttTick{X: cx, W: cw, Label: s.cellLabel(cur, r), Major: major})
			key, label := s.ganttGroup(cur, r)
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
