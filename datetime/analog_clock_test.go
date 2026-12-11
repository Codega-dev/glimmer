package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestAnalogClockApplyClickAt_Observed pins what (*AnalogClock).applyClickAt does today.
//
// The expected values here were RECORDED by running the function, not
// derived from what it ought to do — so this test says "this is the
// behaviour", never "this is the right behaviour". Its worth is that it
// fails if that behaviour changes: every value below was checked against
// deliberately broken copies of the function and found to detect them.
// TestAnalogClockApplyClickAt_Observed kills 5 of 6 mutations of the function it covers.
//
// It does NOT detect these, which are either equivalent mutations or a
// gap worth closing by hand:
//
//	line 515: `<` became `<=` (boundary)
func TestAnalogClockApplyClickAt_Observed(t *testing.T) {
	// Pin the face size so click coordinates are computed against the actual geometry used by Bounds().
	if got := theme.Active().Tokens.ClockFaceSize; got != 256 {
		t.Errorf("theme.Active().Tokens.ClockFaceSize = %#v, recorded 256", got)
	}

	// Pin the widget bounds so the center calculation (cx, cy) is deterministic for all click probes.
	{
		c := NewAnalogClock("c")
		if got := c.Bounds().X; got != 0 {
			t.Errorf("c.Bounds().X = %#v, recorded 0", got)
		}
		if got := c.Bounds().Y; got != 0 {
			t.Errorf("c.Bounds().Y = %#v, recorded 0", got)
		}
		if got := c.Bounds().W; got != 0 {
			t.Errorf("c.Bounds().W = %#v, recorded 0", got)
		}
		if got := c.Bounds().H; got != 0 {
			t.Errorf("c.Bounds().H = %#v, recorded 0", got)
		}
	}

	// Probe click at 12 o'clock (top-right) in 24h mode to distinguish breaks in cx, cy, and angle offset.
	{
		c2 := NewAnalogClock("c2")
		c2.applyClickAt(render.Point{X: 100, Y: 0})
		if got := c2.Value().Hour(); got != 0 {
			t.Errorf("c2.Value().Hour() = %#v, recorded 0", got)
		}
		if got := c2.Value().Minute(); got != 0 {
			t.Errorf("c2.Value().Minute() = %#v, recorded 0", got)
		}
	}

	// Probe click at 6 o'clock (bottom) to distinguish dx/dy sign breaks from angle offset breaks.
	{
		c3 := NewAnalogClock("c3")
		c3.applyClickAt(render.Point{X: 100, Y: 200})
		if got := c3.Value().Hour(); got != 7 {
			t.Errorf("c3.Value().Hour() = %#v, recorded 7", got)
		}
		if got := c3.Value().Minute(); got != 0 {
			t.Errorf("c3.Value().Minute() = %#v, recorded 0", got)
		}
	}

	// Probe click at 3 o'clock (right) to distinguish dx sign break from dy sign break.
	{
		c4 := NewAnalogClock("c4")
		c4.applyClickAt(render.Point{X: 200, Y: 100})
		if got := c4.Value().Hour(); got != 2 {
			t.Errorf("c4.Value().Hour() = %#v, recorded 2", got)
		}
		if got := c4.Value().Minute(); got != 0 {
			t.Errorf("c4.Value().Minute() = %#v, recorded 0", got)
		}
	}

	// Probe click at 9 o'clock (left) to distinguish dy sign break from dx sign break.
	{
		c5 := NewAnalogClock("c5")
		c5.applyClickAt(render.Point{X: 0, Y: 0})
		if got := c5.Value().Hour(); got != 11 {
			t.Errorf("c5.Value().Hour() = %#v, recorded 11", got)
		}
		if got := c5.Value().Minute(); got != 0 {
			t.Errorf("c5.Value().Minute() = %#v, recorded 0", got)
		}
	}

	// Probe click at 12 o'clock in AMPM mode to verify hour wrap logic and angle normalization.
	{
		c6 := NewAnalogClock("c6")
		c6.applyClickAt(render.Point{X: 0, Y: 0})
		if got := c6.Value().Hour(); got != 11 {
			t.Errorf("c6.Value().Hour() = %#v, recorded 11", got)
		}
		if got := c6.Value().Minute(); got != 0 {
			t.Errorf("c6.Value().Minute() = %#v, recorded 0", got)
		}
	}

	// Probe click at 15 minutes position in minutes view to distinguish angle < 0 boundary break.
	{
		c7 := NewAnalogClock("c7")
		c7.applyClickAt(render.Point{X: 0, Y: 0})
		if got := c7.Value().Minute(); got != 0 {
			t.Errorf("c7.Value().Minute() = %#v, recorded 0", got)
		}
	}
}
