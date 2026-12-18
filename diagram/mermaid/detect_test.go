package mermaid

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Every detector of Mermaid 12.4.1, with a header that selects it. The test
// also requires each detector in the list to be reached, so adding a keyword
// without a sample fails.
func TestDetect_AllKeywords(t *testing.T) {
	cases := []struct {
		id   string
		src  string
		kind diagram.Kind
		kw   string
	}{
		{"error", "error", diagram.KindUnsupported, "error"},
		{"---", "--- \nnot closed", diagram.KindUnsupported, "---"},
		{"flowchart-elk", "flowchart-elk TD\nA-->B", diagram.KindFlowchart, "flowchart-elk"},
		{"mindmap", "mindmap\n  root", diagram.KindMindmap, "mindmap"},
		{"architecture", "architecture-beta\n", diagram.KindArchitecture, "architecture-beta"},
		{"agentflow", "agentflow-beta\n", diagram.KindUnsupported, "agentflow-beta"},
		{"c4", "C4Context\n", diagram.KindC4, "C4Context"},
		{"kanban", "kanban\n", diagram.KindUnsupported, "kanban"},
		{"classDiagram", "classDiagram-v2\n", diagram.KindClass, "classDiagram-v2"},
		{"er", "erDiagram\n", diagram.KindER, "erDiagram"},
		{"gantt", "gantt\n", diagram.KindGantt, "gantt"},
		{"info", "info showInfo\n", diagram.KindUnsupported, "info"},
		{"pie", "pie showData\n", diagram.KindPie, "pie"},
		{"requirement", "requirementDiagram\n", diagram.KindUnsupported, "requirementDiagram"},
		{"sequence", "sequenceDiagram\n", diagram.KindSequence, "sequenceDiagram"},
		{"swimlanes", "swimlane-beta LR;A-->B;", diagram.KindUnsupported, "swimlane-beta"},
		{"flowchart-v2", "graph TD\nA-->B", diagram.KindFlowchart, "graph"},
		{"timeline", "timeline\n", diagram.KindUnsupported, "timeline"},
		{"git", "gitGraph\n", diagram.KindUnsupported, "gitGraph"},
		{"stateDiagram", "stateDiagram-v2\n", diagram.KindState, "stateDiagram-v2"},
		{"journey", "journey\n", diagram.KindUnsupported, "journey"},
		{"quadrantChart", "quadrantChart\n", diagram.KindUnsupported, "quadrantChart"},
		{"sankey", "sankey-beta\n", diagram.KindSankey, "sankey-beta"},
		{"packet", "packet-beta\n", diagram.KindUnsupported, "packet-beta"},
		{"xychart", "xychart-beta\n", diagram.KindXYChart, "xychart-beta"},
		{"block", "block-beta\n", diagram.KindBlock, "block-beta"},
		{"eventmodeling", "eventmodeling\n", diagram.KindUnsupported, "eventmodeling"},
		{"treeView", "treeView-beta\n", diagram.KindUnsupported, "treeView-beta"},
		{"radar", "radar-beta\n", diagram.KindUnsupported, "radar-beta"},
		{"ishikawa", "Ishikawa-beta\n", diagram.KindUnsupported, "Ishikawa-beta"},
		{"treemap", "treemap-beta\n", diagram.KindUnsupported, "treemap-beta"},
		{"railroad", "Railroad-Beta\n", diagram.KindUnsupported, "Railroad-Beta"},
		{"railroadEbnf", "railroad-ebnf-beta\n", diagram.KindUnsupported, "railroad-ebnf-beta"},
		{"railroadAbnf", "railroad-abnf-beta\n", diagram.KindUnsupported, "railroad-abnf-beta"},
		{"railroadPeg", "railroad-peg-beta\n", diagram.KindUnsupported, "railroad-peg-beta"},
		{"venn", "venn-beta\n", diagram.KindUnsupported, "venn-beta"},
		{"wardley", "Wardley-Beta\n", diagram.KindUnsupported, "Wardley-Beta"},
		{"cynefin", "cynefin-beta:\n", diagram.KindUnsupported, "cynefin-beta"},
		{"usecase", "usecase-beta\n", diagram.KindUnsupported, "usecase-beta"},
	}
	reached := map[string]bool{}
	for _, c := range cases {
		id, kind, kw := detectID(newFrame(c.src).pre)
		if id != c.id || kind != c.kind || kw != c.kw {
			t.Errorf("%q: got (%s, %s, %q), want (%s, %s, %q)", c.src, id, kind, kw, c.id, c.kind, c.kw)
		}
		reached[id] = true
	}
	for _, d := range detectors {
		if !reached[d.id] {
			t.Errorf("detector %q has no sample", d.id)
		}
	}
}

func TestDetect_FramingAndOrder(t *testing.T) {
	cases := []struct {
		name string
		src  string
		kind diagram.Kind
		kw   string
	}{
		{"front matter, directive, comment, blank lines first",
			"---\ntitle: T\n---\n%%{init: {}}%%\n%% note\n\n  stateDiagram-v2\n", diagram.KindState, "stateDiagram-v2"},
		{"leading blank line and indent", "\n   \n  graph LR\nA-->B", diagram.KindFlowchart, "graph"},
		{"case matters for most keywords", "StateDiagram-v2\n", diagram.KindUnsupported, "StateDiagram-v2"},
		{"C4 is anchored for C4Context only: a flowchart naming C4Container is C4", "graph TD\nA[C4Container]", diagram.KindC4, "graph"},
		{"info is tried before flowchart", "information\n", diagram.KindUnsupported, "information"},
		{"pie matches by prefix", "pieChart\n", diagram.KindPie, "pieChart"},
		{"swimlane word boundary", "swimlane-betaX\n", diagram.KindUnsupported, "swimlane-betaX"},
		{"unknown keyword", "wibble\n", diagram.KindUnsupported, "wibble"},
		{"empty", "", diagram.KindUnsupported, ""},
	}
	for _, c := range cases {
		kind, kw := Detect(c.src)
		if kind != c.kind || kw != c.kw {
			t.Errorf("%s: Detect = (%s, %q), want (%s, %q)", c.name, kind, kw, c.kind, c.kw)
		}
	}
}

func TestDetect_SniffAndCapabilities(t *testing.T) {
	c := codec{}
	for src, want := range map[string]bool{
		"graph TD\nA-->B": true, "stateDiagram-v2\n": true, "timeline\n": true,
		"wibble": false, "": false, "error": false, "--- \nopen": false,
	} {
		if got := c.Sniff(src); got != want {
			t.Errorf("Sniff(%q) = %v, want %v", src, got, want)
		}
	}
	caps := c.Capabilities()
	// The kinds are sorted by name, so which comes first changes as readers are added.
	for _, k := range []diagram.Kind{diagram.KindFlowchart, diagram.KindState, diagram.KindER, diagram.KindClass} {
		if !slices.Contains(caps.Kinds, k) {
			t.Errorf("Capabilities lack %s: %+v", k, caps)
		}
	}
	if caps.Positions != diagram.PositionsComment {
		t.Errorf("Capabilities = %+v", caps)
	}
	if got, ok := diagram.Lookup("mermaid"); !ok || got.Name() != "mermaid" {
		t.Error("the codec is not registered")
	}
}
