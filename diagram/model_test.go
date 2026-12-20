package diagram

import (
	"reflect"
	"strings"
	"testing"
)

func sampleDoc() *Doc {
	d := &Doc{
		Kind:   KindFlowchart,
		Extras: Extras{"mermaid": {"keyword": "graph"}},
		Graph: &GraphData{
			Nodes: []*Node{
				{ID: "A", Label: Text{Raw: "a"}, Classes: []string{"hot"}, Style: ParseStyle("fill:red,stroke-width:2"),
					Link: &NodeLink{Href: "#x"}, Pos: &Point{1, 2}, Class: &ClassData{}, Mind: &MindData{Ident: "i", Icon: "fa"}, Block: &BlockData{Span: 2, Dirs: []string{"up"}, Seq: 1}, Entity: &EntityData{Attributes: []EntityAttribute{{Type: "int", Name: "id", Keys: []string{"PK"}, Comment: "c"}}},
					Extras: Extras{"mermaid": {"k": "v"}}},
				{ID: "B", Group: "g"},
			},
			Edges:  []*Edge{{Key: "e0", From: "A", To: "B", Classes: []string{"c"}, Style: ParseStyle("stroke:blue")}},
			Groups: []*Group{{ID: "g", Classes: []string{"gc"}, Style: ParseStyle("fill:lime"), Block: &BlockData{Columns: 2, Dirs: []string{"x"}}}},
			Block:  &BlockSettings{Columns: 3, Padding: new(float64)},
		},
		Classes:    map[string]*ClassDef{"hot": {Name: "hot", Style: ParseStyle("fill:orange")}},
		ClassOrder: []string{"hot"},
		Raw:        []RawStatement{{Text: "weird", Line: 3}},
		Source: &Source{
			Codec: "x", Text: "ab",
			Stmts: []Stmt{{Start: 0, End: 2, Kind: "node", Refs: []Ref{{"node:A", "decl"}}}},
		},
	}
	d.Source.Orig = &Doc{Kind: KindFlowchart, Graph: &GraphData{Nodes: []*Node{{ID: "A"}}}}
	return d
}

func TestDocClone_Deep(t *testing.T) {
	d := sampleDoc()
	want := sampleDoc()
	c := d.Clone()
	if !reflect.DeepEqual(c, d) {
		t.Fatal("clone differs from original")
	}
	// Write through every reference the clone holds.
	c.Extras["mermaid"]["keyword"] = "X"
	c.Graph.Nodes[0].Label.Raw = "X"
	c.Graph.Nodes[0].Classes[0] = "X"
	c.Graph.Nodes[0].Style.Fill.Literal.R = 99
	c.Graph.Nodes[0].Style.Decls[0].Value = "X"
	*c.Graph.Nodes[0].Style.StrokeWidth = 99
	c.Graph.Nodes[0].Link.Href = "X"
	c.Graph.Nodes[0].Pos.X = 99
	c.Graph.Nodes[0].Mind.Icon = "X"
	c.Graph.Nodes[0].Block.Dirs[0] = "X"
	c.Graph.Nodes[0].Entity.Attributes[0].Keys[0] = "X"
	c.Graph.Nodes[0].Entity.Attributes[0].Name = "X"
	c.Graph.Nodes[0].Extras["mermaid"]["k"] = "X"
	c.Graph.Edges[0].Classes[0] = "X"
	c.Graph.Edges[0].Style.Stroke.Literal.B = 1
	c.Graph.Groups[0].Classes[0] = "X"
	c.Graph.Groups[0].Block.Dirs[0] = "X"
	c.Graph.Groups[0].Block.Columns = 99
	c.Graph.Block.Columns = 99
	*c.Graph.Block.Padding = 99
	c.Graph.Groups[0].Style.Fill.Literal.G = 1
	c.Classes["hot"].Style.Fill.Literal.R = 1
	c.ClassOrder[0] = "X"
	c.Raw[0].Text = "X"
	c.Source.Text = "X"
	c.Source.Stmts[0].Refs[0].Elem = "X"
	c.Source.Orig.Graph.Nodes[0].ID = "X"
	if !reflect.DeepEqual(d, want) {
		t.Error("writing through the clone changed the original")
	}
	if (*Doc)(nil).Clone() != nil {
		t.Error("nil must clone to nil")
	}
}

func TestDocValidate(t *testing.T) {
	if err := sampleDoc().Validate(); err != nil {
		t.Fatalf("valid doc: %v", err)
	}
	for name, mut := range map[string]func(*Doc){
		"missing payload":  func(d *Doc) { d.Graph = nil },
		"wrong payload":    func(d *Doc) { d.Pie = &Pie{} },
		"unknown kind":     func(d *Doc) { d.Kind = "nope" },
		"duplicate id":     func(d *Doc) { d.Graph.Nodes[1].ID = "A" },
		"id clashes group": func(d *Doc) { d.Graph.Nodes[1].ID = "g" },
		"empty id":         func(d *Doc) { d.Graph.Nodes[1].ID = "" },
		"dangling edge":    func(d *Doc) { d.Graph.Edges[0].To = "Z" },
		"unknown group":    func(d *Doc) { d.Graph.Nodes[1].Group = "zz" },
		"unknown parent":   func(d *Doc) { d.Graph.Groups[0].Parent = "zz" },
		"group cycle":      func(d *Doc) { d.Graph.Groups[0].Parent = "g" },
		"class order":      func(d *Doc) { d.ClassOrder = nil },
		"source gap":       func(d *Doc) { d.Source.Text = "abc" },
	} {
		d := sampleDoc()
		mut(d)
		if d.Validate() == nil {
			t.Errorf("%s: Validate accepted it", name)
		}
	}
	u := &Doc{Kind: KindUnsupported, Raw: []RawStatement{{Text: "timeline"}}}
	if err := u.Validate(); err != nil {
		t.Errorf("unsupported doc: %v", err)
	}
	if err := (&Doc{Kind: KindSequence, Sequence: &Sequence{}}).Validate(); err != nil {
		t.Errorf("sequence doc: %v", err)
	}
	all := sampleDoc()
	all.Graph.Nodes[1].ID = "A"
	all.Graph.Edges[0].To = "Z"
	if err := all.Validate(); err == nil || !strings.Contains(err.Error(), "duplicate") || !strings.Contains(err.Error(), "unknown id") {
		t.Errorf("Validate must report every problem: %v", err)
	}
}

func TestExtras_CopyOnWrite(t *testing.T) {
	var e Extras
	if _, ok := e.Get("a", "b"); ok {
		t.Error("nil Extras has a value")
	}
	e1 := e.Set("mermaid", "k", "1")
	e2 := e1.Set("mermaid", "k", "2")
	if v, _ := e1.Get("mermaid", "k"); v != "1" {
		t.Errorf("Set changed its receiver: %q", v)
	}
	if v, _ := e2.Get("mermaid", "k"); v != "2" {
		t.Errorf("e2 = %q", v)
	}
	if e != nil {
		t.Error("nil receiver changed")
	}
}
