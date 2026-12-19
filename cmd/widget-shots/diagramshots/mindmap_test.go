package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestMindmapShots_DrawWhatTheyShow: every mindmap scene is a drawn mindmap the
// reader took whole, registered as a mindmap- scene, and between them the scenes
// show each element the view draws.
func TestMindmapShots_DrawWhatTheyShow(t *testing.T) {
	shots := mindmapShots()
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, name := range []string{"basic", "shapes", "deep", "wide", "markdown", "styled", "narrow"} {
		found := false
		for _, s := range shots {
			found = found || s.Name == "mindmap-"+name
		}
		if !found {
			t.Errorf("no mindmap-%s scene", name)
		}
	}
	for _, s := range shots {
		d := mindmapDoc(s)
		if d.Kind != diagram.KindMindmap || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] || !strings.HasPrefix(s.Name, "mindmap-") {
			t.Errorf("%s is not registered as a mindmap- scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{"((", "))", ")Cloud(", "{{", "[Square]", "(Rounded)", "::icon(", ":::hot", "colorBy: depth", "maxNodeWidth", "padding", "<br/>", "**Markdown**", "Seven"} {
		if !strings.Contains(all, want) {
			t.Errorf("no mindmap scene shows %q", want)
		}
	}
}
