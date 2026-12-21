package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestStateShots_DrawWhatTheyShow: every state scene is a drawn state diagram
// the reader took whole, and between them the scenes show each element the
// view draws: a note, a fork and a join, a choice, regions, composites, a
// self-transition, several descriptions and a style.
func TestStateShots_DrawWhatTheyShow(t *testing.T) {
	shots := stateShots()
	if len(shots) < 8 {
		t.Fatalf("%d state scenes", len(shots))
	}
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindState || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] {
			t.Errorf("%s is not registered as a scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{"note right of", "note left of", "<<fork>>", "<<join>>", "<<choice>>", "--\n", "state Active {", "Review --> Review", "Draft : ", "classDef", "style ", "direction LR"} {
		if !strings.Contains(all, want) {
			t.Errorf("no state scene shows %q", want)
		}
	}
}
