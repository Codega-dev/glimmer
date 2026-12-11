package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Button",
		Summary:     "M3 button with Filled / Outlined / Elevated / Text / Icon variants.",
		Category:    "inputs",
		Constructor: "NewButton",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Clicked"}},
		New:         func(id string) core.Widget { return NewButton(id, "") },
		// A record field can drive the button label (SetText promotes from the
		// embedded Label).
		Inputs: []catalog.BindInput{{
			Field: "text", Type: "string", Setter: "SetText", Property: "Text",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetText", ParamTypes: []string{"string"}, Doc: "Replaces the button's label text."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Text },
				Set: func(w core.Widget, v any) { w.(*Button).Text = v.(string) },
			},
			{
				// Named for the promoted Label.IconName / Label.EndIconName fields (not the
				// SetStartIcon / SetEndIcon setters) so gowrite emits them as plain field
				// assignments that round-trip — the same shape as Chip.Icon.
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Label.IconName },
				Set: func(w core.Widget, v any) { w.(*Button).SetStartIcon(v.(string)) },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Label.EndIconName },
				Set: func(w core.Widget, v any) { w.(*Button).SetEndIcon(v.(string)) },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text; set it on every icon-only button.",
				Get: func(w core.Widget) any { return w.(*Button).Tooltip },
				Set: func(w core.Widget, v any) { w.(*Button).SetTooltip(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.ButtonText,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Variant },
				// Route through SetVariant (not a bare assign) so applying a variant —
				// e.g. the built-in "Icon"/"Nav" via ApplyVariant's FieldOverride — runs
				// the icon-above layout + icon-button sizing, not just the fill swap.
				Set: func(w core.Widget, v any) { w.(*Button).SetVariant(v.(theme.ButtonVariant)) },
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum,
				Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Size },
				// Route through SetSize (not a bare assign): it re-floors
				// Hints.Min to the density's height, without which Small
				// buttons keep the 40dp Medium floor and never shrink.
				Set: func(w core.Widget, v any) { w.(*Button).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Button).Enabled },
				Set: func(w core.Widget, v any) { w.(*Button).Enabled = v.(bool) },
			},
			{
				Name: "Checkable", Label: "Checkable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Checkable },
				Set: func(w core.Widget, v any) { w.(*Button).Checkable = v.(bool) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).FullWidth },
				Set: func(w core.Widget, v any) { w.(*Button).SetFullWidth(v.(bool)) },
			},
			{
				// Stacks the icon above the label (the Material 3 nav-destination
				// layout). With Checkable, the checked state paints a
				// SecondaryContainer indicator pill behind the icon — i.e. a
				// standalone nav-rail destination.
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Label.IconAbove },
				Set: func(w core.Widget, v any) { w.(*Button).Label.IconAbove = v.(bool); w.(*Button).Repaint() },
			},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Loading },
				Set: func(w core.Widget, v any) { w.(*Button).SetLoading(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effFill() },
				Set: func(w core.Widget, v any) { b := w.(*Button); b.Fill = v.(theme.ColorValue); b.invalidateStyleCache() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effText() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.TextColor = v.(theme.ColorValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effBorderColor() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.BorderColor = v.(theme.ColorValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Button).effBorderWidth() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.BorderWidth = v.(theme.DimValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Button).effElevation() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.Elevation = v.(theme.DimValue)
					b.invalidateStyleCache()
				},
			},
		},
	})
}
