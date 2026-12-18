package view

import (
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindFlowchart, buildFlowchart) }

// Edge stroke widths, in pixels: Mermaid draws a normal link 2 px wide and a
// thick one 3 px; glimmer's hairline is 1.
const (
	edgeWidthNormal = 1
	edgeWidthThick  = 3
)

// graphFigure is the widget of a graph-shaped diagram (a flowchart, a state
// diagram): a read-only Figure graph, with the document's accessible summary
// beside it.
//
// It exists for two reasons. TextSummary is the text a host gives assistive
// output (glimmer has no accessibility API yet, so the figure only produces
// the text, as charts' arc does). And Layout lays the graph out in the same
// rectangle, so a host that gives a figure its bounds gets frames placed at
// the zoom that fits.
//
// **invariant:** the body (the graph, or the uml diagram around it) is the only
// child, and always fills the figure's bounds; the figure holds no state the
// graph does not.
type graphFigure struct {
	*core.BaseWidget
	graph   *graphs.Graph
	body    core.Widget
	summary string
}

func newGraphFigure(id string, g *graphs.Graph, summary string) *graphFigure {
	f := &graphFigure{BaseWidget: core.NewBaseWidget(id), graph: g, body: g, summary: summary}
	f.SetSelf(f)
	f.AddChild(g)
	return f
}

// TextSummary is the figure's accessible text: title, accessible title and
// description, then "Flowchart, 16 nodes, 21 edges".
func (f *graphFigure) TextSummary() string { return f.summary }

// Measure reports the graph's natural size at the offered width: the whole
// diagram at the zoom that fits, at full height.
func (f *graphFigure) Measure(c render.Constraints) render.Size { return f.body.Measure(c) }

// Layout gives the whole rectangle to the graph.
func (f *graphFigure) Layout(r render.Rect) {
	f.SetBounds(r)
	f.body.Layout(r)
}

// Draw paints the graph.
func (f *graphFigure) Draw(s canvas.Surface) { f.body.Draw(s) }

// buildFlowchart turns a flowchart document into its figure.
//
// **Requires:** d.Kind is KindFlowchart; d.Graph may be nil (an empty figure).
// **Ensures:** the graph holds one node per model node and one per group (a
// group is a node with members), and one edge per model edge, a hidden one
// included; the arrangement is the same on every call for the same document.
func buildFlowchart(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.flowchart", flowchartGraph(d, host), Summary(d))
}

// newFigureGraph is an empty read-only Figure graph named gid, the base every
// graph-shaped diagram builds on.
func newFigureGraph(gid string) *graphs.Graph {
	g := graphs.NewGraph(gid)
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		// The variant is registered by the graphs package's own init; its
		// absence is a build error, not a document one.
		panic(err)
	}
	return g
}

// flowchartGraph is the Figure graph of d, arranged.
func flowchartGraph(d *diagram.Doc, host Host) *graphs.Graph {
	gid := "flowchart"
	g := newFigureGraph(gid)
	tk := theme.Active().Tokens
	data := d.Graph
	if data == nil {
		return g
	}
	pinned := map[string]bool{}
	groupDir := map[string]graphs.ArrangeDirection{}
	for _, gr := range data.Groups {
		addGroup(g, d, gr, gid, gr.Parent)
		if gr.Direction != diagram.DirUnset {
			groupDir[gr.ID] = arrangeDirection(gr.Direction)
		}
	}
	for _, n := range data.Nodes {
		w := newShapeNode(gid+"."+n.ID, n, nodeStyle(d, n), host, nodeOpts{})
		gn := &graphs.GraphNode{NodeID: n.ID, Widget: w, ParentID: n.Group}
		if n.Pos != nil {
			gn.X, gn.Y = n.Pos.X, n.Pos.Y
			pinned[n.ID] = true
		}
		_ = g.AddNode(gn)
	}
	for i, e := range data.Edges {
		_ = g.AddEdge(graphEdge(d, e, i, tk))
	}
	arrangeFigure(g, d, pinned, groupDir, 0)
	return g
}

// arrangeFigure lays g out as the document asks: the header direction at the
// top level, groupDir inside the groups that name one, the spacing that leaves
// room for edge labels, and the nodes in pinned where they are. A positive
// componentSep replaces the layout's gap between parts of a level that no edge
// joins.
func arrangeFigure(g *graphs.Graph, d *diagram.Doc, pinned map[string]bool, groupDir map[string]graphs.ArrangeDirection, componentSep int) {
	if len(g.Nodes()) == 0 {
		return
	}
	dir := arrangeDirection(d.Direction)
	base := arrangeSpacing(d, dir)
	base.Pinned = pinned
	if componentSep > 0 {
		base.ComponentSep = componentSep
	}
	g.AutoArrangeNested(graphs.NestedArrange{Base: base, Direction: dir, GroupDirection: groupDir})
}

// addGroup registers a group as a graph node under parent.
func addGroup(g *graphs.Graph, d *diagram.Doc, gr *diagram.Group, gid, parent string) {
	_ = g.AddNode(groupNode(d, gr, gid, parent))
}

// groupNode is the graph node of a group under parent: its title is the node's
// widget, and its style becomes the chrome's overrides. A group with no members
// is a box around its title, as Mermaid draws it.
func groupNode(d *diagram.Doc, gr *diagram.Group, gid, parent string) *graphs.GraphNode {
	st := groupStyle(d, gr)
	title := newRichLabel(gid+".group."+gr.ID, gr.Label, isBold(st.FontWeight), false)
	title.Inert = true
	// Text colour as a node's: the style's, else the more readable ink over a
	// fill the document set (the theme's ink may not read on it).
	switch tk := theme.Active().Tokens; {
	case st.Color != nil:
		title.SetTextColor(st.Color.Resolve(tk))
	case st.Fill != nil:
		title.SetTextColor(inkOn(st.Fill.Resolve(tk), tk))
	}
	gn := &graphs.GraphNode{NodeID: gr.ID, Widget: title, ParentID: parent, ZBack: true, Container: true}
	if st.Fill != nil {
		gn.ChromeFill = *st.Fill
	}
	if st.Stroke != nil {
		gn.ChromeStroke = *st.Stroke
	}
	gn.ChromeDash = st.Dash != nil
	return gn
}

// groupStyle resolves a subgraph's style as a node's is: the `default` class,
// its own classes in order, then its own `style`.
func groupStyle(d *diagram.Doc, gr *diagram.Group) diagram.Style {
	return nodeStyle(d, &diagram.Node{Classes: gr.Classes, Style: gr.Style})
}

// arrangeDirection maps a model direction to the layout's. Unset is top to
// bottom, as Mermaid reads a header with no direction.
func arrangeDirection(d diagram.Direction) graphs.ArrangeDirection {
	switch d {
	case diagram.DirBT:
		return graphs.ArrangeBT
	case diagram.DirLR:
		return graphs.ArrangeLR
	case diagram.DirRL:
		return graphs.ArrangeRL
	}
	return graphs.ArrangeTB
}

// graphEdge is the graph edge for model edge e, the i-th of the diagram.
//
// The stroke is, in Mermaid's order, the document's default linkStyle, the
// edge's classes, then the edge's own linkStyle. The line is dashed for a
// dotted link or any stroke-dasharray, and thick for a thick link unless the
// style gives a width. `color` colours the label.
func graphEdge(d *diagram.Doc, e *diagram.Edge, i int, tk theme.Tokens) *graphs.GraphEdge {
	ge := &graphs.GraphEdge{
		EdgeID:         edgeID(e, i),
		FromID:         e.From,
		ToID:           e.To,
		Style:          graphs.EdgeOrthogonal,
		SourceMarker:   graphMarker(e.FromMarker),
		TargetMarker:   graphMarker(e.ToMarker),
		Label:          e.Label.Plain(),
		SourceLabel:    e.FromLabel.Plain(),
		TargetLabel:    e.ToLabel.Plain(),
		LabelPlacement: graphs.LabelOnLine,
		Width:          edgeWidthNormal,
		Hidden:         e.Line == diagram.LineInvisible,
	}
	switch e.Line {
	case diagram.LineDotted:
		ge.Line = graphs.LineDashed
	case diagram.LineThick:
		ge.Width = edgeWidthThick
	}
	st := edgeStyle(d, e)
	if st.Stroke != nil {
		c := st.Stroke.Resolve(tk)
		ge.Color = &c
	}
	if st.StrokeWidth != nil && *st.StrokeWidth > 0 {
		ge.Width = max(1, int(math.Round(*st.StrokeWidth)))
	}
	if st.Dash != nil {
		ge.Line = graphs.LineDashed
	}
	if st.Color != nil {
		ge.LabelColor = *st.Color
	}
	return ge
}

// edgeID names an edge in the graph: the parser's key, or its position.
func edgeID(e *diagram.Edge, i int) string {
	if e.Key != "" {
		return e.Key
	}
	return "edge" + strconv.Itoa(i)
}

// edgeStyle layers an edge's style: the default linkStyle, its classes, its
// own.
func edgeStyle(d *diagram.Doc, e *diagram.Edge) diagram.Style {
	var st diagram.Style
	if raw, ok := d.Extras.Get("mermaid", "linkstyle-default"); ok {
		st = diagram.ParseStyle(raw)
	}
	for _, name := range e.Classes {
		if c := d.Classes[name]; c != nil {
			st = c.Style.Over(st)
		}
	}
	return e.Style.Over(st)
}

// graphMarker maps an endpoint decoration to the graph's. A marker the graph
// has no form of draws as an arrow, so the direction still reads.
func graphMarker(m diagram.Marker) graphs.EdgeMarker {
	switch m {
	case diagram.MarkerNone:
		return graphs.MarkerNone
	case diagram.MarkerArrow:
		return graphs.MarkerArrow
	case diagram.MarkerOpenArrow:
		return graphs.MarkerOpenArrow
	case diagram.MarkerCross:
		return graphs.MarkerCross
	case diagram.MarkerCircle:
		return graphs.MarkerCircle
	case diagram.MarkerTriangleOpen:
		return graphs.MarkerOpenTriangle
	case diagram.MarkerTriangleFilled:
		return graphs.MarkerFilledTriangle
	case diagram.MarkerDiamondOpen:
		return graphs.MarkerOpenDiamond
	case diagram.MarkerDiamondFilled:
		return graphs.MarkerFilledDiamond
	case diagram.MarkerLollipop:
		return graphs.MarkerLollipop
	case diagram.MarkerOne:
		return graphs.MarkerOne
	case diagram.MarkerZeroOrOne:
		return graphs.MarkerZeroOrOne
	case diagram.MarkerOneOrMore:
		return graphs.MarkerOneOrMore
	case diagram.MarkerZeroOrMore:
		return graphs.MarkerZeroOrMore
	}
	return graphs.MarkerArrow
}

// unreadLines counts the lines of d that the reader could not understand: the
// lines of every raw statement, blank ones not counted.
func unreadLines(d *diagram.Doc) int {
	n := 0
	for _, r := range d.Raw {
		for _, ln := range strings.Split(r.Text, "\n") {
			if strings.TrimSpace(ln) != "" {
				n++
			}
		}
	}
	return n
}
