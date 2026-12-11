package glimmer_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var claudeMdToken = regexp.MustCompile("\x60([^\x60\\s]+)\x60")

var claudeMdListItem = regexp.MustCompile(`^\s*([-*+]|\d+\.)\s`)

// TestClaudeMdIsAPointer keeps CLAUDE.md a pointer to docs/kb/index.md. A model reads CLAUDE.md first, so any rule written there forks the knowledge base (docs/kb/testing-and-conformance.md, "CLAUDE.md gate"). It runs under -short.
func TestClaudeMdIsAPointer(t *testing.T) {
	data, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatalf("CLAUDE.md: %v", err)
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	n := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	if n > 15 {
		t.Errorf("CLAUDE.md has %d non-blank lines, want at most 15: rules belong in docs/kb", n)
	}
	if !strings.Contains(text, "docs/kb/index.md") {
		t.Errorf("CLAUDE.md must point to docs/kb/index.md")
	}
	for _, m := range claudeMdToken.FindAllStringSubmatch(text, -1) {
		tok := m[1]
		if tok == "./..." {
			continue
		}
		if !strings.Contains(tok, "/") && !strings.HasSuffix(tok, ".md") {
			continue
		}
		if _, err := os.Stat(tok); err != nil {
			t.Errorf("CLAUDE.md names %q, which does not exist relative to the repository root", tok)
		}
	}
	h1, h2 := 0, 0
	for i, line := range lines {
		if claudeMdListItem.MatchString(line) {
			t.Errorf("CLAUDE.md line %d is a list item; rule lists belong in docs/kb: %q", i+1, line)
		}
		if strings.HasPrefix(line, "# ") {
			h1++
		}
		if strings.HasPrefix(line, "## ") {
			h2++
		}
	}
	if h1 > 1 {
		t.Errorf("CLAUDE.md has %d '# ' headings, want at most 1", h1)
	}
	if h2 > 1 {
		t.Errorf("CLAUDE.md has %d '## ' headings, want at most 1", h2)
	}
}
