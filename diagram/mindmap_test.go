package diagram

import (
	"reflect"
	"strings"
	"testing"
)

// mindDoc is a mindmap: root with children a and b, and a with child c.
func mindDoc() *Doc {
	node := func(id string) *Node { return &Node{ID: id, Label: Text{Raw: id}, Mind: &MindData{Ident: id}} }
	return &Doc{Kind: KindMindmap, Graph: &GraphData{
		Nodes: []*Node{node("r"), node("a"), node("c"), node("b")},
		Edges: []*Edge{{Key: "e0", From: "r", To: "a"}, {Key: "e1", From: "a", To: "c"}, {Key: "e2", From: "r", To: "b"}},
	}}
}

func TestMindTree(t *testing.T) {
	g := mindDoc().Graph
	tr := MindTree(g)
	if tr.Root != "r" || strings.Join(tr.Order, "") != "racb" || tr.Parent["c"] != "a" || tr.Depth["c"] != 2 || strings.Join(tr.Children["r"], "") != "ab" {
		t.Errorf("tree %+v", tr)
	}
	// A child listed before its parent, and an edge to a node that is not there.
	g.Edges = append([]*Edge{{From: "ghost", To: "a"}, {From: "r", To: "ghost"}}, g.Edges...)
	if tr2 := MindTree(g); strings.Join(tr2.Order, "") != "racb" {
		t.Errorf("ghosts: %+v", tr2)
	}
	// Two roots: the first node with no parent is the root and the other is not reached.
	g = mindDoc().Graph
	g.Edges = g.Edges[:2]
	if tr3 := MindTree(g); tr3.Root != "r" || len(tr3.Order) != 3 {
		t.Errorf("two roots: %+v", tr3)
	}
	if tr4 := MindTree(&GraphData{}); tr4.Root != "" || len(tr4.Order) != 0 {
		t.Errorf("empty: %+v", tr4)
	}
	// Deep: no recursion to run out of.
	deep := &GraphData{}
	for i := 0; i < 20000; i++ {
		id := string(rune('A'+i%26)) + strings.Repeat("x", i/26)
		deep.Nodes = append(deep.Nodes, &Node{ID: id})
		if i > 0 {
			deep.Edges = append(deep.Edges, &Edge{From: deep.Nodes[i-1].ID, To: id})
		}
	}
	if tr5 := MindTree(deep); len(tr5.Order) != 20000 || tr5.Depth[deep.Nodes[19999].ID] != 19999 {
		t.Errorf("deep: %d reached", len(tr5.Order))
	}
}

func TestMindmapValidate(t *testing.T) {
	if err := mindDoc().Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (&Doc{Kind: KindMindmap, Graph: &GraphData{}}).Validate(); err != nil {
		t.Errorf("empty: %v", err)
	}
	for name, mut := range map[string]func(*Doc){
		"two roots":   func(d *Doc) { d.Graph.Edges = d.Graph.Edges[:2] },
		"two parents": func(d *Doc) { d.Graph.Edges = append(d.Graph.Edges, &Edge{From: "b", To: "c"}) },
		"a cycle": func(d *Doc) {
			d.Graph.Edges = []*Edge{{From: "r", To: "a"}, {From: "a", To: "r"}, {From: "c", To: "b"}, {From: "b", To: "c"}}
		},
		"a group":     func(d *Doc) { d.Graph.Groups = []*Group{{ID: "g"}} },
		"a self edge": func(d *Doc) { d.Graph.Edges = append(d.Graph.Edges, &Edge{From: "a", To: "a"}) },
	} {
		d := mindDoc()
		mut(d)
		if d.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
	// Another kind is not held to a tree.
	d := mindDoc()
	d.Kind = KindFlowchart
	d.Graph.Edges = append(d.Graph.Edges, &Edge{From: "b", To: "c"})
	if err := d.Validate(); err != nil {
		t.Errorf("flowchart: %v", err)
	}
}

func TestMindmapClone(t *testing.T) {
	d := mindDoc()
	pad, width := 12.0, 150.0
	d.Graph.Mind = &MindSettings{ColorBy: MindColorByDepth, Padding: &pad, MaxNodeWidth: &width}
	d.Graph.Nodes[1].Mind.Icon = "fa"
	c := d.Clone()
	if !reflect.DeepEqual(c, d) {
		t.Fatal("clone differs")
	}
	*c.Graph.Mind.Padding = 99
	*c.Graph.Mind.MaxNodeWidth = 99
	c.Graph.Mind.ColorBy = ""
	c.Graph.Nodes[1].Mind.Icon = "X"
	if *d.Graph.Mind.Padding != 12 || *d.Graph.Mind.MaxNodeWidth != 150 || d.Graph.Mind.ColorBy != MindColorByDepth || d.Graph.Nodes[1].Mind.Icon != "fa" {
		t.Error("writing through the clone changed the original")
	}
}
