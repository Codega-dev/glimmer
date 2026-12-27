package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/selection"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	ol := optionListFields(func(w core.Widget) *SelectableList { return w.(*SelectableList) }, NewSelectableList("", nil))
	catalog.Register(catalog.Widget{
		Name:        "SelectableList",
		Summary:     "Single/multi-select option list; the base Checkbox and RadioButton compose.",
		Category:    "inputs",
		Constructor: "NewSelectableList",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewSelectableList(id, nil) },
		Starter: catalog.Starter{Fields: []catalog.FieldOverride{
			{Field: "Options", Value: []string{"Option one", "Option two", "Option three"}},
		}},
		Fields: []catalog.FieldSpec{
			{
				Name: "Options", Label: "Options", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*SelectableList).Options },
				Set: func(w core.Widget, v any) { w.(*SelectableList).SetOptions(v.([]string)) },
			},
			ol["Descriptions"],
			ol["Trailing"],
			ol["OptionIcons"],
			ol["SelectedIndex"],
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Indicator", Label: "Indicator", Type: catalog.FieldEnum, Default: SelectableIndicatorBox,
				Doc: "Leading glyph per option: checkbox box, radio ring or card tile.",
				Options: []catalog.FieldOption{
					{Value: SelectableIndicatorBox, Label: "Box"},
					{Value: SelectableIndicatorRing, Label: "Ring"},
					{Value: SelectableIndicatorCard, Label: "Card"},
				},
				Get: func(w core.Widget) any { return w.(*SelectableList).Indicator },
				Set: func(w core.Widget, v any) {
					s := w.(*SelectableList)
					s.Indicator = v.(SelectableIndicator)
					s.Repaint()
				},
			},
			{
				Name: "Mode", Label: "Selection mode", Type: catalog.FieldEnum, Default: selection.Single,
				Options: []catalog.FieldOption{
					{Value: selection.Single, Label: "Single"},
					{Value: selection.Multi, Label: "Multi"},
					{Value: selection.None, Label: "None"},
				},
				Get: func(w core.Widget) any { return w.(*SelectableList).Mode },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.Mode = v.(selection.Mode); s.Repaint() },
			},
			{
				Name: "Orientation", Label: "Orientation", Type: catalog.FieldEnum, Default: SelectableOrientationVertical,
				Options: []catalog.FieldOption{
					{Value: SelectableOrientationVertical, Label: "Vertical"},
					{Value: SelectableOrientationHorizontal, Label: "Horizontal"},
				},
				Get: func(w core.Widget) any { return w.(*SelectableList).Orientation },
				Set: func(w core.Widget, v any) {
					s := w.(*SelectableList)
					s.Orientation = v.(SelectableOrientation)
					s.Repaint()
				},
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum, Default: SelectableSizeMedium,
				Options: []catalog.FieldOption{
					{Value: SelectableSizeMedium, Label: "Medium"},
					{Value: SelectableSizeSmall, Label: "Small"},
				},
				Get: func(w core.Widget) any { return w.(*SelectableList).Size },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.Size = v.(SelectableSize); s.Repaint() },
			},
			{
				Name: "Color", Label: "Color", Type: catalog.FieldEnum, Default: WidgetColorPrimary,
				Options: widgetColorOptions,
				Get:     func(w core.Widget) any { return w.(*SelectableList).Color },
				Set:     func(w core.Widget, v any) { s := w.(*SelectableList); s.Color = v.(WidgetColor); s.Repaint() },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*SelectableList).Enabled },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.Enabled = v.(bool); s.Repaint() },
			},
			{
				Name: "StrikeOnComplete", Label: "Strike when checked", Type: catalog.FieldBool, Default: false,
				Doc: "Render a checked option's label struck-through and dimmed (the completed-task treatment).",
				Get: func(w core.Widget) any { return w.(*SelectableList).StrikeOnComplete },
				Set: func(w core.Widget, v any) { w.(*SelectableList).SetStrikeOnComplete(v.(bool)) },
			},
			ol["RequireSelection"],
			ol["ContentInsetX"],
		},
		Style: []catalog.FieldSpec{
			{
				Name: "RowHeightMult", Label: "Row height", Type: catalog.FieldFloat, Default: 0.0,
				Doc: "Option row height as a multiple of the theme's spacing base unit; 0 keeps the indicator and size default.",
				Get: func(w core.Widget) any { return w.(*SelectableList).RowHeightMult },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.RowHeightMult = v.(float64); s.Repaint() },
			},
			{
				Name: "OptionSpacingMult", Label: "Option spacing", Type: catalog.FieldFloat, Default: 1.0,
				Doc: "Gap between options as a multiple of the theme's spacing base unit; 1 is 4px at the default grid.",
				Get: func(w core.Widget) any { return w.(*SelectableList).OptionSpacingMult },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.OptionSpacingMult = v.(float64); s.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*SelectableList).effTextColor() },
				Set: func(w core.Widget, v any) { s := w.(*SelectableList); s.TextColor = v.(theme.ColorValue); s.Repaint() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "SelectableList",
		Name:            "Checklist",
		Summary:         "Independent checkbox rows; pins Indicator to Box and Mode to Multi.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Indicator", Value: SelectableIndicatorBox}, {Field: "Mode", Value: selection.Multi}, {Field: "Orientation", Value: SelectableOrientationVertical}},
		InspectorFields: []string{"Options", "Size", "Color", "Enabled", "TextColor", "StrikeOnComplete", "RowHeightMult", "OptionSpacingMult"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "SelectableList",
		Name:            "Radios",
		Summary:         "Mutually exclusive radio rows; pins Indicator to Ring and Mode to Single.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Indicator", Value: SelectableIndicatorRing}, {Field: "Mode", Value: selection.Single}, {Field: "Orientation", Value: SelectableOrientationVertical}},
		InspectorFields: []string{"Options", "Size", "Color", "Enabled", "TextColor", "RowHeightMult", "OptionSpacingMult"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "SelectableList",
		Name:            "Cards",
		Summary:         "Full-width outlined tiles, radio-card style; pins Indicator to Card and Mode to Single.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Indicator", Value: SelectableIndicatorCard}, {Field: "Mode", Value: selection.Single}, {Field: "Orientation", Value: SelectableOrientationVertical}},
		InspectorFields: []string{"Options", "Size", "Color", "Enabled", "TextColor", "RowHeightMult", "OptionSpacingMult"},
	})
}
