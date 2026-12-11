package graphs

import "github.com/ricochet2200/glimmer/catalog"

// Graph ships Standard and Dense. Standard is the one default and shows every
// field; Dense tightens the grid and hides edge labels until hover, the two
// knobs that clutter a graph of many nodes.
func init() {
	registerGraphVariants()
}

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
}

const (
	graphStandardGrid = 50
	graphDenseGrid    = 25
)
