package editors

import (
	"strings"
	"testing"
)

// oneRun is a paragraph that is one run of plain text; the final stop keeps the
// parser from cutting it.
const oneRun = "The quick brown fox jumps over the lazy dog, and then some."

func firstRun(e *Editor) Node { return coRuns(e)[0] }

// wordRange is where w stands in one run of e's document.
func wordRange(t *testing.T, e *Editor, w string) Range {
	t.Helper()
	for _, l := range coRuns(e) {
		if i := strings.Index(l.Text(), w); i >= 0 {
			return in(l, i, i+len(w))
		}
	}
	t.Fatalf("no %q in %q", w, e.Source())
	return Range{}
}

// A mark on one word leaves the rest of the run alone: whatever somebody else does
// there at the same time is kept, once. That goes for the undo of the mark as well.
func TestMarkBesideOthersInOneRun(t *testing.T) {
	for _, c := range []struct {
		what         string
		mark         func(e *Editor)
		do           func(e *Editor)
		both, undone string
	}{
		{"types", nil, func(e *Editor) { e.InsertText(wordRange(t, e, "over").Anchor, "NEW ") },
			"The **quick** brown fox jumps NEW over the lazy dog, and then some.", "The quick brown fox jumps NEW over the lazy dog, and then some."},
		{"types in the word", nil, func(e *Editor) { e.InsertText(wordRange(t, e, "ick").Anchor, "X") },
			"The **quXick** brown fox jumps over the lazy dog, and then some.", "The quXick brown fox jumps over the lazy dog, and then some."},
		{"deletes", nil, func(e *Editor) { e.DeleteRange(wordRange(t, e, "jumps ")) },
			"The **quick** brown fox over the lazy dog, and then some.", "The quick brown fox over the lazy dog, and then some."},
		{"marks another word", nil, func(e *Editor) { e.ApplyMark(wordRange(t, e, "fox"), "italic", true) },
			"The **quick** brown *fox* jumps over the lazy dog, and then some.", "The quick brown *fox* jumps over the lazy dog, and then some."},
		{"marks the same word", nil, func(e *Editor) { e.ApplyMark(wordRange(t, e, "quick"), "italic", true) },
			"The ***quick*** brown fox jumps over the lazy dog, and then some.", "The *quick* brown fox jumps over the lazy dog, and then some."},
		{"links", nil, func(e *Editor) { e.SetLink(wordRange(t, e, "fox"), "fox", "x.md") },
			"The **quick** brown [fox](x.md) jumps over the lazy dog, and then some.", "The quick brown [fox](x.md) jumps over the lazy dog, and then some."},
		{"breaks the paragraph", nil, func(e *Editor) { e.SplitNode(wordRange(t, e, "over").Anchor) },
			"The **quick** brown fox jumps \n\nover the lazy dog, and then some.", "The quick brown fox jumps \n\nover the lazy dog, and then some."},
		{"types beside a link", func(e *Editor) { e.SetLink(wordRange(t, e, "quick"), "quick", "q.md") }, func(e *Editor) { e.InsertText(wordRange(t, e, "over").Anchor, "NEW ") },
			"The [quick](q.md) brown fox jumps NEW over the lazy dog, and then some.", "The quick brown fox jumps NEW over the lazy dog, and then some."},
		{"types beside a hard break", func(e *Editor) {
			at := wordRange(t, e, "brown").Anchor
			e.Selection = Range{Anchor: at, Focus: at}
			e.insertHardBreak()
		}, func(e *Editor) { e.InsertText(wordRange(t, e, "over").Anchor, "NEW ") },
			"The quick \\\nbrown fox jumps NEW over the lazy dog, and then some.", "The quick brown fox jumps NEW over the lazy dog, and then some."},
	} {
		for _, first := range []string{"a", "b"} {
			t.Run(c.what+"/"+first, func(t *testing.T) {
				r := newTwoReplicas(t, oneRun)
				mark := c.mark
				if mark == nil {
					mark = func(e *Editor) { e.ApplyMark(wordRange(t, e, "quick"), "bold", true) }
				}
				r.hold = true
				if first == "a" {
					mark(r.a)
					c.do(r.b)
				} else {
					c.do(r.b)
					mark(r.a)
				}
				r.deliver()
				r.same("both", c.both)
				r.a.Undo()
				r.same("undone", c.undone)
				r.a.Redo()
				r.same("redone", c.both)
			})
		}
	}
}

// Suggesting a word and accepting it, while somebody else types in the run.
func TestSuggestBesideTypingInOneRun(t *testing.T) {
	r := newTwoReplicas(t, "one two three.")
	r.hold = true
	r.a.Suggesting = true
	r.a.InsertText(wordRange(t, r.a, "two").Anchor, "S ")
	r.a.Suggesting = false
	r.b.InsertText(wordRange(t, r.b, "three").Anchor, "NEW ")
	r.deliver()
	r.same("suggested", "one two NEW three.")
	r.b.AcceptSuggestions(wordRange(t, r.b, "S "))
	r.same("accepted", "one S two NEW three.")
}

// Two people who replace two things side by side get them side by side.
func TestMergeReplacedNeighboursKeepTheirOrder(t *testing.T) {
	for _, first := range []string{"a", "b"} {
		r := newTwoReplicas(t, "onetwothree.")
		r.hold = true
		a := func() { r.a.ReplaceRange(in(firstRun(r.a), 0, 3), "1") }
		b := func() { r.b.ReplaceRange(in(firstRun(r.b), 3, 6), "2") }
		if first == "a" {
			a()
			b()
		} else {
			b()
			a()
		}
		r.deliver()
		r.same(first+" first", "12three.")
	}
}

// A paragraph that one person puts elsewhere while another breaks it in two, or makes
// it a code block, takes with it what became of it.
func TestMergeMovedParagraphTakesWhatWasMadeOfIt(t *testing.T) {
	at := func(e *Editor, w string) { p := wordRange(t, e, w).Anchor; e.Selection = Range{Anchor: p, Focus: p} }
	quote := func(e *Editor) { at(e, "two"); e.ToggleBlockquote() }
	list := func(e *Editor) { at(e, "two"); e.ToggleListType("bullet") }
	code := func(e *Editor) { at(e, "two"); e.ToggleCodeBlock() }
	enter := func(e *Editor) { e.SplitNode(wordRange(t, e, "too").Anchor) }
	for _, c := range []struct {
		name, src string
		a, b      func(e *Editor)
		want      string
	}{
		{"quote and break", "one\n\ntwo too.\n\nthree", quote, enter, "one\n\n> two \n>\n> too.\n\nthree"},
		{"unquote and break", "one\n\n> two too.\n\nthree", quote, enter, "one\n\ntwo \n\ntoo.\n\nthree"},
		{"list and code", "one\n\ntwo too.\n\nthree", list, code, "one\n\n- ```\n  two too.\n  ```\n\nthree"},
		{"unquote and code", "one\n\n> two too.\n\nthree", quote, code, "one\n\n```\ntwo too.\n```\n\nthree"},
	} {
		for _, first := range []string{"a", "b"} {
			t.Run(c.name+"/"+first, func(t *testing.T) {
				r := newTwoReplicas(t, c.src)
				r.hold = true
				if first == "a" {
					c.a(r.a)
					c.b(r.b)
				} else {
					c.b(r.b)
					c.a(r.a)
				}
				r.deliver()
				r.same("both", c.want)
			})
		}
	}
}
