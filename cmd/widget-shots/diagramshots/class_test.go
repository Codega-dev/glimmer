package diagramshots

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestClassShotSources_MatchCorpus: the wiki scene is that corpus file, byte for
// byte, so the shot shows the anonymised corpus and nothing else.
func TestClassShotSources_MatchCorpus(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "diagram", "mermaid", "testdata", "corpus", "wiki", "wiki-26.mmd"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != srcClassWiki {
		t.Error("the shot's copy differs from the corpus file")
	}
}

// TestClassShots_DrawWhatTheyShow: every class scene is a drawn class diagram the
// reader took whole, and between them the scenes show each element the view
// draws: every relation kind, cardinalities, a loop, two lines between a pair, a
// lollipop, namespaces (nested), notes (free, attached and in a namespace),
// every member classifier, generics, annotations, a direction, styles and links.
func TestClassShots_DrawWhatTheyShow(t *testing.T) {
	shots := classShots()
	if len(shots) < 7 {
		t.Fatalf("%d class scenes", len(shots))
	}
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	all := ""
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindClass || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "class-") {
			t.Errorf("%s is not registered as a class- scene", s.Name)
		}
		all += s.Source
	}
	for _, want := range []string{
		"<|--", "--|>", "*--", "o--", "-->", " -- ", "..>", "..|>", " .. ", "<|--|>", "()--",
		`"1" --> "0..*"`, "namespace Shop.Billing", "namespace Core", "note \"", "note for",
		"<<abstract>>", "<<service>>", "~T~", "*\n", "$\n", "direction LR", "classDef", "style ", ":::", "link ", "callback ",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no class scene shows %q", want)
		}
	}
	for _, want := range []string{"Worker --> Worker", "Worker ..> Queue", `"1" o-- "0..*"`} {
		if !strings.Contains(all, want) {
			t.Errorf("no class scene shows %q", want)
		}
	}
	// The relations scene has every kind of end at least once.
	ends := map[diagram.Marker]bool{}
	dotted := false
	for _, e := range mermaid.Parse(srcClassRelations).Graph.Edges {
		ends[e.FromMarker], ends[e.ToMarker] = true, true
		dotted = dotted || e.Line == diagram.LineDotted
	}
	for _, m := range []diagram.Marker{diagram.MarkerTriangleOpen, diagram.MarkerDiamondFilled, diagram.MarkerDiamondOpen, diagram.MarkerArrow, diagram.MarkerNone} {
		if !ends[m] {
			t.Errorf("the relations scene lacks marker %v", m)
		}
	}
	if !dotted {
		t.Error("the relations scene has no dashed line")
	}
}
