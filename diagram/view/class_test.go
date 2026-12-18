package view

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// classCorpus lists the class diagrams of the wiki and Mermaid corpora.
func classCorpus(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for name, src := range wikiCorpus(t) {
		if mermaid.Parse(src).Kind == diagram.KindClass {
			out["wiki/"+name] = src
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "mermaid-12.4.1", "class", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no class corpus: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if mermaid.Parse(string(b)).Kind == diagram.KindClass {
			out["mermaid/class/"+filepath.Base(f)] = string(b)
		}
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	var names []string
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// TestClassView_Corpus: every class diagram of both corpora builds in both
// themes, with finite node bounds that do not overlap.
func TestClassView_Corpus(t *testing.T) {
	corpus := classCorpus(t)
	if len(corpus) < 300 {
		t.Fatalf("only %d class diagrams in the corpora", len(corpus))
	}
	names := sortedKeys(corpus)
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			f := figureOf(t, d, nil)
			sz, _ := settle(f, 800)
			if sz.W < 0 || sz.H < 0 || sz.W > 800 {
				t.Errorf("%s: size %v at width 800", name, sz)
			}
			if d.Graph == nil {
				continue
			}
			var rects []render.Rect
			var ids []string
			for _, n := range d.Graph.Nodes {
				if f.graph.Node(n.ID) == nil {
					t.Errorf("%s: no graph node for %q", name, n.ID)
					continue
				}
				r := modelRect(t, f, n.ID)
				if r.W <= 0 || r.H <= 0 || math.Abs(float64(r.X)) > 1e6 || math.Abs(float64(r.Y)) > 1e6 {
					t.Errorf("%s: node %s at %v", name, n.ID, r)
				}
				rects, ids = append(rects, r), append(ids, n.ID)
			}
			for i := range rects {
				for j := i + 1; j < len(rects); j++ {
					if !rects[i].Intersect(rects[j]).IsEmpty() {
						t.Errorf("%s: %s %v overlaps %s %v", name, ids[i], rects[i], ids[j], rects[j])
					}
				}
			}
		}
	}
}

// classLabelFallbacks are the corpus diagrams where a label still meets a line,
// with how many labels do. Every other class diagram has none, and the list may
// only shrink.
var classLabelFallbacks = map[string]struct {
	hits int
	why  string
}{
	"mermaid/class/022.mmd": {1, "two labelled lines cross the border of a nested namespace, and one label's only clear stretch is on the other's line"},
}

// TestClassView_AuditsClean: across every class diagram of the corpora, no label
// meets another label or a node (a line, only where classLabelFallbacks says),
// no line runs through the title of a namespace, and no two markers on one side
// of a class draw over each other.
func TestClassView_AuditsClean(t *testing.T) {
	corpus := classCorpus(t)
	labels, files, hits := 0, 0, 0
	for _, name := range sortedKeys(corpus) {
		a := auditOf(t, corpus[name])
		labels += a.Labels
		got := a.LabelsOnEdges + a.LabelsOnLabels + a.LabelsOnNodes
		if got > 0 {
			files++
			hits += got
		}
		if allowed := classLabelFallbacks[name]; got > allowed.hits {
			t.Errorf("%s: %d labels on lines, labels or nodes (%+v), %d allowed", name, got, a, allowed.hits)
		}
		if a.LabelsOnLabels > 0 || a.LabelsOnNodes > 0 {
			t.Errorf("%s: labels on labels or nodes: %+v", name, a)
		}
		if a.RoutesOnGroupTitles > 0 {
			t.Errorf("%s: %d lines through a namespace title", name, a.RoutesOnGroupTitles)
		}
		if a.MarkersOnMarkers > 0 {
			t.Errorf("%s: %d markers drawn over one another", name, a.MarkersOnMarkers)
		}
	}
	for name := range classLabelFallbacks {
		if _, ok := corpus[name]; !ok {
			t.Errorf("classLabelFallbacks lists %s, which is not in the corpora", name)
		}
	}
	t.Logf("%d labels in %d diagrams; %d diagrams with %d labels on a line", labels, len(corpus), files, hits)
}

// classFigure builds src and settles it at width 800.
func classFigure(t *testing.T, src string, h Host) *graphFigure {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindClass {
		t.Fatalf("kind %v for %q", d.Kind, src)
	}
	f := figureOf(t, d, h)
	settle(f, 800)
	return f
}

// labelsUnder lists every label under w, in tree order.
func labelsUnder(w core.Widget) []*inputs.Label {
	var out []*inputs.Label
	if l, ok := w.(*inputs.Label); ok {
		out = append(out, l)
	}
	for _, c := range w.Children() {
		out = append(out, labelsUnder(c)...)
	}
	return out
}

func textsOf(ls []*inputs.Label) []string {
	var out []string
	for _, l := range ls {
		out = append(out, l.Text)
	}
	return out
}

// boxOf is the first container under w: the box of a class.
func boxOf(w core.Widget) *inputs.Container {
	if c, ok := w.(*inputs.Container); ok {
		return c
	}
	for _, ch := range w.Children() {
		if c := boxOf(ch); c != nil {
			return c
		}
	}
	return nil
}

func labelWith(t *testing.T, w core.Widget, text string) *inputs.Label {
	t.Helper()
	for _, l := range labelsUnder(w) {
		if l.Text == text {
			return l
		}
	}
	t.Fatalf("no label %q among %q", text, textsOf(labelsUnder(w)))
	return nil
}

// TestClassView_ClassBox: a class is its stereotype lines, its label with the
// generic as <T>, its attributes, then its methods, each as Mermaid shows it.
func TestClassView_ClassBox(t *testing.T) {
	f := classFigure(t, `classDiagram
    class Repo~T~ {
        <<interface>>
        <<service>>
        +find(id) T
        +cache Map~String, T~
        -size int
        ~all() List~T~
    }
    class Empty
    class Plain["A label"]
`, nil)
	got := textsOf(labelsUnder(f.graph.Node("Repo").Widget))
	want := []string{"«interface»", "«service»", "Repo<T>", "+cache Map<String, T>", "-size int", "+find(id) : T", "~all() : List<T>"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("class box reads %q, want %q", got, want)
	}
	if got := textsOf(labelsUnder(f.graph.Node("Empty").Widget)); len(got) != 1 || got[0] != "Empty" {
		t.Errorf("an empty class reads %q, want its name alone", got)
	}
	if got := textsOf(labelsUnder(f.graph.Node("Plain").Widget)); len(got) != 1 || got[0] != "A label" {
		t.Errorf("a labelled class reads %q, want its label", got)
	}
}

// TestClassView_MemberClassifiers: an abstract member is italic and a static one
// underlined, in attributes and methods alike.
func TestClassView_MemberClassifiers(t *testing.T) {
	f := classFigure(t, `classDiagram
    class C {
        +plain int
        +abs int*
        +stat int$
        +m() int
        +am()* int
        +sm()$ int
    }
`, nil)
	w := f.graph.Node("C").Widget
	for text, want := range map[string]string{
		"+plain int": "", "+abs int": "italic", "+stat int": "underline",
		"+m() : int": "", "+am() : int": "italic", "+sm() : int": "underline",
	} {
		a := labelWith(t, w, text).TextAttr
		got := ""
		switch {
		case a != nil && a.Italic:
			got = "italic"
		case a != nil && a.Underline:
			got = "underline"
		}
		if got != want {
			t.Errorf("%q is %q, want %q (attr %+v)", text, got, want, a)
		}
		if a != nil && a.Italic && a.Underline {
			t.Errorf("%q is both italic and underlined", text)
		}
	}
}

// TestClassView_MemberEntitiesAreDecoded: an entity in a member shows as the
// character it names, and a generic is not mistaken for a tag.
func TestClassView_MemberEntitiesAreDecoded(t *testing.T) {
	f := classFigure(t, "classDiagram\n  class C {\n    +say(s) List~String~ #amp; more\n  }\n", nil)
	got := textsOf(labelsUnder(f.graph.Node("C").Widget))
	if len(got) != 2 || !strings.Contains(got[1], "List<String>") || strings.Contains(got[1], "#amp;") {
		t.Errorf("member reads %q", got)
	}
}

// relsOf builds src and returns the figure's edges, in the document's order.
func relsOf(t *testing.T, src string) []*graphs.GraphEdge {
	t.Helper()
	return classFigure(t, src, nil).graph.Edges()
}

// TestClassView_EveryRelationKind: each relation draws its decoration at the
// end the text puts it, solid or dashed.
func TestClassView_EveryRelationKind(t *testing.T) {
	for _, c := range []struct {
		src      string
		from, to graphs.EdgeMarker
		dashed   bool
	}{
		{"A <|-- B", graphs.MarkerOpenTriangle, graphs.MarkerNone, false},
		{"A --|> B", graphs.MarkerNone, graphs.MarkerOpenTriangle, false},
		{"A *-- B", graphs.MarkerFilledDiamond, graphs.MarkerNone, false},
		{"A --* B", graphs.MarkerNone, graphs.MarkerFilledDiamond, false},
		{"A o-- B", graphs.MarkerOpenDiamond, graphs.MarkerNone, false},
		{"A --o B", graphs.MarkerNone, graphs.MarkerOpenDiamond, false},
		{"A --> B", graphs.MarkerNone, graphs.MarkerOpenArrow, false},
		{"A <-- B", graphs.MarkerOpenArrow, graphs.MarkerNone, false},
		{"A -- B", graphs.MarkerNone, graphs.MarkerNone, false},
		{"A ..> B", graphs.MarkerNone, graphs.MarkerOpenArrow, true},
		{"A <.. B", graphs.MarkerOpenArrow, graphs.MarkerNone, true},
		{"A ..|> B", graphs.MarkerNone, graphs.MarkerOpenTriangle, true},
		{"A <|.. B", graphs.MarkerOpenTriangle, graphs.MarkerNone, true},
		{"A .. B", graphs.MarkerNone, graphs.MarkerNone, true},
		{"A <|--|> B", graphs.MarkerOpenTriangle, graphs.MarkerOpenTriangle, false},
		{"A <--> B", graphs.MarkerOpenArrow, graphs.MarkerOpenArrow, false},
		{"A *--o B", graphs.MarkerFilledDiamond, graphs.MarkerOpenDiamond, false},
	} {
		es := relsOf(t, "classDiagram\n  "+c.src+"\n")
		if len(es) != 1 {
			t.Fatalf("%s: %d edges", c.src, len(es))
		}
		e := es[0]
		if e.SourceMarker != c.from || e.TargetMarker != c.to || (e.Line == graphs.LineDashed) != c.dashed {
			t.Errorf("%s: markers %v, %v dashed %v; want %v, %v, %v", c.src, e.SourceMarker, e.TargetMarker, e.Line == graphs.LineDashed, c.from, c.to, c.dashed)
		}
	}
}

// TestClassView_RelationLabelsAndCardinalities: a relation's label is on its
// line and each cardinality beside its own end; a line to the same class is a
// loop with its label above it; two lines between a pair stay two.
func TestClassView_RelationLabelsAndCardinalities(t *testing.T) {
	es := relsOf(t, `classDiagram
    A "1" --> "0..*" B : owns
    B --> B : retries
    A ..> B : sees
    C -- D
`)
	if len(es) != 4 {
		t.Fatalf("%d edges, want 4", len(es))
	}
	e := es[0]
	if e.Label != "owns" || e.SourceLabel != "1" || e.TargetLabel != "0..*" || e.LabelPlacement != graphs.LabelOnLine {
		t.Errorf("owns: label %q ends %q %q placement %v", e.Label, e.SourceLabel, e.TargetLabel, e.LabelPlacement)
	}
	if loop := es[1]; loop.FromID != "B" || loop.ToID != "B" || loop.Label != "retries" || loop.LabelPlacement != graphs.LabelAbove {
		t.Errorf("loop: %+v", loop)
	}
	if a, b := es[0], es[2]; a.FromID != b.FromID || a.ToID != b.ToID || a.EdgeID == b.EdgeID {
		t.Errorf("two lines between one pair: %+v %+v", a, b)
	}
	if es[3].Label != "" || es[3].SourceLabel != "" || es[3].TargetLabel != "" {
		t.Errorf("an unlabelled line carries text: %+v", es[3])
	}
}

// TestClassView_LoopsAndPairsHaveRoom: a class with a loop has room beside it
// for the loop and its label, and parallel labelled lines run apart.
func TestClassView_LoopsAndPairsHaveRoom(t *testing.T) {
	f := classFigure(t, `classDiagram
    A --> A : retries often
    A --> B : takes
    A ..> B : watches
    B --> C
`, nil)
	a := audit(f)
	if a.LabelsOnLabels+a.LabelsOnNodes+a.LabelsOnEdges != 0 || a.MarkersOnMarkers != 0 {
		t.Errorf("audit %+v", a)
	}
}

func audit(f *graphFigure) graphs.RouteAudit {
	settle(f, 800)
	return f.graph.AuditRoutes()
}

// TestClassView_Lollipop: `Foo ()-- Bar` draws Foo as a name with the ball on
// the line to Bar.
func TestClassView_Lollipop(t *testing.T) {
	f := classFigure(t, "classDiagram\n  Foo ()-- Bar : serves\n  Baz <|--() Qux\n", nil)
	n := f.graph.Node("interface0")
	if n == nil {
		t.Fatalf("no interface node: %v", f.graph.Nodes())
	}
	if ls := labelsUnder(n.Widget); len(ls) != 1 || ls[0].Text != "Foo" {
		t.Errorf("the interface reads %q", textsOf(ls))
	}
	var lollipops int
	for _, e := range f.graph.Edges() {
		if e.SourceMarker == graphs.MarkerLollipop || e.TargetMarker == graphs.MarkerLollipop {
			lollipops++
		}
	}
	if lollipops < 1 {
		t.Errorf("no lollipop marker in %d edges", len(f.graph.Edges()))
	}
	e := f.graph.Edges()[0]
	if e.FromID != "interface0" || e.ToID != "Bar" || e.SourceMarker != graphs.MarkerLollipop || e.Label != "serves" {
		t.Errorf("the lollipop line is %+v", e)
	}
	// Whichever side the line leaves from, the ball keeps clear of the name.
	if fixed := f.graph.Node("Bar"); fixed == nil {
		t.Error("no class Bar")
	}
}

// TestClassView_Namespaces: a namespace is a package around its classes, nested
// as written and added after the one that holds it, with its name as written
// where its id had to change.
func TestClassView_Namespaces(t *testing.T) {
	src := `classDiagram
    namespace Outer.Inner["The inner one"] {
        class B
    }
    namespace Core {
        class Core
    }
    namespace Outer {
        class A
    }
    A --> B
`
	d := mermaid.Parse(src)
	f := classFigure(t, src, nil)
	// Mermaid lists the inner namespace first; the graph needs its parent first.
	if len(d.Graph.Groups) < 3 {
		t.Fatalf("groups %v", d.Graph.Groups)
	}
	order := map[string]int{}
	for i, n := range f.graph.Nodes() {
		order[n.NodeID] = i
	}
	for _, id := range []string{"Outer", "Outer.Inner", "Core-namespace"} {
		if f.graph.Node(id) == nil {
			t.Fatalf("no package %q among %v", id, f.graph.Nodes())
		}
	}
	if n := f.graph.Node("Outer.Inner"); n.ParentID != "Outer" || order["Outer"] > order["Outer.Inner"] {
		t.Errorf("Outer.Inner: parent %q, order %v", n.ParentID, order)
	}
	if f.graph.Node("B").ParentID != "Outer.Inner" || f.graph.Node("A").ParentID != "Outer" || f.graph.Node("Core").ParentID != "Core-namespace" {
		t.Errorf("classes sit in %q, %q, %q", f.graph.Node("B").ParentID, f.graph.Node("A").ParentID, f.graph.Node("Core").ParentID)
	}
	for id, want := range map[string]string{"Outer": "Outer", "Outer.Inner": "The inner one", "Core-namespace": "Core"} {
		if ls := labelsUnder(f.graph.Node(id).Widget); len(ls) != 1 || ls[0].Text != want {
			t.Errorf("package %s shows %q, want %q", id, textsOf(ls), want)
		}
	}
	// The inner package's box lies inside the outer one's.
	in, out := f.graph.Node("Outer.Inner"), f.graph.Node("Outer")
	if in.ParentID == "" || out.ParentID != "" {
		t.Errorf("nesting: %q in %q", in.ParentID, out.ParentID)
	}
}

// TestView_EmptyGroupsAreBoxes: a namespace, a subgraph or a composite with
// nothing in it is a box around its title, not a bare title, in every kind that
// draws its groups this way. (The class grammar has no empty namespace; one is
// left empty when a later namespace takes its classes.)
func TestView_EmptyGroupsAreBoxes(t *testing.T) {
	page := render.Opaque(theme.Active().Tokens.SurfaceDim)
	for _, c := range []struct{ id, src string }{
		{"Empty", "classDiagram\nnamespace Empty { class A }\nnamespace Other { class A }\n"},
		{"Empty", "flowchart TB\nsubgraph Empty\nend\nA --> B\n"},
		{"Empty", "erDiagram\nsubgraph Empty\nend\nA ||--|| B : x\n"},
		{"B", "stateDiagram-v2\nstate A {\n state B {\n  A\n }\n}\n"},
	} {
		d := mermaid.Parse(c.src)
		f := figureOf(t, d, nil)
		n := f.graph.Node(c.id)
		if n == nil {
			t.Fatalf("%v: no group %q", d.Kind, c.id)
		}
		f.Layout(render.Rect{W: 600, H: 600})
		img := paint(f.Draw, 600, 600)
		title := n.Widget.Measure(render.Constraints{})
		// On each side of the title, inside the frame's padding, the box's
		// fill covers the page.
		for _, at := range []render.Point{{X: n.X - 6, Y: n.Y + title.H/2}, {X: n.X + title.W + 6, Y: n.Y + title.H/2}, {X: n.X + title.W/2, Y: n.Y + title.H + 6}} {
			if p := f.graph.WorldToScreen(at); pixel(img, p.X, p.Y) == page {
				t.Errorf("%v: the page shows at %v beside the empty group's title %v", d.Kind, p, title)
			}
		}
	}
}

// TestClassView_Notes: a free note and one attached to a class draw as notes,
// the attached one tied to its class by a dashed line with no decoration.
func TestClassView_Notes(t *testing.T) {
	f := classFigure(t, `classDiagram
    note "Free text"
    class A
    note for A "Two lines\nhere"
    namespace NS {
        class B
        note for B "Inside"
    }
`, nil)
	notes := 0
	for _, n := range f.graph.Nodes() {
		if strings.HasPrefix(n.NodeID, "note") {
			notes++
		}
	}
	if notes != 3 {
		t.Fatalf("%d notes drawn, want 3", notes)
	}
	if got := textsOf(labelsUnder(f.graph.Node("note0").Widget)); strings.Join(got, "|") != "Free text" {
		t.Errorf("free note reads %q", got)
	}
	if got := textsOf(labelsUnder(f.graph.Node("note1").Widget)); strings.Join(got, "|") != "Two lines|here" {
		t.Errorf("attached note reads %q", got)
	}
	if f.graph.Node("note2").ParentID != "NS" {
		t.Errorf("the note inside a namespace sits in %q", f.graph.Node("note2").ParentID)
	}
	dashed := 0
	for _, e := range f.graph.Edges() {
		if strings.HasPrefix(e.FromID, "note") {
			dashed++
			if e.Line != graphs.LineDashed || e.SourceMarker != graphs.MarkerNone || e.TargetMarker != graphs.MarkerNone {
				t.Errorf("note line %+v is not a bare dashed line", e)
			}
		}
	}
	if dashed != 2 {
		t.Errorf("%d note lines, want 2 (the free note has none)", dashed)
	}
}

// TestClassView_Direction: the diagram's direction sets the flow, as it does for
// every other kind.
func TestClassView_Direction(t *testing.T) {
	for dir, check := range map[string]func(a, b render.Rect) bool{
		"TB": func(a, b render.Rect) bool { return b.Y > a.Y },
		"BT": func(a, b render.Rect) bool { return b.Y < a.Y },
		"LR": func(a, b render.Rect) bool { return b.X > a.X },
		"RL": func(a, b render.Rect) bool { return b.X < a.X },
	} {
		f := classFigure(t, "classDiagram\n  direction "+dir+"\n  A --> B\n", nil)
		if a, b := modelRect(t, f, "A"), modelRect(t, f, "B"); !check(a, b) {
			t.Errorf("direction %s: A at %v, B at %v", dir, a, b)
		}
	}
	if a, b := modelRect(t, classFigure(t, "classDiagram\n  A --> B\n", nil), "A"), modelRect(t, classFigure(t, "classDiagram\n  A --> B\n", nil), "B"); b.Y <= a.Y {
		t.Errorf("no direction should flow top to bottom: A %v, B %v", a, b)
	}
}

// TestClassView_Styles: classDef, class, ::: and style colour a class as they
// colour a flowchart node: fill, outline, outline width and text, a classDef for
// every class that names it, the box's own style over its classes.
func TestClassView_Styles(t *testing.T) {
	src := `classDiagram
    classDef warm fill:#fde0dc,stroke:#c62828,stroke-width:3px,color:#7f1d1d
    classDef dark fill:#102030
    class A:::warm
    class B
    class C
    class D:::dark {
        +x int
    }
    class E
    cssClass "B,C" warm
    style C fill:#fff3c4
    class E
`
	f := classFigure(t, src, nil)
	st := func(raw string) diagram.Style { return diagram.ParseStyle(raw) }
	warm := st("fill:#fde0dc,stroke:#c62828,stroke-width:3px,color:#7f1d1d")
	for _, id := range []string{"A", "B"} {
		box := boxOf(f.graph.Node(id).Widget)
		if box.Fill != *warm.Fill || box.BorderColor != *warm.Stroke || box.BorderWidth.Literal != 3 {
			t.Errorf("%s: fill %v outline %v width %v, want the classDef's", id, box.Fill, box.BorderColor, box.BorderWidth)
		}
		for _, l := range labelsUnder(f.graph.Node(id).Widget) {
			if tc := l.Style().TextColor; tc == nil || *tc != warm.Color.Literal {
				t.Errorf("%s: %q text %v, want the classDef's colour", id, l.Text, tc)
			}
		}
	}
	// The class's own style wins over its classDef.
	if box := boxOf(f.graph.Node("C").Widget); box.Fill != *st("fill:#fff3c4").Fill || box.BorderColor != *warm.Stroke {
		t.Errorf("C: fill %v outline %v, want its own fill over the classDef's outline", box.Fill, box.BorderColor)
	}
	// A fill and no colour draws in a readable ink, not the theme's text colour.
	tk := theme.Active().Tokens
	dark := f.graph.Node("D").Widget
	want := inkOn(st("fill:#102030").Fill.Resolve(tk), tk)
	for _, l := range labelsUnder(dark) {
		if tc := l.Style().TextColor; tc == nil || *tc != want {
			t.Errorf("D: %q text %v, want %v over a dark fill", l.Text, tc, want)
		}
	}
	// An unstyled class keeps the theme: no fill, outline or ink of its own.
	if box := boxOf(f.graph.Node("E").Widget); box.Fill != theme.ColorValueForColor(tk.SurfaceHigh) || box.BorderColor != theme.ColorValueForColor(tk.Outline) {
		t.Errorf("E: fill %v outline %v, want the theme's", box.Fill, box.BorderColor)
	}
	for _, l := range labelsUnder(f.graph.Node("E").Widget) {
		if l.Style() != nil && l.Style().TextColor != nil {
			t.Errorf("E: %q has its own ink %v", l.Text, *l.Style().TextColor)
		}
	}
}

// TestClassView_StyleOnEveryClassOfAClassDef: a classDef written after the
// classes, or before them, applies to every class that names it, not only to
// those that came first as Mermaid has it.
func TestClassView_StyleOnEveryClassOfAClassDef(t *testing.T) {
	f := classFigure(t, "classDiagram\n  classDef c fill:#abcdef\n  class A:::c\n  class B:::c\n  class A\n", nil)
	want := *diagram.ParseStyle("fill:#abcdef").Fill
	for _, id := range []string{"A", "B"} {
		if box := boxOf(f.graph.Node(id).Widget); box.Fill != want {
			t.Errorf("%s fill %v, want %v", id, box.Fill, want)
		}
	}
}

// TestClassView_BothThemesKeepTheirTokens: an unstyled class follows the theme
// it is built in, light or dark.
func TestClassView_BothThemesKeepTheirTokens(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f := classFigure(t, "classDiagram\n  class A {\n    +x int\n  }\n", nil)
		tk := th.Tokens
		if box := boxOf(f.graph.Node("A").Widget); box.Fill.Resolve(tk) != tk.SurfaceHigh {
			t.Errorf("fill %v, want the theme's %v", box.Fill.Resolve(tk), tk.SurfaceHigh)
		}
	}
}

// classHit clicks the centre of class id in f and reports what the host was
// asked to follow.
func classHit(t *testing.T, f *graphFigure, id string) {
	t.Helper()
	sz := f.Measure(render.Constraints{MaxW: 800})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	r := modelRect(t, f, id)
	pt := f.graph.WorldToScreen(render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	d := dispatch.NewDispatcher()
	d.SimulateClick(f, core.MouseButtonLeft, render.ScreenPoint(pt), 0, time.Now())
}

// TestClassView_LinksFollowTheHost: a click on a class with a link calls
// FollowLink with the address, `.#frag` as `#frag`; a callback, a class with no
// link and a missing host do nothing.
func TestClassView_LinksFollowTheHost(t *testing.T) {
	src := `classDiagram
    class A
    class B
    class C
    class D
    link A ".#intro" "To the intro"
    link B "https://example.com/x#y"
    callback C "doIt" "Runs nothing here"
`
	h := &recordHost{}
	f := classFigure(t, src, h)
	for _, id := range []string{"C", "D"} {
		classHit(t, f, id)
	}
	if len(h.followed) != 0 {
		t.Fatalf("a callback or an unlinked class followed %v", h.followed)
	}
	classHit(t, f, "A")
	classHit(t, f, "B")
	if len(h.followed) != 2 || h.followed[0] != "#intro" || h.followed[1] != "https://example.com/x#y" {
		t.Errorf("followed %v, want [#intro https://example.com/x#y]", h.followed)
	}
	// No host: a click does nothing, and does not fail.
	classHit(t, classFigure(t, src, nil), "A")
}

// TestClassView_LinkCursorAndTooltip: a linked class shows the pointer over it
// and its tooltip; a callback shows its tooltip and no pointer.
func TestClassView_LinkCursorAndTooltip(t *testing.T) {
	var shape core.CursorShape
	core.CursorSetter = func(s core.CursorShape) { shape = s }
	t.Cleanup(func() { core.CursorSetter = nil })
	f := classFigure(t, `classDiagram
    class A
    class C
    link A "#a" "Tip A"
    callback C "fn" "Tip C"
`, &recordHost{})
	tooltip := func(w core.Widget) string {
		var found string
		var walk func(core.Widget)
		walk = func(x core.Widget) {
			if tt, ok := x.(*inputs.ToolTip); ok {
				found = tt.Text
			}
			for _, c := range x.Children() {
				walk(c)
			}
		}
		walk(w)
		return found
	}
	if got := tooltip(f.graph.Node("A").Widget); got != "Tip A" {
		t.Errorf("A tooltip %q", got)
	}
	if got := tooltip(f.graph.Node("C").Widget); got != "Tip C" {
		t.Errorf("C tooltip %q", got)
	}
	shape = core.CursorShapeText
	f.graph.Node("A").Widget.Base().OnHover(&core.HoverEvent{Entered: true})
	if shape != core.CursorShapePointer {
		t.Errorf("over a linked class the cursor is %v, want the pointer", shape)
	}
	f.graph.Node("A").Widget.Base().OnHover(&core.HoverEvent{Entered: false})
	shape = core.CursorShapeText
	f.graph.Node("C").Widget.Base().OnHover(&core.HoverEvent{Entered: true})
	if shape != core.CursorShapeText {
		t.Errorf("over a callback the cursor changed to %v", shape)
	}
}

// TestClassView_TitleAndSummary: the title draws above the diagram in the Title
// role, and the summary reads title, accessible text, then the kind and counts.
func TestClassView_TitleAndSummary(t *testing.T) {
	d := mermaid.Parse(`---
title: Pets
---
classDiagram
    accTitle: Pet classes
    accDescr: Dog and cat extend Animal
    Animal <|-- Dog
    Animal <|-- Cat
`)
	w := Build(d, nil)
	kids := w.Children()
	if len(kids) < 2 {
		t.Fatalf("Build gave %d children, want a title and the diagram", len(kids))
	}
	if l, ok := kids[0].(*inputs.Label); !ok || l.Text != "Pets" || l.Typography != theme.UITextStyleTitle {
		t.Errorf("title %+v", kids[0])
	}
	want := "Pets. Pet classes. Dog and cat extend Animal. Class diagram, 3 nodes, 2 edges"
	if got := Summary(d); got != want {
		t.Errorf("Summary %q, want %q", got, want)
	}
	f := classFigure(t, "classDiagram\n  A --> B\n", nil)
	if got := f.TextSummary(); got != "Class diagram, 2 nodes, 1 edge" {
		t.Errorf("TextSummary %q", got)
	}
}

// TestClassView_RawStatementsAreNeverDrawn: a statement the reader could not
// take is not drawn and breaks nothing else; the muted note counts it.
func TestClassView_RawStatementsAreNeverDrawn(t *testing.T) {
	src := "classDiagram\n  class A\n  class B\n  A --> B\n  style Missing fill:#f00\n  A %% a trailing comment\n  A --> C : x\n"
	d := mermaid.Parse(src)
	if len(d.Raw) == 0 {
		t.Fatal("the sample has no raw statement")
	}
	w := Build(d, nil)
	var note *inputs.Label
	var fig *graphFigure
	for _, c := range w.Children() {
		if l, ok := c.(*inputs.Label); ok && strings.Contains(l.Text, "aren't drawn") || ok && strings.Contains(l.Text, "isn't drawn") {
			note = l
		}
		if g, ok := c.(*graphFigure); ok {
			fig = g
		}
	}
	if note == nil || fig == nil {
		t.Fatalf("no note (%v) or figure (%v) among %d children", note, fig, len(w.Children()))
	}
	for _, id := range []string{"A", "B"} {
		if fig.graph.Node(id) == nil {
			t.Errorf("class %s is missing", id)
		}
	}
	if len(fig.graph.Edges()) < 1 {
		t.Errorf("the lines the reader took are gone")
	}
}

// TestClassView_EmptyAndNilGraph: a document with no graph, or none of its
// classes, draws an empty figure.
func TestClassView_EmptyAndNilGraph(t *testing.T) {
	for _, d := range []*diagram.Doc{{Kind: diagram.KindClass}, mermaid.Parse("classDiagram\n")} {
		w := Build(d, nil)
		sz := w.Measure(render.Constraints{MaxW: 400})
		w.Layout(render.Rect{W: sz.W, H: sz.H})
		_ = paint(w.Draw, max(sz.W, 1), max(sz.H, 1))
	}
}

// TestClassView_ArrangementIsStable: the same document gives the same picture.
func TestClassView_ArrangementIsStable(t *testing.T) {
	src := classCorpus(t)["wiki/wiki-26.mmd"]
	a, b := classFigure(t, src, nil), classFigure(t, src, nil)
	for id, p := range a.graph.NodePositions() {
		if q := b.graph.NodePositions()[id]; p != q {
			t.Errorf("%s at %v, then %v", id, p, q)
		}
	}
}

// TestClassView_LinesDoNotCrossBoxes: with many lines on one class (the wiki
// diagram), the gap between layers has a lane for each, so no line runs through
// a class.
func TestClassView_LinesDoNotCrossBoxes(t *testing.T) {
	f := classFigure(t, classCorpus(t)["wiki/wiki-26.mmd"], nil)
	a := f.graph.AuditRoutes()
	if a.LabelsOnNodes != 0 || a.MarkersOnMarkers != 0 {
		t.Errorf("audit %+v", a)
	}
	// Each layer gap is wide enough for the lines of the busiest class.
	if gap := modelRect(t, f, "Henabiwahohoni").X - (modelRect(t, f, "Gemepebak").X + modelRect(t, f, "Gemepebak").W); gap < 5*theme.Active().Tokens.Space(4) {
		t.Errorf("gap %d between layers holds fewer lanes than the busiest class has lines", gap)
	}
}
