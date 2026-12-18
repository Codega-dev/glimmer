package view

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindBlock, buildBlock) }

// Distances of a block diagram, as Space multiples: Mermaid's padding is 8 px,
// which is two grid units; the gap here is three, so a line has room to run
// between two blocks, and the smallest column and row are a few units.
const (
	blockGapMult = 3
	// blockEdgeGapMult is the gap of a diagram that has edges: a line and its
	// arrowhead run in it.
	blockEdgeGapMult = 8
	blockMinWMult    = 8
	blockMinHMult    = 6
	// blockDefaultPadding is Mermaid's `block.padding`, the pixels the setting
	// is measured against.
	blockDefaultPadding = 8.0
)

// buildBlock turns a block diagram into its figure.
//
// The blocks stand on a column grid (block_layout.go says how it is laid out),
// each drawn as the flowchart draws its shape, a nested block as a box with its
// title and the blocks it holds, an arrow with a head on each side it points to.
// Edges are the graph's own: routed around the blocks they do not join, with
// their markers and labels. A block's own style and its classes are drawn as
// written; everything else comes from the theme.
//
// **Requires:** d.Kind is KindBlock; d.Graph may be nil (an empty figure).
// **Ensures:** one graph node per block that is drawn (a `space` draws nothing,
// and a nested block with nothing in it is a box), one group per nested block that
// holds one, and one edge per model edge; the arrangement is the same on every
// call for the same document. Raw statements are not drawn.
func buildBlock(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.block", blockGraph(d, host), Summary(d))
}

// blockStyle is the style a block draws with: the class `default` when it has
// no class of its own, else its classes in order, then its own style. (Mermaid
// gives a block the class `default` only when it has none.)
func blockStyle(d *diagram.Doc, classes []string, own diagram.Style) diagram.Style {
	var st diagram.Style
	if len(classes) == 0 {
		if c := d.Classes["default"]; c != nil {
			st = c.Style.Over(st)
		}
	}
	for _, name := range classes {
		if c := d.Classes[name]; c != nil {
			st = c.Style.Over(st)
		}
	}
	return own.Over(st)
}

// blockGapMultOf is the gap of the grid as a Space multiple: three units (five
// when there are edges), scaled by the diagram's `block.padding` against Mermaid's
// default of 8.
func blockGapMultOf(d *diagram.Doc) float64 {
	base := float64(blockGapMult)
	if d.Graph != nil && len(d.Graph.Edges) > 0 {
		base = blockEdgeGapMult
	}
	if g := d.Graph; g != nil && g.Block != nil && g.Block.Padding != nil && *g.Block.Padding >= 0 {
		return math.Max(1, math.Round(base**g.Block.Padding/blockDefaultPadding))
	}
	return base
}

// blockDrawn reports whether a nested block holds something that draws.
func blockDrawn(tree map[string][]diagram.BlockChild, id string) bool {
	for _, k := range tree[id] {
		switch {
		case k.Group != nil && blockDrawn(tree, k.Group.ID):
			return true
		case k.Node != nil && (k.Node.Block == nil || !k.Node.Block.Space):
			return true
		}
	}
	return false
}

// blockGraph is the Figure graph of d, laid out.
func blockGraph(d *diagram.Doc, host Host) *graphs.Graph {
	gid := "block"
	g := newFigureGraph(gid)
	tk := theme.Active().Tokens
	data := d.Graph
	if data == nil {
		return g
	}
	gapMult := blockGapMultOf(d)
	g.SetGraphContainerPadding(gapMult)
	m := blockMetrics{Gap: tk.Space(gapMult), MinW: tk.Space(blockMinWMult), MinH: tk.Space(blockMinHMult), Seps: blockSeps(d, tk)}
	m.ColGap, m.RowGap = blockLabelGaps(d, tk, m.Gap)
	tree := diagram.BlockTree(data)
	wrapW := tk.Space(wrapMult)

	boxes := map[string]*shapeNode{}
	titles := map[string]*richLabel{}
	// groupItem is a nested block: its title's size, its columns and what it holds.
	// One with nothing in it that draws is a box with its title, of the size a box has.
	var items func(parent string) []*blockItem
	groupItem := func(gr *diagram.Group) *blockItem {
		it := &blockItem{ID: gr.ID, Group: true, Span: gr.Block.BlockSpan(), Kids: items(gr.ID)}
		if gr.Block != nil {
			it.Cols = gr.Block.Columns
		}
		st := blockStyle(d, gr.Classes, gr.Style)
		if !blockDrawn(tree, gr.ID) {
			n := &diagram.Node{ID: gr.ID, Label: gr.Label, Shape: diagram.ShapeRect}
			w := newShapeNode(gid+"."+gr.ID, n, st, host, nodeOpts{WrapW: wrapW})
			boxes[gr.ID] = w
			sz := w.Measure(render.Constraints{})
			return &blockItem{ID: gr.ID, Span: it.Span, W: sz.W, H: sz.H}
		}
		if gr.Label.Raw != "" {
			title := newRichLabel(gid+".group."+gr.ID, gr.Label, isBold(st.FontWeight), false)
			title.Inert = true
			titles[gr.ID] = title
			sz := title.Measure(render.Constraints{})
			it.W, it.H = sz.W, sz.H
		}
		return it
	}
	nodeItem := func(n *diagram.Node) *blockItem {
		it := &blockItem{ID: n.ID, Span: n.Block.BlockSpan()}
		if n.Block != nil && n.Block.Space {
			it.Space = true
			return it
		}
		var dirs []string
		if n.Block != nil {
			dirs = n.Block.Dirs
		}
		w := newShapeNode(gid+"."+n.ID, n, blockStyle(d, n.Classes, n.Style), host, nodeOpts{Dirs: dirs, WrapW: wrapW})
		boxes[n.ID] = w
		sz := w.Measure(render.Constraints{})
		it.W, it.H = sz.W, sz.H
		return it
	}
	items = func(parent string) []*blockItem {
		var out []*blockItem
		for _, k := range tree[parent] {
			if k.Group != nil {
				out = append(out, groupItem(k.Group))
			} else {
				out = append(out, nodeItem(k.Node))
			}
		}
		return out
	}
	root := &blockItem{ID: "", Group: true, Span: 1, Kids: items("")}
	if data.Block != nil {
		root.Cols = data.Block.Columns
	}
	grid := layoutBlocks(root, m)

	byID := map[string]blockCell{}
	for _, c := range grid.Cells {
		byID[c.ID] = c
	}
	// Groups first, outermost first, so a member can name its parent.
	for _, gr := range parentFirst(data.Groups) {
		c, ok := byID[gr.ID]
		if !ok || boxes[gr.ID] != nil {
			continue
		}
		st := blockStyle(d, gr.Classes, gr.Style)
		var title core.Widget = titles[gr.ID]
		gn := &graphs.GraphNode{NodeID: gr.ID, ParentID: gr.Parent, ZBack: true, X: c.X + m.Gap, Y: c.Y + m.Gap, W: 1, H: 1}
		if t := titles[gr.ID]; t != nil {
			sz := t.Measure(render.Constraints{})
			gn.W, gn.H = sz.W, sz.H
			switch {
			case st.Color != nil:
				t.SetTextColor(st.Color.Resolve(tk))
			case st.Fill != nil:
				t.SetTextColor(inkOn(st.Fill.Resolve(tk), tk))
			}
		} else {
			title = newRichLabel(gid+".group."+gr.ID, diagram.Text{}, false, false)
		}
		gn.Widget = title
		if st.Fill != nil {
			gn.ChromeFill = *st.Fill
		}
		if st.Stroke != nil {
			gn.ChromeStroke = *st.Stroke
		}
		gn.ChromeDash = st.Dash != nil
		_ = g.AddNode(gn)
	}
	for _, c := range grid.Cells {
		if c.Space {
			continue
		}
		w := boxes[c.ID]
		if w == nil {
			continue // a nested block that is a group
		}
		x, y, cw, ch := c.X, c.Y, c.W, c.H
		if w.shape == diagram.ShapeCircle || w.shape == diagram.ShapeDoubleCircle {
			// A circle stays round, in the middle of its cell.
			side := min(cw, ch)
			x, y, cw, ch = x+(cw-side)/2, y+(ch-side)/2, side, side
		}
		_ = g.AddNode(&graphs.GraphNode{NodeID: c.ID, Widget: w, ParentID: c.Parent, X: x, Y: y, W: cw, H: ch})
	}
	for i, e := range data.Edges {
		if _, from := byID[e.From]; !from {
			continue
		}
		if _, to := byID[e.To]; !to {
			continue
		}
		_ = g.AddEdge(graphEdge(d, e, i, tk))
	}
	return g
}

// blockSeps are the gaps the labelled edges of d ask for. An edge's label sits on
// the stretch of line between the two blocks it joins; when they are neighbours
// in the grid that stretch is the gap between them, so the gap is widened to take
// the label with the margin each end of the edge needs for its arrowhead (the
// same margins the flowchart's layers get). Edges between blocks with something
// in between need nothing: the line runs a long way, and the label finds a clear
// stretch of it.
func blockSeps(d *diagram.Doc, tk theme.Tokens) []blockSep {
	if d.Graph == nil {
		return nil
	}
	type pair struct{ k, w, h int }
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	pairs := map[[2]string]*pair{}
	var order [][2]string
	for _, e := range d.Graph.Edges {
		plain := e.Label.Plain()
		if plain == "" || e.From == e.To {
			continue
		}
		key := [2]string{e.From, e.To}
		if key[0] > key[1] {
			key[0], key[1] = key[1], key[0]
		}
		p := pairs[key]
		if p == nil {
			p = &pair{}
			pairs[key] = p
			order = append(order, key)
		}
		lines := strings.Split(plain, "\n")
		p.k++
		p.h = max(p.h, lineH*len(lines))
		for _, ln := range lines {
			p.w = max(p.w, render.MeasureUITextWidth(ln))
		}
	}
	margins := 2*tk.Space(labelEndMult) + 2*tk.Space(labelClearMult)
	along := func(k, x int) int {
		if k > 2 {
			return (k-1)*x + (k-2)*2*tk.Space(labelClearMult)
		}
		return x
	}
	var out []blockSep
	for _, key := range order {
		p := pairs[key]
		out = append(out, blockSep{A: key[0], B: key[1], W: along(p.k, p.w) + margins, H: along(p.k, p.h) + margins})
	}
	return out
}

// blockLabelGaps are the least gaps of a diagram with labelled edges: what a line that
// crosses a gap needs for its label. A column gap holds the lines that run up and down
// between two columns, and a label beside one needs half its width; a row gap holds
// the lines that run across, and a label on one needs its height with the margins an
// arrowhead asks. A diagram with no labelled edge keeps the grid's gap.
func blockLabelGaps(d *diagram.Doc, tk theme.Tokens, gap int) (col, row int) {
	col, row = gap, gap
	if d.Graph == nil {
		return
	}
	w, h := widestEdgeLabel(d)
	if w == 0 {
		return
	}
	margins := 2*tk.Space(labelEndMult) + 2*tk.Space(labelClearMult)
	return max(gap, w/2), max(gap, h+margins)
}
