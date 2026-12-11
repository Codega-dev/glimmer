package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "FAB",
		Summary:     "Floating action button — circular or Extended (pill) primary-action affordance.",
		Category:    "inputs",
		Constructor: "NewFAB",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewFAB(id, "add") },
		Fields: []catalog.FieldSpec{
			{
				Name: "Label", Label: "Extended label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FAB).ExtendedLabel() },
				Set: func(w core.Widget, v any) { w.(*FAB).SetLabel(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "FABVariant", Label: "Variant", Type: catalog.FieldEnum, Default: theme.FABSurface,
				Options: fabVariantOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).FABVariant },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetFABVariant(v.(theme.FABVariant)) },
			},
			{
				Name: "FABSize", Label: "Size", Type: catalog.FieldEnum, Default: theme.FABSizeMedium,
				Options: fabSizeOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).FABSize },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetFABSize(v.(theme.FABSize)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effFill() },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.Fill = v.(theme.ColorValue); f.invalidateStyleCache() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effText() },
				Set: func(w core.Widget, v any) {
					f := w.(*FAB)
					f.TextColor = v.(theme.ColorValue)
					f.invalidateStyleCache()
				},
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effElevation() },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.Elevation = v.(theme.DimValue); f.invalidateStyleCache() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Small",
		Summary:         "Compact circular FAB for dense layouts; pins FABSize to Small.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeSmall}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Standard",
		Summary:         "Regular circular FAB, the primary-action default; pins FABSize to Medium.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeMedium}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Large",
		Summary:         "Prominent circular FAB for a lone hero action; pins FABSize to Large.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeLarge}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Extended",
		Summary:         "Pill FAB with a text label beside the icon once Label is set; sits at the Medium size.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeMedium}},
		InspectorFields: []string{"Label", "FABVariant", "Fill", "TextColor", "Elevation"},
	})
}
