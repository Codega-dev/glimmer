package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestERShots_DrawWhatTheyShow: every ER scene is a drawn entity relationship
// diagram the reader took whole, registered as a scene, and between them the
// scenes show each element the view draws: every cardinality, both line kinds,
// a self-relationship, several relationships between one pair, an empty role,
// subgraphs, a direction, styles, and about eight entities in the dense one.
func TestERShots_DrawWhatTheyShow(t *testing.T) {
	shots := erShots()
	if len(shots) < 7 {
		t.Fatalf("%d ER scenes", len(shots))
	}
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindER || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "er-") {
			t.Errorf("%s is not registered as an er- scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{"PERSON ||--o{ PERSON", ": \"\"", "PERSON }o--o{ TASK", "subgraph ", "direction LR", "classDef", "style ", "string email UK", "FK, UK"} {
		if !strings.Contains(all, want) {
			t.Errorf("no ER scene shows %q", want)
		}
	}
	// The cardinalities scene has every cardinality at both ends, both line
	// kinds and the parent cardinality.
	from, to := map[diagram.Marker]bool{}, map[diagram.Marker]bool{}
	lines := map[diagram.LineKind]bool{}
	for _, e := range mermaid.Parse(srcERCardinalities).Graph.Edges {
		from[e.FromMarker], to[e.ToMarker], lines[e.Line] = true, true, true
	}
	for _, m := range []diagram.Marker{diagram.MarkerOne, diagram.MarkerZeroOrOne, diagram.MarkerOneOrMore, diagram.MarkerZeroOrMore} {
		if !from[m] || !to[m] {
			t.Errorf("the cardinalities scene lacks marker %v at an end (from %v, to %v)", m, from[m], to[m])
		}
	}
	if !from[diagram.MarkerMDParent] || !lines[diagram.LineSolid] || !lines[diagram.LineDotted] {
		t.Errorf("the cardinalities scene lacks the parent cardinality or a line kind: %v %v", from, lines)
	}
	dense := mermaid.Parse(srcERSchema)
	if n := len(dense.Graph.Nodes); n != 8 {
		t.Errorf("the dense schema has %d entities, want 8", n)
	}
}
