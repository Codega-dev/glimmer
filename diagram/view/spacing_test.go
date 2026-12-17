package view

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// labelledDoc is a small flow with edge labels: a -> b, a -> c, b -> d.
func labelledDoc(label string) *diagram.Doc {
	g := &diagram.GraphData{}
	for _, id := range []string{"a", "b", "c", "d"} {
		g.Nodes = append(g.Nodes, &diagram.Node{ID: id, Label: diagram.Text{Raw: "Node " + id}})
	}
	for i, e := range [][2]string{{"a", "b"}, {"a", "c"}, {"b", "d"}} {
		g.Edges = append(g.Edges, &diagram.Edge{Key: "e" + itoa(i), From: e[0], To: e[1], Label: diagram.Text{Raw: label}, ToMarker: diagram.MarkerArrow})
	}
	return &diagram.Doc{Kind: diagram.KindFlowchart, Graph: g}
}

func TestArrangeSpacing_NoLabelsKeepsDefaults(t *testing.T) {
	d := labelledDoc("")
	o := arrangeSpacing(d, graphs.ArrangeTB)
	tk := theme.Active().Tokens
	if o.NodeSep != tk.Space(nodeSepMult) || o.LayerSep != tk.Space(layerSepMult) {
		t.Errorf("no labels: %+v, want the Mermaid-sized defaults", o)
	}
	if arrangeSpacing(nil, graphs.ArrangeTB).LayerSep != tk.Space(layerSepMult) {
		t.Errorf("a nil doc must give the defaults")
	}
}

func TestArrangeSpacing_GrowsWithTheLabel(t *testing.T) {
	short := arrangeSpacing(labelledDoc("ok"), graphs.ArrangeTB)
	tall := arrangeSpacing(labelledDoc("one<br>two<br>three<br>four"), graphs.ArrangeTB)
	wide := arrangeSpacing(labelledDoc("a label that is rather wide indeed"), graphs.ArrangeTB)
	if tall.LayerSep <= short.LayerSep {
		t.Errorf("a four-line label gave LayerSep %d, a short one %d", tall.LayerSep, short.LayerSep)
	}
	if wide.LayerSep != short.LayerSep {
		t.Errorf("top to bottom, width must not move LayerSep: %d vs %d", wide.LayerSep, short.LayerSep)
	}
	if wide.NodeSep <= short.NodeSep {
		t.Errorf("a wide label gave NodeSep %d, a short one %d", wide.NodeSep, short.NodeSep)
	}
	// Left to right the flow runs along x, so width is what the layer gap holds.
	lr := arrangeSpacing(labelledDoc("a label that is rather wide indeed"), graphs.ArrangeLR)
	if lr.LayerSep <= wide.LayerSep {
		t.Errorf("left to right: LayerSep %d, want more than the top-down %d", lr.LayerSep, wide.LayerSep)
	}
}

// layoutGaps arranges d's graph as shape nodes with opts and returns, per
// edge, the empty space between its two nodes along the flow.
func layoutGaps(t *testing.T, d *diagram.Doc, opts layered.Options, dir graphs.ArrangeDirection) map[string]int {
	t.Helper()
	g := graphs.NewGraph("g")
	size := map[string]render.Size{}
	nodes := map[string]*graphs.GraphNode{}
	for _, n := range d.Graph.Nodes {
		w := newShapeNode(n.ID, n, nodeStyle(d, n), nil, nodeOpts{})
		size[n.ID] = w.Measure(render.Constraints{MaxW: 1024})
		gn := &graphs.GraphNode{NodeID: n.ID, Widget: w}
		nodes[n.ID] = gn
		if err := g.AddNode(gn); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range d.Graph.Edges {
		if err := g.AddEdge(&graphs.GraphEdge{EdgeID: e.Key, FromID: e.From, ToID: e.To, Label: e.Label.Plain(), Style: graphs.EdgeOrthogonal}); err != nil {
			t.Fatal(err)
		}
	}
	// The nested arrange is what the view uses: it measures each box the right
	// way round for left-to-right layers, which the flat AutoArrange does not.
	g.AutoArrangeNested(graphs.NestedArrange{Base: opts, Direction: dir})
	gaps := map[string]int{}
	for _, e := range d.Graph.Edges {
		a, b := nodes[e.From], nodes[e.To]
		if dir == graphs.ArrangeLR {
			gaps[e.Key] = b.X - (a.X + size[e.From].W)
		} else {
			gaps[e.Key] = b.Y - (a.Y + size[e.From].H)
		}
	}
	return gaps
}

// TestArrangeSpacing_LabelsFitBetweenLayers is the step-8 follow-up: with the
// view's spacing, every edge between layers has room for its label and an
// arrowhead's margin at each end, where ariadne's default gap does not.
func TestArrangeSpacing_LabelsFitBetweenLayers(t *testing.T) {
	// graphs keeps a label 14 px off each end of an edge (label_place.go); the
	// view's margin must stay at least that.
	const graphsEndMargin = 14
	if theme.Active().Tokens.Space(labelEndMult) < graphsEndMargin {
		t.Fatalf("labelEndMult gives %d px, graphs keeps labels %d px off the ends", theme.Active().Tokens.Space(labelEndMult), graphsEndMargin)
	}
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	cases := []struct {
		name  string
		label string
		dir   graphs.ArrangeDirection
		need  func() int // the room a label needs along the flow, ends included
	}{
		{"tall", "one<br>two<br>three<br>four", graphs.ArrangeTB, func() int { return 4 * lineH }},
		{"wide-lr", "a label that is rather wide indeed", graphs.ArrangeLR, func() int {
			w, _ := widestEdgeLabel(labelledDoc("a label that is rather wide indeed"))
			return w
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := labelledDoc(c.label)
			need := c.need() + 2*graphsEndMargin
			derived := layoutGaps(t, d, arrangeSpacing(d, c.dir), c.dir)
			for key, gap := range derived {
				if gap < need {
					t.Errorf("edge %s: %d px between layers, want %d for its label and arrowhead margins", key, gap, need)
				}
			}
			stock := layoutGaps(t, d, layered.Options{}, c.dir)
			tight := false
			for _, gap := range stock {
				tight = tight || gap < need
			}
			if !tight {
				t.Errorf("the stock %v gaps already fit %d px; this case no longer shows the problem", stock, need)
			}
		})
	}
}
