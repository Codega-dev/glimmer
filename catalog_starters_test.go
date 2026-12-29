package glimmer_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"

	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)

// TestCatalogStartersResolve checks that every registered widget with a
// non-empty Starter can be given that Starter: New followed by
// ApplyStarter returns nil.
func TestCatalogStartersResolve(t *testing.T) {
	for _, w := range catalog.All() {
		if len(w.Starter.Fields) == 0 && len(w.Starter.Children) == 0 {
			continue
		}
		if w.New == nil {
			t.Errorf("%s: non-empty Starter but no New", w.Name)
			continue
		}
		inst := w.New("starter-test")
		if err := catalog.ApplyStarter(inst, w.Name); err != nil {
			t.Errorf("%s: ApplyStarter: %v", w.Name, err)
		}
	}
}
