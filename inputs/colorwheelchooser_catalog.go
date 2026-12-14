package inputs

import (
	"image/color"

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
		Fields: []catalog.FieldSpec{
			{
				Name: "Color", Label: "Color", Type: catalog.FieldString, Default: initialPickerColor(),
				Doc: "The picked colour as a literal color.RGBA.",
				Get: func(w core.Widget) any { return w.(*ColorWheelChooser).Color() },
				Set: func(w core.Widget, v any) { w.(*ColorWheelChooser).SetColor(v.(color.RGBA)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ShowAlpha", Label: "Show alpha", Type: catalog.FieldBool, Default: true,
				Doc: "Shows the alpha caption and track.",
				Get: func(w core.Widget) any { return w.(*ColorWheelChooser).ShowAlpha },
				Set: func(w core.Widget, v any) { x := w.(*ColorWheelChooser); x.ShowAlpha = v.(bool); x.Repaint() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ColorWheelChooser",
		Name:            "Default",
		Summary:         "Wheel plus alpha track, H/S/L inputs and hex field; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
