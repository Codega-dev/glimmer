package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Graph fence embeds reuse the generic fence machinery (registration,
// content-width fill, CommitBody wiring, undo rebuild), so these tests pin
// only what the graph kind adds: both info strings parse, the body becomes
// nodes and edges, labels survive, and degenerate bodies stay safe.

func TestGraphEmbed_BothInfosParseToEmbed(t *testing.T) {
	for _, info := range []string{"graph", "mermaid"} {
		src := "```" + info + "\ngraph TD\nA --> B\n```"
		doc := MarkdownFlavor{}.Parse(src)
		blocks := doc.Children()
		if len(blocks) != 1 {
			t.Fatalf("%s: blocks: got %d, want 1", info, len(blocks))
		}
		kids := blocks[0].Children()
		if len(kids) != 1 {
			t.Fatalf("%s: embed paragraph children: got %d, want 1", info, len(kids))
		}
		eb, ok := kids[0].(*EmbedNode)
		if !ok {
			t.Fatalf("%s: should parse to an EmbedNode, got %T", info, kids[0])
		}
		fer, ok := eb.Renderer.(*fenceEmbedRenderer)
		if !ok {
			t.Fatalf("%s: renderer: got %T, want *fenceEmbedRenderer", info, eb.Renderer)
		}
		if _, ok := fer.fe.(*graphEmbedRenderer); !ok {
			t.Errorf("%s: wrapped renderer: got %T, want *graphEmbedRenderer", info, fer.fe)
		}
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("%s: round-trip: got %q, want %q", info, got, src)
		}
	}
}

func TestGraphEmbed_BuildsNodesAndEdges(t *testing.T) {
	r := newGraphEmbedRenderer("mermaid", "graph TD\nA[Start] --> B[Middle]\nB --> C[End]\n")
	if r.Kind() != "graph" {
		t.Errorf("Kind: got %q, want graph", r.Kind())
	}
	if got := len(r.graph.Nodes()); got != 3 {
		t.Fatalf("nodes: got %d, want 3", got)
	}
	if got := len(r.graph.Edges()); got != 2 {
		t.Fatalf("edges: got %d, want 2", got)
	}
	if w := r.Widget(); w == nil {
		t.Fatal("Widget must be non-nil so Editor.Children can expose the graph")
	} else if _, ok := w.(core.Widget); !ok {
		t.Fatalf("Widget: got %T, want a core.Widget", w)
	}
	sz := r.Measure()
	if sz.W <= 0 || sz.H <= 0 {
		t.Errorf("Measure: got %+v, want non-zero", sz)
	}
	img := core.NewOffscreenSurface(600, 400)
	r.Paint(img, render.Point{}) // no-op, must not panic
}

func TestGraphEmbed_LabelsParsed(t *testing.T) {
	_, order, edges := parseGraphBody("A[Start here] -->|yes| B{Go?}\nA -- later --> C[Backlog]\n")
	if len(order) != 3 {
		t.Fatalf("nodes: got %v, want 3", order)
	}
	got := map[string]string{}
	for _, e := range edges {
		got[e.FromID+e.ToID] = e.Label
	}
	if got["AB"] != "yes" {
		t.Errorf("bar edge label: got %q, want yes", got["AB"])
	}
	if got["AC"] != "later" {
		t.Errorf("dash edge label: got %q, want later", got["AC"])
	}
	labels, _, _ := parseGraphBody("A[Start here]\nB((Double paren))\n")
	if labels["A"] != "Start here" {
		t.Errorf("box label: got %q, want Start here", labels["A"])
	}
	if labels["B"] != "Double paren" {
		t.Errorf("paren label: got %q, want Double paren", labels["B"])
	}
}

func TestGraphEmbed_ChainsAndComments(t *testing.T) {
	_, order, edges := parseGraphBody("graph TD\n%% a comment\nA --> B --> C\n")
	if len(order) != 3 || len(edges) != 2 {
		t.Fatalf("chain: nodes=%v edges=%d, want 3 nodes and 2 edges", order, len(edges))
	}
	if edges[0].FromID != "A" || edges[0].ToID != "B" || edges[1].FromID != "B" || edges[1].ToID != "C" {
		t.Errorf("chain edges wrong: %+v", edges)
	}
}

func TestGraphEmbed_DegenerateBodiesStaySafe(t *testing.T) {
	for _, body := range []string{"", "graph TD\n", "just some prose\nno arrows here\n", "A --> \n--> B\n"} {
		r := newGraphEmbedRenderer("graph", body)
		if r.graph == nil || r.Widget() == nil {
			t.Fatalf("body %q: graph must be non-nil", body)
		}
		sz := r.Measure()
		if sz.W <= 0 || sz.H <= 0 {
			t.Errorf("body %q: Measure %+v, want non-zero fallback", body, sz)
		}
		img := core.NewOffscreenSurface(50, 20)
		r.Paint(img, render.Point{})
	}
}

func TestGraphEmbed_BodyAttrSwapRebuilds(t *testing.T) {
	e, embed := editorWithFenceEmbed(t, false, "graph", "A --> B", buildGraphFenceEmbed)
	defer e.Close()
	_ = e.Children()

	fer := embed.Renderer.(*fenceEmbedRenderer)
	before := fer.fe.(*graphEmbedRenderer)
	if got := len(before.graph.Nodes()); got != 2 {
		t.Fatalf("initial nodes: got %d, want 2", got)
	}
	if err := e.SetEmbedAttr(embed.NodeID(), fenceBodyAttr, "A --> B\nB --> C\nC --> D"); err != nil {
		t.Fatalf("SetEmbedAttr: %v", err)
	}
	after := fer.fe.(*graphEmbedRenderer)
	if after == before {
		t.Fatal("a body attr swap must rebuild the graph renderer")
	}
	if got := len(after.graph.Nodes()); got != 4 {
		t.Errorf("rebuilt nodes: got %d, want 4", got)
	}
	if got := after.Body(); got != "A --> B\nB --> C\nC --> D" {
		t.Errorf("rebuilt Body: got %q", got)
	}
	if got := (MarkdownFlavor{}).Serialize(e.Doc); !strings.Contains(got, "```graph") {
		t.Errorf("serialize after swap: got %q, want the graph fence", got)
	}
}

func TestGraphEmbed_ExposedInChildren(t *testing.T) {
	e, embed := editorWithFenceEmbed(t, false, "mermaid", "X --> Y", buildGraphFenceEmbed)
	defer e.Close()
	fer := embed.Renderer.(*fenceEmbedRenderer)
	want := fer.fe.(*graphEmbedRenderer).Widget()

	found := false
	for _, w := range e.Children() {
		if w == core.Widget(want) {
			found = true
		}
	}
	if !found {
		t.Fatal("Children() in present mode should expose the graph widget")
	}
	if b := want.Bounds(); b.W <= 0 || b.H <= 0 {
		t.Fatalf("graph widget bounds after Children(): %+v, want non-zero", b)
	}
	if got := want.Bounds().W; got <= 80 {
		t.Errorf("graph widget width %d — should fill the editor content width", got)
	}
}
