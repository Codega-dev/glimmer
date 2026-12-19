package inputs

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

// TestGanttNarrowDayNumbers: a month of days drawn narrow, with day labels too
// wide for the cells, still has dates to read: at least three labels in the
// lower tier, none over another.
func TestGanttNarrowDayNumbers(t *testing.T) {
	origin := ganttDayAt(2025, 3, 1)
	formats := []string{"", "Mon 02", "Monday 2 January", "2006-01-02"}
	for _, format := range formats {
		for _, width := range []int{150, 300, 500, 900} {
			t.Run(fmt.Sprintf("%q at %d px", format, width), func(t *testing.T) {
				s := NewGanttTimescale(origin, float64(width)/31)
				s.SubDay, s.TickFormat = true, format
				_, lower := s.HeaderTiers(0, width)
				rects, _ := ganttPaintedLabels(lower, width, false)
				if len(rects) < 3 {
					t.Fatalf("%d labels in the lower tier, want at least 3: %v", len(rects), lower)
				}
				for i := 1; i < len(rects); i++ {
					if rects[i][0] < rects[i-1][1] {
						t.Fatalf("labels overlap: %v then %v", rects[i-1], rects[i])
					}
				}
			})
		}
	}

	t.Run("the numbers are the days' own", func(t *testing.T) {
		s := NewGanttTimescale(origin, 150.0/31)
		s.TickFormat = "Monday 2 January"
		_, lower := s.HeaderTiers(0, 150)
		for _, c := range lower {
			day := origin.AddDate(0, 0, int(float64(c.X)/s.PixelsPerDay+0.5))
			if want := fmt.Sprint(day.Day()); c.Label != want {
				t.Errorf("cell at %d px is labelled %q, want %q", c.X, c.Label, want)
			}
		}
	})

	t.Run("labels that fit, and a fixed interval, stay", func(t *testing.T) {
		s := NewGanttTimescale(origin, 900.0/31)
		s.TickFormat = "Mon 02"
		_, lower := s.HeaderTiers(0, 900)
		if lower[0].Label != "Sat 01" {
			t.Errorf("a label that fits was changed to %q", lower[0].Label)
		}
		f := NewGanttTimescale(origin, 150.0/31)
		f.TickFormat, f.Tick = "Monday 2 January", GanttInterval{Count: 1, Unit: GanttUnitDay}
		_, lower = f.HeaderTiers(0, 150)
		if len(lower) == 0 || lower[0].Label != "Saturday 1 March" {
			t.Errorf("a fixed interval changed its label: %v", lower)
		}
	})

	t.Run("a longer range keeps its month cells", func(t *testing.T) {
		s := NewGanttTimescale(origin, 300.0/200)
		s.TickFormat = "Monday 2 January"
		_, lower := s.HeaderTiers(0, 300)
		for _, c := range lower {
			if c.W < 30 {
				t.Errorf("cell %v is narrower than a month", c)
			}
		}
	})
}

// TestGanttHeaderFollowsTheUIScale: a chart drawn larger in every respect, as on a
// dense screen or on paper, picks the cells it has at scale 1, so its labels still fit.
func TestGanttHeaderFollowsTheUIScale(t *testing.T) {
	t.Cleanup(func() { render.SetUIScale(1) })
	for _, ppd := range []float64{0.5, 3, 16, 39, 41, 90} {
		var want []string
		for _, scale := range []float64{1, 2, 3} {
			render.SetUIScale(scale)
			s := NewGanttTimescale(time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC), ppd*scale)
			_, lower := s.HeaderTiers(0, int(ppd*scale*27))
			var got []string
			for _, c := range lower {
				got = append(got, c.Label)
			}
			if scale == 1 {
				want = got
			} else if !slices.Equal(got, want) {
				t.Errorf("%v px a day at scale %v: cells %v, want %v", ppd, scale, got, want)
			}
		}
	}
}
