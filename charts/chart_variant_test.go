package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestChart_VariantGetterCompletesThePair pins the convention: VariantName
// is the stored name, Variant() resolves it to the recipe, ApplyChartVariant
// is the setter half.
func TestChart_VariantGetterCompletesThePair(t *testing.T) {
	c := NewChart("c")
	if _, ok := c.Variant(); ok {
		t.Errorf("fresh chart VariantName=%q should resolve to no recipe", c.VariantName)
	}
	if !ApplyChartVariant(c, "Bar") {
		t.Fatalf("ApplyChartVariant(Bar) should succeed")
	}
	v, ok := c.Variant()
	if !ok {
		t.Fatalf("Variant should resolve after ApplyChartVariant(Bar)")
	}
	if v.Name != "Bar" {
		t.Errorf("Variant.Name = %q, want Bar", v.Name)
	}
	if len(v.Layers) != 1 || v.Layers[0].Mark != MarkBar {
		t.Errorf("Bar recipe should be a single bar layer, got %+v", v.Layers)
	}
}

// TestChart_FunnelRecipe pins the funnel: a single funnel layer over
// hidden axes — widths are relative, so an axis would lie, and counts
// ride as labels. The variant must also round-trip through the catalog
// registry the designer picks it from.
func TestChart_FunnelRecipe(t *testing.T) {
	v, ok := LookupChartVariant("Funnel")
	if !ok {
		t.Fatalf("LookupChartVariant(Funnel) should succeed")
	}
	if len(v.Layers) != 1 || v.Layers[0].Mark != MarkFunnel {
		t.Fatalf("Funnel recipe should be a single funnel layer, got %+v", v.Layers)
	}
	c := NewChart("c")
	if !ApplyChartVariant(c, "Funnel") {
		t.Fatalf("ApplyChartVariant(Funnel) should succeed")
	}
	if got, ok := c.Variant(); !ok || got.Name != "Funnel" {
		t.Fatalf("Variant after apply = %+v, want Funnel", got)
	}
	if len(c.Layers) != 1 || c.Layers[0].Mark != MarkFunnel {
		t.Errorf("Funnel layers = %+v, want one funnel layer", c.Layers)
	}
	if c.ShowXAxis || c.ShowYAxis || c.ShowGrid {
		t.Errorf("Funnel axes/grid = %v/%v/%v, want hidden (widths are relative, counts are labels)",
			c.ShowXAxis, c.ShowYAxis, c.ShowGrid)
	}
	found := false
	for _, name := range ChartVariants() {
		if name == "Funnel" {
			found = true
		}
	}
	if !found {
		t.Errorf("ChartVariants() = %v, want Funnel listed", ChartVariants())
	}
}

// TestChart_FillSurfacesInSomeVariant guards the conformance rule that every
// style spec appears in at least one variant's inspector: the panel Fill
// must surface somewhere.
func TestChart_FillSurfacesInSomeVariant(t *testing.T) {
	seen := false
	for _, v := range catalog.VariantsFor("Chart") {
		if !v.BuiltIn {
			continue
		}
		for _, f := range v.InspectorFields {
			if f == "Fill" {
				seen = true
			}
		}
	}
	if !seen {
		t.Error("no Chart variant surfaces the Fill style slot")
	}
}

// Sankey, Flow, WorkflowFlow and FunnelClassic/Funnel are the "kept for old
// documents" names: a document saved under any of them must still resolve,
// both through the charts package's own recipe lookup and through the
// catalog registry a generic consumer (or the designer's variant list)
// queries by name.
func TestChart_RetiredVariantNamesStillResolve(t *testing.T) {
	for _, name := range []string{"Sankey", "Flow", "WorkflowFlow", "FunnelClassic", "Funnel"} {
		if _, ok := LookupChartVariant(name); !ok {
			t.Errorf("LookupChartVariant(%q) returned ok=false", name)
		}
		if _, ok := catalog.LookupVariant("Chart", name); !ok {
			t.Errorf("catalog.LookupVariant(Chart, %q) returned ok=false", name)
		}
		c := NewChart("c-" + name)
		if !ApplyChartVariant(c, name) {
			t.Errorf("ApplyChartVariant(%q) failed", name)
		}
	}
}
