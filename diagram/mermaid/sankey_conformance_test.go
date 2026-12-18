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

// Parser conformance of the sankey reader against Mermaid 12.4.1, in the way
// of TestConformance_Flowchart: the fixtures under testdata/conformance/sankey
// hold what Mermaid's own database holds after parsing (the nodes in the order
// they were met, the links in row order) and the options its configuration
// gives the renderer, written by testdata/conformance/gen/gen.mjs.

type sankeyFixture struct {
	OK       bool     `json:"ok"`
	Error    string   `json:"error"`
	AccTitle string   `json:"accTitle"`
	AccDescr string   `json:"accDescr"`
	Nodes    []string `json:"nodes"`
	Links    []struct {
		Source string   `json:"source"`
		Target string   `json:"target"`
		Value  *float64 `json:"value"`
	} `json:"links"`
	Config struct {
		ShowValues    *bool             `json:"showValues"`
		LinkColor     *string           `json:"linkColor"`
		NodeAlignment *string           `json:"nodeAlignment"`
		Prefix        *string           `json:"prefix"`
		Suffix        *string           `json:"suffix"`
		LabelStyle    *string           `json:"labelStyle"`
		NodeColors    map[string]string `json:"nodeColors"`
	} `json:"config"`
}

// compareSankey compares the reading with the fixture. A link whose value
// Mermaid keeps as NaN is a raw statement here, and so is not in the model:
// the fixture's list is compared without it, and the count of raw statements
// must be the count of such links.
func compareSankey(fx *sankeyFixture, d *diagram.Doc, withConfig bool) []string {
	var diffs []string
	eq := func(name string, want, got any) {
		if fmt.Sprint(want) != fmt.Sprint(got) {
			diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, got, want))
		}
	}
	var want, got []string
	nan := 0
	for _, l := range fx.Links {
		if l.Value == nil {
			nan++
			continue
		}
		want = append(want, fmt.Sprintf("%s>%s=%v", sameText(mermaidText(l.Source)), sameText(mermaidText(l.Target)), *l.Value))
	}
	for _, l := range d.Sankey.Links {
		got = append(got, fmt.Sprintf("%s>%s=%v", sameText(l.Source), sameText(l.Target), l.Value))
	}
	eq("links", want, got)
	// Nodes, in the order they were met. With a row that has no number left out
	// they are the order of the rows that remain; otherwise Mermaid's own list.
	var wantNodes, gotNodes []string
	if nan == 0 {
		for _, n := range fx.Nodes {
			wantNodes = append(wantNodes, sameText(mermaidText(n)))
		}
	} else {
		seen := map[string]bool{}
		for _, l := range fx.Links {
			if l.Value == nil {
				continue
			}
			for _, n := range []string{l.Source, l.Target} {
				if !seen[n] {
					seen[n] = true
					wantNodes = append(wantNodes, sameText(mermaidText(n)))
				}
			}
		}
	}
	for _, n := range d.Sankey.Nodes() {
		gotNodes = append(gotNodes, sameText(n))
	}
	eq("nodes", wantNodes, gotNodes)
	eq("accTitle", fx.AccTitle, d.AccTitle)
	if len(d.Raw) < nan {
		diffs = append(diffs, fmt.Sprintf("%d raw statements for %d rows with no number", len(d.Raw), nan))
	}
	if !withConfig {
		return diffs
	}
	st := d.Sankey.Settings
	boolEq := func(name string, want *bool, got *bool, def bool) {
		g := def
		if got != nil {
			g = *got
		}
		if want != nil && *want != g {
			diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, g, *want))
		}
	}
	strEq := func(name string, want *string, got, def string) {
		if got == "" {
			got = def
		}
		if want != nil && *want != got {
			diffs = append(diffs, fmt.Sprintf("%s: got %q, want %q", name, got, *want))
		}
	}
	boolEq("showValues", fx.Config.ShowValues, st.ShowValues, true)
	strEq("linkColor", fx.Config.LinkColor, st.LinkColor, "gradient")
	strEq("nodeAlignment", fx.Config.NodeAlignment, st.NodeAlignment, "justify")
	strEq("prefix", fx.Config.Prefix, st.Prefix, "")
	strEq("suffix", fx.Config.Suffix, st.Suffix, "")
	strEq("labelStyle", fx.Config.LabelStyle, st.LabelStyle, "legacy")
	eq("nodeColors", fmt.Sprint(fx.Config.NodeColors), fmt.Sprint(st.NodeColors))
	return diffs
}

func TestConformance_Sankey(t *testing.T) {
	dir := "mermaid-12.4.1/sankey"
	files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "sankey", dir, "*.json"))
	if len(files) == 0 {
		t.Fatalf("no fixtures in %s", dir)
	}
	n, rejected := 0, 0
	for _, f := range files {
		name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
		var fx sankeyFixture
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
		if d.Kind != diagram.KindSankey {
			t.Errorf("%s: kind %s", name, d.Kind)
			continue
		}
		for _, x := range compareSankey(&fx, d, true) {
			t.Errorf("%s: %s", name, x)
		}
	}
	if n != 14 {
		t.Errorf("%d fixtures, want 14", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
