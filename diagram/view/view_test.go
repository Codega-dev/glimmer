package view

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	_ "github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func TestSummary(t *testing.T) {
	d := labelledDoc("x")
	if got, want := Summary(d), "Flowchart, 4 nodes, 3 edges"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	d.Title, d.AccTitle, d.AccDescr = "Pipeline", "A pipeline", "Four stages"
	if got, want := Summary(d), "Pipeline. A pipeline. Four stages. Flowchart, 4 nodes, 3 edges"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	one := &diagram.Doc{Kind: diagram.KindFlowchart, Graph: &diagram.GraphData{Nodes: []*diagram.Node{{ID: "a"}}}}
	if got := Summary(one); got != "Flowchart, 1 node, 0 edges" {
		t.Errorf("got %q", got)
	}
	if got := Summary(&diagram.Doc{Kind: diagram.KindPie}); got != "Pie chart" {
		t.Errorf("got %q", got)
	}
	// A document with no Graph says what its own payload holds.
	seq := &diagram.Doc{Kind: diagram.KindSequence, Title: "Login", Sequence: &diagram.Sequence{
		Participants: []*diagram.Participant{{ID: "A"}, {ID: "B"}, {ID: "C"}},
		Items: []diagram.SeqItem{
			&diagram.SeqMessage{From: "A", To: "B"},
			&diagram.SeqFragment{Kind: diagram.FragLoop, Items: []diagram.SeqItem{&diagram.SeqMessage{From: "B", To: "C"}}},
		},
	}}
	if got, want := Summary(seq), "Login. Sequence diagram, 3 participants, 2 messages"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Summary(&diagram.Doc{Kind: diagram.KindSequence, Sequence: &diagram.Sequence{}}); got != "Sequence diagram, 0 participants, 0 messages" {
		t.Errorf("got %q", got)
	}
	if Summary(nil) != "" {
		t.Errorf("nil doc must summarise to nothing")
	}
}

// TestBuild: a title draws above the body in the Title role; a kind with a
// builder draws through it; a kind without one shows its summary.
func TestBuild(t *testing.T) {
	registerBuilder("test-kind", func(d *diagram.Doc, h Host) core.Widget { return inputs.NewLabel("body", "BODY") })
	t.Cleanup(func() { delete(builders, "test-kind") })

	w := Build(&diagram.Doc{Kind: "test-kind", Title: "Heading"}, nil)
	kids := w.Children()
	if len(kids) != 2 {
		t.Fatalf("%d children, want a title and a body", len(kids))
	}
	title, ok := kids[0].(*inputs.Label)
	if !ok || title.Text != "Heading" || title.Typography == 0 {
		t.Errorf("title %+v", kids[0])
	}
	sz := w.Measure(render.Constraints{MaxW: 400})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	if kids[0].Bounds().Y >= kids[1].Bounds().Y {
		t.Errorf("title at y=%d is not above the body at y=%d", kids[0].Bounds().Y, kids[1].Bounds().Y)
	}

	// No title: the body alone, no wrapper.
	if b := Build(&diagram.Doc{Kind: "test-kind"}, nil); b.ID() != "body" {
		t.Errorf("untitled build is %q, want the body itself", b.ID())
	}

	// No builder: a note carrying the summary.
	d := labelledDoc("x")
	d.Kind = "undrawn-kind"
	note, ok := Build(d, nil).(*inputs.Label)
	if !ok || !strings.Contains(note.Text, "4 nodes") {
		t.Errorf("fallback %+v", note)
	}
	if Build(nil, nil) == nil {
		t.Errorf("Build(nil) returned nil")
	}
}

// undrawnSamples is a body for every kind the Mermaid codec reads that the view
// has no drawing for; a kind that gets a drawing leaves the check, and a kind
// that gets a reader needs a sample here.
//
// It is empty: every kind the codec reads is drawn.
var undrawnSamples = map[diagram.Kind]string{}

// undrawnSummary is what the summary of a sample says it holds, for the kinds
// that are not a graph; the rest hold two nodes and one edge.
var undrawnSummary = map[diagram.Kind]string{}

// TestBuild_ReadButUndrawnKinds: a kind the codec reads and the view does not
// draw is not drawn: Draws says so, so a host shows the source, and Build gives
// the summary instead of failing.
func TestBuild_ReadButUndrawnKinds(t *testing.T) {
	c, ok := diagram.Lookup("mermaid")
	if !ok {
		t.Fatal("no mermaid codec")
	}
	for _, k := range c.Capabilities().Kinds {
		if Draws(k) {
			continue
		}
		body, ok := undrawnSamples[k]
		if !ok {
			t.Errorf("kind %s has a reader and no drawing: add a sample body to undrawnSamples", k)
			continue
		}
		d := c.Parse(body)
		if d.Kind != k || len(d.Raw) != 0 {
			t.Fatalf("%s sample reads as %s with raw %v", k, d.Kind, d.Raw)
		}
		note, ok := Build(d, nil).(*inputs.Label)
		want := "2 nodes, 1 edge"
		if w, ok := undrawnSummary[k]; ok {
			want = w
		}
		if !ok || note.Text != Summary(d) || !strings.Contains(note.Text, want) {
			t.Errorf("%s: fallback %+v, want its summary", k, note)
		}
	}
}

func TestRegisterBuilder_RejectsDuplicates(t *testing.T) {
	registerBuilder("dup-kind", nil)
	t.Cleanup(func() { delete(builders, "dup-kind") })
	defer func() {
		if recover() == nil {
			t.Errorf("a second registration did not panic")
		}
	}()
	registerBuilder("dup-kind", nil)
}

// TestSpecimens: every sheet builds, measures to a size, draws, and the shapes
// sheet holds one node per shape.
func TestSpecimens(t *testing.T) {
	for _, name := range Specimens() {
		w, ok := Specimen(name)
		if !ok {
			t.Fatalf("no specimen %q", name)
		}
		sz := w.Measure(render.Constraints{MaxW: 800})
		if sz.W <= 0 || sz.H <= 0 {
			t.Errorf("%s measures %+v", name, sz)
		}
		w.Layout(render.Rect{W: sz.W, H: sz.H})
		_ = paint(w.Draw, sz.W, sz.H)
	}
	if _, ok := Specimen("nope"); ok {
		t.Errorf("an unknown specimen reported true")
	}
	w, _ := Specimen("shapes")
	n := 0
	var walk func(core.Widget)
	walk = func(x core.Widget) {
		if _, ok := x.(*shapeNode); ok {
			n++
			return
		}
		for _, c := range x.Children() {
			walk(c)
		}
	}
	walk(w)
	if n != len(knownShapes()) {
		t.Errorf("shapes sheet has %d nodes, want %d", n, len(knownShapes()))
	}
}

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
