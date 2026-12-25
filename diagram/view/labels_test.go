package view

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
)

// graphCorpus is every flowchart and state diagram of the wiki and Mermaid
// corpora, by name.
func graphCorpus(t *testing.T) map[string]string {
	t.Helper()
	out, _ := stateCorpus(t)
	for name, src := range wikiCorpus(t) {
		if mermaid.Parse(src).Kind == diagram.KindFlowchart {
			out["wiki/"+name] = src
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "mermaid-12.4.1", "flowchart", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no flowchart corpus: %v", err)
	}
	files, _ = sweepCorpus(files)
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
	d := mermaid.Parse(src)
	f := figureOf(t, d, nil)
	settle(f, 800)
	if f.TextSummary() != Summary(d) {
		t.Errorf("summary %q", f.TextSummary())
	}
	return f.graph.AuditRoutes()
}

// corpusAudits holds graphAudits' answer once it is complete.
var corpusAudits map[string]graphs.RouteAudit

// graphAudits audits every diagram of graphCorpus, by name, and lists the
// names in order. The two tests that read it check different counts of the
// same audit under the same theme, so the diagrams are built once.
func graphAudits(t *testing.T) (map[string]graphs.RouteAudit, []string) {
	t.Helper()
	if corpusAudits == nil {
		corpus := graphCorpus(t)
		all := make([]string, 0, len(corpus))
		for n := range corpus {
			all = append(all, n)
		}
		sort.Strings(all)
		// A wiki flowchart is audited at the same width under the same theme
		// as wikiFlowcharts builds it, and read from there.
		wiki, _ := wikiFlowcharts(t)
		audits := map[string]graphs.RouteAudit{}
		for _, n := range all {
			if w, ok := wiki[strings.TrimPrefix(n, "wiki/")]; ok && strings.HasPrefix(n, "wiki/") {
				if !w.summaryOK {
					t.Errorf("%s: summary differs from the document's", n)
				}
				audits[n] = w.audit
				continue
			}
			audits[n] = auditOf(t, corpus[n])
		}
		corpusAudits = audits
	}
	names := make([]string, 0, len(corpusAudits))
	for n := range corpusAudits {
		names = append(names, n)
	}
	sort.Strings(names)
	return corpusAudits, names
}

// TestLabels_ClearOfLinesAndLabels: across every state and flowchart diagram
// of the corpora, no label meets another label, a foreign line or a node.
func TestLabels_ClearOfLinesAndLabels(t *testing.T) {
	audits, names := graphAudits(t)
	least := corpusLeastOf(498, true)
	if len(audits) < least {
		t.Fatalf("only %d diagrams in the corpora", len(audits))
	}
	labels := 0
	for _, n := range names {
		a := audits[n]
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
	audits, names := graphAudits(t)
	for _, n := range names {
		if a := audits[n]; a.RoutesOnGroupTitles > 0 {
			t.Errorf("%s: %d lines through a group title", n, a.RoutesOnGroupTitles)
		}
	}
}
