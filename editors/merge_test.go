package editors

import (
	"slices"
	"strings"
	"testing"
)

// mergePair opens one snapshot on two merge logs with stable shared IDs.
func mergePair(src string) (docA, docB Node, logA, logB *MergeOpLog) {
	docA = MarkdownFlavor{}.Parse(src)
	docB = docA.Clone()
	logA = NewMergeOpLog(docA)
	logB = NewMergeOpLog(docB)
	return docA, docB, logA, logB
}

func mergeLeafID(doc Node) string { return LeavesInOrder(doc)[0].NodeID() }

func TestMerge_BroadcastConverges(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("hello world")
	logA := NewMergeOpLog(doc)
	docB := doc.Clone()
	logB := NewMergeOpLog(docB)
	var forwarded []Op
	logA.OnRemote(func(op Op) { forwarded = append(forwarded, op) })
	ed := NewEditor("m", MarkdownFlavor{})
	ed.Doc = doc
	ed.OpLog = logA
	leaf := LeavesInOrder(ed.Doc)[0]
	ed.InsertText(Position{NodeID: leaf.NodeID(), Offset: 5}, "!")
	leaf = LeavesInOrder(ed.Doc)[0]
	ed.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "?")
	if len(forwarded) == 0 {
		t.Fatal("nothing broadcast")
	}
	for _, op := range forwarded {
		data, err := MarshalOp(op)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		back, err := UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		logB.Receive(back)
	}
	aSrc := ed.Source()
	bSrc := (MarkdownFlavor{}).Serialize(docB)
	if aSrc != bSrc {
		t.Errorf("diverged:\n  A: %q\n  B: %q", aSrc, bSrc)
	}
	if logB.Pending() != 0 {
		t.Errorf("pending: %d", logB.Pending())
	}
}

func TestMerge_ConcurrentInsertsOrder(t *testing.T) {
	// Same leaf, same offset, two authors: total order decides, both
	// replicas agree regardless of arrival order.
	docA, docB, logA, logB := mergePair("ab")
	leafA, leafB := mergeLeafID(docA), mergeLeafID(docB)
	opX := &OpInsertText{NodeID: leafA, Offset: 1, Text: "X", AuthorID: "uA", Stamp: 10}
	opY := &OpInsertText{NodeID: leafB, Offset: 1, Text: "Y", AuthorID: "uB", Stamp: 11}
	// A receives Y then X; B receives X then Y.
	logA.Receive(opY)
	logA.Receive(opX)
	logB.Receive(opX)
	logB.Receive(opY)
	sA := (MarkdownFlavor{}).Serialize(docA)
	sB := (MarkdownFlavor{}).Serialize(docB)
	if sA != sB {
		t.Errorf("diverged:\n  A: %q\n  B: %q", sA, sB)
	}
	if sA != "aXYb" {
		t.Errorf("order wrong: %q, want aXYb (lower stamp first)", sA)
	}
}

func TestMerge_DeleteWinsOverConcurrentInsert(t *testing.T) {
	// Delete [1,3) vs concurrent insert at 2: the insert is inside the
	// span, so the delete absorbs it on every replica.
	docA, docB, logA, logB := mergePair("abcdef")
	leafA, leafB := mergeLeafID(docA), mergeLeafID(docB)
	del := &OpDeleteRange{
		Range:    Range{Anchor: Position{NodeID: leafA, Offset: 1}, Focus: Position{NodeID: leafA, Offset: 3}},
		AuthorID: "uA", Stamp: 10,
	}
	ins := &OpInsertText{NodeID: leafB, Offset: 2, Text: "X", AuthorID: "uB", Stamp: 11}
	logA.Receive(del)
	logA.Receive(ins)
	logB.Receive(ins)
	logB.Receive(del)
	sA := (MarkdownFlavor{}).Serialize(docA)
	sB := (MarkdownFlavor{}).Serialize(docB)
	if sA != sB {
		t.Errorf("diverged:\n  A: %q\n  B: %q", sA, sB)
	}
	if sA != "adef" {
		t.Errorf("delete did not win: %q", sA)
	}
}

func TestMerge_TombstoneAbsorbs(t *testing.T) {
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	blk := BlockOf(docA, leaf).NodeID()
	if err := logA.Apply(&OpRemoveNode{NodeID: blk, AuthorID: "uA", Stamp: 10}); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if len(logA.Tombstones()) == 0 {
		t.Fatal("no tombstones recorded")
	}
	// A late insert into the removed block absorbs instead of erroring.
	late := &OpInsertText{NodeID: leaf, Offset: 0, Text: "?", AuthorID: "uB", Stamp: 11}
	if err := logA.Apply(late); err != nil {
		t.Fatalf("absorb should not error: %v", err)
	}
	if got := (MarkdownFlavor{}).Serialize(docA); got != "" {
		t.Errorf("absorbed op leaked: %q", got)
	}
}

func TestMerge_SplitRemapForwards(t *testing.T) {
	docA, _, logA, _ := mergePair("hello world")
	// "hello world" parses to ["hello"][" world"]: split the first leaf.
	var first string
	for _, l := range LeavesInOrder(docA) {
		if l.Text() == "hello" {
			first = l.NodeID()
		}
	}
	if first == "" {
		t.Fatal("setup leaf missing")
	}
	if err := logA.Apply(&OpSplitNode{
		LeafID: first, Offset: 3, NewBlockID: "nb1", NewLeafID: "nl1",
		AuthorID: "uA", Stamp: 10,
	}); err != nil {
		t.Fatalf("split: %v", err)
	}
	// Late ops to the retired leaf arrive as REMOTE ops (local ops always
	// carry live coordinates): offset 4 sits past the split at 3 and
	// forwards right, landing at 1 in "lo".
	late := &OpInsertText{NodeID: first, Offset: 4, Text: "!", AuthorID: "uB", Stamp: 11}
	logA.Receive(late)
	if got := (MarkdownFlavor{}).Serialize(docA); !containsStr(got, "l!o") {
		t.Errorf("remap landed wrong: %q", got)
	}
	// Left of the split stays left.
	late2 := &OpInsertText{NodeID: first, Offset: 1, Text: "?", AuthorID: "uB", Stamp: 12}
	logA.Receive(late2)
	if got := (MarkdownFlavor{}).Serialize(docA); !containsStr(got, "h?el") {
		t.Errorf("left side wrong: %q", got)
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestMerge_UnknownIDsBuffer(t *testing.T) {
	_, _, logA, _ := mergePair("hi")
	op := &OpInsertText{NodeID: "ghost", Offset: 0, Text: "?", AuthorID: "uB", Stamp: 5}
	logA.Receive(op)
	if logA.Pending() != 1 {
		t.Fatalf("pending = %d, want 1", logA.Pending())
	}
}

func TestMerge_CausalOpsSkipTransform(t *testing.T) {
	// An op whose vector covers history applies at authored coordinates:
	// the sender saw the prior insert, so no shift.
	docA, _, logA, _ := mergePair("hello brave new world")
	leaf := mergeLeafID(docA)
	if err := logA.Apply(&OpInsertText{NodeID: leaf, Offset: 0, Text: "00", AuthorID: "uA", Stamp: 10}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	del := &OpDeleteRange{
		Range:    Range{Anchor: Position{NodeID: leaf, Offset: 0}, Focus: Position{NodeID: leaf, Offset: 2}},
		AuthorID: "uA", Stamp: 11,
	}
	del.SetBase(map[string]uint64{"uA": 10})
	logA.Receive(del)
	if got := (MarkdownFlavor{}).Serialize(docA); got != "hello brave new world" {
		t.Errorf("causal delete shifted wrongly: %q", got)
	}
}

func TestMerge_CollapsedReplaceIsInsert(t *testing.T) {
	// A collapsed ReplaceRange carries a pure insert: transform must route
	// it through the insert path, not collapse it as an empty delete
	// (which silently drops the text and strands later ops).
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	ins := &OpReplaceRange{
		Range:    Range{Anchor: Position{NodeID: leaf, Offset: 0}, Focus: Position{NodeID: leaf, Offset: 0}},
		NewText:  "0",
		AuthorID: "uA", Stamp: 10,
	}
	logA.Receive(ins)
	if got := (MarkdownFlavor{}).Serialize(docA); got != "0hello" {
		t.Fatalf("collapsed replace lost the insert: %q", got)
	}
}

func TestMerge_CollapsedReplaceConverges(t *testing.T) {
	// Fuzz-found shape: an insert via collapsed replace followed by a
	// delete over it must converge on every permutation with no leftovers.
	opBytes, base := runMergeScript("0 r 0 0 0 0\n0 d 0 1 0 0")
	if len(opBytes) != 2 {
		t.Fatalf("script minted %d ops, want 2", len(opBytes))
	}
	var want string
	for k := 0; k < 4; k++ {
		var ops []Op
		for _, b := range opBytes {
			op, err := UnmarshalOp(b, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
			if err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			ops = append(ops, op)
		}
		log := NewMergeOpLog(base.Clone())
		if left := log.Converge(permuteOps(ops, uint64(k+1))); len(left) != 0 {
			t.Fatalf("seed %d: %d leftovers", k, len(left))
		}
		got := MarkdownFlavor{}.Serialize(log.doc)
		if k == 0 {
			want = got
			continue
		}
		if got != want {
			t.Fatalf("seed %d diverged: %q vs %q", k, got, want)
		}
	}
}

func TestMerge_ConcurrentInsertVsReplace(t *testing.T) {
	// A concurrent insert at a replace's span start orders by total order:
	// the earlier op's text comes first, on every arrival order.
	replace := func() *OpReplaceRange {
		// Leaf resolved per-doc below; placeholder replaced by caller.
		return &OpReplaceRange{NewText: "AB", AuthorID: "uB", Stamp: 5}
	}
	insert := func(leaf string) *OpInsertText {
		return &OpInsertText{NodeID: leaf, Offset: 0, Text: "?", AuthorID: "uC", Stamp: 6}
	}
	for _, first := range []string{"replace", "insert"} {
		docA, _, logA, _ := mergePair("hello")
		leaf := mergeLeafID(docA)
		r := replace()
		r.Range = Range{Anchor: Position{NodeID: leaf, Offset: 0}, Focus: Position{NodeID: leaf, Offset: 0}}
		i := insert(leaf)
		if first == "replace" {
			logA.Receive(r)
			logA.Receive(i)
		} else {
			logA.Receive(i)
			logA.Receive(r)
		}
		if got := (MarkdownFlavor{}).Serialize(docA); got != "AB?hello" {
			t.Errorf("%s first: got %q, want %q", first, got, "AB?hello")
		}
	}
}

func TestMerge_TombCarriesStamp(t *testing.T) { // Captured tombstones carry the removing op's (hlc, author).
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	logA.Receive(&OpRemoveNode{NodeID: leaf, AuthorID: "uB", Stamp: 7})
	stamps := logA.tombStamps()
	tb, ok := stamps[leaf]
	if !ok {
		t.Fatalf("no tomb for removed leaf %q", leaf)
	}
	if tb.hlc != 7 || tb.author != "uB" {
		t.Errorf("tomb stamp = (%d, %q), want (7, %q)", tb.hlc, tb.author, "uB")
	}
	if !logA.Tombstones()[leaf] {
		t.Errorf("Tombstones() dropped stamped tomb for %q", leaf)
	}
}

// Node ids mean something in one document only, so an op for another is not folded.
// It is kept a while: the editor may be about to take that document over.
func TestMerge_OpForAnotherDocument(t *testing.T) {
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	foreign := &OpInsertText{NodeID: leaf, Offset: 0, Text: "X", AuthorID: "uB", Stamp: 5}
	foreign.SetOrigin(logA.Origin() + 1)
	logA.Receive(foreign)
	if left := logA.Converge([]Op{foreign}); len(left) != 0 {
		t.Fatalf("Converge says that %d wait", len(left))
	}
	if got := (MarkdownFlavor{}).Serialize(docA); got != "hello" || logA.Pending() != 0 || len(logA.History()) != 0 {
		t.Fatalf("the op was folded: %q, pending %d, history %d", got, logA.Pending(), len(logA.History()))
	}
}

// People who open the same text have the same origin without asking, and typing does
// not change it.
func TestMerge_Origin(t *testing.T) {
	docA, _, logA, logB := mergePair("hello")
	was := logA.Origin()
	if err := logA.Apply(&OpInsertText{NodeID: mergeLeafID(docA), Text: "X", AuthorID: "uA"}); err != nil {
		t.Fatal(err)
	}
	if other := NewMergeOpLog(MarkdownFlavor{}.Parse("hallo")); logA.Origin() != was || logB.Origin() != was || other.Origin() == was {
		t.Errorf("origins: %x before, %x after, %x at the peer, %x of another text", was, logA.Origin(), logB.Origin(), other.Origin())
	}
}

// A save counts, and nothing else: what is on its way, and what waits, still fits.
func TestMerge_SaveKeepsTheLog(t *testing.T) {
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	if err := logA.Apply(&OpInsertText{NodeID: leaf, Offset: 5, Text: "!", AuthorID: "uA", Stamp: 10}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	logA.Receive(&OpRemoveNode{NodeID: "ghost", AuthorID: "uA", Stamp: 11}) // waits
	if ep := logA.BeginNewEpoch(); ep != 1 || logA.Epoch() != 1 {
		t.Fatalf("epoch = %d, want 1", ep)
	}
	if len(logA.History()) != 1 || logA.Pending() != 1 {
		t.Fatalf("after a save: history %d, pending %d", len(logA.History()), logA.Pending())
	}
	// Written before its sender heard of the save.
	logA.Receive(&OpInsertText{NodeID: leaf, Offset: 0, Text: "?", AuthorID: "uB", Stamp: 9})
	if got := (MarkdownFlavor{}).Serialize(docA); got != "?hello!" {
		t.Fatalf("got %q", got)
	}
}

func TestMerge_AdoptEpoch(t *testing.T) {
	_, _, logA, _ := mergePair("hello")
	for _, c := range []struct {
		to    uint64
		news  bool
		after uint64
	}{{0, false, 0}, {4, true, 4}, {4, false, 4}, {2, false, 4}} {
		if news := logA.AdoptEpoch(c.to); news != c.news || logA.Epoch() != c.after {
			t.Errorf("AdoptEpoch(%d) = %t, epoch %d; want %t, %d", c.to, news, logA.Epoch(), c.news, c.after)
		}
	}
}

// An op whose sender had seen one that is not here waits for it, so a version vector
// says all that a log has, and Missing answers it.
func TestMerge_GapsWait(t *testing.T) {
	docA, docB, logA, logB := mergePair("hello")
	leaf := mergeLeafID(docA)
	var sent []Op
	logA.OnRemote(func(op Op) { sent = append(sent, op) })
	for _, w := range []string{"a", "b", "c"} {
		if err := logA.Apply(&OpInsertText{NodeID: leaf, Text: w, AuthorID: "uA"}); err != nil {
			t.Fatal(err)
		}
	}
	logB.Receive(cloneOp(sent[0]))
	logB.Receive(cloneOp(sent[2]))
	if got := (MarkdownFlavor{}).Serialize(docB); got != "ahello" || logB.Pending() != 1 || logB.Covers(logA.VersionVector()) {
		t.Fatalf("with a gap: %q, pending %d, covers %t", got, logB.Pending(), logB.Covers(logA.VersionVector()))
	}
	missing := logA.Missing(logB.VersionVector())
	if len(missing) != 2 {
		t.Fatalf("%d ops are missing, want 2", len(missing))
	}
	for i, op := range missing {
		missing[i] = cloneOp(op)
	}
	logB.Converge(missing)
	if got := (MarkdownFlavor{}).Serialize(docB); got != "cbahello" || logB.Pending() != 0 || !logB.Covers(logA.VersionVector()) {
		t.Fatalf("the gap filled: %q, pending %d", got, logB.Pending())
	}
}

func TestMerge_RemoteDrainAppliesOnUpdate(t *testing.T) {
	// Transport goroutines never touch the doc: they PostRemote work and
	// Update runs it on the UI thread, refreshing once (dirty + changed
	// publishers fire like a local mutation).
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	leaf := LeavesInOrder(e.Doc)[0].NodeID()
	log := NewMergeOpLog(e.Doc)
	e.OpLog = log
	var changed []string
	e.SubscribeChanged(func(src string) { changed = append(changed, src) })
	e.PostRemote(nil) // dropped, must not refresh
	done := make(chan struct{})
	go func() {
		defer close(done)
		op := &OpInsertText{NodeID: leaf, Offset: 5, Text: "!", AuthorID: "uB", Stamp: 50}
		e.PostRemote(func() { log.Receive(op) })
	}()
	<-done
	e.Update()
	if got := (MarkdownFlavor{}).Serialize(e.Doc); got != "hello!" {
		t.Fatalf("remote op not applied on Update: %q", got)
	}
	if !e.IsDirty() {
		t.Fatalf("remote op did not dirty the editor")
	}
	if len(changed) != 1 || changed[0] != "hello!" {
		t.Fatalf("changed published %d times: %q", len(changed), changed)
	}
}

// foldAll has two logs over src take ops, one of them in order and the other the last
// first, and returns what both have then.
func foldAll(t *testing.T, src string, ops func(leaf string) []Op) string {
	t.Helper()
	docA, docB, logA, logB := mergePair(src)
	list := ops(mergeLeafID(docA))
	for _, op := range list {
		logA.Receive(op)
	}
	for _, op := range slices.Backward(list) {
		logB.Receive(op)
	}
	a, b := (MarkdownFlavor{}).Serialize(docA), (MarkdownFlavor{}).Serialize(docB)
	if a != b {
		t.Fatalf("diverged: %q and %q", a, b)
	}
	return a
}

// Bold, undone, done again and undone again, of a run that somebody else has made bold
// too and types in: it stays a run of its own for them, and nothing typed there is lost.
func TestMerge_TypingInARunMarkedAndUnmarked(t *testing.T) {
	saw := func(b, a uint64) map[string]uint64 { return map[string]uint64{"b": b, "a": a} }
	got := foldAll(t, "one", func(leaf string) []Op {
		bold := func(v any, at uint64) Op {
			return &OpSetAttr{NodeID: leaf, Key: "bold", Value: v, AuthorID: "b", Stamp: at, BaseVec: saw(at-1, 0)}
		}
		cut := func(at uint64) Op {
			return &OpSplitRun{LeafID: leaf, Offset: 1, NewLeafID: "tail", AuthorID: "b", Stamp: at, BaseVec: saw(at-1, 0)}
		}
		join := func(at uint64) Op {
			return &OpJoinRuns{LeftID: leaf, RightID: "tail", AuthorID: "b", Stamp: at, BaseVec: saw(at-1, 0)}
		}
		return []Op{
			cut(1), bold(true, 2),
			&OpSetAttr{NodeID: leaf, Key: "bold", Value: true, AuthorID: "a", Stamp: 2},
			bold(nil, 3), join(4), cut(5), bold(true, 6), bold(nil, 7), join(8),
			&OpInsertText{NodeID: "tail", Offset: 1, Text: "X", AuthorID: "a", Stamp: 9, BaseVec: saw(2, 2)},
		}
	})
	if got = strings.ReplaceAll(got, "*", ""); got != "onXe" {
		t.Fatalf("%q, want onXe", got)
	}
}

// Somebody removes a paragraph while somebody else joins the next one to it: that one
// was not meant.
func TestMerge_RemoveSparesWhatOthersJoinedToIt(t *testing.T) {
	for _, first := range []uint64{1, 9} { // before the join, and after it
		got := foldAll(t, "one\n\ntwo\n\nthree *four*", func(string) []Op {
			ids := (MarkdownFlavor{}).Parse("one\n\ntwo\n\nthree *four*").Children()
			two, three := ids[1].NodeID(), ids[2].NodeID()
			return []Op{
				&OpRemoveNode{NodeID: two, AuthorID: "a", Stamp: first},
				&OpJoinNodes{LeftBlockID: two, RightBlockID: three, AuthorID: "b", Stamp: 5},
			}
		})
		if want := "one\n\nthree *four*"; got != want {
			t.Errorf("removed at %d: %q, want %q", first, got, want)
		}
	}
}

// Two breaks at one place put an empty paragraph between. Taking that out leaves what is
// behind it alone, also when the run the breaks were made in has been joined to the one
// before it by somebody else.
func TestMerge_EmptyParagraphBetweenTwoBreaks(t *testing.T) {
	got := foldAll(t, "xab **c**", func(leaf string) []Op {
		saw := func(b uint64) map[string]uint64 { return map[string]uint64{"a": 1, "b": b} }
		return []Op{
			&OpSplitRun{LeafID: leaf, Offset: 1, NewLeafID: "ab", AuthorID: "a", Stamp: 1},
			&OpJoinRuns{LeftID: leaf, RightID: "ab", AuthorID: "a", Stamp: 2, BaseVec: map[string]uint64{"a": 1}},
			&OpSplitNode{LeafID: "ab", Offset: 0, NewBlockID: "last", NewLeafID: "lastrun", AuthorID: "b", Stamp: 5, BaseVec: saw(0)},
			&OpSplitNode{LeafID: "ab", Offset: 0, NewBlockID: "empty", NewLeafID: "emptyrun", AuthorID: "b", Stamp: 6, BaseVec: saw(5)},
			&OpRemoveNode{NodeID: "empty", AuthorID: "c", Stamp: 9, BaseVec: map[string]uint64{"a": 2, "b": 6}},
		}
	})
	if want := "x\n\nab **c**"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}
