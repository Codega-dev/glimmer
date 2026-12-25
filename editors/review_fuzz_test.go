package editors

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"
)

// reviewSnippets are the blocks the property test builds documents from.
var reviewSnippets = []string{
	"Keep the sample cold until testing.",
	"Store **upright and sealed** in the dark, *not* the ~~fridge~~ freezer.",
	"## Shipping the sample",
	"### Third level heading",
	"- first item\n- second item\n- third **bold** item",
	"- outer one\n  - inner one\n  - inner two\n- outer two",
	"1. step one\n2. step two\n   1. nested step",
	"- [ ] unchecked task\n- [x] checked task",
	"- loose one\n\n- loose two\n\n  second paragraph",
	"> a quoted line\n>\n> another quoted line",
	"> - item in a quote\n> - more",
	"| a | b |\n| --- | --- |\n| 1 | 2 |",
	"```go\nfunc main() {}\n```",
	"See [the guide](https://example.com/a \"Guide\") and [notes](notes.md) first.",
	"Unicode: 試料を冷やす — naïve café 👩‍🔬 test ½.",
	"Repeat repeat repeat repeat repeat.",
	"TBD",
	"TBD",
	"first line\\\nsecond line\\\nthird line",
	"Use `code here` and `more` in text.",
	"---",
	"![alt](pic.png)",
	"Text with ![inline](pic.png) image inside it.",
	"two  spaces   and more",
	"Escapes: 1\\. not a list, a \\* star, <b>raw</b> html & amp.",
	"<div>\nblock\n</div>",
}

var reviewWords = []string{"the day of ", "very ", " x", "é", "👍🏽", "a b", "sealed", " ", "*", "TBD", "1. ", "# ", "word"}

// randomSuggesting makes random suggestions, direct edits and comments in e.
func randomSuggesting(r *rand.Rand, e *Editor, steps int) {
	pos := func() Position {
		var leaves []Node
		for _, l := range LeavesInOrder(e.Doc) {
			if isTextRun(l) {
				leaves = append(leaves, l)
			}
		}
		if len(leaves) == 0 {
			return Position{}
		}
		l := leaves[r.Intn(len(leaves))]
		return Position{NodeID: l.NodeID(), Offset: r.Intn(l.RuneCount() + 1)}
	}
	// near is a second position close by most of the time, across blocks now
	// and then.
	near := func(p Position) Position {
		if r.Intn(6) == 0 {
			return pos()
		}
		q := p
		for i := r.Intn(9); i > 0; i-- {
			q = NextPosition(e.Doc, q)
		}
		return q
	}
	for i := 0; i < steps; i++ {
		e.Author = []string{"ana", "ben"}[r.Intn(2)]
		e.Suggesting = r.Intn(8) != 0
		p := pos()
		if p.NodeID == "" {
			return
		}
		sel := Range{Anchor: p, Focus: near(p)}
		word := reviewWords[r.Intn(len(reviewWords))]
		switch r.Intn(10) {
		case 0, 1, 2:
			e.InsertText(p, word)
			if r.Intn(2) == 0 {
				e.InsertText(e.Selection.Focus, "more")
			}
		case 3, 4:
			if e.Suggesting {
				e.DeleteRange(sel)
			}
		case 5:
			if e.Suggesting {
				e.ReplaceRange(sel, word)
			}
		case 6:
			e.Selection = sel
			e.ToggleMark([]string{"bold", "italic"}[r.Intn(2)])
		case 7:
			// A new paragraph or item, filled in.
			e.SplitNode(p)
			e.InsertText(e.Selection.Focus, word)
		case 8:
			th := e.Comments.Add(AnchorForRange(e.Doc, sel), e.Author, "about "+word)
			e.Comments.Reply(th.ID, "ben", "yes", int64(i))
		case 9:
			e.Undo()
		}
	}
}

// checkReviewRoundTrip saves e's document and review state, loads both, and
// requires the same back.
func checkReviewRoundTrip(e *Editor) error {
	fl := MarkdownFlavor{}
	live := e.Doc.Clone()
	rev := ExtractReview(e.Doc, e.Comments, Review{})
	src := fl.Serialize(e.Doc)
	if again := ExtractReview(live, e.Comments, Review{}); reviewJSON(again.Suggestions) != reviewJSON(rev.Suggestions) {
		return fmt.Errorf("ExtractReview or Serialize changed the document")
	}
	if got := fl.Serialize(StripReview(e.Doc)); got != src {
		return fmt.Errorf("Serialize %q is not the stripped text %q", src, got)
	}

	var stored Review
	if err := json.Unmarshal([]byte(reviewJSON(rev)), &stored); err != nil {
		return err
	}
	doc := fl.Parse(src)
	settled := fl.Serialize(doc)
	if fl.Serialize(fl.Parse(settled)) != settled || shownTree(doc, "") != shownTree(StripReview(e.Doc), "") {
		// The text itself does not survive a reload (an escape the writer
		// adds shows, two paragraphs of a tight list item become one, a line
		// that starts with a space leaves its list), so its anchors cannot be exact either.
		return errUnstable
	}
	r := rand.New(rand.NewSource(int64(len(src))))
	r.Shuffle(len(stored.Suggestions), func(i, j int) {
		stored.Suggestions[i], stored.Suggestions[j] = stored.Suggestions[j], stored.Suggestions[i]
	})
	store, held := ApplyReview(doc, stored)
	if len(held.Suggestions) > 0 {
		return fmt.Errorf("suggestions found no place: %s\nsource %q", reviewJSON(held.Suggestions), src)
	}
	if got := fl.Serialize(doc); got != settled {
		return fmt.Errorf("applying changed the text\ngot  %q\nwant %q", got, settled)
	}
	if !EqualContent(doc, fl.Parse(src)) {
		return fmt.Errorf("EqualContent sees a change")
	}
	if got, want := shownTree(doc, ""), shownTree(e.Doc, ""); got != want {
		return fmt.Errorf("the document looks different\nsource %q\ngot\n%s\nwant\n%s\nreview %s", src, got, want, reviewJSON(rev))
	}
	back := ExtractReview(doc, store, held)
	want, got := rev, back
	want.Comments, got.Comments = nil, nil
	if reviewJSON(got) != reviewJSON(want) {
		return fmt.Errorf("suggestions changed\nsource %q\ngot  %s\nwant %s", src, reviewJSON(got), reviewJSON(want))
	}
	for i, th := range rev.Comments {
		if th.Anchor.Block == "" && th.Anchor.In == "" {
			// Its text repeats inside one block, so it had no place to save.
			continue
		}
		if reviewJSON(back.Comments[i]) != reviewJSON(th) {
			return fmt.Errorf("thread changed\nsource %q\ngot  %s\nwant %s", src, reviewJSON(back.Comments[i]), reviewJSON(th))
		}
	}
	return nil
}

// shownTree writes out what a reader of the live document sees, pending edits
// and all: every block that has text, nested, with each word's formatting and
// suggestion mark. White space counts only as a gap between words.
func shownTree(n Node, indent string) string {
	if !holdsLeaves(n) {
		var b strings.Builder
		for _, ch := range n.Children() {
			b.WriteString(shownTree(ch, indent+"  "))
		}
		if b.Len() == 0 {
			return ""
		}
		return fmt.Sprintf("%s%s %v %v\n%s", indent, n.Type(), n.Attr("ordered"), n.Attr("task"), b.String())
	}
	type word struct {
		text, look string
	}
	var words []word
	gap := true
	for _, l := range n.Children() {
		look := fmt.Sprintf("%s%v", suggestKind(l), map[string]any(runMarks(l)))
		if isHardBreak(l) {
			// Unmarked or not: one with only pending text after it is saved as
			// part of that.
			words = append(words, word{"\n", ""})
			gap = true
			continue
		}
		if _, code := n.(*CodeBlockNode); code || isEmbedNode(l) {
			look = ""
		}
		for _, r := range l.Text() {
			if isQuoteSpace(r) {
				gap = true
				continue
			}
			if gap || words[len(words)-1].look != look {
				if gap {
					words = append(words, word{" ", ""})
				}
				words = append(words, word{"", look})
			}
			words[len(words)-1].text += string(r)
			gap = false
		}
	}
	for len(words) > 0 && (words[len(words)-1].text == " " || words[len(words)-1].text == "\n") {
		words = words[:len(words)-1]
	}
	if len(words) == 0 {
		return ""
	}
	return fmt.Sprintf("%s%s %v %q\n", indent, n.Type(), n.Attr("headerLevel"), words)
}

var errUnstable = fmt.Errorf("the text does not survive a reload")

func reviewJSON(v any) string {
	j, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(j)
}

func randomReviewDoc(r *rand.Rand) string {
	var parts []string
	for n := 1 + r.Intn(7); n > 0; n-- {
		parts = append(parts, reviewSnippets[r.Intn(len(reviewSnippets))])
	}
	return strings.Join(parts, "\n\n")
}

func TestReview_RoundTripOverRandomEdits(t *testing.T) {
	n := 2000
	if testing.Short() {
		n = 400
	}
	items, unstable := 0, 0
	for seed := 0; seed < n; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		src := randomReviewDoc(r)
		e := NewEditorFromSource("e", src, MarkdownFlavor{})
		e.Comments = NewCommentStore()
		randomSuggesting(r, e, 1+r.Intn(10))
		err := checkReviewRoundTrip(e)
		items += len(ExtractReview(e.Doc, e.Comments, Review{}).Suggestions)
		e.Close()
		if err == errUnstable {
			unstable++
			continue
		}
		if err != nil {
			t.Fatalf("seed %d from %q: %v", seed, src, err)
		}
	}
	t.Logf("%d documents, %d suggestions, %d skipped as unstable text", n, items, unstable)
	if items < n || unstable > n/4 {
		t.Fatalf("the generator tests too little: %d suggestions, %d of %d skipped", items, unstable, n)
	}
}

// FuzzReviewRoundTrip does the same over arbitrary markdown.
func FuzzReviewRoundTrip(f *testing.F) {
	for i, s := range reviewSnippets {
		f.Add(s, int64(i))
		f.Add(s+"\n\n"+reviewSnippets[(i*7+3)%len(reviewSnippets)], int64(i*31))
	}
	f.Fuzz(func(t *testing.T, src string, seed int64) {
		if len(src) > 4000 || !utf8.ValidString(src) {
			return // JSON cannot hold bytes that are not UTF-8
		}
		e := NewEditorFromSource("e", src, MarkdownFlavor{})
		defer e.Close()
		e.Comments = NewCommentStore()
		r := rand.New(rand.NewSource(seed))
		randomSuggesting(r, e, 1+r.Intn(8))
		if err := checkReviewRoundTrip(e); err != nil && err != errUnstable {
			t.Fatal(err)
		}
	})
}

// A merge from the other side must not lose a pending suggestion: each is in
// the document or held for the next save, and one undo gives it all back.
func TestApplyIncoming_KeepsSuggestionsOverRandomEdits(t *testing.T) {
	n := 1500
	if testing.Short() {
		n = 300
	}
	changed, inserted := 0, func(r Review) string {
		// Every inserted character, which no split into items can hide.
		var b strings.Builder
		for _, s := range r.Suggestions {
			if s.Kind == ReviewInsert {
				b.WriteString(strings.Join(strings.Fields(s.Text), ""))
			}
		}
		runes := []rune(b.String())
		sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
		return string(runes)
	}
	for seed := 0; seed < n; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		base := randomReviewDoc(r)
		e := NewEditorFromSource("e", base, MarkdownFlavor{})
		e.Comments = NewCommentStore()
		randomSuggesting(r, e, 1+r.Intn(6))
		e.Author = "ana"
		blocks := strings.Split(base, "\n\n")
		blocks[r.Intn(len(blocks))] = reviewSnippets[r.Intn(len(reviewSnippets))]
		before, shown := e.SavePoint(), marked(e.Doc)
		res, err := e.ApplyIncoming(base, strings.Join(blocks, "\n\n"), "zoe")
		if err == nil && res.Changed {
			changed++
			after := e.SavePoint().Review
			var kept Review
			for _, s := range after.Suggestions {
				if s.By != "zoe" {
					kept.Suggestions = append(kept.Suggestions, s)
				}
			}
			if got, want := inserted(kept), inserted(before.Review); got != want {
				t.Fatalf("seed %d: inserted text %q became %q\n%s\n%s", seed, want, got, reviewJSON(before.Review.Suggestions), reviewJSON(after.Suggestions))
			}
			if !e.Undo() || marked(e.Doc) != shown || e.Source() != before.Source {
				t.Fatalf("seed %d: one undo gave\n%s\nwant\n%s", seed, marked(e.Doc), shown)
			}
		} else if marked(e.Doc) != shown {
			t.Fatalf("seed %d: no change reported, but\n%s\nbecame\n%s", seed, shown, marked(e.Doc))
		}
		e.Close()
	}
	if changed < n/3 {
		t.Fatalf("only %d of %d merges changed anything", changed, n)
	}
}
