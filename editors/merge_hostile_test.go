package editors

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

const hostileSource = "one two\n\n- item\n- item two\n\n> quote\n\nlast **bold** words\n\n| a | b |\n|---|---|\n| c | d |"

// overTheWire is op as a peer gets it, or nil when the codec refuses it.
func overTheWire(t *testing.T, op Op) Op {
	t.Helper()
	d, err := MarshalOp(op)
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnmarshalOp(d, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
	if err != nil {
		return nil
	}
	return got
}

// Each of these once took the app down: by a panic, or by a tree that contains
// itself, which no walk comes back from. They must change nothing, and what an honest
// peer writes afterwards must still arrive.
func TestMergeMalformedOps(t *testing.T) {
	base := MarkdownFlavor{}.Parse(hostileSource)
	doc, para, list, last := base.NodeID(), base.Children()[0], base.Children()[1], base.Children()[3]
	leaf, item := para.Children()[0].NodeID(), list.Children()[0]
	paragraph := func(id, run string) Node {
		p, r := NewParagraphNode(), NewTextRunNode("x")
		baseOf(p).id, baseOf(r).id = id, run
		p.AppendChild(r)
		return p
	}
	in := func(parent string, n Node) Op { return &OpInsertNode{ParentID: parent, Inserted: n} }
	holding := paragraph("n1", "n2")
	holding.SetChildren([]Node{list.Clone()})
	long := NewContainerNode(nil)
	for i, c := 0, Node(long); i < 3000; i++ {
		k := NewContainerNode(nil)
		c.AppendChild(k)
		c = k
	}
	for name, op := range map[string]Op{
		"insert the document in itself":        in(doc, base.Clone()),
		"insert a node with the document's id": in(doc, paragraph(doc, "n1")),
		"insert a list in its own item":        in(item.NodeID(), list.Clone()),
		"insert what holds the place":          in(item.NodeID(), holding),
		"insert one id twice":                  in(doc, paragraph("n1", "n1")),
		"insert a node without an id":          in(doc, paragraph("", "")),
		"insert a paragraph in text":           in(leaf, paragraph("n1", "n2")),
		"insert text in the document":          in(doc, paragraph("n1", "n2").Children()[0]),
		"insert an item in the document":       in(doc, item.Clone()),
		"insert nowhere":                       in("", paragraph("n1", "n2")),
		"insert too deep a tree":               in(doc, long),
		"split into one id":                    &OpSplitNode{LeafID: leaf, Offset: 2, NewBlockID: "n1", NewLeafID: "n1"},
		"split into no id":                     &OpSplitNode{LeafID: leaf, Offset: 2},
		"split into the document":              &OpSplitNode{LeafID: leaf, Offset: 2, NewBlockID: doc, NewLeafID: "n1"},
		"split a run into itself":              &OpSplitRun{LeafID: leaf, Offset: 2, NewLeafID: leaf},
		"split a run into no id":               &OpSplitRun{LeafID: leaf, Offset: 2},
		"join the document":                    &OpJoinNodes{LeftBlockID: para.NodeID(), RightBlockID: doc},
		"join to the document":                 &OpJoinNodes{LeftBlockID: doc, RightBlockID: para.NodeID()},
		"join to itself":                       &OpJoinNodes{LeftBlockID: para.NodeID(), RightBlockID: para.NodeID()},
		"join a list to its item":              &OpJoinNodes{LeftBlockID: item.Children()[0].NodeID(), RightBlockID: list.NodeID()},
		"join an item to its list":             &OpJoinNodes{LeftBlockID: list.NodeID(), RightBlockID: item.NodeID()},
		"join a run to itself":                 &OpJoinRuns{LeftID: leaf, RightID: leaf},
		"join a paragraph as a run":            &OpJoinRuns{LeftID: leaf, RightID: last.NodeID()},
		"remove the document":                  &OpRemoveNode{NodeID: doc},
		"remove nothing":                       &OpRemoveNode{},
		"write at the end of time":             &OpInsertText{NodeID: leaf, Text: "x", Stamp: ^uint64(0)},
		"write beyond what was seen":           &OpInsertText{NodeID: leaf, Text: "x", Stamp: 1 << 61},
	} {
		t.Run(name, func(t *testing.T) {
			switch o := op.(type) { // authors and stamps are the same in all
			case *OpInsertNode:
				o.AuthorID, o.Stamp = "h", 5
			case *OpInsertText:
				o.AuthorID = "h"
			case *OpSplitNode:
				o.AuthorID, o.Stamp = "h", 5
			case *OpSplitRun:
				o.AuthorID, o.Stamp = "h", 5
			case *OpJoinNodes:
				o.AuthorID, o.Stamp = "h", 5
			case *OpJoinRuns:
				o.AuthorID, o.Stamp = "h", 5
			case *OpRemoveNode:
				o.AuthorID, o.Stamp = "h", 5
			}
			live := base.Clone()
			l := NewMergeOpLog(live)
			if got := overTheWire(t, op); got != nil {
				l.Receive(got)
			}
			if got := coTree(live); got != coTree(base) {
				t.Errorf("the document is now\n  %s", got)
			}
			l.Receive(overTheWire(t, &OpInsertText{NodeID: leaf, Text: "after ", AuthorID: "b", Stamp: 6}))
			if got := (MarkdownFlavor{}).Serialize(live); !strings.HasPrefix(got, "after one two\n\n") {
				t.Errorf("an honest op after it made %q", got)
			}
		})
	}
}

// hostileOp makes up an op from ids that are in the document and ids that are not.
// Most have some sense, so they get past the first checks.
func hostileOp(rng *rand.Rand, base Node, ids []string, by string, at uint64) Op {
	id := func() string { return ids[rng.IntN(len(ids))] }
	off := func() int {
		if rng.IntN(4) == 0 {
			return []int{-1, -5, 1 << 40, 1 << 62, -(1 << 62)}[rng.IntN(5)]
		}
		return rng.IntN(9)
	}
	var node func(depth int) Node
	node = func(depth int) Node {
		n := FindNode(base, ids[rng.IntN(len(ids)-8)]).Clone() // the last 8 are not in base
		if rng.IntN(3) > 0 {
			walkNodes(n, func(x Node) bool {
				baseOf(x).id = fmt.Sprintf("m%d", rng.IntN(40))
				return true
			})
		}
		if rng.IntN(3) == 0 {
			baseOf(n).id = id()
		}
		if !n.IsLeaf() && depth < 3 && rng.IntN(3) == 0 {
			var kids []Node
			for range rng.IntN(3) {
				kids = append(kids, node(depth+1))
			}
			n.SetChildren(kids)
		}
		return n
	}
	var op Op
	switch rng.IntN(10) {
	case 0:
		op = &OpInsertText{NodeID: id(), Offset: off(), Text: "T", AuthorID: by, Stamp: at}
	case 1:
		a := id()
		b := a
		if rng.IntN(4) == 0 {
			b = id()
		}
		op = &OpDeleteRange{Range: Range{Position{a, off()}, Position{b, off()}}, AuthorID: by, Stamp: at}
	case 2:
		a := id()
		op = &OpReplaceRange{Range: Range{Position{a, off()}, Position{a, off()}}, NewText: "RR", AuthorID: by, Stamp: at}
	case 3:
		op = &OpSplitNode{LeafID: id(), Offset: off(), NewBlockID: id(), NewLeafID: id(), ContinueCheckbox: rng.IntN(2) == 0, NewEmbedID: id(), AuthorID: by, Stamp: at}
	case 4:
		op = &OpJoinNodes{LeftBlockID: id(), RightBlockID: id(), AuthorID: by, Stamp: at}
	case 5, 6:
		op = &OpInsertNode{ParentID: id(), Index: off(), Inserted: node(0), AuthorID: by, Stamp: at}
	case 7:
		op = &OpRemoveNode{NodeID: id(), AuthorID: by, Stamp: at}
	case 8:
		op = &OpSplitRun{LeafID: id(), Offset: off(), NewLeafID: id(), AuthorID: by, Stamp: at}
	case 9:
		if rng.IntN(2) == 0 {
			op = &OpJoinRuns{LeftID: id(), RightID: id(), AuthorID: by, Stamp: at}
		} else {
			op = &OpSetAttr{NodeID: id(), Key: "bold", Value: true, AuthorID: by, Stamp: at}
		}
	}
	seen := map[string]uint64{}
	switch rng.IntN(4) {
	case 0:
		return op // says nothing of what it has seen
	case 1:
		seen[by] = rng.Uint64N(at)
	default:
		for _, who := range []string{"a", "b", "c"} {
			if rng.IntN(2) == 0 {
				seen[who] = rng.Uint64N(at)
			}
		}
	}
	op.SetBase(seen)
	return op
}

// hostileSession gives one set of made-up ops, among those of an honest editor, to
// two logs in two orders. Neither may break or hang, the trees must be sound, and
// they must be the same.
func hostileSession(t *testing.T, seed uint64, count int) {
	rng := rand.New(rand.NewPCG(seed, 3))
	base := MarkdownFlavor{}.Parse(hostileSource)
	var ids []string
	walkNodes(base, func(n Node) bool { ids = append(ids, n.NodeID()); return true })
	ids = append(ids, "", "nobody", "m1", "m2", "m3", "m4", "m5", "m6")
	var wire [][]byte
	for i := range count {
		at := uint64(i*4 + rng.IntN(4) + 1)
		if rng.IntN(40) == 0 {
			at = ^uint64(0) - uint64(rng.IntN(3))
		}
		d, err := MarshalOp(hostileOp(rng, base, ids, string(rune('a'+rng.IntN(3))), at))
		if err != nil {
			t.Fatal(err)
		}
		wire = append(wire, d)
	}
	type result struct{ tree, err string }
	play := func(order []int, batch int) result {
		done := make(chan result, 1)
		go func() {
			var r result
			defer func() {
				if p := recover(); p != nil {
					r.err = fmt.Sprintf("panic: %.200v", p)
				}
				done <- r
			}()
			doc := base.Clone()
			l := NewMergeOpLog(doc)
			for part := range slices.Chunk(order, batch) {
				var ops []Op
				for _, i := range part {
					if op, err := UnmarshalOp(wire[i], MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory); err == nil {
						ops = append(ops, op)
					}
				}
				l.Converge(ops)
			}
			seen := map[string]bool{}
			walkNodes(doc, func(n Node) bool {
				if id := n.NodeID(); seen[id] || id == "" {
					r.err = fmt.Sprintf("node %q twice", id)
				}
				seen[n.NodeID()] = true
				for _, k := range n.Children() {
					if !fits(n, k) {
						r.err = fmt.Sprintf("a %s in a %s", k.Type(), n.Type())
					}
				}
				return r.err == ""
			})
			_ = MarkdownFlavor{}.Serialize(doc)
			r.tree = coTree(doc)
		}()
		select {
		case r := <-done:
			return r
		case <-time.After(20 * time.Second):
			return result{err: "hangs"}
		}
	}
	order := make([]int, len(wire))
	for i := range order {
		order[i] = i
	}
	a, b := play(order, 1), play(rng.Perm(len(wire)), 1+rng.IntN(5))
	if a.err != "" || b.err != "" || a.tree != b.tree {
		t.Fatalf("seed %d: %s%s\n  %s\n  %s\n%s", seed, a.err, b.err, a.tree, b.tree, slices.Collect(func(yield func(string) bool) {
			for _, d := range wire {
				if !yield(strings.ToValidUTF8(string(d), "?") + "\n") {
					return
				}
			}
		}))
	}
}

func TestMergeHostileSessions(t *testing.T) {
	for seed := range coSeeds(t) {
		hostileSession(t, seed, 40)
	}
}

func FuzzMergeHostile(f *testing.F) {
	for seed := range uint64(8) {
		f.Add(seed, uint8(30))
	}
	f.Fuzz(func(t *testing.T, seed uint64, count uint8) { hostileSession(t, seed, int(count)) })
}

// A panic in the fold costs the op it happened at, and nothing else: whatever the
// order the ops come in, the document is what it would be without that one.
func TestMergeContainsPanic(t *testing.T) {
	base := MarkdownFlavor{}.Parse("one two\n\nthree")
	leaf := base.Children()[0].Children()[0].NodeID()
	ops := func() []Op {
		return []Op{
			&OpInsertText{NodeID: leaf, Text: "a", AuthorID: "a", Stamp: 2},
			&brokenOp{OpInsertText{NodeID: leaf, Text: "never", AuthorID: "h", Stamp: 3}},
			&OpInsertText{NodeID: leaf, Text: "b", AuthorID: "b", Stamp: 4},
		}
	}
	for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}, {2, 0, 1}} {
		doc := base.Clone()
		l := NewMergeOpLog(doc)
		for _, i := range order {
			l.Receive(ops()[i])
		}
		if got := (MarkdownFlavor{}).Serialize(doc); got != "abone two\n\nthree" || l.refused == 0 {
			t.Errorf("order %v: %q, %d refused", order, got, l.refused)
		}
	}
	doc := base.Clone()
	l := NewMergeOpLog(doc)
	if err := l.Apply(ops()[0]); err != nil {
		t.Fatal(err)
	}
	if err := l.Apply(ops()[1]); err == nil || (MarkdownFlavor{}).Serialize(doc) != "aone two\n\nthree" {
		t.Errorf("a local op that breaks: error %v, %q", err, MarkdownFlavor{}.Serialize(doc))
	}
}

// brokenOp changes the document and panics.
type brokenOp struct{ OpInsertText }

func (o *brokenOp) Apply(doc Node) error {
	doc.SetChildren(nil)
	panic("broken")
}
