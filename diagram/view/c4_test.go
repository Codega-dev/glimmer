package view

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// c4Corpus lists every C4 diagram of both corpora.
func c4Corpus(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/c4", "c4-quirks"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", dir, "*.mmd"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no C4 corpus in %s: %v", dir, err)
		}
		files, _ = sweepCorpus(files)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if mermaid.Parse(string(b)).Kind == diagram.KindC4 {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	return out
}

// c4Counts is what a drawn diagram still shows, as graphs.RouteAudit counts it:
// labels that meet a line, a node or a boundary's border, pairs of relations
// that run alongside each other within a few pixels, and labels that touch an
// arrowhead of their own line or cover its whole first or last stretch.
type c4Counts struct{ labels, overlaps, ends int }

// c4MeasureCorpus audits every diagram at both widths in both themes and returns
// the most of each count that any of the four shows, by name.
func c4MeasureCorpus(t *testing.T) map[string]c4Counts {
	corpus := c4Corpus(t)
	if len(corpus) < corpusLeastOf(270, true) {
		t.Fatalf("only %d C4 diagrams", len(corpus))
	}
	out := map[string]c4Counts{}
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, width := range shortWidths([]int{900, 360}) {
			for _, name := range names {
				src := corpus[name]
				d := mermaid.Parse(src)
				f := figureOf(t, d, nil)
				sz, _ := settle(f, width)
				if f.TextSummary() != Summary(d) {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
				if sz.W < 0 || sz.H < 0 || sz.W > width {
					t.Errorf("%s: size %v at width %d", name, sz, width)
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
						t.Errorf("%s: %s at %v", name, n.ID, r)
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
				a := f.graph.AuditRoutes()
				if a.LabelsOnLabels > 0 {
					t.Errorf("%s: %d labels on another label", name, a.LabelsOnLabels)
				}
				if a.RoutesOnGroupTitles > 0 {
					t.Errorf("%s: %d routes through a group title", name, a.RoutesOnGroupTitles)
				}
				c := out[name]
				c.labels = max(c.labels, a.LabelsOnEdges+a.LabelsOnNodes+a.LabelsOnBorders)
				c.overlaps = max(c.overlaps, a.RoutesOverlapping)
				c.ends = max(c.ends, a.LabelsOnOwnEnds)
				out[name] = c
			}
		}
	}
	return out
}

// TestC4View_Corpus: every C4 diagram of both corpora builds and draws in both
// themes, wide and narrow, with finite element bounds that do not overlap, no
// line through a boundary's title and no label on another label; what still
// shows is bounded by c4Fallbacks, which may not grow.
func TestC4View_Corpus(t *testing.T) {
	got := c4MeasureCorpus(t)
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	var total c4Counts
	for _, n := range names {
		c := got[n]
		total.labels += c.labels
		total.overlaps += c.overlaps
		total.ends += c.ends
		if os.Getenv("C4_MEASURE") != "" && (c != c4Counts{}) {
			t.Logf("%q: {%d, %d, %d},", n, c.labels, c.overlaps, c.ends)
		}
		allowed := c4Fallbacks[n]
		if c.labels > allowed.labels || c.overlaps > allowed.overlaps || c.ends > allowed.ends {
			t.Errorf("%s: %+v, allowed %+v", n, c, allowed)
		}
	}
	t.Logf("labels on lines or nodes %d, overlapping pairs %d, labels on their own ends %d", total.labels, total.overlaps, total.ends)
}

// c4Fallbacks lists the diagrams that still show something, with the most that
// shows; see c4Counts. There are none, and it may not grow.
var c4Fallbacks = map[string]c4Counts{}

const c4Basic = `C4Container
    title Shop
    Person(u, "Customer", "Buys things")
    System_Ext(m, "Mail", "Sends mail")
    Boundary(b, "Shop", "system") {
        Container(web, "Web", "Go", "Shows the shop")
        ContainerDb(db, "Store", "SQL")
        ContainerQueue(q, "Orders", "AMQP")
    }
    Rel(u, web, "Uses", "HTTPS", "over the web")
    Rel_U(db, web, "Reads")
    BiRel(web, m, "Mails")
    Rel_Back(q, web, "Feeds")
`

func c4Doc(t *testing.T, src string) (*diagram.Doc, *graphFigure) {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindC4 || len(d.Raw) != 0 {
		t.Fatalf("kind %v raw %v", d.Kind, d.Raw)
	}
	f := figureOf(t, d, nil)
	settle(f, 900)
	return d, f
}

func TestC4View_ElementsAreCardsInTheirShapes(t *testing.T) {
	_, f := c4Doc(t, c4Basic)
	want := map[string]diagram.Shape{"u": diagram.ShapeC4Person, "m": diagram.ShapeRound, "web": diagram.ShapeRound, "db": diagram.ShapeCylinder, "q": diagram.ShapeQueue}
	for id, sh := range want {
		n, ok := f.graph.Node(id).Widget.(*c4Node)
		if !ok || n.shape != sh {
			t.Errorf("%s: %T shape %v, want %v", id, f.graph.Node(id).Widget, n, sh)
		}
	}
	web := f.graph.Node("web").Widget.(*c4Node)
	if web.kind.lines[0][0].Text != "[Container: Go]" || web.name.lines[0][0].Text != "Web" || web.descr.lines[0][0].Text != "Shows the shop" {
		t.Errorf("card text: %v %v %v", web.name.lines, web.kind.lines, web.descr.lines)
	}
	if p := f.graph.Node("u").Widget.(*c4Node); p.kind.lines[0][0].Text != "[Person]" {
		t.Errorf("person type line %v", p.kind.lines)
	}
	if m := f.graph.Node("m").Widget.(*c4Node); m.kind.lines[0][0].Text != "[Software System]" || m.look.fill != theme.Active().Tokens.SurfaceHigh {
		t.Errorf("external system: %v %v", m.kind.lines, m.look.fill)
	}
	if in := f.graph.Node("web").Widget.(*c4Node); in.look.fill != theme.Active().Tokens.InfoContainer {
		t.Errorf("internal fill %v", in.look.fill)
	}
}

func TestC4View_BoundariesAreDashedGroups(t *testing.T) {
	_, f := c4Doc(t, c4Basic)
	b := f.graph.Node("b")
	h, ok := b.Widget.(*c4Heading)
	if !ok || !b.ChromeDash || b.ParentID != "" || f.graph.Node("web").ParentID != "b" {
		t.Fatalf("boundary %T dash %v", b.Widget, b.ChromeDash)
	}
	if len(h.labels) != 2 || h.labels[1].lines[0][0].Text != "[system]" {
		t.Errorf("heading %v", h.labels)
	}
	d, g := c4Doc(t, "C4Deployment\nDeployment_Node(n, \"Node\", \"Linux\", \"the box\") {\n  Container(c, \"C\")\n}\n")
	_ = d
	if h := g.graph.Node("n").Widget.(*c4Heading); len(h.labels) != 3 || h.labels[1].lines[0][0].Text != "[Linux]" {
		t.Errorf("deployment node heading %v", h.labels)
	}
	// Nested boundaries are nested groups.
	_, n := c4Doc(t, "C4Context\nBoundary(a, \"A\") {\n Boundary(b, \"B\") {\n  System(s, \"S\")\n }\n}\n")
	if n.graph.Node("b").ParentID != "a" || n.graph.Node("s").ParentID != "b" {
		t.Error("nesting lost")
	}
}

func TestC4View_RelationsShowLabelTechnologyAndEnds(t *testing.T) {
	d, f := c4Doc(t, c4Basic)
	label := map[string]string{}
	for _, e := range f.graph.Edges() {
		label[e.EdgeID] = e.Label
		_ = d
	}
	if label["e0"] != "Uses\n[HTTPS]\nover the web" {
		t.Errorf("label %q", label["e0"])
	}
	ends := map[string][2]graphs.EdgeMarker{}
	for _, e := range f.graph.Edges() {
		ends[e.EdgeID] = [2]graphs.EdgeMarker{e.SourceMarker, e.TargetMarker}
	}
	if ends["e0"] != [2]graphs.EdgeMarker{graphs.MarkerNone, graphs.MarkerArrow} ||
		ends["e2"] != [2]graphs.EdgeMarker{graphs.MarkerArrow, graphs.MarkerArrow} ||
		ends["e3"] != [2]graphs.EdgeMarker{graphs.MarkerArrow, graphs.MarkerNone} {
		t.Errorf("ends %v", ends)
	}
}

func TestC4View_DynamicNumbersRelations(t *testing.T) {
	_, f := c4Doc(t, "C4Dynamic\nPerson(a, \"A\")\nPerson(b, \"B\")\nRelIndex(1, a, b, \"first\")\nRel(b, a, \"second\")\n")
	var got []string
	for _, e := range f.graph.Edges() {
		got = append(got, e.Label)
	}
	if strings.Join(got, "|") != "1: first|2: second" {
		t.Errorf("labels %q", got)
	}
}

func TestC4View_ExplicitStylesDrawnAsWritten(t *testing.T) {
	_, f := c4Doc(t, `C4Context
Person(a, "A")
Person(b, "B")
Rel(a, b, "x")
UpdateElementStyle(a, $bgColor="#102030", $borderColor="#ff0000", $fontColor="#00ff00")
UpdateRelStyle(a, b, $textColor="#0000ff", $lineColor="#ff00ff", $offsetX="40", $offsetY="-40")
`)
	a := f.graph.Node("a").Widget.(*c4Node)
	if a.look.fill != (color.RGBA{0x10, 0x20, 0x30, 255}) || a.look.stroke != (color.RGBA{255, 0, 0, 255}) || a.look.text != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("look %+v", a.look)
	}
	e := f.graph.Edges()[0]
	if e.Color == nil || *e.Color != (color.RGBA{255, 0, 255, 255}) || e.LabelColor.Resolve(theme.Active().Tokens) != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("edge colours %v %v", e.Color, e.LabelColor)
	}
	// An element with a fill and no font colour reads on it, in both themes.
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		_, g := c4Doc(t, "C4Context\nPerson(a, \"A\")\nUpdateElementStyle(a, $bgColor=\"#102030\")\n")
		n := g.graph.Node("a").Widget.(*c4Node)
		if render.ContrastRatio(n.look.fill, n.look.text) < render.TextContrastMin {
			t.Errorf("text %v on %v", n.look.text, n.look.fill)
		}
	}
}

func TestC4View_ShapeKeywordsAsMermaidReadsThem(t *testing.T) {
	_, f := c4Doc(t, `C4Container
Container(a, "A", $tags="cylinder")
Container(b, "B", $sprite="queue")
Container(c, "C")
Container(d, "D")
UpdateElementStyle(d, $shape="person")
`)
	for id, want := range map[string]diagram.Shape{"a": diagram.ShapeCylinder, "b": diagram.ShapeQueue, "c": diagram.ShapeRound, "d": diagram.ShapeC4Person} {
		if got := f.graph.Node(id).Widget.(*c4Node).shape; got != want {
			t.Errorf("%s: %v, want %v", id, got, want)
		}
	}
}

func TestC4View_RowWrapAsMermaidDoes(t *testing.T) {
	var b strings.Builder
	b.WriteString("C4Context\n")
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		b.WriteString("System(" + id + ", \"" + id + "\")\n")
	}
	_, f := c4Doc(t, b.String())
	row := func(id string) int { return modelRect(t, f, id).Y }
	if row("a") != row("d") || row("e") <= row("a") || row("e") != row("f") {
		t.Errorf("four to a row: a %d d %d e %d f %d", row("a"), row("d"), row("e"), row("f"))
	}
	_, g := c4Doc(t, "C4Context\nUpdateLayoutConfig($c4ShapeInRow=\"2\")\n"+b.String()[len("C4Context\n"):])
	if r := func(id string) int { return modelRect(t, g, id).Y }; r("a") != r("b") || r("c") <= r("a") {
		t.Errorf("two to a row: a %d b %d c %d", r("a"), r("b"), r("c"))
	}
}

func TestC4View_LinksFollowThroughTheHost(t *testing.T) {
	h := &recordHost{}
	d := mermaid.Parse("C4Context\nSystem(s, \"S\", $link=\"#section\")\n")
	f := figureOf(t, d, h)
	settle(f, 900)
	n := f.graph.Node("s").Widget.(*c4Node)
	b := n.Bounds()
	n.OnClick(&core.MouseEvent{Pos: render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}})
	if len(h.followed) != 1 || h.followed[0] != "#section" {
		t.Errorf("followed %v", h.followed)
	}
}

func TestC4View_RawAreNotDrawnAndSummary(t *testing.T) {
	d := mermaid.Parse("C4Context\nPerson(a, \"A\")\nLay_U(a, b)\n")
	if len(d.Raw) != 1 {
		t.Fatal("expected a raw statement")
	}
	f := figureOf(t, d, nil)
	if len(f.graph.Nodes()) != 1 || len(f.graph.Edges()) != 0 {
		t.Error("raw statement drew something")
	}
	if got := Summary(mermaid.Parse(c4Basic)); got != "Shop. C4 diagram, 5 nodes, 4 edges" {
		t.Errorf("summary %q", got)
	}
	if !Draws(diagram.KindC4) {
		t.Error("C4 is not drawn")
	}
}

func TestC4View_FitsAndIsDeterministic(t *testing.T) {
	d := mermaid.Parse(c4Basic)
	var first render.Size
	for i := 0; i < 2; i++ {
		f := figureOf(t, d, nil)
		sz, drawn := settle(f, 360)
		if sz.W > 360 || !drawn {
			t.Errorf("size %v drawn %v at 360", sz, drawn)
		}
		if i == 0 {
			first = sz
		} else if sz != first {
			t.Errorf("not deterministic: %v then %v", first, sz)
		}
	}
	// The boxes, routes and label places are the same every time too.
	for seed := range int64(8) {
		src := c4Random(rand.New(rand.NewSource(seed)), 9, 12)
		dump := func() string {
			g := c4Graph(mermaid.Parse(src), nil)
			out := fmt.Sprint(g.NodePositions())
			for _, e := range g.Edges() {
				out += fmt.Sprintln(e.EdgeID, e.Route, e.LabelAt)
			}
			return out
		}
		if a, b := dump(), dump(); a != b {
			t.Errorf("seed %d: two builds differ", seed)
		}
	}
	// A pinned element keeps its place, and the relations are still routed.
	d.Graph.Nodes[0].Pos = &diagram.Point{X: 500, Y: 700}
	f := figureOf(t, d, nil)
	settle(f, 900)
	if r := modelRect(t, f, "u"); r.X != 500 || r.Y != 700 {
		t.Errorf("pinned at %v", r)
	}
	if s := ruleSceneOf(f.graph, c4Seps()).faults(t, "pinned"); s.unrouted != 0 || s.close != 0 || s.through != 0 {
		t.Errorf("with a pinned element: %v", s)
	}
}

// TestC4View_BasicHasNoFaultsAtTheEnds: the sample diagram has no label on its own
// arrowhead or whole end stretch, and no two relations on one line.
func TestC4View_BasicHasNoFaultsAtTheEnds(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for _, width := range []int{900, 360} {
			_, f := c4Doc(t, c4Basic)
			settle(f, width)
			if a := f.graph.AuditRoutes(); a.LabelsOnOwnEnds != 0 || a.RoutesOverlapping != 0 || a.SharedSegments != 0 {
				t.Errorf("width %d: %+v", width, a)
			}
		}
	}
}
