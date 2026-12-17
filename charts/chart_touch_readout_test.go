package charts

import (
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// touchReadoutChart lays out a line chart with ShowCrosshair over five
// hourly-spaced points and returns it with its geometry and timestamps.
func touchReadoutChart(t *testing.T) (*Chart, geom, []time.Time) {
	t.Helper()
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	times := make([]time.Time, 5)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Minute)
	}
	c := NewChart("touch-readout")
	c.ShowCrosshair = true
	c.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "value"}}
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", times),
		data.NumberField("value", []float64{10, 20, 30, 40, 50}),
	))
	drawInto(t, c, 640, 300)
	return c, c.geometry(), times
}

// pointAt returns the event position aimed at the given sample: the point's
// projected x pixel and the plot's vertical midpoint.
func pointAt(g geom, at time.Time) render.Point {
	return render.Point{
		X: int(math.Round(g.xs.project(float64(at.UnixMilli())))),
		Y: g.plot.Y + g.plot.H/2,
	}
}

// Without hover a tap has no mouse-move to raise the read-out, and the leave
// the dispatcher sends when the finger lifts would otherwise clear it at once.
func TestChartTapShowsReadoutWithoutHover(t *testing.T) {
	prev := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prev })

	c, g, times := touchReadoutChart(t)
	tol := math.Abs(g.xs.hi-g.xs.lo) / g.xs.span() * 1.5

	first := times[1]
	c.OnClick(&core.MouseEvent{Pos: pointAt(g, first), Button: core.MouseButtonLeft})
	if !c.crosshairOn {
		t.Fatal("tap on a data point did not raise the crosshair")
	}
	wantX := float64(first.UnixMilli())
	if math.Abs(c.crosshairX-wantX) > tol {
		t.Fatalf("crosshairX = %v, want the tapped point's x %v", c.crosshairX, wantX)
	}

	// The leave that arrives as the finger lifts must not clear the read-out.
	c.OnHover(&core.HoverEvent{Entered: false})
	if !c.crosshairOn {
		t.Fatal("hover leave under touch cleared the tapped read-out")
	}
	if math.Abs(c.crosshairX-wantX) > tol {
		t.Fatalf("crosshairX = %v after leave, want %v", c.crosshairX, wantX)
	}

	// A tap at another point moves the read-out there.
	second := times[3]
	c.OnClick(&core.MouseEvent{Pos: pointAt(g, second), Button: core.MouseButtonLeft})
	if !c.crosshairOn {
		t.Fatal("second tap did not keep the crosshair on")
	}
	wantSecond := float64(second.UnixMilli())
	if math.Abs(c.crosshairX-wantSecond) > tol {
		t.Fatalf("crosshairX = %v after second tap, want %v", c.crosshairX, wantSecond)
	}

	// A tap outside the plot clears it, as moving there would.
	c.OnClick(&core.MouseEvent{Pos: render.Point{X: 0, Y: 0}, Button: core.MouseButtonLeft})
	if c.crosshairOn {
		t.Fatal("tap outside the plot left the crosshair on")
	}
}

// With hover available a click does not move the crosshair: only the pointer
// moving there does.
func TestChartClickWithHoverUnchanged(t *testing.T) {
	c, g, times := touchReadoutChart(t)
	c.OnClick(&core.MouseEvent{Pos: pointAt(g, times[1]), Button: core.MouseButtonLeft})
	if c.crosshairOn {
		t.Fatal("click raised the crosshair while hover is available")
	}
}
