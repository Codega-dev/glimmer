package charts

import (
	"image/color"
	"math"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installInteraction wires the gestures a plot is expected to answer to.
// Drag-to-zoom on the position axis is the defining time-series gesture, and
// its absence is the first thing anyone notices; the crosshair with an
// all-series readout is the second.
func (c *Chart) installInteraction() {
	c.OnMouseMove = func(ev *core.MouseMoveEvent) {
		p := c.local(ev.Pos)
		// Cursor-tracking state is interior to the chart, so it never bubbles:
		// a parent does not redraw its chrome because a crosshair moved, and
		// bubbling a repaint per mouse move re-rasterises every cache on the
		// page.
		if c.dragging {
			c.dragToPx = float64(p.X)
			c.RepaintSelf()
			return
		}
		if c.arcOnly() {
			if c.updateArcHot(p.X, p.Y) {
				c.RepaintSelf()
			}
			return
		}
		dirty := c.updateCrosshair(p.X, p.Y)
		if c.updateLegendHot(p.X, p.Y) {
			dirty = true
		}
		if c.updateSankeyHot(p.X, p.Y) {
			dirty = true
		}
		if dirty {
			c.RepaintSelf()
		}
	}
	c.OnHover = func(ev *core.HoverEvent) {
		if ev.Entered {
			return
		}
		// A finger cannot hover: under touch the leave arrives when the finger
		// lifts, so the read-out a tap pinned stays until the next tap
		// elsewhere instead of vanishing at once.
		if !core.HoverAvailable() {
			return
		}
		dirty := c.clearCrosshair()
		if c.setArcHot(-1) {
			dirty = true
		}
		if c.legendHot != -1 {
			c.legendHot = -1
			dirty = true
		}
		if c.sankeyHotSeries != -1 {
			c.sankeyHotSeries, c.sankeyHot, c.sankeyHotNode = -1, -1, -1
			dirty = true
		}
		if dirty {
			c.RepaintSelf()
		}
	}
	c.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		// While the empty state fills the chart its action button owns the
		// click: starting a zoom drag here would capture the mouse away
		// from it.
		if c.emptyStateShown() {
			return
		}
		p := c.local(ev.Pos)
		g := c.geometry()
		if !c.ZoomX || c.Horizontal || c.arcOnly() || !rectValid(g.plot) || !localIn(g.plot, p) {
			return
		}
		c.dragging = true
		c.dragFromPx = float64(p.X)
		c.dragToPx = float64(p.X)
		dispatch.CaptureMouse(c)
	}
	c.OnMouseUp = func(ev *core.MouseEvent) {
		if !c.dragging {
			return
		}
		c.dragging = false
		dispatch.ReleaseMouse()
		// A cancelled release ends the gesture without completing it: no
		// zoom from whatever the fingers happened to sweep, and no sample
		// click from a press the touch never finished.
		if ev.Canceled {
			c.RepaintSelf()
			return
		}
		from, to := c.dragFromPx, c.dragToPx
		if math.Abs(to-from) < minZoomDragPx {
			p := c.local(ev.Pos)
			c.emitPointClick(p.X, p.Y)
			c.RepaintSelf()
			return
		}
		c.zoomToPixels(from, to)
	}
	c.OnClick = func(ev *core.MouseEvent) {
		p := c.local(ev.Pos)
		g := c.geometry()
		// Under touch there is no hover to maintain the read-out or the hot
		// states, so a tap applies the same updates the mouse-move path does
		// at the tapped point. A tap where the crosshair finds nothing clears
		// it, as moving there would.
		if !core.HoverAvailable() {
			dirty := false
			if c.arcOnly() {
				if c.updateArcHot(p.X, p.Y) {
					dirty = true
				}
			} else {
				if c.updateCrosshair(p.X, p.Y) {
					dirty = true
				}
				if c.updateLegendHot(p.X, p.Y) {
					dirty = true
				}
				if c.updateSankeyHot(p.X, p.Y) {
					dirty = true
				}
			}
			if dirty {
				c.RepaintSelf()
			}
		}
		if c.flowClickAt(g, p.X, p.Y) {
			return
		}
		if i := c.legendHitAt(g, p.X, p.Y); i >= 0 {
			c.toggleSeries(i)
		}
	}
	c.OnKeyDown = func(ev *core.KeyEvent) {
		if c.flowKey(ev) || c.arcKey(ev) {
			ev.Handled = true
		}
	}
	c.OnDoubleClick = func(ev *core.MouseEvent) {
		p := c.local(ev.Pos)
		g := c.geometry()
		if i := c.legendHitAt(g, p.X, p.Y); i >= 0 {
			c.isolateSeries(i)
			return
		}
		c.ResetZoom()
	}
	c.OnWheel = func(ev *core.WheelEvent) {
		if !c.ZoomX || c.Horizontal || c.arcOnly() || ev.DY == 0 {
			return
		}
		// Nothing to magnify while the empty state fills the chart.
		if c.emptyStateShown() {
			return
		}
		p := c.local(ev.Pos)
		g := c.geometry()
		if !rectValid(g.plot) || !localIn(g.plot, p) {
			return
		}
		c.wheelZoom(float64(p.X), ev.DY, g)
		ev.Handled = true
	}
	c.OnPinch = func(ev *core.PinchEvent) {
		// A pinch is the touch counterpart of the wheel: the same zoom about
		// the fingers' midpoint. Pan is ignored — a chart has no pan gesture.
		if !c.ZoomX || c.arcOnly() || ev.Scale <= 0 || ev.Scale == 1 {
			return
		}
		if c.emptyStateShown() {
			return
		}
		p := c.local(ev.Center)
		g := c.geometry()
		if !rectValid(g.plot) || !localIn(g.plot, p) {
			return
		}
		// wheelZoom scales the range by wheelZoomStep^-dy, so express the
		// finger scale in wheel notches: the range shrinks by 1/Scale.
		c.wheelZoom(float64(p.X), math.Log(ev.Scale)/math.Log(wheelZoomStep), g)
		ev.Handled = true
	}
}

// local converts an event position into the chart's own coordinate frame.
//
// A mouse event arrives in the frame the widget's Bounds live in — the
// dispatcher applies scroll/zoom transformers but does not move the origin —
// while every rect the chart computes (plot area, legend, tooltip) is measured
// from its own top-left, because that is the frame the cached draw layer is
// rasterised in. The two agree only for a chart at the window origin, which is
// exactly where a test lays one out and never where a real page puts one: the
// crosshair, drag-zoom, wheel-zoom and legend clicks all silently did nothing
// on any chart further down a page.
func (c *Chart) local(p render.Point) render.Point {
	b := c.Bounds()
	return render.Point{X: p.X - b.X, Y: p.Y - b.Y}
}

// localIn reports whether a widget-local point falls inside a local rect.
func localIn(r render.Rect, p render.Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// updateCrosshair pins the readout to the position under the cursor, reporting
// whether anything changed so the caller repaints only on a real move.
func (c *Chart) updateCrosshair(px, py int) bool {
	g := c.geometry()
	if !c.ShowCrosshair || c.Horizontal || !rectValid(g.plot) {
		return c.clearCrosshair()
	}
	if !localIn(g.plot, render.Point{X: px, Y: py}) {
		return c.clearCrosshair()
	}
	if g.xs.kind == ScaleBand {
		slot := bandSlotAt(g, float64(px))
		if slot < 0 {
			return c.clearCrosshair()
		}
		if c.crosshairOn && c.crosshairCat == slot {
			return false
		}
		c.crosshairX, c.crosshairCat, c.crosshairOn = math.NaN(), slot, true
		return true
	}
	v := g.xs.invert(float64(px))
	if math.IsNaN(v) {
		return c.clearCrosshair()
	}
	if c.crosshairOn && c.crosshairCat < 0 && c.crosshairX == v {
		return false
	}
	c.crosshairX, c.crosshairCat, c.crosshairOn = v, -1, true
	return true
}

// bandSlotAt maps a plot-local pixel to its category slot, or -1 past either
// edge or when the scale carries no categories.
func bandSlotAt(g geom, px float64) int {
	n := len(g.xs.categories)
	w := g.xs.bandWidth()
	if n == 0 || w <= 0 {
		return -1
	}
	slot := int((px - float64(g.plot.X)) / w)
	if slot < 0 || slot >= n {
		return -1
	}
	return slot
}

// updateSankeyHot tracks which flow ribbon the cursor rides, reporting
// whether it changed so the caller repaints only on a real move. Nodes
// occlude ribbons: a cursor on a pillar probes no flow, and ribbons
// resolve topmost-first so a crossing reads as the nearer flow. The hit
// rides centerlines, which is what makes a 1.5px trace hoverable.
func (c *Chart) updateSankeyHot(px, py int) bool {
	series, link, node := -1, -1, -1
	g := c.geometry()
	if rectValid(g.plot) && localIn(g.plot, render.Point{X: px, Y: py}) {
		for i := range c.resolved {
			s := c.resolved[i]
			if s.hidden || s.layer.Mark != MarkSankey {
				continue
			}
			placed, ok := sankeyPlacedFor(s, g)
			if !ok {
				continue
			}
			if s.sankey.general {
				// A general flow's nodes answer the pointer too: the node
				// lights its ribbons. Thin nodes have a grown target.
				if n := sankeyGenNodeAt(placed, px, py); n >= 0 {
					series, node = i, n
					break
				}
			} else {
				overNode := false
				for _, r := range placed.nodes {
					if px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H {
						overNode = true
						break
					}
				}
				if overNode {
					break
				}
			}
			for li := len(placed.links) - 1; li >= 0; li-- {
				pl := placed.links[li]
				if len(pl.center) >= 2 && sankeyDistToCenter(pl.center, float64(px), float64(py)) <= pl.width/2+2 {
					series, link = i, li
					break
				}
			}
			break
		}
	}
	if series == c.sankeyHotSeries && link == c.sankeyHot && node == c.sankeyHotNode {
		return false
	}
	c.sankeyHotSeries, c.sankeyHot, c.sankeyHotNode = series, link, node
	return true
}

// flowClickAt pins a flow band or pillar on click and publishes the
// selection so a designed page can filter its table. A pillar occludes
// the bands beneath it; clicking empty plot clears the pin. Reports
// whether it consumed the click.
func (c *Chart) flowClickAt(g geom, px, py int) bool {
	if len(c.resolved) == 0 || !rectValid(g.plot) || !localIn(g.plot, render.Point{X: px, Y: py}) {
		return false
	}
	for i := range c.resolved {
		s := c.resolved[i]
		if s.hidden || s.layer.Mark != MarkSankey || s.sankey == nil {
			continue
		}
		placed, ok := sankeyPlacedFor(s, g)
		if !ok {
			return false
		}
		if s.sankey.general {
			if ni := sankeyGenNodeAt(placed, px, py); ni >= 0 {
				c.SelectStage(ni)
				return true
			}
		}
		for ni, r := range placed.nodes {
			if px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H {
				c.SelectStage(ni)
				return true
			}
		}
		best, bd := -1, math.Inf(1)
		for li, pl := range placed.links {
			if len(pl.center) < 2 {
				continue
			}
			if d := sankeyDistToCenter(pl.center, float64(px), float64(py)); d < bd {
				bd, best = d, li
			}
		}
		if best >= 0 && bd <= float64(placed.links[best].width)/2+4 {
			c.SelectFlow(best)
			return true
		}
		if c.flowSelLink >= 0 || c.flowSelPillar >= 0 {
			c.SelectFlow(-1)
			return true
		}
		return false
	}
	return false
}

// flowKey walks the diagram without a pointer: Tab walks pillars,
// arrows walk the bands leaving the pinned pillar, Enter pins the
// hovered band. Reports whether it consumed the key.
func (c *Chart) flowKey(ev *core.KeyEvent) bool {
	if len(c.resolved) == 0 || c.resolved[0].sankey == nil {
		return false
	}
	hasFlow := false
	for _, s := range c.resolved {
		if !s.hidden && s.layer.Mark == MarkSankey && s.sankey != nil {
			hasFlow = true
			break
		}
	}
	if !hasFlow {
		return false
	}
	flow := c.resolved[0].sankey
	switch ev.Key {
	case core.KeyTab:
		next := (c.flowSelPillar + 1) % len(flow.nodes)
		c.SelectStage(next)
		return true
	case core.KeyArrowRight, core.KeyArrowLeft:
		anchor := c.flowSelPillar
		if anchor < 0 {
			anchor = 0
		}
		var cands []int
		for li, fl := range flow.links {
			if ev.Key == core.KeyArrowRight && fl.from == anchor {
				cands = append(cands, li)
			}
			if ev.Key == core.KeyArrowLeft && fl.to == anchor {
				cands = append(cands, li)
			}
		}
		if len(cands) == 0 {
			return false
		}
		next := cands[0]
		for _, li := range cands {
			if li > c.flowSelLink {
				next = li
				break
			}
		}
		c.SelectFlow(next)
		return true
	case core.KeyEnter, core.KeySpace:
		if c.sankeyHot >= 0 {
			c.SelectFlow(c.sankeyHot)
			return true
		}
	}
	return false
}

// updateLegendHot tracks which legend entry the cursor is over, reporting
// whether it changed. The static layer is cached, so the caller's Repaint is
// what actually re-rasterises the key.
func (c *Chart) updateLegendHot(px, py int) bool {
	hot := -1
	if c.ShowLegend {
		hot = c.legendHitAt(c.geometry(), px, py)
	}
	if hot == c.legendHot {
		return false
	}
	c.legendHot = hot
	return true
}

func (c *Chart) clearCrosshair() bool {
	if !c.crosshairOn {
		return false
	}
	c.crosshairOn = false
	c.crosshairCat = -1
	return true
}

// SetLegendHot pins the legend's hover highlight to one entry. Shot and test
// scaffolding, mirroring the role Button.SetHovered plays; -1 clears it.
func (c *Chart) SetLegendHot(i int) {
	if i < -1 || i >= len(c.resolved) {
		i = -1
	}
	if c.legendHot == i {
		return
	}
	c.legendHot = i
	c.RepaintSelf()
}

// SetCrosshairAt pins the crosshair to a position-axis value. Shot and test
// scaffolding, and the entry point a cursor-sync group would drive. Numeric
// only: a categorical slot is pinned through SetHoveredSample.
func (c *Chart) SetCrosshairAt(v float64) {
	c.crosshairX, c.crosshairCat, c.crosshairOn = v, -1, true
	c.Repaint()
}

// ClearCrosshair unpins the readout.
func (c *Chart) ClearCrosshair() {
	if c.clearCrosshair() {
		c.Repaint()
	}
}

// toggleSeries flips one series' visibility. Visibility is keyed by series
// identity, so it survives the next refresh rather than being reset by fresh
// data arriving.
func (c *Chart) toggleSeries(i int) {
	if i < 0 || i >= len(c.resolved) {
		return
	}
	k := c.resolved[i].srcKey
	c.hiddenKeys[k] = !c.hiddenKeys[k]
	c.applyHidden()
}

// isolateSeries shows only the double-clicked series, or restores everything
// when it is already the only visible one. Double-click-to-isolate is the
// legend gesture people reach for on a crowded chart.
func (c *Chart) isolateSeries(i int) {
	if i < 0 || i >= len(c.resolved) {
		return
	}
	target := c.resolved[i].srcKey
	onlyThis := true
	for _, s := range c.resolved {
		if s.srcKey == target {
			continue
		}
		if !c.hiddenKeys[s.srcKey] {
			onlyThis = false
			break
		}
	}
	for _, s := range c.resolved {
		c.hiddenKeys[s.srcKey] = !onlyThis && s.srcKey != target
	}
	c.applyHidden()
}

// ShowAllSeries clears every legend toggle.
func (c *Chart) ShowAllSeries() {
	c.hiddenKeys = map[string]bool{}
	c.applyHidden()
}

// applyHidden pushes the visibility map onto the resolved series and
// re-resolves, because stacking depends on which series are showing.
func (c *Chart) applyHidden() {
	c.rebuild()
	c.Repaint()
}

// ── Zoom ────────────────────────────────────────────────────────────────────

// zoomToPixels sets the visible position domain from a pixel selection and
// publishes the result. On a time axis it also narrows the query and refines
// the bucket, so the server returns finer data rather than the same points
// magnified — semantic zoom rather than cosmetic zoom. The range is only
// published on a temporal axis: on a numeric or categorical axis the numbers
// are not milliseconds, and publishing them as a time range would hand every
// listener a 1970 date.
func (c *Chart) zoomToPixels(fromPx, toPx float64) {
	g := c.geometry()
	a, b := g.xs.invert(fromPx), g.xs.invert(toPx)
	if math.IsNaN(a) || math.IsNaN(b) || a == b {
		c.Repaint()
		return
	}
	if a > b {
		a, b = b, a
	}
	kind := c.effectiveXKind(c.visibleSeries())
	if kind == ScaleBand {
		// A categorical axis has no sub-slot to zoom into: clear the drag
		// selection without setting a domain that changes nothing or
		// publishing category indices as a time range.
		c.Repaint()
		return
	}
	c.setXDomain(a, b)
	if kind != ScaleTime {
		return
	}
	rng := domainRange(a, b)
	c.rangeSelected.Publish(rng)
	c.zoomChanged.Publish(rng)
}

// wheelZoom scales the domain around the cursor, so the value under the
// pointer stays put — the behaviour that makes wheel zoom feel like a
// magnifier rather than a scroll.
func (c *Chart) wheelZoom(px, dy float64, g geom) {
	lo, hi := g.xs.lo, g.xs.hi
	if hi <= lo {
		return
	}
	kind := c.effectiveXKind(c.visibleSeries())
	if kind == ScaleBand {
		return
	}
	anchor := g.xs.invert(px)
	if math.IsNaN(anchor) {
		return
	}
	factor := math.Pow(wheelZoomStep, -dy)
	nlo := anchor - (anchor-lo)*factor
	nhi := anchor + (hi-anchor)*factor
	if nhi-nlo < minZoomSpan {
		return
	}
	c.setXDomain(nlo, nhi)
	if kind != ScaleTime {
		return
	}
	c.zoomChanged.Publish(domainRange(nlo, nhi))
}

// setXDomain pins the visible position range and re-queries when the axis is
// temporal.
func (c *Chart) setXDomain(lo, hi float64) {
	c.xDomain = &[2]float64{lo, hi}
	c.haveGeom = false
	if c.effectiveXKind(c.visibleSeries()) == ScaleTime {
		if c.baseRange == nil {
			r := c.Query.Range
			c.baseRange = &r
		}
		c.Query.Range = domainRange(lo, hi)
		c.Refresh()
	}
	c.Repaint()
}

// ResetZoom restores the fitted domain and the original query range. The
// affordance that calls it is only offered while zoomed — an always-present
// "reset" on an unzoomed chart is a control that does nothing.
func (c *Chart) ResetZoom() {
	if c.xDomain == nil && c.baseRange == nil {
		return
	}
	c.xDomain = nil
	c.haveGeom = false
	if c.baseRange != nil {
		c.Query.Range = *c.baseRange
		c.baseRange = nil
		c.Refresh()
	}
	c.zoomChanged.Publish(c.Query.Range)
	c.Repaint()
}

// Zoomed reports whether the chart is showing a narrowed range.
func (c *Chart) Zoomed() bool { return c.xDomain != nil }

// SetRange narrows the chart to an explicit window — what a shared time-range
// picker drives, and what a brush on another chart wires into.
func (c *Chart) SetRange(r data.Range) {
	if !r.End.After(r.Start) {
		return
	}
	c.Query.Range = r
	c.xDomain = &[2]float64{float64(r.Start.UnixMilli()), float64(r.End.UnixMilli())}
	c.haveGeom = false
	c.Refresh()
	c.Repaint()
}

// domainRange converts a millisecond domain to a time range.
func domainRange(lo, hi float64) data.Range {
	return data.Range{
		Start: time.UnixMilli(int64(lo)),
		End:   time.UnixMilli(int64(hi)),
	}
}

// emitPointClick publishes the sample nearest the click, when one is close
// enough to have been aimed at.
func (c *Chart) emitPointClick(px, py int) {
	g := c.geometry()
	si, idx, ok := c.nearestSample(g, float64(px), float64(py))
	if !ok {
		return
	}
	s := c.resolved[si]
	c.pointClicked.Publish(PointEvent{
		Series: s.label,
		Index:  idx,
		X:      s.xs[idx],
		Y:      s.ys[idx],
		Time:   time.UnixMilli(int64(s.xs[idx])),
	})
}

// nearestSample finds the closest drawn sample to a pixel, within a snap
// radius. Used for click targeting and for the scatter hover readout, where
// nearest-in-both-axes is what the reader means by "that point".
func (c *Chart) nearestSample(g geom, px, py float64) (int, int, bool) {
	if c.Horizontal {
		return 0, 0, false
	}
	best := math.Inf(1)
	bs, bi := -1, -1
	for si := range c.resolved {
		s := c.resolved[si]
		if s.hidden || s.layer.Mark == MarkRule {
			continue
		}
		if s.cats != nil && g.xs.kind == ScaleBand {
			// Categorical samples sit at their slot centres; string
			// coordinates read as NaN, so distance over projected
			// positions would skip every bar and clicks would never land.
			slot := bandSlotAt(g, px)
			if slot < 0 || slot >= len(g.xs.categories) {
				continue
			}
			want := g.xs.categories[slot]
			ys := g.yFor(s.yAxis)
			for i, cat := range s.cats {
				if cat != want {
					continue
				}
				y := ys.project(s.ys[i])
				if math.IsNaN(y) {
					continue
				}
				x := g.xs.bandCenter(slot)
				d := (x-px)*(x-px) + (y-py)*(y-py)
				if d < best {
					best, bs, bi = d, si, i
				}
			}
			continue
		}
		ys := g.yFor(s.yAxis)
		for i := range s.xs {
			x := g.xs.project(s.xs[i])
			y := ys.project(s.ys[i])
			if math.IsNaN(x) || math.IsNaN(y) {
				continue
			}
			d := (x-px)*(x-px) + (y-py)*(y-py)
			if d < best {
				best, bs, bi = d, si, i
			}
		}
	}
	if bs < 0 || best > hoverSnapRadius*hoverSnapRadius {
		return 0, 0, false
	}
	return bs, bi, true
}

// SetHoveredSample pins the readout to a specific sample. Shot and test
// scaffolding, mirroring the role Button.SetHovered plays.
func (c *Chart) SetHoveredSample(seriesIndex, pointIndex int) {
	if seriesIndex < 0 || seriesIndex >= len(c.resolved) {
		return
	}
	s := c.resolved[seriesIndex]
	if pointIndex < 0 || pointIndex >= s.len() {
		return
	}
	c.crosshairX, c.crosshairCat, c.crosshairOn = s.xs[pointIndex], -1, true
	if g := c.geometry(); g.xs.kind == ScaleBand && s.cats != nil &&
		pointIndex < len(s.cats) {
		c.crosshairCat = g.xs.categoryIndex(s.cats[pointIndex])
	}
}

// ── Overlay ─────────────────────────────────────────────────────────────────

// paintOverlay draws the cursor-tracking chrome straight onto the parent
// surface, bypassing the cache so a mouse move never re-rasterises the data.
func (c *Chart) paintOverlay(p painter, g geom, tok theme.Tokens, st chartPalette) {
	// No cursor chrome over the empty state: it owns the chart while shown.
	if c.emptyStateShown() {
		return
	}
	if c.arcOnly() {
		c.paintArcReadout(p, g, st, tok)
		return
	}
	if !rectValid(g.plot) {
		return
	}
	if c.dragging {
		c.paintSelection(p, g, st, tok)
	}
	c.paintFlowReadout(p, g, st, tok)
	if c.crosshairOn {
		c.paintCrosshair(p, g, st, tok)
	}
}

// paintSelection draws the drag-to-zoom rectangle.
func (c *Chart) paintSelection(p painter, g geom, st chartPalette, tok theme.Tokens) {
	fill := st.SelectionFill
	if fill.A == 0 {
		fill = render.WithAlpha(tok.Primary, 0x28)
	}
	border := st.SelectionBorder
	if border.A == 0 {
		border = tok.Primary
	}
	lo, hi := c.dragFromPx, c.dragToPx
	if lo > hi {
		lo, hi = hi, lo
	}
	lo = math.Max(lo, float64(g.plot.X))
	hi = math.Min(hi, float64(g.plot.X+g.plot.W))
	if hi <= lo {
		return
	}
	r := render.Rect{X: int(lo), Y: g.plot.Y, W: int(hi - lo), H: g.plot.H}
	p.roundedRect(r, 0, fill)
	p.line(lo, float64(r.Y), lo, float64(r.Y+r.H), 1, border)
	p.line(hi, float64(r.Y), hi, float64(r.Y+r.H), 1, border)
}

// paintCrosshair draws the position rule, a marker on every series it crosses,
// and the shared readout card.
//
// A shared readout — every series' value at one position — is what a reader
// actually wants from a multi-series chart: comparing series at an instant is
// the question, and a per-point tooltip answers a different one.
func (c *Chart) paintCrosshair(p painter, g geom, st chartPalette, tok theme.Tokens) {
	x := g.xs.project(c.crosshairX)
	if g.xs.kind == ScaleBand {
		// The rule rides the hovered category's slot: there is no numeric
		// coordinate to project on a categorical axis.
		if c.crosshairCat < 0 || c.crosshairCat >= len(g.xs.categories) {
			return
		}
		x = g.xs.bandCenter(c.crosshairCat)
	}
	if math.IsNaN(x) || x < float64(g.plot.X) || x > float64(g.plot.X+g.plot.W) {
		return
	}
	col := st.Crosshair
	if col.A == 0 {
		col = render.WithAlpha(tok.OnSurfaceVariant, 0xB0)
	}
	tk := tok
	p.dashedLine(x, float64(g.plot.Y), x, float64(g.plot.Y+g.plot.H), 1,
		float64(tk.Space(1)), float64(tk.Space(0.75)), col)

	rows := c.readoutRows(g)
	dotR := float64(spaceOr(tk, c.PointRadiusMult, 0.5))
	for _, r := range rows {
		if math.IsNaN(r.px) || math.IsNaN(r.py) {
			continue
		}
		p.circle(r.px, r.py, dotR+1, r.col)
		p.ring(r.px, r.py, dotR+2, 1, tok.SurfaceDim)
	}
	if c.ShowTooltip && len(rows) > 0 {
		c.paintReadout(p, g, rows, st, tok)
	}
}

// readoutRow is one series' contribution to the shared readout.
type readoutRow struct {
	label  string
	value  string
	col    color.RGBA
	px, py float64
	// sortKey orders the readout by value, so the series on top of the chart
	// is on top of the card.
	sortKey float64
}

// paintReadout draws the floating card listing every series at the crosshair.
func (c *Chart) paintReadout(p painter, g geom, rows []readoutRow, st chartPalette, tok theme.Tokens) {
	c.paintReadoutAt(p, g, rows, c.readoutHeader(g), g.xs.project(c.crosshairX), st, tok)
}

// paintReadoutAt draws the readout card beside the anchor x, with an optional
// header line.
func (c *Chart) paintReadoutAt(p painter, g geom, rows []readoutRow, header string, x float64, st chartPalette, tok theme.Tokens) {
	tk := tok
	pad := spaceOr(tk, c.TooltipPadMult, 2)
	gap := tk.Space(0.75)
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall + gap
	dot := tk.Space(1)

	labelW, valueW := 0, 0
	for _, r := range rows {
		if w := render.MeasureUITextWidthSmall(r.label); w > labelW {
			labelW = w
		}
		if w := render.MeasureUITextWidthSmall(r.value); w > valueW {
			valueW = w
		}
	}
	colGap := tk.Space(2)
	bodyW := dot*2 + gap + labelW + colGap + valueW
	if hw := render.MeasureUITextWidthSmall(header); hw > bodyW {
		bodyW = hw
	}
	cardW := pad*2 + bodyW
	cardH := pad*2 + lineH*len(rows)
	if header != "" {
		cardH += lineH
	}

	// Prefer to the right of the crosshair, flipping when it would overflow —
	// the card must never leave the widget, or it clips against a neighbour.
	b := c.Bounds()
	cx := int(x) + spaceOr(tk, c.TooltipPadMult, 2) + tk.Space(1)
	if cx+cardW > b.W {
		cx = int(x) - cardW - tk.Space(2)
	}
	if cx < 0 {
		cx = 0
	}
	cy := g.plot.Y
	if cy+cardH > b.H {
		cy = b.H - cardH
	}
	if cy < 0 {
		cy = 0
	}

	card := render.Rect{X: cx, Y: cy, W: cardW, H: cardH}
	fill := tok.InverseSurface
	if st.TooltipCard != nil && st.TooltipCard.BackgroundColor != nil {
		fill = *st.TooltipCard.BackgroundColor
	}
	textCol := st.TooltipText
	if textCol.A == 0 {
		textCol = tok.InverseOnSurface
	}
	// The readout takes the chart's own shape role so a squared-off chart
	// does not sprout a rounded card, and so a variant that changes the
	// widget's shape carries its overlay with it.
	p.roundedRect(card, theme.ShapeRadius(c.Shape(), card.W, card.H), fill)

	y := cy + pad
	if header != "" {
		p.text(header, cx+pad, y+capH, render.WithAlpha(textCol, 0xC0))
		y += lineH
	}
	for _, r := range rows {
		p.circle(float64(cx+pad+dot), float64(y+capH/2), float64(dot), r.col)
		p.text(r.label, cx+pad+dot*2+gap, y+capH, textCol)
		vw := render.MeasureUITextWidthSmall(r.value)
		p.text(r.value, cx+cardW-pad-vw, y+capH, textCol)
		y += lineH
	}
}

// readoutTimeFormat picks the header precision for a data step: the readout
// shows what the data can actually resolve — seconds on second-resolution
// data, minutes on hourly data — rather than always printing seconds.
func readoutTimeFormat(step time.Duration) string {
	switch {
	case step >= 24*time.Hour:
		return "2 Jan 2006"
	case step < time.Second:
		return "2 Jan 15:04:05.000"
	case step < time.Minute:
		return "2 Jan 15:04:05"
	default:
		return "2 Jan 15:04"
	}
}

// sampleSpacing is the gap between the two resolved samples either side of
// the crosshair in the first visible series, or zero when there is nothing
// to measure (no visible numeric series, or a single sample). The bracket
// around the cursor is what the readout is interpolating across, so its
// width sets the header precision alongside the bucket.
func (c *Chart) sampleSpacing() time.Duration {
	for i := range c.resolved {
		s := c.resolved[i]
		if s.hidden || s.len() == 0 || s.layer.Mark == MarkRule {
			continue
		}
		if s.cats != nil {
			return 0
		}
		n := len(s.xs)
		if n < 2 {
			return 0
		}
		xs := s.xs
		v := c.crosshairX
		lo, hi := 0, n
		for lo < hi {
			mid := (lo + hi) / 2
			if xs[mid] < v {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		var gap float64
		switch {
		case lo <= 0:
			gap = xs[1] - xs[0]
		case lo >= n:
			gap = xs[n-1] - xs[n-2]
		default:
			gap = xs[lo] - xs[lo-1]
		}
		if math.IsNaN(gap) || math.IsInf(gap, 0) || gap <= 0 {
			return 0
		}
		return time.Duration(gap * float64(time.Millisecond))
	}
	return 0
}

// readoutHeader names the position the readout is reporting, plus the
// aggregation it reflects — a chart that has silently grouped by the hour owes
// the reader that fact.
func (c *Chart) readoutHeader(g geom) string {
	var head string
	switch g.xs.kind {
	case ScaleTime:
		t := time.UnixMilli(int64(c.crosshairX)).In(c.location())
		format := "2 Jan 15:04"
		step := c.effectiveBucket()
		if sp := c.sampleSpacing(); sp > 0 && (step <= 0 || sp < step) {
			step = sp
		}
		if step > 0 {
			format = readoutTimeFormat(step)
		}
		head = t.Format(format)
	case ScaleBand:
		if c.crosshairCat >= 0 && c.crosshairCat < len(g.xs.categories) {
			head = g.xs.categories[c.crosshairCat]
		}
	default:
		head = FormatValue(c.crosshairX, g.xUnit)
	}
	if b := c.effectiveBucket(); b > 0 {
		head += "  ·  by " + formatBucket(b)
	}
	return head
}

// effectiveBucket is the aggregation interval the current frames were built
// at, preferring what the source reported over what was requested.
func (c *Chart) effectiveBucket() time.Duration {
	for _, fr := range c.frames {
		if v, ok := fr.Meta["bucket"]; ok {
			if d, ok := v.(time.Duration); ok && d > 0 {
				return d
			}
		}
	}
	return c.Query.Bucket
}

// formatBucket names an interval the way a person would say it.
func formatBucket(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		return trimFloat(d.Hours()/24, 0) + "d"
	case d >= time.Hour:
		return trimFloat(d.Hours(), 0) + "h"
	case d >= time.Minute:
		return trimFloat(d.Minutes(), 0) + "m"
	case d >= time.Second:
		return trimFloat(d.Seconds(), 0) + "s"
	}
	return d.String()
}

// readoutRows collects each visible series' value at the crosshair, sorted by
// value so the card's order matches the chart's vertical order.
func (c *Chart) readoutRows(g geom) []readoutRow {
	var rows []readoutRow
	for si := range c.resolved {
		s := c.resolved[si]
		if s.hidden || s.len() == 0 || s.layer.Mark == MarkRule {
			continue
		}
		i := -1
		px := math.NaN()
		if g.xs.kind == ScaleBand && s.cats != nil {
			// A categorical position names its slot, not a number: report
			// the hovered category's row rather than whatever a binary
			// search over NaN coordinates happens to land on.
			if c.crosshairCat >= 0 && c.crosshairCat < len(g.xs.categories) {
				want := g.xs.categories[c.crosshairCat]
				for j, cat := range s.cats {
					if cat == want {
						i = j
						break
					}
				}
				px = g.xs.bandCenter(c.crosshairCat)
			}
			if i < 0 {
				continue
			}
		} else {
			i = nearestIndex(s.xs, c.crosshairX)
			if i < 0 {
				continue
			}
			px = g.xs.project(s.xs[i])
		}
		ys := g.yFor(s.yAxis)
		value := formatFull(s.format, s.ys[i], s.unit)
		if s.hasBand() && !math.IsNaN(s.los[i]) {
			// A banded series reports its interval, because a mean without
			// its spread is the number that misleads.
			value += "  ±" + formatFull(s.format, (s.his[i]-s.los[i])/2, s.unit)
		}
		rows = append(rows, readoutRow{
			label:   s.label,
			value:   value,
			col:     c.seriesColor(s, chartPaletteFor(theme.Active().Tokens), theme.Active().Tokens),
			px:      px,
			py:      ys.project(s.ys[i]),
			sortKey: s.ys[i],
		})
	}
	// Descending by value: the topmost line in the plot is the topmost row.
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].sortKey > rows[j-1].sortKey; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	if len(rows) > maxReadoutRows {
		rows = rows[:maxReadoutRows]
	}
	return rows
}

// nearestIndex binary-searches an ascending series for the sample closest to
// v. Ascending order is a frame invariant, which is what makes this a search
// rather than a scan — the difference between a smooth crosshair and a
// stuttering one on a dense chart.
func nearestIndex(xs []float64, v float64) int {
	n := len(xs)
	if n == 0 {
		return -1
	}
	lo, hi := 0, n-1
	for lo < hi {
		mid := (lo + hi) / 2
		if xs[mid] < v {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo > 0 && math.Abs(xs[lo-1]-v) <= math.Abs(xs[lo]-v) {
		return lo - 1
	}
	return lo
}

const (
	// minZoomDragPx separates a zoom drag from a click.
	minZoomDragPx = 4
	// wheelZoomStep is the per-notch scale factor.
	wheelZoomStep = 1.2
	// minZoomSpan stops a zoom collapsing to nothing.
	minZoomSpan = 1e-9
	// hoverSnapRadius is how close a click must land to count as aimed at a
	// sample.
	hoverSnapRadius = 20
	// maxReadoutRows caps the shared readout so a hundred-series chart does
	// not paint a card taller than the widget.
	maxReadoutRows = 12
)
