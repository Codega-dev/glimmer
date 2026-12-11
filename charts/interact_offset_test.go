package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// A chart placed anywhere but the window origin used to ignore every gesture.
// Mouse events arrive in the frame the widget's Bounds live in, while the
// chart's own rects (plot, legend, tooltip) are measured from its top-left, so
// comparing one against the other only agreed at (0,0) — which is precisely
// where a test lays a widget out and never where a page puts one. The
// crosshair, drag-zoom, wheel-zoom and legend clicks were all dead below the
// fold.
//
// Every case here lays the chart out at an offset on purpose.
const (
	offX = 120
	offY = 340
)

func offsetChart(t *testing.T) (*Chart, geom) {
	t.Helper()
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	c.Layout(render.Rect{X: offX, Y: offY, W: 600, H: 240})
	g := c.geometry()
	if !rectValid(g.plot) {
		t.Fatalf("plot rect %v is not usable", g.plot)
	}
	return c, g
}

// plotCentre is the event position, in the bounds frame, for the middle of the
// plot area.
func plotCentre(g geom) render.Point {
	return render.Point{X: offX + g.plot.X + g.plot.W/2, Y: offY + g.plot.Y + g.plot.H/2}
}

func TestHoverShowsTheReadoutOnAnOffsetChart(t *testing.T) {
	c, g := offsetChart(t)
	c.OnMouseMove(&core.MouseMoveEvent{Pos: plotCentre(g)})

	if !c.crosshairOn {
		t.Fatal("hovering the plot did not raise the crosshair")
	}
	rows := c.readoutRows(c.geometry())
	if len(rows) != 2 {
		t.Fatalf("readout listed %d series, want one row per series", len(rows))
	}
	for _, r := range rows {
		if r.value == "" {
			t.Errorf("series %q has no value in the readout", r.label)
		}
	}
}

// The cursor leaving the plot area (into the axis gutter) must drop the
// readout rather than strand it at the last position it saw.
func TestHoverOutsideThePlotClearsTheReadout(t *testing.T) {
	c, g := offsetChart(t)
	c.OnMouseMove(&core.MouseMoveEvent{Pos: plotCentre(g)})
	if !c.crosshairOn {
		t.Fatal("precondition: crosshair should be on")
	}
	// The y-axis gutter, still inside the widget but outside the plot.
	c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: offX + 2, Y: offY + g.plot.Y + 5}})
	if c.crosshairOn {
		t.Error("crosshair stayed on with the cursor in the axis gutter")
	}
}

func TestLegendClickTogglesOnAnOffsetChart(t *testing.T) {
	c, g := offsetChart(t)
	if len(c.resolved) != 2 {
		t.Fatalf("preview resolved %d series, want 2", len(c.resolved))
	}
	// The first legend entry's swatch, in the bounds frame.
	at := render.Point{X: offX + g.legend.X + 4, Y: offY + g.legend.Y + 4}
	c.OnClick(&core.MouseEvent{Pos: at, Button: core.MouseButtonLeft})

	if !c.resolved[0].hidden {
		t.Fatal("clicking a legend entry did not hide its series")
	}
	c.OnClick(&core.MouseEvent{Pos: at, Button: core.MouseButtonLeft})
	if c.resolved[0].hidden {
		t.Error("clicking again did not bring the series back")
	}
}

func TestDragZoomOnAnOffsetChart(t *testing.T) {
	c, g := offsetChart(t)
	before := c.Query.Range

	from := render.Point{X: offX + g.plot.X + 40, Y: offY + g.plot.Y + 20}
	to := render.Point{X: offX + g.plot.X + 300, Y: offY + g.plot.Y + 20}
	c.OnMouseDown(&core.MouseEvent{Pos: from, Button: core.MouseButtonLeft})
	if !c.dragging {
		t.Fatal("pressing inside the plot did not start a zoom drag")
	}
	c.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	c.OnMouseUp(&core.MouseEvent{Pos: to, Button: core.MouseButtonLeft})

	if !c.Zoomed() {
		t.Fatal("dragging across the plot did not zoom")
	}
	if c.Query.Range == before {
		t.Error("the zoom did not narrow the query range")
	}
	c.ResetZoom()
	if c.Zoomed() {
		t.Error("ResetZoom left the chart zoomed")
	}
}

func TestWheelZoomOnAnOffsetChart(t *testing.T) {
	c, g := offsetChart(t)
	ev := &core.WheelEvent{Pos: plotCentre(g), DY: 1}
	c.OnWheel(ev)
	if !ev.Handled {
		t.Fatal("the wheel over the plot was not handled")
	}
	if !c.Zoomed() {
		t.Error("wheel over the plot did not zoom")
	}
}

// A press in the axis gutter is not a zoom drag — it must not capture the
// mouse, or the page stops scrolling until the next click elsewhere.
func TestPressOutsideThePlotDoesNotStartADrag(t *testing.T) {
	c, g := offsetChart(t)
	c.OnMouseDown(&core.MouseEvent{
		Pos:    render.Point{X: offX + 2, Y: offY + g.plot.Y + 5},
		Button: core.MouseButtonLeft,
	})
	if c.dragging {
		t.Error("a press in the gutter started a zoom drag")
	}
}
