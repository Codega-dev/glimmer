package uml

import "github.com/ricochet2200/glimmer/catalog"

// Diagram ships Standard, Dense and Figure over the Graph it wraps. Standard is
// the one default and shows every field; Dense tightens the grid and hides
// relationship labels until hover, the two knobs that clutter a diagram with
// many classes; Figure is the read-only drawing for a page.
//
// Registered from this file so the base in catalog_register.go is Get-able
// first (init() runs in file-name order).
func init() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Diagram",
		Name:    "Standard",
		Summary: "50-unit grid with relationship labels always shown (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "GridSpacing", Value: diagramStandardGrid},
			{Field: "EdgeLabelsOnHover", Value: false},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Diagram",
		Name:    "Dense",
		Summary: "Finer grid, and relationship labels only on hover, for a diagram with many classes and edges.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "GridSpacing", Value: diagramDenseGrid},
			{Field: "EdgeLabelsOnHover", Value: true},
		},
		InspectorFields: []string{"ShowGrid"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Diagram",
		Name:    "Figure",
		Summary: "A read-only class diagram for display: fits the text width, shows every method, no add button, no editing, the wheel scrolls the page.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "ReadOnly", Value: true},
			{Field: "ShowGrid", Value: false},
			{Field: "EdgeLabelsOnHover", Value: false},
		},
	})
}

const (
	diagramStandardGrid = 50
	diagramDenseGrid    = 25
)
