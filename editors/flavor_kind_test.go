package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestFlavorForKind_Defaults guards the variant-backed contract: every
// built-in kind factories a working flavor with no host closures, so a
// designer-picked variant always yields an editable buffer. Go and Docx
// are registered by their leaf packages (golang, docx); their
// registration is covered by the leaves' own tests.
func TestFlavorForKind_Defaults(t *testing.T) {
	for _, k := range []EditorFlavorKind{
		FlavorKindPlain, FlavorKindRichText, FlavorKindMarkdown,
		FlavorKindGlimmerDoc,
	} {
		f := FlavorForKind(k)
		if f == nil {
			t.Fatalf("FlavorForKind(%d) = nil", int(k))
		}
		doc := f.Parse("hello")
		if doc == nil {
			t.Fatalf("FlavorForKind(%d) parsed nil doc", int(k))
		}
		if got := FlavorKindFromFlavor(f); got != k {
			t.Errorf("round-trip kind = %d, want %d", int(got), int(k))
		}
	}
}

// TestFlavorForKind_LeafKindsDegradeWithoutImport pins the opt-in
// contract: without the leaf import, Go and Docx degrade to plain text
// rather than failing, so a binary that drops the leaves still opens
// every persisted kind as an editable buffer.
func TestFlavorForKind_LeafKindsDegradeWithoutImport(t *testing.T) {
	for _, k := range []EditorFlavorKind{FlavorKindGo, FlavorKindDocx} {
		f := FlavorForKind(k)
		if _, ok := f.(PlainTextFlavor); !ok {
			t.Errorf("FlavorForKind(%d) without leaf = %T, want PlainTextFlavor", int(k), f)
		}
	}
}

// TestFlavorForKind_UnknownFallsBack pins the degraded path: a stale
// persisted kind opens as a plain buffer, never a failure.
func TestFlavorForKind_UnknownFallsBack(t *testing.T) {
	if _, ok := FlavorForKind(EditorFlavorKind(99)).(PlainTextFlavor); !ok {
		t.Fatalf("unknown kind = %T, want PlainTextFlavor", FlavorForKind(EditorFlavorKind(99)))
	}
	if got := FlavorKindFromFlavor(nil); got != FlavorKindPlain {
		t.Fatalf("nil flavor kind = %d, want Plain", int(got))
	}
}

// TestSetFlavorKind_PreservesSource guards the variant-switch lifecycle:
// the text survives the re-parse and the editor resets to a clean
// baseline on the new document.
func TestSetFlavorKind_PreservesSource(t *testing.T) {
	e := NewEditorFromSource("e", "# Title", MarkdownFlavor{})
	defer e.Close()
	e.SetFlavorKind(FlavorKindRichText)
	if e.FlavorKind() != FlavorKindRichText {
		t.Fatalf("kind = %d, want RichText", int(e.FlavorKind()))
	}
	if e.IsDirty() {
		t.Error("IsDirty = true after kind switch, want clean baseline")
	}
	if e.Source() == "" {
		t.Error("Source empty after kind switch, want preserved text")
	}
}

// TestEditorVariants_FlavorBacked pins the designer interface: every
// base Editor variant resolves and applies its pinned kind and chrome
// through the registered FieldSpec setters. The Go File and Word
// Document variants live in the golang and docx leaves and are covered
// by the leaves' own tests.
func TestEditorVariants_FlavorBacked(t *testing.T) {
	for name, kind := range map[string]EditorFlavorKind{
		"Plain":             FlavorKindPlain,
		"Markdown Document": FlavorKindMarkdown,
		"Rich Text":         FlavorKindRichText,
		"Glimmer Doc":       FlavorKindGlimmerDoc,
	} {
		v, ok := catalog.LookupVariant("Editor", name)
		if !ok {
			t.Fatalf("variant %q not registered", name)
		}
		_ = v
		e := NewEditor("e-"+name, nil)
		if err := catalog.ApplyVariant(e, "Editor", name); err != nil {
			e.Close()
			t.Fatalf("ApplyVariant %q: %v", name, err)
		}
		if e.FlavorKind() != kind {
			t.Errorf("%q kind = %d, want %d", name, int(e.FlavorKind()), int(kind))
		}
		e.Close()
	}
}
