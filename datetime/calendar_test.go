package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestMain(m *testing.M) {
	// Calendar geometry depends on theme tokens. Install the default
	// (MUI light) theme once for all tests in this package.
	theme.SetTheme(themes.Light())
	m.Run()
}

func TestCalendar_NewDefaults(t *testing.T) {
	c := NewCalendar("cal")
	// Default Views is day-only — Month and Year views are opt-in.
	if len(c.Views) != 1 || c.Views[0] != ViewDay {
		t.Errorf("default Views = %v; want [ViewDay]", c.Views)
	}
	if c.OpenTo != ViewDay {
		t.Errorf("default OpenTo = %v; want ViewDay", c.OpenTo)
	}
	if c.FixedWeekRows != 6 {
		t.Errorf("default FixedWeekRows = %d; want 6", c.FixedWeekRows)
	}
}

func TestCalendar_Layout_SnapsView(t *testing.T) {
	c := NewCalendar("cal")
	c.Views = []CalendarView{ViewDay, ViewMonth} // opt in to month view
	c.OpenTo = ViewMonth
	c.Layout(render.Rect{W: 280, H: 304})
	if c.View() != ViewMonth {
		t.Errorf("View after Layout = %v; want ViewMonth", c.View())
	}
}

func TestCalendar_SetView_StartsAnimation(t *testing.T) {
	c := NewCalendar("cal")
	c.Views = []CalendarView{ViewDay, ViewMonth}
	c.Layout(render.Rect{W: 280, H: 304})
	c.SetView(ViewMonth)
	if !c.animActive {
		t.Error("SetView should start animation")
	}
	if c.animFromView != ViewDay {
		t.Errorf("animFromView = %v; want ViewDay", c.animFromView)
	}
}

func TestCalendar_SetSelected_NormalizesAndDedupes(t *testing.T) {
	c := NewCalendar("cal")
	in := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC)
	c.SetSelected(in, time.Time{}, in) // zero skipped
	sel := c.Selected()
	if len(sel) != 2 {
		t.Errorf("len(Selected) = %d; want 2 (zero skipped)", len(sel))
	}
	for _, s := range sel {
		if s.Hour() != 0 || s.Minute() != 0 {
			t.Errorf("Selected should be midnight; got %v", s)
		}
	}
}

func TestCalendar_SetDisplay_NormalizesToFirstOfMonth(t *testing.T) {
	c := NewCalendar("cal")
	c.SetDisplay(time.Date(2026, time.May, 15, 13, 45, 0, 0, time.UTC))
	d := c.Display()
	if d.Day() != 1 || d.Month() != time.May || d.Year() != 2026 {
		t.Errorf("SetDisplay should snap to 1st of month; got %v", d)
	}
}

func TestCalendar_GridCells_HasOffsetByFirstDayOfWeek(t *testing.T) {
	c := NewCalendar("cal")
	// May 2026: May 1 is a Friday. With Sunday-first (LocaleEnglishUS
	// default), May 1 should land at column 5 of row 0.
	c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
	c.Layout(render.Rect{W: 280, H: 304})
	cells := c.gridCells()
	if len(cells) != 42 { // 6 rows × 7 cols
		t.Fatalf("gridCells length = %d; want 42", len(cells))
	}
	// First in-month cell should be at index where date.Month == May.
	for i, gc := range cells {
		if !gc.outOfMonth {
			if gc.date.Day() != 1 {
				t.Errorf("first in-month cell at i=%d has Day=%d; want 1", i, gc.date.Day())
			}
			break
		}
	}
}

func TestCalendar_GridCells_RespectsConstraints(t *testing.T) {
	c := NewCalendar("cal")
	c.Constraints = Constraints{
		Min: time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC),
	}
	c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
	c.Layout(render.Rect{W: 280, H: 304})
	cells := c.gridCells()
	disabledCount := 0
	for _, gc := range cells {
		if gc.disabled {
			disabledCount++
		}
	}
	if disabledCount == 0 {
		t.Error("constraint Min should disable some cells in May 2026")
	}
}

func TestCalendar_SteppedPrevNext(t *testing.T) {
	c := NewCalendar("cal")
	c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
	c.steppedNext()
	if c.Display().Month() != time.June {
		t.Errorf("steppedNext should advance to June; got %v", c.Display().Month())
	}
	c.steppedPrev()
	c.steppedPrev()
	if c.Display().Month() != time.April {
		t.Errorf("two steppedPrev should land on April; got %v", c.Display().Month())
	}
}

func TestCalendar_SteppedNext_AcrossYearBoundary(t *testing.T) {
	c := NewCalendar("cal")
	c.SetDisplay(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC))
	c.steppedNext()
	d := c.Display()
	if d.Year() != 2027 || d.Month() != time.January {
		t.Errorf("Dec→Jan rollover failed; got %v", d)
	}
}

func TestCalendar_CycleView(t *testing.T) {
	c := NewCalendar("cal")
	// Opt in to all three views so cycle has destinations.
	c.Views = []CalendarView{ViewDay, ViewMonth, ViewYear}
	c.Layout(render.Rect{W: 280, H: 304})
	c.cycleView()
	if c.View() != ViewMonth {
		t.Errorf("cycleView after ViewDay should be ViewMonth; got %v", c.View())
	}
	c.cycleView()
	if c.View() != ViewYear {
		t.Errorf("cycleView after ViewMonth should be ViewYear; got %v", c.View())
	}
	c.cycleView()
	if c.View() != ViewDay {
		t.Errorf("cycleView after ViewYear should wrap to ViewDay; got %v", c.View())
	}
}

func TestCalendar_ViewEnabled(t *testing.T) {
	c := NewCalendar("cal")
	c.Views = []CalendarView{ViewDay, ViewYear}
	if !c.viewEnabled(ViewDay) || !c.viewEnabled(ViewYear) {
		t.Error("Day and Year should be enabled")
	}
	if c.viewEnabled(ViewMonth) {
		t.Error("Month should not be enabled")
	}
}

func TestCalendar_Measure_DependsOnTokens(t *testing.T) {
	c := NewCalendar("cal")
	got := c.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	// 7 cols * 40 = 280, 40 header + 40 DoW + 6*40 day = 320.
	if got.W != 280 {
		t.Errorf("natural W = %d; want 280", got.W)
	}
	if got.H != 320 {
		t.Errorf("natural H = %d; want 320", got.H)
	}
}

func TestCalendar_Measure_WithWeekNumber(t *testing.T) {
	c := NewCalendar("cal")
	c.DisplayWeekNumber = true
	got := c.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	if got.W != 320 { // extra 40 col for Wk
		t.Errorf("natural W with Wk = %d; want 320", got.W)
	}
}

func TestCalendar_Animation_AdvancesAndFinishes(t *testing.T) {
	c := NewCalendar("cal")
	c.Layout(render.Rect{W: 280, H: 304})
	c.SetView(ViewMonth)
	for i := 0; i < 60 && c.animActive; i++ {
		c.Update()
	}
	if c.animActive {
		t.Error("animation should complete within reasonable frames")
	}
	if c.animFrac != 1.0 {
		t.Errorf("animFrac at end = %v; want 1.0", c.animFrac)
	}
}

func TestCalendar_IsSelected(t *testing.T) {
	c := NewCalendar("cal")
	d := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	c.SetSelected(d)
	// Same calendar date but with clock — should still be selected via
	// DateEqual.
	q := time.Date(2026, time.May, 28, 13, 45, 0, 0, time.UTC)
	if !c.isSelected(q) {
		t.Error("isSelected should compare by Y/M/D regardless of clock")
	}
	o := time.Date(2026, time.May, 29, 0, 0, 0, 0, time.UTC)
	if c.isSelected(o) {
		t.Error("isSelected should not match different day")
	}
}

func TestCalendar_HitDay_CornerCases(t *testing.T) {
	c := NewCalendar("cal")
	c.Layout(render.Rect{W: 280, H: 320})
	// Header area should return -1.
	if c.hitDay(render.Point{X: 100, Y: 10}) != -1 {
		t.Error("hit in header should return -1")
	}
	// Out of grid right edge.
	if c.hitDay(render.Point{X: 500, Y: 100}) != -1 {
		t.Error("hit out of right edge should return -1")
	}
	// First grid cell (col 0, row 0 of day grid) at headerH(40) + cell(40) = 80.
	idx := c.hitDay(render.Point{X: 20, Y: 100})
	if idx != 0 {
		t.Errorf("top-left of day grid should be cell 0; got %d", idx)
	}
}

func TestFirstOfMonth(t *testing.T) {
	in := time.Date(2026, time.May, 15, 13, 45, 0, 0, time.UTC)
	got := firstOfMonth(in)
	if got.Day() != 1 || got.Month() != time.May || got.Year() != 2026 {
		t.Errorf("firstOfMonth(%v) = %v; want 2026-05-01", in, got)
	}
}

func TestFirstOfMonth_ZeroFallback(t *testing.T) {
	got := firstOfMonth(time.Time{})
	if got.Day() != 1 {
		t.Errorf("firstOfMonth(zero) should return first of current month; got %v", got)
	}
}

// TestCalendarHandleMouseDown_Observed pins what (*Calendar).handleMouseDown does today.
//
// The expected values here were RECORDED by running the function, not
// derived from what it ought to do — so this test says "this is the
// behaviour", never "this is the right behaviour". Its worth is that it
// fails if that behaviour changes: every value below was checked against
// deliberately broken copies of the function and found to detect them.
// TestCalendarHandleMouseDown_Observed kills 6 of 6 mutations of the function it covers.
func TestCalendarHandleMouseDown_Observed(t *testing.T) {
	// Tests next chevron click in ViewYear (break 2,3,5).
	{
		c := NewCalendar("test")
		c.Views = []CalendarView{ViewDay, ViewMonth, ViewYear}
		c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
		c.Layout(render.Rect{W: 280, H: 304})
		c.SetView(ViewYear)
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 260, Y: 20}}
		c.handleMouseDown(ev)
		if got := ev.Handled; got != true {
			t.Errorf("ev.Handled = %#v, recorded true", got)
		}
		if got := c.Display().Year(); got != 2046 {
			t.Errorf("c.Display().Year() = %#v, recorded 2046", got)
		}
		if got := c.Display().Month(); got != 5 {
			t.Errorf("c.Display().Month() = %#v, recorded 5", got)
		}
	}

	// Tests label click cycling view (break 2,3,6).
	{
		c := NewCalendar("test")
		c.Views = []CalendarView{ViewDay, ViewMonth, ViewYear}
		c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
		c.Layout(render.Rect{W: 280, H: 304})
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 140, Y: 20}}
		c.handleMouseDown(ev)
		if got := ev.Handled; got != true {
			t.Errorf("ev.Handled = %#v, recorded true", got)
		}
		if got := c.View(); got != 1 {
			t.Errorf("c.View() = %#v, recorded 1", got)
		}
	}

	// Left button at prev chevron should be handled and step back; break 2/3 (- to +) misaligns point so prevRect misses
	{
		c := NewCalendar("test")
		c.Layout(render.Rect{W: 280, H: 304})
		c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 20, Y: 20}}
		c.handleMouseDown(ev)
		if got := ev.Handled; got != true {
			t.Errorf("ev.Handled = %#v, recorded true", got)
		}
		if got := c.Display().Year(); got != 2026 {
			t.Errorf("c.Display().Year() = %#v, recorded 2026", got)
		}
		if got := c.Display().Month(); got != 4 {
			t.Errorf("c.Display().Month() = %#v, recorded 4", got)
		}
	}

	// Left button at prev chevron should be handled and step back; break 2/3 (- to +) misaligns point so prevRect misses
	{
		c := NewCalendar("cal")
		c.SetDisplay(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC))
		c.Layout(render.Rect{X: 100, Y: 100, W: 280, H: 304})
		ev := &core.MouseEvent{Pos: render.Point{X: 100, Y: 100}, Button: core.MouseButtonLeft}
		c.handleMouseDown(ev)
		if got := ev.Handled; got != true {
			t.Errorf("ev.Handled = %#v, recorded true", got)
		}
		if got := c.Display().Year(); got != 2026 {
			t.Errorf("c.Display().Year() = %#v, recorded 2026", got)
		}
		if got := c.Display().Month(); got != 4 {
			t.Errorf("c.Display().Month() = %#v, recorded 4", got)
		}
	}
}
