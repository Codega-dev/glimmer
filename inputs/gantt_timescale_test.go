package inputs

import (
	"testing"
	"time"
)

func ganttDayAt(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestGanttZoomPixelsMonotonic(t *testing.T) {
	zooms := []GanttZoom{GanttZoomYear, GanttZoomQuarter, GanttZoomMonth, GanttZoomWeek, GanttZoomDay}
	last := -1.0
	for _, z := range zooms {
		got := GanttZoomPixels(z)
		if got <= 0 {
			t.Fatalf("GanttZoomPixels(%d) = %v, want > 0", z, got)
		}
		if got <= last {
			t.Fatalf("zoom rungs not increasing: %v after %v", got, last)
		}
		last = got
	}
}

func TestGanttTimescaleXForDateForRoundTrip(t *testing.T) {
	origin := ganttDayAt(2024, 6, 3)
	s := NewGanttTimescale(origin, 80)
	for _, d := range []time.Time{
		origin,
		origin.AddDate(0, 0, 10),
		origin.Add(18 * time.Hour),
	} {
		back := s.DateFor(s.XFor(d))
		if back.Sub(d) > time.Hour || d.Sub(back) > time.Hour {
			t.Errorf("round trip %v -> %d -> %v drifts over an hour", d, s.XFor(d), back)
		}
	}
	if got := s.XFor(origin.AddDate(0, 0, 1)) - s.XFor(origin); got != 80 {
		t.Errorf("one day spans %d px at 80ppd, want 80", got)
	}
}

func TestGanttTimescaleSnap(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 3), 80)
	mid := ganttDayAt(2024, 6, 5).Add(18 * time.Hour)
	if got := s.Snap(mid); !got.Equal(ganttDayAt(2024, 6, 6)) {
		t.Errorf("day snap of 18:00 = %v, want next midnight", got)
	}
	s.SnapUnit = GanttSnapHour
	s.SnapValue = 6
	got := s.Snap(ganttDayAt(2024, 6, 5).Add(7 * time.Hour))
	if got.Hour() != 6 {
		t.Errorf("6h snap of 07:00 = %v, want 06:00", got)
	}
}

func TestGanttHeaderTiersDayWeek(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 1), 80)
	upper, lower := s.HeaderTiers(0, 80*14)
	if len(lower) != 14 {
		t.Fatalf("day tier over 14 days = %d cells, want 14", len(lower))
	}
	if lower[0].Label != "6/1" || lower[0].X != 0 || lower[0].W != 80 {
		t.Errorf("first day cell = %+v, want {X:0 W:80 Label:6/1}", lower[0])
	}
	if len(upper) == 0 || upper[0].Label != "June" {
		t.Fatalf("upper tier = %+v, want a June group", upper)
	}
	// Contiguity: lower cells tile without gaps.
	for i := 1; i < len(lower); i++ {
		if lower[i].X != lower[i-1].X+lower[i-1].W {
			t.Fatalf("gap between lower cells %d and %d", i-1, i)
		}
	}
}

func TestGanttHeaderTiersMonthYear(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 1, 1), GanttZoomPixels(GanttZoomMonth))
	_, lower := s.HeaderTiers(0, 1200)
	if len(lower) == 0 {
		t.Fatal("month tier produced no cells")
	}
	if lower[0].Label != "Jan" {
		t.Errorf("first month cell label = %q, want Jan", lower[0].Label)
	}
	s = NewGanttTimescale(ganttDayAt(2024, 1, 1), GanttZoomPixels(GanttZoomYear))
	upper, _ := s.HeaderTiers(0, 1200)
	if len(upper) == 0 {
		t.Fatal("year tier produced no upper cells")
	}
}

func TestGanttAutoTimescale(t *testing.T) {
	start := ganttDayAt(2024, 6, 3)
	end := ganttDayAt(2024, 6, 13)
	s := GanttAutoTimescale(start, end, 1000)
	if s.PixelsPerDay <= 0 {
		t.Fatalf("auto ppd = %v, want > 0", s.PixelsPerDay)
	}
	if w := s.WidthFor(start, end); w <= 0 || w >= 1000 {
		t.Errorf("dated span width = %d, want in (0, 1000)", w)
	}
}

func TestGanttTimescaleSnapHourTable(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 5), 80)
	s.SnapUnit = GanttSnapHour
	base := ganttDayAt(2024, 6, 5)
	cases := []struct {
		step int
		in   time.Time
		want int
	}{
		{1, base.Add(7*time.Hour + 30*time.Minute), 8},
		{6, base.Add(7 * time.Hour), 6},
		{12, base.Add(7 * time.Hour), 12},
	}
	for _, c := range cases {
		s.SnapValue = c.step
		got := s.Snap(c.in)
		if got.Hour() != c.want {
			t.Errorf("step %d snap of %v = %d, want %d", c.step, c.in, got.Hour(), c.want)
		}
	}
}
