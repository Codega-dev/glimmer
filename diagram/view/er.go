package view

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/uml"
)

func init() { registerBuilder(diagram.KindER, buildER) }

// buildER turns an entity relationship diagram into its figure.
//
// **Requires:** d.Kind is KindER; d.Graph may be nil (an empty figure).
// **Ensures:** every entity is a graph node drawn as a flat card (its name
// centred, then its attributes in aligned columns), every subgraph a group,
// every relationship an edge with a crow's-foot marker at each end; names and
// roles read as Markdown, as Mermaid reads them. The arrangement is the same
// on every call for the same document. Raw statements are not drawn and change
// nothing else.
func buildER(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.er", erGraph(markdownLabels(d), host), Summary(d))
}

// markdownLabels is d with every entity name, subgraph title and role marked
// as Markdown, which is how Mermaid draws them (their label type is
// "markdown"). The codec keeps the text as written, so the reading is the
// view's; d itself is left alone.
func markdownLabels(d *diagram.Doc) *diagram.Doc {
	c := d.Clone()
	if c.Graph == nil {
		return c
	}
	for _, n := range c.Graph.Nodes {
		n.Label.Markdown = true
	}
	for _, gr := range c.Graph.Groups {
		gr.Label.Markdown = true
	}
	for _, e := range c.Graph.Edges {
		e.Label.Markdown = true
	}
	return c
}

// erMarker maps a cardinality to the graph's marker. Mermaid 12.4.1 draws
// nothing for the parent cardinality (`u`): its renderer asks for a marker it
// never defines, so the line simply ends at the entity. The view does the same
// rather than invent a symbol the reference does not have.
func erMarker(m diagram.Marker) graphs.EdgeMarker {
	if m == diagram.MarkerMDParent {
		return graphs.MarkerNone
	}
	return graphMarker(m)
}

// erGraph is the Figure graph of d, arranged.
func erGraph(d *diagram.Doc, host Host) *graphs.Graph {
	gid := "er"
	g := newFigureGraph(gid)
	tk := theme.Active().Tokens
	data := d.Graph
	if data == nil {
		return g
	}
	groupDir := map[string]graphs.ArrangeDirection{}
	for _, gr := range parentFirst(data.Groups) {
		addGroup(g, d, gr, gid, gr.Parent)
		if gr.Direction != diagram.DirUnset {
			groupDir[gr.ID] = arrangeDirection(gr.Direction)
		}
	}
	for _, n := range data.Nodes {
		w := newEntityNode(gid+"."+n.ID, n, nodeStyle(d, n))
		_ = g.AddNode(&graphs.GraphNode{NodeID: n.ID, Widget: w, ParentID: n.Group})
	}
	for i, e := range data.Edges {
		ge := graphEdge(d, e, i, tk)
		ge.SourceMarker, ge.TargetMarker = erMarker(e.FromMarker), erMarker(e.ToMarker)
		if e.From == e.To {
			// A loop's label sits above it: on it, the label would cover the
			// loop itself.
			ge.LabelPlacement = graphs.LabelAbove
		}
		_ = g.AddEdge(ge)
	}
	arrangeER(g, d, groupDir)
	return g
}

// arrangeER lays g out as arrangeFigure does, with the gap between layers
// widened for the cardinality markers: a crow's foot reaches 20 px or more
// from its entity, and a line has a marker at each end, so the stretch between
// two entities must hold both plus the role's label.
func arrangeER(g *graphs.Graph, d *diagram.Doc, groupDir map[string]graphs.ArrangeDirection) {
	if len(g.Nodes()) == 0 {
		return
	}
	dir := arrangeDirection(d.Direction)
	o := arrangeSpacing(d, dir)
	reach := 0.0
	for _, e := range d.Graph.Edges {
		a, _ := graphs.MarkerExtent(erMarker(e.FromMarker), edgeWidthNormal)
		b, _ := graphs.MarkerExtent(erMarker(e.ToMarker), edgeWidthNormal)
		reach = max(reach, a+b)
	}
	if w, _ := widestEdgeLabel(d); w > 0 {
		o.LayerSep += int(reach + 0.5)
	} else {
		o.LayerSep = max(o.LayerSep, int(reach+0.5)+theme.Active().Tokens.Space(layerClearMult))
	}
	g.AutoArrangeNested(graphs.NestedArrange{Base: o, Direction: dir, GroupDirection: groupDir})
}

// layerClearMult is the clear line kept between the markers of a relationship
// that has no role, as a Space multiple.
const layerClearMult = 6

// parentFirst is groups ordered so that every group follows the one that holds
// it: the graph takes a node only after its parent. Mermaid's database lists a
// subgraph before the one that contains it when the inner one closes first, so
// the model's order is not enough.
//
// **Ensures:** every group appears once, and a group whose parent is not among
// them is treated as a top-level one; the order among groups with no bearing on
// one another is the model's.
func parentFirst(groups []*diagram.Group) []*diagram.Group {
	byID := map[string]*diagram.Group{}
	for _, gr := range groups {
		byID[gr.ID] = gr
	}
	var out []*diagram.Group
	state := map[string]int{} // 1: being placed, 2: placed
	var place func(gr *diagram.Group)
	place = func(gr *diagram.Group) {
		if state[gr.ID] != 0 {
			return
		}
		state[gr.ID] = 1
		if up := byID[gr.Parent]; up != nil && state[up.ID] == 0 {
			place(up)
		}
		state[gr.ID] = 2
		out = append(out, gr)
	}
	for _, gr := range groups {
		place(gr)
	}
	return out
}

// Spacing inside an entity, as Space multiples.
const (
	// entityColGapMult separates the columns of the attribute table.
	entityColGapMult = 3
	// entityCommentMult is the widest a comment draws before it wraps: the
	// markdown wrap width, so a long comment is as wide as a long name.
	entityCommentMult = wrapMult
)

// attrColumns are the columns of an entity's attribute table, in order.
const (
	colType = iota
	colName
	colKeys
	colComment
	numCols
)

// newEntityNode builds the node of an entity: a flat card in the look of a
// class box in a figure, its style laid over the theme's defaults.
//
// **Ensures:** a column no attribute uses takes no room; an entity with no
// attributes is its name alone.
func newEntityNode(id string, n *diagram.Node, st diagram.Style) core.Widget {
	tk := theme.Active().Tokens
	lk := resolveLook(st, tk)
	name := newRichLabel(id+".name", n.Label, lk.bold, lk.italic)
	name.Inert = true
	name.SetTextColor(lk.text)
	card := uml.Card{NodeID: id, Flat: true, HeaderContent: newPadded(id+".hdr", name, tk.Space(1))}
	if n.Entity != nil && len(n.Entity.Attributes) > 0 {
		card.Sections = []uml.Section{{Rows: []core.Widget{newAttrTable(id+".attrs", n.Entity.Attributes, st, lk)}}}
	}
	w := card.Build()
	if box, ok := w.(*inputs.Container); ok {
		if st.Fill != nil {
			box.Fill = *st.Fill
		}
		if st.Stroke != nil {
			box.BorderColor = *st.Stroke
		}
		if st.StrokeWidth != nil && *st.StrokeWidth >= 0 {
			box.BorderWidth = theme.DimValue{Literal: max(0, int(*st.StrokeWidth+0.5))}
		}
	}
	return w
}

// padded gives a child room below it.
type padded struct {
	*core.BaseWidget
	child  core.Widget
	bottom int
}

func newPadded(id string, child core.Widget, bottom int) *padded {
	p := &padded{BaseWidget: core.NewBaseWidget(id), child: child, bottom: bottom}
	p.SetSelf(p)
	p.AddChild(child)
	return p
}

func (p *padded) Measure(c render.Constraints) render.Size {
	sz := p.child.Measure(c)
	return render.Size{W: sz.W, H: sz.H + p.bottom}
}

func (p *padded) Layout(r render.Rect) {
	p.SetBounds(r)
	p.child.Layout(render.Rect{X: r.X, Y: r.Y, W: r.W, H: max(0, r.H-p.bottom)})
}

func (p *padded) Draw(s canvas.Surface) { p.child.Draw(s) }

// attrTable is the attribute rows of an entity in aligned columns: one column
// each for type, name, keys and comment, left to right, a column wide as its
// widest cell. A comment wraps at entityCommentMult; a row is as tall as its
// tallest cell, so nothing is clipped.
//
// **invariant:** every cell of a column starts at the same x, and a column no
// attribute fills has no width and no gap.
// **invariant:** the table's size depends only on the attributes and the
// theme's text metrics, never on colour.
type attrTable struct {
	*core.BaseWidget
	// cells[r][c] is nil where attribute r has nothing in column c.
	cells [][numCols]*inputs.Label
	used  [numCols]bool

	// Geometry from the last measure: column widths and row heights, and each
	// cell's own height, so a short cell sits at the top of a tall row.
	colW  []int
	rowH  []int
	cellH [][numCols]int
	maxW  int
}

// newAttrTable builds the table of attrs. A style colour tints every cell; with
// none, the type and comment sit back in the theme's muted ink and the name in
// its text ink.
func newAttrTable(id string, attrs []diagram.EntityAttribute, st diagram.Style, lk look) *attrTable {
	tk := theme.Active().Tokens
	t := &attrTable{BaseWidget: core.NewBaseWidget(id)}
	t.SetSelf(t)
	muted := lk.text
	if st.Color == nil && st.Fill == nil {
		muted = tk.OnSurfaceVariant
	}
	for r, a := range attrs {
		var row [numCols]*inputs.Label
		text := [numCols]string{a.Type, a.Name, strings.Join(a.Keys, ", "), a.Comment}
		for c, s := range text {
			if s == "" {
				continue
			}
			l := inputs.NewLabel(id+".r"+itoa(r)+"c"+itoa(c), s)
			l.SetSelectable(false)
			l.Focusable = false
			l.Inert = true
			ink := lk.text
			if c == colType || c == colComment {
				ink = muted
			}
			setInk(l, ink)
			if c == colComment {
				l.Wrap = true
			}
			if c == colName && lk.bold {
				l.SetFontWeight(700)
			}
			row[c] = l
			t.used[c] = true
			t.AddChild(l)
		}
		t.cells = append(t.cells, row)
	}
	return t
}

// setInk colours a label's text with a literal tone.
func setInk(l *inputs.Label, c color.RGBA) { l.SetTextColor(c) }

// commentW is the width a comment wraps at.
func commentW() int { return theme.Active().Tokens.Space(entityCommentMult) }

// measure fills the column widths and row heights for a width the comment
// column may take, and returns the table's size.
func (t *attrTable) measure(commentMax int) render.Size {
	gap := theme.Active().Tokens.Space(entityColGapMult)
	t.colW = make([]int, numCols)
	t.rowH = make([]int, len(t.cells))
	t.cellH = make([][numCols]int, len(t.cells))
	for r, row := range t.cells {
		for c, l := range row {
			if l == nil {
				continue
			}
			con := render.Constraints{}
			if c == colComment {
				con.MaxW = commentMax
			}
			sz := l.Measure(con)
			t.colW[c] = max(t.colW[c], sz.W)
			t.rowH[r] = max(t.rowH[r], sz.H)
			t.cellH[r][c] = sz.H
		}
	}
	w, cols := 0, 0
	for c := 0; c < numCols; c++ {
		if !t.used[c] {
			continue
		}
		w += t.colW[c]
		cols++
	}
	if cols > 1 {
		w += (cols - 1) * gap
	}
	h := 0
	for _, rh := range t.rowH {
		h += rh
	}
	t.maxW = w
	return render.Size{W: w, H: h}
}

// Measure reports the table's natural size.
func (t *attrTable) Measure(c render.Constraints) render.Size {
	return t.measure(commentW())
}

// Layout places each cell in its column and row; the comment column takes any
// width the card has beyond the table's natural one.
func (t *attrTable) Layout(r render.Rect) {
	t.SetBounds(r)
	t.measure(commentW())
	gap := theme.Active().Tokens.Space(entityColGapMult)
	extra := max(0, r.W-t.maxW)
	x := r.X
	xs := [numCols]int{}
	ws := [numCols]int{}
	for c := 0; c < numCols; c++ {
		if !t.used[c] {
			continue
		}
		xs[c], ws[c] = x, t.colW[c]
		if c == colComment {
			ws[c] += extra
		}
		x += ws[c] + gap
	}
	y := r.Y
	for ri, row := range t.cells {
		for c, l := range row {
			if l != nil {
				l.Layout(render.Rect{X: xs[c], Y: y, W: ws[c], H: t.cellH[ri][c]})
			}
		}
		y += t.rowH[ri]
	}
}

// Draw paints the cells.
func (t *attrTable) Draw(s canvas.Surface) {
	for _, ch := range t.Children() {
		ch.Draw(s)
	}
}
