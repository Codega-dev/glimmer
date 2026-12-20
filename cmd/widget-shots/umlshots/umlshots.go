package umlshots

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/uml"
)

// Shot is one Figure specimen.
type Shot struct {
	Name string
	W, H int
	Desc string
	Make func() core.Widget
}

// figure is a Figure-variant diagram arranged in dir by Diagram.Arrange, which
// leaves room between the boxes for their markers and labels.
func figure(dir graphs.ArrangeDirection, build func(d *uml.Diagram)) core.Widget {
	d := uml.NewDiagram("fig")
	if err := catalog.ApplyVariant(d, "Diagram", "Figure"); err != nil {
		panic(err)
	}
	build(d)
	d.Arrange(dir)
	return d
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// All returns every Figure shot in stable order.
func All() []Shot {
	return []Shot{
		{
			Name: "uml-figure-classes", W: 600, H: 650,
			Desc: "A read-only class diagram: stereotype, abstract (italic) and static (underlined) members, members with no visibility mark, every method shown, inheritance and a labelled composition with cardinalities.",
			Make: func() core.Widget {
				return figure(graphs.ArrangeBT, func(d *uml.Diagram) {
					must(d.AddClass(uml.ClassNode{
						NodeID: "Shape", Name: "Shape", Stereotype: "<<abstract>>",
						Fields: []uml.Field{
							{Visibility: uml.VisProtected, Name: "color", Type: "string"},
							{Visibility: uml.VisPrivate, Name: "count", Type: "int", Classifier: uml.ClassifierStatic},
						},
						Methods: []uml.Method{
							{Visibility: uml.VisPublic, Name: "area", ReturnType: "float", Classifier: uml.ClassifierAbstract},
							{Visibility: uml.VisPublic, Name: "describe", ReturnType: "string"},
							{Visibility: uml.VisPublic, Name: "total", ReturnType: "int", Classifier: uml.ClassifierStatic},
						},
					}))
					must(d.AddClass(uml.ClassNode{
						NodeID: "Circle", Name: "Circle",
						Fields:  []uml.Field{{Visibility: uml.VisNone, Name: "double radius"}},
						Methods: []uml.Method{{Visibility: uml.VisNone, Text: "area() double"}},
					}))
					must(d.AddClass(uml.ClassNode{
						NodeID: "Square", Name: "Square",
						Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "side", Type: "float"}},
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "area", ReturnType: "float"}},
					}))
					must(d.AddClass(uml.ClassNode{
						NodeID: "Canvas", Name: "Canvas",
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "draw", Params: []uml.Field{{Name: "c", Type: "Circle"}}}},
					}))
					must(d.AddRelation(uml.Relation{From: "Circle", To: "Shape", ToEnd: uml.EndInheritance}))
					must(d.AddRelation(uml.Relation{From: "Square", To: "Shape", ToEnd: uml.EndInheritance}))
					must(d.AddRelation(uml.Relation{
						From: "Canvas", To: "Circle", FromEnd: uml.EndComposition,
						FromCardinality: "1", ToCardinality: "0..*", Label: "holds",
					}))
				})
			},
		},
		{
			Name: "uml-figure-notes", W: 860, H: 260,
			Desc: "A package with an aggregation and cardinalities, a note tied to a class by a dashed line, and a lollipop interface.",
			Make: func() core.Widget {
				return figure(graphs.ArrangeLR, func(d *uml.Diagram) {
					must(d.AddPackage(uml.Package{NodeID: "billing", Name: "billing"}))
					must(d.AddClass(uml.ClassNode{
						NodeID: "Invoice", Name: "Invoice", TenantID: "billing",
						Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "total", Type: "Money"}},
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "pay"}},
					}))
					must(d.AddClass(uml.ClassNode{
						NodeID: "Line", Name: "Line", TenantID: "billing",
						Fields: []uml.Field{{Visibility: uml.VisPrivate, Name: "qty", Type: "int"}},
					}))
					must(d.AddClass(uml.ClassNode{NodeID: "Payable", Name: "Payable", Stereotype: "<<interface>>"}))
					must(d.AddClass(uml.ClassNode{NodeID: "Ledger", Name: "Ledger"}))
					must(d.AddNote(uml.Note{NodeID: "n1", Text: "Totals include tax.\nRounded per line."}))
					must(d.AddNoteLink("n1", "Invoice"))
					must(d.AddRelation(uml.Relation{From: "Invoice", To: "Line", FromEnd: uml.EndAggregation, FromCardinality: "1", ToCardinality: "1..*"}))
					must(d.AddRelation(uml.Relation{From: "Payable", To: "Ledger", FromEnd: uml.EndLollipop, Label: "posts"}))
				})
			},
		},
		{
			Name: "uml-figure-dense", W: 900, H: 960,
			Desc: "A denser diagram, as a real one is: eight classes in two packages and a note, with association, composition, dependency, realization, aggregation and a lollipop interface, and cardinalities and labels on several.",
			Make: func() core.Widget {
				return figure(graphs.ArrangeTB, func(d *uml.Diagram) {
					must(d.AddPackage(uml.Package{NodeID: "domain", Name: "domain"}))
					must(d.AddPackage(uml.Package{NodeID: "billing", Name: "billing"}))
					must(d.AddClass(uml.ClassNode{NodeID: "Customer", Name: "Customer", TenantID: "domain",
						Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "name", Type: "string"}},
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "rename", Params: []uml.Field{{Name: "n", Type: "string"}}}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Order", Name: "Order", TenantID: "domain",
						Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "placed", Type: "Date"}, {Visibility: uml.VisPrivate, Name: "count", Type: "int", Classifier: uml.ClassifierStatic}},
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "total", ReturnType: "Money"}, {Visibility: uml.VisPublic, Name: "cancel", Classifier: uml.ClassifierAbstract}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Line", Name: "Line", TenantID: "domain",
						Fields: []uml.Field{{Visibility: uml.VisPrivate, Name: "qty", Type: "int"}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Invoice", Name: "Invoice", TenantID: "billing",
						Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "due", Type: "Date"}},
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "pay"}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Payment", Name: "Payment", TenantID: "billing",
						Fields: []uml.Field{{Visibility: uml.VisPrivate, Name: "amount", Type: "Money"}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Payable", Name: "Payable", Stereotype: "<<interface>>",
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "settle", Classifier: uml.ClassifierAbstract}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Notifier", Name: "Notifier",
						Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "send"}}}))
					must(d.AddClass(uml.ClassNode{NodeID: "Ledger", Name: "Ledger",
						Fields: []uml.Field{{Visibility: uml.VisPrivate, Name: "entries", Type: "int"}}}))
					must(d.AddNote(uml.Note{NodeID: "n1", Text: "An order is never\nchanged once paid."}))
					must(d.AddNoteLink("n1", "Order"))
					must(d.AddRelation(uml.Relation{From: "Order", To: "Customer", ToEnd: uml.EndArrow, FromCardinality: "0..*", ToCardinality: "1", Label: "placed by"}))
					must(d.AddRelation(uml.Relation{From: "Order", To: "Line", FromEnd: uml.EndComposition, FromCardinality: "1", ToCardinality: "1..*"}))
					must(d.AddRelation(uml.Relation{From: "Invoice", To: "Order", ToEnd: uml.EndArrow, Dashed: true, Label: "bills"}))
					must(d.AddRelation(uml.Relation{From: "Invoice", To: "Payment", FromEnd: uml.EndAggregation, FromCardinality: "1", ToCardinality: "0..*"}))
					must(d.AddRelation(uml.Relation{From: "Invoice", To: "Payable", ToEnd: uml.EndInheritance, Dashed: true}))
					must(d.AddRelation(uml.Relation{From: "Notifier", To: "Order", ToEnd: uml.EndArrow, Dashed: true, Label: "watches"}))
					must(d.AddRelation(uml.Relation{From: "Payable", To: "Ledger", FromEnd: uml.EndLollipop, Label: "posts"}))
				})
			},
		},
		{
			Name: "uml-figure-fit", W: 440, H: 200,
			Desc: "A diagram wider than the embed is scaled down to fit and shown at full height, as the graph Figure does.",
			Make: func() core.Widget {
				return figure(graphs.ArrangeLR, func(d *uml.Diagram) {
					prev := ""
					for _, n := range []string{"Request", "Router", "Handler", "Store"} {
						must(d.AddClass(uml.ClassNode{
							NodeID: n, Name: n,
							Fields:  []uml.Field{{Visibility: uml.VisPrivate, Name: "id", Type: "string"}},
							Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "run", ReturnType: "error"}},
						}))
						if prev != "" {
							must(d.AddRelation(uml.Relation{From: prev, To: n, ToEnd: uml.EndArrow}))
						}
						prev = n
					}
				})
			},
		},
	}
}

func init() {
	for _, s := range All() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget { return s.Make() })
	}
}
