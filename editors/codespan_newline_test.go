package editors

import (
	"strings"
	"testing"
)

// TestCodeSpanAcrossSourceLinesHasNoNewline guards the inline-code rendering
// bug: a code span written across source lines (its content wraps in the
// markdown) must collapse the line ending to a space, not keep a raw "\n".
// A newline in the run makes text.Draw hard-break mid-run, overlapping the
// following line (struck/garbled glyphs).
func TestCodeSpanAcrossSourceLinesHasNoNewline(t *testing.T) {
	// Mirrors the CLAUDE.md case: the code span opens on one line and closes
	// on the next.
	src := "Functions get a one-line summary — no `**requires:** /\n**ensures:** / **on:**` blocks."
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()

	var codeText string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if v, _ := leaf.Attr("code").(bool); v {
			codeText = leaf.Text()
			break
		}
	}
	if codeText == "" {
		t.Fatal("no inline code run found")
	}
	if strings.ContainsAny(codeText, "\r\n") {
		t.Errorf("code span text contains a raw line ending: %q", codeText)
	}
	// The full content must survive (no glyphs dropped/merged).
	for _, want := range []string{"**requires:**", "**ensures:**", "**on:**"} {
		if !strings.Contains(codeText, want) {
			t.Errorf("code span text %q missing %q", codeText, want)
		}
	}
}
