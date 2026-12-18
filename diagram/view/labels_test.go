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

// TestLabels_ClearOfLinesAndLabels: across every state and flowchart diagram
// of the corpora, no label meets another label, a foreign line or a node.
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
	labels := 0
	for _, n := range names {
		a := auditOf(t, corpus[n])
		labels += a.Labels
		if a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes > 0 {
			t.Errorf("%s: labels on lines, labels or nodes: %+v", n, a)
		}
	}
	t.Logf("%d labels in %d diagrams", labels, len(names))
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
