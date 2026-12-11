package golang

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

// TestGolangLeaf_RegistersKind pins the opt-in contract: importing this
// package registers the Go default flavor, so the kind switch factories
// a working GoFlavor with no host closures and the name maps back.
func TestGolangLeaf_RegistersKind(t *testing.T) {
	f := editors.FlavorForKind(editors.FlavorKindGo)
	gf, ok := f.(GoFlavor)
	if !ok {
		t.Fatalf("FlavorForKind(Go) = %T, want GoFlavor", f)
	}
	_ = gf
	doc := f.Parse("package main\n")
	if doc == nil {
		t.Fatal("Go default flavor parsed nil doc")
	}
	if got := editors.FlavorKindFromFlavor(f); got != editors.FlavorKindGo {
		t.Errorf("round-trip kind = %d, want Go", int(got))
	}
}

// TestGolangLeaf_GoFileVariant pins the designer interface: the Editor
// "Go File" variant resolves and applies its pinned kind and chrome.
func TestGolangLeaf_GoFileVariant(t *testing.T) {
	v, ok := catalog.LookupVariant("Editor", "Go File")
	if !ok {
		t.Fatal(`Editor/"Go File" not registered`)
	}
	_ = v
	e := editors.NewEditor("e", nil)
	defer e.Close()
	if err := catalog.ApplyVariant(e, "Editor", "Go File"); err != nil {
		t.Fatal(err)
	}
	if e.FlavorKind() != editors.FlavorKindGo {
		t.Errorf("Go File kind = %d, want Go", int(e.FlavorKind()))
	}
	if e.Variant() != theme.EditorField {
		t.Errorf("Go File variant = %v, want EditorField", e.Variant())
	}
}

// TestGolangLeaf_GoEditorVariantsCoverChrome pins the GoEditor Field /
// Page variants: both resolve and pin the chrome.
func TestGolangLeaf_GoEditorVariantsCoverChrome(t *testing.T) {
	for name, want := range map[string]theme.EditorVariant{
		"Field": theme.EditorField,
		"Page":  theme.EditorPage,
	} {
		ed := NewGoEditor("g-" + name)
		if err := catalog.ApplyVariant(ed, "GoEditor", name); err != nil {
			ed.Close()
			t.Fatalf("GoEditor/%s: %v", name, err)
		}
		if ed.Variant() != want {
			t.Errorf("GoEditor/%s variant = %v, want %v", name, ed.Variant(), want)
		}
		ed.Close()
	}
}
