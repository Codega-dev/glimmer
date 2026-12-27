package uml

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Diagram",
		Summary:     "UML class diagram canvas.",
		Category:    "display",
		Constructor: "NewDiagram",
		Qualifier:   "uml",
		// A Diagram renders class/association records through a typed
		// mapping — routed to the diagram flow, never the columns flow.
		DataShape: catalog.DataShapeDiagram,
		GoType:    "*uml.Diagram",
		New:       func(id string) core.Widget { return NewDiagram(id) },
		Example: func(w core.Widget) {
			d := w.(*Diagram)
			if !d.ReadOnly || len(d.Graph().Nodes()) > 0 {
				return
			}
			_ = d.AddClass(ClassNode{
				NodeID: "Animal", Name: "Animal",
				Fields:  []Field{{Visibility: VisProtected, Name: "name", Type: "string"}},
				Methods: []Method{{Visibility: VisPublic, Name: "speak", Classifier: ClassifierAbstract}},
			})
			_ = d.AddClass(ClassNode{
				NodeID: "Dog", Name: "Dog",
				Methods: []Method{{Visibility: VisPublic, Name: "speak"}},
			})
			d.Graph().Node("Dog").X, d.Graph().Node("Dog").Y = 190, 0
			_ = d.AddRelation(Relation{From: "Dog", To: "Animal", ToEnd: EndInheritance})
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ShowGrid", Label: "Show grid", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Diagram).ShowGrid },
				Set: func(w core.Widget, v any) { w.(*Diagram).ShowGrid = v.(bool) },
			},
			{
				Name: "ReadOnly", Label: "Read only", Type: catalog.FieldBool, Default: false,
				Doc: "A figure: fits the width it is given, shows every method, and has no add button, drop target, selection, drag or wheel zoom; the page scrolls over it.",
				Get: func(w core.Widget) any { return w.(*Diagram).ReadOnly },
				Set: func(w core.Widget, v any) { w.(*Diagram).SetReadOnly(v.(bool)) },
			},
		},
		// GridSpacing and EdgeLabelsOnHover live on the Graph the diagram wraps;
		// the specs reach it through Graph() so a variant can pin them.
		Style: []catalog.FieldSpec{
			{
				Name: "GridSpacing", Label: "Grid spacing", Type: catalog.FieldInt, Default: 50,
				Doc: "World-space distance between grid lines; the grid scales with zoom.",
				Get: func(w core.Widget) any { return w.(*Diagram).Graph().GridSpacing },
				Set: func(w core.Widget, v any) { d := w.(*Diagram); d.Graph().GridSpacing = v.(int); d.Repaint() },
			},
			{
				Name: "EdgeLabelsOnHover", Label: "Labels on hover", Type: catalog.FieldBool, Default: false,
				Doc: "Hides relationship labels until the pointer is over their edge, which keeps a dense diagram legible.",
				Get: func(w core.Widget) any { return w.(*Diagram).Graph().EdgeLabelsOnHover },
				Set: func(w core.Widget, v any) { d := w.(*Diagram); d.Graph().EdgeLabelsOnHover = v.(bool); d.Repaint() },
			},
		},
	})
}
