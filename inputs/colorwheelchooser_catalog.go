package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:         "ColorWheelChooser",
		Summary:      "HSL color picker surface: a ColorWheel plus a labelled alpha track, H/S/L inputs and a hex field.",
		Category:     "inputs",
		Constructor:  "NewColorWheelChooser",
		Qualifier:    "inputs",
		DisplayTypes: []string{"color.RGBA"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "color.RGBA"}},
		New:          func(id string) core.Widget { return NewColorWheelChooser(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ColorWheelChooser",
		Name:            "Default",
		Summary:         "Wheel plus alpha track, H/S/L inputs and hex field; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
