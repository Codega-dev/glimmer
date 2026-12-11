package editors

import (
	"strings"
	"testing"
)

// Parse IDs are deterministic: two parses of identical content yield
// identical ID sequences, so file-based collab replicas open the same
// snapshot (stable NodeIDs) without exchanging state. Edit-time minting
// keeps the process-unique shape and never collides with the parse
// namespace.
func parseIDs(fl Flavor, src string) []string {
	var ids []string
	var walk func(x Node)
	walk = func(x Node) {
		ids = append(ids, x.NodeID())
		for _, ch := range x.Children() {
			walk(ch)
		}
	}
	walk(fl.Parse(src))
	return ids
}

func assertDeterministicParse(t *testing.T, name string, fl Flavor, src string) {
	t.Helper()
	a, b := parseIDs(fl, src), parseIDs(fl, src)
	if len(a) == 0 {
		t.Fatalf("%s: empty tree", name)
	}
	if strings.Join(a, ",") != strings.Join(b, ",") {
		t.Fatalf("%s: nondeterministic IDs:\n%q\n%q", name, a, b)
	}
	for _, id := range a {
		if !strings.HasPrefix(id, "p-") {
			t.Fatalf("%s: parsed ID %q outside the deterministic namespace", name, id)
		}
	}
	seen := map[string]bool{}
	for _, id := range a {
		if seen[id] {
			t.Fatalf("%s: duplicate parsed ID %q", name, id)
		}
		seen[id] = true
	}
}

func TestParseIDs_Deterministic(t *testing.T) {
	md := "# Title\n\nhello *brave* new world\n\n- one\n- two\n\n```go\nfunc f() {}\n```\n\n> quote\n"
	assertDeterministicParse(t, "markdown", MarkdownFlavor{}, md)
	assertDeterministicParse(t, "markdown-empty", MarkdownFlavor{}, "")
	assertDeterministicParse(t, "glimmerdoc", &GlimmerDocFlavor{}, md+"{{button:main}}\n")
	assertDeterministicParse(t, "plaintext", PlainTextFlavor{}, "a\nb\nc")
	assertDeterministicParse(t, "richtext", RichTextFlavor{}, "# h\ntext")
	assertDeterministicParse(t, "regex", NewRegexFlavor("test", nil, ModeMonospace, false), "a\nb")
}

func TestParseIDs_SameContentSameIDs(t *testing.T) {
	// Different flavor instances parsing the same content agree: the IDs
	// depend on content alone, not on who parsed.
	a := parseIDs(MarkdownFlavor{}, "hello\n\nworld")
	b := parseIDs(MarkdownFlavor{}, "hello\n\nworld")
	if strings.Join(a, ",") != strings.Join(b, ",") {
		t.Fatalf("fresh flavors diverge:\n%q\n%q", a, b)
	}
}
