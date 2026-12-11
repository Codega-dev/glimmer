package editors

import (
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

func TestMerge_TombCarriesStamp(t *testing.T) { // Captured tombstones carry the removing op's (hlc, author): the data
	// the retention policy (epoch compaction) reasons over.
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

func TestMerge_EpochRefusal(t *testing.T) {
	// Receive and Converge drop foreign-epoch ops: their coordinates
	// belong to a compacted past and must neither apply nor buffer.
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	foreign := &OpInsertText{NodeID: leaf, Offset: 0, Text: "X", AuthorID: "uB", Stamp: 5}
	foreign.SetEpoch(3)
	logA.Receive(foreign)
	if got := (MarkdownFlavor{}).Serialize(docA); got != "hello" {
		t.Fatalf("foreign-epoch op applied: %q", got)
	}
	if logA.Pending() != 0 {
		t.Fatalf("foreign-epoch op buffered: pending=%d", logA.Pending())
	}
	if len(logA.History()) != 0 {
		t.Fatalf("foreign-epoch op recorded: history=%d", len(logA.History()))
	}
	// Converge drops them too (neither applied nor leftover).
	docC := MarkdownFlavor{}.Parse("hello")
	logC := NewMergeOpLog(docC)
	if left := logC.Converge([]Op{foreign}); len(left) != 0 {
		t.Fatalf("Converge kept foreign-epoch op: %d leftovers", len(left))
	}
	if got := (MarkdownFlavor{}).Serialize(docC); got != "hello" {
		t.Fatalf("Converge applied foreign-epoch op: %q", got)
	}
}

func TestMerge_BeginNewEpoch(t *testing.T) {
	// A save bumps the epoch and clears the causality domain: history,
	// tombs, remap tables, and pending all reset; new local ops stamp
	// the new epoch; old-epoch ops refuse.
	docA, _, logA, _ := mergePair("hello")
	leaf := mergeLeafID(docA)
	if err := logA.Apply(&OpInsertText{NodeID: leaf, Offset: 5, Text: "!", AuthorID: "uA", Stamp: 10}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	rm := &OpRemoveNode{NodeID: "ghost", AuthorID: "uA", Stamp: 11}
	logA.Receive(rm) // pending: unknown ID buffers
	if logA.Pending() != 1 {
		t.Fatalf("pending = %d, want 1", logA.Pending())
	}
	ep := logA.BeginNewEpoch()
	if ep != 1 {
		t.Fatalf("epoch = %d, want 1", ep)
	}
	if len(logA.History()) != 0 || len(logA.Tombstones()) != 0 || logA.Pending() != 0 {
		t.Fatalf("epoch state not cleared: history=%d tombs=%d pending=%d",
			len(logA.History()), len(logA.Tombstones()), logA.Pending())
	}
	// New local op stamps the new epoch.
	ins := &OpInsertText{NodeID: leaf, Offset: 0, Text: "?", AuthorID: "uA", Stamp: 12}
	if err := logA.Apply(ins); err != nil {
		t.Fatalf("post-epoch insert: %v", err)
	}
	if ins.Epoch() != 1 {
		t.Fatalf("op epoch = %d, want 1", ins.Epoch())
	}
	// Old-epoch op refuses against the new epoch.
	stale := &OpInsertText{NodeID: leaf, Offset: 0, Text: "X", AuthorID: "uB", Stamp: 13}
	stale.SetEpoch(0)
	logA.Receive(stale)
	if got := (MarkdownFlavor{}).Serialize(docA); got != "?hello!" {
		t.Fatalf("stale op applied after epoch bump: %q", got)
	}
}

func TestMerge_AdoptEpoch(t *testing.T) {
	// Adopting a peer's newer epoch clears state like a local bump;
	// stale and current epochs are no-ops (duplicate announcements
	// converge silently).
	_, _, logA, _ := mergePair("hello")
	if logA.AdoptEpoch(0) {
		t.Fatalf("adopted current epoch")
	}
	if !logA.AdoptEpoch(4) {
		t.Fatalf("did not adopt newer epoch")
	}
	if logA.Epoch() != 4 {
		t.Fatalf("epoch = %d, want 4", logA.Epoch())
	}
	if logA.AdoptEpoch(2) {
		t.Fatalf("adopted stale epoch")
	}
	if logA.Epoch() != 4 {
		t.Fatalf("epoch moved on stale adopt: %d", logA.Epoch())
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
