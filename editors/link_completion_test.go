package editors

import (
	"strings"
	"testing"
)

// fakeLinkSource records every query and filters a fixed suggestion list by
// substring, standing in for a host's in-memory page index.
type fakeLinkSource struct {
	queries []string
	entries []LinkSuggestion
}

func defaultLinkSuggestions() []LinkSuggestion {
	return []LinkSuggestion{
		{Target: "/guides/setup/", Title: "Setup"},
		{Target: "/guides/", Title: "Guides"},
		{Target: "/faq/", Title: "FAQ"},
	}
}

func (f *fakeLinkSource) SuggestLinks(query string, limit int) []LinkSuggestion {
	f.queries = append(f.queries, query)
	var out []LinkSuggestion
	for _, entry := range f.entries {
		if !strings.Contains(entry.Target, query) {
			continue
		}
		out = append(out, entry)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func newLinkCompletionEditor(t *testing.T, src string, links LinkSource) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{Links: links})
	t.Cleanup(e.Close)
	e.SetEditable(true)
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) == 0 {
		t.Fatal("document has no leaves")
	}
	last := leaves[len(leaves)-1]
	p := Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
	e.Selection = Range{Anchor: p, Focus: p}
	return e
}

// typedLinkCompletionEditor builds the document by inserting src into an
// empty text run, the way typing does, so the whole prefix lives in one leaf.
func typedLinkCompletionEditor(t *testing.T, src string, links LinkSource) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", "", MarkdownFlavor{Links: links})
	t.Cleanup(e.Close)
	e.SetEditable(true)
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, src)
	if got := e.Source(); got != src {
		t.Fatalf("setup source = %q, want %q", got, src)
	}
	return e
}

func TestLinkCompletionAfterBracketParen(t *testing.T) {
	source := &fakeLinkSource{entries: defaultLinkSuggestions()}
	e := typedLinkCompletionEditor(t, "see [Setup](", source)
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("popup should open right after ](")
	}
	want := defaultLinkSuggestions()
	if len(e.completion.Items) != len(want) {
		t.Fatalf("got %d items want %d", len(e.completion.Items), len(want))
	}
	for i, w := range want {
		got := e.completion.Items[i]
		if got.Label != w.Target || got.Detail != w.Title || got.InsertText != w.Target {
			t.Errorf("item %d = %+v, want label %q detail %q insert %q",
				i, got, w.Target, w.Title, w.Target)
		}
	}
	if len(source.queries) != 1 || source.queries[0] != "" {
		t.Fatalf("queries = %q, want single empty query", source.queries)
	}
}

func TestLinkCompletionQueryFilters(t *testing.T) {
	source := &fakeLinkSource{entries: defaultLinkSuggestions()}
	e := typedLinkCompletionEditor(t, "[S](/gui", source)
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("popup should open for partial destination")
	}
	if len(source.queries) != 1 || source.queries[0] != "/gui" {
		t.Fatalf("queries = %q, want [/gui]", source.queries)
	}
	want := []string{"/guides/setup/", "/guides/"}
	if len(e.completion.Items) != len(want) {
		t.Fatalf("got %d items want %d", len(e.completion.Items), len(want))
	}
	for i, w := range want {
		if e.completion.Items[i].Label != w {
			t.Errorf("item %d label = %q, want %q", i, e.completion.Items[i].Label, w)
		}
	}
}

func TestLinkCompletionAcceptMakesLink(t *testing.T) {
	source := &fakeLinkSource{entries: defaultLinkSuggestions()}
	e := typedLinkCompletionEditor(t, "see [Setup](", source)
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("setup: popup should be open")
	}
	selected := -1
	for i, item := range e.completion.Items {
		if item.Label == "/guides/setup/" {
			selected = i
			break
		}
	}
	if selected < 0 {
		t.Fatal("setup: /guides/setup/ suggestion missing")
	}
	e.completion.Selected = selected
	e.completionAccept()
	if got := e.Source(); got != "see [Setup](/guides/setup/)" {
		t.Fatalf("after accept source = %q, want %q", got, "see [Setup](/guides/setup/)")
	}
	linked := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		if leaf.Text() != "Setup" {
			continue
		}
		if url, _ := leaf.Attr("linkURL").(string); url == "/guides/setup/" {
			linked = true
		}
	}
	if !linked {
		t.Fatal("accepted text run does not carry linkURL /guides/setup/")
	}
	if e.hasCompletion() {
		t.Fatal("popup should hide after accept")
	}
	if !e.Undo() {
		t.Fatal("Undo reported nothing to undo")
	}
	if got := e.Source(); got != "see [Setup](" {
		t.Fatalf("after one undo source = %q, want %q", got, "see [Setup](")
	}
}

func TestLinkCompletionNotInCodeOrLink(t *testing.T) {
	t.Run("code", func(t *testing.T) {
		source := &fakeLinkSource{entries: defaultLinkSuggestions()}
		e := newLinkCompletionEditor(t, "`[a](`", source)
		e.refreshCompletion(false)
		if e.hasCompletion() {
			t.Fatal("no popup should open inside inline code")
		}
	})
	t.Run("link", func(t *testing.T) {
		source := &fakeLinkSource{entries: defaultLinkSuggestions()}
		e := typedLinkCompletionEditor(t, "[a](", source)
		leaf := LeavesInOrder(e.Doc)[0]
		start := Position{NodeID: leaf.NodeID(), Offset: 0}
		end := Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
		if !e.SetLink(Range{Anchor: start, Focus: end}, "[a](", "/guides/") {
			t.Fatal("setup: SetLink failed")
		}
		e.refreshCompletion(false)
		if e.hasCompletion() {
			t.Fatal("no popup should open inside an existing link's text")
		}
	})
}

func TestLinkCompletionNoSourceNoPopup(t *testing.T) {
	e := typedLinkCompletionEditor(t, "see [Setup](", nil)
	e.refreshCompletion(false)
	if e.hasCompletion() {
		t.Fatal("nil Links should never show the popup")
	}
}

func TestMarkdownIdentifierPrefixOpensNothing(t *testing.T) {
	source := &fakeLinkSource{entries: defaultLinkSuggestions()}
	e := typedLinkCompletionEditor(t, "hello wor", source)
	e.refreshCompletion(false)
	if e.hasCompletion() {
		t.Fatal("identifier text in markdown should not open the popup")
	}
	if len(source.queries) != 0 {
		t.Fatalf("identifier text queried link source: %q", source.queries)
	}
}
