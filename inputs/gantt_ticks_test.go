package inputs

import (
	"fmt"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

// legacyHeaderTiers is the header as it was before sub-day cells and fixed
// intervals: the reference a chart that opts into neither must still match.
func legacyHeaderTiers(s *GanttTimescale, x0, x1 int) (upper, lower []GanttTick) {
	type tier int
	const (
		day tier = iota
		week
		month
		year
	)
	start := func(t time.Time, tr tier) time.Time {
		d := ganttDay(t)
		switch tr {
		case week:
			return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
		case month:
			return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
		case year:
			return time.Date(d.Year(), 1, 1, 0, 0, 0, 0, d.Location())
		}
		return d
	}
	end := func(c time.Time, tr tier) time.Time {
		switch tr {
		case week:
			return c.AddDate(0, 0, 7)
		case month:
			return time.Date(c.Year(), c.Month()+1, 1, 0, 0, 0, 0, c.Location())
		case year:
			return time.Date(c.Year()+1, 1, 1, 0, 0, 0, 0, c.Location())
		}
		return c.AddDate(0, 0, 1)
	}
	label := func(t time.Time, tr tier) string {
		switch tr {
		case month:
			return t.Format("Jan")
		case year:
			return t.Format("2006")
		}
		return t.Format("1/2")
	}
	group := func(t time.Time, tr tier) (string, string) {
		switch tr {
		case day, week:
			return t.Format("2006-01"), t.Format("January")
		case month:
			q := (int(t.Month())-1)/3 + 1
			return t.Format("2006") + string(rune('0'+q)), "Q" + string(rune('0'+q)) + " " + t.Format("2006")
		}
		return t.Format("2006"), t.Format("2006")
	}
	var tr tier
	switch ppd := s.PixelsPerDay; {
	case ppd >= 40:
		tr = day
	case ppd >= 8:
		tr = week
	case ppd >= 0.8:
		tr = month
	default:
		tr = year
	}
	cur := start(s.DateFor(x0), tr)
	var lastKey, ulabel string
	var ux, uw int
	for i := 0; i < 1024; i++ {
		e := end(cur, tr)
		cx := s.XFor(cur)
		cw := s.XFor(e) - cx
		if cw <= 0 {
			cw = 1
		}
		if cx >= x1 {
			break
		}
		if cx+cw > x0 {
			lower = append(lower, GanttTick{X: cx, W: cw, Label: label(cur, tr), Major: cur.Day() == 1 && tr == day})
			key, l := group(cur, tr)
			if key != lastKey {
				if lastKey != "" {
					upper = append(upper, GanttTick{X: ux, W: uw, Label: ulabel, Major: true})
				}
				lastKey, ulabel, ux, uw = key, l, cx, 0
			}
			uw = cx + cw - ux
		}
		cur = e
	}
	if lastKey != "" {
		upper = append(upper, GanttTick{X: ux, W: uw, Label: ulabel, Major: true})
	}
	return upper, lower
}

func TestGanttWholeDayHeaderMatchesTheLegacyHeader(t *testing.T) {
	origins := []time.Time{ganttDayAt(2024, 6, 3), ganttDayAt(2023, 12, 18), ganttDayAt(1999, 2, 27), ganttDayAt(2031, 1, 1)}
	for _, o := range origins {
		for _, ppd := range []float64{0.2, 0.5, 0.79, 0.8, 1.6, 4.9, 7.9, 8, 25.7, 39.9, 40, 80, 333} {
			s := NewGanttTimescale(o, ppd)
			for _, win := range [][2]int{{0, 1200}, {0, 300}, {157, 1043}, {3000, 4500}} {
				gu, gl := s.HeaderTiers(win[0], win[1])
				wu, wl := legacyHeaderTiers(s, win[0], win[1])
				if fmt.Sprint(gu) != fmt.Sprint(wu) || fmt.Sprint(gl) != fmt.Sprint(wl) {
					t.Fatalf("origin %v ppd %v window %v: header differs from the whole-day header\n got  %v / %v\n want %v / %v", o.Format("2006-01-02"), ppd, win, gu, gl, wu, wl)
				}
			}
		}
	}
}

// ganttPaintedLabels is what the header would paint: the labels that fit
// their (visible) cell, as rects from the left edge, the paint rule itself.
func ganttPaintedLabels(ticks []GanttTick, width int, sticky bool) (rects [][2]int, dropped int) {
	for _, t := range ticks {
		x0, x1 := max(t.X, 0), min(t.X+t.W, width)
		if t.X < 0 && !sticky {
			dropped++
			continue
		}
		tw := render.MeasureUITextWidthSmall(t.Label)
		if (GanttTick{W: x1 - x0}).Fits(tw) {
			rects = append(rects, [2]int{x0 + ganttLabelPad(), x0 + ganttLabelPad() + tw})
		} else {
			dropped++
		}
	}
	return rects, dropped
}

func TestGanttHeaderTiersFromHalfAnHourToTenYears(t *testing.T) {
	start := ganttAtTime(time.UTC, 2024, 6, 3, 9, 7)
	ranges := []struct {
		name string
		span time.Duration
	}{
		{"30 minutes", 30 * time.Minute},
		{"2 hours", 2 * time.Hour},
		{"1 day", 24 * time.Hour},
		{"3 days", 72 * time.Hour},
		{"2 weeks", 14 * 24 * time.Hour},
		{"3 months", 91 * 24 * time.Hour},
		{"2 years", 730 * 24 * time.Hour},
		{"10 years", 3652 * 24 * time.Hour},
	}
	for _, width := range []int{300, 800} {
		for _, r := range ranges {
			t.Run(fmt.Sprintf("%s at %d px", r.name, width), func(t *testing.T) {
				s := GanttFitTimescale(start, start.Add(r.span), width)
				upper, lower := s.HeaderTiers(0, width)
				if len(lower) == 0 || len(upper) == 0 {
					t.Fatalf("no header: %d upper %d lower", len(upper), len(lower))
				}
				for i := 1; i < len(lower); i++ {
					if lower[i].X != lower[i-1].X+lower[i-1].W {
						t.Fatalf("cells %d and %d do not meet", i-1, i)
					}
				}
				for i, tiers := range [][]GanttTick{lower, upper} {
					rects, _ := ganttPaintedLabels(tiers, width, i == 1)
					for i := 1; i < len(rects); i++ {
						if rects[i][0] < rects[i-1][1] {
							t.Fatalf("labels overlap: %v then %v", rects[i-1], rects[i])
						}
					}
				}
				// The choice of cell is the point: most of the lower labels must fit.
				rects, dropped := ganttPaintedLabels(lower, width, false)
				if len(rects) == 0 || dropped > len(lower)/3+1 {
					t.Errorf("%d of %d lower labels dropped: the cells are too fine (%q ...)", dropped, len(lower), lower[0].Label)
				}
				if rects, _ := ganttPaintedLabels(upper, width, true); len(rects) == 0 {
					t.Errorf("no upper label fits: %v", upper)
				}
			})
		}
	}
}

func TestGanttHeaderHoursAndMinutesOnlyWhenTheChartHasTime(t *testing.T) {
	// The same zoom, one chart whole-day and one sub-day: only the second gets
	// hour cells.
	whole := NewGanttTimescale(ganttDayAt(2024, 6, 3), 1500)
	_, lower := whole.HeaderTiers(0, 1500)
	if len(lower) != 1 || lower[0].Label != "6/3" {
		t.Errorf("whole-day cells at 1500 ppd = %v, want one day cell", lower)
	}
	timed := NewGanttTimescale(ganttDayAt(2024, 6, 3), 1500)
	timed.SubDay = true
	_, lower = timed.HeaderTiers(0, 1500)
	if len(lower) != 24 || lower[1].Label != "01:00" {
		t.Errorf("sub-day cells at 1500 ppd = %v, want 24 hours", lower)
	}
}

func TestGanttFixedTickInterval(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
	s.Tick = GanttInterval{Count: 2, Unit: GanttUnitDay}
	_, lower := s.HeaderTiers(0, 40*8)
	want := []string{"6/1", "6/3", "6/5", "6/7"}
	if len(lower) != len(want) {
		t.Fatalf("every 2 days over 8 days = %v", lower)
	}
	for i, l := range lower {
		if l.Label != want[i] || l.W != 80 {
			t.Errorf("cell %d = %+v, want %s 80 px wide", i, l, want[i])
		}
	}

	// Every 5 hours restarts at midnight, as a calendar does.
	h := NewGanttTimescale(ganttDayAt(2024, 6, 1), 240)
	h.SubDay = true
	h.Tick = GanttInterval{Count: 5, Unit: GanttUnitHour}
	_, lower = h.HeaderTiers(0, 480)
	var labels []string
	for _, l := range lower {
		labels = append(labels, l.Label)
	}
	if got := fmt.Sprint(labels); got != "[00:00 05:00 10:00 15:00 20:00 00:00 05:00 10:00 15:00 20:00]" {
		t.Errorf("every 5 hours = %s", got)
	}
	if last := lower[4]; last.W != 40 {
		t.Errorf("the 20:00 cell runs to midnight, 4 hours = 40 px, got %d", last.W)
	}

	// Weeks start on Monday.
	w := NewGanttTimescale(ganttDayAt(2024, 6, 5), 20) // a Wednesday
	w.Tick = GanttInterval{Count: 1, Unit: GanttUnitWeek}
	_, lower = w.HeaderTiers(0, 100)
	if lower[0].Label != "6/3" || ganttDayAt(2024, 6, 3).Weekday() != time.Monday {
		t.Errorf("first week cell = %q, want the Monday 6/3", lower[0].Label)
	}

	// An interval that would need more than a screenful of cells is ignored.
	f := GanttFitTimescale(ganttDayAt(2024, 1, 1), ganttDayAt(2034, 1, 1), 800)
	f.Tick = GanttInterval{Count: 1, Unit: GanttUnitMinute}
	if _, lower := f.HeaderTiers(0, 800); len(lower) == 0 || len(lower) > ganttMaxCells {
		t.Errorf("a one-minute tick over ten years gave %d cells", len(lower))
	}
}

func TestGanttTickFormat(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 3), 80)
	s.TickFormat = "Mon 02"
	_, lower := s.HeaderTiers(0, 160)
	if lower[0].Label != "Mon 03" || lower[1].Label != "Tue 04" {
		t.Errorf("formatted labels = %v", lower)
	}
	// A wider format moves the header to wider cells instead of crowding.
	s = NewGanttTimescale(ganttDayAt(2024, 6, 3), 50)
	s.TickFormat = "Monday, January 2"
	_, lower = s.HeaderTiers(0, 800)
	rects, dropped := ganttPaintedLabels(lower, 800, false)
	if dropped != 0 || len(rects) == 0 {
		t.Errorf("a long format dropped %d of %d labels; the cells should have widened", dropped, len(lower))
	}
}

func TestGanttWeekCellsStartOnMonday(t *testing.T) {
	for _, d := range []time.Time{ganttDayAt(2026, 5, 31), ganttDayAt(2026, 6, 1), ganttDayAt(2026, 6, 6), ganttDayAt(1969, 12, 31), ganttDayAt(1600, 3, 1), ganttDayAt(2200, 8, 8)} {
		got := ganttRungStart(d, ganttRung{GanttUnitWeek, 1}, time.Monday)
		if got.Weekday() != time.Monday || got.After(d) || d.Sub(got) >= 7*24*time.Hour {
			t.Errorf("week cell of %v starts %v (%v)", d.Format("2006-01-02"), got.Format("2006-01-02"), got.Weekday())
		}
	}
}
