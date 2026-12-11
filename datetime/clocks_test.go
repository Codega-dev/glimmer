package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

func TestDigitalClock_DefaultStep30Min(t *testing.T) {
	c := NewDigitalClock("dc")
	// 24h / 30min = 48 options; AMPM default
	if len(c.options) != 48 {
		t.Errorf("default options count = %d; want 48", len(c.options))
	}
	// First option is 00:00 / "12:00 AM" with AMPM enabled.
	if got := c.options[0]; got.Hour() != 0 || got.Minute() != 0 {
		t.Errorf("first option = %v; want 00:00", got)
	}
}

func TestDigitalClock_SetValueAndSync(t *testing.T) {
	c := NewDigitalClock("dc")
	c.SetValue(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	if !c.value.Equal(TimeOnly(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))) {
		t.Errorf("value = %v; want 09:00 year-2 sentinel", c.value)
	}
	if c.list.Active() < 0 {
		t.Error("SetValue should sync list selection")
	}
}

func TestDigitalClock_StepFineGrain(t *testing.T) {
	c := NewDigitalClock("dc")
	c.Step = 15 * time.Minute
	c.Rebuild()
	// 24h / 15min = 96 options.
	if len(c.options) != 96 {
		t.Errorf("15-min Step → %d options; want 96", len(c.options))
	}
}

func TestDigitalClock_ConstraintMinMaxNarrows(t *testing.T) {
	c := NewDigitalClock("dc")
	c.Constraints = Constraints{
		Min: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
		Max: time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC),
	}
	c.Rebuild()
	// 9:00 to 17:00 inclusive at 30min = 17 entries.
	if len(c.options) != 17 {
		t.Errorf("business-hours options = %d; want 17", len(c.options))
	}
}

func TestDigitalClock_SkipDisabled(t *testing.T) {
	c := NewDigitalClock("dc")
	c.Constraints = Constraints{
		ShouldDisableTime: func(t time.Time) bool { return t.Hour() == 12 },
	}
	c.SkipDisabled = true
	c.Rebuild()
	for _, opt := range c.options {
		if opt.Hour() == 12 {
			t.Errorf("SkipDisabled should remove 12:xx; found %v", opt)
		}
	}
}

func TestDigitalClock_FormatLabelAMPM(t *testing.T) {
	cases := []struct {
		h, m, s int
		ampm    bool
		want    string
	}{
		{0, 0, 0, true, "12:00 AM"},
		{12, 0, 0, true, "12:00 PM"},
		{13, 30, 0, true, "1:30 PM"},
		{9, 5, 0, true, "9:05 AM"},
		{14, 30, 0, false, "14:30"},
		{14, 30, 15, false, "14:30:15"},
	}
	for _, tc := range cases {
		got := formatClockLabel(time.Date(timeOnlySentinelYear, 1, 1, tc.h, tc.m, tc.s, 0, time.UTC), tc.ampm)
		if got != tc.want {
			t.Errorf("formatClockLabel(%d:%02d:%02d ampm=%v) = %q; want %q", tc.h, tc.m, tc.s, tc.ampm, got, tc.want)
		}
	}
}

func TestMultiSectionDigitalClock_DefaultColumns(t *testing.T) {
	c := NewMultiSectionDigitalClock("ms")
	if len(c.hourValues) != 24 {
		t.Errorf("24h hours column = %d; want 24", len(c.hourValues))
	}
	if len(c.minuteValues) != 12 {
		// default Steps.Minutes=5 → 60/5 = 12
		t.Errorf("5-min minutes column = %d; want 12", len(c.minuteValues))
	}
}

func TestMultiSectionDigitalClock_AMPMMode(t *testing.T) {
	c := NewMultiSectionDigitalClock("ms")
	c.AMPM = true
	c.Rebuild()
	if len(c.hourValues) != 12 {
		t.Errorf("AMPM mode → 12-hour values; got %d", len(c.hourValues))
	}
}

func TestMultiSectionDigitalClock_SetValueSyncsAllColumns(t *testing.T) {
	c := NewMultiSectionDigitalClock("ms")
	c.AMPM = true
	c.WithSeconds = true
	c.Rebuild()
	c.SetValue(time.Date(2026, 1, 1, 15, 30, 45, 0, time.UTC))
	// 15h with AMPM → PM (meridian = 1), hour value = 3.
	if c.meridian.Active() != 1 {
		t.Errorf("meridian PM → Active() = %d; want 1", c.meridian.Active())
	}
	if got := c.hourValues[c.hours.Active()]; got != 3 {
		t.Errorf("hour value = %d; want 3 (3 PM)", got)
	}
}

func TestMultiSectionDigitalClock_RecomposePreservesOtherColumns(t *testing.T) {
	c := NewMultiSectionDigitalClock("ms")
	c.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
	got := c.recompose(15, -1, -1, -1)
	if got.Hour() != 15 || got.Minute() != 30 {
		t.Errorf("recompose(h=15) = %v; want 15:30", got)
	}
}

func almostEqual(a, b float64) bool {
	const eps = 1e-9
	if a-b < eps && b-a < eps {
		return true
	}
	return false
}

func TestAnalogClock_HandAngle_HoursMode12(t *testing.T) {
	c := NewAnalogClock("ac")
	c.AMPM = true
	c.view = ClockHours
	c.SetValue(time.Date(2026, 1, 1, 3, 0, 0, 0, time.UTC))
	// 3 of 12 → 0 rad (3 o'clock = east in normalised frame).
	if got := c.handAngle(); !almostEqual(got, 0) {
		t.Errorf("handAngle for 3:00 (12h) = %v; want ≈0", got)
	}
}

func TestAnalogClock_HandAngle_MinutesMode(t *testing.T) {
	c := NewAnalogClock("ac")
	c.view = ClockMinutes
	c.SetValue(time.Date(2026, 1, 1, 0, 15, 0, 0, time.UTC))
	// 15 of 60 → 0 rad.
	if got := c.handAngle(); !almostEqual(got, 0) {
		t.Errorf("handAngle for :15 (minutes) = %v; want ≈0", got)
	}
}

func TestAnalogClock_TryStep_MinutesWithStep(t *testing.T) {
	c := NewAnalogClock("ac")
	c.view = ClockMinutes
	c.MinutesStep = 5
	c.SetValue(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	c.tryStep(5)
	if c.value.Minute() != 5 {
		t.Errorf("tryStep(+5) → minute %d; want 5", c.value.Minute())
	}
	c.tryStep(-5)
	if c.value.Minute() != 0 {
		t.Errorf("tryStep(-5) back → minute %d; want 0", c.value.Minute())
	}
}

func TestAnalogClock_TryStep_RejectsDisabled(t *testing.T) {
	c := NewAnalogClock("ac")
	c.view = ClockMinutes
	c.Constraints = Constraints{
		ShouldDisableTime: func(t time.Time) bool { return t.Minute() == 5 },
	}
	c.SetValue(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	c.tryStep(5)
	if c.value.Minute() == 5 {
		t.Error("tryStep into disabled tick should be rejected")
	}
}

func TestAnalogClock_Measure_AccountsForAMPM(t *testing.T) {
	c := NewAnalogClock("ac")
	withAMPM := c.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	c.AMPM = false
	withoutAMPM := c.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	if withAMPM.H <= withoutAMPM.H {
		t.Errorf("AMPM mode should add height; got %v vs %v", withAMPM, withoutAMPM)
	}
}

func TestAnalogClock_TickLabels_HoursAMPM(t *testing.T) {
	c := NewAnalogClock("ac")
	c.AMPM = true
	c.view = ClockHours
	labels, n := c.tickLabels()
	if n != 12 {
		t.Errorf("AMPM hours → %d ticks; want 12", n)
	}
	// First tick is 12 (replaces 0).
	if labels[0] != "12" {
		t.Errorf("first label = %q; want 12", labels[0])
	}
}

func TestAnalogClock_TickLabels_HoursAlways12(t *testing.T) {
	// AnalogClock dropped the 24h face in favour of an AM/PM toggle
	// below the 12h face — exercise that the hours view always
	// returns 12 ticks regardless of the AMPM flag.
	for _, ampm := range []bool{true, false} {
		c := NewAnalogClock("ac")
		c.AMPM = ampm
		c.view = ClockHours
		_, n := c.tickLabels()
		if n != 12 {
			t.Errorf("AMPM=%v hours → %d ticks; want 12", ampm, n)
		}
	}
}
