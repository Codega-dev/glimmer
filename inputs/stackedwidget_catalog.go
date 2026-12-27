package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "StackedWidget",
		Summary:         "Single-active-page stack (Qt's QStackedWidget). TabView composes one internally.",
		Category:        "containers",
		Constructor:     "NewStackedWidget",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "PageChanged", ParamType: "int"}},
		Methods:         []catalog.MethodEntry{{Name: "Select", ParamTypes: []string{"int"}, Doc: "Shows the page at the given index."}},
		New:             func(id string) core.Widget { return NewStackedWidget(id) },
		Example: func(w core.Widget) {
			sw := w.(*StackedWidget)
			if sw.Count() > 0 {
				return
			}
			sw.AddPage(NewLabel(sw.ID()+"-page", "Page one"))
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Active", Label: "Active page index", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*StackedWidget).Active },
				Set: func(w core.Widget, v any) { w.(*StackedWidget).Active = v.(int) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "StackedWidget",
		Name:            "Default",
		Summary:         "One page visible at a time; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
