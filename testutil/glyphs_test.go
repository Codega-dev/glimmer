package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUnsupportedGlyphLiteralsFlagsTofu unit-tests the scan itself against a
// temp directory only: a file holding the U+2709 envelope is flagged (with the
// right line and rune) while a file holding only a covered arrow is clean,
// and a skipped directory is not scanned at all.
func TestUnsupportedGlyphLiteralsFlagsTofu(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tofu.go"), []byte("package tmp\n\nvar x = \"✉ hi\"\n"), 0o644); err != nil {
		t.Fatalf("write tofu.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package tmp\n\nvar y = \"→ ok\"\n"), 0o644); err != nil {
		t.Fatalf("write ok.go: %v", err)
	}
	hits, err := UnsupportedGlyphLiterals(dir, nil)
	if err != nil {
		t.Fatalf("scan glyph hits: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("got %d hits, want exactly 1 (the U+2709 literal): %v", len(hits), hits)
	}
	h := hits[0]
	if h.Rune != '✉' {
		t.Errorf("hit rune = U+%04X, want U+2709", h.Rune)
	}
	if h.Line != 3 {
		t.Errorf("hit line = %d, want 3", h.Line)
	}
	if !strings.HasSuffix(h.Path, "tofu.go") {
		t.Errorf("hit path = %q, want the tofu.go literal", h.Path)
	}

	skipped := t.TempDir()
	cmdDir := filepath.Join(skipped, "cmd")
	if err := os.MkdirAll(cmdDir, 0o755); err != nil {
		t.Fatalf("mkdir cmd: %v", err)
	}
	if err := os.WriteFile(filepath.Join(cmdDir, "main.go"), []byte("package main\n\nvar x = \"✉ hi\"\n"), 0o644); err != nil {
		t.Fatalf("write cmd/main.go: %v", err)
	}
	hits, err = UnsupportedGlyphLiterals(skipped, []string{"cmd"})
	if err != nil {
		t.Fatalf("scan glyph hits: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("skipped directory was scanned: %v", hits)
	}
}
