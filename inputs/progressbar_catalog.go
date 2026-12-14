package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "ProgressBar",
		Summary:     "Progress indicator — linear bar or circular ring (determinate or indeterminate).",
		Category:    "display",
		Constructor: "NewProgressBar",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewProgressBar(id) },
		// A numeric record field (0..1) drives the determinate progress.
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "float64", Setter: "SetValue", Property: "Value",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetValue", ParamTypes: []string{"float64"}, Doc: "Sets the determinate progress (0–1)."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Value", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*ProgressBar).Value },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Value = v.(float64) },
			},
			{
				Name: "ValueBuffer", Label: "Buffer value", Type: catalog.FieldFloat, Default: 0.0,
				Doc: "Linear buffered mode: how far the buffer segment reaches, 0 to 1.",
				Get: func(w core.Widget) any { return w.(*ProgressBar).ValueBuffer },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).ValueBuffer = v.(float64) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Tone", Type: catalog.FieldEnum, Default: ProgressDefault,
				Doc:     "Fill tone: Primary by default, or the Error, Warning, Success or Info token.",
				Options: progressVariantOptions,
				Get:     func(w core.Widget) any { return w.(*ProgressBar).Variant },
				Set:     func(w core.Widget, v any) { w.(*ProgressBar).Variant = v.(ProgressVariant) },
			},
			{
				Name: "Buffered", Label: "Buffered", Type: catalog.FieldBool, Default: false,
				Doc: "Linear only: draw a paler buffer segment up to ValueBuffer behind the fill.",
				Get: func(w core.Widget) any { return w.(*ProgressBar).Buffered },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Buffered = v.(bool) },
			},
			{
				Name: "Form", Label: "Shape", Type: catalog.FieldEnum, Default: ProgressLinear,
				Options: progressShapeOptions,
				Get:     func(w core.Widget) any { return w.(*ProgressBar).Form },
				Set:     func(w core.Widget, v any) { p := w.(*ProgressBar); p.Form = v.(ProgressShape); p.Repaint() },
			},
			{
				Name: "Indeterminate", Label: "Indeterminate", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*ProgressBar).Indeterminate },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Indeterminate = v.(bool) },
			},
			{
				Name: "Rounded", Label: "Rounded caps", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*ProgressBar).Rounded },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Rounded = v.(bool) },
			},
			{
				Name: "BarHeight", Label: "Bar height", Type: catalog.FieldInt, Default: 4,
				Doc: "Linear track height in pixels.",
				Get: func(w core.Widget) any { return w.(*ProgressBar).BarHeight },
				Set: func(w core.Widget, v any) { x := w.(*ProgressBar); x.BarHeight = v.(int); x.Repaint() },
			},
			{
				Name: "Color", Label: "Color", Type: catalog.FieldString, Default: color.RGBA{},
				Doc: "Literal fill colour overriding the variant when its alpha is non-zero.",
				Get: func(w core.Widget) any { return w.(*ProgressBar).Color },
				Set: func(w core.Widget, v any) { x := w.(*ProgressBar); x.Color = v.(color.RGBA); x.RepaintSelf() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "TrackColor", Label: "Track color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ProgressBar).effTrackColor() },
				Set: func(w core.Widget, v any) {
					p := w.(*ProgressBar)
					p.TrackColor = v.(theme.ColorValue)
					p.RepaintSelf()
				},
			},
			{
				Name: "Size", Label: "Diameter", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*ProgressBar).Size },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Size = v.(int) },
			},
			{
				Name: "Thickness", Label: "Thickness", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*ProgressBar).Thickness },
				Set: func(w core.Widget, v any) { w.(*ProgressBar).Thickness = v.(int) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ProgressBar",
		Name:            "Linear",
		Summary:         "Determinate horizontal bar filling left to right; pins Form to Linear and Indeterminate off.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Form", Value: ProgressLinear}, {Field: "Indeterminate", Value: false}},
		InspectorFields: []string{"Variant", "Buffered", "TrackColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ProgressBar",
		Name:            "Indeterminate",
		Summary:         "Looping bar for work of unknown length; pins Form to Linear and Indeterminate on.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Form", Value: ProgressLinear}, {Field: "Indeterminate", Value: true}},
		InspectorFields: []string{"Variant", "TrackColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ProgressBar",
		Name:            "Circular",
		Summary:         "Ring spinner or determinate arc; pins Form to Circular.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Form", Value: ProgressCircular}},
		InspectorFields: []string{"Variant", "Rounded", "TrackColor", "Size", "Thickness"},
	})
}
