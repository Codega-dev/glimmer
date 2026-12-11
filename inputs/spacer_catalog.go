package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Spacer",
		Summary:     "Empty flex spacer — adapts to its parent layout's main axis (row or column).",
		Category:    "display",
		Constructor: "NewSpacer",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewSpacer(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Spacer",
		Name:            "Default",
		Summary:         "Invisible flexible gap that follows its parent layout's main axis; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
