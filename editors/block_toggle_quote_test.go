package editors

import (
	"strings"
	"testing"
)

// canonQuote round-trips expected markdown through the flavor's own
// Parse→Serialize, so tests compare document structure rather than exact
// spacing. Named to avoid clashing with other test helpers.
func canonQuote(s string) string {
	return MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(s))
}

// quoteLeafAt returns the caret position of the first leaf whose text
// contains want, or fails the test when no leaf matches.
func quoteLeafAt(t *testing.T, e *Editor, want string) Position {
	t.Helper()
	for _, lf := range LeavesInOrder(e.Doc) {
		if strings.Contains(lf.Text(), want) {
			return Position{NodeID: lf.NodeID(), Offset: 0}
		}
	}
	t.Fatalf("no leaf containing %q in document %q", want, e.Source())
	return Position{}
}

func TestToggleBlockquote_WrapsAndLifts(t *testing.T) {
	e := NewEditorFromSource("e", "a", MarkdownFlavor{})
	defer e.Close()
	p := quoteLeafAt(t, e, "a")
	e.Selection = Range{Anchor: p, Focus: p}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a"); got != want {
		t.Fatalf("after wrap: got %q, want %q", got, want)
	}
	if !blockquoteActiveAtCaret(e) {
		t.Fatal("blockquote not active after wrap")
	}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("a"); got != want {
		t.Fatalf("after lift: got %q, want %q", got, want)
	}
	if blockquoteActiveAtCaret(e) {
		t.Fatal("blockquote still active after lift")
	}
}

func TestToggleBlockquote_SelectedParagraphs(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb\n\nc", MarkdownFlavor{})
	defer e.Close()
	e.Selection = Range{Anchor: quoteLeafAt(t, e, "a"), Focus: quoteLeafAt(t, e, "b")}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a\n>\n> b\n\nc"); got != want {
		t.Fatalf("after wrap: got %q, want %q", got, want)
	}

	// The selection still points at the same leaves, so the second call
	// lifts the quote whole and returns the document to its first state.
	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("a\n\nb\n\nc"); got != want {
		t.Fatalf("after lift: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_LiftSplitsQuote(t *testing.T) {
	e := NewEditorFromSource("e", "> a\n>\n> b\n>\n> c", MarkdownFlavor{})
	defer e.Close()
	p := quoteLeafAt(t, e, "b")
	e.Selection = Range{Anchor: p, Focus: p}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a\n\nb\n\n> c"); got != want {
		t.Fatalf("after split lift: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_NestedLiftsOneLevel(t *testing.T) {
	e := NewEditorFromSource("e", "> > a", MarkdownFlavor{})
	defer e.Close()
	p := quoteLeafAt(t, e, "a")
	e.Selection = Range{Anchor: p, Focus: p}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a"); got != want {
		t.Fatalf("after nested lift: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_ListWrapsWholeList(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n- b", MarkdownFlavor{})
	defer e.Close()
	p := quoteLeafAt(t, e, "b")
	e.Selection = Range{Anchor: p, Focus: p}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> - a\n> - b"); got != want {
		t.Fatalf("after list wrap: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_OneUndoEach(t *testing.T) {
	e := NewEditorFromSource("e", "a", MarkdownFlavor{})
	defer e.Close()
	caretInA := func() {
		p := quoteLeafAt(t, e, "a")
		e.Selection = Range{Anchor: p, Focus: p}
	}

	// Call 1 (wrap): one Undo restores the source before it.
	caretInA()
	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a"); got != want {
		t.Fatalf("after wrap: got %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("undo after wrap reported nothing")
	}
	if got, want := e.Source(), canonQuote("a"); got != want {
		t.Fatalf("undo after wrap: got %q, want %q", got, want)
	}

	// Call 2 (lift): recreate the quoted state, then one Undo restores
	// the source before it.
	caretInA()
	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("> a"); got != want {
		t.Fatalf("re-wrap: got %q, want %q", got, want)
	}
	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("a"); got != want {
		t.Fatalf("after lift: got %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("undo after lift reported nothing")
	}
	if got, want := e.Source(), canonQuote("> a"); got != want {
		t.Fatalf("undo after lift: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_SkipsTable(t *testing.T) {
	src := "before\n\n| a |\n| --- |\n| b |\n\nafter"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	var focus Position
	for _, lf := range LeavesInOrder(e.Doc) {
		if _, ok := lf.(*EmbedNode); ok && tableEmbedOf(BlockOf(e.Doc, lf.NodeID())) != nil {
			focus = Position{NodeID: lf.NodeID(), Offset: 0}
			break
		}
	}
	if focus.NodeID == "" {
		t.Fatal("no table embed leaf found in test document")
	}
	e.Selection = Range{Anchor: quoteLeafAt(t, e, "before"), Focus: focus}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote(src); got != want {
		t.Fatalf("table-spanning selection changed the source: got %q, want %q", got, want)
	}
}

func TestToggleBlockquote_ReadOnlyDoesNothing(t *testing.T) {
	e := NewEditorFromSource("e", "a", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	p := quoteLeafAt(t, e, "a")
	e.Selection = Range{Anchor: p, Focus: p}

	e.ToggleBlockquote()
	if got, want := e.Source(), canonQuote("a"); got != want {
		t.Fatalf("read-only editor changed the source: got %q, want %q", got, want)
	}
}
