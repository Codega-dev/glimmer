package charts

import (
	"image/color"
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeyPlacedLink is one ribbon: its filled polygon, its width, and its
// outcome. center is the cubic the polygon was widened from, and doubles
// as the hover hit path. Backward links paint in the return lane above
// the band rather than between the pillars.
type sankeyPlacedLink struct {
	poly     [][2]float64
	center   [][2]float64
	width    float64
	outcome  FlowOutcome
	backward bool
	dropout  bool
	value    float64
	median   float64
	from, to int
}

// sankeyPlaced is a flow in pixels: node rects in flow order, ribbon
// polygons in link order, and the column width labels truncate to.
type sankeyPlaced struct {
	nodes []render.Rect
	links []sankeyPlacedLink
	colW  float64
	geom  sankeyGeom
	// gen is set for a general flow: the exact extents, ribbon anchors and
	// captions the funnel's placement has no use for.
	gen *sankeyGenPlaced
}

// sankeyLayoutPlot reserves the legend's own row at the plot bottom: the
// legend paints there (see paintLegend), so ribbons, pillars and captions
// lay out in the reduced plot above it instead of under the key. Below
// the legend's own visibility threshold the plot passes through unchanged.
func sankeyLayoutPlot(plot render.Rect, lineH, gap int) render.Rect {
	if plot.H >= 200 {
		plot.H -= lineH + 2*gap
	}
	return plot
}

// sankeyLayout places a flow in the plot: one column per chain stage in
// frame order, each column top-aligned with its chain stage first and
// its exits below, largest first. Pillar height (stage volume) and band
// thickness (moves) share one linear scale for the whole diagram, so the
// bands entering a pillar tile within its height and the eye can audit
// the chart. A header above the band carries stage captions and dwell bars;
// backward moves leave by a return lane above the band. An empty
// placement means the plot has no room.
func sankeyLayout(flow sankeyFlow, plot render.Rect) sankeyPlaced {
	return sankeyLayoutLayer(flow, plot, Layer{})
}

// sankeyLayoutLayer is sankeyLayout with the layer's Space multiples.
func sankeyLayoutLayer(flow sankeyFlow, plot render.Rect, l Layer) sankeyPlaced {
	g, units := sankeyGeometry(flow, plot, l)
	if g.ncol == 0 {
		return sankeyPlaced{}
	}
	placed := sankeyPlaceTop(flow, plot, g.bandH, g.colW, g.nodeW, units, g.k, g.gapPx, g.bandTop)
	placed.geom = g
	return placed
}

// sankeyGeom is a flow's layout geometry: everything place needs plus
// the shared linear scale. The compare trace reuses the current
// diagram's scale so last week reads at the same pixels-per-unit.
type sankeyGeom struct {
	ncol               int
	bandH, colW, nodeW float64
	gapPx, bandTop, k  float64
}

// sankeyGeometry solves a flow's geometry without placing it.
func sankeyGeometry(flow sankeyFlow, plot render.Rect, l Layer) (sankeyGeom, []float64) {
	var g sankeyGeom
	for _, nd := range flow.nodes {
		if nd.col+1 > g.ncol {
			g.ncol = nd.col + 1
		}
	}
	if g.ncol == 0 || plot.W <= 0 || plot.H <= 0 {
		return g, nil
	}
	tk := theme.Active().Tokens
	nodeWTarget := float64(tk.Space(flowNodeWidthMult(l)))
	g.gapPx = float64(tk.Space(flowNodeGapMult(l)))
	bandMin := float64(tk.Space(flowBandMinMult(l)))
	if bandMin < 2 {
		bandMin = 2
	}
	hasBack := false
	for _, fl := range flow.links {
		if fl.backward {
			hasBack = true
			break
		}
	}
	headerH := float64(tk.Space(17))
	if l.ShowDwell {
		// Name, headline count, context, spill, dwell bar, dwell text:
		// six short lines before the band may start, so captions and
		// the return lane never share pixels.
		headerH = float64(tk.Space(22))
	}
	returnH := 0.0
	if hasBack {
		returnH = float64(tk.Space(7))
	}
	legendH := float64(tk.Space(8))
	g.bandH = float64(plot.H) - headerH - returnH - legendH
	if g.bandH < 1 {
		// Shed chrome before legibility: drop the legend, then the
		// return lane, then the header — never the band.
		g.bandH = float64(plot.H) - headerH - returnH
		if g.bandH < 1 {
			g.bandH = float64(plot.H) - headerH
		}
		if g.bandH < 1 {
			g.bandH = float64(plot.H)
			headerH, returnH = 0, 0
		}
	}
	g.colW = float64(plot.W) / float64(g.ncol)
	if frac := l.NodeWidthFrac; frac > 0 {
		// Column-fraction mode: pillars take a share of their column,
		// clamped to the column and the hairline.
		g.nodeW = g.colW * frac
		if g.nodeW < sankeyHairline {
			g.nodeW = sankeyHairline
		}
		if g.nodeW > g.colW {
			g.nodeW = g.colW
		}
	} else {
		g.nodeW = g.colW * sankeyNodeWFrac
		if g.nodeW > nodeWTarget {
			g.nodeW = nodeWTarget
		}
		if g.nodeW < float64(tk.Space(sankeyNodeWMinMult)) {
			g.nodeW = float64(tk.Space(sankeyNodeWMinMult))
		}
		if g.nodeW > float64(tk.Space(sankeyNodeWMaxMult)) {
			g.nodeW = float64(tk.Space(sankeyNodeWMaxMult))
		}
		if g.nodeW > g.colW {
			g.nodeW = g.colW
		}
	}
	units := make([]float64, len(flow.nodes))
	for i, nd := range flow.nodes {
		if nd.size > 0 {
			units[i] = nd.size
		}
	}
	// One linear scale: the tallest column (units plus its fixed gap
	// share) exactly fills the band.
	sums := make([]float64, g.ncol)
	gaps := make([]float64, g.ncol)
	for i, nd := range flow.nodes {
		sums[nd.col] += units[i]
	}
	for c := 0; c < g.ncol; c++ {
		n := 0
		for _, nd := range flow.nodes {
			if nd.col == c {
				n++
			}
		}
		if n > 1 {
			gaps[c] = float64(n-1) * g.gapPx
		}
	}
	g.k = sankeyScale(g.bandH, sums, gaps)
	g.bandTop = float64(plot.Y) + (float64(plot.H) - g.bandH - legendH)
	if g.bandTop < float64(plot.Y) {
		g.bandTop = float64(plot.Y)
	}
	return g, units
}

// sankeyScale solves pixels-per-unit so the tallest column (units plus
// its fixed gap share) exactly fills the band. All-zero units still
// yield hairlines, so a zero scale falls back to 1.
func sankeyScale(bandH float64, sums, gaps []float64) float64 {
	best := 0.0
	for c := range sums {
		if sums[c] > best {
			best = sums[c]
		}
	}
	if best <= 0 {
		return 1
	}
	k := bandH / best
	argmax := 0
	for c := range sums {
		if sums[c]*k+gaps[c] > sums[argmax]*k+gaps[argmax] {
			argmax = c
		}
	}
	if sums[argmax] <= 0 {
		return 1
	}
	return (bandH - gaps[argmax]) / sums[argmax]
}

// flowNodeWidthMult resolves the pillar-width Space multiple: the layer
// override when set, else the 3.5 design default (14px at base 4 — a slim
// capsule; pillars carry no inside labels, so the old 26px floor is gone).
func flowNodeWidthMult(l Layer) float64 {
	if l.NodeWidthMult > 0 {
		return l.NodeWidthMult
	}
	return flowNodeWidthDefault
}

// flowNodeWidthDefault is the pillar-width multiple the widget owns.
const flowNodeWidthDefault = 3.5

// flowNodeGapMult resolves the stacked-pillar gutter multiple (default
// 6 → 24px between stacked pillars in one column).
func flowNodeGapMult(l Layer) float64 {
	if l.NodeGapMult > 0 {
		return l.NodeGapMult
	}
	return 6
}

// flowBandMinMult resolves the trace floor multiple (default 0.5 → 2px).
func flowBandMinMult(l Layer) float64 {
	if l.BandMinMult > 0 {
		return l.BandMinMult
	}
	return 0.5
}

// flowInsideOver resolves the band thickness above which the percentage
// and count sit inside the band (default sankeyInsideOverMult).
func flowInsideOver(l Layer) float64 {
	if l.InsideLabelOver > 0 {
		return l.InsideLabelOver
	}
	return float64(theme.Active().Tokens.Space(sankeyInsideOverMult))
}

// sankeyPillarColor returns the pillar fill: chain stages ride the Primary
// ramp by depth (ordered stages are a ramp, not categories, read live
// off the seed so a theme edit cascades); terminal exits paint Error.
func sankeyPillarColor(tk theme.Tokens, col, ncol int) color.RGBA {
	ls := []float64{0.66, 0.575, 0.49, 0.405, 0.32}
	if _, _, l := render.RGBToHSL(tk.Primary); l > 0.6 {
		ls = []float64{0.44, 0.52, 0.60, 0.68, 0.76}
	}
	if ncol <= 1 {
		return render.ToneShift(tk.Primary, ls[2], 0.5)
	}
	f := float64(col) / float64(ncol-1)
	idx := int(f*float64(len(ls)-1) + 0.5)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(ls) {
		idx = len(ls) - 1
	}
	return render.ToneShift(tk.Primary, ls[idx], 0.5)
}

// sankeyPlace stacks each column from the band top and joins anchors
// with ribbons. Columns justify across the full band (see sankeyPlaceTop);
// anchors stack from each node's top edge so band edges tile the pillar:
// the bands entering a pillar sum to its height.
// Widths stay on the shared linear scale rather than shrinking to fit,
// so a ribbon's width always means the same count. Backward links route
// through the return lane above the band.
func sankeyPlace(flow sankeyFlow, plot render.Rect, bandH, colW, nodeW float64, units []float64, k float64) sankeyPlaced {
	tk := theme.Active().Tokens
	gapPx := float64(tk.Space(sankeyStackGapMult))
	return sankeyPlaceTop(flow, plot, bandH, colW, nodeW, units, k, gapPx, float64(plot.Y))
}

func sankeyPlaceTop(flow sankeyFlow, plot render.Rect, bandH, colW, nodeW float64, units []float64, k, gapPx, bandTop float64) sankeyPlaced {
	ncol := 0
	for _, nd := range flow.nodes {
		if nd.col+1 > ncol {
			ncol = nd.col + 1
		}
	}
	placed := sankeyPlaced{colW: colW, nodes: make([]render.Rect, len(flow.nodes))}
	// Justify columns across the full band: each column's slack (band
	// minus its stacked content) splits half into a leading gap and half
	// into wider gutters, so short columns breathe down the whole height
	// instead of cramming at the top — yet every multi-node column still
	// ends with the band bottom. The design gutter is a floor: the
	// tallest column keeps byte-identical placement (no leading, gutters
	// untouched). Pillar heights are untouched — slack becomes space,
	// never stretched nodes — so the scale stays honest. Singletons
	// center on their slack.
	colCount := map[int]int{}
	colSum := map[int]float64{}
	for i, nd := range flow.nodes {
		colCount[nd.col]++
		colSum[nd.col] += units[i]
	}
	startY := map[int]float64{}
	stepY := map[int]float64{}
	for c, n := range colCount {
		slack := bandH - (colSum[c]*k + float64(n-1)*gapPx)
		if slack < 0 {
			slack = 0
		}
		g := gapPx
		if n > 1 {
			g += (slack / 2) / float64(n-1)
		}
		startY[c] = bandTop + slack/2
		stepY[c] = g
	}
	yByCol := map[int]float64{}
	for i, nd := range flow.nodes {
		y, ok := yByCol[nd.col]
		if !ok {
			y = startY[nd.col]
		} else {
			y += stepY[nd.col]
		}
		h := units[i] * k
		if h < sankeyHairline {
			h = sankeyHairline
		}
		cx := float64(plot.X) + (float64(nd.col)+0.5)*colW
		placed.nodes[i] = render.Rect{
			X: int(cx - nodeW/2), Y: int(y),
			W: int(nodeW), H: int(h),
		}
		yByCol[nd.col] = y + h
	}
	if len(flow.links) == 0 {
		return placed
	}
	tk := theme.Active().Tokens
	bandMin := 2.0
	if tk.SpacingBase > 0 {
		if m := float64(tk.Space(1)) / 2; m > bandMin {
			bandMin = m
		}
	}
	width := func(v float64) float64 {
		w := v * k
		if w < bandMin {
			return bandMin
		}
		return w
	}
	// Anchors stack each node's ribbons around its centre, ordered by the
	// far end's column so ribbons to neighbouring columns leave first and
	// crossings stay local. The stack may overhang a small node — widths
	// stay on the global flow scale rather than shrinking to fit, so a
	// ribbon's width always means the same count.
	outIdx := make([][]int, len(flow.nodes))
	inIdx := make([][]int, len(flow.nodes))
	for li, fl := range flow.links {
		outIdx[fl.from] = append(outIdx[fl.from], li)
		inIdx[fl.to] = append(inIdx[fl.to], li)
	}
	for i := range flow.nodes {
		sort.Slice(outIdx[i], func(a, b int) bool {
			fa, fb := flow.links[outIdx[i][a]], flow.links[outIdx[i][b]]
			if flow.nodes[fa.to].col != flow.nodes[fb.to].col {
				return flow.nodes[fa.to].col < flow.nodes[fb.to].col
			}
			return fa.to < fb.to
		})
		sort.Slice(inIdx[i], func(a, b int) bool {
			fa, fb := flow.links[inIdx[i][a]], flow.links[inIdx[i][b]]
			if flow.nodes[fa.from].col != flow.nodes[fb.from].col {
				return flow.nodes[fa.from].col < flow.nodes[fb.from].col
			}
			return fa.from < fb.from
		})
	}
	outY := make([]float64, len(flow.links))
	inY := make([]float64, len(flow.links))
	// Anchors stack from each pillar's top edge — and clamp to its span
	// as a backstop, so a stack that overshoots its (understocked)
	// pillar piles at its foot instead of invading the legend or the
	// next column. Widths stay truthful; only positions approximate.
	anchor := func(top, bot, y, w float64) float64 {
		c := y + w/2
		if c-w/2 < top {
			c = top + w/2
		}
		if c+w/2 > bot+1e-6 {
			c = bot - w/2
		}
		if c-w/2 < top && c+w/2 > bot {
			c = (top + bot) / 2
		}
		return c
	}
	for i := range flow.nodes {
		top := float64(placed.nodes[i].Y)
		bot := top + float64(placed.nodes[i].H)
		if len(outIdx[i]) > 0 {
			y := top
			for _, li := range outIdx[i] {
				if flow.links[li].backward {
					continue
				}
				w := width(flow.links[li].value)
				outY[li] = anchor(top, bot, y, w)
				y += w
			}
		}
		if len(inIdx[i]) > 0 {
			y := top
			for _, li := range inIdx[i] {
				if flow.links[li].backward {
					continue
				}
				w := width(flow.links[li].value)
				inY[li] = anchor(top, bot, y, w)
				y += w
			}
		}
	}
	// Backward links anchor at pillar tops and share the return lane
	// above the band, stacked in link order.
	backY := map[int]float64{}
	placed.links = make([]sankeyPlacedLink, 0, len(flow.links))
	for li, fl := range flow.links {
		a := placed.nodes[fl.from]
		b := placed.nodes[fl.to]
		w := width(fl.value)
		if fl.backward {
			laneY := bandTop - float64(tk.Space(3))
			if laneY < float64(plot.Y) {
				laneY = float64(plot.Y)
			}
			ax := float64(a.X + a.W/2)
			bx := float64(b.X + b.W/2)
			off := backY[fl.from]
			backY[fl.from] = off + w + 2
			cy := laneY - off
			center := [][2]float64{{ax, float64(a.Y)}, {ax, cy}, {bx, cy}, {bx, float64(b.Y)}}
			placed.links = append(placed.links, sankeyPlacedLink{
				center: center,
				width:  w, outcome: fl.outcome, backward: true,
				dropout: fl.dropout, value: fl.value, median: fl.median,
				from: fl.from, to: fl.to,
			})
			continue
		}
		center := sankeyCurveCenter(
			float64(a.X+a.W), outY[li],
			float64(b.X), inY[li])
		placed.links = append(placed.links, sankeyPlacedLink{
			poly: sankeyCurvePoly(center, w), center: center,
			width: w, outcome: fl.outcome, backward: false,
			dropout: fl.dropout, value: fl.value, median: fl.median,
			from: fl.from, to: fl.to,
		})
	}
	return placed
}

// flowHasDwell reports whether a resolved series carries any measured
// dwell. The header reserves room for dwell bars and lines only when
// there is dwell to show — otherwise that space returns to the band.
func flowHasDwell(s series) bool {
	for _, d := range s.dwell {
		if !math.IsNaN(d) {
			return true
		}
	}
	return false
}
