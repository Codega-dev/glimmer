package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/selection"
)

// Option lists shared by the SelectableList family's enum FieldSpecs.
var (
	selectableIndicatorOptions = []catalog.FieldOption{
		{Value: SelectableIndicatorBox, Label: "Box"},
		{Value: SelectableIndicatorRing, Label: "Ring"},
		{Value: SelectableIndicatorCard, Label: "Card"},
	}
	selectionModeOptions = []catalog.FieldOption{
		{Value: selection.Single, Label: "Single"},
		{Value: selection.Multi, Label: "Multi"},
		{Value: selection.None, Label: "None"},
	}
	selectableOrientationOptions = []catalog.FieldOption{
		{Value: SelectableOrientationVertical, Label: "Vertical"},
		{Value: SelectableOrientationHorizontal, Label: "Horizontal"},
	}
)

// optionListFields returns the FieldSpecs the SelectableList family
// (SelectableList, Checkbox, RadioButton) shares, keyed by Name. list
// resolves the embedded SelectableList from the registered widget; def is
// the widget's freshly constructed list, so each Default is what that
// widget's constructor produces. Each registration picks the names its
// widget's catalog lacks, in the list (Fields / Features / Style) the
// comment beside it names.
func optionListFields(list func(core.Widget) *SelectableList, def *SelectableList) map[string]catalog.FieldSpec {
	specs := []catalog.FieldSpec{
		// Fields: per-option content and the saved selection seed.
		{
			Name: "Descriptions", Label: "Descriptions", Type: catalog.FieldString, Default: []string(nil),
			Doc: "Secondary line under each card tile's title, index-aligned with Options.",
			Get: func(w core.Widget) any { return list(w).Descriptions },
			Set: func(w core.Widget, v any) { s := list(w); s.Descriptions = v.([]string); s.Repaint() },
		},
		{
			Name: "Trailing", Label: "Trailing", Type: catalog.FieldString, Default: []string(nil),
			Doc: "Right-aligned value on each card tile (e.g. a price), index-aligned with Options.",
			Get: func(w core.Widget) any { return list(w).Trailing },
			Set: func(w core.Widget, v any) { s := list(w); s.Trailing = v.([]string); s.Repaint() },
		},
		{
			Name: "OptionIcons", Label: "Option icons", Type: catalog.FieldString, Default: []string(nil),
			Doc: "Leading icon name on each card tile's title line, index-aligned with Options.",
			Get: func(w core.Widget) any { return list(w).OptionIcons },
			Set: func(w core.Widget, v any) { s := list(w); s.OptionIcons = v.([]string); s.Repaint() },
		},
		{
			Name: "SelectedIndex", Label: "Selected index", Type: catalog.FieldInt, Default: def.SelectedIndex,
			Doc: "Index of the single-select choice; -1 selects nothing.",
			Get: func(w core.Widget) any { return list(w).SelectedIndex },
			Set: func(w core.Widget, v any) { s := list(w); s.SelectedIndex = v.(int); s.Repaint() },
		},
		// Features: behaviour and shape.
		{
			Name: "Indicator", Label: "Indicator", Type: catalog.FieldEnum, Default: def.Indicator,
			Doc:     "Leading glyph per option: checkbox box, radio ring or card tile.",
			Options: selectableIndicatorOptions,
			Get:     func(w core.Widget) any { return list(w).Indicator },
			Set:     func(w core.Widget, v any) { s := list(w); s.Indicator = v.(SelectableIndicator); s.Repaint() },
		},
		{
			Name: "Mode", Label: "Selection mode", Type: catalog.FieldEnum, Default: def.Mode,
			Options: selectionModeOptions,
			Get:     func(w core.Widget) any { return list(w).Mode },
			Set:     func(w core.Widget, v any) { s := list(w); s.Mode = v.(selection.Mode); s.Repaint() },
		},
		{
			Name: "Orientation", Label: "Orientation", Type: catalog.FieldEnum, Default: def.Orientation,
			Options: selectableOrientationOptions,
			Get:     func(w core.Widget) any { return list(w).Orientation },
			Set:     func(w core.Widget, v any) { s := list(w); s.Orientation = v.(SelectableOrientation); s.Repaint() },
		},
		{
			Name: "RequireSelection", Label: "Require selection", Type: catalog.FieldBool, Default: def.RequireSelection,
			Doc: "Single mode only: reclicking the chosen option keeps it instead of clearing the selection.",
			Get: func(w core.Widget) any { return list(w).RequireSelection },
			Set: func(w core.Widget, v any) { list(w).RequireSelection = v.(bool) },
		},
		{
			Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: def.Enabled,
			Get: func(w core.Widget) any { return list(w).Enabled },
			Set: func(w core.Widget, v any) { list(w).SetEnabled(v.(bool)) },
		},
		{
			Name: "StrikeOnComplete", Label: "Strike when checked", Type: catalog.FieldBool, Default: def.StrikeOnComplete,
			Doc: "Render a checked option's label struck-through and dimmed (the completed-task treatment).",
			Get: func(w core.Widget) any { return list(w).StrikeOnComplete },
			Set: func(w core.Widget, v any) { list(w).SetStrikeOnComplete(v.(bool)) },
		},
		{
			// A layout contract with the Tree, not paint: a Feature.
			Name: "ContentInsetX", Label: "Content inset", Type: catalog.FieldInt, Default: def.ContentInsetX,
			Doc: "Extra horizontal inset, in pixels, before the option indicators (aligns a Tree cell editor with its column padding).",
			Get: func(w core.Widget) any { return list(w).ContentInsetX },
			Set: func(w core.Widget, v any) { s := list(w); s.SetContentInsetX(v.(int)); s.Repaint() },
		},
		// Style: spacing.
		{
			Name: "RowHeightMult", Label: "Row height", Type: catalog.FieldFloat, Default: def.RowHeightMult,
			Doc: "Option row height as a multiple of the theme's spacing base unit; 0 keeps the indicator and size default.",
			Get: func(w core.Widget) any { return list(w).RowHeightMult },
			Set: func(w core.Widget, v any) { s := list(w); s.RowHeightMult = v.(float64); s.Repaint() },
		},
		{
			Name: "OptionSpacingMult", Label: "Option spacing", Type: catalog.FieldFloat, Default: def.OptionSpacingMult,
			Doc: "Gap between options as a multiple of the theme's spacing base unit; 1 is 4px at the default grid.",
			Get: func(w core.Widget) any { return list(w).OptionSpacingMult },
			Set: func(w core.Widget, v any) { s := list(w); s.OptionSpacingMult = v.(float64); s.Repaint() },
		},
	}
	out := make(map[string]catalog.FieldSpec, len(specs))
	for _, f := range specs {
		out[f.Name] = f
	}
	return out
}
