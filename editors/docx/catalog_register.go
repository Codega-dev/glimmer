package docx

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	// Opt the Docx kind back in: without this import FlavorKindDocx
	// degrades to plain text. The factory carries no host state; media
	// resolve from the parsed archive with a host OnLoadImage fallback.
	editors.RegisterFlavorKind(editors.FlavorKindDocx, func() editors.Flavor {
		return &DocxFlavor{}
	})

	// The Editor's Word Document variant pins the docx behavior and the
	// chrome-free page surface. Binary side channel: OpenDocx in,
	// SaveDocx out. Editable stays per-instance so a look never locks
	// interaction.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Word Document",
		Summary: "Word .docx on a chrome-free surface. Binary side channel: OpenDocx in, SaveDocx out. The document's Meta is written to and read from Word's document properties (File > Properties). Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: editors.FlavorKindDocx},
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: editors.EditorPageChromeFields,
	})
}
