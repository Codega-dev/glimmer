package inputs

import (
	"fmt"
	"testing"
	"time"
	_ "time/tzdata" // the zone tests must not depend on the host's zoneinfo

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

func ganttAtTime(loc *time.Location, y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, loc)
}

func ganttZone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("zone %s: %v", name, err)
	}
	return loc
}

func TestGanttFractionalDaysPosition(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 3), 240)
	got := s.XFor(ganttAtTime(time.UTC, 2024, 6, 3, 9, 30))
	if want := int(9.5 / 24 * 240); got != want {
		t.Errorf("09:30 at 240 ppd = %d, want %d", got, want)
	}
	if w := s.WidthFor(ganttAtTime(time.UTC, 2024, 6, 3, 9, 0), ganttAtTime(time.UTC, 2024, 6, 3, 12, 0)); w != 30 {
		t.Errorf("three hours at 240 ppd = %d px, want 30", w)
	}
	if d := s.DateFor(s.XFor(ganttAtTime(time.UTC, 2024, 6, 3, 18, 0))); d.Hour() != 18 {
		t.Errorf("DateFor round trip = %v, want 18:00", d)
	}
}

// A zone that changes its clock inside the range must move no bar: positions
// follow the clock the caller reads, not the elapsed time between readings.
func TestGanttZoneChangesMoveNoBar(t *testing.T) {
	ny := ganttZone(t, "America/New_York")
	cases := []struct {
		name string
		// a day whose clock skips an hour (spring) or repeats one (autumn)
		day time.Time
	}{
		{"spring forward", ganttAtTime(ny, 2024, 3, 10, 0, 0)},
		{"fall back", ganttAtTime(ny, 2024, 11, 3, 0, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			const ppd = 240.0
			local := NewGanttTimescale(c.day, ppd)
			utc := NewGanttTimescale(time.Date(c.day.Year(), c.day.Month(), c.day.Day(), 0, 0, 0, 0, time.UTC), ppd)
			for h := 0; h <= 24; h++ {
				lt := time.Date(c.day.Year(), c.day.Month(), c.day.Day(), h, 15, 0, 0, ny)
				ut := time.Date(c.day.Year(), c.day.Month(), c.day.Day(), h, 15, 0, 0, time.UTC)
				if lt.Hour() != h%24 {
					continue // the hour the zone skips: the caller cannot name it
				}
				if a, b := local.XFor(lt), utc.XFor(ut); a != b {
					t.Errorf("%02d:15 sits at %d in %s and %d in UTC", h, a, ny, b)
				}
			}
			// A calendar day is one day wide, however long the zone made it.
			if w := local.WidthFor(c.day, c.day.AddDate(0, 0, 1)); w != int(ppd) {
				t.Errorf("the day is %d px wide, want %d", w, int(ppd))
			}
			// The same picture, bar for bar.
			draw := func(sc *GanttTimescale, loc *time.Location) string {
				b := NewGanttBar("b", sc)
				b.Kind, b.Scheduled = GanttBarTask, true
				b.Start = time.Date(c.day.Year(), c.day.Month(), c.day.Day(), 1, 0, 0, 0, loc)
				b.End = time.Date(c.day.Year(), c.day.Month(), c.day.Day(), 4, 0, 0, 0, loc)
				b.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 40})
				s := canvas.NewCPUSurface(400, 40)
				setGanttTestTheme(t)
				b.Draw(s)
				return ganttPixelHash(s)
			}
			if a, b := draw(local, ny), draw(utc, time.UTC); a != b {
				t.Errorf("a bar across the clock change draws differently from the same hours in UTC")
			}
			// The header walks the clock too: every hour cell is as wide as the next.
			local.SubDay = true
			_, lower := local.HeaderTiers(0, int(ppd))
			for i := 1; i < len(lower); i++ {
				if lower[i].W != lower[0].W {
					t.Fatalf("cell %d is %d px wide, cell 0 %d: the header followed elapsed time", i, lower[i].W, lower[0].W)
				}
			}
		})
	}
}

func TestGanttZoneDoesNotMoveWholeDayBars(t *testing.T) {
	ny := ganttZone(t, "America/New_York")
	s := NewGanttTimescale(ganttAtTime(ny, 2024, 3, 1, 0, 0), 40)
	for day := 1; day < 28; day++ {
		if got, want := s.XFor(ganttAtTime(ny, 2024, 3, day, 0, 0)), (day-1)*40; got != want {
			t.Fatalf("March %d at %d px, want %d", day, got, want)
		}
	}
}

func TestGanttFitTimescaleNeedsNoClock(t *testing.T) {
	start := ganttAtTime(time.UTC, 2024, 6, 3, 9, 0)
	if !ganttSameUnderAnyClock(func() string {
		s := GanttFitTimescale(start, start.Add(3*time.Hour), 600)
		u, l := s.HeaderTiers(0, 600)
		return fmt.Sprint(s.Origin, s.PixelsPerDay, u, l, GanttFitTimescale(start, start, 600).Origin)
	}) {
		t.Error("the fitted scale depends on the clock")
	}
	s := GanttFitTimescale(start, start.Add(3*time.Hour), 600)
	if !s.SubDay || s.PixelsPerDay <= 0 {
		t.Fatalf("fit scale = %+v", s)
	}
	if x0, x1 := s.XFor(start), s.XFor(start.Add(3*time.Hour)); x0 < 0 || x1 > 600 || x1-x0 < 500 {
		t.Errorf("3 hours span [%d, %d] of 600", x0, x1)
	}
	empty := GanttFitTimescale(start, start, 600)
	if empty.PixelsPerDay <= 0 || !empty.Origin.Equal(start) {
		t.Errorf("empty range scale = %+v", empty)
	}
}

func TestGanttDurationAndSpanTextShowTimesOnlyWhenPresent(t *testing.T) {
	d := ganttDayAt(2024, 6, 3)
	if got := GanttDurationText(d, d.AddDate(0, 0, 10)); got != "10 days" {
		t.Errorf("whole days = %q", got)
	}
	nine := d.Add(9 * time.Hour)
	cases := []struct {
		start, end time.Time
		dur, span  string
	}{
		{nine, nine.Add(3 * time.Hour), "3 hours", "Jun 3, 2024 09:00 – 12:00"},
		{nine, nine.Add(90 * time.Minute), "1 hour 30 minutes", "Jun 3, 2024 09:00 – 10:30"},
		{nine, nine.Add(30 * time.Hour), "1 day 6 hours", "Jun 3, 2024 09:00 – Jun 4, 2024 15:00"},
		{nine, nine, "0 minutes", "Jun 3, 2024 09:00"},
		{d, d.AddDate(0, 0, 10), "10 days", "Jun 3, 2024 – Jun 13, 2024"},
		{d, d, "0 days", "Jun 3, 2024"},
	}
	for _, c := range cases {
		if got := GanttDurationText(c.start, c.end); got != c.dur {
			t.Errorf("duration %v..%v = %q, want %q", c.start, c.end, got, c.dur)
		}
		if got := GanttSpanText(c.start, c.end); got != c.span {
			t.Errorf("span %v..%v = %q, want %q", c.start, c.end, got, c.span)
		}
	}
	if got := GanttTipText("Design", d, d.AddDate(0, 0, 7)); got != "Design: Jun 3, 2024 – Jun 10, 2024" {
		t.Errorf("tip = %q", got)
	}
	rec := map[string]any{GanttRecordStart: nine, GanttRecordEnd: nine.Add(2 * time.Hour)}
	if got := GanttDurationDays(rec); got != "2 hours" {
		t.Errorf("a two-hour task shows %q in the Duration column", got)
	}
	if got := ganttDateCell(nine); got != "6/3/2024 09:00" {
		t.Errorf("date cell = %q", got)
	}
	if got := ganttDateCell(d); got != "6/3/2024" {
		t.Errorf("a whole-day date cell = %q, want the date alone", got)
	}
}

func TestGanttBarTipAndLabelsFollowTheTask(t *testing.T) {
	setGanttTestTheme(t)
	day := ganttDayAt(2024, 6, 3)
	build := func(start, end time.Time, labels GanttBarLabels) *GanttBar {
		tt := NewTree("tips")
		tt.TimelineScale = NewGanttTimescale(day, 80)
		tt.TimelineCol = 0
		tt.GanttOverlay = &GanttOverlayConfig{Tips: true, Labels: labels}
		return GanttCellFor(tt, &TreeNode{Label: "Task", Record: map[string]any{GanttRecordStart: start, GanttRecordEnd: end}}).(*GanttBar)
	}
	timed := build(day.Add(9*time.Hour), day.Add(11*time.Hour+30*time.Minute), GanttLabelTimes)
	if timed.Tip() != "Task: Jun 3, 2024 09:00 – 11:30" {
		t.Errorf("timed tip = %q", timed.Tip())
	}
	if timed.LabelText != "09:00 – 11:30" || !timed.LabelOutside {
		t.Errorf("timed label = %q outside=%v", timed.LabelText, timed.LabelOutside)
	}
	whole := build(day, day.AddDate(0, 0, 4), GanttLabelTimes)
	if whole.Tip() != "Task: Jun 3, 2024 – Jun 7, 2024" {
		t.Errorf("whole-day tip = %q: a time of day appeared", whole.Tip())
	}
	if whole.LabelText != "" {
		t.Errorf("whole-day task labelled %q in times mode, want nothing", whole.LabelText)
	}
	if n := build(day, day.AddDate(0, 0, 4), GanttLabelName); n.LabelText != "Task" {
		t.Errorf("name label = %q", n.LabelText)
	}
	if n := build(day, day.AddDate(0, 0, 4), GanttLabelNone); n.LabelText != "" {
		t.Errorf("none label = %q", n.LabelText)
	}
	if len(whole.Children()) != 1 {
		t.Errorf("a bar with a tip has %d children, want just the tooltip", len(whole.Children()))
	}
	whole.SetTip("")
	if whole.Tip() != "" || len(whole.Children()) != 0 {
		t.Error("clearing the tip left a child behind")
	}
}
