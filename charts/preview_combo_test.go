package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// previewComboChart builds a chart the way cmd/variant-shots does: New via
// the catalog, ApplyStarter, ApplyVariant, ApplyExample, then one field
// combo through the catalog field and ApplyExample again.
func previewComboChart(t *testing.T, variant, field string, value any) *Chart {
	t.Helper()
	entry, ok := catalog.Get("Chart")
	if !ok || entry.New == nil {
		t.Fatal("Chart not registered")
	}
	w := entry.New("combo-" + variant)
	if err := catalog.ApplyStarter(w, "Chart"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ApplyVariant(w, "Chart", variant); err != nil {
		t.Fatal(err)
	}
	catalog.ApplyExample(w, "Chart")
	if field != "" {
		var fs *catalog.FieldSpec
		for i := range entry.AllFields() {
			if entry.AllFields()[i].Name == field {
				fs = &entry.AllFields()[i]
				break
			}
		}
		if fs == nil || fs.Set == nil {
			t.Fatalf("no settable field %q", field)
		}
		fs.Set(w, value)
		catalog.ApplyExample(w, "Chart")
	}
	c, ok := w.(*Chart)
	if !ok {
		t.Fatal("catalog New did not return *Chart")
	}
	return c
}

func TestPreviewFollowsFieldCombos(t *testing.T) {
	// A combo changing Variant must preview the new variant, not the
	// base variant's sample: the frame identity changes with the mark.
	flow := previewComboChart(t, "TimeSeries", "Variant", "Flow")
	if flow.VariantName != "Flow" {
		t.Fatalf("Variant = %q, want Flow", flow.VariantName)
	}
	if flow.plotEmpty() {
		t.Fatal("Flow combo previews empty")
	}
	if got := flow.Frames()[0].Name; got != "funnel" {
		t.Fatalf("Flow combo previewed frame %q, want the flow fixture", got)
	}

	// A combo changing Branches or FlowAlign must still preview, with the
	// combo's own setting in force.
	main := previewComboChart(t, "Flow", "Branches", BranchMain)
	if main.flowLayer().Branches != BranchMain {
		t.Fatal("Branches combo did not stick")
	}
	if main.plotEmpty() {
		t.Fatal("BranchMain combo previews empty")
	}
	if all := previewComboChart(t, "Flow", "Branches", BranchAll); all.plotEmpty() {
		t.Fatal("BranchAll combo previews empty")
	}
	left := previewComboChart(t, "FlowGeneral", "FlowAlign", FlowAlignLeft)
	if left.flowLayer().FlowAlign != FlowAlignLeft {
		t.Fatal("FlowAlign combo did not stick")
	}
	if left.plotEmpty() {
		t.Fatal("FlowAlignLeft combo previews empty")
	}
	if right := previewComboChart(t, "FlowGeneral", "FlowAlign", FlowAlignRight); right.plotEmpty() {
		t.Fatal("FlowAlignRight combo previews empty")
	}
}

func TestPreviewFollowsShapeCombo(t *testing.T) {
	// Shape does not change the resolved diagram — both shapes read the
	// same frames — but a combo must still preview the current shape
	// rather than leaving the base variant's sample in place.
	c := previewComboChart(t, "Flow", "Shape", ShapeFunnel)
	if c.flowLayer().Shape != ShapeFunnel {
		t.Fatal("Shape combo did not stick")
	}
	if c.plotEmpty() {
		t.Fatal("ShapeFunnel combo previews empty")
	}
	if got := len(c.Frames()); got != 2 {
		t.Fatalf("ShapeFunnel combo previewed %d frames, want the flow pair", got)
	}
}
