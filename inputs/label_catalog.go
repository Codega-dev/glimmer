package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Label",
		Summary:     "Text rendering with selectable UI text-style variants.",
		Category:    "display",
		Constructor: "NewLabel",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeValue,
		// Label is the universal read-only display — it can format any
		// scalar value as text. Listed here so the Data tab's Display
		// dropdown offers Label as the default fallback for every
		// scalar field type.
		DisplayTypes: []string{"string", "int", "int64", "float64", "bool", "time.Time"},
		// Label is the default value-sink: a scalar query result (e.g. a
		// `count` aggregate) is formatted to text and written via SetText.
		Inputs: []catalog.BindInput{{
			Field: "text", Type: "string", Setter: "SetText", Property: "Text",
		}},
		// Handlers the Connect tab can wire signals into: text from a string
		// source, font size / weight from a numeric input's Changed(float64),
		// family from a FontPicker, color from a color input's Changed(color.RGBA).
		Methods: []catalog.MethodEntry{
			{Name: "SetText", ParamTypes: []string{"string"}, Doc: "Replaces the label's text."},
			{Name: "SetFontSizeRem", ParamTypes: []string{"float64"}, Doc: "Sets the font size in rem (1 = body size)."},
			{Name: "SetFontSizePx", ParamTypes: []string{"float64"}, Doc: "Sets the font size in pixels."},
			{Name: "SetFontWeight", ParamTypes: []string{"float64"}, Doc: "Sets the font weight (400 regular, 700 bold)."},
			{Name: "SetFontFamily", ParamTypes: []string{"string"}, Doc: "Sets the font family by name."},
			{Name: "SetTextColor", ParamTypes: []string{"color.RGBA"}, Doc: "Sets the text color."},
			{Name: "SetPaddingTop", ParamTypes: []string{"float64"}, Doc: "Sets the padding above the text, in pixels."},
			{Name: "SetPaddingBottom", ParamTypes: []string{"float64"}, Doc: "Sets the padding below the text, in pixels."},
			{Name: "SetPaddingLeft", ParamTypes: []string{"float64"}, Doc: "Sets the padding left of the text, in pixels."},
			{Name: "SetPaddingRight", ParamTypes: []string{"float64"}, Doc: "Sets the padding right of the text, in pixels."},
		},
		New: func(id string) core.Widget { return NewLabel(id, "") },
		// Text is edited in place on the canvas (double-click the label)
		// rather than from the property panel — see Label.SetEditable
		// and the host's installLabelEditHook. It is still a catalog data
		// property (bindings address it) — the in-place editor and a column
		// binding feed the same string through different surfaces.
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Label).Text },
				Set: func(w core.Widget, v any) { w.(*Label).SetText(v.(string)) },
			},
			{
				// The two icon slots are separate fields rather than one name
				// plus a leading/trailing switch: Label paints both at once
				// (Button, its embedder, ships start+end together), and these
				// are the same two fields Button surfaces.
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the leading edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Label).IconName },
				Set: func(w core.Widget, v any) { w.(*Label).IconName = v.(string); w.Repaint() },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the trailing edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Label).EndIconName },
				Set: func(w core.Widget, v any) { w.(*Label).EndIconName = v.(string); w.Repaint() },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Typography", Label: "Typography", Type: catalog.FieldEnum,
				Default: theme.UITextStyleInherit,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*Label).Typography },
				Set:     func(w core.Widget, v any) { w.(*Label).Typography = v.(theme.UITextStyleVariant) },
			},
			{
				Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignLeft,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*Label).Align },
				Set:     func(w core.Widget, v any) { w.(*Label).Align = v.(TextAlign) },
			},
			{
				Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Label).Wrap },
				Set: func(w core.Widget, v any) { w.(*Label).Wrap = v.(bool) },
			},
			{
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Doc: "Stacks the start icon above the text instead of beside it.",
				Get: func(w core.Widget) any { return w.(*Label).IconAbove },
				Set: func(w core.Widget, v any) { w.(*Label).IconAbove = v.(bool); w.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Label).effTextColor() },
				Set: func(w core.Widget, v any) { l := w.(*Label); l.TextColor = v.(theme.ColorValue); l.textStyle = nil },
			},
		},
	})
}
