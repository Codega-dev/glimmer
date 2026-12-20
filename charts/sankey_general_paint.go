package charts

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeyGenNodeColor is node i's fill: the colour Layer.NodeFills gives its
// name, else the categorical palette's strong tone for its place in the order
// of first appearance, so a node keeps its colour as the data above or below
// it changes.
func sankeyGenNodeColor(l Layer, tk theme.Tokens, flow *sankeyFlow, i int) color.RGBA {
	if l.NodeFills != nil && i >= 0 && i < len(flow.nodes) {
		if cv, ok := l.NodeFills.ByName[flow.nodes[i].name]; ok {
			return cv.Resolve(tk)
		}
	}
	return theme.SeriesColor(i)
}

// sankeyGenLinkEnds returns the colour a ribbon starts and ends in. Only
// the gradient differs end to end.
func sankeyGenLinkEnds(l Layer, tk theme.Tokens, flow *sankeyFlow, fl sankeyLink) (c0, c1 color.RGBA) {
	switch l.LinkColor {
	case LinkColorTarget:
		c := sankeyGenNodeColor(l, tk, flow, fl.to)
		return c, c
	case LinkColorGradient:
		return sankeyGenNodeColor(l, tk, flow, fl.from), sankeyGenNodeColor(l, tk, flow, fl.to)
	case LinkColorFixed:
		c := l.LinkFill.Or(tk.Outline)
		return c, c
	}
	c := sankeyGenNodeColor(l, tk, flow, fl.from)
	return c, c
}

// paintSankeyGeneral draws a general flow: ribbons first, nodes over them,
// captions last with a halo so they read across ribbons. A hovered ribbon
// lights up and everything it does not touch fades toward the panel, the
// way the workflow flow does.
func (c *Chart) paintSankeyGeneral(p painter, g geom, s series, placed sankeyPlaced, hot, hotNode int) {
	flow := s.sankey
	gen := placed.gen
	if gen == nil {
		return
	}
	tk := theme.Active().Tokens
	ground := c.Fill.Or(chartSurfaceFill(tk))
	l := s.layer
	fade := func(cl color.RGBA) color.RGBA { return render.ApplyStateLayer(ground, cl, sankeyDimOpacity) }
	// What is lit: the hot ribbon and its two nodes, or the hot node, its
	// ribbons and the nodes on their far ends.
	litLink := func(li int) bool {
		if li == hot {
			return true
		}
		if hotNode >= 0 {
			pl := placed.links[li]
			return pl.from == hotNode || pl.to == hotNode
		}
		return false
	}
	anyHot := hot >= 0 || hotNode >= 0
	touched := func(i int) bool {
		if !anyHot {
			return true
		}
		if i == hotNode {
			return true
		}
		for li, pl := range placed.links {
			if litLink(li) && (i == pl.from || i == pl.to) {
				return true
			}
		}
		return false
	}

	for li, pl := range placed.links {
		lit := litLink(li)
		alpha := sankeyGeneralLinkAlpha
		if lit {
			alpha = sankeyGeneralLinkLitAlpha
		}
		faded := anyHot && !lit
		c0, c1 := sankeyGenLinkEnds(l, tk, flow, flow.links[li])
		if l.LinkColor == LinkColorGradient && !pl.backward {
			paintSankeyGradient(p, pl.poly, c0, c1, ground, alpha, faded)
			continue
		}
		col := render.WithOpacity(c0, alpha)
		if l.LinkColor == LinkColorGradient {
			col = render.WithOpacity(render.MixRGB(c0, c1, 0.5), alpha)
		}
		if faded {
			col = fade(col)
		}
		if pl.backward {
			p.polyline(pl.center, pl.width, col)
			continue
		}
		p.fillPolygon(pl.poly, col)
	}

	for i, r := range placed.nodes {
		fill := sankeyGenNodeColor(l, tk, flow, i)
		if !touched(i) {
			fill = fade(fill)
		}
		rad := 0
		if !l.SquareNodes {
			rad = minInt(tk.Space(0.5), minInt(r.W, r.H)/2)
		}
		p.roundedRect(r, rad, fill)
	}

	for _, lb := range gen.labels {
		for i, ln := range lb.lines {
			p.halo(ln, lb.x, lb.base[i], haloFaceSmall, ground)
		}
	}
	for _, lb := range gen.labels {
		for i, ln := range lb.lines {
			ink := tk.OnSurface
			if i > 0 {
				ink = tk.OnSurfaceVariant
			}
			if !touched(lb.node) {
				ink = fade(ink)
			}
			p.text(ln, lb.x, lb.base[i], ink)
		}
	}
}

// paintSankeyGradient fills a ribbon in strips that blend from c0 to c1.
// Each strip is opaque (the ribbon's strength pre-mixed over the panel) and
// reaches one sample into the next, which the next strip then covers: no
// seam shows where two translucent fills would double up.
func paintSankeyGradient(p painter, poly [][2]float64, c0, c1, ground color.RGBA, alpha float64, faded bool) {
	n := len(poly) / 2
	if n < 2 {
		return
	}
	ground.A = 0xff // the strips are opaque whatever the panel's alpha
	for i := 0; i < n-1; i++ {
		j := minInt(i+2, n-1)
		strip := make([][2]float64, 0, 2*(j-i+1))
		strip = append(strip, poly[i:j+1]...)
		for k := j; k >= i; k-- {
			strip = append(strip, poly[2*n-1-k])
		}
		mix := render.MixRGB(c0, c1, (float64(i)+0.5)/float64(n-1))
		a := alpha
		if faded {
			a = sankeyDimOpacity
		}
		p.fillPolygon(strip, render.ApplyStateLayer(ground, mix, a))
	}
}

// paintFlowReadout is the hover card for a general flow: for a ribbon its
// ends and value, for a node its full name, its flow, and what enters and
// leaves it when both exist. It paints on the overlay, so a mouse move never
// repaints the diagram under it.
func (c *Chart) paintFlowReadout(p painter, g geom, st chartPalette, tok theme.Tokens) {
	if !c.ShowTooltip || c.sankeyHotSeries < 0 || c.sankeyHotSeries >= len(c.resolved) {
		return
	}
	s := c.resolved[c.sankeyHotSeries]
	if s.sankey == nil || !s.sankey.general {
		return
	}
	placed, ok := sankeyPlacedFor(s, g)
	if !ok {
		return
	}
	val := func(v float64) string { return s.layer.ValuePrefix + arcFormat(v, "") + s.layer.ValueSuffix }
	if n := c.sankeyHotNode; n >= 0 && n < len(placed.nodes) {
		nd := s.sankey.nodes[n]
		var in, out float64
		for _, fl := range s.sankey.links {
			if fl.to == n {
				in += fl.value
			}
			if fl.from == n {
				out += fl.value
			}
		}
		col := sankeyGenNodeColor(s.layer, tok, s.sankey, n)
		rows := []readoutRow{{label: "Flow", value: val(nd.value), col: col}}
		if in > 0 && out > 0 {
			rows = append(rows, readoutRow{label: "In", value: val(in), col: col}, readoutRow{label: "Out", value: val(out), col: col})
		}
		r := placed.nodes[n]
		c.paintReadoutAt(p, g, rows, nd.name, float64(r.X+r.W), st, tok)
		return
	}
	if c.sankeyHot < 0 || c.sankeyHot >= len(placed.links) {
		return
	}
	pl := placed.links[c.sankeyHot]
	if len(pl.center) == 0 {
		return
	}
	fl := s.sankey.links[c.sankeyHot]
	c0, _ := sankeyGenLinkEnds(s.layer, tok, s.sankey, fl)
	mid := pl.center[len(pl.center)/2]
	row := readoutRow{
		label: s.sankey.nodes[fl.from].name + " → " + s.sankey.nodes[fl.to].name,
		value: val(fl.value),
		col:   c0,
	}
	c.paintReadoutAt(p, g, []readoutRow{row}, "", mid[0], st, tok)
}

// HoverFlowNode puts the pointer on node i of the first general flow, as a
// hover would, or clears it with -1; a host uses it to preview the node card.
func (c *Chart) HoverFlowNode(i int) {
	for si := range c.resolved {
		s := c.resolved[si]
		if s.sankey == nil || !s.sankey.general {
			continue
		}
		if i < 0 || i >= len(s.sankey.nodes) {
			i = -1
		}
		if i < 0 {
			c.sankeyHotSeries, c.sankeyHot, c.sankeyHotNode = -1, -1, -1
		} else {
			c.sankeyHotSeries, c.sankeyHot, c.sankeyHotNode = si, -1, i
		}
		c.RepaintSelf()
		return
	}
}
