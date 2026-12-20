package inputs

import (
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestGanttExclusionRules(t *testing.T) {
	mon := ganttDayAt(2024, 6, 3)
	day := func(n int) time.Time { return mon.AddDate(0, 0, n) }
	cases := []struct {
		name string
		ex   *GanttExclusion
		want []bool // Monday .. Sunday
	}{
		{"weekends", &GanttExclusion{Weekends: true}, []bool{false, false, false, false, false, true, true}},
		{"weekend of Friday and Saturday", &GanttExclusion{Weekends: true, WeekendDays: []time.Weekday{time.Friday, time.Saturday}}, []bool{false, false, false, false, true, true, false}},
		{"weekdays", &GanttExclusion{Weekdays: []time.Weekday{time.Monday, time.Wednesday}}, []bool{true, false, true, false, false, false, false}},
		{"dates ignore the time of day", &GanttExclusion{Dates: []time.Time{day(2).Add(15 * time.Hour)}}, []bool{false, false, true, false, false, false, false}},
		{"rule", &GanttExclusion{Rule: func(d time.Time) bool { return d.Day() == 5 || d.Day() == 6 }}, []bool{false, false, true, true, false, false, false}},
		{"nothing", &GanttExclusion{}, make([]bool, 7)},
	}
	for _, c := range cases {
		for i, want := range c.want {
			if got := c.ex.Excludes(day(i)); got != want {
				t.Errorf("%s: %v excluded = %v, want %v", c.name, day(i).Weekday(), got, want)
			}
		}
	}
	var none *GanttExclusion
	if none.Excludes(mon) {
		t.Error("a nil exclusion excluded a day")
	}
	// The rule is handed midnight in the scale's zone, never a time of day.
	ny := ganttZone(t, "America/New_York")
	var seen time.Time
	(&GanttExclusion{Rule: func(d time.Time) bool { seen = d; return false }}).Excludes(ganttAtTime(ny, 2024, 6, 5, 17, 45))
	if seen.Hour() != 0 || seen.Minute() != 0 || seen.Location() != ny {
		t.Errorf("rule got %v, want 00:00 in New York", seen)
	}
}

func TestGanttExcludedSpansMergeAdjacentDays(t *testing.T) {
	s := NewGanttTimescale(ganttDayAt(2024, 6, 3), 40) // a Monday
	s.Exclude = &GanttExclusion{Weekends: true}
	spans := s.ExcludedSpans(0, 14*40)
	want := []GanttSpan{{X: 5 * 40, W: 80}, {X: 12 * 40, W: 80}}
	if len(spans) != 2 || spans[0] != want[0] || spans[1] != want[1] {
		t.Fatalf("spans = %v, want %v", spans, want)
	}
	// A window that starts inside a band still reports the whole band.
	if got := s.ExcludedSpans(5*40+20, 7*40); len(got) != 1 || got[0] != want[0] {
		t.Errorf("window inside a band = %v", got)
	}
	// A band that runs off the window's end ends at the day's edge.
	if got := s.ExcludedSpans(0, 6*40+10); len(got) != 1 || got[0].W != 80 {
		t.Errorf("window ending inside a band = %v", got)
	}
	s.Exclude = nil
	if s.ExcludedSpans(0, 560) != nil {
		t.Error("a scale with no exclusion shaded something")
	}
}

func TestGanttExcludedSpansFollowTheClockAcrossZoneChanges(t *testing.T) {
	ny := ganttZone(t, "America/New_York")
	s := NewGanttTimescale(ganttAtTime(ny, 2024, 3, 8, 0, 0), 40) // Friday before the spring change
	s.Exclude = &GanttExclusion{Weekends: true}
	spans := s.ExcludedSpans(0, 5*40)
	if len(spans) != 1 || spans[0] != (GanttSpan{X: 40, W: 80}) {
		t.Errorf("weekend over the clock change = %v, want one band 2 days wide from day 1", spans)
	}
}

func TestGanttExcludedDaysAreShadedBehindBars(t *testing.T) {
	setGanttTestTheme(t)
	scale := ganttTestScale() // 40 ppd from Saturday 6/1
	scale.Exclude = &GanttExclusion{Weekends: true, Fill: theme.LiteralColor(ganttBandInk)}
	b := NewGanttBar("b", scale)
	b.Kind, b.Scheduled = GanttBarTask, true
	b.Start, b.End = ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 5)
	b.Layout(render.Rect{X: 100, Y: 0, W: 600, H: 40})
	s := canvas.NewCPUSurface(800, 40)
	b.Draw(s)
	img := s.Image()
	at := func(day, y int) bool {
		r, g, bl, a := img.At(100+day*40+20, y).RGBA()
		return a != 0 && r>>8 == uint32(ganttBandInk.R) && g>>8 == uint32(ganttBandInk.G) && bl>>8 == uint32(ganttBandInk.B)
	}
	// Saturday 6/1 and Sunday 6/2 are days 0 and 1; the next weekend 6/8 and 6/9 are days 7 and 8.
	for day, want := range map[int]bool{0: true, 1: true, 2: false, 4: false, 7: true, 8: true, 9: false} {
		if got := at(day, 2); got != want {
			t.Errorf("day %d shaded = %v, want %v", day, got, want)
		}
	}
	// The band runs the cell's full height, and the bar paints over it.
	if !at(0, 38) {
		t.Error("the band stops short of the bottom of the cell")
	}
	if at(3, 20) {
		t.Error("a weekday under the bar is shaded")
	}
	if a, b := img.At(100+2*40+10, 20), img.At(100+2*40+10, 2); a == b {
		t.Error("the bar paints no differently from the empty weekday around it")
	}
}

func TestGanttExcludedNothingPaintsNothingExtra(t *testing.T) {
	setGanttTestTheme(t)
	draw := func(ex *GanttExclusion) string {
		scale := ganttTestScale()
		scale.Exclude = ex
		b := NewGanttBar("b", scale)
		b.Kind, b.Scheduled, b.Start, b.End = GanttBarTask, true, ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 5)
		b.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 40})
		s := canvas.NewCPUSurface(600, 40)
		b.Draw(s)
		return ganttPixelHash(s)
	}
	if draw(nil) != draw(&GanttExclusion{}) {
		t.Error("an exclusion naming no day changed the picture")
	}
	if draw(nil) == draw(&GanttExclusion{Weekends: true}) {
		t.Error("an exclusion naming days changed nothing")
	}
}

var ganttBandInk = color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
