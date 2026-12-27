package editors

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// syncCase is an editor on src with r loaded, as a host opens a page.
func syncCase(t *testing.T, src string, r Review) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.Author = "ana"
	e.LoadReview(r)
	return e
}

// suggestedBy is the review of src after edit, made by who.
func suggestedBy(t *testing.T, src, who string, edit func(e *Editor, at func(string, int) Position)) Review {
	t.Helper()
	e := reviewCase(t, src, func(e *Editor, at func(string, int) Position) {
		e.Author = who
		edit(e, at)
	})
	return e.SavePoint().Review
}

func at(t *testing.T, e *Editor, text string, off int) Position {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if i := strings.Index(l.Text(), text); i >= 0 {
			return Position{NodeID: l.NodeID(), Offset: len([]rune(l.Text()[:i])) + off}
		}
	}
	t.Fatalf("no %q in %q", text, marked(e.Doc))
	return Position{}
}

// caretText is the text before and after the caret in its block.
func caretText(e *Editor) string {
	p := e.Selection.Focus
	var b strings.Builder
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil {
		return "nowhere"
	}
	for _, l := range block.Children() {
		if l.NodeID() == p.NodeID {
			r := []rune(l.Text())
			b.WriteString(string(r[:p.Offset]) + "|" + string(r[p.Offset:]))
			continue
		}
		b.WriteString(l.Text())
	}
	return b.String()
}

// logged counts the ops an editor's log was given.
type logged struct {
	*LocalOpLog
	n int
}

func (l *logged) Apply(op Op) error { l.n++; return l.LocalOpLog.Apply(op) }

// Another person's suggestions and comments arrive while text is being typed in
// the same paragraph.
func TestSyncReview_WhileTyping(t *testing.T) {
	const src = "Keep the sample cold until testing.\n\nStore upright."
	e := syncCase(t, src, Review{})
	log := &logged{LocalOpLog: NewLocalOpLog(e.Doc)}
	e.OpLog = log
	e.Selection = Range{Anchor: at(t, e, "cold", 4), Focus: at(t, e, "cold", 4)}
	e.InsertText(e.Selection.Focus, " and dark")
	theirs := suggestedBy(t, src, "ben", func(e *Editor, at func(string, int) Position) {
		e.DeleteRange(Range{Anchor: at("the ", 0), Focus: at("sample", 0)})
		e.InsertText(at("testing", 0), "the day of ")
		e.Comments.Add(AnchorForRange(e.Doc, Range{Anchor: at("upright", 0), Focus: at("upright", 7)}), "ben", "Why?")
	})
	source, ops := e.Source(), log.n
	fired := 0
	e.SubscribeChanged(func(string) { fired++ })
	if held := e.SyncReview(theirs); len(held.Suggestions)+len(held.Comments) != 0 {
		t.Fatalf("held %s", reviewJSON(held))
	}
	if got := marked(e.Doc); got != "Keep [-the -]sample cold and dark until {+the day of +}testing.\nStore upright." {
		t.Fatalf("shown %q", got)
	}
	if e.Source() != source || !e.IsDirty() {
		t.Fatalf("the text changed, or counts as saved: %q", e.Source())
	}
	if log.n != ops || fired != 0 {
		t.Fatalf("%d ops and %d change events; it is not an edit", log.n-ops, fired)
	}
	if got := caretText(e); got != "Keep the sample cold and dark| until the day of testing." {
		t.Fatalf("caret %q", got)
	}
	if th := e.Comments.Threads(); len(th) != 1 || th[0].Text != "Why?" {
		t.Fatalf("threads %+v", th)
	}

	// Undo takes the typing back and nothing else; redo gives it again.
	for e.Undo() {
	}
	if got := marked(e.Doc); got != "Keep [-the -]sample cold until {+the day of +}testing.\nStore upright." {
		t.Fatalf("after undo %q", got)
	}
	if e.IsDirty() {
		t.Fatal("undoing the typing leaves the page unsaved")
	}
	for e.Redo() {
	}
	if got := marked(e.Doc); got != "Keep [-the -]sample cold and dark until {+the day of +}testing.\nStore upright." {
		t.Fatalf("after redo %q", got)
	}

	// The same again changes nothing: no node is replaced.
	ids := func() string { return reviewJSON(encodeNode(e.Doc)) }
	before := ids()
	e.SyncReview(theirs)
	if ids() != before {
		t.Fatal("syncing the same review twice changed the tree")
	}

	// They are settled elsewhere: the marks go as if declined.
	e.SyncReview(Review{Removed: map[string]int64{theirs.Suggestions[0].ID: 1, theirs.Suggestions[1].ID: 1, theirs.Comments[0].ID: 1}})
	if marked(e.Doc) != "Keep the sample cold and dark until testing.\nStore upright." || e.Source() != source || len(e.Comments.Threads()) != 0 {
		t.Fatalf("after removal %q, %d threads", marked(e.Doc), len(e.Comments.Threads()))
	}
}

// An undo step that puts a run back whole keeps the suggestion that came in it
// since.
func TestSyncReview_UndoAnOwnSuggestionAfter(t *testing.T) {
	const src = "one two three four"
	e := syncCase(t, src, Review{})
	e.Suggesting = true
	e.InsertText(at(t, e, "two", 0), "new ")
	mine := e.SavePoint().Review
	theirs := suggestedBy(t, src, "ben", func(e *Editor, at func(string, int) Position) {
		e.DeleteRange(Range{Anchor: at("four", 0), Focus: at("four", 4)})
	})
	e.SyncReview(MergeReview(mine, theirs))
	if got := marked(e.Doc); got != "one {+new +}two three [-four-]" {
		t.Fatalf("shown %q", got)
	}
	e.Undo()
	if got := marked(e.Doc); got != "one two three [-four-]" {
		t.Fatalf("after undo %q", got)
	}
	e.Redo()
	if got := marked(e.Doc); got != "one {+new +}two three [-four-]" {
		t.Fatalf("after redo %q", got)
	}
}

// Marks made before another person's suggestion cuts their runs up are undone and
// done again beside it.
func TestSyncReview_UndoMarksAfter(t *testing.T) {
	const src = "one two three four five six\n\nseven eight nine"
	words := strings.Fields(src)
	n := 600
	if testing.Short() {
		n = 150
	}
	for seed := range n {
		r := rand.New(rand.NewSource(int64(seed)))
		theirs := suggestedBy(t, src, "ben", func(e *Editor, at func(string, int) Position) {
			for _, i := range r.Perm(len(words))[:1+r.Intn(2)] {
				w := words[i]
				if off := r.Intn(2); r.Intn(2) == 0 {
					e.InsertText(at(w, off), "B")
				} else {
					e.DeleteRange(Range{Anchor: at(w, off), Focus: at(w, off+1)})
				}
			}
		})
		e := syncCase(t, src, Review{})
		edits := 0
		edit := func() {
			var runs []Node
			for _, l := range LeavesInOrder(e.Doc) {
				if l.RuneCount() > 1 && suggestKind(l) == "" {
					runs = append(runs, l)
				}
			}
			l := runs[r.Intn(len(runs))]
			a := r.Intn(l.RuneCount() - 1)
			span := Range{Anchor: Position{l.NodeID(), a}, Focus: Position{l.NodeID(), a + 1 + r.Intn(l.RuneCount()-a)}}
			had := len(e.History.undos["ana"])
			switch r.Intn(5) {
			case 0:
				e.InsertText(span.Anchor, "zz")
			case 1:
				e.ApplyMark(span, "italic", true)
			case 2:
				e.ApplyMark(span, "bold", false)
			default:
				e.ApplyMark(span, "bold", true)
			}
			e.History.breakNext["ana"] = true
			edits += len(e.History.undos["ana"]) - had
		}
		for range 1 + r.Intn(4) {
			edit()
		}
		e.SyncReview(theirs)
		for range r.Intn(3) {
			edit()
		}
		source := e.Source()
		for round := range 2 {
			for range edits {
				e.Undo()
			}
			if e.Source() != src {
				t.Fatalf("seed %d: undone %d times it is %q", seed, round+1, e.Source())
			}
			if got := len(e.SavePoint().Review.Suggestions); got != len(theirs.Suggestions) {
				t.Fatalf("seed %d: %d suggestions after undo, want %d: %q", seed, got, len(theirs.Suggestions), marked(e.Doc))
			}
			for range edits {
				e.Redo()
			}
			// Text typed at the edge of a mark may come back on its other side.
			if plain := strings.NewReplacer("*", ""); plain.Replace(e.Source()) != plain.Replace(source) {
				t.Fatalf("seed %d: done again %d times it is\n%q, want\n%q", seed, round+1, e.Source(), source)
			}
		}
	}
}

// A paragraph only a suggestion filled goes with it, the caret beside it.
func TestSyncReview_NewBlocks(t *testing.T) {
	const src = "- one\n- two"
	r := suggestedBy(t, src, "ben", func(e *Editor, at func(string, int) Position) {
		e.SplitNode(at("two", 3))
		e.InsertText(e.Selection.Focus, "three")
	})
	e := syncCase(t, src, Review{})
	was := e.Source()
	e.SyncReview(r)
	if marked(e.Doc) != "one\ntwo\n{+three+}" || e.Source() != was {
		t.Fatalf("shown %q, source %q", marked(e.Doc), e.Source())
	}
	e.Selection = Range{Anchor: at(t, e, "three", 2), Focus: at(t, e, "three", 2)}
	e.SyncReview(Review{Removed: map[string]int64{r.Suggestions[0].ID: 1}})
	if marked(e.Doc) != "one\ntwo" || caretText(e) != "two|" {
		t.Fatalf("shown %q, caret %q", marked(e.Doc), caretText(e))
	}
}

// Two editors that hold the same tree hold the same tree after the same sync,
// ids included, or the ops of one would miss in the other.
func TestSyncReview_PeersStayAlike(t *testing.T) {
	const src = "one two three\n\nfour five"
	r := suggestedBy(t, src, "ben", func(e *Editor, at func(string, int) Position) {
		e.ReplaceRange(Range{Anchor: at("two", 0), Focus: at("two", 3)}, "2")
		e.InsertText(at("five", 0), "and ")
	})
	form := func() string {
		e := syncCase(t, src, Review{})
		e.SyncReview(r)
		return reviewJSON(encodeNode(e.Doc))
	}
	if a, b := form(), form(); a != b {
		t.Fatalf("two editors differ\n%s\n%s", a, b)
	}
}

// Over random documents: syncing from one review to another gives what loading
// the other gives, and never touches the text, typed text included.
func TestSyncReview_IsLoadingOnALiveDocument(t *testing.T) {
	n := 1500
	if testing.Short() {
		n = 300
	}
	some := func(r *rand.Rand, all Review) Review {
		out := Review{Removed: map[string]int64{}}
		for _, th := range all.Comments {
			if r.Intn(3) > 0 {
				out.Comments = append(out.Comments, th)
			} else {
				out.Removed[th.ID] = 1
			}
		}
		for _, s := range all.Suggestions {
			if r.Intn(3) > 0 {
				out.Suggestions = append(out.Suggestions, s)
			} else {
				out.Removed[s.ID] = 1
			}
		}
		return out
	}
	tried := 0
	for seed := 0; seed < n; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		a := NewEditorFromSource("a", randomReviewDoc(r), MarkdownFlavor{})
		a.Comments = NewCommentStore()
		randomSuggesting(r, a, 1+r.Intn(8))
		p := a.SavePoint()
		a.Close()
		fl := MarkdownFlavor{}
		if fl.Serialize(fl.Parse(p.Source)) != p.Source || sharePoint(p.Review) {
			continue
		}
		from, to := some(r, p.Review), some(r, p.Review)
		load := func(rv Review) (*Editor, Review) {
			e := NewEditorFromSource("e", p.Source, fl)
			e.Author = "zoe"
			return e, e.LoadReview(rv)
		}
		want, wantHeld := load(to)
		e, _ := load(from)
		var problem string
		check := func(when string) {
			if problem != "" {
				return
			}
			switch {
			case e.Source() != p.Source:
				problem = fmt.Sprintf("%s the text is %q, want %q", when, e.Source(), p.Source)
			case markedText(e.Doc) != markedText(want.Doc):
				problem = fmt.Sprintf("%s it shows\n%s\nwant\n%s", when, markedText(e.Doc), markedText(want.Doc))
			case len(e.heldReview.Suggestions) != len(wantHeld.Suggestions):
				problem = fmt.Sprintf("%s %d are held, want %d", when, len(e.heldReview.Suggestions), len(wantHeld.Suggestions))
			}
		}
		// Typed before and undone after.
		var runs []Node
		for _, l := range LeavesInOrder(e.Doc) {
			if isTextRun(l) && l.RuneCount() > 0 && suggestKind(l) == "" && !e.inCodeBlock(l.NodeID()) {
				runs = append(runs, l)
			}
		}
		typed := len(runs) > 0 && r.Intn(2) == 0
		if typed {
			l := runs[r.Intn(len(runs))]
			e.InsertText(Position{NodeID: l.NodeID(), Offset: r.Intn(l.RuneCount() + 1)}, "zz")
		}
		held := e.SyncReview(to)
		if typed {
			if len(held.Suggestions) == len(wantHeld.Suggestions) && len(held.Comments) == len(wantHeld.Comments) {
				e.Undo()
				check("after undo")
				tried++
			}
		} else {
			check("after the sync")
			if got, w := len(e.Comments.Highlights(e.Doc)), len(want.Comments.Highlights(want.Doc)); got < w {
				// More is no fault: the live document knows a place from
				// before that the loaded one cannot find by its text.
				problem = fmt.Sprintf("%d threads have a place, want %d", got, w)
			}
			tried++
		}
		ids := map[string]bool{}
		walkNodes(e.Doc, func(n Node) bool {
			if ids[n.NodeID()] {
				problem = "two nodes have the id " + n.NodeID()
			}
			ids[n.NodeID()] = true
			return true
		})
		e.Close()
		want.Close()
		if problem != "" {
			t.Fatalf("seed %d: %s\nsource %q\nfrom %s\nto %s", seed, problem, p.Source, reviewJSON(from), reviewJSON(to))
		}
	}
	if tried < n/2 {
		t.Fatalf("only %d of %d documents could be checked", tried, n)
	}
}

// sharePoint reports whether two insertions stand at one point. Which comes
// first is settled when they are loaded together, not when one arrives later.
func sharePoint(r Review) bool {
	seen := map[ReviewAnchor]bool{}
	for _, s := range r.Suggestions {
		if s.Kind == ReviewInsert {
			if seen[s.Anchor] {
				return true
			}
			seen[s.Anchor] = true
		}
	}
	return false
}

// markedText is marked without empty blocks, which a reload drops.
func markedText(doc Node) string {
	return strings.Join(slices.DeleteFunc(strings.Split(marked(doc), "\n"), func(s string) bool { return strings.TrimSpace(s) == "" }), "\n")
}

// Text typed beside a comment does not cost it its place; text typed in it does.
func TestReattachComments(t *testing.T) {
	e := syncCase(t, "Keep the sample cold until testing begins in the lab.", Review{})
	e.Comments = NewCommentStore()
	th := e.Comments.Add(AnchorForRange(e.Doc, Range{Anchor: at(t, e, "sample", 0), Focus: at(t, e, "cold", 4)}), "ana", "How cold?")
	status := func() AnchorStatus { _, s := e.Comments.Resolve(th, e.Doc); return s }
	e.ReattachComments() // notes the place while it is known
	for _, w := range []string{"small ", "very "} {
		e.InsertText(at(t, e, "sample", 0), w)
		if status() != AnchorOrphaned {
			t.Fatal("typing there cost nothing; the check would prove nothing")
		}
		if !e.ReattachComments() || status() != AnchorAttached {
			t.Fatalf("the thread lost its place after %q", w)
		}
	}
	if r, _ := e.Comments.Resolve(th, e.Doc); textIn(e, r) != "sample cold" {
		t.Fatalf("the thread is on %q", textIn(e, r))
	}
	e.InsertText(at(t, e, "cold", 0), "ice ")
	if e.ReattachComments(); status() != AnchorOrphaned {
		t.Fatal("a thread whose own text changed was given a place")
	}
}

func textIn(e *Editor, r Range) string {
	var b strings.Builder
	for _, sp := range leavesInRange(e.Doc, r) {
		b.WriteString(string([]rune(sp.leaf.Text())[sp.a:sp.b]))
	}
	return b.String()
}

func TestRebaseReview(t *testing.T) {
	th := func(id, author, text string, open bool, replies ...ReviewReply) ReviewThread {
		return ReviewThread{ID: id, Author: author, Text: text, Open: open, Replies: replies, At: 1, Updated: 1}
	}
	rp := func(id, text string) ReviewReply { return ReviewReply{ID: id, Author: "x", Text: text, At: 1} }
	ins := func(id, text string) ReviewSuggestion {
		return ReviewSuggestion{ID: id, Kind: ReviewInsert, Text: text, By: "x", At: 1, Updated: 1}
	}
	base := Review{Comments: []ReviewThread{th("a", "x", "a", true, rp("a1", "one")), th("b", "x", "b", true), th("g", "x", "g", true)},
		Suggestions: []ReviewSuggestion{ins("s", "s"), ins("t", "t"), ins("u", "u")}}
	mine := Review{Comments: []ReviewThread{th("a", "x", "a", true, rp("a1", "one"), rp("a2", "mine")), th("g", "x", "g", true, rp("g1", "typed")), th("n", "me", "new", true)},
		Suggestions: []ReviewSuggestion{ins("s", "s more"), ins("u", "u"), ins("v", "v")}}
	theirs := Review{Comments: []ReviewThread{th("a", "x", "a", false, rp("a1", "one"), rp("a3", "theirs")), th("b", "x", "b", true), th("m", "y", "other", true)},
		Suggestions: []ReviewSuggestion{ins("s", "s"), ins("t", "t"), ins("w", "w")}, Removed: map[string]int64{"g": 5, "u": 5}}

	change, any := DiffReview(base, mine, true)
	if !any || len(change.Comments) != 3 || len(change.Suggestions) != 2 || len(change.Removed) != 2 {
		t.Fatalf("change %s", reviewJSON(change))
	}
	got, lost := RebaseReview(base, mine, theirs)
	var ids []string
	for _, x := range got.Comments {
		s := x.ID
		if !x.Open {
			s += "closed"
		}
		for _, r := range x.Replies {
			s += "+" + r.ID
		}
		ids = append(ids, s)
	}
	for _, x := range got.Suggestions {
		ids = append(ids, x.ID+":"+x.Text)
	}
	slices.Sort(ids)
	if s := strings.Join(ids, " "); s != "aclosed+a1+a2+a3 m n s:s more v:v w:w" {
		t.Errorf("rebased: %s", s)
	}
	if len(lost) != 1 || lost[0].Text != "typed" {
		t.Errorf("lost %+v, want the reply to the removed thread", lost)
	}
	for _, id := range []string{"b", "t", "g", "u"} {
		if _, ok := got.Removed[id]; !ok {
			t.Errorf("%s is not removed", id)
		}
	}
	// Doing it again on what came of it changes nothing.
	again, _ := RebaseReview(theirs, got, got)
	if reviewJSON(again) != reviewJSON(got) {
		t.Errorf("again %s\nwant %s", reviewJSON(again), reviewJSON(got))
	}
	if _, any := DiffReview(got, got, true); any {
		t.Error("a review differs from itself")
	}
}

// A suggestion that is rejected and brought back by undo before the store has
// answered the rejection stays, under an id the store will take: a removed one is
// gone for good. One that somebody else removed does not come back.
func TestRebaseReviewKeepsWhatUndoBroughtBack(t *testing.T) {
	with := Review{Suggestions: []ReviewSuggestion{{ID: "s", Kind: ReviewInsert, Text: "s", By: "x", At: 1, Updated: 1}}}
	answer := Review{Removed: map[string]int64{"s": 5}}
	for name, sent := range map[string]Review{"not noted": {}, "noted": answer} {
		got, _ := RebaseReview(sent, with, answer)
		if _, gone := got.Removed["s"]; !gone || len(got.Suggestions) != 1 || got.Suggestions[0].ID != "s.2" {
			t.Errorf("removal %s in what was sent: %s", name, reviewJSON(got))
		}
		if change, any := DiffReview(answer, got, false); !any || len(change.Suggestions) != 1 {
			t.Errorf("nothing to store again: %s", reviewJSON(change))
		}
	}
	if got, _ := RebaseReview(with, with, answer); len(got.Suggestions) != 0 {
		t.Errorf("somebody else's removal is undone: %s", reviewJSON(got))
	}
}

// A review that words a suggestion anew leaves what somebody types in it at that
// moment, and counts once when all are told of it at the same time.
func TestSyncReview_RewordedWhileTyping(t *testing.T) {
	r := newTwoReplicas(t, "one two")
	s := ReviewSuggestion{ID: "s1", Kind: ReviewInsert, Text: "new big ", By: "z", At: 1, Updated: 1,
		Anchor: ReviewAnchor{Block: "0", Before: "one ", After: "two"}}
	r.a.SyncReview(Review{Suggestions: []ReviewSuggestion{s}})
	r.b.SyncReview(Review{Suggestions: []ReviewSuggestion{s}})
	if got := marked(r.b.Doc); got != "one {+new big +}two" || got != marked(r.a.Doc) {
		t.Fatalf("a has %q, b has %q", marked(r.a.Doc), got)
	}
	r.hold = true
	p := at(t, r.b, "new", 1)
	r.b.InsertText(p, "XX")
	s.Text, s.Updated = "new very big ", 2
	r.a.SyncReview(Review{Suggestions: []ReviewSuggestion{s}})
	r.deliver()
	if a, b := coText(r.a.Doc), coText(r.b.Doc); a != b || a != "one nXXew very big two" {
		t.Errorf("a has %q, b has %q", a, b)
	}
	r.hold = true
	s.Text = "new very big red "
	for _, e := range []*Editor{r.a, r.b} {
		s.Text = strings.Replace(newExtractor(e.Doc, Review{}).items[0].Text, "big ", "", 1) + "red "
		e.SyncReview(Review{Suggestions: []ReviewSuggestion{s}})
	}
	r.deliver()
	if a, b := coText(r.a.Doc), coText(r.b.Doc); a != b || a != "one nXXew very red two" {
		t.Errorf("both at once: a has %q, b has %q", a, b)
	}
}

// Someone who opens a document others have been writing in takes their tree:
// from then on ops land where they were meant, in both directions.
func TestAdoptSnapshot(t *testing.T) {
	const src = "---\ntitle: T\n---\n\none two\n\nthree four"
	fl := MarkdownFlavor{FrontMatter: true}
	open := func(author string) (*Editor, *MergeOpLog) {
		e := NewEditorFromSource(author, src, fl)
		t.Cleanup(e.Close)
		l := NewMergeOpLog(e.Doc)
		e.OpLog, e.Author = l, author
		return e, l
	}
	send := func(from *MergeOpLog, to *MergeOpLog) {
		from.OnRemote(func(op Op) {
			b, err := MarshalOp(op)
			if err != nil {
				t.Fatal(err)
			}
			in, err := UnmarshalOp(b, fl, nil)
			if err != nil {
				t.Fatal(err)
			}
			to.Receive(in)
		})
	}
	a, la := open("ana")
	a.Suggesting = true
	a.InsertText(at(t, a, "two", 0), "new ")
	a.Suggesting = false
	a.SplitNode(at(t, a, "three", 5))
	b, lb := open("ben")
	b.Comments = NewCommentStore()
	th := b.Comments.Add(AnchorForRange(b.Doc, Range{Anchor: at(t, b, "two", 0), Focus: at(t, b, "two", 3)}), "ben", "why two?")
	b.Selection = Range{Anchor: at(t, b, "two", 1), Focus: at(t, b, "two", 1)}
	if b.SavedSource() != a.SavedSource() {
		t.Fatal("they did not load the same text")
	}
	snap, err := a.DocSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AdoptSnapshot(snap, nil); err != nil {
		t.Fatal(err)
	}
	if reviewJSON(encodeNode(a.Doc)) != reviewJSON(encodeNode(b.Doc)) || b.Source() != a.Source() || !b.IsDirty() {
		t.Fatalf("not the same tree: %q", b.Source())
	}
	if r, st := b.Comments.Resolve(b.Comments.Get(th.ID), b.Doc); st != AnchorAttached || textIn(b, r) != "two" {
		t.Error("the comment lost its place")
	}
	send(la, lb)
	send(lb, la)
	b.InsertText(at(t, b, "four", 0), "and ")
	a.InsertText(at(t, a, "one", 0), "zero ")
	if a.Source() != b.Source() || marked(a.Doc) != marked(b.Doc) || !strings.Contains(marked(a.Doc), "zero one {+new +}two") || !strings.Contains(a.Source(), "and four") {
		t.Fatalf("a has %q\nb has %q", marked(a.Doc), marked(b.Doc))
	}
	if err := b.AdoptSnapshot([]byte(`{"v":1,"doc":{"type":"paragraph"}}`), nil); err == nil {
		t.Error("something that is no document was taken")
	}
}

// Ben opens the page after the others have saved it, with the review state that is
// stored: a suggestion they have never heard of, and one they have accepted since. He
// takes their document, and brings them the first and not the second.
func TestAdoptSnapshotBringsNewSuggestions(t *testing.T) {
	fl := MarkdownFlavor{}
	open := func(author, src string, r *Review) (*Editor, *MergeOpLog) {
		e := NewEditorFromSource(author, src, fl)
		t.Cleanup(e.Close)
		if r != nil {
			e.LoadReview(*r)
		}
		l := NewMergeOpLog(e.Doc)
		e.OpLog, e.Author = l, author
		return e, l
	}
	suggest := func(src, who, word, text string) Review {
		e, _ := open(who, src, nil)
		e.Suggesting = true
		e.InsertText(at(t, e, word, 0), text)
		return e.SavePoint().Review
	}
	old := suggest("one two\n\nthree", "cy", "two", "new ")
	a, la := open("ana", "one two\n\nthree", &old)
	a.InsertText(at(t, a, "three", 0), "saved ")
	a.AcceptSuggestions(Range{Anchor: at(t, a, "new", 0), Focus: at(t, a, "new", 4)})

	const stored = "one two\n\nsaved three"
	both := suggest(stored, "dee", "three", "very ")
	both.Suggestions = append(both.Suggestions, old.Suggestions...)
	b, lb := open("ben", stored, &both)
	if la.Origin() == lb.Origin() {
		t.Fatal("they opened the same document")
	}
	lb.OnRemote(func(op Op) {
		data, err := MarshalOp(op)
		if err != nil {
			t.Fatal(err)
		}
		in, err := UnmarshalOp(data, fl, nil)
		if err != nil {
			t.Fatal(err)
		}
		la.Receive(in)
	})
	snap, err := a.DocSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AdoptSnapshot(snap, nil); err != nil {
		t.Fatal(err)
	}
	if want := "one new two\nsaved {+very +}three"; marked(b.Doc) != want || marked(a.Doc) != want {
		t.Errorf("a has %q\nb has %q, want %q", marked(a.Doc), marked(b.Doc), want)
	}
}

// A suggested list item is reworded again and again while the item it stands behind is
// written in and broken in two: each time the last words are what is there.
func TestSyncReview_RewordsANewBlock(t *testing.T) {
	e := NewEditorFromSource("ana", "one\n\n- a\n- two\n\nend", MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.OpLog, e.Author, e.Suggesting = NewMergeOpLog(e.Doc), "ana", true
	e.SplitNode(at(t, e, "two", 3))
	e.InsertText(e.Selection.Focus, "Q")
	e.Suggesting = false
	reword := func(text, want string) {
		t.Helper()
		r := e.SavePoint().Review
		r.Suggestions = slices.Clone(r.Suggestions)
		if len(r.Suggestions) != 1 {
			t.Fatalf("%d suggestions", len(r.Suggestions))
		}
		r.Suggestions[0].Text = text
		if held := e.SyncReview(r); len(held.Suggestions) > 0 || marked(e.Doc) != want {
			t.Fatalf("%q, want %q; held %+v", marked(e.Doc), want, held.Suggestions)
		}
	}
	reword("QR", "one\na\ntwo\n{+QR+}\nend")
	e.InsertText(at(t, e, "two", 0), "x")
	e.SplitNode(at(t, e, "wo", 0))
	reword("QRS", "one\na\nxt\nwo\n{+QRS+}\nend")
}

// SourceAt is what somebody has who has seen that much and no more.
func TestSourceAt(t *testing.T) {
	const src = "one two\n\nthree"
	a, b := NewEditorFromSource("a", src, MarkdownFlavor{}), NewEditorFromSource("b", src, MarkdownFlavor{})
	a.Author, b.Author = "ana", "ben"
	la, lb := NewMergeOpLog(a.Doc), NewMergeOpLog(b.Doc)
	a.OpLog, b.OpLog = la, lb
	if got := a.SourceAt(nil); got != src {
		t.Fatalf("with nothing written: %q", got)
	}
	a.InsertText(at(t, a, "one", 3), " and")
	a.SplitNode(at(t, a, "two", 0))
	b.InsertText(at(t, b, "three", 0), "of ")
	mine, theirs, vv := a.Source(), b.Source(), la.VersionVector()
	la.Converge(lb.Missing(nil))
	a.InsertText(at(t, a, "of", 0), "more ")
	for _, c := range []struct {
		vv   map[string]uint64
		want string
	}{{nil, src}, {vv, mine}, {lb.VersionVector(), theirs}, {la.VersionVector(), a.Source()}} {
		if got := a.SourceAt(c.vv); got != c.want {
			t.Errorf("at %v: %q, want %q", c.vv, got, c.want)
		}
	}
}

// One suggestion was reworded both here and in the document taken over: both stay, for
// somebody to choose.
func TestAdoptSnapshotKeepsBothRewordings(t *testing.T) {
	open := func(author, src string, r Review) *Editor {
		e := NewEditorFromSource(author, src, MarkdownFlavor{})
		t.Cleanup(e.Close)
		e.LoadReview(r)
		e.OpLog, e.Author = NewMergeOpLog(e.Doc), author
		return e
	}
	by := NewEditorFromSource("cy", "one two", MarkdownFlavor{})
	by.Author, by.Suggesting = "cy", true
	by.InsertText(at(t, by, "two", 0), "new ")
	r := by.SavePoint().Review
	a, b := open("ana", "one two", r), open("ben", "one two\n\nthree", r)
	a.InsertText(at(t, a, "new", 3), "est")
	b.InsertText(at(t, b, "new", 0), "very ")
	snap, err := a.DocSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AdoptSnapshot(snap, nil); err != nil {
		t.Fatal(err)
	}
	if got := marked(b.Doc); !strings.Contains(got, "newest ") || !strings.Contains(got, "very new ") {
		t.Fatalf("%q", got)
	}
}

// Two write at one place at the same moment, one of them suggesting. What the other
// writes is not part of the suggestion, or declining that would take it away.
func TestSuggestingBesideTypingAtOnePlace(t *testing.T) {
	for name, place := range map[string]struct {
		leaf func(e *Editor) Node
		end  bool
	}{
		"paragraph start": {func(e *Editor) Node { return LeavesInOrder(e.Doc)[0] }, false},
		"middle":          {func(e *Editor) Node { return LeavesInOrder(e.Doc)[0] }, true},
		"paragraph end":   {func(e *Editor) Node { return LeavesInOrder(e.Doc)[1] }, true},
		"empty paragraph": {func(e *Editor) Node { return LeavesInOrder(e.Doc)[2] }, false},
	} {
		for _, first := range []bool{true, false} {
			r := newTwoReplicas(t, "hello world")
			last := LeavesInOrder(r.a.Doc)[1]
			r.a.SplitNode(Position{NodeID: last.NodeID(), Offset: last.RuneCount()})
			r.b.Suggesting = true
			write := func(e *Editor, text string) {
				l := place.leaf(e)
				p := Position{NodeID: l.NodeID()}
				if place.end {
					p.Offset = l.RuneCount()
				}
				e.InsertText(p, text)
			}
			r.hold = true
			if first {
				write(r.b, "maybe")
			}
			write(r.a, "mine")
			if !first {
				write(r.b, "maybe")
			}
			r.deliver()
			if a, b := marked(r.a.Doc), marked(r.b.Doc); a != b || !strings.Contains(a, "{+maybe+}") || !strings.Contains(a, "mine") {
				t.Errorf("%s: %q and %q", name, a, b)
			}
		}
	}
}
