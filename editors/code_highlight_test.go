package editors

import "testing"

// firstCodeBlock returns the first CodeBlockNode in root, or nil.
func firstCodeBlock(root Node) *CodeBlockNode {
	var find func(Node) *CodeBlockNode
	find = func(n Node) *CodeBlockNode {
		if cb, ok := n.(*CodeBlockNode); ok {
			return cb
		}
		for _, ch := range n.Children() {
			if got := find(ch); got != nil {
				return got
			}
		}
		return nil
	}
	return find(root)
}

func spanKinds(cb *CodeBlockNode) map[string]bool {
	out := map[string]bool{}
	for _, s := range cb.highlightSpans() {
		out[s.Kind] = true
	}
	return out
}

// TestCodeBlock_UnknownLanguagePlain confirms a language with no registered
// highlighter (and a bare fence) is left plain — no spans, today's behavior.
// The Go highlighter lives in the golang leaf; without that import "go"
// fences are plain too, which the leaf's own tests pin from the other side.
func TestCodeBlock_UnknownLanguagePlain(t *testing.T) {
	src := "```python\nprint('hi')\n```\n\n```\nplain\n```\n"
	doc := MarkdownFlavor{}.Parse(src)
	cb := firstCodeBlock(doc)
	if cb == nil {
		t.Fatal("no code block parsed")
	}
	if len(cb.highlightSpans()) != 0 {
		t.Errorf("unknown-language block should have no spans, got %d", len(cb.highlightSpans()))
	}
}
