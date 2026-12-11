package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

func TestCalendar_RangeMode_AdvancesStateMachine(t *testing.T) {
	c := NewCalendar("rc")
	c.RangeMode = true
	c.Layout(render.Rect{W: 280, H: 320})
	d1 := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	c.advanceRange(d1)
	if !c.rangeStart.Equal(d1) || !c.rangeEnd.IsZero() {
		t.Errorf("first click should set Start only; got Start=%v End=%v", c.rangeStart, c.rangeEnd)
	}
	c.advanceRange(d2)
	if !c.rangeStart.Equal(d1) || !c.rangeEnd.Equal(d2) {
		t.Errorf("second click should set End; got Start=%v End=%v", c.rangeStart, c.rangeEnd)
	}
	// Third click resets.
	d3 := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	c.advanceRange(d3)
	if !c.rangeStart.Equal(d3) || !c.rangeEnd.IsZero() {
		t.Errorf("third click should reset to new Start; got Start=%v End=%v", c.rangeStart, c.rangeEnd)
	}
}

func TestCalendar_RangeMode_SwapsWhenSecondClickIsBeforeFirst(t *testing.T) {
	c := NewCalendar("rc")
	c.RangeMode = true
	d1 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	c.advanceRange(d1)
	c.advanceRange(d2)
	if !c.rangeStart.Equal(d2) {
		t.Errorf("second click before first should become new Start; got %v", c.rangeStart)
	}
}

func TestDateRangePickerStatic_NewWith2Calendars(t *testing.T) {
	p := NewDateRangePickerStatic("drps")
	if p.Calendars != 2 {
		t.Errorf("default Calendars = %d; want 2", p.Calendars)
	}
	if len(p.cals) != 2 {
		t.Errorf("len(cals) = %d; want 2", len(p.cals))
	}
}

func TestDateRangePickerStatic_RangeSyncsAcrossCalendars(t *testing.T) {
	p := NewDateRangePickerStatic("drps")
	d1 := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	p.cals[0].advanceRange(d1)
	p.cals[0].advanceRange(d2)
	for i, c := range p.cals {
		if !c.rangeStart.Equal(d1) || !c.rangeEnd.Equal(d2) {
			t.Errorf("cal[%d] range out of sync; got Start=%v End=%v", i, c.rangeStart, c.rangeEnd)
		}
	}
}

func TestDateRangePickerDesktop_StartEndFieldsLabeled(t *testing.T) {
	d := NewDateRangePickerDesktop("drpd")
	if d.StartField.Label() != "Start" || d.EndField.Label() != "End" {
		t.Errorf("labels = %q/%q; want Start/End", d.StartField.Label(), d.EndField.Label())
	}
}

func TestDurationField_DefaultUnits(t *testing.T) {
	f := NewDurationField("df")
	if len(f.Units) != 2 || f.Units[0] != UnitHour || f.Units[1] != UnitMinute {
		t.Errorf("default units = %v; want [Hour, Minute]", f.Units)
	}
}

func TestDurationField_SetValueDistributes(t *testing.T) {
	f := NewDurationField("df", UnitHour, UnitMinute, UnitSecond)
	f.SetValue(1*time.Hour + 30*time.Minute + 15*time.Second)
	if f.inputs[UnitHour].Value() != 1 {
		t.Errorf("hours = %v; want 1", f.inputs[UnitHour].Value())
	}
	if f.inputs[UnitMinute].Value() != 30 {
		t.Errorf("minutes = %v; want 30", f.inputs[UnitMinute].Value())
	}
	if f.inputs[UnitSecond].Value() != 15 {
		t.Errorf("seconds = %v; want 15", f.inputs[UnitSecond].Value())
	}
}

func TestDurationField_RecomputeSumsInputs(t *testing.T) {
	f := NewDurationField("df", UnitHour, UnitMinute)
	f.inputs[UnitHour].SetValue(2)
	f.inputs[UnitMinute].SetValue(45)
	f.recompute()
	if f.Value() != 2*time.Hour+45*time.Minute {
		t.Errorf("recompute = %v; want 2h45m", f.Value())
	}
}

func TestFormatDuration_OmitsLeadingZeros(t *testing.T) {
	d := 45 * time.Minute
	got := FormatDuration(d, []DurationUnit{UnitHour, UnitMinute})
	if got != "45m" {
		t.Errorf("FormatDuration(%v) = %q; want %q", d, got, "45m")
	}
}

func TestFormatDuration_AlwaysShowsSmallestUnit(t *testing.T) {
	got := FormatDuration(0, []DurationUnit{UnitHour, UnitMinute})
	if got != "0m" {
		t.Errorf("FormatDuration(0) = %q; want 0m", got)
	}
}

func TestParseDuration_RoundTrip(t *testing.T) {
	in := "1d 4h 30m"
	d, err := ParseDuration(in)
	if err != ErrNone {
		t.Fatalf("Parse error: %v", err)
	}
	want := 24*time.Hour + 4*time.Hour + 30*time.Minute
	if d != want {
		t.Errorf("ParseDuration(%q) = %v; want %v", in, d, want)
	}
}

func TestParseDuration_InvalidReturnsError(t *testing.T) {
	if _, err := ParseDuration("garbage"); err != ErrInvalid {
		t.Errorf("garbage should be ErrInvalid; got %v", err)
	}
	if _, err := ParseDuration("3x"); err != ErrInvalid {
		t.Errorf("unknown unit should be ErrInvalid; got %v", err)
	}
}

func TestShortcut_Today(t *testing.T) {
	sc := ShortcutToday()
	now := time.Date(2026, time.May, 28, 13, 0, 0, 0, time.UTC)
	r := sc.Range(now)
	if r.Start.Day() != 28 || r.End.Day() != 28 {
		t.Errorf("Today range = %v..%v; want single 28th", r.Start, r.End)
	}
}

func TestShortcut_Last7Days(t *testing.T) {
	now := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	r := ShortcutLast7Days().Range(now)
	if r.End.Day() != 28 {
		t.Errorf("Last 7 days end = %v; want 28", r.End)
	}
	if r.Start.Day() != 22 {
		t.Errorf("Last 7 days start = %v; want 22 (7-day inclusive window)", r.Start)
	}
}

func TestShortcut_ThisMonth(t *testing.T) {
	now := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	r := ShortcutThisMonth().Range(now)
	if r.Start.Day() != 1 || r.End.Day() != 31 {
		t.Errorf("This month = %v..%v; want 1..31", r.Start, r.End)
	}
}

func TestShortcut_LastMonth(t *testing.T) {
	now := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	r := ShortcutLastMonth().Range(now)
	if r.Start.Month() != time.April || r.End.Month() != time.April {
		t.Errorf("Last month = %v..%v; want April", r.Start.Month(), r.End.Month())
	}
}

func TestShortcut_Reset(t *testing.T) {
	r := ShortcutReset().Range(time.Now())
	if !r.IsEmpty() {
		t.Error("Reset shortcut should return empty range")
	}
}

func TestDefaultShortcuts_HasExpectedCount(t *testing.T) {
	if got := len(DefaultShortcuts()); got != 11 {
		t.Errorf("DefaultShortcuts len = %d; want 11", got)
	}
}
