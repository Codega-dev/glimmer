package themes

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestLightThemeIncludesAllRegistered(t *testing.T) {
	th := Light()
	for _, w := range catalog.All() {
		if !th.WidgetSet.Includes(w.Name) {
			t.Errorf("Light().WidgetSet missing %q", w.Name)
		}
	}
}

func TestDarkThemeIncludesAllRegistered(t *testing.T) {
	th := Dark()
	for _, w := range catalog.All() {
		if !th.WidgetSet.Includes(w.Name) {
			t.Errorf("Dark().WidgetSet missing %q", w.Name)
		}
	}
}

// TestSingleVocabularyCategories pins the single catalog vocabulary: names
// and groups come from catalog.Register, never from a theme overlay.
func TestSingleVocabularyCategories(t *testing.T) {
	for name, category := range map[string]string{
		"DockArea":       "containers",
		"Editor":         "inputs",
		"GoEditor":       "inputs",
		"FileExplorer":   "inputs",
		"OpenFileDialog": "inputs",
		"Graph":          "display",
		"Diagram":        "display",
	} {
		w, ok := catalog.Get(name)
		if !ok {
			t.Errorf("catalog missing %q", name)
			continue
		}
		if w.Category != category {
			t.Errorf("%q Category: got %q, want %q", name, w.Category, category)
		}
	}
}
