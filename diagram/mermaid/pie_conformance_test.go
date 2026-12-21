package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the pie reader against Mermaid 12.4.1, in the way of
// TestConformance_Flowchart: the fixtures under testdata/conformance/pie hold
// what Mermaid's own database holds after parsing (the slices in order, the
// flag, the texts) and the options its configuration gives the renderer,
// written by testdata/conformance/gen/gen.mjs.

type pieFixture struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	Title    string `json:"title"`
	ShowData bool   `json:"showData"`
	AccTitle string `json:"accTitle"`
	AccDescr string `json:"accDescr"`
	Sections []struct {
		Label string  `json:"label"`
		Value float64 `json:"value"`
	} `json:"sections"`
	Config struct {
		TextPosition   *float64 `json:"textPosition"`
		DonutHole      *float64 `json:"donutHole"`
		LegendPosition *string  `json:"legendPosition"`
		HighlightSlice *string  `json:"highlightSlice"`
	} `json:"config"`
}

// compareFloatPtr compares an option the document set with the merged value
// Mermaid reports, which is also its default when the document set nothing.
func compareFloatPtr(name string, want *float64, got *float64, defaults ...float64) string {
	if got == nil {
		for _, d := range defaults {
			if want != nil && *want == d {
				return ""
			}
		}
		if want == nil {
			return ""
		}
		return fmt.Sprintf("%s: %v, want %v", name, "unset", *want)
	}
	if want == nil || *want != *got {
		return fmt.Sprintf("%s: %v, want %v", name, *got, want)
	}
	return ""
}

func comparePie(fx *pieFixture, d *diagram.Doc) []string {
	var diffs []string
	eq := func(name string, want, got any) {
		if fmt.Sprint(want) != fmt.Sprint(got) {
			diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, got, want))
		}
	}
	p := d.Pie
	eq("showData", fx.ShowData, p.ShowData)
	// The database holds the front matter's title only after render(), which
	// the fixtures do not run: compare the title of a document without one.
	fm, _ := d.Extras.Get("mermaid", "frontmatter")
	if yamlTitle(fm) == "" {
		eq("title", sameText(mermaidText(fx.Title)), sameText(d.Title))
	}
	eq("accTitle", sameText(mermaidText(fx.AccTitle)), sameText(d.AccTitle))
	eq("accDescr", sameText(mermaidText(fx.AccDescr)), sameText(d.AccDescr))
	var want, got []string
	for _, s := range fx.Sections {
		want = append(want, fmt.Sprintf("%s=%v", sameText(mermaidText(s.Label)), s.Value))
	}
	for _, s := range p.Slices {
		got = append(got, fmt.Sprintf("%s=%v", sameText(s.Label), s.Value))
	}
	eq("slices", want, got)
	// The options: the model holds an option the document set; Mermaid's merged
	// configuration also holds its defaults.
	if s := compareFloatPtr("textPosition", fx.Config.TextPosition, p.Settings.TextPosition, 0.75); s != "" {
		diffs = append(diffs, s)
	}
	if s := compareFloatPtr("donutHole", fx.Config.DonutHole, p.Settings.DonutHole, 0); s != "" {
		diffs = append(diffs, s)
	}
	if fx.Config.LegendPosition != nil && p.Settings.LegendPosition != *fx.Config.LegendPosition && !(p.Settings.LegendPosition == "" && *fx.Config.LegendPosition == "right") {
		diffs = append(diffs, fmt.Sprintf("legendPosition: %q, want %q", p.Settings.LegendPosition, *fx.Config.LegendPosition))
	}
	if fx.Config.HighlightSlice != nil && p.Settings.HighlightSlice != *fx.Config.HighlightSlice {
		diffs = append(diffs, fmt.Sprintf("highlightSlice: %q, want %q", p.Settings.HighlightSlice, *fx.Config.HighlightSlice))
	}
	return diffs
}

func TestConformance_Pie(t *testing.T) {
	dir := "mermaid-12.4.1/pie"
	files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "pie", dir, "*.json"))
	if len(files) == 0 {
		t.Fatalf("no fixtures in %s", dir)
	}
	n, rejected := 0, 0
	for _, f := range files {
		name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
		var fx pieFixture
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
		if d.Kind != diagram.KindPie {
			t.Errorf("%s: kind %s", name, d.Kind)
			continue
		}
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q for a text Mermaid accepts", name, rawTexts(d))
		}
		for _, x := range comparePie(&fx, d) {
			t.Errorf("%s: %s", name, x)
		}
	}
	if n != 15 {
		t.Errorf("%d fixtures, want 15", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
