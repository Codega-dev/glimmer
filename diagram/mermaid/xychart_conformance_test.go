package mermaid

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the xychart reader against Mermaid 12.4.1, in the way
// of TestConformance_Flowchart: the fixtures under testdata/conformance/xychart
// hold what Mermaid's own database holds after parsing (the axes with the
// ranges and categories it derived, the plots with their data) and the options
// its configuration gives the renderer, written by
// testdata/conformance/gen/gen.mjs. The model is compared through
// diagram.XYChart.Resolve, which derives the same things.

type xyFxAxis struct {
	Type       string   `json:"type"`
	Title      string   `json:"title"`
	Categories []string `json:"categories"`
	Min        *float64 `json:"min"`
	Max        *float64 `json:"max"`
}

type xyFixture struct {
	OK          bool       `json:"ok"`
	Error       string     `json:"error"`
	Title       string     `json:"title"`
	AccTitle    string     `json:"accTitle"`
	AccDescr    string     `json:"accDescr"`
	Orientation string     `json:"orientation"`
	XAxis       xyFxAxis   `json:"xAxis"`
	YAxis       xyFxAxis   `json:"yAxis"`
	Plots       []xyFxPlot `json:"plots"`
	Config      struct {
		ShowDataLabel           *bool `json:"showDataLabel"`
		ShowDataLabelOutsideBar *bool `json:"showDataLabelOutsideBar"`
		ShowLegend              *bool `json:"showLegend"`
		ShowTitle               *bool `json:"showTitle"`
	} `json:"config"`
}

type xyFxPlot struct {
	Type        string          `json:"type"`
	Title       string          `json:"title"`
	Data        [][]interface{} `json:"data"`
	PointLabels []string        `json:"pointLabels"`
}

func fxFloat(p *float64) string {
	if p == nil {
		return "null"
	}
	return fmt.Sprint(*p)
}

func finiteStr(f float64) string {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return "null"
	}
	return fmt.Sprint(f)
}

var emptyAccDescrRe = regexp.MustCompile(`^\s*accDescr\s*\{\s*\}\s*;?\s*$`)

func compareXY(fx *xyFixture, d *diagram.Doc, withConfig bool) []string {
	var diffs []string
	eq := func(name string, want, got any) {
		if fmt.Sprint(want) != fmt.Sprint(got) {
			diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, got, want))
		}
	}
	xy := d.XY
	r := xy.Resolve()
	// The database holds the front matter's title only after render(), which
	// the fixtures do not run: compare the title of a document without one.
	if fm, _ := d.Extras.Get("mermaid", "frontmatter"); yamlTitle(fm) == "" {
		eq("title", sameText(mermaidText(fx.Title)), sameText(d.Title))
	}
	eq("accTitle", sameText(mermaidText(fx.AccTitle)), sameText(d.AccTitle))
	eq("accDescr", sameText(mermaidText(fx.AccDescr)), sameText(d.AccDescr))
	axis := func(name string, want xyFxAxis, got diagram.XYAxisResolved) {
		eq(name+" title", sameText(mermaidText(want.Title)), sameText(got.Title))
		if want.Type == "band" {
			if !got.Band {
				diffs = append(diffs, name+": want a band axis")
				return
			}
			var cats []string
			for _, c := range got.Categories {
				cats = append(cats, sameText(c))
			}
			var wc []string
			for _, c := range want.Categories {
				wc = append(wc, sameText(mermaidText(c)))
			}
			eq(name+" categories", wc, cats)
			return
		}
		if got.Band {
			diffs = append(diffs, name+": want a linear axis")
			return
		}
		eq(name+" min", fxFloat(want.Min), finiteStr(got.Min))
		eq(name+" max", fxFloat(want.Max), finiteStr(got.Max))
	}
	axis("x", fx.XAxis, r.X)
	axis("y", fx.YAxis, r.Y)
	if len(fx.Plots) != len(r.Plots) {
		diffs = append(diffs, fmt.Sprintf("%d plots, want %d", len(r.Plots), len(fx.Plots)))
	} else {
		for i, w := range fx.Plots {
			g := r.Plots[i]
			kind := "bar"
			if g.Kind == diagram.XYLine {
				kind = "line"
			}
			eq(fmt.Sprintf("plot %d type", i), w.Type, kind)
			eq(fmt.Sprintf("plot %d title", i), sameText(mermaidText(w.Title)), sameText(g.Name))
			var wd, gd []string
			for _, p := range w.Data {
				y := "null"
				if p[1] != nil {
					y = fmt.Sprint(p[1])
				}
				wd = append(wd, fmt.Sprintf("%v=%s", sameText(mermaidText(fmt.Sprint(p[0]))), y))
			}
			for _, p := range g.Data {
				y := "null"
				if p.Has {
					y = fmt.Sprint(p.Value)
				}
				gd = append(gd, fmt.Sprintf("%v=%s", sameText(p.X), y))
			}
			eq(fmt.Sprintf("plot %d data", i), wd, gd)
			var wl, gl []string
			for _, l := range w.PointLabels {
				wl = append(wl, sameText(mermaidText(l)))
			}
			for _, l := range g.PointLabels {
				gl = append(gl, sameText(l))
			}
			eq(fmt.Sprintf("plot %d labels", i), wl, gl)
		}
	}
	horizontal := "vertical"
	if xy.Horizontal() {
		horizontal = "horizontal"
	}
	if withConfig {
		eq("orientation", fx.Orientation, horizontal)
		boolEq := func(name string, want *bool, got *bool, def bool) {
			g := def
			if got != nil {
				g = *got
			}
			if want != nil && *want != g {
				diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, g, *want))
			}
		}
		boolEq("showDataLabel", fx.Config.ShowDataLabel, xy.Settings.ShowDataLabel, false)
		boolEq("showDataLabelOutsideBar", fx.Config.ShowDataLabelOutsideBar, xy.Settings.ShowDataLabelOutsideBar, false)
		boolEq("showLegend", fx.Config.ShowLegend, xy.Settings.ShowLegend, true)
		boolEq("showTitle", fx.Config.ShowTitle, xy.Settings.ShowTitle, true)
	}
	for _, r := range d.Raw {
		if !emptyAccDescrRe.MatchString(r.Text) {
			diffs = append(diffs, fmt.Sprintf("raw statement %q for a text Mermaid accepts", r.Text))
		}
	}
	return diffs
}

func TestConformance_XYChart(t *testing.T) {
	dir := "mermaid-12.4.1/xychart"
	files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "xychart", dir, "*.json"))
	if len(files) == 0 {
		t.Fatalf("no fixtures in %s", dir)
	}
	n, rejected := 0, 0
	for _, f := range files {
		name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
		var fx xyFixture
		b, err := os.ReadFile(f)
		if err == nil {
			err = json.Unmarshal(b, &fx)
		}
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		src := readFile(t, filepath.Join("testdata", "corpus", dir, strings.TrimSuffix(filepath.Base(f), ".json")+".mmd"))
		d := mustParse(t, src)
		n++
		if !fx.OK {
			rejected++
			if len(d.Raw) == 0 {
				t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
			}
			continue
		}
		if d.Kind != diagram.KindXYChart {
			t.Errorf("%s: kind %s", name, d.Kind)
			continue
		}
		for _, x := range compareXY(&fx, d, true) {
			t.Errorf("%s: %s", name, x)
		}
	}
	if n != 70 {
		t.Errorf("%d fixtures, want 70", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
