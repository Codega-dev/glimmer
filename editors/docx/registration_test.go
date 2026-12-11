package docx

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDocxLeaf_RegistersKind pins the opt-in contract: importing this
// package registers the Docx default flavor, so the kind switch
// factories a working DocxFlavor with no host state and the name maps
// back.
func TestDocxLeaf_RegistersKind(t *testing.T) {
	f := editors.FlavorForKind(editors.FlavorKindDocx)
	if _, ok := f.(*DocxFlavor); !ok {
		t.Fatalf("FlavorForKind(Docx) = %T, want *DocxFlavor", f)
	}
	doc := f.Parse("hello")
	if doc == nil {
		t.Fatal("Docx default flavor parsed nil doc")
	}
	if got := editors.FlavorKindFromFlavor(f); got != editors.FlavorKindDocx {
		t.Errorf("round-trip kind = %d, want Docx", int(got))
	}
}

// TestDocxLeaf_WordDocumentVariant pins the designer interface: the
// Editor "Word Document" variant resolves and applies its pinned kind
// and chrome.
func TestDocxLeaf_WordDocumentVariant(t *testing.T) {
	v, ok := catalog.LookupVariant("Editor", "Word Document")
	if !ok {
		t.Fatal(`Editor/"Word Document" not registered`)
	}
	_ = v
	e := editors.NewEditor("e", nil)
	defer e.Close()
	if err := catalog.ApplyVariant(e, "Editor", "Word Document"); err != nil {
		t.Fatal(err)
	}
	if e.FlavorKind() != editors.FlavorKindDocx {
		t.Errorf("Word Document kind = %d, want Docx", int(e.FlavorKind()))
	}
	if e.Variant() != theme.EditorPage {
		t.Errorf("Word Document variant = %v, want EditorPage", e.Variant())
	}
}
