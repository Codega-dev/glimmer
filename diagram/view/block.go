package view

import (
	"math"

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
// Edges come from the line router (route.go), which widens the gaps of the grid
// where they need room and changes nothing else about it. A block's own style and its classes are drawn as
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

// blockGapMultOf is the least gap of the grid as a Space multiple: three units
// (eight when there are edges), scaled by the diagram's `block.padding` against Mermaid's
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
	m := blockMetrics{Gap: tk.Space(gapMult), MinW: tk.Space(blockMinWMult), MinH: tk.Space(blockMinHMult)}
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
	if len(root.Kids) == 0 {
		return g
	}
	sep := m.seps(routeSeps(tk))
	page, places := blockBoxes(root, m, sep)
	placeGrid(page, 0, 0, sep)
	byID := map[string]*routeBox{}
	for _, p := range places {
		if p.box == nil {
			continue
		}
		byID[p.item.ID] = p.box
		w := boxes[p.item.ID]
		if w == nil {
			continue
		}
		p.box.ports = cachedPorts(portsOfWidget(w, sep))
		if w.shape == diagram.ShapeCircle || w.shape == diagram.ShapeDoubleCircle {
			// A circle stays round, in the middle of its cell.
			side := min(p.box.rect.W, p.box.rect.H)
			p.grid.cells[p.cell].own = [2]int{side, side}
		}
	}
	// Groups first, outermost first, so a member can name its parent.
	for _, gr := range parentFirst(data.Groups) {
		if byID[gr.ID] != nil && boxes[gr.ID] == nil {
			_ = g.AddNode(blockGroupNode(gr, titles[gr.ID], blockStyle(d, gr.Classes, gr.Style), gid))
		}
	}
	for _, p := range places {
		if w := boxes[p.item.ID]; p.box != nil && w != nil {
			_ = g.AddNode(&graphs.GraphNode{NodeID: p.item.ID, Widget: w, ParentID: p.parent.ID})
		}
	}
	for i, e := range data.Edges {
		if byID[e.From] != nil && byID[e.To] != nil {
			_ = g.AddEdge(graphEdge(d, e, i, tk))
		}
	}
	if len(g.Edges()) == 0 {
		placeGrid(page, 0, 0, sep) // the circles have their size now
	} else {
		lines, edges := graphLines(g, byID)
		routeDiagram(routeInput{sep: sep, page: page, lines: lines})
		takeRoutes(lines, edges)
	}
	for id, b := range byID {
		n := g.Node(id)
		if !b.group {
			n.X, n.Y, n.W, n.H = b.rect.X, b.rect.Y, b.rect.W, b.rect.H
			continue
		}
		n.X, n.Y = b.title.X, b.title.Y
		if len(g.Edges()) > 0 {
			n.ChromeW, n.ChromeH = b.rect.W, b.rect.H
		}
	}
	return g
}

// blockGroupNode is the graph node of nested block gr in style st: its title,
// which may be nil, is the node's widget, and its colours the chrome's.
func blockGroupNode(gr *diagram.Group, title *richLabel, st diagram.Style, gid string) *graphs.GraphNode {
	tk := theme.Active().Tokens
	gn := &graphs.GraphNode{NodeID: gr.ID, ParentID: gr.Parent, ZBack: true, W: 1, H: 1, ChromeDash: st.Dash != nil}
	if title == nil {
		title = newRichLabel(gid+".group."+gr.ID, diagram.Text{}, false, false)
	} else {
		sz := title.Measure(render.Constraints{})
		gn.W, gn.H = sz.W, sz.H
		switch {
		case st.Color != nil:
			title.SetTextColor(st.Color.Resolve(tk))
		case st.Fill != nil:
			title.SetTextColor(inkOn(st.Fill.Resolve(tk), tk))
		}
	}
	gn.Widget = title
	if st.Fill != nil {
		gn.ChromeFill = *st.Fill
	}
	if st.Stroke != nil {
		gn.ChromeStroke = *st.Stroke
	}
	return gn
}
