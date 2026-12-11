package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

func TestEditorFlavorVariantsCoverEveryStyleSlot(t *testing.T) {
	spec, ok := catalog.Get("Editor")
	if !ok {
		t.Fatal("Editor is not in the catalog")
	}
	for _, name := range []string{"BorderColor", "BorderWidth", "Fill", "TextColor"} {
		if _, ok := spec.LookupField(name); !ok {
			t.Fatalf("Editor lacks the %s style spec", name)
		}
	}
	// Every style slot must surface in at least one variant's inspector.
	seen := map[string]bool{}
	for _, v := range catalog.VariantsFor("Editor") {
		if !v.BuiltIn {
			continue
		}
		for _, f := range v.InspectorFields {
			seen[f] = true
		}
	}
	for _, name := range []string{"BorderColor", "BorderWidth", "Fill", "TextColor"} {
		if !seen[name] {
			t.Errorf("no Editor variant surfaces style slot %q", name)
		}
	}
	// Field chromes surface the border slots; page chromes leave them out
	// because a chrome-free surface has no border to paint.
	for _, name := range []string{"Plain"} {
		v, ok := catalog.LookupVariant("Editor", name)
		if !ok {
			t.Fatalf("Editor/%s: not registered", name)
		}
		hasBorder := false
		for _, f := range v.InspectorFields {
			if f == "BorderColor" {
				hasBorder = true
			}
		}
		if !hasBorder {
			t.Errorf("Editor/%s: field chrome should surface BorderColor", name)
		}
	}
	ed := NewEditor("e", nil)
	if err := catalog.ApplyVariant(ed, "Editor", "Plain"); err != nil {
		t.Fatal(err)
	}
	if ed.FlavorKind() != FlavorKindPlain || ed.Variant() != theme.EditorField {
		t.Errorf("Plain: flavor=%v variant=%v, want Plain/Field", ed.FlavorKind(), ed.Variant())
	}
	if err := catalog.ApplyVariant(ed, "Editor", "Markdown Document"); err != nil {
		t.Fatal(err)
	}
	if ed.FlavorKind() != FlavorKindMarkdown || ed.Variant() != theme.EditorPage {
		t.Errorf("Markdown Document: flavor=%v variant=%v", ed.FlavorKind(), ed.Variant())
	}
}
