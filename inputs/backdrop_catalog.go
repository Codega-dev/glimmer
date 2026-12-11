package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Backdrop",
		Summary:     "Translucent full-screen scrim. MUI Backdrop.",
		Category:    "display",
		Constructor: "NewBackdrop",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Clicked"}},
		New:         func(id string) core.Widget { return NewBackdrop(id) },
		Features: []catalog.FieldSpec{
			{Name: "Open", Label: "Open", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Backdrop).Open },
				Set: func(w core.Widget, v any) { w.(*Backdrop).Open = v.(bool) }},
			{Name: "Invisible", Label: "Invisible", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Backdrop).Invisible },
				Set: func(w core.Widget, v any) { w.(*Backdrop).Invisible = v.(bool) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Color", Label: "Scrim color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Backdrop).effColor() },
				Set: func(w core.Widget, v any) { b := w.(*Backdrop); b.Color = v.(theme.ColorValue); b.Repaint() }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Backdrop",
		Name:            "Dimmed",
		Summary:         "Translucent scrim that dims what is behind it; pins Invisible off.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Invisible", Value: false}},
		InspectorFields: []string{"Open", "Color"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Backdrop",
		Name:            "Invisible",
		Summary:         "Fully transparent click-catcher that still dismisses on outside click; pins Invisible on.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Invisible", Value: true}},
		InspectorFields: []string{"Open"},
	})
}
