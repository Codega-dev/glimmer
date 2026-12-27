package charts

import (
	"bytes"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// emptyPicture draws a fresh chart at w×h on a CPU surface and returns the
// pixel bytes, so two pictures can be compared exactly. A fresh chart is
// used for every picture because a chart caches its static layer.
func emptyPicture(t *testing.T, w, h int, build func(*Chart)) []byte {
	t.Helper()
	funnelTestTheme(t)
	c := NewChart("pic")
	if build != nil {
		build(c)
	}
	s := canvas.NewCPUSurface(w, h)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(s)
	var buf bytes.Buffer
	buf.Write(s.Image().Pix)
	return buf.Bytes()
}

func variantChart(t *testing.T, name string) *Chart {
	t.Helper()
	entry, ok := catalog.Get("Chart")
	if !ok || entry.New == nil {
		t.Fatal("Chart not registered")
	}
	w := entry.New("v-" + name)
	if err := catalog.ApplyStarter(w, "Chart"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ApplyVariant(w, "Chart", name); err != nil {
		t.Fatal(err)
	}
	c, ok := w.(*Chart)
	if !ok {
		t.Fatal("catalog New did not return *Chart")
	}
	return c
}

func TestUnboundChartSaysNotConnectedInEveryVariant(t *testing.T) {
	names := catalog.Variants("Chart")
	if len(names) < 22 {
		t.Fatalf("catalog lists %d Chart variants, want at least 22", len(names))
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			c := variantChart(t, name)
			c.Layout(render.Rect{W: 360, H: 200})
			if got := c.emptyMessage(); got != "Not connected to data" {
				t.Errorf("unbound %s: emptyMessage() = %q, want %q", name, got, "Not connected to data")
			}
			c.Preview()
			if got := c.emptyMessage(); got != "" {
				t.Errorf("previewed %s: emptyMessage() = %q, want %q", name, got, "")
			}
		})
	}
}

func TestKeepEmptyPlotDrawsAxesAndNoMessage(t *testing.T) {
	c := NewChart("c")
	c.KeepEmptyPlot = true
	if got := c.emptyMessage(); got != "" {
		t.Errorf("unbound with KeepEmptyPlot: emptyMessage() = %q, want %q", got, "")
	}
	if c.plotReplaced() {
		t.Error("unbound with KeepEmptyPlot: plotReplaced() = true, want false")
	}
	plain := NewChart("plain")
	if got := plain.emptyMessage(); got != "Not connected to data" {
		t.Errorf("unbound without KeepEmptyPlot: emptyMessage() = %q, want %q", got, "Not connected to data")
	}
	if !plain.plotReplaced() {
		t.Error("unbound without KeepEmptyPlot: plotReplaced() = false, want true")
	}
}

func TestBoundEmptyChartSaysNoData(t *testing.T) {
	c := NewChart("c")
	c.SetFrames()
	if got := c.emptyMessage(); got != "No data" {
		t.Errorf("bound empty: emptyMessage() = %q, want %q", got, "No data")
	}
	c.SetFrames(PreviewFrames()...)
	if got := c.emptyMessage(); got != "" {
		t.Errorf("bound with data: emptyMessage() = %q, want %q", got, "")
	}
	c.Clear()
	if got := c.emptyMessage(); got != "No data" {
		t.Errorf("after Clear: emptyMessage() = %q, want %q", got, "No data")
	}
	c.EmptyTitle = "No data yet"
	if !c.emptyStateShown() {
		t.Error("bound empty chart with EmptyTitle does not show its empty state")
	}
	if got := c.emptyMessage(); got != "" {
		t.Errorf("with EmptyTitle: emptyMessage() = %q, want %q", got, "")
	}
}

func TestLoadingChartShowsNoMessage(t *testing.T) {
	// A bound, empty chart mid-query: no message, and no plot chrome either,
	// so flipping ShowGrid changes nothing.
	pic := func(showGrid bool) []byte {
		return emptyPicture(t, 360, 200, func(c *Chart) {
			c.SetFrames()
			c.ShowGrid = showGrid
			c.loading = true
		})
	}
	if got := pic(true); !bytes.Equal(got, pic(false)) {
		t.Error("loading empty chart: picture with ShowGrid true differs from ShowGrid false (grid or axes painted)")
	}
	c := NewChart("c")
	c.SetFrames()
	c.loading = true
	if got := c.emptyMessage(); got != "" {
		t.Errorf("loading: emptyMessage() = %q, want %q", got, "")
	}
}

func TestEmptyChartPaintsNoPlotChrome(t *testing.T) {
	for _, name := range []string{"TimeSeries", "Bar", "Scatter", "Histogram"} {
		t.Run(name, func(t *testing.T) {
			grid := emptyPicture(t, 360, 200, func(c *Chart) {
				ApplyChartVariant(c, name)
				c.ShowGrid = true
			})
			noGrid := emptyPicture(t, 360, 200, func(c *Chart) {
				ApplyChartVariant(c, name)
				c.ShowGrid = false
			})
			if !bytes.Equal(grid, noGrid) {
				t.Errorf("%s: unbound picture with ShowGrid true differs from ShowGrid false", name)
			}
			hor := emptyPicture(t, 360, 200, func(c *Chart) {
				ApplyChartVariant(c, name)
				c.Horizontal = true
			})
			vert := emptyPicture(t, 360, 200, func(c *Chart) {
				ApplyChartVariant(c, name)
				c.Horizontal = false
			})
			if !bytes.Equal(hor, vert) {
				t.Errorf("%s: unbound picture with Horizontal true differs from Horizontal false", name)
			}
		})
	}
}

func TestEmptyMessageLeftOutWhenItDoesNotFit(t *testing.T) {
	unbound := emptyPicture(t, 40, 24, func(c *Chart) {
		ApplyChartVariant(c, "TimeSeries")
	})
	bound := emptyPicture(t, 40, 24, func(c *Chart) {
		ApplyChartVariant(c, "TimeSeries")
		c.SetFrames()
	})
	if !bytes.Equal(unbound, bound) {
		t.Error("at 40x24 the unbound and bound pictures differ; neither message should be painted")
	}
	unboundBig := emptyPicture(t, 360, 200, func(c *Chart) {
		ApplyChartVariant(c, "TimeSeries")
	})
	boundBig := emptyPicture(t, 360, 200, func(c *Chart) {
		ApplyChartVariant(c, "TimeSeries")
		c.SetFrames()
	})
	if bytes.Equal(unboundBig, boundBig) {
		t.Error("at 360x200 the unbound and bound pictures are equal; the two messages should differ")
	}
}

func TestEmptyChartIgnoresPlotGestures(t *testing.T) {
	c := NewChart("g")
	c.ZoomX = true
	drawInto(t, c, 360, 200)
	g := c.geometry()
	if !rectValid(g.plot) {
		t.Fatal("precondition: plot rect not usable")
	}
	from := render.Point{X: g.plot.X + g.plot.W/4, Y: g.plot.Y + g.plot.H/2}
	to := render.Point{X: from.X + 40, Y: from.Y}
	c.OnMouseDown(&core.MouseEvent{Pos: from, Button: core.MouseButtonLeft})
	if c.dragging {
		t.Error("press on an unbound chart started a zoom drag")
	}
	c.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	c.OnMouseUp(&core.MouseEvent{Pos: to, Button: core.MouseButtonLeft})
	if c.dragging {
		t.Error("unbound chart left a zoom drag running")
	}
	if c.Zoomed() {
		t.Error("unbound chart zoomed")
	}
	ev := &core.WheelEvent{Pos: render.Point{X: g.plot.X + g.plot.W/2, Y: g.plot.Y + g.plot.H/2}, DY: -1}
	c.OnWheel(ev)
	if ev.Handled {
		t.Error("wheel over an unbound chart was handled")
	}
	if c.Zoomed() {
		t.Error("wheel zoomed an unbound chart")
	}

	// A mouse move over an empty chart paints no crosshair: the picture
	// after the move equals the picture before it.
	before := emptyPicture(t, 360, 200, func(c *Chart) {
		c.ZoomX = true
		c.ShowCrosshair = true
	})
	after := emptyPicture(t, 360, 200, func(c *Chart) {
		c.ZoomX = true
		c.ShowCrosshair = true
		c.Layout(render.Rect{W: 360, H: 200})
		c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 180, Y: 100}})
	})
	if !bytes.Equal(before, after) {
		t.Error("mouse move over an unbound chart changed the picture (crosshair painted)")
	}
}

func TestChartWithDataAndNoRoomPaintsNoMessage(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	// Lay out so small that the plot has no room: the chart has data, so
	// emptyMessage must stay "" even though rectValid(g.plot) is false.
	c.Layout(render.Rect{W: 20, H: 20})
	if rectValid(c.geometry().plot) {
		t.Fatal("precondition: plot rect is valid at 20x20")
	}
	if got := c.emptyMessage(); got != "" {
		t.Errorf("data with no room: emptyMessage() = %q, want %q", got, "")
	}
}
