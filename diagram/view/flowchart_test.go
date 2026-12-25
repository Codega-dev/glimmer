package view

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// wikiCorpus reads the anonymised wiki diagrams.
func wikiCorpus(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "wiki", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no wiki corpus: %v", err)
	}
	sort.Strings(files)
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(f)] = string(b)
	}
	return out
}

// wikiFact is what the flowcharts tests read of one wiki flowchart built under
// the light theme and settled at width 800: numbers and positions, never the
// figure, which is unmounted when the building test ends.
type wikiFact struct {
	doc        *diagram.Doc
	graphNodes int                     // nodes and groups of the graph
	graphEdges int                     // edges of the graph
	positions  map[string]render.Point // as built, before any layout
	size       render.Size
	drawn      bool
	summaryOK  bool
	audit      graphs.RouteAudit
}

var (
	wikiOnce   sync.Once
	wikiFacts  map[string]*wikiFact
	wikiNames  []string // sorted names of wikiFacts
	wikiBuilds int      // how many times the fixture was built; TestWikiFlowchartsAreBuiltOnce pins it at one
)

// wikiFlowcharts builds every flowchart of the wiki corpus once for the test
// binary and answers what TestFlowchartView_WikiCorpus, TestFlowchartView_Deterministic
// and graphAudits each need of it, in the order of the names. The light theme is in
// force while it builds and back afterwards.
func wikiFlowcharts(t *testing.T) (map[string]*wikiFact, []string) {
	t.Helper()
	wikiOnce.Do(func() {
		wikiBuilds++
		prev := theme.Active()
		theme.SetTheme(lightTheme())
		defer theme.SetTheme(prev)
		wikiFacts = map[string]*wikiFact{}
		for name, src := range wikiCorpus(t) {
			d := mermaid.Parse(src)
			if d.Kind != diagram.KindFlowchart {
				continue
			}
			f := figureOf(t, d, nil)
			w := &wikiFact{doc: d, graphNodes: len(f.graph.Nodes()), graphEdges: len(f.graph.Edges()), positions: f.graph.NodePositions()}
			w.size, w.drawn = settle(f, 800)
			w.summaryOK = f.TextSummary() == Summary(d)
			w.audit = f.graph.AuditRoutes()
			wikiFacts[name] = w
			wikiNames = append(wikiNames, name)
		}
		sort.Strings(wikiNames)
	})
	return wikiFacts, wikiNames
}

// figureOf builds d and returns the figure that Build made for it.
func figureOf(t *testing.T, d *diagram.Doc, h Host) *graphFigure {
	t.Helper()
	w := Build(d, h)
	unmountAtEnd(t, w)
	if w.ID() == "diagram" {
		for _, k := range w.Children() { // under a title, or beside a note about unread lines
			if _, ok := k.(*graphFigure); ok {
				w = k
			}
		}
	}
	f, ok := w.(*graphFigure)
	if !ok {
		t.Fatalf("Build gave %T, want the figure", w)
	}
	return f
}

// settle measures f at width, lays it out and draws it, returning the size and
// the picture.
func settle(f core.Widget, width int) (render.Size, bool) {
	sz := f.Measure(render.Constraints{MaxW: width})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	img := paint(f.Draw, max(sz.W, 1), max(sz.H, 1))
	bg := pixel(img, 0, 0)
	for y := 0; y < sz.H; y++ {
		for x := 0; x < sz.W; x++ {
			if pixel(img, x, y) != bg {
				return sz, true
			}
		}
	}
	return sz, false
}

// TestFlowchartView_WikiCorpus: every flowchart of the wiki corpus builds, and
// the graph holds what the model holds: a node per node and group, an edge per
// edge; it measures, lays out and draws something, in both themes (the light
// one only under -short).
func TestFlowchartView_WikiCorpus(t *testing.T) {
	facts, names := wikiFlowcharts(t)
	for _, name := range names {
		w := facts[name]
		d := w.doc
		// The light theme is the fixture's.
		if want := len(d.Graph.Nodes) + len(d.Graph.Groups); w.graphNodes != want {
			t.Errorf("%s: %d graph nodes, model has %d nodes and groups", name, w.graphNodes, want)
		}
		if w.graphEdges != len(d.Graph.Edges) {
			t.Errorf("%s: %d graph edges, model has %d", name, w.graphEdges, len(d.Graph.Edges))
		}
		if w.size.W <= 0 || w.size.H <= 0 || !w.drawn {
			t.Errorf("%s: size %v, drew something: %v", name, w.size, w.drawn)
		}
		if !w.summaryOK {
			t.Errorf("%s: summary differs from the document's", name)
		}
		if w.size.W > 800 {
			t.Errorf("%s: %d wide at a width of 800", name, w.size.W)
		}
		if testing.Short() {
			continue
		}
		useTheme(t, darkTheme())
		f := figureOf(t, d, nil)
		if got, want := len(f.graph.Nodes()), len(d.Graph.Nodes)+len(d.Graph.Groups); got != want {
			t.Errorf("%s: %d graph nodes, model has %d nodes and groups", name, got, want)
		}
		if got, want := len(f.graph.Edges()), len(d.Graph.Edges); got != want {
			t.Errorf("%s: %d graph edges, model has %d", name, got, want)
		}
		sz, drawn := settle(f, 800)
		if sz.W <= 0 || sz.H <= 0 || !drawn {
			t.Errorf("%s: size %v, drew something: %v", name, sz, drawn)
		}
		if f.TextSummary() != Summary(d) {
			t.Errorf("%s: summary %q", name, f.TextSummary())
		}
		if sz.W > 800 {
			t.Errorf("%s: %d wide at a width of 800", name, sz.W)
		}
	}
	if len(names) < 20 {
		t.Errorf("only %d flowcharts in the corpus", len(names))
	}
}

// TestFlowchartView_FullHeight: a diagram taller than the old 480 px cap
// measures to its whole height.
func TestFlowchartView_FullHeight(t *testing.T) {
	g := &diagram.GraphData{}
	for i := 0; i < 14; i++ {
		id := "n" + itoa(i)
		g.Nodes = append(g.Nodes, &diagram.Node{ID: id, Label: diagram.Text{Raw: "Step " + id}})
		if i > 0 {
			g.Edges = append(g.Edges, &diagram.Edge{Key: "e" + itoa(i), From: "n" + itoa(i-1), To: id, ToMarker: diagram.MarkerArrow})
		}
	}
	f := figureOf(t, &diagram.Doc{Kind: diagram.KindFlowchart, Graph: g}, nil)
	if sz := f.Measure(render.Constraints{MaxW: 800}); sz.H <= 480 {
		t.Errorf("a 14-step chain is %d high, want more than 480", sz.H)
	}
}

// TestFlowchartView_NestedDirections: a subgraph with its own direction lays
// its members along it, inside its chrome.
func TestFlowchartView_NestedDirections(t *testing.T) {
	d := mermaid.Parse("flowchart TB\n  subgraph S\n    direction LR\n    a --> b --> c\n  end\n  z --> a\n")
	f := figureOf(t, d, nil)
	settle(f, 800)
	pos := f.graph.NodePositions()
	if !(pos["a"].X < pos["b"].X && pos["b"].X < pos["c"].X) || pos["a"].Y != pos["b"].Y {
		t.Errorf("members of a left-to-right subgraph at %v", pos)
	}
	if pos["z"].Y >= pos["a"].Y {
		t.Errorf("top-to-bottom outside: z at %v, a at %v", pos["z"], pos["a"])
	}
	if len(f.graph.Nodes()) != 5 {
		t.Errorf("%d graph nodes, want 4 plus the group", len(f.graph.Nodes()))
	}
}

// TestFlowchartView_StylesResolved: classDef, class, style and linkStyle reach
// the nodes, the group chrome and the edges as the colours they name, and a
// part with no style keeps the theme.
func TestFlowchartView_StylesResolved(t *testing.T) {
	src := `flowchart LR
  subgraph G
    a[Alpha]:::hot
    b[Beta]
  end
  a -->|go| b
  b --> c
  classDef hot fill:#ff0000,stroke:#00ff00,color:#0000ff
  style b fill:#112233
  style G fill:#eeeeee,stroke:#333333,stroke-dasharray:4 2
  linkStyle 0 stroke:#ff00ff,stroke-width:4px,color:#00ffff
`
	d := mermaid.Parse(src)
	if len(d.Raw) != 0 {
		t.Fatalf("raw statements %v", d.Raw)
	}
	tk := theme.Active().Tokens
	f := figureOf(t, d, nil)
	node := func(id string) *shapeNode {
		for _, n := range f.graph.Nodes() {
			if n.NodeID == id {
				return n.Widget.(*shapeNode)
			}
		}
		t.Fatalf("no node %s", id)
		return nil
	}
	if lk := resolveLook(node("a").style, tk); lk.fill.R != 0xff || lk.stroke.G != 0xff || lk.text.B != 0xff {
		t.Errorf("class colours: %+v", lk)
	}
	if lk := resolveLook(node("b").style, tk); lk.fill.B != 0x33 || lk.stroke != tk.Outline {
		t.Errorf("style over theme: %+v", lk)
	}
	if lk := resolveLook(node("c").style, tk); lk.fill != tk.SurfaceHigh {
		t.Errorf("unstyled node left the theme: %+v", lk)
	}
	var grp *graphs.GraphNode
	for _, n := range f.graph.Nodes() {
		if n.NodeID == "G" {
			grp = n
		}
	}
	if grp == nil || grp.ChromeFill.IsZero() || grp.ChromeStroke.IsZero() || !grp.ChromeDash {
		t.Errorf("group chrome %+v", grp)
	}
	e0, e1 := f.graph.Edges()[0], f.graph.Edges()[1]
	if e0.Color == nil || e0.Color.R != 0xff || e0.Color.B != 0xff || e0.Width != 4 || e0.LabelColor.IsZero() {
		t.Errorf("linkStyle edge %+v", e0)
	}
	if e1.Color != nil || e1.Width != edgeWidthNormal {
		t.Errorf("unstyled edge %+v", e1)
	}
}

// TestFlowchartView_EdgeKinds: every line kind and marker reaches the graph.
func TestFlowchartView_EdgeKinds(t *testing.T) {
	d := mermaid.Parse("flowchart LR\n a --> b\n a --- c\n a -.-> d\n a ==> e\n a ~~~ f\n a --o g\n a --x h\n a <--> i\n")
	f := figureOf(t, d, nil)
	es := f.graph.Edges()
	if len(es) != 8 {
		t.Fatalf("%d edges", len(es))
	}
	check := func(i int, ok bool, what string) {
		t.Helper()
		if !ok {
			t.Errorf("edge %d: %s: %+v", i, what, es[i])
		}
	}
	check(0, es[0].TargetMarker == graphs.MarkerArrow && es[0].Line == graphs.LineSolid, "arrow")
	check(1, es[1].TargetMarker == graphs.MarkerNone, "open link")
	check(2, es[2].Line == graphs.LineDashed, "dotted")
	check(3, es[3].Width == edgeWidthThick, "thick")
	check(4, es[4].Hidden, "invisible")
	check(5, es[5].TargetMarker == graphs.MarkerCircle, "circle")
	check(6, es[6].TargetMarker == graphs.MarkerCross, "cross")
	check(7, es[7].SourceMarker == graphs.MarkerArrow && es[7].TargetMarker == graphs.MarkerArrow, "both ends")
	for i, e := range es {
		if e.LabelPlacement != graphs.LabelOnLine {
			t.Errorf("edge %d label placement %v", i, e.LabelPlacement)
		}
	}
}

// TestFlowchartView_LabelsMultiLine: an edge label keeps its line breaks.
func TestFlowchartView_LabelsMultiLine(t *testing.T) {
	d := mermaid.Parse("flowchart LR\n a -->|one<br>two| b\n")
	if got := figureOf(t, d, nil).graph.Edges()[0].Label; got != "one\ntwo" {
		t.Errorf("label %q", got)
	}
}

// TestFlowchartView_LinkClickFollows: a click on a linked node, through the
// figure and the dispatcher, reaches the host with the normalised href.
func TestFlowchartView_LinkClickFollows(t *testing.T) {
	d := mermaid.Parse("flowchart LR\n a[Alpha] --> b[Beta]\n click a \".#alpha\" _self\n")
	h := &recordHost{}
	f := figureOf(t, d, h)
	sz, _ := settle(f, 800)
	var a *shapeNode
	for _, n := range f.graph.Nodes() {
		if n.NodeID == "a" {
			a = n.Widget.(*shapeNode)
		}
	}
	b := a.Bounds()
	pt := render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
	dispatch.NewDispatcher().SimulateClick(f, core.MouseButtonLeft, pt, 0, time.Now())
	if len(h.followed) != 1 || h.followed[0] != "#alpha" {
		t.Fatalf("followed %v after a click at %v in %v", h.followed, pt, sz)
	}
}

// TestFlowchartView_PositionsHonoured: a node with a saved position is laid
// where the block says, whatever the arrangement would have chosen, and the
// rest arrange around it.
func TestFlowchartView_PositionsHonoured(t *testing.T) {
	d := mermaid.Parse("flowchart TB\n a --> b\n b --> c\n\n%% glimmer: pos a 400,300\n%% glimmer: pos c 10,20\n")
	if d.Graph.Nodes[0].Pos == nil {
		t.Fatalf("the reader found no position: %+v", d.Graph.Nodes[0])
	}
	f := figureOf(t, d, nil)
	pos := f.graph.NodePositions()
	if pos["a"].X != 400 || pos["a"].Y != 300 || pos["c"].X != 10 || pos["c"].Y != 20 {
		t.Errorf("pinned nodes moved: %v", pos)
	}
	if pos["b"] == pos["a"] || pos["b"] == pos["c"] {
		t.Errorf("b sits on a pinned node: %v", pos)
	}
}

// TestFlowchartView_Deterministic: the same document arranges the same way.
func TestFlowchartView_Deterministic(t *testing.T) {
	facts, names := wikiFlowcharts(t)
	for _, name := range names {
		b := figureOf(t, facts[name].doc, nil).graph.NodePositions()
		for id, p := range facts[name].positions {
			if b[id] != p {
				t.Errorf("%s: %s at %v then %v", name, id, p, b[id])
			}
		}
	}
}

// TestFlowchartView_SummaryExposed: the figure carries the document's
// accessible text.
func TestFlowchartView_SummaryExposed(t *testing.T) {
	d := mermaid.Parse("flowchart LR\n accTitle: Two steps\n accDescr: One leads to the next\n a --> b\n")
	f := figureOf(t, d, nil)
	for _, want := range []string{"Two steps", "One leads to the next", "Flowchart, 2 nodes, 1 edge"} {
		if !strings.Contains(f.TextSummary(), want) {
			t.Errorf("summary %q lacks %q", f.TextSummary(), want)
		}
	}
}

// TestFlowchartView_UnreadNote: lines the reader could not understand get a
// muted note under the drawing, and a clean diagram gets none.
func TestFlowchartView_UnreadNote(t *testing.T) {
	d := mermaid.Parse("flowchart LR\n a --> b\n a --> b %% inline comment\n b ??? c\n")
	if unreadLines(d) == 0 {
		t.Fatalf("the reader read every line: %+v", d.Raw)
	}
	w := Build(d, nil)
	kids := w.Children()
	if len(kids) != 2 || kids[1].ID() != "diagram.unread" {
		t.Fatalf("children %v", kids)
	}
	if got := UnreadNote(1); !strings.HasPrefix(got, "1 line ") {
		t.Errorf("note %q", got)
	}
	if got := UnreadNote(3); !strings.HasPrefix(got, "3 lines ") {
		t.Errorf("note %q", got)
	}
	if UnreadNote(0) != "" {
		t.Errorf("a clean diagram has a note")
	}
	if clean := Build(mermaid.Parse("flowchart LR\n a --> b\n"), nil); len(clean.Children()) != 1 {
		t.Errorf("a clean diagram has %d children", len(clean.Children()))
	}
}

// TestDraws: only a kind with a builder is drawn.
func TestDraws(t *testing.T) {
	if !Draws(diagram.KindFlowchart) || Draws(diagram.KindUnsupported) {
		t.Errorf("Draws: flowchart %v, unsupported %v", Draws(diagram.KindFlowchart), Draws(diagram.KindUnsupported))
	}
}

// TestFlowchartView_ClickableClass: a node with a link carries the
// `clickable` class Mermaid adds for it, so a classDef of that name colours
// exactly the linked nodes.
func TestFlowchartView_ClickableClass(t *testing.T) {
	d := mermaid.Parse("flowchart TD\n a --> b\n click a \".#x\" _self\n classDef clickable fill:#0000ff\n")
	f := figureOf(t, d, nil)
	tk := theme.Active().Tokens
	fill := func(id string) bool {
		for _, n := range f.graph.Nodes() {
			if n.NodeID == id {
				return resolveLook(n.Widget.(*shapeNode).style, tk).fill.B == 0xff
			}
		}
		return false
	}
	if !fill("a") || fill("b") {
		t.Errorf("clickable fill: a %v, b %v", fill("a"), fill("b"))
	}
}
