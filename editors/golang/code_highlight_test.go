package golang

import (
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// firstCodeBlockOf returns the first code block in root, or nil.
func firstCodeBlockOf(root editors.Node) *editors.CodeBlockNode {
	var find func(editors.Node) *editors.CodeBlockNode
	find = func(n editors.Node) *editors.CodeBlockNode {
		if cb, ok := n.(*editors.CodeBlockNode); ok {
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

// codeSpanKinds collects the highlight kinds stored on a code block's
// leaf by highlightCodeBlocks at parse time.
func codeSpanKinds(cb *editors.CodeBlockNode) map[string]bool {
	out := map[string]bool{}
	kids := cb.Children()
	if len(kids) == 0 {
		return out
	}
	spans, _ := kids[0].Attr("spans").([]editors.HighlightSpan)
	for _, s := range spans {
		out[s.Kind] = true
	}
	return out
}

// TestGoCodeBlock_HighlightedOnParse covers the headline feature: a ```go
// fence in markdown is detected and its leaf gets keyword/string/comment
// spans at parse time (no editing needed) — the read-only wiki-viewer
// path. Importing this package registers the Go highlighter; without the
// import the same fence stays plain (pinned by the base suite).
func TestGoCodeBlock_HighlightedOnParse(t *testing.T) {
	src := "text\n\n```go\n// greet\nfunc main() { s := \"hi\" }\n```\n"
	doc := editors.MarkdownFlavor{}.Parse(src)

	cb := firstCodeBlockOf(doc)
	if cb == nil {
		t.Fatal("no code block parsed from the ```go fence")
	}
	if cb.Info() != "go" {
		t.Fatalf("code block Info() = %q, want go", cb.Info())
	}
	kinds := codeSpanKinds(cb)
	for _, want := range []string{"keyword", "string", "comment"} {
		if !kinds[want] {
			t.Errorf("missing %q spans; got kinds %v", want, kinds)
		}
	}
}

// TestGoCodeHighlighter_CaseAndAlias covers the registry lookup the leaf
// installs: case folding, the golang alias, and first-token resolution
// for an info string like "go run".
func TestGoCodeHighlighter_CaseAndAlias(t *testing.T) {
	for _, info := range []string{"GO", "Golang", "go run"} {
		src := "```" + info + "\nfunc f() {}\n```\n"
		doc := editors.MarkdownFlavor{}.Parse(src)
		cb := firstCodeBlockOf(doc)
		if cb == nil {
			t.Fatalf("%q: no code block parsed", info)
		}
		if kinds := codeSpanKinds(cb); !kinds["keyword"] {
			t.Errorf("codeHighlighterFor(%q): no keyword spans; got %v", info, kinds)
		}
	}
}

// TestGoCodeBlock_HighlightedInEditor covers the editor-level
// integration: a markdown editor built from source has its Go code
// block highlighted on construction.
func TestGoCodeBlock_HighlightedInEditor(t *testing.T) {
	src := "```go\nfunc f() {}\n```\n"
	e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
	defer e.Close()

	cb := firstCodeBlockOf(e.Doc)
	if cb == nil || !codeSpanKinds(cb)["keyword"] {
		t.Errorf("code block not highlighted on construction; kinds=%v", codeSpanKinds(cb))
	}
}
