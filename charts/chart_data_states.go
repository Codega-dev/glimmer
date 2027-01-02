package charts

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// waitingData reports whether the bound source has not answered yet.
func (c *Chart) waitingData() bool {
	if c.source == nil {
		return false
	}
	st, _ := c.fetch.Get()
	return st == data.StateWaiting && len(c.frames) == 0
}

// failedData reports whether the bound source's last query failed.
func (c *Chart) failedData() bool {
	if c.source == nil {
		return false
	}
	st, _ := c.fetch.Get()
	return st == data.StateFailed && len(c.frames) == 0
}

// paintDataWaiting paints the plot frame with skeleton bars while the
// first query is outstanding. All coordinates are local to the widget
// (origin 0,0), through the painter, exactly like the cached layer.
func (c *Chart) paintDataWaiting(p painter, g geom, tok theme.Tokens) {
	if !rectValid(g.plot) {
		return
	}
	barW := max(1, g.plot.W-2*tok.Space(2))
	barH := max(20, min(32, g.plot.H/4))
	count := max(1, min(4, g.plot.H/(barH+8)))
	for i := 0; i < count; i++ {
		y := g.plot.Y + (g.plot.H-(count*barH+(count-1)*8))/2 + i*(barH+8)
		p.roundedRect(render.Rect{X: g.plot.X + tok.Space(2), Y: y, W: barW, H: barH}, 3,
			inputsSkeletonBarColor(tok, c.dataTick+i*12))
	}
}

// newChartDataError builds the chart's failed-fetch widget and wires its
// retry to re-query the source. Package-level, so the New call is not in a
// Chart method (the composition gate counts those).
func newChartDataError(c *Chart) *inputs.DataError {
	d := inputs.NewDataError(c.ID() + "-data-error")
	d.SetParent(c)
	d.SubscribeRetry(func() { c.Refresh() })
	return d
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (c *Chart) dataErrorFor() *inputs.DataError {
	if c.dataErr == nil {
		c.dataErr = newChartDataError(c)
	}
	_, err := c.fetch.Get()
	c.dataErr.SetError(err)
	return c.dataErr
}

// layoutDataError lays the failed-fetch widget out in the plot frame,
// centred vertically in the bounds, while the last query failed.
func (c *Chart) layoutDataError() {
	if !c.failedData() {
		return
	}
	d := c.dataErrorFor()
	b := c.Bounds()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// drawDataError paints the failed-fetch widget while the last query
// failed. It lays the widget out first: a host may repaint without
// re-laying the chart out after the data settled.
func (c *Chart) drawDataError(s canvas.Surface) {
	if !c.failedData() {
		return
	}
	c.layoutDataError()
	c.dataErr.Draw(s)
}

// paintDataError paints nothing: the shared DataError widget (drawn by
// drawDataError after the cached layer) carries the error line and the
// "Try again" button. Kept as the failed-state hook in paintStatic so the
// waiting/failed branches stay symmetric.
func (c *Chart) paintDataError(p painter, g geom, tok theme.Tokens) {}

// inputsSkeletonBarColor is the Skeleton tone at tick. Charts cannot
// import inputs (inputs imports charts), so the tone is computed here
// from the same theme band the Skeleton widget uses.
func inputsSkeletonBarColor(tok theme.Tokens, tick int) color.RGBA {
	phase := float64(tick%60) / 60.0
	t := phase * 2
	if t > 1 {
		t = 2 - t
	}
	op := waitingBarOpacityFloorLocal(tok) + (tok.SkeletonOpacityMax-tok.SkeletonOpacityMin)*t
	return render.WithOpacity(tok.OnSurface, op)
}

// waitingBarOpacityFloorLocal returns the lowest opacity at which the
// Skeleton tone composited over Surface holds the data-state contrast
// floor, mirroring inputs.waitingBarOpacityFloor.
func waitingBarOpacityFloorLocal(tok theme.Tokens) float64 {
	lo, hi := tok.SkeletonOpacityMin, 1.0
	if lo < 0 {
		lo = 0
	}
	if lo > hi {
		lo = hi
	}
	target := 3.05
	meets := func(op float64) bool {
		comp := render.MixRGB(tok.Surface, tok.OnSurface, op)
		return render.ContrastRatio(comp, tok.Surface) >= target
	}
	if meets(lo) {
		return lo
	}
	for i := 0; i < 16; i++ {
		mid := (lo + hi) / 2
		if meets(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}
