// Package graphshots renders the Graph widget's Figure variant for visual
// review: a read-only diagram that fits the text width, is never scaled up,
// and stops shrinking at half size. It also shows the edge markers and edge
// label placements a diagram draws, and the edges that skip the router:
// anchored straight messages, self-loops, outline-clipped and side-pinned ends,
// and nested groups arranged in different directions.
package graphshots

import (
	"fmt"
	"image/color"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot is one Graph specimen.
type Shot struct {
	Name string
	W, H int
	Make func() core.Widget
	Desc string
}

// canvas is shared by every Graph scene: the scenes registry wants one
// canvas size per widget.
const canvasW, canvasH = 560, 300

type nodeSpec struct {
	id    string
	x, y  int
	label string
}

type edgeSpec struct {
	from, to, label string
	dashed          bool
}

// figure builds a Figure-variant graph from node and edge specs.
func figure(nodes []nodeSpec, edges []edgeSpec) core.Widget {
	g := graphs.NewGraph("fig")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		panic(err)
	}
	for _, n := range nodes {
		c := inputs.NewCard("card-" + n.id)
		c.CardVariant = inputs.CardFilled
		c.SetHeadline(n.label)
		_ = g.AddNode(&graphs.GraphNode{NodeID: n.id, X: n.x, Y: n.y, Widget: c})
	}
	for _, e := range edges {
		ge := &graphs.GraphEdge{
			FromID: e.from, ToID: e.to, Label: e.label,
			Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow,
		}
		if e.dashed {
			ge.Line = graphs.LineDashed
		}
		_ = g.AddEdge(ge)
	}
	return g
}

// pairs builds rows of two small cards joined by one straight edge each, two
// pairs to a row, for showing a single marker or label treatment per edge.
// Positions are in world units; the figure renders at its natural size.
func pairs(specs []pairSpec) core.Widget {
	g := graphs.NewGraph("pairs")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		panic(err)
	}
	for i, p := range specs {
		x, y := (i%2)*280, (i/2)*70+10
		a, b := fmt.Sprintf("a%d", i), fmt.Sprintf("b%d", i)
		for j, id := range []string{a, b} {
			c := inputs.NewCard("card-" + id)
			c.CardVariant = inputs.CardFilled
			c.SetHeadline(map[bool]string{false: p.from, true: p.to}[j == 1])
			_ = g.AddNode(&graphs.GraphNode{NodeID: id, X: x + j*190, Y: y, W: 80, H: 56, Widget: c})
		}
		e := p.edge
		e.FromID, e.ToID, e.Style = a, b, graphs.EdgeOrthogonal
		_ = g.AddEdge(&e)
	}
	return g
}

// lane is a tall card with named rows, like a sequence diagram's lifeline: it
// exposes each row's Y to the graph as an edge anchor.
type lane struct {
	*inputs.Card
	rows map[string]int
}

// AnchorY reports the widget-local Y of a named row.
func (l *lane) AnchorY(id string) (int, bool) {
	y, ok := l.rows[id]
	return y, ok
}

// diamond is a decision node: a diamond inside its box, which it reports as
// its outline so edges end on the shape.
type diamond struct {
	*core.BaseWidget
	label string
	size  render.Size
}

// Measure reports the diamond's fixed size.
func (d *diamond) Measure(c render.Constraints) render.Size { return d.ClampToHints(d.size, c) }

// Layout records the diamond's box.
func (d *diamond) Layout(r render.Rect) { d.SetBounds(r) }

// Outline returns the diamond inscribed in b.
func (d *diamond) Outline(b render.Rect) [][2]float64 {
	cx, cy := float64(b.X)+float64(b.W)/2, float64(b.Y)+float64(b.H)/2
	return [][2]float64{
		{cx, float64(b.Y)}, {float64(b.Right()), cy},
		{cx, float64(b.Bottom())}, {float64(b.X), cy},
	}
}

// Draw fills the diamond, outlines it and centres its label.
func (d *diamond) Draw(s canvas.Surface) {
	b := d.Bounds()
	tk := theme.Active().Tokens
	poly := d.Outline(b)
	render.DrawAAFilledQuad(s, poly[0], poly[1], poly[2], poly[3], tk.SurfaceDim)
	render.DrawAAStrokePolygon(s, poly, 1, tk.Outline)
	w := render.MeasureUITextWidth(d.label)
	render.DrawUIText(s, d.label, b.X+(b.W-w)/2, b.Y+b.H/2+5, tk.OnSurface)
}

// directEdges builds the scene for the edges that skip the router: a sequence
// of messages between two lifelines (straight, anchored on rows, one a
// self-loop spanning its rows) and a small flow whose ends land on a
// diamond's outline or on named sides.
func directEdges() core.Widget {
	g := graphs.NewGraph("direct")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		panic(err)
	}
	mkLane := func(id, name string, x int) {
		c := inputs.NewCard("card-" + id)
		c.CardVariant = inputs.CardFilled
		c.SetHeadline(name)
		l := &lane{Card: c, rows: map[string]int{"m1": 70, "m2": 110, "s1": 150, "s2": 185, "m3": 235}}
		_ = g.AddNode(&graphs.GraphNode{NodeID: id, X: x, Y: 10, W: 70, H: 270, Widget: l})
	}
	mkLane("alice", "Alice", 10)
	mkLane("bob", "Bob", 190)
	card := func(id, name string, x, y, w, h int) {
		c := inputs.NewCard("card-" + id)
		c.CardVariant = inputs.CardFilled
		c.SetHeadline(name)
		_ = g.AddNode(&graphs.GraphNode{NodeID: id, X: x, Y: y, W: w, H: h, Widget: c})
	}
	card("in", "in", 310, 32, 56, 56)
	_ = g.AddNode(&graphs.GraphNode{NodeID: "ok", X: 410, Y: 10, W: 130, H: 100,
		Widget: &diamond{BaseWidget: core.NewBaseWidget("ok"), label: "ok?", size: render.Size{W: 130, H: 100}}})
	card("yes", "yes", 310, 200, 56, 56)
	card("no", "no", 470, 200, 56, 56)

	msg := func(from, to, fa, ta, label string, line graphs.LineStyle, m graphs.EdgeMarker) {
		_ = g.AddEdge(&graphs.GraphEdge{
			FromID: from, ToID: to, FromAnchor: fa, ToAnchor: ta, Label: label,
			Style: graphs.EdgeStraight, Line: line, TargetMarker: m, Width: 1,
		})
	}
	msg("alice", "bob", "m1", "m1", "hello", graphs.LineSolid, graphs.MarkerArrow)
	msg("bob", "alice", "m2", "m2", "ack", graphs.LineDashed, graphs.MarkerOpenArrow)
	msg("bob", "bob", "s1", "s2", "", graphs.LineSolid, graphs.MarkerArrow)
	msg("alice", "bob", "m3", "m3", "bye", graphs.LineSolid, graphs.MarkerArrow)

	// Into the diamond at a quarter of its height: the arrow stops on the
	// slanted side, not at the box.
	_ = g.AddEdge(&graphs.GraphEdge{
		FromID: "in", ToID: "ok", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow, Width: 1,
	})
	// Centre to centre: both ends meet the outline or the box.
	_ = g.AddEdge(&graphs.GraphEdge{
		FromID: "ok", ToID: "yes", Style: graphs.EdgeStraight, TargetMarker: graphs.MarkerArrow, Width: 1,
		Label: "yes", LabelPlacement: graphs.LabelOnLine,
	})
	// Pinned to the diamond's bottom tip and the card's top.
	_ = g.AddEdge(&graphs.GraphEdge{
		FromID: "ok", ToID: "no", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow, Width: 1,
		FromSide: graphs.EdgeSideBottom, ToSide: graphs.EdgeSideTop,
	})
	// Laid out, never drawn.
	_ = g.AddEdge(&graphs.GraphEdge{FromID: "yes", ToID: "no", Hidden: true})
	return g
}

// nestedGroups is an invented data-pipeline diagram, left to right, whose
// platform group holds a top-to-bottom ingest group and a right-to-left storage
// group restyled with a tint and a dashed outline. Edges end on groups, cross
// between them and leave one.
func nestedGroups() core.Widget {
	g := graphs.NewGraph("nested")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		panic(err)
	}
	add := func(id, name, parent string, w, h int, group bool) *graphs.GraphNode {
		var wd core.Widget
		if group {
			// A group's title is plain text inside its frame.
			wd = inputs.NewLabel("title-"+id, name)
		} else {
			c := inputs.NewCard("card-" + id)
			c.CardVariant = inputs.CardFilled
			c.SetHeadline(name)
			wd = c
		}
		n := &graphs.GraphNode{NodeID: id, ParentID: parent, W: w, H: h, Widget: wd, ZBack: group}
		_ = g.AddNode(n)
		return n
	}
	add("client", "Client", "", 92, 56, false)
	add("platform", "Platform", "", 110, 28, true)
	add("ingest", "Ingest", "platform", 90, 28, true)
	add("queue", "Queue", "ingest", 92, 56, false)
	add("check", "Validate", "ingest", 92, 56, false)
	store := add("storage", "Storage", "platform", 90, 28, true)
	store.ChromeFill = theme.TokenColor(theme.ColorSurfaceVariant)
	store.ChromeStroke = theme.TokenColor(theme.ColorPrimary)
	store.ChromeDash = true
	add("hot", "Hot", "storage", 92, 56, false)
	add("cold", "Cold", "storage", 92, 56, false)
	add("report", "Report", "", 92, 56, false)

	edge := func(from, to, label string) {
		_ = g.AddEdge(&graphs.GraphEdge{
			FromID: from, ToID: to, Label: label,
			Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow, Width: 1,
		})
	}
	edge("queue", "check", "")
	edge("hot", "cold", "ages")
	edge("client", "ingest", "events") // into a group
	edge("check", "hot", "")           // across the boundary between groups
	edge("storage", "report", "")      // out of a group
	g.AutoArrangeNested(graphs.NestedArrange{
		Base:      layered.Options{NodeSep: 24, LayerSep: 56},
		Direction: graphs.ArrangeLR,
		GroupDirection: map[string]graphs.ArrangeDirection{
			"platform": graphs.ArrangeLR,
			"ingest":   graphs.ArrangeTB,
			"storage":  graphs.ArrangeRL,
		},
	})
	return g
}

// pairSpec is one row of the marker and label shots.
type pairSpec struct {
	from, to string
	edge     graphs.GraphEdge
}

// All returns every Graph shot in stable order.
func All() []Shot {
	return []Shot{
		{
			Name: "graph-figure-fit", W: canvasW, H: canvasH,
			Desc: "A diagram wider than the embed, scaled down to fit the width and shown at full height.",
			Make: func() core.Widget {
				return figure([]nodeSpec{
					{"a", 0, 0, "Intake"}, {"b", 220, 0, "Review"}, {"c", 440, 0, "Approve"},
					{"d", 660, 0, "Publish"}, {"e", 220, 120, "Revise"}, {"f", 660, 120, "Archive"},
				}, []edgeSpec{
					{"a", "b", "", false}, {"b", "c", "pass", false}, {"c", "d", "", false},
					{"b", "e", "fail", true}, {"d", "f", "", false},
				})
			},
		},
		{
			Name: "graph-figure-natural", W: canvasW, H: canvasH,
			Desc: "A diagram narrower than the embed keeps its natural size and is centred: it is never scaled up.",
			Make: func() core.Widget {
				return figure([]nodeSpec{
					{"a", 0, 0, "Start"}, {"b", 150, 0, "Check"}, {"c", 150, 100, "Done"},
				}, []edgeSpec{{"a", "b", "", false}, {"b", "c", "ok", false}})
			},
		},
		{
			Name: "graph-figure-floor", W: canvasW, H: canvasH,
			Desc: "A very wide diagram stops shrinking at half size; the rest pans horizontally by drag.",
			Make: func() core.Widget {
				var ns []nodeSpec
				var es []edgeSpec
				ids := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}
				for i, id := range ids {
					ns = append(ns, nodeSpec{id, i * 190, (i % 2) * 90, "Step " + id})
					if i > 0 {
						es = append(es, edgeSpec{from: ids[i-1], to: id})
					}
				}
				return figure(ns, es)
			},
		},
		{
			Name: "graph-edge-markers", W: canvasW, H: canvasH,
			Desc: "The edge end markers added for diagrams: open arrow, cross, circle, lollipop, and the four ER cardinalities.",
			Make: func() core.Widget {
				m := func(k graphs.EdgeMarker) graphs.GraphEdge { return graphs.GraphEdge{TargetMarker: k} }
				return pairs([]pairSpec{
					{"open", "", m(graphs.MarkerOpenArrow)}, {"cross", "", m(graphs.MarkerCross)},
					{"circle", "", m(graphs.MarkerCircle)}, {"ball", "", m(graphs.MarkerLollipop)},
					{"one", "", m(graphs.MarkerOne)}, {"0..1", "", m(graphs.MarkerZeroOrOne)},
					{"1..*", "", m(graphs.MarkerOneOrMore)}, {"0..*", "", m(graphs.MarkerZeroOrMore)},
				})
			},
		},
		{
			Name: "graph-edge-labels", W: canvasW, H: canvasH,
			Desc: "Edge labels: above the line (the default), on the line over a backing, two lines, and a coloured label.",
			Make: func() core.Widget {
				e := func(label string, pl graphs.EdgeLabelPlacement, c theme.ColorValue) graphs.GraphEdge {
					return graphs.GraphEdge{
						Label: label, LabelPlacement: pl, LabelColor: c,
						TargetMarker: graphs.MarkerArrow, Width: 1,
					}
				}
				return pairs([]pairSpec{
					{"above", "", e("above", graphs.LabelAbove, theme.ColorValue{})},
					{"on", "", e("on line", graphs.LabelOnLine, theme.ColorValue{})},
					{"lines", "", e("first\nsecond", graphs.LabelAbove, theme.ColorValue{})},
					{"both", "", e("first\nsecond", graphs.LabelOnLine, theme.ColorValue{})},
					{"token", "", e("error token", graphs.LabelOnLine, theme.TokenColor(theme.ColorError))},
					{"custom", "", e("authored", graphs.LabelAbove, theme.LiteralColor(color.RGBA{R: 0x1B, G: 0x7F, B: 0x4C, A: 255}))},
				})
			},
		},
		{
			Name: "graph-direct-edges", W: canvasW, H: canvasH,
			Desc: "Edges that skip the router: straight messages anchored on rows, a self-loop between two rows, ends on a diamond's outline, a side-pinned edge, and a hidden edge that draws nothing.",
			Make: directEdges,
		},
		{
			Name: "graph-nested-groups", W: canvasW, H: canvasH,
			Desc: "Groups inside groups, each in its own direction: a left-to-right diagram holding a left-to-right platform whose ingest group runs top-down and whose dashed, restyled storage group runs right-to-left. Edges end on a group, cross between groups, and leave one.",
			Make: nestedGroups,
		},
	}
}
