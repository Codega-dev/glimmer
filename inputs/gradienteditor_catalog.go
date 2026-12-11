package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "GradientEditor",
		Summary:     "Linear gradient editor: Start/End swatches + direction toggle + preview.",
		Category:    "inputs",
		Constructor: "NewGradientEditor",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Changed", ParamType: "render.Gradient"}},
		New:         func(id string) core.Widget { return NewGradientEditor(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "GradientEditor",
		Name:            "Default",
		Summary:         "Start and end swatches with a direction toggle and preview; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
