// Package graphshots renders the Graph widget's Figure variant for visual
// review: a read-only diagram that fits the text width, is never scaled up,
// and stops shrinking at half size.
package graphshots

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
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
	}
}
