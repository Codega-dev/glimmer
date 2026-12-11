package editors

import (
	"testing"
)

func TestGutterWidth_NoGutterFlavor(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	if got := e.gutterWidth(); got != 0 {
		t.Fatalf("PlainTextFlavor has no gutter; got width %d", got)
	}
}

func TestGutterWidth_GutterFlavor_NonZero(t *testing.T) {
	e := NewEditorFromSource("e", "package main\nfunc main() {}", lineGutterFlavor())
	defer e.Close()
	if got := e.gutterWidth(); got == 0 {
		t.Fatalf("gutter flavor should have a non-zero gutter")
	}
}

func TestGutterWidth_GrowsWithLineCount(t *testing.T) {
	short := NewEditorFromSource("s", "a\nb", lineGutterFlavor())
	defer short.Close()
	long := NewEditorFromSource("l", makeLines(150), lineGutterFlavor())
	defer long.Close()
	sw := short.gutterWidth()
	lw := long.gutterWidth()
	if lw <= sw {
		t.Fatalf("150-line doc gutter (%d) should be wider than 2-line (%d)", lw, sw)
	}
}

func TestGutter_LayoutCacheShiftsByGutterWidth(t *testing.T) {
	e := NewEditorFromSource("e", "abc\ndef", lineGutterFlavor())
	defer e.Close()
	// Force a layout pass.
	e.Layout(e.Bounds())
	st := e.themedStyle()
	gw := e.gutterWidth()
	if gw == 0 {
		t.Fatal("expected non-zero gutter width")
	}
	first := e.Doc.Children()[0]
	lo, ok := e.layoutCache[first.NodeID()]
	if !ok {
		t.Fatal("first block missing from layout cache")
	}
	want := st.Padding.Left + gw
	if lo.Origin.X != want {
		t.Fatalf("first block X = %d, want %d (padding %d + gutter %d)",
			lo.Origin.X, want, st.Padding.Left, gw)
	}
}

func TestDiagnosticSeverityByLine_HighestSeverityWins(t *testing.T) {
	e := NewEditorFromSource("e", "a\nb\nc", lineGutterFlavor())
	defer e.Close()
	leaves := LeavesInOrder(e.Doc)
	// Two diagnostics on line 1 (warn + error), one on line 2 (info).
	e.Diagnostics = []Diagnostic{
		{
			Range:    Range{Anchor: Position{NodeID: leaves[1].NodeID(), Offset: 0}, Focus: Position{NodeID: leaves[1].NodeID(), Offset: 1}},
			Severity: SeverityWarning,
		},
		{
			Range:    Range{Anchor: Position{NodeID: leaves[1].NodeID(), Offset: 0}, Focus: Position{NodeID: leaves[1].NodeID(), Offset: 1}},
			Severity: SeverityError,
		},
		{
			Range:    Range{Anchor: Position{NodeID: leaves[2].NodeID(), Offset: 0}, Focus: Position{NodeID: leaves[2].NodeID(), Offset: 1}},
			Severity: SeverityInfo,
		},
	}
	got := e.diagnosticSeverityByLine()
	if got[1] != SeverityError {
		t.Errorf("line 1: want Error, got %v", got[1])
	}
	if got[2] != SeverityInfo {
		t.Errorf("line 2: want Info, got %v", got[2])
	}
	if _, ok := got[0]; ok {
		t.Errorf("line 0 should have no diagnostic")
	}
}

// lineGutterFlavor is the guttered line-model flavor the width tests
// need. GoFlavor used to play this role; it now lives in the golang
// leaf, so the tests use a regex flavor with the gutter switched on.
func lineGutterFlavor() *RegexFlavor {
	return NewRegexFlavor("lines", nil, ModeMonospace, true).WithGutter()
}

func makeLines(n int) string {
	out := make([]byte, 0, n*4)
	for i := 0; i < n; i++ {
		if i > 0 {
			out = append(out, '\n')
		}
		out = append(out, 'x')
	}
	return string(out)
}
