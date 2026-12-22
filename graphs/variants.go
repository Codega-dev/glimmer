package graphs

import "github.com/ricochet2200/glimmer/catalog"

const (
	graphStandardGrid = 50
	graphDenseGrid    = 25
)

// registerGraphVariants registers Graph's built-in variants. Called from the
// init in catalog_register.go, right after the base registers, so base and
// variants are one registration order in one function and never depend on
// file-name order.
//
// Graph ships Standard, Dense and Figure. Standard is the one default and
// shows every field; Dense tightens the grid and hides edge labels until
// hover, the two knobs that clutter a graph of many nodes.
func registerGraphVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Graph",
		Name:    "Standard",
		Summary: "50-unit grid with edge labels always shown (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "GridSpacing", Value: graphStandardGrid},
			{Field: "EdgeLabelsOnHover", Value: false},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Graph",
		Name:    "Dense",
		Summary: "Finer grid, and edge labels only on hover, for a canvas with many nodes and edges.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "GridSpacing", Value: graphDenseGrid},
			{Field: "EdgeLabelsOnHover", Value: true},
		},
		InspectorFields: []string{"Fill", "ShowGrid", "EdgesVisible"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Graph",
		Name:    "Figure",
		Summary: "A read-only diagram for display: fits the text width, never scaled up, no editing, the wheel scrolls the page.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "ReadOnly", Value: true},
			{Field: "FitWidth", Value: true},
			{Field: "ShowGrid", Value: false},
			{Field: "EdgeLabelsOnHover", Value: false},
		},
		InspectorFields: []string{"Fill", "EdgesVisible"},
	})
}
