package charts

import (
	"fmt"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// General flow frame contract: with Layer.FlowMode set to FlowGeneral a
// MarkSankey layer reads one frame, one row per link — a source name, a
// target name and a value, in the columns Layer.X (default "source"),
// Layer.Target (default "target") and Layer.Y (default "value"). When a
// column is not named it falls back to the first string column, the next
// string column and the first number column, so a frame built under other
// names still draws. The first frame that has all three is used.
//
// What the data may contain, and what is drawn for it:
//
//   - Nodes are the distinct names, trimmed, in order of first appearance.
//     A row whose source or target is empty after trimming is skipped.
//   - A node's flow is the larger of what enters it and what leaves it, and
//     its height is that flow on the one scale the whole diagram shares.
//   - A value that is zero, negative, NaN or infinite draws no ribbon, but
//     its row still names its nodes, so a node mentioned only by such rows
//     stays as a hairline with its label. Mermaid keeps these rows: a zero
//     value is a 1px stroke there, and a negative or NaN one breaks its
//     layout.
//   - Rows with the same source and target are separate ribbons, stacked
//     side by side and hovered one at a time, as Mermaid draws them.
//   - A link that closes a cycle (found by a depth-first walk from the
//     nodes nothing feeds, in row order) and a link from a node to itself
//     are "return links". They do not take part in the column assignment
//     or in ordering, so the rest of the diagram reads left to right; each
//     is drawn as a loop below the plot, leaving the right edge of its
//     source and entering the left edge of its target. Mermaid refuses a
//     cycle or a self-link outright ("circular link") and draws nothing.
//   - Disconnected parts lay out side by side in the same columns; a node
//     with no usable link is a hairline in its alignment's column.
//   - An empty frame, or one without the three columns, resolves to nothing.
const (
	// sankeyGeneralHairline is the shortest node a general flow keeps
	// (before it is shrunk to fit a crowded column).
	sankeyGeneralHairline = 2.0
	// sankeyGeneralLinkAlpha is the resting strength of a ribbon: strong
	// enough to read its hue, light enough that a crossing stays visible.
	sankeyGeneralLinkAlpha = 0.5
	// sankeyGeneralLinkLitAlpha is a hovered ribbon's strength.
	sankeyGeneralLinkLitAlpha = 0.85
)

// FlowMode selects what a MarkSankey layer reads and draws.
type FlowMode int

const (
	// FlowWorkflow is the workflow funnel: a stages frame and a links
	// frame, columns in workflow order, bands coloured by outcome.
	FlowWorkflow FlowMode = iota
	// FlowGeneral draws any directed graph of flows from one frame of
	// source, target and value rows.
	FlowGeneral
)

// FlowAlign picks the column of each node in a general flow. Every
// choice puts a link's target in a later column than its source.
type FlowAlign int

const (
	// FlowAlignJustify puts each node at its longest distance from a
	// source, except nodes nothing leaves, which sit in the last column.
	FlowAlignJustify FlowAlign = iota
	// FlowAlignLeft puts each node at its longest distance from a source.
	FlowAlignLeft
	// FlowAlignRight puts each node at its longest distance from the last
	// column, so sources sit as close to their targets as the graph allows.
	FlowAlignRight
	// FlowAlignCenter is left for nodes something feeds; a node nothing
	// feeds sits one column before its nearest target.
	FlowAlignCenter
)

// LinkColorMode picks how a general flow colours its ribbons.
type LinkColorMode int

const (
	// LinkColorSource takes the source node's colour.
	LinkColorSource LinkColorMode = iota
	// LinkColorTarget takes the target node's colour.
	LinkColorTarget
	// LinkColorGradient blends from the source's colour to the target's.
	LinkColorGradient
	// LinkColorFixed uses the one colour Layer.LinkFill gives.
	LinkColorFixed
)

// FlowNodeFills maps a general flow's node names (trimmed) to the colour each
// node is drawn in. See Layer.NodeFills.
//
// **invariant:** a set is not changed after a layer holds it; a change is a new
// set, so the layout cache's comparison of layers stays sound.
type FlowNodeFills struct {
	ByName map[string]theme.ColorValue
}

// resolveGeneralSankey reads a general flow from the first frame that has
// source, target and value columns. The nodes and links ride the series'
// sankey payload; xs, ys and cats carry column, flow and name so the
// generic identity and summary machinery keeps working.
func resolveGeneralSankey(frames []data.Frame, l Layer) []series {
	for i := range frames {
		fr := frames[i]
		if fr.Len() == 0 {
			continue
		}
		srcF, ok := sankeyStringCol(fr, l.X, "source")
		if !ok {
			continue
		}
		dstF, ok := sankeyTargetCol(fr, l, srcF)
		if !ok {
			continue
		}
		valF, ok := sankeyNumericCol(fr, l.Y, "value")
		if !ok {
			continue
		}
		flow := buildGeneralFlow(fr.Len(), srcF, dstF, valF, l)
		if len(flow.nodes) == 0 {
			continue
		}
		return []series{generalSankeySeries(flow, fr.Name, l)}
	}
	return nil
}

// sankeyTargetCol finds the target column: the layer's binding, then
// "target", then the first string column that is not the source.
func sankeyTargetCol(fr data.Frame, l Layer, src data.Field) (data.Field, bool) {
	for _, name := range []string{l.Target, "target"} {
		if name == "" {
			continue
		}
		if f, ok := fr.Field(name); ok && f.Kind == data.KindString {
			return f, true
		}
	}
	for _, f := range fr.Fields {
		if f.Kind == data.KindString && f.Name != src.Name {
			return f, true
		}
	}
	return data.Field{}, false
}

// buildGeneralFlow turns rows into the node and link lists, finds the
// return links, assigns columns and sizes the nodes.
func buildGeneralFlow(rows int, srcF, dstF, valF data.Field, l Layer) sankeyFlow {
	var flow sankeyFlow
	flow.general = true
	index := map[string]int{}
	node := func(name string) int {
		if i, ok := index[name]; ok {
			return i
		}
		i := len(flow.nodes)
		index[name] = i
		flow.nodes = append(flow.nodes, sankeyNode{
			id: name, name: name, value: 0, dwell: math.NaN(), p90: math.NaN(),
		})
		return i
	}
	for r := 0; r < rows; r++ {
		s := strings.TrimSpace(srcF.Str(r))
		t := strings.TrimSpace(dstF.Str(r))
		if s == "" || t == "" {
			continue
		}
		from, to := node(s), node(t)
		v := valF.Num(r)
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			continue
		}
		flow.links = append(flow.links, sankeyLink{from: from, to: to, value: v, median: math.NaN()})
		flow.nodes[from].linked = true
		flow.nodes[to].linked = true
	}
	markReturnLinks(&flow)
	assignGeneralColumns(&flow, l.FlowAlign)
	sizeGeneralNodes(&flow)
	return flow
}

// markReturnLinks flags the links that close a cycle, and self-links, by
// a depth-first walk that starts at the nodes nothing feeds (so a cycle
// is cut at its last link, not its first) and then at any node left over,
// each in order of first appearance. A link into a node still on the walk's
// stack is the one that closes a loop. The walk is iterative so a chain of
// thousands of nodes cannot exhaust the stack.
func markReturnLinks(flow *sankeyFlow) {
	n := len(flow.nodes)
	out := make([][]int, n)
	indeg := make([]int, n)
	for li, fl := range flow.links {
		out[fl.from] = append(out[fl.from], li)
		indeg[fl.to]++
	}
	const (
		fresh = iota
		onStack
		done
	)
	state := make([]int, n)
	type frame struct{ node, next int }
	walk := func(root int) {
		stack := []frame{{root, 0}}
		state[root] = onStack
		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			if top.next >= len(out[top.node]) {
				state[top.node] = done
				stack = stack[:len(stack)-1]
				continue
			}
			li := out[top.node][top.next]
			top.next++
			to := flow.links[li].to
			switch state[to] {
			case onStack:
				flow.links[li].backward = true
			case fresh:
				state[to] = onStack
				stack = append(stack, frame{to, 0})
			}
		}
	}
	for i := 0; i < n; i++ {
		if indeg[i] == 0 && state[i] == fresh {
			walk(i)
		}
	}
	for i := 0; i < n; i++ {
		if state[i] == fresh {
			walk(i)
		}
	}
}

// assignGeneralColumns sets every node's column. Depth is the longest
// path from a node nothing feeds, height the longest path to one nothing
// leaves, both over forward links only, so the walk always ends.
func assignGeneralColumns(flow *sankeyFlow, align FlowAlign) {
	n := len(flow.nodes)
	if n == 0 {
		return
	}
	fwdIn := make([]int, n)
	fwdOut := make([]int, n)
	succ := make([][]int, n)
	pred := make([][]int, n)
	for _, fl := range flow.links {
		if fl.backward {
			continue
		}
		fwdIn[fl.to]++
		fwdOut[fl.from]++
		succ[fl.from] = append(succ[fl.from], fl.to)
		pred[fl.to] = append(pred[fl.to], fl.from)
	}
	// Kahn's order: forward links form a DAG by construction.
	order := make([]int, 0, n)
	left := append([]int(nil), fwdIn...)
	for i := 0; i < n; i++ {
		if left[i] == 0 {
			order = append(order, i)
		}
	}
	for h := 0; h < len(order); h++ {
		for _, t := range succ[order[h]] {
			if left[t]--; left[t] == 0 {
				order = append(order, t)
			}
		}
	}
	depth := make([]int, n)
	height := make([]int, n)
	for _, v := range order {
		for _, t := range succ[v] {
			if depth[v]+1 > depth[t] {
				depth[t] = depth[v] + 1
			}
		}
	}
	for h := len(order) - 1; h >= 0; h-- {
		v := order[h]
		for _, s := range pred[v] {
			if height[v]+1 > height[s] {
				height[s] = height[v] + 1
			}
		}
	}
	ncol := 1
	for _, d := range depth {
		if d+1 > ncol {
			ncol = d + 1
		}
	}
	for i := range flow.nodes {
		var c int
		switch align {
		case FlowAlignLeft:
			c = depth[i]
		case FlowAlignRight:
			c = ncol - 1 - height[i]
		case FlowAlignCenter:
			switch {
			case fwdIn[i] > 0:
				c = depth[i]
			case fwdOut[i] > 0:
				c = depth[succ[i][0]]
				for _, t := range succ[i][1:] {
					if depth[t] < c {
						c = depth[t]
					}
				}
				c--
			}
		default:
			if fwdOut[i] > 0 {
				c = depth[i]
			} else {
				c = ncol - 1
			}
		}
		if c < 0 {
			c = 0
		}
		if c > ncol-1 {
			c = ncol - 1
		}
		flow.nodes[i].col = c
	}
}

// sizeGeneralNodes gives each node its flow: the larger of what enters and
// what leaves, return links included, so every ribbon end tiles inside its
// node.
func sizeGeneralNodes(flow *sankeyFlow) {
	in := make([]float64, len(flow.nodes))
	out := make([]float64, len(flow.nodes))
	for _, fl := range flow.links {
		out[fl.from] += fl.value
		in[fl.to] += fl.value
	}
	for i := range flow.nodes {
		v := math.Max(in[i], out[i])
		flow.nodes[i].value = v
		flow.nodes[i].size = v
	}
}

// generalSankeySeries wraps a resolved general flow as a series.
func generalSankeySeries(flow sankeyFlow, frameName string, l Layer) series {
	s := series{layer: l, sankey: &flow}
	n := len(flow.nodes)
	s.xs = make([]float64, n)
	s.ys = make([]float64, n)
	s.cats = make([]string, n)
	s.dwell = make([]float64, n)
	s.dwellP90 = make([]float64, n)
	for i, nd := range flow.nodes {
		s.xs[i] = float64(nd.col)
		s.ys[i] = nd.value
		s.cats[i] = nd.name
		s.dwell[i] = math.NaN()
		s.dwellP90[i] = math.NaN()
	}
	s.label = l.Label
	if s.label == "" {
		s.label = frameName
	}
	s.srcKey = "sankey\x00" + frameName
	return s
}

// previewGeneralFlowFrame is the sample a general flow shows before it is
// bound: energy from three sources through two carriers to three uses, a
// graph with a skip link and a node that only some paths reach.
func previewGeneralFlowFrame() data.Frame {
	return data.NewFrame("flow",
		data.StringField("source", []string{
			"Solar", "Wind", "Gas", "Solar", "Wind", "Gas", "Grid", "Grid", "Storage", "Gas",
		}),
		data.StringField("target", []string{
			"Grid", "Grid", "Grid", "Storage", "Storage", "Heat", "Homes", "Industry", "Homes", "Industry",
		}),
		data.NumberField("value", []float64{40, 55, 30, 15, 10, 25, 70, 55, 20, 12}),
	)
}

// sankeyGeneralPlacedFor lays a general flow out in the plot, reusing the
// last layout while the plot, the layer and the theme's spacing are the
// same: hover asks for the placement on every mouse move, and ordering a
// large graph is not free.
func sankeyGeneralPlacedFor(s series, g geom) (sankeyPlaced, bool) {
	flow := s.sankey
	key := sankeyGenKey{plot: g.plot, layer: s.layer, th: theme.Active(), space: theme.Active().Tokens.SpacingBase}
	if flow.cache != nil && flow.cacheKey == key {
		return *flow.cache, true
	}
	placed := sankeyGeneralLayout(*flow, g.plot, s.layer)
	if len(placed.nodes) != len(flow.nodes) {
		return sankeyPlaced{}, false
	}
	flow.cache, flow.cacheKey = &placed, key
	return placed, true
}

// sankeyGenKey is what a general flow's layout depends on besides the
// flow itself.
type sankeyGenKey struct {
	plot  render.Rect
	layer Layer
	th    *theme.Theme
	space int
}

// generalFlowSummary describes a general flow in words: every node by its
// full name with its flow and what enters and leaves it, then every link, so
// a name the picture shortened or left out is still there. It is "" for a
// chart without a general flow.
func (c *Chart) generalFlowSummary() string {
	for _, s := range c.resolved {
		if s.hidden || s.sankey == nil || !s.sankey.general {
			continue
		}
		flow := s.sankey
		val := func(v float64) string { return s.layer.ValuePrefix + arcFormat(v, "") + s.layer.ValueSuffix }
		in := make([]float64, len(flow.nodes))
		out := make([]float64, len(flow.nodes))
		for _, fl := range flow.links {
			out[fl.from] += fl.value
			in[fl.to] += fl.value
		}
		var b strings.Builder
		if s.label != "" {
			b.WriteString(s.label + ": ")
		}
		fmt.Fprintf(&b, "%d nodes, %d flows. Nodes: ", len(flow.nodes), len(flow.links))
		for i, nd := range flow.nodes {
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString(nd.name + " " + val(nd.value))
			switch {
			case in[i] > 0 && out[i] > 0:
				fmt.Fprintf(&b, " (in %s, out %s)", val(in[i]), val(out[i]))
			case in[i] > 0:
				fmt.Fprintf(&b, " (in %s)", val(in[i]))
			case out[i] > 0:
				fmt.Fprintf(&b, " (out %s)", val(out[i]))
			}
		}
		b.WriteString(". Flows: ")
		for i, fl := range flow.links {
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString(flow.nodes[fl.from].name + " to " + flow.nodes[fl.to].name + " " + val(fl.value))
			if fl.backward {
				b.WriteString(" (returns)")
			}
		}
		b.WriteString(".")
		return b.String()
	}
	return ""
}

// FlowColumnCounts is how many nodes the first general flow puts in each of
// its columns, left to right, or nil for a chart without one. A host reads it
// to give a flow the height its fullest column needs.
//
// **Requires:** the chart's frames and layers are set.
// **Ensures:** the counts follow the layer's FlowAlign and sum to the number
// of nodes.
func (c *Chart) FlowColumnCounts() []int {
	for _, s := range c.resolved {
		if s.hidden || s.sankey == nil || !s.sankey.general {
			continue
		}
		var out []int
		for _, nd := range s.sankey.nodes {
			for len(out) <= nd.col {
				out = append(out, 0)
			}
			out[nd.col]++
		}
		return out
	}
	return nil
}
