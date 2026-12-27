package editors

import (
	"testing"
)

// metaPeer is one replica editing a shared front-matter document through a
// MergeOpLog, recording what it broadcasts as codec bytes.
type metaPeer struct {
	ed   *Editor
	log  *MergeOpLog
	sent [][]byte
}

func newMetaPeer(t *testing.T, name string, doc Node) *metaPeer {
	t.Helper()
	p := &metaPeer{ed: NewEditor(name, fmFlavor())}
	p.ed.Doc = doc
	p.ed.Author = name
	p.log = NewMergeOpLog(doc)
	p.ed.OpLog = p.log
	p.log.OnRemote(func(op Op) {
		data, err := MarshalOp(op)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		p.sent = append(p.sent, data)
	})
	return p
}

func decodeAll(t *testing.T, raws [][]byte) []Op {
	t.Helper()
	var ops []Op
	for _, b := range raws {
		op, err := UnmarshalOp(b, fmFlavor(), nil)
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		ops = append(ops, op)
	}
	return ops
}

func (p *metaPeer) receive(t *testing.T, raws [][]byte) {
	t.Helper()
	for _, op := range decodeAll(t, raws) {
		p.log.Receive(op)
	}
}

// exchange cross-delivers what a and b sent, then checks they agree and
// nothing is stuck. It returns the converged source.
func exchange(t *testing.T, a, b *metaPeer) string {
	t.Helper()
	sa, sb := a.sent, b.sent
	a.receive(t, sb)
	b.receive(t, sa)
	if a.log.Pending() != 0 || b.log.Pending() != 0 {
		t.Fatalf("pending ops: %d, %d", a.log.Pending(), b.log.Pending())
	}
	if a.ed.Source() != b.ed.Source() {
		t.Fatalf("diverged\n  A: %q\n  B: %q", a.ed.Source(), b.ed.Source())
	}
	return a.ed.Source()
}

// convergeAll replays the combined op set on fresh replicas in two arrival
// orders and requires one result.
func convergeAll(t *testing.T, base Node, sets ...[][]byte) string {
	t.Helper()
	var all [][]byte
	for _, s := range sets {
		all = append(all, s...)
	}
	var want string
	for k := 0; k < 4; k++ {
		ops := permuteOps(decodeAll(t, all), uint64(k+1))
		log := NewMergeOpLog(base.Clone())
		if left := log.Converge(ops); len(left) != 0 {
			t.Fatalf("leftovers: %d", len(left))
		}
		got := fmFlavor().Serialize(log.doc)
		if k == 0 {
			want = got
		} else if got != want {
			t.Fatalf("permutation %d diverged:\n  want %q\n  got  %q", k, want, got)
		}
	}
	return want
}

const mergeMetaSrc = "---\ntitle: Base\nweight: 1\n---\n\nHello"

func TestMergeMeta_DifferentKeysBothKept(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.SetMetaValue("title", metaStr("From A"))
	b.ed.SetMetaValue("weight", MetaValue{Kind: MetaNumber, Num: 7})
	got := exchange(t, a, b)
	want := "---\ntitle: \"From A\"\nweight: 7\n---\n\nHello"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if c := convergeAll(t, base, a.sent, b.sent); c != want {
		t.Fatalf("Converge got %q want %q", c, want)
	}
}

func TestMergeMeta_SameKeyHigherStampWinsBothOrders(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.SetMetaValue("title", metaStr("From A")) // minted first: lower stamp
	b.ed.SetMetaValue("title", metaStr("From B"))
	want := "---\ntitle: \"From B\"\nweight: 1\n---\n\nHello"
	if got := exchange(t, a, b); got != want {
		t.Fatalf("Receive got %q want %q", got, want)
	}
	if c := convergeAll(t, base, a.sent, b.sent); c != want {
		t.Fatalf("Converge got %q want %q", c, want)
	}

	// The same pair with the stamps swapped: the other peer wins.
	a = newMetaPeer(t, "a", base.Clone())
	b = newMetaPeer(t, "b", base.Clone())
	b.ed.SetMetaValue("title", metaStr("From B"))
	a.ed.SetMetaValue("title", metaStr("From A"))
	want = "---\ntitle: \"From A\"\nweight: 1\n---\n\nHello"
	if got := exchange(t, a, b); got != want {
		t.Fatalf("Receive got %q want %q", got, want)
	}
}

func TestMergeMeta_RemoveVersusSetSameKey(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.RemoveMetaKey("weight")
	b.ed.SetMetaValue("weight", MetaValue{Kind: MetaNumber, Num: 5})
	want := "---\ntitle: Base\nweight: 5\n---\n\nHello"
	if got := exchange(t, a, b); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestMergeMeta_BlockVersusKey(t *testing.T) {
	for _, blockFirst := range []bool{true, false} {
		base := fmFlavor().Parse(mergeMetaSrc)
		a := newMetaPeer(t, "a", base.Clone())
		b := newMetaPeer(t, "b", base.Clone())
		mintBlock := func() { a.ed.SetMetaText("title: Whole\nnew: 1\n") }
		mintKey := func() { b.ed.SetMetaValue("weight", MetaValue{Kind: MetaNumber, Num: 9}) }
		var want string
		if blockFirst {
			// Key op outranks the block: the block lands, then the key.
			mintBlock()
			mintKey()
			want = "---\ntitle: Whole\nnew: 1\nweight: 9\n---\n\nHello"
		} else {
			// Block outranks the key: the key edit is overwritten.
			mintKey()
			mintBlock()
			want = "---\ntitle: Whole\nnew: 1\n---\n\nHello"
		}
		if got := exchange(t, a, b); got != want {
			t.Fatalf("blockFirst=%v Receive got %q want %q", blockFirst, got, want)
		}
		if c := convergeAll(t, base, a.sent, b.sent); c != want {
			t.Fatalf("blockFirst=%v Converge got %q want %q", blockFirst, c, want)
		}
	}
}

func TestMergeMeta_TwoBlocksHigherWins(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.SetMetaText("x: 1\n")
	b.ed.RemoveMeta()
	if got := exchange(t, a, b); got != "Hello" {
		t.Fatalf("got %q", got)
	}
}

func TestMergeMeta_NewKeysFromBothConvergeInTotalOrder(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.SetMetaValue("alpha", metaStr("1"))
	b.ed.SetMetaValue("beta", metaStr("2"))
	// Keys added concurrently land in stamp order on every replica, whichever
	// arrives first, so the bytes are identical.
	want := "---\ntitle: Base\nweight: 1\nalpha: \"1\"\nbeta: \"2\"\n---\n\nHello"
	if got := exchange(t, a, b); got != want {
		t.Fatalf("Receive got %q want %q", got, want)
	}
	if c := convergeAll(t, base, a.sent, b.sent); c != want {
		t.Fatalf("Converge got %q want %q", c, want)
	}

	// Mint order swapped: beta is now the lower stamp and goes first.
	a = newMetaPeer(t, "a", base.Clone())
	b = newMetaPeer(t, "b", base.Clone())
	b.ed.SetMetaValue("beta", metaStr("2"))
	a.ed.SetMetaValue("alpha", metaStr("1"))
	want = "---\ntitle: Base\nweight: 1\nbeta: \"2\"\nalpha: \"1\"\n---\n\nHello"
	if got := exchange(t, a, b); got != want {
		t.Fatalf("swapped Receive got %q want %q", got, want)
	}

	// Three authors, delivered in different orders to two observers.
	a = newMetaPeer(t, "a", base.Clone())
	b = newMetaPeer(t, "b", base.Clone())
	c := newMetaPeer(t, "c", base.Clone())
	a.ed.SetMetaValue("k1", metaStr("1"))
	b.ed.SetMetaValue("k2", metaStr("2"))
	c.ed.SetMetaValue("k3", metaStr("3"))
	x := newMetaPeer(t, "x", base.Clone())
	y := newMetaPeer(t, "y", base.Clone())
	x.receive(t, c.sent)
	x.receive(t, a.sent)
	x.receive(t, b.sent)
	y.receive(t, b.sent)
	y.receive(t, c.sent)
	y.receive(t, a.sent)
	if x.ed.Source() != y.ed.Source() {
		t.Fatalf("observers diverged\n  x: %q\n  y: %q", x.ed.Source(), y.ed.Source())
	}
	if want := convergeAll(t, base, a.sent, b.sent, c.sent); x.ed.Source() != want {
		t.Fatalf("Receive %q != Converge %q", x.ed.Source(), want)
	}
}

func TestMergeMeta_UndoReachesPeers(t *testing.T) {
	base := fmFlavor().Parse(mergeMetaSrc)
	a := newMetaPeer(t, "a", base.Clone())
	b := newMetaPeer(t, "b", base.Clone())
	a.ed.SetMetaValue("title", metaStr("Temp"))
	a.ed.Undo()
	b.receive(t, a.sent)
	if a.ed.Source() != mergeMetaSrc || b.ed.Source() != mergeMetaSrc {
		t.Fatalf("undo not replicated: %q / %q", a.ed.Source(), b.ed.Source())
	}
}

func TestMergeMeta_EpochAndRetire(t *testing.T) {
	// The root is never retired, so a meta op is never absorbed by a tombstone.
	doc := fmFlavor().Parse(mergeMetaSrc)
	log := NewMergeOpLog(doc)
	log.Receive(&OpRemoveNode{NodeID: doc.NodeID(), AuthorID: "a", Stamp: 1})
	log.Receive(&OpSetMeta{NodeID: doc.NodeID(), Key: "k", Raw: "k: 1\n", Index: -1, AuthorID: "a", Stamp: 2})
	if m := MetaOf(doc); m.find("k") < 0 {
		t.Fatal("a meta op must not read as absorbed")
	}
}
