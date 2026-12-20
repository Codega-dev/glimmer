package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestBlockShots_DrawWhatTheyShow: every block scene is a drawn block diagram the
// reader took whole, registered as a block- scene, and between them the scenes show
// each element the view draws.
func TestBlockShots_DrawWhatTheyShow(t *testing.T) {
	shots := blockShots()
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, name := range []string{"basic", "spans", "nested", "shapes", "arrows", "edges", "styled", "narrow"} {
		found := false
		for _, s := range shots {
			found = found || s.Name == "block-"+name
		}
		if !found {
			t.Errorf("no block-%s scene", name)
		}
	}
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindBlock || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "block-") {
			t.Errorf("%s is not registered as a block- scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{"columns", ":2", "space", "block:", "<[", "(up)", "(left)", "(x)", "(y)", "-->", "--o", "==>", "-.->", "-- \"", "classDef", "class ", "style ", "stroke-dasharray", "((", "{{", "[(", "[[", "(["} {
		if !strings.Contains(all, want) {
			t.Errorf("no block scene shows %q", want)
		}
	}
}
