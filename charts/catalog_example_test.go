package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestCatalogExampleFillsEveryChartVariant builds every Chart variant
// through the catalog (New, ApplyStarter, ApplyVariant, ApplyExample) and
// requires the chart to hold data — the same path cmd/variant-shots takes.
func TestCatalogExampleFillsEveryChartVariant(t *testing.T) {
	entry, ok := catalog.Get("Chart")
	if !ok || entry.New == nil {
		t.Fatal("Chart not registered")
	}
	names := catalog.Variants("Chart")
	if len(names) == 0 {
		t.Fatal("catalog.Variants(Chart) is empty")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			w := entry.New("example-" + name)
			if err := catalog.ApplyStarter(w, "Chart"); err != nil {
				t.Fatal(err)
			}
			if err := catalog.ApplyVariant(w, "Chart", name); err != nil {
				t.Fatal(err)
			}
			catalog.ApplyExample(w, "Chart")
			c, ok := w.(*Chart)
			if !ok {
				t.Fatal("catalog New did not return *Chart")
			}
			if c.plotEmpty() {
				t.Fatalf("%s: Example left the plot empty", name)
			}
			if len(c.resolved) == 0 {
				t.Fatalf("%s: Example resolved no series", name)
			}
		})
	}
}
