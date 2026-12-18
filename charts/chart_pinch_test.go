package charts

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// pinchChart lays out a ZoomX line chart at the window origin and returns it
// with its geometry, so a local plot point is also the event position.
func pinchChart(t *testing.T) (*Chart, geom) {
	t.Helper()
	c := NewChart("pinch")
	c.ZoomX = true
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 640, 300)
	g := c.geometry()
	if !rectValid(g.plot) {
		t.Fatalf("plot rect %v is not usable", g.plot)
	}
	return c, g
}

// pinchCentre is the event position for the middle of the plot area.
func pinchCentre(g geom) render.Point {
	return render.Point{X: g.plot.X + g.plot.W/2, Y: g.plot.Y + g.plot.H/2}
}

func TestChartPinchNarrowsRange(t *testing.T) {
	c, g := pinchChart(t)
	before := g.xs.hi - g.xs.lo
	if before <= 0 {
		t.Fatalf("precondition: fitted range %v is empty", before)
	}

	ev := &core.PinchEvent{Center: pinchCentre(g), Scale: 1.5}
	c.OnPinch(ev)

	if !ev.Handled {
		t.Fatal("pinch over the plot was not handled")
	}
	g2 := c.geometry()
	got := g2.xs.hi - g2.xs.lo
	want := before / 1.5
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("range after pinch = %v, want %v (1/1.5 of %v)", got, want, before)
	}
}

func TestChartPinchIgnoredWithoutZoomX(t *testing.T) {
	c, g := pinchChart(t)
	c.ZoomX = false
	before := g.xs.hi - g.xs.lo

	ev := &core.PinchEvent{Center: pinchCentre(g), Scale: 1.5}
	c.OnPinch(ev)

	if ev.Handled {
		t.Error("pinch was handled on a chart without ZoomX")
	}
	g2 := c.geometry()
	if got := g2.xs.hi - g2.xs.lo; got != before {
		t.Errorf("range changed from %v to %v without ZoomX", before, got)
	}
	if c.Zoomed() {
		t.Error("pinch zoomed a chart without ZoomX")
	}
}

func TestChartCanceledUpDoesNotZoom(t *testing.T) {
	c, g := pinchChart(t)
	before := g.xs.hi - g.xs.lo
	from := render.Point{X: g.plot.X + g.plot.W/4, Y: g.plot.Y + g.plot.H/2}
	to := render.Point{X: from.X + 40, Y: from.Y}

	c.OnMouseDown(&core.MouseEvent{Pos: from, Button: core.MouseButtonLeft})
	if !c.dragging {
		t.Fatal("precondition: pressing inside the plot should start a zoom drag")
	}
	c.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	clicks := 0
	c.SubscribePointClicked(func(PointEvent) { clicks++ })

	c.OnMouseUp(&core.MouseEvent{Pos: to, Button: core.MouseButtonLeft, Canceled: true})

	if c.dragging {
		t.Error("a cancelled release left the zoom drag running")
	}
	if clicks != 0 {
		t.Errorf("a cancelled release emitted %d point clicks, want none", clicks)
	}
	if c.Zoomed() {
		t.Error("a cancelled release zoomed the chart")
	}
	g2 := c.geometry()
	if got := g2.xs.hi - g2.xs.lo; got != before {
		t.Errorf("range changed from %v to %v after a cancelled release", before, got)
	}
}
