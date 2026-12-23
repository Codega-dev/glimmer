package view

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
)

// jogLeast is the least a line may step aside by, a track and a half: less reads as a
// mistake.
const jogLeast = 24

// layeredFaults is ruleFaults and what else a layered diagram must not show.
type layeredFaults struct {
	ruleFaults
	// jogs is lines that step aside by less than jogLeast and go on.
	jogs int
	// heads is pairs of markers whose boxes meet.
	heads int
	// ends is line ends that are off their box.
	ends int
}

func (f layeredFaults) String() string {
	return fmt.Sprintf("%v jogs %d heads %d ends %d", f.ruleFaults, f.jogs, f.heads, f.ends)
}

func (f *layeredFaults) add(o layeredFaults) {
	f.ruleFaults.add(o.ruleFaults)
	f.jogs, f.heads, f.ends = f.jogs+o.jogs, f.heads+o.heads, f.ends+o.ends
}

// layeredFaultsOf checks every rule of s.
func layeredFaultsOf(t *testing.T, s *ruleScene, name string) layeredFaults {
	f := layeredFaults{ruleFaults: s.faults(t, name)}
	note := func(format string, a ...any) {
		if os.Getenv("ROUTE_MEASURE") != "" {
			t.Logf(name+": "+format, a...)
		}
	}
	type head struct {
		e *graphs.GraphEdge
		r render.Rect
	}
	var heads []head
	for _, e := range s.edges {
		n := len(e.Route)
		if n < 2 {
			continue
		}
		for k := 1; k+2 < n; k++ {
			a, b := e.Route[k], e.Route[k+1]
			p, q := e.Route[k-1], e.Route[k+2]
			same := (a.X-p.X)*(q.X-b.X)+(a.Y-p.Y)*(q.Y-b.Y) > 0
			if d := abs(a.X-b.X) + abs(a.Y-b.Y); same && d < jogLeast {
				f.jogs++
				note("%s->%s steps aside by %d at %v", e.FromID, e.ToID, d, a)
			}
		}
		for end, id := range [2]string{e.FromID, e.ToID} {
			if p, b := e.Route[end*(n-1)], grown(s.box[id], 1); p.X < b.X || p.X > b.Right() || p.Y < b.Y || p.Y > b.Bottom() {
				f.ends++
				note("%s->%s ends off %s, at %v of %v", e.FromID, e.ToID, id, p, b)
			}
		}
		for _, r := range headsOf(e) {
			for _, h := range heads {
				if !h.r.Intersect(r).IsEmpty() {
					f.heads++
					note("%s->%s and %s->%s have markers that meet at %v", e.FromID, e.ToID, h.e.FromID, h.e.ToID, r)
				}
			}
			heads = append(heads, head{e, r})
		}
	}
	return f
}

// layeredGraph is the figure graph of a layered diagram.
func layeredGraph(d *diagram.Doc) *graphs.Graph {
	switch d.Kind {
	case diagram.KindState:
		return stateGraph(d, nil)
	case diagram.KindClass:
		return classDiagram(d, nil).Graph()
	case diagram.KindER:
		return erGraph(markdownLabels(d), nil)
	}
	return flowchartGraph(d, nil)
}

// layeredCorpus is every flowchart, state, class and entity relationship diagram
// of the corpora, by name.
func layeredCorpus(t *testing.T) map[string]string {
	out := map[string]string{}
	for n, src := range graphCorpus(t) {
		out[n] = src
	}
	for n, src := range classCorpus(t) {
		out[n] = src
	}
	for n, src := range erCorpus(t) {
		out["mermaid/er/"+n] = src
	}
	return out
}

// layeredScene is ruleSceneOf for a layered diagram: it passes over what is never
// drawn (hidden edges, the empty rooms beside a state with notes and the frameless
// groups), and a group with no members is a box.
func layeredScene(g *graphs.Graph) *ruleScene {
	sep := layeredSeps(g.Edges())
	s := &ruleScene{box: map[string]render.Rect{}, inside: map[string]string{}, members: map[string]bool{}, ports: map[string][4][]routeSpan{}, bars: true}
	// The boxes are where the graph draws them, at zoom 1.
	layAt(g, 0)
	drawn, off := map[string]render.Rect{}, g.WorldToScreen(render.Point{})
	for _, w := range g.Children() {
		b := w.Bounds()
		drawn[w.ID()] = render.Rect{X: b.X - off.X, Y: b.Y - off.Y, W: b.W, H: b.H}
	}
	for _, e := range g.Edges() {
		if !e.Hidden {
			s.edges = append(s.edges, e)
		}
	}
	for _, n := range g.Nodes() {
		s.inside[n.NodeID] = n.ParentID
		if n.ParentID != "" && !n.Phantom {
			s.members[n.ParentID] = true
		}
	}
	for _, n := range g.Nodes() {
		if n.Phantom || n.Frameless {
			continue
		}
		sz := render.Size{W: n.W, H: n.H}
		if sz.W == 0 {
			sz = n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
		}
		r := render.Rect{X: n.X, Y: n.Y, W: sz.W, H: sz.H}
		if n.Container || s.members[n.NodeID] {
			title := r
			r = drawn["__graph_node_"+n.NodeID]
			if s.members[n.NodeID] {
				s.titles = append(s.titles, title)
				b := borders(r)
				s.borders = append(s.borders, b[:]...)
				s.box[n.NodeID] = r
				it := &routeBox{rect: r}
				it.setBorderPorts(sep)
				s.ports[n.NodeID] = it.spans
				continue
			}
			s.cards = append(s.cards, r)
			s.box[n.NodeID] = r
			s.ports[n.NodeID] = outlinePorts(nil, r.W, r.H, sep)
			continue
		}
		s.cards = append(s.cards, r)
		s.box[n.NodeID] = r
		s.ports[n.NodeID] = portsOfWidget(n.Widget, sep)(r.W, r.H)
	}
	return s
}

// layeredLarge writes a flowchart of nodes in a chain of stages, ten to a subgraph,
// with edges that join nodes at most reach apart, one in five any two, and labels
// on a third of them.
func layeredLarge(rng *rand.Rand, nodes, edges, reach int) string {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for i := range nodes {
		if i%10 == 0 {
			if i > 0 {
				b.WriteString("end\n")
			}
			fmt.Fprintf(&b, "subgraph g%d[Area %d]\n", i/10, i/10)
		}
		fmt.Fprintf(&b, "n%d[Service %d]\n", i, i)
	}
	b.WriteString("end\n")
	for i := range edges {
		x := rng.Intn(nodes)
		y := min(max(x+rng.Intn(2*reach+1)-reach, 0), nodes-1)
		if x == y || rng.Intn(5) == 0 {
			y = (x + 1 + rng.Intn(nodes-1)) % nodes
		}
		if i%3 == 0 {
			fmt.Fprintf(&b, "n%d -->|calls| n%d\n", x, y)
		} else {
			fmt.Fprintf(&b, "n%d --> n%d\n", x, y)
		}
	}
	return b.String()
}

// BenchmarkLayeredView_Build times building a flowchart's figure and settling it at
// a page's width, with the usual number of edges and with many.
func BenchmarkLayeredView_Build(b *testing.B) {
	for _, c := range []struct {
		name                string
		nodes, edges, reach int
	}{{"10edges", 8, 10, 4}, {"30edges", 20, 30, 5}, {"200edges", 80, 200, 6}, {"200anywhere", 80, 200, 80}} {
		d := mermaid.Parse(layeredLarge(rand.New(rand.NewSource(1)), c.nodes, c.edges, c.reach))
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				f := Build(d, nil)
				sz := f.Measure(render.Constraints{MaxW: 800})
				f.Layout(render.Rect{W: sz.W, H: sz.H})
			}
		})
	}
}

// layeredRandom writes a random layered diagram: boxes of every shape in groups up to
// three deep, some with a direction of their own, and edges between any two of them, a
// group and a box and itself included, labelled and plain. kind is 0 for a flowchart, 1
// for a state, 2 for a class and 3 for an entity relationship diagram.
func layeredRandom(rng *rand.Rand, kind, nodes, edges int) string {
	dir := []string{"TB", "LR", "BT", "RL"}[rng.Intn(4)]
	words := []string{"yes", "no", "asks for the price list", "reads", "x", "two\nlines", "sends the mail again"}
	var b strings.Builder
	b.WriteString([]string{"flowchart " + dir, "stateDiagram-v2\ndirection " + dir, "classDiagram\ndirection " + dir, "erDiagram\ndirection " + dir}[kind] + "\n")
	var ids, groups []string
	open := 0
	depth := []int{3, 3, 2, 2}[kind]
	for i := range nodes {
		switch r := rng.Intn(7); {
		case r == 0 && open < depth:
			id := fmt.Sprintf("g%d", len(groups))
			switch kind {
			case 1:
				fmt.Fprintf(&b, "state \"Group %d\" as %s {\n", len(groups), id)
			case 2:
				fmt.Fprintf(&b, "namespace %s {\n", id)
			default:
				fmt.Fprintf(&b, "subgraph %s [\"Group %s\"]\n", id, strings.Repeat("of things ", rng.Intn(3)))
			}
			if kind != 2 && rng.Intn(3) == 0 {
				fmt.Fprintf(&b, "direction %s\n", []string{"TB", "LR", "BT", "RL"}[rng.Intn(4)])
			}
			groups = append(groups, id)
			open++
		case r == 1 && open > 0 && !strings.HasSuffix(b.String(), "{\n"):
			b.WriteString([]string{"end\n", "}\n", "}\n", "end\n"}[kind])
			open--
		}
		id := fmt.Sprintf("n%d", i)
		long := strings.Repeat(" long", rng.Intn(4))
		switch kind {
		case 0:
			shape := [][2]string{{"[", "]"}, {"(", ")"}, {"{", "}"}, {"([", "])"}, {"{{", "}}"}, {"[(", ")]"}, {"((", "))"}, {"[/", "/]"}}[rng.Intn(8)]
			fmt.Fprintf(&b, "%s%sBox %d%s%s\n", id, shape[0], i, long, shape[1])
		case 1:
			fmt.Fprintf(&b, "state \"State %d%s\" as %s\n", i, long, id)
		case 2:
			fmt.Fprintf(&b, "class %s {\n+String name%s\n}\n", id, strings.Repeat("\n+run()", rng.Intn(3)))
		case 3:
			fmt.Fprintf(&b, "%s {\nstring name\n}\n", id)
		}
		ids = append(ids, id)
	}
	for ; open > 0; open-- {
		b.WriteString([]string{"end\n", "}\n", "}\n", "end\n"}[kind])
	}
	for range edges {
		x, y := ids[rng.Intn(len(ids))], ids[rng.Intn(len(ids))]
		if kind < 2 && len(groups) > 0 && rng.Intn(12) == 0 {
			y = groups[rng.Intn(len(groups))]
		}
		label := ""
		if rng.Intn(2) == 0 {
			label = words[rng.Intn(len(words))]
		}
		switch kind {
		case 0:
			arrow := []string{"-->", "-.->", "==>", "---", "<-->", "--o", "--x"}[rng.Intn(7)]
			if label != "" {
				arrow += "|" + strings.ReplaceAll(label, "\n", "<br/>") + "|"
			}
			fmt.Fprintf(&b, "%s %s %s\n", x, arrow, y)
		case 1:
			if label != "" {
				label = " : " + strings.ReplaceAll(label, "\n", "\\n")
			}
			fmt.Fprintf(&b, "%s --> %s%s\n", x, y, label)
		case 2:
			ends := [][2]string{{"", ""}, {"\"1\" ", "\"0..*\" "}, {"", "\"many\" "}}[rng.Intn(3)]
			rel := []string{"<|--", "*--", "o--", "-->", "..>", "--", "..|>"}[rng.Intn(7)]
			if label != "" {
				label = " : " + strings.ReplaceAll(label, "\n", " ")
			}
			fmt.Fprintf(&b, "%s %s%s %s%s%s\n", x, ends[0], rel, ends[1], y, label)
		case 3:
			rel := []string{"||--o{", "}|..|{", "|o--||", "}o--o{"}[rng.Intn(4)]
			fmt.Fprintf(&b, "%s %s %s : \"%s\"\n", x, rel, y, strings.ReplaceAll(label, "\n", " "))
		}
	}
	return b.String()
}

// layeredSpares are the corpus diagrams with a fault, and why. There may be none but these,
// and none may get worse.
var layeredSpares = map[string]struct {
	faults layeredFaults
	why    string
}{
	"mermaid/flowchart/258.mmd": {layeredFaults{ruleFaults: ruleFaults{crooked: 2}}, "a box with twelve lines stands over two of the boxes they go to; straight lines to those would cross the rest of the fan"},
}

// TestLayeredView_RulesOnTheCorpus: in every flowchart, state, class and entity
// relationship diagram of both corpora boxes that face each other are joined straight, no
// two lines run together and no two markers meet, every label is clear on the middle of a
// leg of its own line, every line ends on its box, none runs through a box or a heading,
// steps aside by a few units or bends more than it needs, and the labels beside the ends of
// the lines are clear too.
func TestLayeredView_RulesOnTheCorpus(t *testing.T) {
	corpus := layeredCorpus(t)
	total, edges, files := map[diagram.Kind]*layeredFaults{}, map[diagram.Kind]int{}, map[diagram.Kind]int{}
	for _, n := range shortEveryOther(sortedKeys(corpus)) {
		d := mermaid.Parse(corpus[n])
		if d.Graph == nil || len(d.Graph.Nodes)+len(d.Graph.Groups) == 0 {
			continue
		}
		g := layeredGraph(d)
		f := layeredFaultsOf(t, layeredScene(g), n)
		if f != layeredSpares[n].faults {
			t.Errorf("%s: %v, allowed %v", n, f, layeredSpares[n].faults)
		}
		layAt(g, 0)
		if a := g.AuditEndLabels(); a.OnLabels+a.OnLines+a.OnMarkers+a.OnNodes > 0 {
			t.Errorf("%s: labels beside the ends of lines: %+v", n, a)
		}
		if total[d.Kind] == nil {
			total[d.Kind] = &layeredFaults{}
		}
		total[d.Kind].add(f)
		edges[d.Kind] += len(d.Graph.Edges)
		files[d.Kind]++
	}
	for _, k := range []diagram.Kind{diagram.KindFlowchart, diagram.KindState, diagram.KindClass, diagram.KindER} {
		if files[k] == 0 {
			t.Fatalf("no diagrams of kind %v", k)
		}
		t.Logf("%s: %d diagrams, %d edges: %v", kindNames[k], files[k], edges[k], *total[k])
	}
}

// layAt lays g out as a page of a width does, 0 for any.
func layAt(g *graphs.Graph, width int) {
	sz := g.Measure(render.Constraints{MaxW: width})
	g.Layout(render.Rect{W: sz.W, H: sz.H})
}

// randomSpare is how many lines of the 200 random diagrams of a kind may miss the straight
// line their boxes allow or have a bend too many: lines and labels already in the way can
// leave a route that a better order would have found.
var randomSpare = [4]int{15, 7, 13, 3}

// TestLayeredView_RulesOnRandomDiagrams runs the same rules over random graphs with nested
// groups, in all four directions and both themes, and has the labels clear on a narrow page too.
func TestLayeredView_RulesOnRandomDiagrams(t *testing.T) {
	for kind, spare := range randomSpare {
		var total layeredFaults
		edges := 0
		for _, seed := range sweepSeeds(0, 200) {
			themeBit := seed % 2
			if testing.Short() {
				themeBit = (seed / 4) % 2
			}
			if themeBit == 0 {
				useTheme(t, lightTheme())
			} else {
				useTheme(t, darkTheme())
			}
			rng := rand.New(rand.NewSource(seed))
			d := mermaid.Parse(layeredRandom(rng, kind, 3+rng.Intn(12), 2+rng.Intn(14)))
			if len(d.Raw) > 0 || d.Graph == nil {
				t.Fatalf("kind %d seed %d: not read: %v", kind, seed, d.Raw)
			}
			g := layeredGraph(d)
			f := layeredFaultsOf(t, layeredScene(g), fmt.Sprintf("kind %d seed %d", kind, seed))
			total.add(f)
			edges += len(d.Graph.Edges)
			if f.crooked, f.bent = 0, 0; f != (layeredFaults{}) {
				t.Errorf("kind %d seed %d: %v", kind, seed, f)
			}
			for _, width := range shortWidths([]int{300, 900}) {
				layAt(g, width)
				if a := g.AuditRoutes(); a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.RoutesOnGroupTitles > 0 {
					t.Errorf("kind %d seed %d at width %d: %+v", kind, seed, width, a)
				}
			}
		}
		if n := total.crooked + total.bent; n > spare {
			t.Errorf("kind %d: %d lines crooked or bent, allowed %d", kind, n, spare)
		}
		t.Logf("kind %d: %d edges: %v", kind, edges, total)
	}
}

// boxesOf is the graph of src, and where it has every node and group.
func boxesOf(t *testing.T, src string) (*graphs.Graph, map[string]render.Rect) {
	t.Helper()
	g := layeredGraph(mermaid.Parse(src))
	return g, layeredScene(g).box
}

// TestLayeredView_AGapIsAsWideAsItsLabel: a long label widens the gap its own line crosses,
// along the flow or across it, and no other.
func TestLayeredView_AGapIsAsWideAsItsLabel(t *testing.T) {
	const long = "a label that is rather wide indeed"
	for _, dir := range []string{"LR", "RL"} {
		_, plain := boxesOf(t, "flowchart "+dir+"\n a --> b\n b --> c\n")
		_, wide := boxesOf(t, "flowchart "+dir+"\n a -->|"+long+"| b\n b --> c\n")
		gap := func(box map[string]render.Rect, x, y string) int {
			a, b := box[x], box[y]
			return max(b.X-a.Right(), a.X-b.Right())
		}
		if w := render.MeasureUITextWidth(long); gap(wide, "a", "b") < w+32 {
			t.Errorf("%s: the gap is %d, the label %d wide", dir, gap(wide, "a", "b"), w)
		}
		if gap(wide, "b", "c") != gap(plain, "b", "c") {
			t.Errorf("%s: the other gap went from %d to %d", dir, gap(plain, "b", "c"), gap(wide, "b", "c"))
		}
	}
}

// TestLayeredView_AFanCrossesNothing: the lines of a box to many others leave it in the order
// of the boxes they go to, none across another or round the far side of the box, and the box
// is no larger than that takes.
func TestLayeredView_AFanCrossesNothing(t *testing.T) {
	for _, dir := range []string{"TB", "BT", "LR", "RL"} {
		for _, n := range []int{5, 8, 13} {
			var b strings.Builder
			fmt.Fprintf(&b, "flowchart %s\n", dir)
			for i := range n {
				fmt.Fprintf(&b, "hub[The hub] --> n%d[Box number %d]\n", i, i)
			}
			g := layeredGraph(mermaid.Parse(b.String()))
			s := layeredScene(g)
			for _, e := range s.edges {
				if c := s.crossings(e, e.Route); c > 0 {
					t.Errorf("%s, %d lines: the line to %s crosses %d", dir, n, e.ToID, c)
				}
				if len(e.Route) > 4 {
					t.Errorf("%s, %d lines: the line to %s has %d bends", dir, n, e.ToID, len(e.Route)-2)
				}
			}
			if h := s.box["hub"]; max(h.W, h.H) > max(100, (n+2)*16+16) {
				t.Errorf("%s: the hub of %d lines is %v", dir, n, h)
			}
		}
	}
}

// TestLayeredView_ADotStaysADot: the end of a state diagram keeps its size however many
// lines come to it.
func TestLayeredView_ADotStaysADot(t *testing.T) {
	src := "stateDiagram-v2\n"
	for i := range 6 {
		src += fmt.Sprintf(" s%d --> [*]\n", i)
	}
	g := layeredGraph(mermaid.Parse(src))
	for _, n := range g.Nodes() {
		if s, ok := n.Widget.(*shapeNode); ok && s.shape == diagram.ShapeStateEnd && n.W != 0 {
			t.Errorf("the end is drawn %dx%d", n.W, n.H)
		}
	}
}

// TestLayeredView_PinnedBoxesStay: boxes with a place of their own keep it, and their lines
// run between them where they stand.
func TestLayeredView_PinnedBoxesStay(t *testing.T) {
	d := mermaid.Parse("flowchart TD\n a -->|goes to| b\n a --> c\n")
	at := map[string]render.Point{"a": {X: 10, Y: 20}, "b": {X: 40, Y: 260}, "c": {X: 400, Y: 180}}
	for _, n := range d.Graph.Nodes {
		p := at[n.ID]
		n.Pos = &diagram.Point{X: p.X, Y: p.Y}
	}
	g := layeredGraph(d)
	for id, p := range at {
		if n := g.Node(id); n.X != p.X || n.Y != p.Y {
			t.Errorf("%s is at %d,%d, want %v", id, n.X, n.Y, p)
		}
	}
	if f := layeredFaultsOf(t, layeredScene(g), "pinned"); f != (layeredFaults{}) {
		t.Errorf("%v", f)
	}
}

// TestLayeredView_ContentsStandUnderTheirHeading: what is in a group with a wide heading is
// in the middle of it.
func TestLayeredView_ContentsStandUnderTheirHeading(t *testing.T) {
	_, box := boxesOf(t, "flowchart TD\n subgraph g[A heading much wider than what is under it]\n a --> b\n end\n")
	if before, after := box["a"].X-box["g"].X, box["g"].Right()-box["a"].Right(); abs(before-after) > 2 {
		t.Errorf("a has %d before it and %d after", before, after)
	}
}
