package editors

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// reviewSampleJSON is the saved form a server stores; its field names are
// fixed.
const reviewSampleJSON = `{"v":1,
 "comments":[{"id":"c_01","anchor":{"block":"b12","before":"keep the ","quote":"sample cold","after":" until"},"author":"user-id","at":1766650000,"text":"How cold?","open":true,"replies":[{"id":"r_01","author":"user-id","at":1766650100,"text":"2 to 8 C"}],"updated":1766650100}],
 "suggestions":[{"id":"s_01","kind":"ins","anchor":{"block":"b12","before":"until ","after":"testing"},"text":"the day of ","by":"user-id","at":1766650200,"updated":1766650200},
  {"id":"s_02","kind":"del","anchor":{"block":"b14","before":"Store ","quote":"upright and ","after":"sealed"},"by":"user-id","at":1766650300,"updated":1766650300}],
 "removed":{"c_00":1766649000}}`

func mustReview(t *testing.T, src string) Review {
	t.Helper()
	var r Review
	if err := json.Unmarshal([]byte(src), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// marked writes a document's text with pending edits bracketed: {+ins+} and
// [-del-], blocks on their own lines.
func marked(doc Node) string {
	var lines []string
	walkNodes(doc, func(n Node) bool {
		if !holdsLeaves(n) {
			return true
		}
		var b strings.Builder
		for _, l := range n.Children() {
			text := l.Text()
			if text != "" {
				switch suggestKind(l) {
				case suggestIns:
					text = "{+" + text + "+}"
				case suggestDel:
					text = "[-" + text + "-]"
				}
			}
			b.WriteString(text)
		}
		s := strings.NewReplacer("+}{+", "", "-][-", "").Replace(b.String())
		lines = append(lines, s)
		return false
	})
	return strings.Join(lines, "\n")
}

func TestReview_JSONForm(t *testing.T) {
	r := mustReview(t, reviewSampleJSON)
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	_ = json.Unmarshal([]byte(reviewSampleJSON), &want)
	_ = json.Unmarshal(out, &got)
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("the form changed:\n%s", out)
	}
	if out, _ := json.Marshal(Review{}); string(out) != `{"v":1,"comments":[],"suggestions":[],"removed":{}}` {
		t.Fatalf("empty review: %s", out)
	}
	if err := json.Unmarshal([]byte(`{"v":2}`), &r); err == nil {
		t.Fatal("a newer version must be refused, not half read")
	}
	// Attribute numbers come back as the tree's ints.
	var run ReviewRun
	if err := json.Unmarshal([]byte(`{"text":"x","marks":{"fontSize":14,"bold":true}}`), &run); err != nil {
		t.Fatal(err)
	}
	if run.Marks["fontSize"] != 14 {
		t.Fatalf("fontSize %T %v", run.Marks["fontSize"], run.Marks["fontSize"])
	}
	if json.Unmarshal([]byte(`{"text":"x","marks":{"a":{"b":1}}}`), &run) == nil {
		t.Fatal("nested attribute accepted")
	}
}

// A review written by something else, whose block hints mean nothing here, is
// placed by its quotes.
func TestReview_AppliesFromQuotesAlone(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("Please keep the sample cold until testing.\n\nStore upright and sealed.")
	store, held := ApplyReview(doc, mustReview(t, reviewSampleJSON))
	if len(held.Comments)+len(held.Suggestions) > 0 {
		t.Fatalf("held %+v", held)
	}
	if got, want := marked(doc), "Please keep the sample cold until {+the day of +}testing.\nStore [-upright and -]sealed."; got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	if got := (MarkdownFlavor{}).Serialize(doc); got != "Please keep the sample cold until testing.\n\nStore upright and sealed." {
		t.Fatalf("source %q", got)
	}
	th := store.Get("c_01")
	if th == nil || len(th.Replies) != 1 || th.Replies[0].ID != "r_01" {
		t.Fatalf("thread %+v", th)
	}
	if _, st := store.Resolve(th, doc); st != AnchorAttached {
		t.Fatalf("thread status %d", st)
	}
	back := ExtractReview(doc, store, held)
	if back.Removed["c_00"] != 1766649000 {
		t.Fatal("Removed was lost")
	}
	if a := back.Comments[0].Anchor; a.Quote != "sample cold" || a.Before != "Please keep the " {
		t.Fatalf("anchor %+v", a)
	}
}

// reviewCase is a document with pending edits, built directly.
func reviewCase(t *testing.T, src string, edit func(e *Editor, at func(text string, off int) Position)) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.Author, e.Suggesting, e.Comments = "ana", true, NewCommentStore()
	edit(e, func(text string, off int) Position {
		for _, l := range LeavesInOrder(e.Doc) {
			if i := strings.Index(l.Text(), text); i >= 0 {
				return Position{NodeID: l.NodeID(), Offset: len([]rune(l.Text()[:i])) + off}
			}
		}
		t.Fatalf("no %q in %q", text, marked(e.Doc))
		return Position{}
	})
	return e
}

// Hard part 2 and 4: every shape of pending edit comes back as it was.
func TestReview_ShapesRoundTrip(t *testing.T) {
	type at = func(string, int) Position
	for _, c := range []struct {
		name, src string
		edit      func(e *Editor, at at)
		shown     string // marked form, and after "=>" the reloaded one if not the same
		items     int
	}{
		{"insertion inside a deleted range", "Store upright and sealed.", func(e *Editor, at at) {
			e.DeleteRange(Range{Anchor: at("upright", 0), Focus: at(" sealed", 0)})
			e.InsertText(at("and", 0), "flat ")
		}, "Store [-upright -]{+flat +}[-and-] sealed.", 2},
		{"replace", "Store upright and sealed.", func(e *Editor, at at) {
			e.ReplaceRange(Range{Anchor: at("upright", 0), Focus: at("upright", 7)}, "flat")
		}, "Store {+flat+}[-upright-] and sealed.", 2},
		{"insertions of two people at one point", "ab", func(e *Editor, at at) {
			e.InsertText(at("ab", 1), "ANA")
			e.Author = "ben"
			e.InsertText(at("b", 0), "BEN")
		}, "a{+ANABEN+}b", 2},
		{"adjacent deletions of two people", "one two three", func(e *Editor, at at) {
			e.DeleteRange(Range{Anchor: at("one", 0), Focus: at("two", 0)})
			e.Author = "ben"
			e.DeleteRange(Range{Anchor: at("two", 0), Focus: at("three", 0)})
		}, "[-one two -]three", 2},
		{"key by key deletion is one", "abcdef", func(e *Editor, at at) {
			for i := 4; i > 1; i-- {
				e.DeleteRange(Range{Anchor: at("abcdef"[i-1:i], 0), Focus: at("abcdef"[i-1:i], 1)})
			}
		}, "a[-bcd-]ef", 1},
		{"deletion across formats and blocks", "a **b** c\n\n- d e", func(e *Editor, at at) {
			e.DeleteRange(Range{Anchor: at("a ", 1), Focus: at("d", 1)})
		}, "a[- b c-]\n[-d-] e", 2},
		{"formatted insertion", "see  here", func(e *Editor, at at) {
			e.InsertText(at("see ", 4), "the ")
			e.Selection = Range{Anchor: e.Selection.Focus, Focus: e.Selection.Focus}
			e.ToggleMark("bold")
			e.InsertText(e.Selection.Focus, "guide")
		}, "see {+the guide+} here", 1},
		{"edge space typed directly stays with the insertion", "end", func(e *Editor, at at) {
			e.Suggesting = false
			e.InsertText(at("end", 3), " ")
			e.Suggesting = true
			e.InsertText(at("end ", 4), "of it")
		}, "end {+of it+}=>end{+ of it+}", 1},
		{"new paragraph", "one\n\ntwo", func(e *Editor, at at) {
			e.SplitNode(at("one", 3))
			e.InsertText(e.Selection.Focus, "between")
		}, "one\n{+between+}\ntwo", 1},
		{"new first paragraph", "one", func(e *Editor, at at) {
			e.SplitNode(at("one", 0))
			e.InsertText(FirstPosition(e.Doc), "zero")
		}, "{+zero+}\none", 1},
		{"new list items", "- a\n- b", func(e *Editor, at at) {
			for _, s := range []string{"x", "y"} {
				if s == "x" {
					e.Selection = Range{Anchor: at("a", 1), Focus: at("a", 1)}
				}
				list, item, idx, _ := e.listItemContext(e.Selection.Focus)
				e.splitListItem(list, item, idx, e.Selection.Focus)
				e.InsertText(e.Selection.Focus, s)
			}
		}, "a\n{+x+}\n{+y+}\nb", 2},
		{"whole document pending", "", func(e *Editor, at at) {
			e.InsertText(FirstPosition(e.Doc), "hello")
		}, "{+hello+}", 1},
		{"text repeated everywhere", "TBD\n\nTBD\n\nTBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD TBD\n\nTBD", func(e *Editor, at at) {
			leaves := LeavesInOrder(e.Doc)
			e.InsertText(Position{NodeID: leaves[1].NodeID(), Offset: 3}, "x")
			e.InsertText(Position{NodeID: leaves[2].NodeID(), Offset: 51}, "y")
		}, "TBD\nTBD{+x+}\n" + strings.Repeat("TBD ", 12) + "TBD{+y+}" + strings.Repeat(" TBD", 13) + "\nTBD", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := reviewCase(t, c.src, c.edit)
			live, reloaded, differ := strings.Cut(c.shown, "=>")
			if !differ {
				reloaded = live
			}
			if got := marked(e.Doc); got != live {
				t.Fatalf("setup shows\n%s\nwant\n%s", got, live)
			}
			r := ExtractReview(e.Doc, nil, Review{})
			if len(r.Suggestions) != c.items {
				t.Fatalf("%d items, want %d: %s", len(r.Suggestions), c.items, reviewJSON(r))
			}
			if err := checkReviewRoundTrip(e); err != nil {
				t.Fatal(err)
			}
			doc := MarkdownFlavor{}.Parse(e.Source())
			ApplyReview(doc, r)
			if got := marked(doc); got != reloaded {
				t.Fatalf("reloaded\n%s\nwant\n%s", got, reloaded)
			}
		})
	}
}

func TestReview_NewItemsShareOneList(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("intro\n\noutro")
	list := NewListNode(true)
	for _, s := range []string{"one", "two"} {
		it, p, run := NewListItemNode(), NewParagraphNode(), NewTextRunNode(s)
		setAttrs(run, markAttrs([]suggestMark{{Kind: suggestIns, ID: "s_" + s, By: "ana", At: 5, Updated: 5}}))
		p.AppendChild(run)
		it.AppendChild(p)
		list.AppendChild(it)
	}
	doc.InsertChildAt(1, list)
	src := MarkdownFlavor{}.Serialize(doc)
	if src != "intro\n\noutro" {
		t.Fatalf("source %q", src)
	}
	r := ExtractReview(doc, nil, Review{})
	check := func(r Review, want string) {
		t.Helper()
		back := MarkdownFlavor{}.Parse(src)
		if _, held := ApplyReview(back, r); len(held.Suggestions) > 0 {
			t.Fatalf("held %s", reviewJSON(held))
		}
		clearSuggestions(back)
		if got := (MarkdownFlavor{}).Serialize(back); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	check(r, "intro\n\n1. one\n2. two\n\noutro")
	// Either item stands without the other.
	check(Review{Suggestions: r.Suggestions[1:]}, "intro\n\n1. two\n\noutro")
	check(Review{Suggestions: r.Suggestions[:1]}, "intro\n\n1. one\n\noutro")
}

// Two people's deletions of overlapping text only meet in a merge. Both stay
// whole.
func TestReview_OverlappingDeletionsBothSurvive(t *testing.T) {
	const src = "one two three four"
	del := func(id, by, before, quote, after string, at int64) Review {
		return Review{Suggestions: []ReviewSuggestion{{ID: id, Kind: ReviewDelete, By: by, At: at, Updated: at,
			Anchor: ReviewAnchor{Before: before, Quote: quote, After: after}}}}
	}
	r := MergeReview(del("s_a", "ana", "", "one two three", " four", 1), del("s_b", "ben", "one ", "two three four", "", 2))
	doc := MarkdownFlavor{}.Parse(src)
	if _, held := ApplyReview(doc, r); len(held.Suggestions) > 0 {
		t.Fatalf("held %s", reviewJSON(held))
	}
	if got := marked(doc); got != "[-one two three four-]" {
		t.Fatal(got)
	}
	back := ExtractReview(doc, nil, Review{})
	if len(back.Suggestions) != 2 || back.Suggestions[0].Anchor.Quote != "one two three" || back.Suggestions[1].Anchor.Quote != "two three four" {
		t.Fatalf("got %s", reviewJSON(back))
	}
	if back.Suggestions[0].By != "ana" || back.Suggestions[1].By != "ben" {
		t.Fatal("authors mixed up")
	}
}

// Hard parts 1 and 3: where an anchor lands after the document changed.
func TestReview_ReanchorsAfterEdits(t *testing.T) {
	cold := "Keep the sample cold until the courier arrives at the door."
	for _, c := range []struct {
		name, was, now string
		quote          string // the n-th occurrence is commented on
		nth            int
		want           string // text of the block it lands in, "" for an orphan
	}{
		{"block moved", cold + "\n\nother", "new\n\nother\n\nmore\n\n" + cold, "sample cold", 0, cold},
		{"space changed", cold, "Keep  the sample   cold until the courier arrives at the door.", "sample cold", 0, "Keep  the sample   cold until the courier arrives at the door."},
		{"text after it rewritten", "a\n\n" + cold + "\n\nb", "x\n\n" + "Keep the sample cold for now, please.\n\ny", "sample cold", 0, "Keep the sample cold for now, please."},
		{"quote itself rewritten", cold, "Keep the specimen cold until the courier arrives at the door.", "sample", 0, ""},
		{"second of two alike, edit above", "TBD\n\nmid\n\nTBD\n\nend", "changed\n\nTBD\n\nmid\n\nTBD\n\nend", "TBD", 1, "TBD"},
		{"one of two alike removed", "TBD\n\nmid\n\nTBD\n\nend", "x\n\nmid\n\nTBD\n\ny", "TBD", 0, ""},
		{"copy added below", cold + "\n\nend", cold + "\n\nend\n\n" + cold, "sample cold", 0, cold},
		{"copy added, could be either", cold, cold + "\n\nmid\n\n" + cold, "sample cold", 0, ""},
		{"copy added on both sides of a change", cold, "x\n\n" + cold + "\n\nmid\n\n" + cold + "\n\ny", "sample cold", 0, ""},
		{"other half of a repeated phrase survives", "Keep the sample cold until testing.\n\nKeep the sample cold in transport.", "Gone.\n\nKeep the sample cold in transport.\n\nz", "sample cold", 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			fl := MarkdownFlavor{}
			doc := fl.Parse(c.was)
			tx := readReviewText(doc)
			spans := tx.find(c.quote, 99)
			r := Review{Comments: []ReviewThread{{ID: "c", Open: true, Anchor: tx.anchorAt(spans[c.nth].block, spans[c.nth].from, spans[c.nth].to)}}}
			now := fl.Parse(c.now)
			_, held := ApplyReview(now, r)
			sp, ok := readReviewText(now).locate(r.Comments[0].Anchor)
			if (c.want == "") != (len(held.Comments) == 1) || ok != (c.want != "") {
				t.Fatalf("orphaned %v, want %v (hint %s)", len(held.Comments) == 1, c.want == "", r.Comments[0].Anchor.Block)
			}
			if !ok {
				if held.Comments[0].Anchor.Quote != c.quote {
					t.Fatal("the orphan lost its quote")
				}
				return
			}
			b := readReviewText(now).blocks[sp.block]
			if string(b.text) != c.want || foldSpace(string(b.text[sp.from:sp.to])) != c.quote {
				t.Fatalf("landed on %q in %q", string(b.text[sp.from:sp.to]), string(b.text))
			}
			if c.name == "copy added below" && sp.block != 0 || c.nth == 1 && sp.block != 3 {
				t.Fatalf("landed in block %d, not the one it was on", sp.block)
			}
		})
	}
}

// An orphan is written back unchanged by every save until its text returns.
func TestReview_OrphansSurviveSaves(t *testing.T) {
	e := reviewCase(t, "Store upright and sealed in the dark.", func(e *Editor, at func(string, int) Position) {
		e.DeleteRange(Range{Anchor: at("upright", 0), Focus: at("upright", 7)})
		e.InsertText(at("sealed", 0), "well ")
		e.Comments.Add(AnchorForRange(e.Doc, Range{Anchor: at("dark", 0), Focus: at("dark", 4)}), "ben", "why?")
	})
	first := ExtractReview(e.Doc, e.Comments, Review{Removed: map[string]int64{"s_old": 9}})
	r := first
	for range 3 {
		doc := MarkdownFlavor{}.Parse("Something else entirely.")
		store, held := ApplyReview(doc, r)
		if len(held.Suggestions) != 2 || len(held.Comments) != 1 {
			t.Fatalf("held %s", reviewJSON(held))
		}
		if marked(doc) != "Something else entirely." {
			t.Fatalf("an orphan touched the text: %s", marked(doc))
		}
		r = ExtractReview(doc, store, held)
		if reviewJSON(r) != reviewJSON(first) {
			t.Fatalf("a save changed the orphans\ngot  %s\nwant %s", reviewJSON(r), reviewJSON(first))
		}
	}
	doc := MarkdownFlavor{}.Parse(e.Source())
	if _, held := ApplyReview(doc, r); len(held.Suggestions)+len(held.Comments) > 0 {
		t.Fatalf("still orphaned: %s", reviewJSON(held))
	}
	if marked(doc) != marked(e.Doc) {
		t.Fatalf("got %s want %s", marked(doc), marked(e.Doc))
	}
}

func TestReview_CommentsOnPendingTextAndBlocks(t *testing.T) {
	e := reviewCase(t, "Keep cold.\n\n| a |\n| --- |\n| 1 |", func(e *Editor, at func(string, int) Position) {
		e.InsertText(at("cold", 0), "the sample ")
		p := at("sample", 0)
		e.Comments.Add(AnchorForRange(e.Doc, Range{Anchor: p, Focus: Position{NodeID: p.NodeID, Offset: p.Offset + 6}}), "ben", "which?")
		for _, l := range LeavesInOrder(e.Doc) {
			if isEmbedNode(l) {
				e.Comments.Add(AnchorForRange(e.Doc, Range{Anchor: Position{NodeID: l.NodeID()}, Focus: Position{NodeID: l.NodeID(), Offset: 1}}), "ben", "table")
			}
		}
		e.Comments.Add(AnchorForDoc(e.Doc), "ben", "all of it")
	})
	r := ExtractReview(e.Doc, e.Comments, Review{})
	if a := r.Comments[0].Anchor; a.In != r.Suggestions[0].ID || a.Quote != "sample" || a.Before != "the " {
		t.Fatalf("anchor on pending text: %+v", a)
	}
	doc := MarkdownFlavor{}.Parse(e.Source())
	store, held := ApplyReview(doc, r)
	if len(held.Comments) > 0 {
		t.Fatalf("held %s", reviewJSON(held))
	}
	var got []AnchorStatus
	for _, th := range store.Threads() {
		_, st := store.Resolve(th, doc)
		got = append(got, st)
	}
	if !reflect.DeepEqual(got, []AnchorStatus{AnchorAttached, AnchorAttached, AnchorDocLevel}) {
		t.Fatalf("statuses %v", got)
	}
	// Once the insertion is accepted the thread is on plain text.
	r.Suggestions = nil
	accepted := MarkdownFlavor{}.Parse("Keep the sample cold.")
	if _, held := ApplyReview(accepted, r); len(held.Comments) != 1 || held.Comments[0].Text != "table" {
		t.Fatalf("held %s", reviewJSON(held))
	}
}

// Applying the same review to the same text gives every peer the same tree.
func TestReview_AppliedTreesAgree(t *testing.T) {
	e := reviewCase(t, "one two\n\nthree", func(e *Editor, at func(string, int) Position) {
		e.ReplaceRange(Range{Anchor: at("two", 0), Focus: at("two", 3)}, "2")
	})
	r := ExtractReview(e.Doc, nil, Review{})
	form := func() string {
		doc := MarkdownFlavor{}.Parse(e.Source())
		ApplyReview(doc, r)
		return reviewJSON(encodeNode(doc))
	}
	if a, b := form(), form(); a != b {
		t.Fatalf("two loads differ\n%s\n%s", a, b)
	}
}

// Hard part 5: one id per gesture, through everything that copies a run.
func TestReview_IDsFollowTheText(t *testing.T) {
	ids := func(doc Node) map[string]string {
		out := map[string]string{}
		for _, l := range LeavesInOrder(doc) {
			if ms := suggestMarks(l); len(ms) > 0 && l.Text() != "" {
				out[l.Text()] = ms[0].ID
			}
		}
		return out
	}
	peer := MarkdownFlavor{}.Parse("hello world")
	e := reviewCase(t, "hello world", func(e *Editor, at func(string, int) Position) {
		e.OpLog = &peerLog{LocalOpLog: NewLocalOpLog(e.Doc), t: t, peer: peer}
		e.InsertText(at("world", 0), "brave ")
	})
	id := ids(e.Doc)["brave "]
	if id == "" {
		t.Fatal("no id")
	}
	e.InsertText(e.Selection.Focus, "new ")
	if ids(e.Doc)["brave new "] != id {
		t.Fatal("typing on changed the id")
	}
	if ids(e.Doc.Clone())["brave new "] != id || ids(e.Doc.CloneFresh())["brave new "] != id {
		t.Fatal("a clone lost the id")
	}
	p := e.Selection.Focus
	e.SplitNode(Position{NodeID: p.NodeID, Offset: 6})
	if got := ids(e.Doc); got["brave "] != id || got["new "] != id {
		t.Fatalf("Enter dropped the mark: %v", got)
	}
	// Two places need two saved items, the second under an id of its own.
	r := ExtractReview(e.Doc, nil, Review{})
	if len(r.Suggestions) != 2 || r.Suggestions[0].ID != id || r.Suggestions[1].ID != id+".2" {
		t.Fatalf("items %s", reviewJSON(r.Suggestions))
	}
	e.Undo()
	if ids(e.Doc)["brave new "] != id {
		t.Fatalf("undo lost the id: %v", ids(e.Doc))
	}
	// Ops carried it to a peer all along.
	if ids(peer)["brave new "] != id || marked(peer) != marked(e.Doc) {
		t.Fatalf("a peer has %s, want %s", marked(peer), marked(e.Doc))
	}
}

// peerLog applies each op to a second tree too, through the wire form.
type peerLog struct {
	*LocalOpLog
	t    *testing.T
	peer Node
}

func (l *peerLog) Apply(op Op) error {
	b, err := MarshalOp(op)
	if err != nil {
		l.t.Fatal(err)
	}
	o, err := UnmarshalOp(b, MarkdownFlavor{}, nil)
	if err != nil {
		l.t.Fatal(err)
	}
	if err := o.Apply(l.peer); err != nil {
		l.t.Fatal(err)
	}
	return l.LocalOpLog.Apply(op)
}

// A suggestion settled, saved as removed and then brought back by undo must
// not vanish in the next merge.
func TestReview_UndoneRemovalGetsANewID(t *testing.T) {
	e := reviewCase(t, "hello world", func(e *Editor, at func(string, int) Position) {
		e.InsertText(at("world", 0), "brave ")
	})
	id := ExtractReview(e.Doc, nil, Review{}).Suggestions[0].ID
	held := Review{Removed: map[string]int64{id: 7}}
	r := ExtractReview(e.Doc, nil, held)
	if len(r.Suggestions) != 1 || r.Suggestions[0].ID == id {
		t.Fatalf("items %s", reviewJSON(r.Suggestions))
	}
	if m := MergeReview(r, held); len(m.Suggestions) != 1 {
		t.Fatal("the merge dropped live text")
	}
}

func TestStripReview_LeavesTheOriginalAlone(t *testing.T) {
	e := reviewCase(t, "a `code span` b\n\n- item", func(e *Editor, at func(string, int) Position) {
		e.DeleteRange(Range{Anchor: at("code", 2), Focus: at("code", 6)})
		e.InsertText(at("item", 2), "XX")
	})
	before := reviewJSON(encodeNode(e.Doc))
	got := StripReview(e.Doc)
	if reviewJSON(encodeNode(e.Doc)) != before {
		t.Fatal("StripReview changed its argument")
	}
	plain := MarkdownFlavor{}.Parse("a `code span` b\n\n- item")
	if (MarkdownFlavor{}).Serialize(got) != "a `code span` b\n\n- item" || len(LeavesInOrder(got)) != len(LeavesInOrder(plain)) {
		t.Fatalf("stripped %q", MarkdownFlavor{}.Serialize(got))
	}
	if !EqualContent(e.Doc, plain) {
		t.Fatal("pending edits count as content")
	}
	if EqualContent(plain, MarkdownFlavor{}.Parse("a `code span` c\n\n- item")) {
		t.Fatal("a real edit does not")
	}
	fm := MarkdownFlavor{FrontMatter: true}
	if EqualContent(fm.Parse("---\ntitle: a\n---\nx"), fm.Parse("---\ntitle: b\n---\nx")) {
		t.Fatal("front matter is content")
	}
}

// Text that was never accepted must not reach the saved source, and text that
// was in the document must not leave it, whatever gesture moves the marks.
func TestSuggest_MarksNeverSwallowDocumentText(t *testing.T) {
	t.Run("deleting your own insertion takes it back", func(t *testing.T) {
		e := reviewCase(t, "ab", func(e *Editor, at func(string, int) Position) {
			e.InsertText(at("ab", 1), "XYZ")
			e.DeleteRange(Range{Anchor: at("XYZ", 1), Focus: at("XYZ", 3)})
		})
		if got := marked(e.Doc); got != "a{+X+}b" || e.Source() != "ab" {
			t.Fatalf("%q, source %q", got, e.Source())
		}
	})
	t.Run("deleting across someone else's leaves it", func(t *testing.T) {
		e := reviewCase(t, "ab", func(e *Editor, at func(string, int) Position) {
			e.InsertText(at("ab", 1), "XYZ")
			e.Author = "ben"
			e.DeleteRange(Range{Anchor: at("a", 0), Focus: at("b", 1)})
		})
		if got := marked(e.Doc); got != "[-a-]{+XYZ+}[-b-]" || e.Source() != "ab" {
			t.Fatalf("%q, source %q", got, e.Source())
		}
	})
	t.Run("joining a line onto pending text", func(t *testing.T) {
		e := reviewCase(t, "one\n\ntwo", func(e *Editor, at func(string, int) Position) {
			e.InsertText(at("one", 3), "X")
			e.JoinNodes(at("two", 0).NodeID)
		})
		if got := marked(e.Doc); got != "one{+X+}two" || e.Source() != "onetwo" {
			t.Fatalf("%q, source %q", got, e.Source())
		}
		e.Undo()
		if got := marked(e.Doc); got != "one{+X+}\ntwo" {
			t.Fatalf("undo gave %q", got)
		}
	})
	t.Run("typing in a code block edits it", func(t *testing.T) {
		e := reviewCase(t, "```\nabc\n```", func(e *Editor, at func(string, int) Position) {
			e.InsertText(at("abc", 1), "X")
			e.DeleteRange(Range{Anchor: at("aXbc", 2), Focus: at("aXbc", 3)})
		})
		if e.Source() != "```\naXc\n```" || hasSuggestions(e.Doc) {
			t.Fatalf("source %q", e.Source())
		}
	})
}

// Hard part 6: a suggestion is unsaved work though the source has not moved.
func TestEditor_SuggestionsAndTheSavedBaseline(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", MarkdownFlavor{})
	defer e.Close()
	e.Author, e.Suggesting = "ana", true
	var dirty []bool
	e.SubscribeDirtyChanged(func(d bool) { dirty = append(dirty, d) })
	typed := func(s string) {
		e.InsertText(LastPosition(e.Doc), s)
	}
	typed("!")
	if !e.IsDirty() || e.Source() != "hello world" {
		t.Fatalf("dirty %v source %q", e.IsDirty(), e.Source())
	}
	p := e.SavePoint()
	typed("?")
	e.MarkSavedAt(p)
	if !e.IsDirty() {
		t.Fatal("a suggestion made while the save was in flight counts as saved")
	}
	e.MarkSavedAt(e.SavePoint())
	if e.IsDirty() {
		t.Fatal("still dirty after a full save")
	}
	typed(".")
	e.MarkSavedAs(e.Source())
	if !e.IsDirty() {
		t.Fatal("saving the text alone marked the suggestion saved")
	}
	e.MarkSaved()
	if e.IsDirty() || !reflect.DeepEqual(dirty, []bool{true, false, true, false}) {
		t.Fatalf("dirty events %v", dirty)
	}

	// The next session gets it all back, clean.
	p = e.SavePoint()
	p.Review.Suggestions = append(p.Review.Suggestions, ReviewSuggestion{ID: "s_lost", Kind: ReviewDelete, Anchor: ReviewAnchor{Quote: "nowhere"}})
	next := NewEditorFromSource("n", p.Source, MarkdownFlavor{})
	defer next.Close()
	held := next.LoadReview(p.Review)
	if len(held.Suggestions) != 1 || next.IsDirty() || marked(next.Doc) != "hello world{+!?.+}" {
		t.Fatalf("held %s dirty %v text %s", reviewJSON(held), next.IsDirty(), marked(next.Doc))
	}
	if again := next.SavePoint().Review; reviewJSON(again) != reviewJSON(MergeReview(p.Review, Review{})) {
		t.Fatalf("second save: %s", reviewJSON(again))
	}
	next.Reload("other")
	if n := len(next.SavePoint().Review.Suggestions); n != 0 {
		t.Fatal("held review leaked into the next document")
	}
}

func TestEditor_ClipboardAndFlavorSwapKeepPendingText(t *testing.T) {
	e := reviewCase(t, "hello world", func(e *Editor, at func(string, int) Position) {
		e.InsertText(at("world", 0), "brave ")
	})
	e.Selection = wholeDoc(e)
	if got := e.SelectedSerialized(); got != "hello brave world" {
		t.Fatalf("copied %q", got)
	}
	e.SetFlavorKind(FlavorKindPlain)
	if got := e.Source(); got != "hello brave world" {
		t.Fatalf("swapped %q", got)
	}
}

func TestApplyIncoming_KeepsSuggestionsInAReplacedBlock(t *testing.T) {
	base := "Keep the sample cold until testing.\n\nend"
	e := NewEditorFromSource("e", base, MarkdownFlavor{})
	defer e.Close()
	e.Author, e.Suggesting = "ana", true
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 16}, "very ")
	before := ExtractReview(e.Doc, nil, Review{}).Suggestions[0].ID
	res, err := e.ApplyIncoming(base, "Keep the sample cold until noon.\n\nend", "ben")
	if err != nil || res.Clashes != 0 || len(res.Unplaced) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if got := marked(e.Doc); got != "Keep the sample {+very +}cold until noon.\nend" {
		t.Fatal(got)
	}
	if id := ExtractReview(e.Doc, nil, Review{}).Suggestions[0].ID; id != before {
		t.Fatalf("id %s became %s", before, id)
	}
	e.Undo()
	if got := marked(e.Doc); got != "Keep the sample {+very +}cold until testing.\nend" {
		t.Fatalf("undo gave %s", got)
	}

	// With its text gone too, it is kept for the next save.
	res, err = e.ApplyIncoming(base, "Nothing alike.\n\nend", "ben")
	if err != nil || len(res.Unplaced) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if r := e.SavePoint().Review; len(r.Suggestions) != 1 || r.Suggestions[0].ID != before {
		t.Fatalf("saved %s", reviewJSON(r))
	}
}

// --- MergeReview ---

func randomReview(r *rand.Rand) Review {
	out := Review{Removed: map[string]int64{}}
	pick := func(ids ...string) string { return ids[r.Intn(len(ids))] }
	for i := r.Intn(4); i > 0; i-- {
		th := ReviewThread{ID: pick("c1", "c2", "c3"), Text: pick("a", "b"), Open: r.Intn(2) == 0, At: int64(r.Intn(2)), Updated: int64(r.Intn(3))}
		for j := r.Intn(3); j > 0; j-- {
			th.Replies = append(th.Replies, ReviewReply{ID: pick("r1", "r2", "r3"), Text: pick("x", "y"), At: int64(r.Intn(2))})
		}
		out.Comments = append(out.Comments, th)
	}
	for i := r.Intn(4); i > 0; i-- {
		out.Suggestions = append(out.Suggestions, ReviewSuggestion{
			ID: pick("s1", "s2", "s3"), Kind: pick(ReviewInsert, ReviewDelete), Text: pick("p", "q"),
			At: int64(r.Intn(2)), Updated: int64(r.Intn(3)),
		})
	}
	for i := r.Intn(2); i > 0; i-- {
		out.Removed[pick("c1", "s1", "r1", "s2")] = int64(r.Intn(3))
	}
	return out
}

func TestMergeReview_Laws(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < shortCount(20000, mergeReviewLawsShort); i++ {
		a, b, c := randomReview(r), randomReview(r), randomReview(r)
		was := reviewJSON(a) + reviewJSON(b)
		ab := MergeReview(a, b)
		if reviewJSON(a)+reviewJSON(b) != was {
			t.Fatal("MergeReview changed an argument")
		}
		if x, y := reviewJSON(ab), reviewJSON(MergeReview(b, a)); x != y {
			t.Fatalf("not commutative\n%s\n%s", x, y)
		}
		if x, y := reviewJSON(MergeReview(ab, c)), reviewJSON(MergeReview(a, MergeReview(b, c))); x != y {
			t.Fatalf("not associative\n%s\n%s", x, y)
		}
		if x, y := reviewJSON(MergeReview(ab, ab)), reviewJSON(ab); x != y {
			t.Fatalf("not idempotent\n%s\n%s", x, y)
		}
		if x, y := reviewJSON(MergeReview(ab, b)), reviewJSON(ab); x != y {
			t.Fatalf("merging a part again changed it\n%s\n%s", x, y)
		}
		for id := range ab.Removed {
			for _, th := range ab.Comments {
				for _, rp := range th.Replies {
					if rp.ID == id {
						t.Fatal("a removed reply came back")
					}
				}
				if th.ID == id {
					t.Fatal("a removed thread came back")
				}
			}
			for _, s := range ab.Suggestions {
				if s.ID == id {
					t.Fatal("a removed suggestion came back")
				}
			}
		}
	}
}

func TestMergeReview_LaterWinsAndRepliesUnite(t *testing.T) {
	th := func(open bool, updated int64, replies ...string) Review {
		out := ReviewThread{ID: "c", Open: open, Updated: updated}
		for i, id := range replies {
			out.Replies = append(out.Replies, ReviewReply{ID: id, At: int64(i)})
		}
		return Review{Comments: []ReviewThread{out}, Removed: map[string]int64{"x": updated}}
	}
	got := MergeReview(th(false, 20, "r1", "r2"), th(true, 10, "r1", "r3"))
	if c := got.Comments[0]; c.Open || c.Updated != 20 || len(c.Replies) != 3 {
		t.Fatalf("merged %+v", c)
	}
	if got.Removed["x"] != 20 {
		t.Fatalf("removed %v", got.Removed)
	}
}

// --- the headless rule ---

// TestReviewFilesAreHeadless keeps the review code free of the UI, so that it
// can move to a package without one: no glimmer import, no measuring or
// painting, no Editor. outside lists everything it takes from the rest of the
// package, which is what would have to move with it.
func TestReviewFilesAreHeadless(t *testing.T) {
	outside := map[string]bool{}
	for _, name := range strings.Fields(`
		Node DocNode ParagraphNode CodeBlockNode ContainerNode EmbedNode ListNode ThematicBreakNode
		NewParagraphNode NewTextRunNode NewHardBreakNode EnsureHardBreakRuns RenumberDeterministic
		genericNodeShell restoreChrome isHardBreak isTextRun isEmbedNode blockIsAtomic embedReplacementChar
		walkNodes LeavesInOrder FindNode FindParent BlockOf Position Range MetaOf processAuthorID
		serializeGLFM serializeInlineLeaves inlineState isMarkableEmbed markableEmbedText
		spelledAttr spelledPieces`) {
		outside[name] = true
	}
	files, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	mine := map[string]*ast.File{}
	declared := map[string]bool{} // package-level names in the other files
	inside := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		into := declared
		if strings.HasPrefix(f, "review") || f == "comments.go" {
			mine[f], into = file, inside
		}
		for name := range file.Scope.Objects {
			into[name] = true
		}
	}
	if len(mine) < 6 {
		t.Fatalf("only %d review files found", len(mine))
	}
	for name, file := range mine {
		for _, imp := range file.Imports {
			if strings.Contains(imp.Path.Value, ".") {
				t.Errorf("%s imports %s; only the standard library may be used", name, imp.Path.Value)
			}
		}
		for _, id := range file.Unresolved {
			if declared[id.Name] && !inside[id.Name] && !outside[id.Name] {
				t.Errorf("%s uses %s, which is not on the list of what the review code may take from the package", fset.Position(id.Pos()), id.Name)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				switch s.Sel.Name {
				case "Measure", "Paint", "Renderer":
					t.Errorf("%s uses %s", fset.Position(s.Pos()), s.Sel.Name)
				}
			}
			return true
		})
	}
}
