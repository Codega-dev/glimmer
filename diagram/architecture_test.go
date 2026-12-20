package diagram

import (
	"fmt"
	"strings"
	"testing"
)

// archDoc is an architecture diagram: a group holding a database and a server
// joined left to right, a gateway outside it above the server, a junction under the
// server and a service that nothing joins, with an alignment.
func archDoc() *Doc {
	svc := func(id, icon, group string) *Node {
		return &Node{ID: id, Label: Text{Raw: id}, Group: group, Arch: &ArchData{Icon: icon}}
	}
	return &Doc{Kind: KindArchitecture, Graph: &GraphData{
		Arch: &ArchSettings{IconSize: ptr(60)},
		Groups: []*Group{
			{ID: "api", Role: GroupArchGroup, Label: Text{Raw: "API"}, Arch: &ArchData{Icon: "cloud"}},
			{ID: "edge", Role: GroupArchGroup},
		},
		Nodes: []*Node{
			svc("db", "database", "api"), svc("server", "server", "api"), svc("gw", "internet", "edge"),
			{ID: "j", Group: "api", Arch: &ArchData{Junction: true}},
			svc("lone", "", ""),
		},
		Edges: []*Edge{
			{Key: "e0", From: "db", To: "server", FromSide: SideRight, ToSide: SideLeft},
			{Key: "e1", From: "gw", To: "server", FromSide: SideBottom, ToSide: SideTop, ToMarker: MarkerArrow, FromGroup: true},
			{Key: "e2", From: "server", To: "j", FromSide: SideBottom, ToSide: SideTop, Label: Text{Raw: "down"}},
		},
		Aligns: []ArchAlign{{Key: "a0", Dir: ArchRow, Members: []string{"db", "server"}}},
	}}
}

func ptr(v float64) *float64 { return &v }

func TestArchValidate(t *testing.T) {
	if err := archDoc().Validate(); err != nil {
		t.Fatalf("a good architecture diagram: %v", err)
	}
	if err := (&Doc{Kind: KindArchitecture, Graph: &GraphData{}}).Validate(); err != nil {
		t.Errorf("empty: %v", err)
	}
	for name, mut := range map[string]func(*Doc){
		"a node with no payload":         func(d *Doc) { d.Graph.Nodes[0].Arch = nil },
		"a plain group":                  func(d *Doc) { d.Graph.Groups[0].Role = GroupPlain },
		"a junction with a title":        func(d *Doc) { d.Graph.Nodes[3].Label.Raw = "x" },
		"a junction with an icon":        func(d *Doc) { d.Graph.Nodes[3].Arch.Icon = "cloud" },
		"a service with both":            func(d *Doc) { d.Graph.Nodes[0].Arch.IconText = "x" },
		"a shape":                        func(d *Doc) { d.Graph.Nodes[0].Shape = ShapeCircle },
		"a group that is a junction":     func(d *Doc) { d.Graph.Groups[0].Arch.Junction = true },
		"an edge with no side":           func(d *Doc) { d.Graph.Edges[0].FromSide = SideNone },
		"an edge to a group":             func(d *Doc) { d.Graph.Edges[0].To = "api" },
		"an edge to nothing":             func(d *Doc) { d.Graph.Edges[0].To = "ghost" },
		"an end that is a cross":         func(d *Doc) { d.Graph.Edges[0].ToMarker = MarkerCross },
		"an alignment of a group":        func(d *Doc) { d.Graph.Aligns[0].Members = []string{"db", "api"} },
		"an alignment of one":            func(d *Doc) { d.Graph.Aligns[0].Members = []string{"db"} },
		"an alignment that repeats":      func(d *Doc) { d.Graph.Aligns[0].Members = []string{"db", "db"} },
		"an alignment of a ghost":        func(d *Doc) { d.Graph.Aligns[0].Members = []string{"db", "ghost"} },
		"an alignment in no direction":   func(d *Doc) { d.Graph.Aligns[0].Dir = "diagonal" },
		"two alignments with one key":    func(d *Doc) { d.Graph.Aligns = append(d.Graph.Aligns, d.Graph.Aligns[0]) },
		"an id used by a group and node": func(d *Doc) { d.Graph.Nodes[0].ID = "api" },
	} {
		d := archDoc()
		mut(d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
	// An architecture payload on a node of another kind is a fault too.
	d := &Doc{Kind: KindFlowchart, Graph: &GraphData{Nodes: []*Node{{ID: "a", Arch: &ArchData{}}}}}
	if d.Validate() == nil {
		t.Error("an architecture payload in a flowchart")
	}
}

func TestArchClone_Deep(t *testing.T) {
	d := archDoc()
	c := d.Clone()
	c.Graph.Arch.IconSize = ptr(99)
	c.Graph.Aligns[0].Members[0] = "x"
	c.Graph.Nodes[0].Arch.Icon = "other"
	c.Graph.Groups[0].Arch.Icon = "other"
	c.Graph.Edges[1].FromGroup = false
	if *d.Graph.Arch.IconSize != 60 || d.Graph.Aligns[0].Members[0] != "db" || d.Graph.Nodes[0].Arch.Icon != "database" ||
		d.Graph.Groups[0].Arch.Icon != "cloud" || !d.Graph.Edges[1].FromGroup {
		t.Error("Clone shares architecture data with the original")
	}
	seed := 3.0
	rnd := true
	d.Graph.Arch = &ArchSettings{Seed: &seed, Randomize: &rnd}
	c = d.Clone()
	*c.Graph.Arch.Seed = 8
	*c.Graph.Arch.Randomize = false
	if *d.Graph.Arch.Seed != 3 || !*d.Graph.Arch.Randomize {
		t.Error("Clone shares the options")
	}
}

func TestArchSettings_Defaults(t *testing.T) {
	var none *ArchSettings
	if none.EffIconSize() != 80 || none.EffPadding() != 40 {
		t.Errorf("a nil settings: %v %v", none.EffIconSize(), none.EffPadding())
	}
	s := &ArchSettings{IconSize: ptr(50), Padding: ptr(0)}
	if s.EffIconSize() != 50 || s.EffPadding() != 0 {
		t.Errorf("set: %v %v", s.EffIconSize(), s.EffPadding())
	}
}

func spatial(g *GraphData) string {
	var b strings.Builder
	for _, m := range ArchSpatial(g).Maps {
		for _, c := range m {
			fmt.Fprintf(&b, "%s(%d,%d) ", c.ID, c.X, c.Y)
		}
		b.WriteString("| ")
	}
	return strings.TrimSpace(b.String())
}

func TestArchSpatial(t *testing.T) {
	g := archDoc().Graph
	// db at the origin; server to its right; the gateway above the server (a
	// bottom side on the gateway reaches the server's top); the junction below the
	// server; `lone` is a map of its own.
	if got, want := spatial(g), "db(0,0) server(1,0) gw(1,1) j(1,-1) | lone(0,0) |"; got != want {
		t.Errorf("maps %q, want %q", got, want)
	}
	p := ArchSpatial(g)
	if len(p.Adj) != 5 || p.Adj[0].ID != "db" || p.Adj[4].ID != "j" && p.Adj[4].ID != "lone" {
		t.Errorf("adjacency order: %+v", p.Adj)
	}
	// Services first, junctions after: the order Mermaid keeps its nodes in.
	if p.Adj[3].ID != "lone" || p.Adj[4].ID != "j" {
		t.Errorf("a junction goes after the services: %v", p.Adj)
	}
	// db and gw are in different groups only through server, which is the one
	// edge between groups: gw (edge) to server (api), bottom to top, vertical.
	if len(p.Groups) != 1 || p.Groups[0] != (ArchGroupAlign{A: "api", B: "edge", Axis: "vertical"}) {
		t.Errorf("groups %+v", p.Groups)
	}
}

func TestArchSpatial_Corners(t *testing.T) {
	node := func(id string) *Node { return &Node{ID: id, Arch: &ArchData{}} }
	edge := func(a string, as Side, b string, bs Side) *Edge {
		return &Edge{From: a, To: b, FromSide: as, ToSide: bs}
	}
	for name, c := range map[string]struct {
		g    *GraphData
		want string
	}{
		"nothing": {&GraphData{}, ""},
		"a bend steps along both axes": {&GraphData{Nodes: []*Node{node("a"), node("b")},
			Edges: []*Edge{edge("a", SideRight, "b", SideTop)}}, "a(0,0) b(1,1) |"},
		"a bend the other way": {&GraphData{Nodes: []*Node{node("a"), node("b")},
			Edges: []*Edge{edge("a", SideTop, "b", SideLeft)}}, "a(0,0) b(1,1) |"},
		"left and bottom": {&GraphData{Nodes: []*Node{node("a"), node("b")},
			Edges: []*Edge{edge("a", SideLeft, "b", SideBottom)}}, "a(0,0) b(-1,-1) |"},
		"the same side joins nothing": {&GraphData{Nodes: []*Node{node("a"), node("b")},
			Edges: []*Edge{edge("a", SideRight, "b", SideRight)}}, "a(0,0) | b(0,0) |"},
		"an edge to itself": {&GraphData{Nodes: []*Node{node("a")},
			Edges: []*Edge{edge("a", SideRight, "a", SideLeft)}}, "a(0,0) |"},
		"an edge to a node that is not there": {&GraphData{Nodes: []*Node{node("a")},
			Edges: []*Edge{edge("a", SideRight, "ghost", SideLeft)}}, "a(0,0) |"},
		"a ring that closes in one cell": {&GraphData{Nodes: []*Node{node("a"), node("b"), node("c")},
			Edges: []*Edge{edge("a", SideRight, "b", SideLeft), edge("b", SideRight, "c", SideLeft), edge("c", SideRight, "a", SideLeft)}},
			"a(0,0) b(1,0) c(2,0) |"},
		"two routes to one node, the later wins": {&GraphData{Nodes: []*Node{node("a"), node("b"), node("c")},
			Edges: []*Edge{edge("a", SideRight, "b", SideLeft), edge("a", SideBottom, "c", SideTop), edge("b", SideBottom, "c", SideTop)}},
			"a(0,0) b(1,0) c(1,-1) |"},
	} {
		if got := spatial(c.g); strings.TrimSpace(got) != strings.TrimSpace(c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestArchSpatial_Deterministic(t *testing.T) {
	a, b := fmt.Sprint(ArchSpatial(archDoc().Graph)), fmt.Sprint(ArchSpatial(archDoc().Graph))
	if a != b {
		t.Error("the placement changes between calls")
	}
	// A long chain does not recurse.
	g := &GraphData{}
	for i := 0; i < 5000; i++ {
		g.Nodes = append(g.Nodes, &Node{ID: fmt.Sprint("n", i), Arch: &ArchData{}})
		if i > 0 {
			g.Edges = append(g.Edges, &Edge{From: fmt.Sprint("n", i-1), To: fmt.Sprint("n", i), FromSide: SideRight, ToSide: SideLeft})
		}
	}
	if m := ArchSpatial(g).Maps; len(m) != 1 || len(m[0]) != 5000 || m[0][4999].X != 4999 {
		t.Errorf("a chain of 5000: %d maps", len(m))
	}
}
