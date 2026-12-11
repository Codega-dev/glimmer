package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// The prefix-offsets fast path in wrapRunes exists only to avoid re-shaping a
// substring per rune. It answers width questions by subtracting two cumulative
// offsets, where the fallback shapes the exact span — arithmetic that could
// disagree at the margin, since each offset is rounded to a whole pixel
// independently and shaping a span in isolation can kern its edges differently.
// A one-pixel disagreement at a break point moves a word to another line.
//
// So the two paths are held to producing IDENTICAL lines across a corpus that
// sweeps every width through the interesting range — if the optimisation ever
// changes what the user reads, this fails.
func TestWrapRunes_FastPathMatchesPerPrefixMeasure(t *testing.T) {
	corpus := []string{
		"Build lays out this widget's initial child tree.",
		"bindData wires this page's datasets to their widgets — generated from the Configure data wizard; re-generated on every save.",
		"Re-runs the active query against the configured server, reconciles the result with any unsaved local edits, and repaints the table without disturbing the scroll position.",
		"DesktopAuthSupported reports whether the loopback sign-in flow exists in this build (native yes; wasm/js no — there is no local HTTP server in a browser).",
		"short",
		"",
		"   leading and trailing spaces   ",
		"multiple\nparagraphs\nwith hard breaks",
		"Supercalifragilisticexpialidocious antidisestablishmentarianism pneumonoultramicroscopicsilicovolcanoconiosis",
		"a b c d e f g h i j k l m n o p q r s t u v w x y z",
		"Tabs\tand\tmixed\twhitespace in one line",
		"Ünïcödé — em‑dashes, “curly quotes”, and ellipses… all measured",
		strings.Repeat("word ", 40),
	}

	measure := render.MeasureUITextWidth
	offsets := render.UITextPrefixOffsets
	step := 3
	if testing.Short() {
		step = 21
	}

	for _, text := range corpus {
		runes := []rune(text)
		for maxW := 1; maxW <= 420; maxW += step {
			slow, slowStarts := wrapRunes(runes, maxW, measure, nil)
			fast, fastStarts := wrapRunes(runes, maxW, measure, offsets)

			if len(slow) != len(fast) {
				t.Fatalf("maxW=%d text=%q\n  per-prefix produced %d lines: %q\n  fast path produced  %d lines: %q",
					maxW, text, len(slow), slow, len(fast), fast)
			}
			for i := range slow {
				if slow[i] != fast[i] {
					t.Fatalf("maxW=%d text=%q line %d\n  per-prefix: %q\n  fast path:  %q",
						maxW, text, i, slow[i], fast[i])
				}
				if slowStarts[i] != fastStarts[i] {
					t.Fatalf("maxW=%d text=%q line %d start: per-prefix=%d fast=%d",
						maxW, text, i, slowStarts[i], fastStarts[i])
				}
			}
		}
	}
}

// A provider whose rune count doesn't survive its own normalisation cannot be
// indexed by the caller's rune positions, so wrapRunes must ignore it rather
// than index into it — silently mis-wrapping, or panicking out of a draw.
func TestWrapRunes_IgnoresOffsetsOfMismatchedLength(t *testing.T) {
	text := []rune("one two three four five six seven eight")
	want, _ := wrapRunes(text, 80, render.MeasureUITextWidth, nil)

	truncating := func(s string) []int { return []int{0, 1, 2} } // never the right length
	got, _ := wrapRunes(text, 80, render.MeasureUITextWidth, truncating)

	if len(got) != len(want) {
		t.Fatalf("bad offsets provider changed the wrap: got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d: got %q, want %q", i, got[i], want[i])
		}
	}
}
