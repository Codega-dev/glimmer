package editors

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// twoReplicas are two editors on one text, each the other's peer. What one does
// reaches the other at once, unless hold is set.
type twoReplicas struct {
	t    *testing.T
	a, b *Editor
	hold bool
	sent map[*Editor][]Op // what each did while hold was set
}

func newTwoReplicas(t *testing.T, src string) *twoReplicas {
	t.Helper()
	r := &twoReplicas{t: t, sent: map[*Editor][]Op{}}
	doc := MarkdownFlavor{}.Parse(src)
	var eds []*Editor
	for _, name := range []string{"a", "b"} {
		e := NewEditor(name, MarkdownFlavor{})
		e.Doc, e.Author = doc.Clone(), name
		e.OpLog = NewMergeOpLog(e.Doc)
		eds = append(eds, e)
	}
	r.a, r.b = eds[0], eds[1]
	for i, e := range eds {
		peer := eds[1-i]
		e.OpLog.OnRemote(func(op Op) {
			op = r.wire(op)
			if r.hold {
				r.sent[e] = append(r.sent[e], op)
				return
			}
			peer.OpLog.(*MergeOpLog).Receive(op)
		})
	}
	return r
}

// wire is op as a peer gets it.
func (r *twoReplicas) wire(op Op) Op {
	r.t.Helper()
	data, err := MarshalOp(op)
	if err == nil {
		op, err = UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
	}
	if err != nil {
		r.t.Fatal(err)
	}
	return op
}

// deliver hands over what was held back.
func (r *twoReplicas) deliver() {
	r.hold = false
	for _, op := range r.sent[r.a] {
		r.b.OpLog.(*MergeOpLog).Receive(op)
	}
	for _, op := range r.sent[r.b] {
		r.a.OpLog.(*MergeOpLog).Receive(op)
	}
	clear(r.sent)
}

// same checks that both hold want.
func (r *twoReplicas) same(what, want string) {
	r.t.Helper()
	if a, b := r.a.Source(), r.b.Source(); a != want || b != want {
		r.t.Fatalf("%s: a has %q and b %q, want %q", what, a, b, want)
	}
	if a, b := coTree(r.a.Doc), coTree(r.b.Doc); a != b {
		r.t.Fatalf("%s: the trees differ:\n%s\n%s", what, a, b)
	}
}

func in(leaf Node, from, to int) Range {
	return Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: from}, Focus: Position{NodeID: leaf.NodeID(), Offset: to}}
}

// Undoing what removed a node brings the node back for good: it can be edited and
// removed again, on both sides.
func TestMergeUndoneRemovalCanBeEdited(t *testing.T) {
	const src = "onetwothree."
	r := newTwoReplicas(t, src)
	leaf := LeavesInOrder(r.a.Doc)[0]
	for range 3 {
		if !r.a.SetLink(in(leaf, 3, 6), "two", "x.md") {
			t.Fatal("no link")
		}
		r.same("linked", "one[two](x.md)three.")
		r.a.Undo()
		r.same("undone", src)
	}
	r.a.InsertText(Position{NodeID: leaf.NodeID(), Offset: 3}, "and")
	r.same("typed where it was undone", "oneandtwothree.")
	r.b.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "B")
	r.same("typed by the other", "Boneandtwothree.")
	r.a.Undo()
	r.same("typing undone", "Bonetwothree.")
	r.a.Redo()
	r.same("typing redone", "Boneandtwothree.")
}

// b types in a leaf while a, who has not heard of it, makes a link of a word in it
// and undoes that. a has the typing after both ops, b before both, and a third
// person anywhere among them.
func TestMergeTypingBesideAnUndoneRemoval(t *testing.T) {
	const want = "onetwo!three."
	r := newTwoReplicas(t, "onetwothree.")
	start := r.a.Doc.Clone()
	leaf := LeavesInOrder(r.a.Doc)[0]
	r.hold = true
	r.b.InsertText(Position{NodeID: leaf.NodeID(), Offset: 6}, "!")
	r.a.SetLink(in(leaf, 3, 6), "two", "x.md")
	r.a.Undo()
	typed, undone := slices.Clone(r.sent[r.b]), slices.Clone(r.sent[r.a])
	r.deliver()
	r.same("both", want)
	for at := range len(undone) + 1 {
		l := NewMergeOpLog(start.Clone())
		for _, op := range slices.Insert(slices.Clone(undone), at, typed...) {
			l.Receive(r.wire(op))
		}
		if got := (MarkdownFlavor{}).Serialize(l.doc); got != want || l.Pending() > 0 {
			t.Errorf("typing comes after %d of %d ops: %q, %d ops wait", at, len(undone), got, l.Pending())
		}
	}
}

// Somebody else's removal is not undone with one's own.
func TestMergeUndoLeavesTheOthersRemoval(t *testing.T) {
	r := newTwoReplicas(t, "one\n\ntwo\n\nthree")
	two := r.a.Doc.Children()[1].NodeID()
	r.hold = true
	for _, e := range []*Editor{r.a, r.b} {
		if err := e.applyOp(&OpRemoveNode{NodeID: two, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			t.Fatal(err)
		}
	}
	r.a.Undo()
	r.deliver()
	r.same("one undid", "one\n\nthree")
	r.b.Undo()
	r.same("the other did too", "one\n\ntwo\n\nthree")
}

// The caret stays with the text it is in while others type ahead of it.
func TestCaretStaysWithItsText(t *testing.T) {
	r := newTwoReplicas(t, "onetwo.")
	leaf := LeavesInOrder(r.a.Doc)[0]
	r.a.Selection = in(leaf, 3, 6)
	r.b.OpLog.OnRemote(func(op Op) {
		op = r.wire(op)
		r.a.PostRemote(func() { r.a.OpLog.(*MergeOpLog).Receive(op) })
	})
	r.hold = true // it comes by the inbox instead
	r.b.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "zero ")
	r.a.Update()
	if r.a.Selection != in(leaf, 8, 11) {
		t.Errorf("the selection is at %v in %q", r.a.Selection, r.a.Source())
	}
}

// What goes in at the very start of a paragraph stays there when the paragraph was
// joined to the one before it and that was undone.
func TestMergeStartOfAParagraphJoinedAndPutBack(t *testing.T) {
	setup := func(t *testing.T) (r *twoReplicas, block, leaf string) {
		r = newTwoReplicas(t, "one\n\ntwo three")
		p := r.a.Doc.Children()[1]
		return r, p.NodeID(), p.Children()[0].NodeID()
	}
	t.Run("undo", func(t *testing.T) {
		r, block, leaf := setup(t)
		r.a.DeleteRange(Range{Anchor: Position{NodeID: leaf}, Focus: Position{NodeID: leaf, Offset: 3}})
		r.a.JoinNodes(block)
		r.same("joined", "one three")
		r.a.Undo()
		r.a.Undo()
		r.same("both undone", "one\n\ntwo three")
	})
	t.Run("a peer types", func(t *testing.T) {
		for rounds := 1; rounds <= 3; rounds++ {
			r, block, leaf := setup(t)
			r.hold = true
			for range rounds {
				r.a.JoinNodes(block)
				r.a.Undo()
			}
			r.b.InsertText(Position{NodeID: leaf}, "x")
			r.deliver()
			r.same("typed meanwhile", "one\n\nxtwo three")
		}
	})
}

// A paragraph was split, its first half replaced, and the rest joined to what came
// in its place. The runs of that paragraph keep their order through edits and undo,
// though those of the one that went lie among them in the strip.
func TestMergeUndoAcrossAReplacedParagraph(t *testing.T) {
	r := newTwoReplicas(t, "one **two** six")
	leaves := LeavesInOrder(r.a.Doc)
	r.a.SplitNode(Position{NodeID: leaves[0].NodeID(), Offset: 2})
	for range 2 { // to code and back: a new paragraph
		r.a.Selection = Range{Anchor: FirstPosition(r.a.Doc), Focus: FirstPosition(r.a.Doc)}
		r.a.ToggleCodeBlock()
	}
	r.a.JoinNodes(r.a.Doc.Children()[1].NodeID())
	r.same("joined", "one **two** six")
	r.a.ApplyMark(in(leaves[1], 1, 2), "italic", true)
	r.a.ApplyMark(in(leaves[2], 1, 3), "italic", true)
	r.a.Undo()
	r.a.Undo()
	r.same("undone", "one **two** six")
}

// A join into a paragraph that came to nothing, because its text was taken out
// unseen, does nothing either: it does not wait for that paragraph for ever.
func TestMergeJoinIntoAParagraphThatNeverWas(t *testing.T) {
	r := newTwoReplicas(t, "one\n\ntwo")
	one, two := r.a.Doc.Children()[0], r.a.Doc.Children()[1]
	leaf := one.Children()[0].NodeID()
	r.hold = true
	if err := r.b.applyOp(&OpRemoveNode{NodeID: leaf, AuthorID: "b", Stamp: nextLamportTS()}); err != nil {
		t.Fatal(err)
	}
	r.a.SplitNode(Position{NodeID: leaf, Offset: 1})
	r.a.JoinNodes(two.NodeID())
	r.deliver()
	r.same("joined to what was not there", "\n\ntwo")
	for _, e := range []*Editor{r.a, r.b} {
		if n := e.OpLog.(*MergeOpLog).Pending(); n > 0 {
			t.Errorf("%s waits with %d ops", e.Author, n)
		}
	}
}

// A save between an edit and its undo is nothing to the undo.
func TestMergeUndoAfterASave(t *testing.T) {
	const src = "The quick brown fox."
	r := newTwoReplicas(t, src)
	e := r.a
	id := LeavesInOrder(e.Doc)[0].NodeID()
	e.InsertText(Position{NodeID: id}, "hello")
	e.DeleteRange(Range{Anchor: Position{NodeID: id}, Focus: Position{NodeID: id, Offset: 2}})
	r.same("typed", "lloThe quick brown fox.")
	r.b.OpLog.(*MergeOpLog).AdoptEpoch(e.OpLog.(*MergeOpLog).BeginNewEpoch())
	e.Undo()
	r.same("one undone", "helloThe quick brown fox.")
	e.Undo()
	r.same("both undone", src)
	e.Redo()
	r.same("one redone", "helloThe quick brown fox.")
	e.OpLog.(*MergeOpLog).BeginNewEpoch()
	e.Redo()
	r.same("both redone", "lloThe quick brown fox.")
}

// Typing a letter of a word one has deleted is not undoing that: the word comes back
// whole, and goes whole.
func TestMergeTypingWhatWasDeleted(t *testing.T) {
	for _, letter := range []string{"a", "c", "abc"} {
		r := newTwoReplicas(t, "one")
		id := LeavesInOrder(r.a.Doc)[0].NodeID()
		r.a.InsertText(Position{NodeID: id, Offset: 3}, "abc")
		r.a.DeleteRange(Range{Anchor: Position{NodeID: id, Offset: 3}, Focus: Position{NodeID: id, Offset: 6}})
		r.a.InsertText(Position{NodeID: id, Offset: 3}, letter)
		r.same("typed", "one"+letter)
		for i, want := range []string{"one", "oneabc", "one"} {
			r.a.Undo()
			r.same(fmt.Sprintf("%q, undone %d times", letter, i+1), want)
		}
		for i, want := range []string{"oneabc", "one", "one" + letter} {
			r.a.Redo()
			r.same(fmt.Sprintf("%q, redone %d times", letter, i+1), want)
		}
	}
}

// An undo that would take somebody else's writing away does nothing, and says so once
// for each key press. The next goes on to the step before.
func TestMergeUndoRefusedIsReported(t *testing.T) {
	r := newTwoReplicas(t, "one")
	refused := 0
	defer r.a.SubscribeUndoRefused(func() { refused++ })()
	leaf := LeavesInOrder(r.a.Doc)[0]
	r.a.InsertText(Position{NodeID: leaf.NodeID(), Offset: 3}, " two")
	r.a.SplitNode(Position{NodeID: leaf.NodeID(), Offset: 3})
	second := LeavesInOrder(r.b.Doc)[1]
	r.b.SplitNode(Position{NodeID: second.NodeID(), Offset: 1})
	r.b.Undo()
	r.b.OpLog.Apply(&OpRemoveNode{NodeID: r.b.Doc.Children()[1].NodeID(), AuthorID: "b"})
	r.same("b removed the paragraph", "one")
	if !r.a.Undo() || refused != 1 {
		t.Errorf("undoing a split whose second half is gone: refused %d times", refused)
	}
	r.same("nothing undone", "one")
}

// Alone there is nobody whose work an undo could take.
func TestMergeUndoIsNotRefusedAlone(t *testing.T) {
	for seed := range coSeeds(t) {
		s := newCoSim(seed, 1, coSource, false)
		refused := false
		s.peers[0].ed.SubscribeUndoRefused(func() { refused = true })
		for range 40 {
			s.act(0, coGestures[s.rng.IntN(len(coGestures))], nil)
			if refused {
				s.failf("an undo was refused")
				break
			}
		}
		s.report(t, seed)
	}
}

// A breaks a paragraph and takes that back. C, who has seen the break only, cuts what is
// behind it and takes that back as well, and D types there: the words stay, though the
// piece they are in was three different ones for the three.
func TestMergeTypingInAPieceThatTwoTookBack(t *testing.T) {
	for _, c := range []struct {
		name string
		cut  func(leaf string) Op
		back Op
	}{
		{"mark", func(leaf string) Op { return &OpSplitRun{LeafID: leaf, NewLeafID: "R", Offset: 3} }, &OpJoinRuns{LeftID: "L", RightID: "R"}},
		{"break", func(leaf string) Op { return &OpSplitNode{LeafID: leaf, Offset: 3, NewBlockID: "C", NewLeafID: "R"} }, &OpJoinNodes{LeftBlockID: "B", RightBlockID: "C"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc := MarkdownFlavor{}.Parse("epsilon")
			leaf, block := LeavesInOrder(doc)[0].NodeID(), doc.Children()[0].NodeID()
			l := NewMergeOpLog(doc)
			for _, o := range []struct {
				op   Op
				who  string
				at   uint64
				base map[string]uint64
			}{
				{&OpSplitNode{LeafID: leaf, Offset: 1, NewBlockID: "B", NewLeafID: "L"}, "a", 10, nil},
				{&OpJoinNodes{LeftBlockID: block, RightBlockID: "B"}, "a", 11, map[string]uint64{"a": 10}},
				{c.cut(leaf), "c", 20, nil},
				{c.back, "c", 21, map[string]uint64{"a": 10, "c": 20}},
				{&OpInsertText{NodeID: "L", Offset: 0, Text: "X"}, "d", 30, map[string]uint64{"a": 10, "c": 20}},
			} {
				setAuthor(o.op, o.who)
				setStamp(o.op, o.at)
				o.op.SetBase(o.base)
				l.Receive(o.op)
			}
			if got := coText(doc); got != "eXpsilon" || l.Pending() != 0 {
				t.Errorf("%q, %d ops wait", got, l.Pending())
			}
		})
	}
}

// A suggestion that is taken back, brought again and taken back once more, in a
// paragraph that somebody else has broken unknown to its writer, takes no other letter
// with it, and what the other types there stays.
func TestMergeSuggestionTakenBackTwiceBesideABreak(t *testing.T) {
	r := newTwoReplicas(t, "one\n\n**x** gamma")
	r.hold = true
	run := func(e *Editor) Node { l := LeavesInOrder(e.Doc); return l[len(l)-1] }
	id := run(r.a).NodeID()
	r.a.SplitNode(Position{NodeID: id, Offset: 0})
	r.b.Suggesting = true
	r.b.InsertText(Position{NodeID: id, Offset: 1}, "B")
	r.b.Suggesting = false
	r.b.Undo()
	r.b.Redo()
	r.b.Undo()
	r.a.InsertText(Position{NodeID: run(r.a).NodeID(), Offset: 4}, "A")
	r.deliver()
	r.same("both", "one\n\n**x**\n\n gamAma")
}

// Who breaks an empty line while somebody else takes back the break that made it empty
// has cut nothing of the text below, and types on behind it.
func TestMergeCutBesideTextThatIsJoinedBack(t *testing.T) {
	r := newTwoReplicas(t, "one\n\nkilo")
	line := LeavesInOrder(r.a.Doc)[1].NodeID()
	r.a.SplitNode(Position{NodeID: line, Offset: 0})
	r.hold = true
	below := LeavesInOrder(r.a.Doc)[2].NodeID()
	r.a.JoinNodes(below)
	r.b.SplitNode(Position{NodeID: line, Offset: 0})
	r.b.InsertText(Position{NodeID: below, Offset: 4}, "B")
	r.deliver()
	if a, b := marked(r.a.Doc), marked(r.b.Doc); a != b || !strings.Contains(a, "kiloB") {
		t.Errorf("a has %q and b %q, want the letter behind the word", a, b)
	}
}

// Somebody quotes a list, or takes an item out of it, while somebody else joins the
// paragraph behind it to its last item: every item keeps its text, and undo takes back
// only what its author did.
func TestMergeListMovesWhileALineJoinsIt(t *testing.T) {
	const src = "- one\n- two\n\nthree"
	press := func(e *Editor, line string) {
		e.Selection = Range{Anchor: at(t, e, line, 0), Focus: at(t, e, line, 0)}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	}
	for _, c := range []struct {
		name string
		move func(e *Editor)
	}{
		{"quote", func(e *Editor) {
			e.Selection = Range{Anchor: at(t, e, "two", 0), Focus: at(t, e, "two", 0)}
			e.ToggleBlockquote()
		}},
		{"outdent the first", func(e *Editor) { press(e, "one") }},
		{"outdent the second", func(e *Editor) { press(e, "two") }},
	} {
		// The clock of the second is as much ahead: its ops come between or
		// behind those of the first.
		for i := range 2 * 6 {
			first, ahead := []string{"a", "b"}[i%2], uint64(i/2)
			t.Run(fmt.Sprintf("%s, %d ahead, undone by %s first", c.name, ahead, first), func(t *testing.T) {
				r := newTwoReplicas(t, src)
				r.hold = true
				now := atomic.AddUint64(&lamportCounter, 10)
				c.move(r.a)
				atomic.StoreUint64(&lamportCounter, now+ahead)
				press(r.b, "three")
				atomic.StoreUint64(&lamportCounter, now+100) // each has heard of the other
				r.deliver()
				whole := func(what string) {
					t.Helper()
					a, b := marked(r.a.Doc), marked(r.b.Doc)
					if a != b {
						t.Fatalf("%s: a has %q and b %q", what, a, b)
					}
					for _, word := range []string{"one", "two", "three"} {
						if strings.Count(a, word) != 1 {
							t.Fatalf("%s: %q is there %d times in %q", what, word, strings.Count(a, word), a)
						}
					}
				}
				whole("both")
				undo := []*Editor{r.a, r.b}
				if first == "b" {
					slices.Reverse(undo)
				}
				for i, e := range undo {
					e.Undo()
					whole(fmt.Sprint("undo ", i+1))
				}
				if got := r.a.Source(); got != src {
					t.Errorf("both undone: %q, want %q", got, src)
				}
			})
		}
	}
}
