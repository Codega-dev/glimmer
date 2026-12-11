package golang

import (
	"github.com/ricochet2200/glimmer/editors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestGoEditor_PrintfAnalyzer_EndToEnd seeds a Go editor with a printf
// verb mismatch and confirms the analyzer-driven validator surfaces a
// diagnostic on it.
func TestGoEditor_PrintfAnalyzer_EndToEnd(t *testing.T) {
	e := NewGoEditor("e")
	defer e.Close()
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Sprintf(\"%d\", \"hello\")\n}\n"
	e.Doc = GoFlavor{}.Parse(src)
	if l, ok := e.OpLog.(*editors.LocalOpLog); ok {
		l.SetDoc(e.Doc)
	}
	e.ValidateNow()
	gotPrintf := false
	for _, d := range e.Diagnostics {
		if d.Source == "printf" {
			gotPrintf = true
		}
	}
	if !gotPrintf {
		t.Fatalf("expected at least one `printf` diagnostic; got %+v", e.Diagnostics)
	}
}

// TestGoEditor_GofmtClearsParserDiagnostic confirms gofmt round-trips
// well-formed-but-poorly-indented source AND preserves the analyzers'
// validators on the resulting doc.
func TestGoEditor_GofmtRoundTrip_AnalyzersStillRun(t *testing.T) {
	e := NewGoEditor("e")
	defer e.Close()
	src := "package main\nimport \"fmt\"\nfunc main(){fmt.Sprintf(\"%d\",\"x\")}"
	e.Doc = GoFlavor{}.Parse(src)
	if l, ok := e.OpLog.(*editors.LocalOpLog); ok {
		l.SetDoc(e.Doc)
	}
	if !goFormat(e) {
		t.Fatal("goFormat should report handled")
	}
	if e.Source() == src {
		t.Fatalf("gofmt should have rewritten the source; got %q unchanged", src)
	}
	e.ValidateNow()
	gotPrintf := false
	for _, d := range e.Diagnostics {
		if d.Source == "printf" {
			gotPrintf = true
		}
	}
	if !gotPrintf {
		t.Fatalf("printf analyzer should still flag the formatted doc; got %+v", e.Diagnostics)
	}
}

// TestGoEditor_KeymapWiredEndToEnd confirms the editor routes Go-flavor
// keys (Tab inserts \t, Enter auto-indents) through the live keymap
// dispatch path, not just by calling helper functions directly.
func TestGoEditor_KeymapWiredEndToEnd(t *testing.T) {
	e := NewGoEditor("e")
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	// Tab → \t inserted via keymap.
	if !e.Flavor.Keymap().Match(core.KeyTab, 0, e) {
		t.Fatal("Tab binding should match")
	}
	if got := e.Source(); got != "\t" {
		t.Fatalf("after Tab through keymap: got %q want %q", got, "\t")
	}
}
