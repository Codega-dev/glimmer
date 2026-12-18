package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestSequenceShots_DrawWhatTheyShow: every sequence scene is a drawn sequence
// diagram the reader took whole, registered as a sequence- scene, and between
// them the scenes show each element the view draws.
func TestSequenceShots_DrawWhatTheyShow(t *testing.T) {
	shots := sequenceShots()
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, name := range []string{"basic", "kinds", "arrows", "activations", "fragments", "notes", "boxes", "create-destroy", "autonumber", "wiki"} {
		found := false
		for _, s := range shots {
			found = found || s.Name == "sequence-"+name
		}
		if !found {
			t.Errorf("no sequence-%s scene", name)
		}
	}
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindSequence || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "sequence-") {
			t.Errorf("%s is not registered as a sequence- scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{
		`"type": "boundary"`, `"type": "control"`, `"type": "entity"`, `"type": "database"`, `"type": "collections"`, `"type": "queue"`, "actor ",
		"-->>", "-x", "-)", `-|\`, "-|/", `-\\`, "-//", "/|-", "<<->>", "<<-->>", "->>()", "->>+", "->>-", "activate ",
		"loop ", "alt ", "else ", "opt ", "par ", "and ", "critical ", "option ", "break ", "rect rgb(", "rect rgba(",
		"Note left of", "Note right of", "Note over A,", "<br/>", "wrap:", "box Aqua", "box rgba(", "create participant", "create actor", "destroy ",
		"autonumber off", "autonumber 10 5", "mirrorActors: false", "link A:", "links B:",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no sequence scene shows %q", want)
		}
	}
}
