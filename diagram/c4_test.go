package diagram

import (
	"reflect"
	"strings"
	"testing"
)

func c4Sample() *Doc {
	return &Doc{
		Kind: KindC4, Sub: "container",
		Extras: Extras{"c4": {"shapesPerRow": "3"}},
		Graph: &GraphData{
			Nodes: []*Node{
				{ID: "u", Label: Text{Raw: "User"}, Shape: ShapeC4Person, Group: "b",
					C4: &C4Data{Type: "person", Description: Text{Raw: "a user"}, Tags: "t", StyleTechn: "x"}},
				{ID: "db", Label: Text{Raw: "Store"}, Shape: ShapeCylinder,
					C4: &C4Data{Type: "external_container_db", Technology: Text{Raw: "SQL"}}},
			},
			Edges:  []*Edge{{Key: "e0", From: "u", To: "db", Extras: Extras{"c4": {"type": "rel", "techn": "TCP"}}}},
			Groups: []*Group{{ID: "b", Role: GroupC4Boundary, Label: Text{Raw: "Boundary"}, Extras: Extras{"c4": {"type": "SYSTEM"}}}},
		},
	}
}

func TestC4Data_Clone(t *testing.T) {
	d := c4Sample()
	want := c4Sample()
	c := d.Clone()
	if !reflect.DeepEqual(c, d) {
		t.Fatal("clone differs from the original")
	}
	c.Graph.Nodes[0].C4.Type = "system"
	c.Graph.Nodes[0].C4.Technology.Raw = "X"
	c.Graph.Nodes[0].C4.Description.Raw = "X"
	c.Graph.Nodes[0].C4.StyleTechn = "X"
	c.Graph.Edges[0].Extras["c4"]["techn"] = "X"
	c.Graph.Groups[0].Extras["c4"]["type"] = "X"
	c.Extras["c4"]["shapesPerRow"] = "9"
	if !reflect.DeepEqual(d, want) {
		t.Error("writing through the clone changed the original")
	}
}

func TestC4Data_Validate(t *testing.T) {
	if err := c4Sample().Validate(); err != nil {
		t.Fatalf("valid C4 doc: %v", err)
	}
	for name, mut := range map[string]func(*Doc){
		"no payload":        func(d *Doc) { d.Graph.Nodes[0].C4 = nil },
		"unknown type":      func(d *Doc) { d.Graph.Nodes[0].C4.Type = "server" },
		"external group":    func(d *Doc) { d.Graph.Nodes[0].C4.Type = "external_" },
		"person db":         func(d *Doc) { d.Graph.Nodes[0].C4.Type = "person_db" },
		"payload elsewhere": func(d *Doc) { d.Kind = KindFlowchart },
	} {
		d := c4Sample()
		mut(d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: Validate accepted it", name)
		} else if name == "payload elsewhere" && !strings.Contains(err.Error(), "C4 payload") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestC4Types(t *testing.T) {
	valid := []string{"person", "external_person"}
	for _, level := range []string{"system", "container", "component"} {
		for _, form := range []string{"", "_db", "_queue"} {
			valid = append(valid, level+form, "external_"+level+form)
		}
	}
	if len(valid) != 20 {
		t.Fatalf("%d valid types", len(valid))
	}
	for _, typ := range valid {
		if !ValidC4Type(typ) || C4Level(typ) == "" {
			t.Errorf("%q must be valid", typ)
		}
	}
	if !C4External("external_system") || C4External("system") || !C4Database("system_db") || !C4Queue("container_queue") || C4Queue("container") {
		t.Error("type predicates")
	}
}
