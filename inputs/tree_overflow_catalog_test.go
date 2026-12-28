package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

// A Tree can absorb its granted height and scroll internally, but only if the
// designer can ask for it: the capability is unreachable from the canvas unless
// OverflowY is a catalog field. Drive it the way the inspector does — through
// the FieldSpec's Set — and check the Measure contract actually flips.
func TestTree_OverflowIsACatalogField(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree is not registered")
	}
	var spec *catalog.FieldSpec
	if f, ok := w.LookupField("OverflowY"); ok {
		spec = &f
	}
	if spec == nil {
		t.Fatal("Tree has no OverflowY field; the designer cannot make a Tree scroll")
	}
	if g := w.Group("OverflowY"); g != "Features" {
		t.Errorf("OverflowY governs layout behaviour, not paint — want group Features, got %q", g)
	}
	if len(spec.Options) == 0 {
		t.Error("OverflowY needs enum options or the inspector renders no picker")
	}

	tt := bigTree(50)
	if tt.OverflowY != OverflowDefault {
		t.Fatalf("premise: a fresh Tree starts at OverflowDefault, got %v", tt.OverflowY)
	}
	if got := tt.Measure(render.Constraints{MaxW: 400, MaxH: 200}); got.H <= 200 {
		t.Fatalf("premise: an unbounded Default Tree must report its content height, got %d", got.H)
	}
	spec.Set(tt, OverflowAuto)
	if got := tt.Measure(render.Constraints{MaxW: 400, MaxH: 200}); got.H > 200 {
		t.Errorf("after the inspector sets OverflowY=Auto the Tree must keep its granted height, got %d", got.H)
	}
	if spec.Get(tt) != OverflowAuto {
		t.Errorf("Get should read back the value Set wrote, got %v", spec.Get(tt))
	}
}

// The hierarchical Tree variant must offer the scroll switch (and its style
// slots) in the inspector; a Show-toggle bug in garnish had rewritten this list
// to content-only, which emptied the inspector's Style section.
func TestTreeVariant_InspectorFieldsCoverStyleAndScroll(t *testing.T) {
	fields, ok := catalog.InspectorFields("Tree", "Tree")
	if !ok {
		t.Fatal("Tree/Tree variant not registered")
	}
	has := func(n string) bool {
		for _, f := range fields {
			if f == n {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"RowPadV", "RowSeparator", "StickyHeader", "SelectionStyle", "OverflowY", "OverflowX"} {
		if !has(want) {
			t.Errorf("Tree/Tree should surface %q: %v", want, fields)
		}
	}
	if has("HideRoot") {
		t.Errorf("a hierarchical Tree shows its root; HideRoot should not be per-instance editable: %v", fields)
	}
}
