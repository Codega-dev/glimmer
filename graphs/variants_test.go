package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestGraphVariantsPinGridAndLabels(t *testing.T) {
	g := NewGraph("g")
	if g.GridSpacing != graphStandardGrid || g.EdgeLabelsOnHover {
		t.Fatalf("constructor default drifted from Standard: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
	if err := catalog.ApplyVariant(g, "Graph", "Dense"); err != nil {
		t.Fatal(err)
	}
	if g.GridSpacing != graphDenseGrid || !g.EdgeLabelsOnHover {
		t.Errorf("Dense: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
	if err := catalog.ApplyVariant(g, "Graph", "Standard"); err != nil {
		t.Fatal(err)
	}
	if g.GridSpacing != graphStandardGrid || g.EdgeLabelsOnHover {
		t.Errorf("Dense -> Standard must restore the resting look: spacing=%d labelsOnHover=%v", g.GridSpacing, g.EdgeLabelsOnHover)
	}
}
