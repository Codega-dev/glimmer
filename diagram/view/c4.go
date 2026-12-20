package view

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindC4, buildC4) }

// buildC4 turns a C4 diagram into its figure.
//
// **Requires:** d.Kind is KindC4; d.Graph may be nil (an empty figure).
// **Ensures:** every element is a card (its name, its type and technology in
// brackets, its description wrapped) in the outline its type has; every
// boundary and deployment node is a dashed group titled with its name, its type
// in brackets and its description; every relation is an edge with its label,
// technology and description, an arrowhead at each end the kind asks for,
// numbered in a dynamic diagram; the arrangement is the same on every call for
// the same document. Elements stand in Mermaid's rows (UpdateLayoutConfig sets
// how many to a row) and a relation between boxes that face each other squarely
// is one straight line. The colours UpdateElementStyle and UpdateRelStyle set
// are drawn as written; sprites, tags, the offsets of a relation's text and
// the `$link` of a boundary or a relation (Mermaid follows none) are kept and
// not drawn. Raw statements are not drawn and change nothing else.
func buildC4(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.c4", c4Graph(d, host), Summary(d))
}

// c4Label is the text a relation shows on its line: its label, its technology
// in brackets and its description, a line each; a dynamic diagram numbers it
// by its place among the relations, as Mermaid does.
func c4Label(d *diagram.Doc, e *diagram.Edge, i int) string {
	x := func(k string) string { return strings.TrimSpace(diagram.Text{Raw: c4Extra(e, k)}.Plain()) }
	label := e.Label.Plain()
	if d.Sub == "dynamic" {
		label = strconv.Itoa(i+1) + ": " + label
	}
	lines := []string{label}
	if t := x(diagram.C4TechnKey); t != "" {
		lines = append(lines, "["+t+"]")
	}
	if t := x(diagram.C4DescrKey); t != "" {
		lines = append(lines, t)
	}
	return strings.Join(lines, "\n")
}

func c4Extra(e *diagram.Edge, key string) string {
	v, _ := e.Extras.Get(diagram.C4Namespace, key)
	return v
}

func c4GroupExtra(g *diagram.Group, key string) string {
	v, _ := g.Extras.Get(diagram.C4Namespace, key)
	return v
}

// c4Graph is the Figure graph of d, arranged.
func c4Graph(d *diagram.Doc, host Host) *graphs.Graph {
	gid := "c4"
	g := newFigureGraph(gid)
	tk := theme.Active().Tokens
	data := d.Graph
	if data == nil {
		return g
	}
	for _, gr := range parentFirst(data.Groups) {
		_ = g.AddNode(c4GroupNode(gr, gid))
	}
	pinned := map[string]bool{}
	var cards []*c4Node
	for _, n := range data.Nodes {
		w := newC4Node(gid+"."+n.ID, n, n.Style, host)
		cards = append(cards, w)
		gn := &graphs.GraphNode{NodeID: n.ID, Widget: w, ParentID: n.Group}
		if n.Pos != nil {
			gn.X, gn.Y = n.Pos.X, n.Pos.Y
			pinned[n.ID] = true
		}
		_ = g.AddNode(gn)
	}
	// Every card is as wide as the widest, so rows and columns line up.
	wide := 0
	for _, w := range cards {
		wide = max(wide, w.Measure(render.Constraints{}).W)
	}
	for _, w := range cards {
		w.minW = wide
	}
	for i, e := range data.Edges {
		_ = g.AddEdge(c4Edge(d, e, i, tk))
	}
	if len(g.Nodes()) > 0 {
		c4Arrange(g, d, pinned)
	}
	return g
}

// c4GroupNode is the graph node of a boundary: its heading is the node's
// widget and its colours, if the document set them, the chrome's.
func c4GroupNode(gr *diagram.Group, gid string) *graphs.GraphNode {
	st := gr.Style
	kind := c4GroupExtra(gr, diagram.C4TypeKey)
	if kind != "" {
		kind = "[" + kind + "]"
	}
	h := newC4Heading(gid+".group."+gr.ID, gr.Label, kind, c4GroupExtra(gr, diagram.C4DescrKey))
	tk := theme.Active().Tokens
	switch {
	case st.Color != nil:
		h.setInk(st.Color.Resolve(tk))
	case st.Fill != nil:
		h.setInk(inkOn(st.Fill.Resolve(tk), tk))
	}
	gn := &graphs.GraphNode{NodeID: gr.ID, Widget: h, ParentID: gr.Parent, ZBack: true, ChromeDash: true}
	if st.Fill != nil {
		gn.ChromeFill = *st.Fill
	}
	if st.Stroke != nil {
		gn.ChromeStroke = *st.Stroke
	}
	return gn
}

// c4Edge is the graph edge of relation e, the i-th of the diagram.
//
// The direction in a relation's name (`Rel_U`, `Rel_L`, ...) places nothing:
// Mermaid draws those as plain relations too.
func c4Edge(d *diagram.Doc, e *diagram.Edge, i int, tk theme.Tokens) *graphs.GraphEdge {
	ge := &graphs.GraphEdge{
		EdgeID:         edgeID(e, i),
		FromID:         e.From,
		ToID:           e.To,
		Style:          graphs.EdgeOrthogonal,
		SourceMarker:   graphMarker(e.FromMarker),
		TargetMarker:   graphMarker(e.ToMarker),
		Label:          c4Label(d, e, i),
		LabelPlacement: graphs.LabelOnLine,
		Width:          edgeWidthNormal,
	}
	if e.Style.Stroke != nil {
		c := e.Style.Stroke.Resolve(tk)
		ge.Color = &c
	}
	if e.Style.Color != nil {
		ge.LabelColor = *e.Style.Color
	}
	return ge
}
