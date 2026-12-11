package golang

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// GoEditor ships Field and Page, the two chromes of theme.EditorVariant, with
// the Go flavor fixed by the constructor. Field is the form box code usually
// lives in and surfaces the border slots; Page is the chrome-free surface for
// code shown inside a document, where a border has nothing to paint. Each pins
// Variant because the chrome is the shape, so it is absent from both property panels.
//
// goEditorVariants are GoEditor's Field and Page variants as values. They are
// registered by the same init that registers the GoEditor base, after it, so
// every variant's Base is already in the catalog when the variant lands.
var goEditorVariants = []catalog.Variant{
	{
		Base:    "GoEditor",
		Name:    "Field",
		Summary: "Go source in a form box with gutter and parser diagnostics (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: theme.EditorField},
		},
		InspectorFields: []string{"Source", "Editable", "MinRows", "MaxRows", "Fill", "TextColor", "BorderColor", "BorderWidth"},
	},
	{
		Base:    "GoEditor",
		Name:    "Page",
		Summary: "Go source on a chrome-free surface, for code shown inside a document.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: []string{"Source", "Editable", "MinRows", "MaxRows", "Fill", "TextColor"},
	},
}
