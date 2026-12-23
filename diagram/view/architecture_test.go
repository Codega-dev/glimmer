package view

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// archDoc reads the statements of an architecture diagram, a line each.
func archDoc(t testing.TB, lines ...string) *diagram.Doc {
	t.Helper()
	d := mermaid.Parse("architecture-beta\n  " + strings.Join(lines, "\n  ") + "\n")
	if d.Kind != diagram.KindArchitecture || len(d.Raw) > 0 {
		t.Fatalf("read as %s with raw %v", d.Kind, d.Raw)
	}
	return d
}

// Every architecture diagram of both corpora builds and draws, in both themes, wide
// and narrow; the figure never measures wider than the room, and the graph holds a
// node per service, junction and group and an edge per edge. Under -short it runs
// the light theme at the first width only, so every diagram is still built,
// measured, drawn and summary-checked.
func TestArchitectureView_Corpora(t *testing.T) {
	src, names := archCorpus(t)
	drawn := 0
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, name := range shortEveryOther(names) {
			d := mermaid.Parse(src[name])
			if d.Graph == nil {
				continue
			}
			things := len(d.Graph.Nodes) + len(d.Graph.Groups)
			f := figureOf(t, d, nil)
			for _, maxW := range shortWidths([]int{1200, 240}) {
				sz, ink := settle(f, maxW)
				if sz.W < 0 || sz.H < 0 || sz.W > maxW {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				if f.TextSummary() != Summary(d) {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
				if n, e := len(f.graph.Nodes()), len(f.graph.Edges()); n != things || e != len(d.Graph.Edges) {
					t.Errorf("%s: %d nodes and %d edges for %d and %d", name, n, e, things, len(d.Graph.Edges))
				}
				if things > 0 {
					if drawn++; !ink {
						t.Errorf("%s at %d: nothing drawn", name, maxW)
					}
				}
			}
		}
	}
	if least := 800; (testing.Short() && drawn < least/8) || (!testing.Short() && drawn < least) {
		t.Errorf("only %d drawings", drawn)
	}
}

// Across both corpora no label meets a line, a service or another label, no line
// runs through the heading of a group, and no two lines share a stretch, as the
// graph paints them.
func TestArchitectureLabels_ClearOfLinesAndLabels(t *testing.T) {
	useTheme(t, lightTheme())
	src, names := archCorpus(t)
	labels := 0
	for _, n := range shortEveryOther(names) {
		f := figureOf(t, mermaid.Parse(src[n]), nil)
		settle(f, 800)
		a := f.graph.AuditRoutes()
		labels += a.Labels
		if a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.LabelsOnOwnEnds+a.LabelsOnBorders+a.RoutesOnGroupTitles+a.SharedSegments+a.RoutesOverlapping > 0 {
			t.Errorf("%s: %+v", n, a)
		}
	}
	t.Logf("%d labels in %d diagrams", labels, len(names))
}

// The boxes of a finished figure hold what the cells promise: no two services
// overlap, a group goes round its members with its padding and heading, and keeps
// clear of everything else, and neighbours keep the least gap.
func TestArchitectureView_GroupsHoldTheirMembers(t *testing.T) {
	useTheme(t, lightTheme())
	check := func(name string, d *diagram.Doc) {
		_, sep, _ := archSizes(d)
		s := ruleSceneOf(archGraph(d), sep)
		for a, ra := range s.box {
			for b, rb := range s.box {
				switch {
				case a == b:
				case s.holds(a, b):
					if !within(grown(rb, sep.pad), ra) {
						t.Errorf("%s: %s %v is not inside %s %v", name, b, rb, a, ra)
					}
				case a < b && !s.holds(b, a) && ra.Overlaps(rb):
					t.Errorf("%s: %s %v and %s %v overlap", name, a, ra, b, rb)
				}
			}
			for i, title := range s.titles {
				if !s.members[a] && title.H > 1 && title.Overlaps(ra) {
					t.Errorf("%s: %s %v is under heading %d %v", name, a, ra, i, title)
				}
			}
		}
	}
	src, names := archCorpus(t)
	for _, n := range shortEveryOther(names) {
		if d := mermaid.Parse(src[n]); d.Graph != nil {
			check(n, d)
		}
	}
	for _, seed := range sweepSeeds(0, 150) {
		rng := rand.New(rand.NewSource(seed))
		check(fmt.Sprintf("seed %d", seed), mermaid.Parse(archRandom(rng, 3+rng.Intn(14), rng.Intn(16))))
	}
}

func TestArchitectureView_SummaryAndEmpty(t *testing.T) {
	useTheme(t, lightTheme())
	d := archDoc(t, "title Whole", "accTitle: Access", "accDescr: Described", "group g(cloud)[G]", "service a(server)[A] in g", "junction j", "a:R -- L:j")
	if got, want := Summary(d), "Whole. Access. Described. Architecture diagram, 2 nodes, 1 edge"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	if w := Build(d, nil); len(w.Children()) != 2 {
		t.Errorf("no title over the figure: %v", w.Children())
	}
	f := figureOf(t, mermaid.Parse("architecture-beta\n"), nil)
	if sz, ink := settle(f, 400); ink || sz.W < 0 {
		t.Errorf("empty: %+v %v", sz, ink)
	}
	if g := archGraph(&diagram.Doc{Kind: diagram.KindArchitecture}); len(g.Nodes()) != 0 {
		t.Errorf("no graph: %d nodes", len(g.Nodes()))
	}
}

// A statement that was not read draws nothing and changes nothing else.
func TestArchitectureView_RawStatementsAreNotDrawn(t *testing.T) {
	useTheme(t, lightTheme())
	const lines = "architecture-beta\n  service a(server)[A]\n  service b(disk)[B]\n  a:R --> L:b\n"
	plain, odd := archGraph(mermaid.Parse(lines)), archGraph(mermaid.Parse(lines+"  nonsense here\n  a:R --> L:ghost\n"))
	if len(plain.Nodes()) != len(odd.Nodes()) || len(odd.Edges()) != 1 || !reflect.DeepEqual(plain.Edges()[0].Route, odd.Edges()[0].Route) {
		t.Errorf("raw lines change the picture: %v, %v", plain.Edges()[0].Route, odd.Edges()[0].Route)
	}
}

// archService is the widget of service id in g.
func archService(t *testing.T, g *graphs.Graph, id string) *archNode {
	t.Helper()
	w, ok := g.Node(id).Widget.(*archNode)
	if !ok {
		t.Fatalf("%s is a %T", id, g.Node(id).Widget)
	}
	return w
}

// Each built-in icon is a bundled one the theme has; a name of an icon pack is its
// name in a quiet tile, an icon text its text, and a service with neither the
// dashed outline alone.
func TestArchitectureView_Pictures(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		tk := theme.Active().Tokens
		g := archGraph(archDoc(t, "service cloud(cloud)[C]", "service database(database)[D]", "service disk(disk)[K]", "service internet(internet)[I]", "service server(server)[S]",
			"service pack(logos:aws-s3)[P]", "service txt \"v2\" [T]", "service plain[N]", "service blank(blank)"))
		seen := map[string]bool{}
		for _, id := range []string{"cloud", "database", "disk", "internet", "server"} {
			w := archService(t, g, id)
			if w.icon == "" || !theme.Active().KnownIcon(w.icon) || seen[w.icon] {
				t.Errorf("%s draws %q", id, w.icon)
			}
			seen[w.icon] = true
			if fill, _, ink := w.look(tk); fill != tk.InfoContainer || ink != tk.OnInfoContainer {
				t.Errorf("%s is drawn in %v on %v", id, ink, fill)
			}
		}
		words := func(w *archNode) (s string) {
			if w.text != nil {
				for _, p := range w.text.all {
					if p.label != nil {
						s += p.label.Text
					}
				}
			}
			return s
		}
		if w := archService(t, g, "pack"); w.icon != "" || words(w) != "aws-s3" {
			t.Errorf("a pack's icon draws %q and says %q", w.icon, words(w))
		} else if fill, _, _ := w.look(tk); fill != tk.SurfaceHigh {
			t.Errorf("a pack's icon is on %v", fill)
		}
		if w := archService(t, g, "txt"); words(w) != "v2" || !w.known {
			t.Errorf("an icon text says %q", words(w))
		}
		if w := archService(t, g, "plain"); !w.dashed || w.icon != "" || w.text != nil {
			t.Errorf("a service with neither draws %+v", w)
		}
		if w := archService(t, g, "blank"); !w.known || w.icon != "" || w.title != nil {
			t.Errorf("a blank icon draws %+v", w)
		}
		for _, id := range []string{"cloud", "pack", "txt"} {
			fill, _, ink := archService(t, g, id).look(tk)
			if r := render.ContrastRatio(ink, fill); r < render.TextContrastMin {
				t.Errorf("%s reads at %.2f:1", id, r)
			}
		}
	}
}

// A title wraps at one and a half tiles and a word longer than that is cut, so no
// title makes a service wider; a text that does not fit its tile ends in an
// ellipsis inside it.
func TestArchitectureView_LongTexts(t *testing.T) {
	useTheme(t, lightTheme())
	long := strings.Repeat("antidisestablishment", 6)
	g := archGraph(archDoc(t, "service a(server)["+long+"]", "service b(server)[The service that keeps every order]", "service c \""+strings.Repeat("words and ", 30)+"\" [C]", "service d(pack:"+long+")"))
	for _, id := range []string{"a", "b"} {
		w := archService(t, g, id)
		if sz := w.Measure(render.Constraints{}); sz.W > int(archWrap*float64(w.tile.W))+1 || sz.H < w.tile.H+30 {
			t.Errorf("%s measures %+v on a tile of %+v", id, sz, w.tile)
		}
	}
	for _, id := range []string{"c", "d"} {
		w := archService(t, g, id)
		sz := w.text.Measure(render.Constraints{})
		if sz.W > w.tile.W || sz.H > w.tile.H {
			t.Errorf("the text of %s is %+v on a tile of %+v", id, sz, w.tile)
		}
		last := ""
		for _, p := range w.text.all {
			if p.label != nil {
				last = p.label.Text
			}
		}
		if !strings.HasSuffix(last, "…") {
			t.Errorf("the text of %s ends in %q", id, last)
		}
	}
}

// Lines on opposite sides of a junction are one line through it, level or plumb, and
// a side that two lines use holds them beside each other.
func TestArchitectureView_LinesThroughAJunction(t *testing.T) {
	useTheme(t, lightTheme())
	g := archGraph(archDoc(t, "service l(disk)[L]", "service r(disk)[R]", "service u(disk)[U]", "service d(disk)[D]", "junction j", "l:R -- L:j", "j:R -- L:r", "u:B -- T:j", "j:B -- T:d"))
	route := func(i int) []render.Point { return g.Edges()[i].Route }
	for i := range 4 {
		if len(route(i)) != 2 {
			t.Fatalf("edge %d: %v", i, route(i))
		}
	}
	n := g.Node("j")
	sz := n.Widget.Measure(render.Constraints{})
	if y := n.Y + sz.H/2; route(0)[0].Y != y || route(1)[0].Y != y {
		t.Errorf("level lines %v and %v beside a junction at %d", route(0), route(1), y)
	}
	if x := n.X + sz.W/2; route(2)[0].X != x || route(3)[0].X != x {
		t.Errorf("plumb lines %v and %v beside a junction at %d", route(2), route(3), x)
	}
	g = archGraph(archDoc(t, "service a(disk)[A]", "service b(disk)[B]", "junction j", "a:R -- L:j", "b:R -- L:j"))
	p, q := g.Edges()[0].Route, g.Edges()[1].Route
	if d := p[len(p)-1].Y - q[len(q)-1].Y; abs(d) < 16 {
		t.Errorf("two lines meet a junction %d apart", d)
	}
}

// An end written `{group}` is on the border of the group, level with its service,
// and the line is straight when the two services are level.
func TestArchitectureView_GroupEnds(t *testing.T) {
	useTheme(t, lightTheme())
	d := archDoc(t, "group g(cloud)[First]", "group h(cloud)[Second]", "service a(server)[A] in g", "service x(server)[X] in g", "service b(server)[B] in h", "service y(server)[Y] in h",
		"a:B -- T:x", "b:B -- T:y", "x{group}:R --> L:y{group}")
	s := archRuleScene(d)
	e := s.edges[2]
	if e.FromID != "g" || e.ToID != "h" || len(e.Route) != 2 {
		t.Fatalf("%s to %s: %v", e.FromID, e.ToID, e.Route)
	}
	x := s.box["x"]
	if p := e.Route[0]; p.X != s.box["g"].Right() || p.Y < x.Y || p.Y > x.Y+x.W {
		t.Errorf("leaves at %v, the group %v, the service %v", p, s.box["g"], x)
	}
	if p := e.Route[1]; p.X != s.box["h"].X {
		t.Errorf("arrives at %v, the group %v", p, s.box["h"])
	}
}

// A tile grows for the lines of a busy side to end beside each other.
func TestArchitectureView_ABusySideGrowsItsTile(t *testing.T) {
	useTheme(t, lightTheme())
	var lines []string
	for i := range 7 {
		lines = append(lines, fmt.Sprintf("service s%d(database)[S%d]", i, i))
	}
	lines = append(lines, "service hub(server)[Hub]")
	for i := range 7 {
		lines = append(lines, fmt.Sprintf("s%d:R --> L:hub", i))
	}
	d := archDoc(t, lines...)
	s := archRuleScene(d)
	if f := s.faults(t, "fan"); f != (ruleFaults{}) {
		t.Errorf("%v", f)
	}
	g := archGraph(d)
	hub, leaf := archService(t, g, "hub").tile, archService(t, g, "s0").tile
	if hub.H < 6*16+16 || hub.W != leaf.W || leaf.W != leaf.H {
		t.Errorf("the hub is %+v, a service %+v", hub, leaf)
	}
}

// The options that mean something on a grid scale it; the ones of the force layout
// change nothing.
func TestArchitectureView_Options(t *testing.T) {
	useTheme(t, lightTheme())
	const body = "architecture-beta\n  group g(cloud)[G]\n  service a(server)[A] in g\n  service b(server)[B] in g\n  a:R --> L:b\n"
	type sizes struct{ tile, gap, pad int }
	of := func(option string) (out sizes) {
		d := mermaid.Parse("%%{init: {\"architecture\": {" + option + "}}}%%\n" + body)
		_, sep, _ := archSizes(d)
		s := ruleSceneOf(archGraph(d), sep)
		a, b := s.box["a"], s.box["b"]
		return sizes{a.W, b.X - a.Right(), a.X - s.box["g"].X}
	}
	base := of("")
	if got := of(`"iconSize": 160`); got.tile != 2*base.tile || got.gap != base.gap {
		t.Errorf("iconSize 160: %+v, at 80 %+v", got, base)
	}
	if got := of(`"padding": 80`); got.pad != 2*base.pad || got.tile != base.tile {
		t.Errorf("padding 80: %+v, at 40 %+v", got, base)
	}
	if got := of(`"idealEdgeLengthMultiplier": 3`); got.gap != 2*base.gap || got.tile != base.tile {
		t.Errorf("idealEdgeLengthMultiplier 3: %+v, at 1.5 %+v", got, base)
	}
	if got := of(`"randomize": true, "seed": 7, "numIter": 9, "nodeSeparation": 300, "edgeElasticity": 0.9, "fontSize": 30`); got != base {
		t.Errorf("the options of the force layout: %+v, without %+v", got, base)
	}
	for _, odd := range []string{`"iconSize": 0`, `"iconSize": -5`, `"iconSize": 1e9`, `"padding": 0`, `"padding": 1e9`, `"idealEdgeLengthMultiplier": 1e9`} {
		if got := of(odd); got.tile < 16 || got.tile > 2000 || got.gap < 8 || got.gap > 2000 || got.pad < 1 || got.pad > 2000 {
			t.Errorf("%s: %+v", odd, got)
		}
	}
}

// Arrowheads are at the ends that have them, and the title is the line's label.
func TestArchitectureView_EdgeEndsAndTitles(t *testing.T) {
	useTheme(t, lightTheme())
	g := archGraph(archDoc(t, "service a(server)[A]", "service b(server)[B]", "service c(server)[C]", "a:R <-[reads]-> L:b", "b:B --> T:c", "a:B -- L:c"))
	for i, want := range []struct {
		from, to graphs.EdgeMarker
		label    string
	}{{graphs.MarkerArrow, graphs.MarkerArrow, "reads"}, {graphs.MarkerNone, graphs.MarkerArrow, ""}, {graphs.MarkerNone, graphs.MarkerNone, ""}} {
		if e := g.Edges()[i]; e.SourceMarker != want.from || e.TargetMarker != want.to || e.Label != want.label || (e.LabelAt != nil) != (want.label != "") {
			t.Errorf("edge %d: %v %v %q %v", i, e.SourceMarker, e.TargetMarker, e.Label, e.LabelAt)
		}
	}
}

// archLarge writes an architecture diagram of services in groups of ten, five to a
// row, with edges between neighbours for the most part and between services at most
// reach apart.
func archLarge(rng *rand.Rand, services, edges, reach int) string {
	var b strings.Builder
	b.WriteString("architecture-beta\n")
	for i := range services {
		if i%10 == 0 {
			fmt.Fprintf(&b, "  group g%d(cloud)[Area %d]\n", i/10, i/10)
		}
		fmt.Fprintf(&b, "  service n%d(server)[Service %d] in g%d\n", i, i, i/10)
	}
	left := edges
	for i := 1; i < services && left > 0; i++ { // the rows, and what joins them
		if from, sides := i-1, "R --> L"; left > 0 {
			if i%5 == 0 {
				from, sides = i-5, "B --> T"
			}
			fmt.Fprintf(&b, "  n%d:%s:n%d\n", from, sides, i)
			left--
		}
	}
	pairs := []string{"R -[calls]-> L", "B -[calls]-> T", "R -[calls]-> T", "B -[calls]-> L"}
	for ; left > 0; left-- {
		x := rng.Intn(services)
		y := min(services-1, x+1+rng.Intn(reach))
		if x == y {
			x--
		}
		fmt.Fprintf(&b, "  n%d:%s:n%d\n", x, pairs[rng.Intn(len(pairs))], y)
	}
	return b.String()
}

// BenchmarkArchitectureView_Place times the placement and the routes of the sizes
// that BenchmarkC4View_Place does.
func BenchmarkArchitectureView_Place(b *testing.B) {
	for _, c := range []struct {
		name                   string
		services, edges, reach int
	}{{"10edges", 8, 10, 4}, {"30edges", 20, 30, 5}, {"200edges", 80, 200, 6}, {"200anywhere", 80, 200, 80}} {
		d := mermaid.Parse(archLarge(rand.New(rand.NewSource(1)), c.services, c.edges, c.reach))
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				archGraph(d)
			}
		})
		b.Run(c.name+"/cells", func(b *testing.B) {
			for b.Loop() {
				archPlace(d.Graph)
			}
		})
	}
}
