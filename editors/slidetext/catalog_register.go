package slidetext

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	editors.RegisterFlavorKind(editors.FlavorKindSlides, func() editors.Flavor { return Flavor{} })
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Slides Source",
		Summary: "SlideScript deck source: coloured, numbered lines with the deck's mistakes marked. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: editors.FlavorKindSlides},
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: editors.EditorPageChromeFields,
	})
}
