package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestArchitectureShots_DrawWhatTheyShow: every architecture scene is a drawn diagram
// the reader took whole, on a canvas of the figure and the inset round it, and
// between them the scenes show each element the view draws and every pair of sides.
func TestArchitectureShots_DrawWhatTheyShow(t *testing.T) {
	shots := architectureShots()
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, name := range []string{"basic", "groups", "junctions", "icons", "edges", "align", "unconnected", "narrow"} {
		found := false
		for _, s := range shots {
			found = found || s.Name == "architecture-"+name
		}
		if !found || !registered["architecture-"+name] {
			t.Errorf("no architecture-%s scene", name)
		}
	}
	all := ""
	pairs := map[[2]diagram.Side]bool{}
	for _, s := range shots {
		all += s.Source
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindArchitecture || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, raw statements %v", s.Name, d.Kind, d.Raw)
			continue
		}
		for _, e := range d.Graph.Edges {
			pairs[[2]diagram.Side{e.FromSide, e.ToSide}] = true
		}
		sz := view.Build(d, nil).Measure(render.Constraints{MaxW: 4000})
		if narrow := s.Name == "architecture-narrow"; narrow != (sz.W+16 > s.W) || !narrow && (sz.W+16 != s.W || sz.H+16 != s.H) {
			t.Errorf("%s: the canvas is %d x %d, the figure %d x %d", s.Name, s.W, s.H, sz.W, sz.H)
		}
	}
	if len(pairs) != 16 {
		t.Errorf("the scenes show %d pairs of sides", len(pairs))
	}
	for _, want := range []string{"title ", "group ", " in region", "junction ", "(cloud)", "(database)", "(disk)", "(internet)", "(server)", "logos:", "service model \"", "{group}", "align row", "align column", "-->", "<--", "<-->", " -- ", "]->", "]- "} {
		if !strings.Contains(all, want) {
			t.Errorf("no architecture scene shows %q", want)
		}
	}
}
