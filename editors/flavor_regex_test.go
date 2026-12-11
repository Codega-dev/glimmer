package editors

import (
	"context"
	"regexp"
	"testing"
)

func testRegexFlavor() *RegexFlavor {
	rules := []RegexRule{
		{Pattern: regexp.MustCompile(`"(?:[^"\\]|\\.)*"`), Kind: "string"},
		{Pattern: regexp.MustCompile(`\b-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b`), Kind: "number"},
		{Pattern: regexp.MustCompile(`\b(true|false|null)\b`), Kind: "keyword"},
		{Pattern: regexp.MustCompile(`[{}\[\],:]`), Kind: "punctuation"},
	}
	return NewRegexFlavor("test-json", rules, ModeMonospace, false)
}

func TestRegexFlavor_PreservesPlainText(t *testing.T) {
	src := "hello\nworld"
	doc := testRegexFlavor().Parse(src)
	if got := testRegexFlavor().Serialize(doc); got != src {
		t.Fatalf("regex roundtrip: got %q want %q", got, src)
	}
}

func TestRegexFlavor_HighlightsSpansOnTextRunNode(t *testing.T) {
	doc := testRegexFlavor().Parse(`{"a": 1}`)
	leaves := LeavesInOrder(doc)
	if len(leaves) != 1 {
		t.Fatalf("expected 1 leaf, got %d", len(leaves))
	}
	spans, ok := leaves[0].Attr("spans").([]HighlightSpan)
	if !ok {
		t.Fatalf("spans attr missing or wrong type: %T", leaves[0].Attr("spans"))
	}
	if len(spans) == 0 {
		t.Fatalf("expected non-empty spans for JSON line, got 0")
	}
	// At least one span should be a string.
	gotString := false
	for _, s := range spans {
		if s.Kind == "string" {
			gotString = true
		}
	}
	if !gotString {
		t.Fatalf("expected a 'string' span; got %+v", spans)
	}
}

func TestRegexFlavor_ValidateWithoutStructuralIsNil(t *testing.T) {
	doc := testRegexFlavor().Parse(`{"a": 1}`)
	if d := testRegexFlavor().Validate(context.Background(), doc); len(d) != 0 {
		t.Fatalf("flavor without structural validator should validate clean; got %+v", d)
	}
}
