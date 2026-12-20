package view

import (
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chartFigure is the widget of a pie or XY chart: a charts.Chart that is given
// the width it is offered and a height that follows it.
//
// A chart has no natural size of its own, so the figure picks one, near the
// size Mermaid draws at, and shrinks only its width: the text and the marks of
// a chart keep their size (a legible chart is better than a scaled one), the
// plot area gives way. The chart is rebuilt when the theme changes, because a
// chart caches its geometry and its raster.
//
// **invariant:** the figure measures to at most the width it is offered, never
// below one pixel, and draws on any surface, the CPU one included, without a
// window.
// **invariant:** the figure has no children and takes no click, key or wheel:
// it is a read-only drawing. A figure that enables hover answers only the
// pointer's movement and leaving, never capturing the mouse.
type chartFigure struct {
	*core.BaseWidget
	// make builds the chart for a width; it reads the theme in force, so it is
	// called again when the theme or the width changes.
	make func(w int) *charts.Chart
	// width is the natural width and height the height at a given width.
	width   int
	height  func(c *charts.Chart, w int) int
	summary string
	// detail, when set, adds the chart's own account of what it draws to the
	// summary (a sankey lists every node and link by full name).
	detail func(c *charts.Chart) string

	chart    *charts.Chart
	chartFor *theme.Theme
	chartW   int
}

func newChartFigure(id string, width int, mk func(w int) *charts.Chart, height func(c *charts.Chart, w int) int, summary string) *chartFigure {
	f := &chartFigure{BaseWidget: core.NewBaseWidget(id), make: mk, width: width, height: height, summary: summary}
	f.SetSelf(f)
	return f
}

// chartAt is the chart for width w under the theme in force, built on first
// use and again after a change of either.
func (f *chartFigure) chartAt(w int) *charts.Chart {
	if f.chart == nil || f.chartFor != theme.Active() || f.chartW != w {
		f.chart, f.chartFor, f.chartW = f.make(w), theme.Active(), w
		if b := f.Bounds(); b.W == w && b.H > 0 {
			f.chart.Layout(b)
		}
	}
	return f.chart
}

// TextSummary is the figure's accessible text.
func (f *chartFigure) TextSummary() string {
	if f.detail == nil {
		return f.summary
	}
	c := f.chart
	if c == nil {
		c = f.make(f.width) // not stored: the width it is built for is not the one laid out
	}
	if d := f.detail(c); d != "" {
		return f.summary + ". " + d
	}
	return f.summary
}

// enableHover forwards the pointer's movement and leaving to the chart, so its
// hover (a lit node and a card with its full name) works in a read-only page.
// Nothing else is forwarded: a click, a key or a wheel turn passes to the page.
// The chart repaints only when its hover changed.
func (f *chartFigure) enableHover() {
	f.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if f.Bounds().W <= 0 {
			return
		}
		c := f.chartAt(f.Bounds().W)
		c.OnMouseMove(ev)
		if c.NeedsRepaint() {
			f.RepaintSelf()
		}
	}
	f.OnHover = func(ev *core.HoverEvent) {
		if f.Bounds().W <= 0 {
			return
		}
		c := f.chartAt(f.Bounds().W)
		c.OnHover(ev)
		if c.NeedsRepaint() {
			f.RepaintSelf()
		}
	}
}

// widthFor is the width the figure takes when offered maxW: its natural width,
// or the whole offer when that is less.
func (f *chartFigure) widthFor(maxW int) int {
	if maxW > 0 && maxW < f.width {
		return max(maxW, 1)
	}
	return f.width
}

// Measure reports the natural width, cut to the offer, and the height for it.
func (f *chartFigure) Measure(c render.Constraints) render.Size {
	w := f.widthFor(c.MaxW)
	h := max(f.height(f.chartAt(w), w), 1)
	return f.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout gives the chart the figure's rectangle.
func (f *chartFigure) Layout(r render.Rect) {
	f.SetBounds(r)
	if r.W > 0 && r.H > 0 {
		f.chartAt(r.W).Layout(r)
	}
}

// Draw paints the chart.
func (f *chartFigure) Draw(s canvas.Surface) {
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	f.chartAt(b.W).Draw(s)
}

// aspectHeight is the height for width w at the aspect num:den, never under
// minH or over maxH.
func aspectHeight(w, num, den, minH, maxH int) int {
	h := int(math.Round(float64(w) * float64(num) / float64(den)))
	return min(max(h, minH), maxH)
}
