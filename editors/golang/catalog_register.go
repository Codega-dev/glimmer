package golang

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	// Opt the Go kind back in: without this import FlavorKindGo degrades
	// to plain text. The factory carries the default analyzers but no
	// host closures (no build hook, no filesystem); hosts attach OnBuild
	// in code after selecting the kind.
	editors.RegisterFlavorKind(editors.FlavorKindGo, func() editors.Flavor {
		return defaultGoFlavor()
	})

	// Go ships its fenced-code highlighter with the flavor: scanGo
	// already powers Go highlighting, so markdown go/golang fences reuse
	// it instead of rendering plain monospace.
	editors.RegisterCodeHighlighter("go", goCodeSpans)
	editors.RegisterCodeHighlighter("golang", goCodeSpans)

	// GoEditor is an Editor whose flavor is fixed, so it surfaces the
	// Editor's specs minus the ones that select a flavor or name an
	// author. The specs are literal (not pickSpecs) so the static
	// variant-audit sees the same names the registry holds; the closures
	// match the Editor's own.
	//
	// The constructor lives in this package, so the qualifier is "golang"
	// and ImportPath names the leaf package. GoType names *editors.Editor
	// because NewGoEditor returns a plain Editor, not a distinct type; new
	// code should prefer an Editor with FlavorKindGo over this entry point.
	catalog.Register(catalog.Widget{
		Name:        "GoEditor",
		Summary:     "Editor preconfigured with the Go flavor — analyzers, indent, and formatting.",
		Category:    "inputs",
		Constructor: "NewGoEditor",
		Qualifier:   "golang",
		ImportPath:  "github.com/ricochet2200/glimmer/editors/golang",
		GoType:      "*editors.Editor", // NewGoEditor returns *Editor, not a distinct type
		New:         func(id string) core.Widget { return NewGoEditor(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Source", Label: "Source", Type: catalog.FieldString, Default: "",
				Doc: "Document source, round-tripped through the flavor.",
				Get: func(w core.Widget) any { return w.(*editors.Editor).Source() },
				Set: func(w core.Widget, v any) { w.(*editors.Editor).SetSource(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.EditorField,
				Options: editors.EditorVariantOptions,
				Get:     func(w core.Widget) any { return w.(*editors.Editor).Variant() },
				Set:     func(w core.Widget, v any) { w.(*editors.Editor).SetVariant(v.(theme.EditorVariant)) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*editors.Editor).Editable() },
				Set: func(w core.Widget, v any) { w.(*editors.Editor).SetEditable(v.(bool)) },
			},
			{
				Name: "MinRows", Label: "Min rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*editors.Editor).MinRows },
				Set: func(w core.Widget, v any) { w.(*editors.Editor).MinRows = v.(int) },
			},
			{
				Name: "MaxRows", Label: "Max rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*editors.Editor).MaxRows },
				Set: func(w core.Widget, v any) { w.(*editors.Editor).MaxRows = v.(int) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*editors.Editor).EffFill() },
				Set: func(w core.Widget, v any) {
					e := w.(*editors.Editor)
					e.Fill = v.(theme.ColorValue)
					e.InvalidateChromeStyle()
				},
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*editors.Editor).EffText() },
				Set: func(w core.Widget, v any) {
					e := w.(*editors.Editor)
					e.TextColor = v.(theme.ColorValue)
					e.InvalidateChromeStyle()
				},
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*editors.Editor).EffBorderColor() },
				Set: func(w core.Widget, v any) {
					e := w.(*editors.Editor)
					e.BorderColor = v.(theme.ColorValue)
					e.InvalidateChromeStyle()
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*editors.Editor).EffBorderWidth() },
				Set: func(w core.Widget, v any) {
					e := w.(*editors.Editor)
					e.BorderWidth = v.(theme.DimValue)
					e.InvalidateChromeStyle()
				},
			},
		},
	})

	// The Editor's Go File variant pins the Go document behavior and the
	// form-box chrome; Editable stays per-instance so a look never locks
	// interaction.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Go File",
		Summary: "Go source in a form box with gutter and parser diagnostics. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: editors.FlavorKindGo},
			{Field: "Variant", Value: theme.EditorField},
		},
		InspectorFields: editors.EditorFieldChromeFields,
	})
	for _, v := range goEditorVariants {
		catalog.RegisterBuiltinVariant(v)
	}
}
