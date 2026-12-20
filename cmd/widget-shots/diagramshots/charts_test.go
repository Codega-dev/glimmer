package diagramshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestChartShots_DrawWhatTheyShow: every chart scene is a pie or XY chart the
// reader took whole and the view draws, registered as a pie- or xychart- scene,
// and between them the scenes show each element the two views draw.
func TestChartShots_DrawWhatTheyShow(t *testing.T) {
	shots := chartShots()
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	for _, name := range []string{"pie-basic", "pie-data", "pie-donut", "pie-many", "xychart-vertical", "xychart-horizontal", "xychart-mixed", "xychart-negative", "xychart-labels", "xychart-range"} {
		found := false
		for _, s := range shots {
			found = found || s.Name == name
		}
		if !found {
			t.Errorf("no %s scene", name)
		}
	}
	for _, s := range shots {
		d := mermaid.Parse(s.Source)
		pie := strings.HasPrefix(s.Name, "pie-")
		want := diagram.KindXYChart
		if pie {
			want = diagram.KindPie
		}
		if d.Kind != want || !view.Draws(d.Kind) || len(d.Raw) != 0 {
			t.Errorf("%s: kind %v, %d raw statements", s.Name, d.Kind, len(d.Raw))
		}
		if !registered[s.Name] {
			t.Errorf("%s is not registered", s.Name)
		}
		if !pie && !strings.HasPrefix(s.Name, "xychart-") {
			t.Errorf("%s is neither a pie- nor an xychart- scene", s.Name)
		}
	}
	all := ""
	for _, s := range shots {
		all += s.Source
	}
	for _, want := range []string{
		"pie showData", "donutHole", "textPosition", "legendPosition: bottom", "legendPosition: left", "highlightSlice",
		`"Nothing" : 0`, "Under one", "xychart horizontal", "bar \"", "line \"", "x-axis [", "2020 --> 2030", "y-axis \"Revenue (in $)\" 4000 --> 11000",
		"showDataLabel: true", "showDataLabelOutsideBar: true", "showTitle: false", ` "low"`, "-14", "x-axis \"Month\"",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no chart scene shows %q", want)
		}
	}
}
