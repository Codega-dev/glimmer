package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestC4Shots_DrawWhatTheyShow: every C4 scene is a drawn C4 diagram the reader
// took whole, registered as a scene, and between them they show each header,
// every element type the view draws, boundaries and deployment nodes, styles,
// a link and a layout configuration.
func TestC4Shots_DrawWhatTheyShow(t *testing.T) {
	shots := c4Shots()
	if len(shots) != 7 {
		t.Fatalf("%d C4 scenes", len(shots))
	}
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	all := ""
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindC4 || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "c4-") {
			t.Errorf("%s is not registered as a c4- scene", s.Name)
		}
		all += s.Source
	}
	for _, want := range []string{"C4Context", "C4Container", "C4Component", "C4Dynamic", "C4Deployment", "Person_Ext", "SystemDb", "SystemQueue",
		"ContainerQueue", "ComponentDb", "Component_Ext", "Enterprise_Boundary", "Deployment_Node", "Node_L", "BiRel", "RelIndex", "UpdateElementStyle",
		"UpdateRelStyle", "$link", "UpdateLayoutConfig"} {
		if !strings.Contains(all, want) {
			t.Errorf("no C4 scene shows %q", want)
		}
	}
}
