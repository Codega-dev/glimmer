package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// comboFields returns FieldSpecs the ComboBox family (ComboBox, FontPicker)
// shares, keyed by Name. combo resolves the ComboBox from the registered
// widget; def is the widget's freshly constructed ComboBox, so each Default
// is what that widget's constructor produces. Each registration picks the
// names its widget's catalog lacks, in the list (Fields / Features / Style)
// the comment beside it names.
func comboFields(combo func(core.Widget) *ComboBox, def *ComboBox) map[string]catalog.FieldSpec {
	specs := []catalog.FieldSpec{
		// Fields: the saved selection.
		{
			Name: "Selected", Label: "Selected index", Type: catalog.FieldInt, Default: def.Selected,
			Doc: "Index of the single-select choice in Options; -1 selects nothing. Set after Options.",
			Get: func(w core.Widget) any { return combo(w).Selected },
			Set: func(w core.Widget, v any) {
				c, i := combo(w), v.(int)
				if i >= 0 && i < len(c.options) && !c.Multiple {
					// SetSelected also shows the label in an editable trigger.
					c.SetSelected(i, true)
					return
				}
				c.Selected = i
				c.RepaintSelf()
			},
		},
		{
			Name: "Values", Label: "Selected values", Type: catalog.FieldString, Default: def.Values(),
			Doc: "Multiple only: the picked options' machine values, in the order added.",
			Get: func(w core.Widget) any { return combo(w).Values() },
			Set: func(w core.Widget, v any) { combo(w).SetValues(v.([]string)) },
		},
		// Features: behaviour.
		{
			Name: "Multiple", Label: "Multiple", Type: catalog.FieldBool, Default: def.Multiple,
			Get: func(w core.Widget) any { return combo(w).Multiple },
			Set: func(w core.Widget, v any) { combo(w).Multiple = v.(bool) },
		},
		{
			Name: "Clearable", Label: "Clearable", Type: catalog.FieldBool, Default: def.Clearable,
			Doc: "Show a clear (x) button before the chevron when there's a selection.",
			Get: func(w core.Widget) any { return combo(w).Clearable },
			Set: func(w core.Widget, v any) { combo(w).Clearable = v.(bool) },
		},
		{
			Name: "SortOptions", Label: "Sort options", Type: catalog.FieldBool, Default: def.SortOptions,
			Doc: "List the options alphabetically by label instead of in the order they were supplied.",
			Get: func(w core.Widget) any { return combo(w).SortOptions },
			Set: func(w core.Widget, v any) { combo(w).SortOptions = v.(bool) },
		},
		{
			Name: "ChipDisplay", Label: "Show chips", Type: catalog.FieldBool, Default: def.ChipDisplay,
			Doc: "Multiple only: show the picked options as chips in the trigger.",
			Get: func(w core.Widget) any { return combo(w).ChipDisplay },
			Set: func(w core.Widget, v any) { c := combo(w); c.ChipDisplay = v.(bool); c.Repaint() },
		},
		{
			Name: "CreateNew", Label: "Create new", Type: catalog.FieldBool, Default: def.CreateNew,
			Doc: "Editable modes only: offer a \"+ Create new\" row for typed text that matches no option.",
			Get: func(w core.Widget) any { return combo(w).CreateNew },
			Set: func(w core.Widget, v any) { combo(w).CreateNew = v.(bool) },
		},
		{
			Name: "OpenAbove", Label: "Open above", Type: catalog.FieldBool, Default: def.OpenAbove,
			Doc: "Open the dropdown above the trigger instead of below.",
			Get: func(w core.Widget) any { return combo(w).OpenAbove },
			Set: func(w core.Widget, v any) { combo(w).OpenAbove = v.(bool) },
		},
		// Style: sizing.
		{
			// The constructor derives MinWidth from the active theme's spacing
			// grid; Default is its value on the default 4px grid.
			Name: "MinWidth", Label: "Minimum width", Type: catalog.FieldInt, Default: theme.Tokens{}.Space(comboMinWidthMult),
			Doc: "The trigger field's minimum natural width in pixels.",
			Get: func(w core.Widget) any { return combo(w).MinWidth },
			Set: func(w core.Widget, v any) { c := combo(w); c.MinWidth = v.(int); c.Repaint() },
		},
		{
			Name: "RowHeight", Label: "Row height", Type: catalog.FieldInt, Default: def.RowHeight,
			Doc: "Height in pixels of each dropdown row.",
			Get: func(w core.Widget) any { return combo(w).RowHeight },
			Set: func(w core.Widget, v any) { combo(w).RowHeight = v.(int) },
		},
	}
	out := make(map[string]catalog.FieldSpec, len(specs))
	for _, f := range specs {
		out[f.Name] = f
	}
	return out
}
