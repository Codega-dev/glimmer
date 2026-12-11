package golang

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

func TestGoEditorVariantsPinTheChrome(t *testing.T) {
	spec, ok := catalog.Get("GoEditor")
	if !ok {
		t.Fatal("GoEditor is not in the catalog")
	}
	for _, name := range []string{"Source", "Variant", "Editable", "MinRows", "MaxRows", "Fill", "TextColor", "BorderColor", "BorderWidth"} {
		if _, ok := spec.LookupField(name); !ok {
			t.Errorf("GoEditor lacks the %s spec", name)
		}
	}
	for _, name := range []string{"FlavorKind", "Author"} {
		if _, ok := spec.LookupField(name); ok {
			t.Errorf("GoEditor must not surface %s: the flavor is fixed and the author is host state", name)
		}
	}

	ed := NewGoEditor("g")
	if err := catalog.ApplyVariant(ed, "GoEditor", "Page"); err != nil {
		t.Fatal(err)
	}
	if ed.Variant() != theme.EditorPage {
		t.Errorf("Page: Variant=%v, want EditorPage", ed.Variant())
	}
	if err := catalog.ApplyVariant(ed, "GoEditor", "Field"); err != nil {
		t.Fatal(err)
	}
	if ed.Variant() != theme.EditorField {
		t.Errorf("Field after Page: Variant=%v, want EditorField", ed.Variant())
	}
}
