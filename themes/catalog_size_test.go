package themes

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestCatalogPopulated guards against widget-package registrations falling
// out of the build. The exact count is informational; the floor catches a
// silent regression where a whole package stops registering.
func TestCatalogPopulated(t *testing.T) {
	const floor = 37
	all := catalog.All()
	if len(all) < floor {
		t.Fatalf("catalog.All(): got %d entries, expected at least %d — a widget package may have stopped registering", len(all), floor)
	}

	// Spot-check one widget from each group.
	for _, name := range []string{
		"BaseWidget",   // core
		"Accordion",    // containers
		"Dialog",       // dialogs
		"Label",        // display
		"DockArea",     // containers
		"Editor",       // inputs
		"GoEditor",     // inputs
		"FileExplorer", // inputs
		"Graph",        // display
		"Button",       // inputs
		"Tree",         // lists
		"Menu",         // menus
		"Diagram",      // display
	} {
		if _, ok := catalog.Get(name); !ok {
			t.Errorf("expected %q in catalog", name)
		}
	}
}

// TestCatalogBridgeFieldsPopulated guards that every catalog entry carrying
// a non-empty Category (i.e. every widget palette-eligible across at least
// one theme) supplies the bridge metadata downstream consumers — codegen,
// drop pipelines, signal connectors — need to translate the entry into Go.
// Empty-Category entries (structural primitives like BaseWidget) are
// exempt: they exist only for type addressability.
func TestCatalogBridgeFieldsPopulated(t *testing.T) {
	for _, w := range catalog.All() {
		if w.Category == "" {
			continue
		}
		if w.Constructor == "" {
			t.Errorf("%q: empty Constructor", w.Name)
		}
		if w.Qualifier == "" {
			t.Errorf("%q: empty Qualifier", w.Name)
		}
	}
}

// TestCatalogNewReturnsMatchingType verifies that every catalog entry's New
// closure returns an instance whose runtime type matches the declared Qualifier
// and Name (i.e. "*qualifier.Name"). This catches copy-paste errors where
// Constructor / Qualifier / Name drift from the closure, which would cause
// sourcetrip.catalogEmitCtor to emit a call that either panics at runtime or
// doesn't compile.
func TestCatalogNewReturnsMatchingType(t *testing.T) {
	for _, w := range catalog.All() {
		if w.New == nil || w.Qualifier == "" {
			continue
		}
		inst := w.New("test-id")
		if inst == nil {
			t.Errorf("%q: New returned nil", w.Name)
			continue
		}
		want := "*" + w.Qualifier + "." + w.Name
		if w.GoType != "" {
			want = w.GoType
		}
		got := fmt.Sprintf("%T", inst)
		if got != want {
			t.Errorf("%q: New() returned type %s, want %s — check Constructor/Qualifier/Name at registration",
				w.Name, got, want)
		}
	}
}

// TestCatalogCategoryMatchesQualifier enforces the catalog.Widget doc-comment
// rule that Category (the designer-palette group) is a known palette family,
// so a typo ("input" vs "inputs") can't silently split the palette into a
// phantom bucket. Category is a palette label, not a package path: the
// interactive tier was folded into inputs (inputs/containers/display), and
// the desktop/canvas widgets group by role — DockArea under containers,
// Editor/GoEditor/FileExplorer/OpenFileDialog under inputs, Graph/Diagram
// under display — even though their Go packages stay where they are.
//
// Structural primitives (empty Category) are exempt — they aren't shown in
// any palette so the rule doesn't apply.
func TestCatalogCategoryMatchesQualifier(t *testing.T) {
	// The palette families that share the merged inputs package.
	inputsFamilies := map[string]bool{"inputs": true, "containers": true, "display": true}
	// Cross-package groupings by role: qualifier package -> allowed categories.
	// golang is the Go editor flavor leaf (editors/golang): its
	// GoEditor widget reads as an input like the base Editor's.
	crossPackage := map[string]map[string]bool{
		"dock":    {"containers": true},
		"editors": {"inputs": true},
		"files":   {"inputs": true},
		"golang":  {"inputs": true},
		"graphs":  {"display": true},
		"uml":     {"display": true},
	}
	for _, w := range catalog.All() {
		if w.Category == "" {
			continue
		}
		if w.Qualifier == "inputs" {
			if !inputsFamilies[w.Category] {
				t.Errorf("%q: Category=%q, Qualifier=%q — inputs-package widgets group under inputs/containers/display",
					w.Name, w.Category, w.Qualifier)
			}
			continue
		}
		if allowed, ok := crossPackage[w.Qualifier]; ok {
			if !allowed[w.Category] {
				t.Errorf("%q: Category=%q, Qualifier=%q — unexpected group for this package",
					w.Name, w.Category, w.Qualifier)
			}
			continue
		}
		if w.Category != w.Qualifier {
			t.Errorf("%q: Category=%q, Qualifier=%q — Category must match Qualifier (the package directory name)",
				w.Name, w.Category, w.Qualifier)
		}
	}
}
