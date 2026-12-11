package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestDiagramVariantsPinTheWrappedGraph(t *testing.T) {
	d := NewDiagram("d")
	g := d.Graph()
	if g.GridSpacing != diagramStandardGrid || g.EdgeLabelsOnHover {
		t.Fatalf("constructor default drifted from Standard: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
	if err := catalog.ApplyVariant(d, "Diagram", "Dense"); err != nil {
		t.Fatal(err)
	}
	if g.GridSpacing != diagramDenseGrid || !g.EdgeLabelsOnHover {
		t.Errorf("Dense: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
	if err := catalog.ApplyVariant(d, "Diagram", "Standard"); err != nil {
		t.Fatal(err)
	}
	if g.GridSpacing != diagramStandardGrid || g.EdgeLabelsOnHover {
		t.Errorf("Dense -> Standard must restore the resting look: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
}
