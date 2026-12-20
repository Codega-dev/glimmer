package charts

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeySubText is a node's second line: count with median dwell for
// chain stages (plus p90 when the layer asks for it), the bare count
// for exits, which carry no dwell.
func sankeySubText(nd sankeyNode) string {
	if nd.terminal {
		return formatFunnelCount(nd.value)
	}
	return funnelCountText(nd.value, nd.dwell)
}

// flowPctText renders a band's share of its source stage, or "" when
// the base is zero or unmeasured — a share of an empty stage is
// undefined, never zero, and callers drop it rather than printing a dash.
// Under 100% reads one decimal ("82.0%"); triple digits drop the dust
// ("2325%", never "2325.0%").
func flowPctText(v, base float64) string {
	if math.IsNaN(v) || math.IsNaN(base) || base <= 0 {
		return ""
	}
	p := v / base * 100
	if p >= 99.95 {
		return strconv.FormatFloat(p, 'f', 0, 64) + "%"
	}
	return strconv.FormatFloat(p, 'f', 1, 64) + "%"
}

// paintSankey draws the diagram: tonal outcome bands first so the pillars
// sit on top, then stage captions with dwell bars above, band labels
// inside bands wide enough to hold them, and a legend below. Chain
// pillars ride the Primary ramp by depth; terminal exits paint Error;
// bands rest tonal and light up to the solid role on hover or pin. The
// touched band stays lit while the rest fades toward the surface.
func (c *Chart) paintSankey(p painter, g geom, s series, col color.RGBA) {
	c.paintSankeyAt(p, g, s, col, -1)
}

// paintSankeyAt is paintSankey with a hot ribbon: the link index within
// the placed links, or -1. paintSeries passes the chart's hover state;
// tests paint cold diagrams through paintSankey.
func (c *Chart) paintSankeyAt(p painter, g geom, s series, col color.RGBA, hot int) {
	c.paintSankeyAtNode(p, g, s, col, hot, -1)
}

// paintSankeyAtNode is paintSankeyAt with a hot node as well: a general
// flow lights the node's ribbons (the workflow flow has no node hover).
func (c *Chart) paintSankeyAtNode(p painter, g geom, s series, col color.RGBA, hot, node int) {
	flow := s.sankey
	placed, ok := sankeyPlacedFor(s, g)
	if !ok {
		return
	}
	_ = col
	if flow.general {
		c.paintSankeyGeneral(p, g, s, placed, hot, node)
		return
	}
	tk := theme.Active().Tokens
	gap := tk.Space(1)
	lineH := render.UITextHeightSmall
	capH := render.UICapHeightSmall()
	ncol := 0
	for _, nd := range flow.nodes {
		if nd.col+1 > ncol {
			ncol = nd.col + 1
		}
	}
	insideOver := flowInsideOver(s.layer)
	// Dimming fades toward the surface instead of toward transparency:
	// tonal bands would otherwise vanish entirely rather than reading
	// as quiet.
	// clampX keeps a caption of width w inside the plot horizontally
	// instead of bleeding off the edge.
	st := &sankeyPaint{
		p: p, g: g, s: s, hot: hot, flow: flow, placed: placed,
		tk: tk, gap: gap, lineH: lineH, capH: capH, ncol: ncol,
		insideOver: insideOver,
		ground:     c.Fill.Or(chartSurfaceFill(tk)),
		spill:      map[int][]string{},
		barY:       map[int]int{},
	}
	st.paintSankeyGuides()
	st.paintSankeyBands()
	st.paintSankeyPillars()
	st.paintSankeyBandLabels()
	st.paintSankeyHomeCaptions()
	st.paintSankeyExitCaptions()
	wantLines, keptLines := st.paintKeptCaptions()
	st.paintDwellBars(wantLines, keptLines)
	st.paintCompareTrace(c)
	st.paintLegend(c)
}

// sankeyPaint carries the resolved flow and theme values paintSankeyAt's
// section painters share.
type sankeyPaint struct {
	p          painter
	g          geom
	s          series
	hot        int
	flow       *sankeyFlow
	placed     sankeyPlaced
	tk         theme.Tokens
	ground     color.RGBA
	gap        int
	lineH      int
	capH       int
	ncol       int
	insideOver float64
	caps       []sankeyOutsideLabel
	bandSaved  []sankeyOutsideLabel
	bandCaps   []sankeyOutsideLabel
	spill      map[int][]string
	barY       map[int]int
	entry      float64
	maxDwell   float64
	showDwell  bool
}

// dim fades a tone toward the surface so quiet bands read as quiet.
func (st *sankeyPaint) dim(cl color.RGBA) color.RGBA {
	return render.ApplyStateLayer(st.tk.Surface, cl, sankeyDimOpacity)
}

// clampX keeps a caption of width w inside the plot horizontally.
func (st *sankeyPaint) clampX(x, w int) int {
	right := st.g.plot.X + st.g.plot.W
	if w >= st.g.plot.W {
		return st.g.plot.X
	}
	if x < st.g.plot.X {
		return st.g.plot.X
	}
	if x+w > right {
		return right - w
	}
	return x
}

// touched reports whether node i touches the hot link.
func (st *sankeyPaint) touched(i int) bool {
	if st.hot < 0 || st.hot >= len(st.placed.links) {
		return false
	}
	pl := st.placed.links[st.hot]
	return i == pl.from || i == pl.to
}

// addCap collects a caption candidate for whole-caption culling.
func (st *sankeyPaint) addCap(x, base int, text string, ink color.RGBA, bold bool, node, avail int) {
	text = truncateSmall(text, avail)
	st.caps = append(st.caps, sankeyOutsideLabel{
		x: x, base: base,
		w:    render.MeasureUITextWidthSmall(text),
		text: text, ink: ink, bold: bold, node: node, seq: len(st.caps),
	})
}

// addCountCap collects a headline numeral in the Display-role face.
func (st *sankeyPaint) addCountCap(x, base int, text string, ink color.RGBA, node int) {
	st.caps = append(st.caps, sankeyOutsideLabel{
		x: x, base: base,
		w:    flowCountWidth(text),
		text: text, ink: ink, bold: true, node: node, seq: len(st.caps), count: true,
	})
}

// sankeyBandVerb names a band's outcome for its label.
func sankeyBandVerb(pl sankeyPlacedLink) string {
	switch pl.outcome {
	case OutcomeReopened:
		return "reopened"
	case OutcomeExited:
		return "exited"
	default:
		if pl.dropout {
			return "resolved"
		}
		return "advanced"
	}
}

// paintSankeyGuides draws the column guides behind everything.
func (st *sankeyPaint) paintSankeyGuides() {
	// Column guides go down first, behind everything, when the layer
	// asks for them.
	if st.s.layer.ShowColumnLines {
		for c := 0; c <= st.ncol; c++ {
			x := float64(st.g.plot.X) + float64(c)*st.placed.colW
			st.p.dashedLine(x, float64(st.g.plot.Y), x, float64(st.g.plot.Y+st.g.plot.H), 1, 5, 5, st.tk.OutlineVariant)
		}
	}
}

// paintSankeyBands draws the flow bands; the return lane strokes round.
func (st *sankeyPaint) paintSankeyBands() {
	// Bands first: one translucent grey at rest, solid grey when lit.
	// The return lane strokes round — one capsule, not a mitered octagon.
	for li, pl := range st.placed.links {
		lit := st.hot >= 0 && li == st.hot
		lc := render.WithOpacity(st.tk.Outline, 0.45)
		if lit {
			lc = st.tk.Outline
		}
		if st.hot >= 0 && !lit {
			lc = st.dim(lc)
		}
		if pl.backward {
			st.p.polyline(pl.center, pl.width, lc)
			continue
		}
		st.p.fillPolygon(pl.poly, lc)
	}
}

// paintSankeyPillars draws one grey pillar per node over the bands.
func (st *sankeyPaint) paintSankeyPillars() {
	// Pillars on top: every pillar the same grey, exits included — the
	// captions name the states, so no outcome tint is needed.
	for i := range st.flow.nodes {
		r := st.placed.nodes[i]
		fill := st.tk.Outline
		if st.hot >= 0 && !st.touched(i) {
			fill = st.dim(fill)
		}
		rad := r.W / 2
		if half := r.H / 2; rad > half {
			rad = half
		}
		if st.s.layer.SquareNodes {
			rad = 0
		}
		st.p.roundedRect(r, rad, fill)
	}
}

// paintSankeyBandLabels collects band labels, spilling thin bands to their
// target captions.
func (st *sankeyPaint) paintSankeyBandLabels() {
	// Band labels: percentage and count inside bands wide enough;
	// thinner bands spill their numbers to the target caption below.
	// The end-state band reads "resolved"; side exits read "exited".
	// Every label — band, caption, lane — is a cull candidate, so a
	// band label never prints over a caption.
	// barY records each home node's dwell-bar origin, set while its
	// caption lines are collected (spill lines push it down) and read
	// when bars draw under fully-kept captions only.
	// addCountCap collects a headline numeral in the Display-role face. Counts
	// are short, so there is nothing worth truncating: the honest width
	// goes to the cull, which arbitrates collisions.
	// Band labels queue behind captions: on a collision the caption —
	// which names the state — wins and the redundant band numbers yield.
	// The band loop appends to a side slice that merges after the
	// captions, so input order (and collision priority) is captions
	// first, bands second.
	st.bandSaved = st.caps
	st.caps = nil
	for li, pl := range st.placed.links {
		from := st.flow.nodes[pl.from]
		pct := flowPctText(pl.value, from.value)
		count := formatFunnelCount(pl.value)
		verb := sankeyBandVerb(pl)
		// Grey bands always take dark text, lit or not.
		ink := st.tk.OnSurface
		if st.hot >= 0 && li != st.hot {
			ink = st.dim(ink)
		}
		lx, ly := 0, 0
		if pl.backward && len(pl.center) == 4 {
			// The U's top span, not a path corner: the label rides
			// the return lane it names.
			lx = int((pl.center[1][0] + pl.center[2][0]) / 2)
			ly = int((pl.center[1][1] + pl.center[2][1]) / 2)
		} else if len(pl.center) > 0 {
			mid := pl.center[len(pl.center)/2]
			lx, ly = int(mid[0]), int(mid[1])
		}
		// A thin return lane still earns its label when the span is
		// wide: the one-liner needs a line height of thickness, not
		// the forty pixels a two-line band label wants. Below even
		// that, the label rides above the lane and lets the header
		// cull arbitrate the room.
		laneLabel := pl.backward && len(pl.center) == 4 && pl.width >= float64(st.lineH)
		if pl.backward && len(pl.center) == 4 && !laneLabel && pl.width >= 2 {
			span := math.Abs(pl.center[2][0] - pl.center[1][0])
			laneTop := (pl.center[1][1]+pl.center[2][1])/2 - pl.width/2
			share := ""
			if pct != "" {
				share = " · " + pct + " of " + from.name
			}
			line := "Reopened · " + count + share
			laneInk := st.tk.OnSurface
			if st.hot >= 0 {
				laneInk = st.dim(laneInk)
			}
			lx := int((pl.center[1][0] + pl.center[2][0]) / 2)
			lw := render.MeasureUITextWidthSmall(line)
			st.addCap(lx-lw/2, int(laneTop)-2, line, laneInk, false, -(li + 1), int(span)-st.gap)
			continue
		}
		if (pl.width >= st.insideOver || laneLabel) && len(pl.center) > 0 {
			if pl.backward && len(pl.center) == 4 {
				// The return lane names itself like the design — but a
				// thin lane earns its label on span, not thickness: the
				// one-liner only needs a line height to sit in.
				span := math.Abs(pl.center[2][0] - pl.center[1][0])
				share := ""
				if pct != "" {
					share = " · " + pct + " of " + from.name
				}
				line := "Reopened · " + count + share
				if !math.IsNaN(pl.median) {
					if d := formatDwell(pl.median); d != "" {
						line += " · median " + d
					}
				}
				laneInk := st.tk.OnSurface
				if st.hot >= 0 && li != st.hot {
					laneInk = st.dim(laneInk)
				}
				if render.MeasureUITextWidthSmall(line) <= int(span)-st.gap {
					st.addCap(lx-render.MeasureUITextWidthSmall(line)/2, ly+st.capH/2, line, laneInk, false, -(li + 1), int(span)-st.gap)
					continue
				}
				if pl.width >= float64(2*st.lineH+st.gap) {
					// The span is short but the lane is tall: stack the
					// percentage over the count line like a forward band.
					sub := count + " reopened" + share
					if !math.IsNaN(pl.median) {
						if d := formatDwell(pl.median); d != "" {
							sub += " · " + d
						}
					}
					sub = truncateSmall(sub, int(span)-st.gap)
					subW := render.MeasureUITextWidthSmall(sub)
					if pct == "" {
						st.addCap(lx-subW/2, ly+st.capH/2, sub, laneInk, false, -(li + 1), int(span)-st.gap)
						continue
					}
					pctW := render.MeasureUITextWidthSmall(pct)
					st.addCap(lx-pctW/2, ly-st.lineH/2+st.capH/2, pct, laneInk, false, -(li + 1), int(span)-st.gap)
					st.addCap(lx-subW/2, ly+st.lineH/2+st.capH/2, sub, laneInk, false, -(li + 1), int(span)-st.gap)
					continue
				}
				line = truncateSmall(line, int(span)-st.gap)
				st.addCap(lx-render.MeasureUITextWidthSmall(line)/2, ly+st.capH/2, line, laneInk, false, -(li + 1), int(span)-st.gap)
				continue
			}
			pctW := render.MeasureUITextWidthSmall(pct)
			sub := count + " " + verb
			if pl.backward && !math.IsNaN(pl.median) {
				if d := formatDwell(pl.median); d != "" {
					sub += " · median " + d
				}
			}
			if pct == "" {
				subW := render.MeasureUITextWidthSmall(sub)
				st.addCap(lx-subW/2, ly+st.capH/2, sub, ink, false, -(li + 1), int(st.placed.colW))
				continue
			}
			subW := render.MeasureUITextWidthSmall(sub)
			st.addCap(lx-pctW/2, ly-st.lineH/2+st.capH/2, pct, ink, false, -(li + 1), int(st.placed.colW))
			st.addCap(lx-subW/2, ly+st.lineH/2+st.capH/2, sub, ink, false, -(li + 1), int(st.placed.colW))
			continue
		}
		// A thin return lane spills nothing onto its home pillar: the
		// composition line ("820 new · 95 reopened") already names the
		// count, and repeating it beside the percent would read twice.
		if pl.backward && st.flow.nodes[pl.to].home {
			continue
		}
		if pct == "" {
			st.spill[pl.to] = append(st.spill[pl.to], count+" "+verb)
			continue
		}
		st.spill[pl.to] = append(st.spill[pl.to], count+" · "+pct+" "+verb)
	}
	st.bandCaps = st.caps
	st.caps = st.bandSaved
}

// paintSankeyHomeCaptions collects the stage captions above home pillars.
func (st *sankeyPaint) paintSankeyHomeCaptions() {
	// Stage captions above each home pillar with dwell bars; exit
	// captions beside their pillar. Colliding captions drop whole.
	st.entry = 0.0
	for _, nd := range st.flow.nodes {
		if nd.home && nd.col == 0 {
			st.entry = sval(nd.value)
			break
		}
	}
	st.maxDwell = 0.0
	for _, nd := range st.flow.nodes {
		if !nd.terminal && !math.IsNaN(nd.dwell) && nd.dwell > st.maxDwell {
			st.maxDwell = nd.dwell
		}
	}
	// Small boxes shed features, never legibility: below ~280px the
	// dwell bars go, below ~200px captions collapse to name+count.
	st.showDwell = st.g.plot.H >= 280
	for i, nd := range st.flow.nodes {
		if !nd.home {
			continue
		}
		// An empty stage keeps its 2px tick and stays silent: no
		// stock and no flow is a positional tick, not a labeled fact.
		if sval(nd.value) <= 0 && !nd.linked {
			continue
		}
		r := st.placed.nodes[i]
		cx := r.X + r.W/2
		y := st.g.plot.Y
		name := truncateSmall(nd.name, int(st.placed.colW)-2*st.gap)
		nameW := render.MeasureUITextWidthSmall(name)
		st.addCap(st.clampX(cx-nameW/2, nameW), y+st.capH, name, st.tk.OnSurface, true, i, int(st.placed.colW))
		// The count is a headline; the context line under it says what
		// it is ("entered the window", "820 new · 95 reopened", "82.0%
		// of entry") — the way the design sets "1,000" over its story.
		big := formatFunnelCount(nd.value)
		bigW := flowCountWidth(big)
		countTop := y + st.lineH
		st.addCountCap(st.clampX(cx-bigW/2, bigW), countTop+flowCountBaseline(), big, st.tk.OnSurface, i)
		ctxTop := countTop + flowCountHeight()
		// The composition line names the stock: new arrivals plus
		// reopened returns when the links say so ("820 new · 95
		// reopened"), else the count with its share of entry.
		inAdv, inReo := 0.0, 0.0
		for _, fl := range st.flow.links {
			if fl.to != i || math.IsNaN(fl.value) {
				continue
			}
			if fl.backward {
				inReo += fl.value
			} else if !fl.dropout {
				inAdv += fl.value
			}
		}
		ctx := ""
		if nd.col > 0 && inReo > 0 {
			// A stage fed from both directions names the mix.
			parts := []string{}
			if inAdv > 0 {
				parts = append(parts, formatFunnelCount(inAdv)+" new")
			}
			parts = append(parts, formatFunnelCount(inReo)+" reopened")
			ctx = strings.Join(parts, " · ")
		} else if st.entry > 0 && nd.col > 0 {
			if share := flowPctText(nd.value, st.entry); share != "" {
				ctx = share + " of st.entry"
			}
		} else if nd.col == 0 {
			ctx = "entered the window"
			if inReo > 0 {
				// Prefer the informative fit: full, short, bare.
				avail := int(st.placed.colW) + st.gap
				full := ctx + " · " + formatFunnelCount(inReo) + " reopened"
				short := "entered · " + formatFunnelCount(inReo) + " reopened"
				ctx = "entered"
				if render.MeasureUITextWidthSmall(short) <= avail {
					ctx = short
				}
				if render.MeasureUITextWidthSmall(full) <= avail {
					ctx = full
				}
			}
		}
		// Truncate before centering: the cull rects must reflect the
		// drawn extents, or neighbors just touch and nobody yields.
		ctx = truncateSmall(ctx, int(st.placed.colW)+st.gap)
		cw := render.MeasureUITextWidthSmall(ctx)
		lineTop := ctxTop
		if ctx != "" {
			st.addCap(st.clampX(cx-cw/2, cw), lineTop+st.capH, ctx, st.tk.OnSurfaceVariant, false, i, int(st.placed.colW)+st.gap)
			lineTop += st.lineH
		}
		// Thin-band numbers get their own line under the context
		// instead of stretching it into the next column.
		for _, extra := range st.spill[i] {
			ew := render.MeasureUITextWidthSmall(extra)
			st.addCap(st.clampX(cx-ew/2, ew), lineTop+st.capH/2, extra, st.tk.OnSurfaceVariant, false, i, int(st.placed.colW)+st.gap)
			lineTop += st.lineH
		}
		wantBar := st.showDwell && st.s.layer.ShowDwell && !math.IsNaN(nd.dwell) && st.maxDwell > 0
		if wantBar {
			by := lineTop + st.gap
			dt := "median " + formatDwell(nd.dwell) + " in stage"
			if st.s.layer.DwellStat == DwellMedianP90 && !math.IsNaN(nd.p90) {
				dt += " · p90 " + formatDwell(nd.p90)
			}
			dt = truncateSmall(dt, int(st.placed.colW))
			dtw := render.MeasureUITextWidthSmall(dt)
			st.addCap(st.clampX(cx-dtw/2, dtw), by+st.lineH+st.capH/2, dt, st.tk.OnSurfaceVariant, false, i, int(st.placed.colW))
			st.barY[i] = by
		} else if nd.terminal {
			tn := "terminal — no dwell"
			tw := render.MeasureUITextWidthSmall(tn)
			st.addCap(st.clampX(cx-tw/2, tw), lineTop+st.capH/2, tn, st.tk.OnSurfaceVariant, false, i, int(st.placed.colW))
		}
	}
}

// paintSankeyExitCaptions collects the captions beside exit pillars.
func (st *sankeyPaint) paintSankeyExitCaptions() {
	for i, nd := range st.flow.nodes {
		if nd.home {
			continue
		}
		// A zero-stock flowless exit stays a silent tick.
		if !nd.needsOutsideLabel() {
			continue
		}
		r := st.placed.nodes[i]
		midY := float64(r.Y) + float64(r.H)/2
		var lines []string
		lines = append(lines, nd.name)
		// A spilled band already carries its count, so it stands alone.
		// A band labeled inside carries the count too: the caption keeps
		// only the share and its basis ("18.0% of Triage"), never a
		// second copy of the number — except settled stock with no
		// window flow, which still reads its count.
		sub := ""
		if len(st.spill[i]) > 0 {
			sub = strings.Join(st.spill[i], " · ")
		} else if nd.terminal {
			for _, fl := range st.flow.links {
				if fl.to == i && fl.dropout && !math.IsNaN(fl.value) {
					from := st.flow.nodes[fl.from]
					if share := flowPctText(fl.value, from.value); share != "" {
						sub = share + " of " + from.name
					}
					break
				}
			}
			if sub == "" {
				sub = formatFunnelCount(nd.value)
			}
		} else {
			sub = formatFunnelCount(nd.value) + " · " + sankeySubText(nd)
		}
		if sub != "" {
			lines = append(lines, sub)
		}
		if !nd.terminal && !math.IsNaN(nd.dwell) {
			lines = append(lines, "median "+formatDwell(nd.dwell))
		}
		// Captions take the roomier side of their pillar: right by
		// default, left against the plot's right edge. Either side
		// needs the 12px a name needs to be more than an ellipsis.
		maxW := 0
		for _, ln := range lines {
			if w := render.MeasureUITextWidthSmall(ln); w > maxW {
				maxW = w
			}
		}
		xR := r.X + r.W + st.gap
		availR := st.g.plot.X + st.g.plot.W - xR - st.gap
		xL := r.X - st.gap - maxW
		availL := xL - st.g.plot.X
		x, avail := xR, availR
		if availL > availR {
			x, avail = xL, maxW
			if x < st.g.plot.X {
				avail = -1
			}
		}
		if avail < sankeyLabelMinW {
			continue
		}
		// Keep captions clear of the legend strip: a pillar stacked at
		// the band's foot would otherwise sign its name over the key.
		// Lines shift up together, so the caption stays whole.
		legendTop := st.placed.geom.bandTop + st.placed.geom.bandH + float64(st.gap)
		bases := make([]int, len(lines))
		for li := range lines {
			bases[li] = int(midY) - st.lineH + li*st.lineH + st.capH/2
		}
		if over := bases[len(bases)-1] + 2 - int(legendTop); over > 0 {
			for li := range bases {
				bases[li] -= over
			}
		}
		for li, ln := range lines {
			st.addCap(x, bases[li], ln, st.tk.OnSurface, false, i, avail)
		}
	}
}

// paintKeptCaptions culls colliding captions whole and paints the survivors.
func (st *sankeyPaint) paintKeptCaptions() (wantLines, keptLines map[int]int) {
	// Colliding captions drop whole: a node keeps its caption only when
	// every line survived, so a culled count never orphans its name —
	// and a culled dwell text never orphans its bar. Band labels merge
	// last, so captions win the ties.
	for i := range st.bandCaps {
		st.bandCaps[i].seq = len(st.caps) + i
	}
	st.caps = append(st.caps, st.bandCaps...)
	keptSeq := map[int]bool{}
	for _, o := range sankeyCullOutside(st.caps, st.lineH) {
		keptSeq[o.seq] = true
	}
	wantLines = map[int]int{}
	for _, o := range st.caps {
		wantLines[o.node]++
	}
	keptLines = map[int]int{}
	for _, o := range st.caps {
		if keptSeq[o.seq] {
			keptLines[o.node]++
		}
	}
	// Halos of the kept captions first, every one of them, then the texts:
	// one caption's halo never cuts a neighbour's ink. A dimmed
	// (hovered-away) caption keeps a full-opacity halo — the cut is in the
	// panel colour, not the ink.
	kept := make([]sankeyOutsideLabel, 0, len(st.caps))
	for _, o := range st.caps {
		if keptLines[o.node] == wantLines[o.node] {
			kept = append(kept, o)
		}
	}
	for _, o := range kept {
		st.p.halo(o.text, o.x, o.base, o.haloFace(), st.ground)
	}
	for _, o := range kept {
		if o.count {
			st.p.textCount(o.text, o.x, o.base, o.ink)
		} else if o.bold {
			st.p.textBold(o.text, o.x, o.base, o.ink)
		} else {
			st.p.text(o.text, o.x, o.base, o.ink)
		}
	}
	return wantLines, keptLines
}

// paintDwellBars draws dwell bars under fully-kept home captions.
func (st *sankeyPaint) paintDwellBars(wantLines, keptLines map[int]int) {
	// Dwell bars draw only under fully-kept home captions.
	for i, nd := range st.flow.nodes {
		if !nd.home || keptLines[i] != wantLines[i] || wantLines[i] == 0 {
			continue
		}
		if !(st.showDwell && st.s.layer.ShowDwell && !math.IsNaN(nd.dwell) && st.maxDwell > 0) {
			continue
		}
		r := st.placed.nodes[i]
		cx := r.X + r.W/2
		by, ok := st.barY[i]
		if !ok {
			continue
		}
		bw := st.tk.Space(30)
		if bw > int(st.placed.colW)-2*st.gap {
			bw = int(st.placed.colW) - 2*st.gap
		}
		if bw < 24 {
			bw = 24
		}
		bx := cx - bw/2
		if bx < st.g.plot.X {
			bx = st.g.plot.X
		}
		bg := render.Rect{X: bx, Y: by, W: bw, H: st.gap}
		st.p.roundedRect(bg, st.gap/2, st.tk.SurfaceVariant)
		fw := int(float64(bw) * nd.dwell / st.maxDwell)
		if fw > 0 {
			st.p.roundedRect(render.Rect{X: bg.X, Y: by, W: fw, H: st.gap}, st.gap/2, st.tk.Outline)
		}
	}
}

// paintCompareTrace draws the baseline window as a dashed outline.
func (st *sankeyPaint) paintCompareTrace(c *Chart) {
	// Compare trace: the baseline window draws as a dashed outline at
	// the SAME scale — placed with the current diagram's pixels-per-unit
	// anchored on the same band top, so a thicker trace is honestly more
	// items. Only the protruding part traces: matched against the
	// current pillar by name and column, the outline grows into the free
	// space beside it and never cuts across a sibling band or pillar.
	// Bands stay un-traced. Unmatched baseline pillars trace whole.
	if base := c.baselineFor(st.s); base != nil && base.sankey != nil {
		// The trace lays out in the same reduced plot as the diagram,
		// so it reads at the same scale beside the current pillars.
		lp := sankeyLayoutPlot(st.g.plot, st.lineH, st.gap)
		gb, bunits := sankeyGeometry(*base.sankey, lp, st.s.layer)
		if gb.ncol > 0 {
			gb.k = st.placed.geom.k
			gb.bandTop = st.placed.geom.bandTop
			bp := sankeyPlaceTop(*base.sankey, lp, gb.bandH, gb.colW, gb.nodeW, bunits, gb.k, gb.gapPx, gb.bandTop)
			type key struct {
				name     string
				col      int
				terminal bool
			}
			cur := map[key]render.Rect{}
			for i, nd := range st.flow.nodes {
				cur[key{nd.name, nd.col, nd.terminal}] = st.placed.nodes[i]
			}
			dash := st.tk.OnSurfaceVariant
			seg := func(x0, y0, x1, y1 float64) {
				st.p.dashedLine(x0, y0, x1, y1, 1, 4, 3, dash)
			}
			for i, nd := range base.sankey.nodes {
				bn := bp.nodes[i]
				x0, y0 := float64(bn.X), float64(bn.Y)
				x1, y1 := float64(bn.X+bn.W), float64(bn.Y+bn.H)
				cr, ok := cur[key{nd.name, nd.col, nd.terminal}]
				if !ok {
					seg(x0, y0, x1, y0)
					seg(x1, y0, x1, y1)
					seg(x1, y1, x0, y1)
					seg(x0, y1, x0, y0)
					continue
				}
				cx0, cy0 := float64(cr.X), float64(cr.Y)
				cx1, cy1 := float64(cr.X+cr.W), float64(cr.Y+cr.H)
				if y0 < cy0-1 {
					seg(x0, y0, x1, y0)
					seg(x0, y0, x0, cy0)
					seg(x1, y0, x1, cy0)
				}
				if y1 > cy1+1 {
					seg(x0, cy1, x0, y1)
					seg(x1, cy1, x1, y1)
					seg(x0, y1, x1, y1)
				}
				if x0 < cx0-1 {
					seg(x0, math.Max(y0, cy0), x0, math.Min(y1, cy1))
				}
				if x1 > cx1+1 {
					seg(x1, math.Max(y0, cy0), x1, math.Min(y1, cy1))
				}
			}
		}
	}
}

// paintLegend draws the key and scale contract row.
func (st *sankeyPaint) paintLegend(c *Chart) {
	// Legend row when there is room: the key plus the scale contract
	// the eye can audit.
	if st.g.plot.H >= 200 {
		ly := st.g.plot.Y + st.g.plot.H - st.lineH
		lx := st.g.plot.X
		for _, leg := range []struct {
			name string
			cl   color.RGBA
		}{
			{"Nodes", st.tk.Outline},
			{"Flow", render.WithOpacity(st.tk.Outline, 0.45)},
		} {
			sw := render.Rect{X: lx, Y: ly - st.gap, W: st.gap * 2, H: st.gap}
			st.p.roundedRect(sw, 1, leg.cl)
			lx += st.gap*2 + st.gap/2
			st.p.text(leg.name, lx, ly, st.tk.OnSurface)
			lx += render.MeasureUITextWidthSmall(leg.name) + st.gap*2
		}
		if c.baselineFor(st.s) != nil {
			bx := float64(lx)
			by := float64(ly - st.gap/2)
			for k := 0; k < 3; k++ {
				x0 := bx + float64(k*(st.gap+2))
				st.p.dashedLine(x0, by, x0+float64(st.gap), by, 1, 2, 2, st.tk.OnSurfaceVariant)
			}
			lx += 3*(st.gap+2) + st.gap/2
			st.p.text("Last week", lx, ly, st.tk.OnSurface)
			lx += render.MeasureUITextWidthSmall("Last week") + st.gap*2
		}
		note := "Pillar = stage volume · band = moves, same scale"
		foot := "Percentages read of previous stage"
		footW := render.MeasureUITextWidthSmall(foot)
		noteAvail := st.g.plot.X + st.g.plot.W - lx
		// The footnote docks right when both fit; otherwise the scale
		// contract — the one the eye audits by — wins the row.
		if footW+st.gap <= noteAvail {
			st.p.text(truncateSmall(note, noteAvail-footW-st.gap), lx, ly, st.tk.OnSurfaceVariant)
			st.p.text(foot, st.g.plot.X+st.g.plot.W-footW, ly, st.tk.OnSurfaceVariant)
		} else {
			st.p.text(truncateSmall(note, noteAvail), lx, ly, st.tk.OnSurfaceVariant)
		}
	}
}

// sankeyOutsideLabel is a caption candidate: text origin, measured
// width, tone, and the node it belongs to. Whole-caption culling keys
// off node: a node whose lines did not all survive loses the caption
// entire, never line by line.
type sankeyOutsideLabel struct {
	x, base int
	w       int
	text    string
	ink     color.RGBA
	bold    bool
	node    int
	seq     int
	// count selects the headline numeral face (the Display role); false
	// draws the small UI face.
	count bool
}

// haloFace is the face the caption's halo sits behind: the Display numeral
// for a headline count, else the bold or small UI face the text draws in.
func (o sankeyOutsideLabel) haloFace() haloFace {
	switch {
	case o.count:
		return haloFaceCount
	case o.bold:
		return haloFaceBold
	default:
		return haloFaceSmall
	}
}

// sankeyCullOutside drops candidates colliding with an earlier one. Input
// order is flow order — left columns and home pillars first — so a quiet
// window degrades to a few spaced captions instead of alphabet soup, and
// a duplicated name (home plus re-entry) reads once, at home. Lines of one
// caption sit one line height apart by construction, so the rect is
// shorter than the line — otherwise every caption would keep only its
// first line.
func sankeyCullOutside(in []sankeyOutsideLabel, lineH int) []sankeyOutsideLabel {
	var out []sankeyOutsideLabel
	rectOf := func(o sankeyOutsideLabel) image.Rectangle {
		return image.Rect(o.x, o.base-lineH+4, o.x+o.w, o.base-2)
	}
	for _, c := range in {
		r := rectOf(c)
		collide := false
		for _, q := range out {
			if r.Overlaps(rectOf(q).Inset(-2)) {
				collide = true
				break
			}
		}
		if !collide {
			out = append(out, c)
		}
	}
	return out
}
