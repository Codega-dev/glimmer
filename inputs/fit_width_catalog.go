package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "FitWidth",
		Summary:         "Content made for a wider place, laid out at its own width and shown smaller.",
		Category:        "inputs",
		Constructor:     "NewFitWidth",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewFitWidth(id) },
		Example: func(w core.Widget) {
			f := w.(*FitWidth)
			if f.Content() != nil {
				return
			}
			b := NewButton(f.ID()+"-content", "Shown smaller, not folded")
			b.SetVariant(theme.ButtonFilled)
			f.AddChild(b)
			f.SetContentWidth(600)
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ContentWidth", Label: "Content width", Type: catalog.FieldInt, Default: 0,
				Doc: "The width that the content is made for (0 = any).",
				Get: func(w core.Widget) any { return w.(*FitWidth).ContentWidth() },
				Set: func(w core.Widget, v any) { w.(*FitWidth).SetContentWidth(v.(int)) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FitWidth",
		Name:            "Default",
		Summary:         "The content at its own width, scaled down to the room there is; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
