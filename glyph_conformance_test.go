package glimmer_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/testutil"
)

// TestGlyphConformance enforces the UI-font glyph rule: no string literal in
// shipped Go source may hold a character the bundled UI font (Geist Sans)
// cannot draw. The fallback font (canvas.SplitFallback) is there for what
// people write, in Greek and common signs; any other rune the face has no glyph
// for is drawn as the missing-glyph box ("tofu"), and the interface's own text
// keeps to its own typeface. The box has already shipped three times: the Discussion contact avatar ("✉" U+2709), garnish's BindRow menu
// button ("▾" U+25BE), and buttons using +/- text where an icon exists.
// Tests compare layout, not glyph coverage, so nothing else catches it.
//
// This is a textual scan, like TestDocConformance: every non-test .go file
// (including .glimmer.go) outside the skipped directories is parsed, every
// string literal is unquoted, and every rune above U+007F must report a glyph
// via font.Face.NominalGlyph. A literal is fixed with an icon
// (Button.SetIconName / Avatar.Icon) or with words.
//
// Exemptions live in the shrink-only glyphBacklog below, keyed path:rune with
// a reason; a stale entry — one that no longer fires — fails the test, so the
// list cannot outlive the work. Never add; burn down.
func TestGlyphConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	hits, err := testutil.UnsupportedGlyphLiterals(repoRoot, glyphSkipDirs)
	if err != nil {
		t.Fatalf("scan glyph hits: %v", err)
	}
	live := map[string]bool{}
	for _, h := range hits {
		key := glyphKey(h)
		if _, ok := glyphBacklog[key]; ok {
			live[key] = true
			continue
		}
		t.Errorf("%s:%d: U+%04X %c in %q has no glyph in the bundled UI font; use an icon (Button.SetIconName / Avatar.Icon) or words", h.Path, h.Line, h.Rune, h.Rune, h.Literal)
	}
	for entry, reason := range glyphBacklog {
		if !live[entry] {
			t.Errorf("stale glyphBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// glyphSkipDirs are the slash-relative directories the glyph scan does not
// walk: cmd holds main programs and shot descriptions, docs holds prose,
// testdata holds fixtures, testutil holds failure-message text, and
// editors/docx writes .docx bytes (not UI text). Hidden directories are
// skipped in the walk itself.
var glyphSkipDirs = []string{"cmd", "docs", "testdata", "testutil", "editors/docx"}

// glyphBacklog exempts the literals that legitimately hold a rune the bundled
// UI font cannot draw. It is shrink-only: burn entries down, never add. An
// entry that stops firing fails the test (see above), so the list cannot
// outlive the work.
var glyphBacklog = map[string]string{
	"editors/embed.go:U+FFFC": "internal one-rune placeholder, never drawn",
}

// TestGlyphBacklogEntriesAreLive names the glyph backlog's staleness check so
// the rule appears in CI output: every glyphBacklog entry must still match a
// scan hit, or the entry is dead weight and must be removed.
func TestGlyphBacklogEntriesAreLive(t *testing.T) {
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	hits, err := testutil.UnsupportedGlyphLiterals(repoRoot, glyphSkipDirs)
	if err != nil {
		t.Fatalf("scan glyph hits: %v", err)
	}
	live := map[string]bool{}
	for _, h := range hits {
		live[glyphKey(h)] = true
	}
	for entry, reason := range glyphBacklog {
		if !live[entry] {
			t.Errorf("stale glyphBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// glyphKey is the glyphBacklog key for a hit: slash-relative path plus rune.
func glyphKey(h testutil.GlyphHit) string {
	return fmt.Sprintf("%s:U+%04X", h.Path, h.Rune)
}
