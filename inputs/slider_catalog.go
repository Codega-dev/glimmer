package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Slider",
		Summary:     "Single or range value slider.",
		Category:    "inputs",
		Constructor: "NewSlider",
		Qualifier:   "inputs",
		// A record field positions the handle — a numeric record column shown
		// as a slider.
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "float64", Setter: "SetValue", Property: "Value",
		}},
		Signals: []catalog.SignalEntry{{Name: "Changed", ParamType: "float64"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "float64",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "float64",
		}},
		New: func(id string) core.Widget { return NewSlider(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Value", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Slider).Value() },
				Set: func(w core.Widget, v any) { w.(*Slider).SetValue(v.(float64)) },
			},
			{
				Name: "Value2", Label: "Upper value", Type: catalog.FieldFloat, Default: 1.0,
				Doc: "The upper handle of a Range slider.",
				Get: func(w core.Widget) any { return w.(*Slider).Value2() },
				Set: func(w core.Widget, v any) { w.(*Slider).SetValue2(v.(float64)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Min", Label: "Min", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Slider).Min },
				Set: func(w core.Widget, v any) { w.(*Slider).Min = v.(float64) },
			},
			{
				Name: "Max", Label: "Max", Type: catalog.FieldFloat, Default: 1.0,
				Get: func(w core.Widget) any { return w.(*Slider).Max },
				Set: func(w core.Widget, v any) { w.(*Slider).Max = v.(float64) },
			},
			{
				Name: "Step", Label: "Step", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Slider).Step },
				Set: func(w core.Widget, v any) { w.(*Slider).Step = v.(float64) },
			},
			{
				Name: "Orientation", Label: "Orientation", Type: catalog.FieldEnum,
				Default: SliderHorizontal,
				Options: sliderOrientationOptions,
				Get:     func(w core.Widget) any { return w.(*Slider).Orientation },
				Set:     func(w core.Widget, v any) { w.(*Slider).Orientation = v.(SliderOrientation) },
			},
			{
				Name: "Range", Label: "Range mode", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Slider).Range },
				Set: func(w core.Widget, v any) { w.(*Slider).Range = v.(bool) },
			},
			{
				Name: "Track", Label: "Track", Type: catalog.FieldEnum, Default: SliderTrackNormal,
				Options: sliderTrackOptions,
				Get:     func(w core.Widget) any { return w.(*Slider).Track },
				Set:     func(w core.Widget, v any) { w.(*Slider).Track = v.(SliderTrackVariant); w.(*Slider).Repaint() },
			},
			{
				Name: "MarksAuto", Label: "Auto marks", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Slider).MarksAuto },
				Set: func(w core.Widget, v any) { w.(*Slider).MarksAuto = v.(bool); w.(*Slider).Repaint() },
			},
			{
				Name: "ValueLabel", Label: "Value label", Type: catalog.FieldEnum, Default: SliderValueLabelOff,
				Options: sliderValueLabelOptions,
				Get:     func(w core.Widget) any { return w.(*Slider).ValueLabelDisplay },
				Set: func(w core.Widget, v any) {
					w.(*Slider).ValueLabelDisplay = v.(SliderValueLabelDisplay)
					w.(*Slider).Repaint()
				},
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Slider).Enabled },
				Set: func(w core.Widget, v any) { w.(*Slider).SetEnabled(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "TrackColor", Label: "Track color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Slider).effTrackColor() },
				Set: func(w core.Widget, v any) { w.(*Slider).TrackColor = v.(theme.ColorValue) },
			},
			{
				Name: "HandleColor", Label: "Handle color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Slider).effHandleColor() },
				Set: func(w core.Widget, v any) { w.(*Slider).HandleColor = v.(theme.ColorValue) },
			},
			{
				Name: "HandleUnits", Label: "Handle units", Type: catalog.FieldFloat, Default: 5.0,
				Doc: "Handle diameter as a multiple of the theme's spacing base unit.",
				Get: func(w core.Widget) any { return w.(*Slider).HandleUnits },
				Set: func(w core.Widget, v any) { w.(*Slider).HandleUnits = v.(float64); w.(*Slider).Repaint() },
			},
			{
				Name: "TrackUnits", Label: "Track units", Type: catalog.FieldFloat, Default: 1.0,
				Doc: "Track thickness as a multiple of the theme's spacing base unit.",
				Get: func(w core.Widget) any { return w.(*Slider).TrackUnits },
				Set: func(w core.Widget, v any) { w.(*Slider).TrackUnits = v.(float64); w.(*Slider).Repaint() },
			},
		},
	})

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Slider",
		Name:            "Continuous",
		Summary:         "Free-moving handle with no steps or tick marks; pins Step to 0 and MarksAuto off.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Step", Value: 0.0}, {Field: "MarksAuto", Value: false}},
		InspectorFields: []string{"TrackColor", "HandleColor", "TrackUnits", "HandleUnits"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Slider",
		Name:            "Discrete",
		Summary:         "Handle snaps to ten steps across the range with auto tick marks; pins Step to 0.1 and MarksAuto on.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Step", Value: 0.1}, {Field: "MarksAuto", Value: true}},
		InspectorFields: []string{"Step", "ValueLabel", "TrackColor", "HandleColor", "TrackUnits", "HandleUnits"},
	})
}
