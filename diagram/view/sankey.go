package view

import (
	"strings"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindSankey, buildSankey) }

// Sankey sizing. Mermaid draws a sankey 600 by 400 whatever it holds; the figure
// takes a little more width, so captions have room (more for a deep diagram), and
// Mermaid's proportions (3:2) when the diagram is small. A diagram with many nodes in one column grows
// taller instead: a column of nodes needs a line or two of caption for each, and
// a node squeezed to nothing has no room to be named.
const (
	sankeyNaturalWidth = 640
	// sankeyColumnWidth is the width a column of nodes takes beyond the first
	// four: a deep diagram is wider, so its captions, which sit beside the nodes,
	// keep their room; sankeyMaxWidth caps it.
	sankeyColumnWidth = 130
	sankeyMaxWidth    = 960
	sankeyMinHeight   = 200
	sankeyMaxHeight   = 2400
	// sankeyEmptyHeight is the height of a diagram with no node: an empty panel,
	// as short as a line or two of text.
	sankeyEmptyHeight = 80
	// sankeyPad is the room the plot keeps above and below its columns.
	sankeyPad = 40
	// sankeyRowValues and sankeyRowNames are the height one node of the fullest
	// column gets, with and without its value under the name.
	sankeyRowValues = 38
	sankeyRowNames  = 22
)

// buildSankey turns a sankey diagram into a charts.Chart of its FlowGeneral
// variant.
//
// Nodes and links are in the order of the text. A node's value is written under
// its name unless `showValues` is false, with `prefix` and `suffix` round it.
// `linkColor` is source, target, gradient (Mermaid's default, also the default
// here) or a colour; `nodeAlignment` is justify (the default), center, left or
// right; `nodeColors` gives named nodes their fill as written, and every other
// node, and every ribbon that follows one, takes the categorical palette.
// `labelStyle` is read and not told apart: glimmer's captions always carry a halo
// in the panel colour (what Mermaid's "outlined" draws), so both values look the
// same. Settings about sizes are not read; the page decides.
//
// The figure is read-only apart from the hover the chart gives: the pointer over
// a node lights its ribbons and shows a card with the node's full name and flow,
// over a ribbon the card names both ends. The figure takes no click, key or
// wheel, so a click or scroll passes to the page. Where a name is shortened or
// left out for lack of room, the card gives it back, and the figure's TextSummary
// lists every node and link in full.
//
// Values and cycles follow the chart's rules (see the general flow in the chart
// documentation): a zero, negative or non-finite value draws no ribbon, but the
// row still names its nodes; a link that closes a cycle, or joins a node to
// itself, is a return link looped below the nodes; repeated links are separate
// ribbons. A header with no rows is an empty panel, short.
//
// **Requires:** d.Kind is KindSankey; d.Sankey may be nil (an empty diagram).
// **Ensures:** the figure measures to at most the width offered, draws on the
// CPU surface, and is rebuilt when the theme changes. Raw statements are not
// drawn. Its height grows with the nodes of the fullest column.
func buildSankey(d *diagram.Doc, host Host) core.Widget {
	sk := d.Sankey
	if sk == nil {
		sk = &diagram.Sankey{}
	}
	showValues := sk.Settings.ShowValues == nil || *sk.Settings.ShowValues
	mk := func(int) *charts.Chart { return sankeyChart(sk) }
	height := func(c *charts.Chart, w int) int {
		row := sankeyRowNames
		if showValues {
			row = sankeyRowValues
		}
		fullest := 0
		for _, n := range c.FlowColumnCounts() {
			fullest = max(fullest, n)
		}
		if fullest == 0 {
			return sankeyEmptyHeight
		}
		h := max(aspectHeight(w, 2, 3, sankeyMinHeight, sankeyMaxHeight), sankeyPad+fullest*row)
		return min(h, sankeyMaxHeight)
	}
	width := sankeyNaturalWidth
	if cols := len(mk(0).FlowColumnCounts()); cols > 4 {
		width = min(max(width, cols*sankeyColumnWidth), sankeyMaxWidth)
	}
	f := newChartFigure("diagram.sankey", width, mk, height, Summary(d))
	f.detail = func(c *charts.Chart) string { return c.TextSummary() }
	f.enableHover()
	return f
}

// sankeyChart builds the chart for a sankey diagram under the theme in force.
func sankeyChart(sk *diagram.Sankey) *charts.Chart {
	set := sk.Settings
	src := make([]string, len(sk.Links))
	dst := make([]string, len(sk.Links))
	val := make([]float64, len(sk.Links))
	for i, l := range sk.Links {
		src[i], dst[i], val[i] = l.Source, l.Target, l.Value
	}
	c := charts.NewChart("diagram.sankey.chart")
	charts.ApplyChartVariant(c, "FlowGeneral")
	c.ShowTooltip = true
	l := &c.Layers[0]
	l.ShowValues = set.ShowValues == nil || *set.ShowValues
	l.ValuePrefix, l.ValueSuffix = set.Prefix, set.Suffix
	l.FlowAlign = sankeyAlign(set.NodeAlignment)
	l.LinkColor, l.LinkFill = sankeyLinkColor(set.LinkColor)
	if fills := sankeyFills(set.NodeColors); fills != nil {
		l.NodeFills = fills
	}
	c.SetFrames(data.NewFrame("sankey",
		data.StringField("source", src),
		data.StringField("target", dst),
		data.NumberField("value", val)))
	return c
}

// sankeyAlign maps Mermaid's nodeAlignment; anything else is justify, as Mermaid
// does.
func sankeyAlign(s string) charts.FlowAlign {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "left":
		return charts.FlowAlignLeft
	case "right":
		return charts.FlowAlignRight
	case "center":
		return charts.FlowAlignCenter
	}
	return charts.FlowAlignJustify
}

// sankeyLinkColor maps Mermaid's linkColor: source, target, a colour, or
// gradient, which is also what an unset or unreadable value gives, as in Mermaid.
func sankeyLinkColor(s string) (charts.LinkColorMode, theme.ColorValue) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "source":
		return charts.LinkColorSource, theme.ColorValue{}
	case "target":
		return charts.LinkColorTarget, theme.ColorValue{}
	case "", "gradient":
		return charts.LinkColorGradient, theme.ColorValue{}
	}
	if cv, ok := diagram.ParseColor(s); ok {
		return charts.LinkColorFixed, cv
	}
	return charts.LinkColorGradient, theme.ColorValue{}
}

// sankeyFills reads the nodeColors a document sets; a colour that does not
// parse leaves its node on the palette. It returns nil when none is usable.
func sankeyFills(m map[string]string) *charts.FlowNodeFills {
	var by map[string]theme.ColorValue
	for name, s := range m {
		cv, ok := diagram.ParseColor(s)
		if !ok {
			continue
		}
		if by == nil {
			by = map[string]theme.ColorValue{}
		}
		by[strings.TrimSpace(name)] = cv
	}
	if by == nil {
		return nil
	}
	return &charts.FlowNodeFills{ByName: by}
}
