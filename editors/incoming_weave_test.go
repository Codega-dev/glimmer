package editors

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// A block in which only text changes is edited in place: what somebody else types into
// it at the same time stays, and so does the caret.
func TestApplyIncoming_BesideTypingInTheSameBlock(t *testing.T) {
	const base = "The quick **brown** fox.\n\n- one item\n- two items"
	a, b := NewEditorFromSource("a", base, MarkdownFlavor{}), NewEditorFromSource("b", base, MarkdownFlavor{})
	a.Author, b.Author = "ana", "ben"
	la, lb := NewMergeOpLog(a.Doc), NewMergeOpLog(b.Doc)
	a.OpLog, b.OpLog = la, lb

	leaf := LeavesInOrder(a.Doc)[2]
	a.Selection = Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 4}, Focus: Position{NodeID: leaf.NodeID(), Offset: 4}}
	if _, err := a.ApplyIncoming(base, "The very quick **brown** foxes.\n\n- one item\n- two new items", "the file"); err != nil {
		t.Fatal(err)
	}
	if n := FindNode(a.Doc, a.Selection.Focus.NodeID); n == nil || n.Text()[:a.Selection.Focus.Offset] != " fox" {
		t.Fatalf("caret %+v", a.Selection.Focus)
	}
	b.InsertText(at(t, b, "quick ", 6), "red ")
	b.InsertText(at(t, b, "items", 5), "!")
	fromA, fromB := la.Missing(nil), lb.Missing(nil)
	la.Converge(fromB)
	lb.Converge(fromA)
	const want = "The very quick red **brown** foxes.\n\n- one item\n- two new items!"
	if a.Source() != want || b.Source() != want {
		t.Fatalf("%q\n%q", a.Source(), b.Source())
	}
	a.Undo()
	if got, want := a.Source(), "The quick red **brown** fox.\n\n- one item\n- two items!"; got != want {
		t.Fatalf("undo gave %q", got)
	}
}

// Whatever changed, the text ends up as the other version says, and undo takes it back.
func TestApplyIncoming_TakesAnyChange(t *testing.T) {
	words := []string{"alpha", "**bravo**", "charlie", "[link](x.md)", "`code`", "_delta_", "echo", "![pic](a.png)", "x\\\ny"}
	for seed := range uint64(shortCount(3000, incomingTakesAnyShort)) {
		rng := rand.New(rand.NewPCG(seed, 7))
		text := func(blocks [][]string) string {
			var out []string
			for i, b := range blocks {
				s := strings.Join(b, " ")
				if i%3 == 1 {
					s = "- " + s + "\n- last"
				}
				out = append(out, s)
			}
			return strings.Join(out, "\n\n")
		}
		var blocks [][]string
		for range 3 {
			var b []string
			for range 2 + rng.IntN(5) {
				b = append(b, words[rng.IntN(len(words))])
			}
			blocks = append(blocks, b)
		}
		base := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(text(blocks)))
		for range 1 + rng.IntN(4) {
			b := blocks[rng.IntN(len(blocks))]
			b[rng.IntN(len(b))] = words[rng.IntN(len(words))] + []string{"", "", " more", "s"}[rng.IntN(4)]
		}
		if rng.IntN(4) == 0 {
			i := rng.IntN(len(blocks))
			blocks = append(blocks[:i:i], append([][]string{{words[rng.IntN(len(words))]}}, blocks[i:]...)...)
		}
		theirs := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(text(blocks)))
		e := NewEditorFromSource("e", base, MarkdownFlavor{})
		if _, err := e.ApplyIncoming(base, theirs, "ben"); err != nil {
			t.Fatal(err)
		}
		if got := e.Source(); got != theirs {
			t.Fatalf("seed %d: %q became %q, want %q", seed, base, got, theirs)
		}
		if e.Undo(); e.Source() != base {
			t.Fatalf("seed %d: undo of %q gave %q, want %q", seed, theirs, e.Source(), base)
		}
		e.Close()
	}
}

// Where both have changed one paragraph, what a co-editor types into it meanwhile
// stays too.
func TestApplyIncoming_AClashBesideTyping(t *testing.T) {
	const base = "alpha beta\n\ngamma delta\n\nend"
	a, b := NewEditorFromSource("a", base, MarkdownFlavor{}), NewEditorFromSource("b", base, MarkdownFlavor{})
	a.Author, b.Author = "ana", "ben"
	la, lb := NewMergeOpLog(a.Doc), NewMergeOpLog(b.Doc)
	a.OpLog, b.OpLog = la, lb
	a.InsertText(at(t, a, "gamma", 5), " mine")
	res, err := a.ApplyIncoming(base, "alpha beta\n\ngamma theirs delta\n\nend", "the file")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	b.InsertText(at(t, b, "delta", 5), "!")
	fromA, fromB := la.Missing(nil), lb.Missing(nil)
	la.Converge(fromB)
	lb.Converge(fromA)
	if got := marked(a.Doc); !strings.Contains(got, "!") || got != marked(b.Doc) {
		t.Fatalf("%q\n%q", got, marked(b.Doc))
	}
}

// Empty paragraphs, which are not in the saved text, do not tie a paragraph to the
// clash of its neighbours.
func TestApplyIncoming_BesideEmptyParagraphs(t *testing.T) {
	const base = "alpha\n\nbravo\n\n- one"
	e := NewEditorFromSource("e", "alpha mine\n\nbravo more\n\n- one", MarkdownFlavor{})
	e.SplitNode(at(t, e, "mine", 4))
	e.SplitNode(at(t, e, "more", 4))
	res, err := e.ApplyIncoming(base, "alpha theirs\n\nbravo\n\n- one two", "ben")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if got, want := marked(e.Doc), "[-alpha mine-]{+alpha theirs+}\n\nbravo more\n\none two"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

// An empty paragraph is not in the text, so a merge has nothing to say about it: a
// co-editor may be about to write there.
func TestApplyIncoming_KeepsAnEmptyLineToWriteIn(t *testing.T) {
	const base = "alpha\n\nbravo"
	a, b := NewEditorFromSource("a", base, MarkdownFlavor{}), NewEditorFromSource("b", base, MarkdownFlavor{})
	a.Author, b.Author = "ana", "ben"
	la, lb := NewMergeOpLog(a.Doc), NewMergeOpLog(b.Doc)
	a.OpLog, b.OpLog = la, lb
	b.SplitNode(at(t, b, "alpha", 5))
	la.Converge(lb.Missing(nil))
	line := b.Selection.Focus
	b.InsertText(line, "between")
	if _, err := a.ApplyIncoming(base, "alpha\n\nnew\n\nbravo!", "the file"); err != nil {
		t.Fatal(err)
	}
	fromA, fromB := la.Missing(nil), lb.Missing(nil)
	la.Converge(fromB)
	lb.Converge(fromA)
	if a.Source() != b.Source() || !strings.Contains(a.Source(), "between") || !strings.Contains(a.Source(), "new\n") {
		t.Fatalf("%q\n%q", a.Source(), b.Source())
	}
}

// A block that will read the same once saved is not replaced: the two paragraphs of a
// tight list item are one line each in the text, which parses to one paragraph.
func TestApplyIncoming_LeavesABlockThatReadsTheSame(t *testing.T) {
	const base = "- one two\n- three\n\nend"
	e := NewEditorFromSource("e", base, MarkdownFlavor{})
	list := e.Doc.Children()[0].NodeID()
	item := e.Doc.Children()[0].Children()[0]
	two := NewParagraphNode()
	two.AppendChild(NewTextRunNode("more"))
	if err := e.applyOp(&OpInsertNode{ParentID: item.NodeID(), Index: 1, Inserted: two, Stamp: nextLamportTS()}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ApplyIncoming(base, "- one two\n- three\n\nthe end", "ben"); err != nil {
		t.Fatal(err)
	}
	if e.Doc.Children()[0].NodeID() != list || !strings.HasSuffix(e.Source(), "the end") || FindNode(e.Doc, two.NodeID()) == nil {
		t.Fatalf("%q", e.Source())
	}
}

// With nothing edited here the document is the incoming file, to the letter: the runs
// that are left of the old one change nothing of how it is written.
func TestApplyIncoming_IsWrittenAsTheFile(t *testing.T) {
	for _, c := range [][2]string{
		{"a**ab** `a\\-`&amp;", "a**ab** `a\\-\\-`&amp;"},
		{"ab&`a\\-` b`a\\-`**ab**-b", "ab&`a\\-x b`a\\-`**ab**-b"},
		{"b)ab`a\\-`&b", "b)ab-a\\-`&b"},
	} {
		e := NewEditorFromSource("e", c[0], MarkdownFlavor{})
		if _, err := e.ApplyIncoming(c[0], c[1], "bo"); err != nil {
			t.Fatal(err)
		}
		if got, want := e.Source(), (MarkdownFlavor{}).Serialize(MarkdownFlavor{}.Parse(c[1])); got != want {
			t.Errorf("%q to %q is written %q, want %q", c[0], c[1], got, want)
		}
	}
}
