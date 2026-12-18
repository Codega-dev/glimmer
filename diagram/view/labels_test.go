package view

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
)

// graphCorpus is every flowchart and state diagram of the wiki and Mermaid
// corpora, by name.
func graphCorpus(t *testing.T) map[string]string {
	t.Helper()
	out := stateCorpus(t)
	for name, src := range wikiCorpus(t) {
		if mermaid.Parse(src).Kind == diagram.KindFlowchart {
			out["wiki/"+name] = src
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "mermaid-12.4.1", "flowchart", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no flowchart corpus: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if mermaid.Parse(string(b)).Kind == diagram.KindFlowchart {
			out["mermaid/flowchart/"+filepath.Base(f)] = string(b)
		}
	}
	return out
}

// auditOf builds src, settles it at width 800 and audits its labels.
func auditOf(t *testing.T, src string) graphs.RouteAudit {
	t.Helper()
	f := figureOf(t, mermaid.Parse(src), nil)
	settle(f, 800)
	return f.graph.AuditRoutes()
}

// labelFallbacks are the corpus diagrams where a label still meets a line or a
// node, with how many labels do. Every other diagram has none. Before labels of
// side-by-side edges went to the outer sides of their lines, 24 diagrams had 67
// labels on a foreign line; now it is 15 diagrams and 22 labels.
var labelFallbacks = map[string]struct {
	hits int
	why  string
}{
	"mermaid/003.mmd":  {1, "a route longer than its neighbours crosses the one clear stretch of this label's own line"},
	"mermaid/004.mmd":  {1, "same: no clear stretch on the label's own route"},
	"mermaid/014.mmd":  {1, "same: no clear stretch on the label's own route"},
	"mermaid/061.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/062.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/063.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/066.mmd":  {3, "no clear stretch on the labels' own routes"},
	"mermaid/088.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/089.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/090.mmd":  {1, "three edges join one pair: the one between the outer two keeps the sliding placement"},
	"mermaid/093.mmd":  {3, "no clear stretch on the labels' own routes"},
	"wiki/wiki-15.mmd": {2, "no clear stretch on the labels' own routes"},
	"wiki/wiki-17.mmd": {2, "no clear stretch on the labels' own routes"},
	"wiki/wiki-18.mmd": {1, "no clear stretch on the label's own route"},
	"wiki/wiki-24.mmd": {2, "a label on a node box and one on a foreign line, where the routes leave no clear stretch"},
}

// TestLabels_ClearOfLinesAndLabels: across every state and flowchart diagram
// of the corpora, no label meets another label, a foreign line or a node,
// except in the diagrams labelFallbacks lists, which may not get worse.
func TestLabels_ClearOfLinesAndLabels(t *testing.T) {
	corpus := graphCorpus(t)
	if len(corpus) < 400 {
		t.Fatalf("only %d diagrams in the corpora", len(corpus))
	}
	var names []string
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	labels, hitFiles, hits := 0, 0, 0
	for _, n := range names {
		a := auditOf(t, corpus[n])
		labels += a.Labels
		got := a.LabelsOnEdges + a.LabelsOnLabels + a.LabelsOnNodes
		if got > 0 {
			hitFiles++
			hits += got
		}
		allowed := labelFallbacks[n]
		if got > allowed.hits {
			t.Errorf("%s: %d labels on lines, labels or nodes (%+v), %d allowed", n, got, a, allowed.hits)
		}
		if a.LabelsOnLabels > 0 {
			t.Errorf("%s: %d labels on another label", n, a.LabelsOnLabels)
		}
	}
	t.Logf("%d labels in %d diagrams; %d diagrams with %d labels on a line or node", labels, len(names), hitFiles, hits)
}

// TestRoutes_NeverThroughAGroupTitle: across every state and flowchart diagram
// of the corpora, no line runs through the title text of a group. Before group
// titles steered the router, seven diagrams had a line through one.
func TestRoutes_NeverThroughAGroupTitle(t *testing.T) {
	corpus := graphCorpus(t)
	var names []string
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if a := auditOf(t, corpus[n]); a.RoutesOnGroupTitles > 0 {
			t.Errorf("%s: %d lines through a group title", n, a.RoutesOnGroupTitles)
		}
	}
}
