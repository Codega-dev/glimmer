package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:         "ColorWheel",
		Summary:      "HSL color selection surface: full 360° hue ring around a saturation/lightness triangle. Subscribe to Changed (RGBA) or HSLAChanged (HSLA).",
		Category:     "inputs",
		Constructor:  "NewColorWheel",
		Qualifier:    "inputs",
		DisplayTypes: []string{"color.RGBA"},
		Signals: []catalog.SignalEntry{
			{Name: "Changed", ParamType: "color.RGBA"},
			{Name: "HSLAChanged", ParamType: "HSLA"},
			{Name: "RChanged", ParamType: "float64"},
			{Name: "GChanged", ParamType: "float64"},
			{Name: "BChanged", ParamType: "float64"},
			{Name: "AChanged", ParamType: "float64"},
			{Name: "HChanged", ParamType: "float64"},
			{Name: "SChanged", ParamType: "float64"},
			{Name: "LChanged", ParamType: "float64"},
		},
		// Per-channel setters so a numeric/slider input's Changed signal can be
		// wired back into one channel of the wheel.
		Methods: []catalog.MethodEntry{
			{Name: "SetR", ParamTypes: []string{"float64"}, Doc: "Sets the red channel (0–255)."},
			{Name: "SetG", ParamTypes: []string{"float64"}, Doc: "Sets the green channel (0–255)."},
			{Name: "SetB", ParamTypes: []string{"float64"}, Doc: "Sets the blue channel (0–255)."},
			{Name: "SetA", ParamTypes: []string{"float64"}, Doc: "Sets the alpha channel (0–255)."},
			{Name: "SetH", ParamTypes: []string{"float64"}, Doc: "Sets the hue in degrees, keeping saturation and lightness."},
			{Name: "SetS", ParamTypes: []string{"float64"}, Doc: "Sets the saturation percentage."},
			{Name: "SetL", ParamTypes: []string{"float64"}, Doc: "Sets the lightness percentage."},
		},
		Outputs: []catalog.BindOutput{{
			Field: "rgba", Type: "color.RGBA",
			Accessor: "Color", Subscribe: "SubscribeChanged", EventArg: "color.RGBA",
		}},
		New: func(id string) core.Widget { return NewColorWheel(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ColorWheel",
		Name:            "Default",
		Summary:         "Hue ring around a saturation and lightness triangle; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
