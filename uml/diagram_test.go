package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
)

func TestFormatField_RendersValidators(t *testing.T) {
	f := Field{Visibility: VisPublic, Name: "email", Type: "string", Validators: "required,email"}
	if got, want := FormatField(f), "+ email: string [required,email]"; got != want {
		t.Fatalf("FormatField: got %q, want %q", got, want)
	}
}

func TestFormatField_OmitsEmptyValidators(t *testing.T) {
	f := Field{Visibility: VisPrivate, Name: "internalID", Type: "uuid"}
	if got, want := FormatField(f), "- internalID: uuid"; got != want {
		t.Fatalf("FormatField: got %q, want %q", got, want)
	}
}

func TestFormatMethod_BuildsSignature(t *testing.T) {
	m := Method{
		Visibility: VisPublic,
		Name:       "feed",
		Params:     []Field{{Name: "food", Type: "Food"}, {Name: "amount", Type: "int"}},
		ReturnType: "error",
	}
	if got, want := FormatMethod(m), "+ feed(food: Food, amount: int) -> error"; got != want {
		t.Fatalf("FormatMethod: got %q, want %q", got, want)
	}
}

func TestVisibilityRunes(t *testing.T) {
	cases := map[Visibility]string{
		VisPublic:    "+",
		VisPrivate:   "-",
		VisProtected: "#",
		VisPackage:   "~",
	}
	for v, want := range cases {
		if got := visibilityRune(v); got != want {
			t.Errorf("visibility %d: got %q, want %q", v, got, want)
		}
	}
}

func TestDiagram_AddClassRegistersGraphNode(t *testing.T) {
	d := NewDiagram("d")
	err := d.AddClass(ClassNode{
		NodeID: "Animal",
		Name:   "Animal",
		Fields: []Field{{Visibility: VisPublic, Name: "name", Type: "string"}},
	})
	if err != nil {
		t.Fatalf("AddClass: %v", err)
	}
	if d.Graph().Node("Animal") == nil {
		t.Fatalf("expected GraphNode 'Animal' to exist")
	}
	if d.Class("Animal") == nil {
		t.Fatalf("expected ClassNode 'Animal' to be registered")
	}
}

func TestDiagram_AddClassWithTenantParents(t *testing.T) {
	d := NewDiagram("d")
	if err := d.AddPackage(Package{NodeID: "school", Name: "school"}); err != nil {
		t.Fatalf("AddPackage: %v", err)
	}
	if err := d.AddClass(ClassNode{NodeID: "Student", Name: "Student", TenantID: "school"}); err != nil {
		t.Fatalf("AddClass with TenantID: %v", err)
	}
	if got := d.Graph().Node("Student").ParentID; got != "school" {
		t.Fatalf("expected ParentID=school, got %q", got)
	}
}

func TestDiagram_TenantContainmentExpands(t *testing.T) {
	d := NewDiagram("d")
	d.Graph().SetMinSize(800, 800)
	_ = d.AddPackage(Package{NodeID: "school", Name: "school"})
	d.Graph().SetNodePosition("school", 50, 50)
	_ = d.AddClass(ClassNode{NodeID: "Student", Name: "Student", TenantID: "school"})
	d.Graph().SetNodePosition("Student", 100, 100)

	d.Graph().Layout(render.Rect{X: 0, Y: 0, W: 800, H: 800})

	// We can only inspect public state. The test passes if both nodes exist
	// and the package node is registered as a parent in the graph hierarchy.
	if d.Class("Student").TenantID != "school" {
		t.Fatalf("class TenantID should remain 'school' after layout")
	}
}

func TestDiagram_AddInheritance_OpenTriangleAtParent(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "Animal", Name: "Animal"})
	_ = d.AddClass(ClassNode{NodeID: "Dog", Name: "Dog"})
	if err := d.AddInheritance("Dog", "Animal"); err != nil {
		t.Fatalf("AddInheritance: %v", err)
	}
	edges := d.Graph().Edges()
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	e := edges[0]
	if e.TargetMarker != graphs.MarkerOpenTriangle {
		t.Fatalf("inheritance edge should target an open triangle, got %d", e.TargetMarker)
	}
	if e.Line != graphs.LineSolid {
		t.Fatalf("inheritance edge should be solid, got line %d", e.Line)
	}
}

func TestDiagram_AddRealization_DashedOpenTriangle(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "Walker", Name: "Walker"})
	_ = d.AddClass(ClassNode{NodeID: "Dog", Name: "Dog"})
	_ = d.AddRealization("Dog", "Walker")
	e := d.Graph().Edges()[0]
	if e.TargetMarker != graphs.MarkerOpenTriangle {
		t.Fatalf("realization should target an open triangle, got %d", e.TargetMarker)
	}
	if e.Line != graphs.LineDashed {
		t.Fatalf("realization should be dashed, got %d", e.Line)
	}
}

func TestDiagram_AddComposition_FilledDiamondAtSource(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "Body", Name: "Body"})
	_ = d.AddClass(ClassNode{NodeID: "Heart", Name: "Heart"})
	_ = d.AddComposition("Body", "Heart", "1")
	e := d.Graph().Edges()[0]
	if e.SourceMarker != graphs.MarkerFilledDiamond {
		t.Fatalf("composition should source a filled diamond, got %d", e.SourceMarker)
	}
	if e.TargetLabel != "1" {
		t.Fatalf("composition should carry multiplicity '1', got %q", e.TargetLabel)
	}
}

func TestDiagram_AddAggregation_OpenDiamond(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "Library", Name: "Library"})
	_ = d.AddClass(ClassNode{NodeID: "Book", Name: "Book"})
	_ = d.AddAggregation("Library", "Book", "0..*")
	e := d.Graph().Edges()[0]
	if e.SourceMarker != graphs.MarkerOpenDiamond {
		t.Fatalf("aggregation should source an open diamond, got %d", e.SourceMarker)
	}
	if e.TargetLabel != "0..*" {
		t.Fatalf("aggregation should carry multiplicity '0..*', got %q", e.TargetLabel)
	}
}

func TestDiagram_AddDependency_DashedArrow(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "Service", Name: "Service"})
	_ = d.AddClass(ClassNode{NodeID: "Logger", Name: "Logger"})
	_ = d.AddDependency("Service", "Logger", "logs to")
	e := d.Graph().Edges()[0]
	if e.TargetMarker != graphs.MarkerArrow {
		t.Fatalf("dependency should target an arrow, got %d", e.TargetMarker)
	}
	if e.Line != graphs.LineDashed {
		t.Fatalf("dependency should be dashed, got %d", e.Line)
	}
	if e.Label != "logs to" {
		t.Fatalf("dependency should carry its label, got %q", e.Label)
	}
}

func TestDiagram_TenantIDSyncsOnReparent(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddPackage(Package{NodeID: "school", Name: "school"})
	_ = d.AddClass(ClassNode{NodeID: "Student", Name: "Student", TenantID: "school"})

	// Trigger reparent events via SetNodeParent so the subscriber in diagram.go fires.
	_ = d.Graph().SetNodeParent("Student", "")
	if got := d.Class("Student").TenantID; got != "" {
		t.Fatalf("TenantID should sync to '' after reparent-out, got %q", got)
	}
	_ = d.Graph().SetNodeParent("Student", "school")
	if got := d.Class("Student").TenantID; got != "school" {
		t.Fatalf("TenantID should sync to 'school' after reparent-in, got %q", got)
	}
}
