package editors

import (
	"strconv"
	"strings"
	"testing"
)

// FuzzMergeConverge fuzzes concurrent editing scripts: gestures run on one
// replica, the broadcast ops permute across fresh clones of the snapshot,
// and every permutation must converge to identical trees with no
// leftovers. Script lines (whitespace-split, bad lines skipped):
//
//	A i LEAF OFF TEXT        insert
//	A d LA LB OFFA OFFB      delete range (possibly cross-leaf)
//	A s LEAF OFF             split
//	A j LEAF                 join block of leaf with previous sibling
//	A m LEAF AOFF BOFF MARK VAL  toggle mark
//	A r LEAF AOFF BOFF TEXT  replace range
//	A k N VAL                set front-matter key (N mod 3 picks the name)
//	A x N                    remove front-matter key
//	A b VAL                  replace the whole front-matter block
//	A z                      remove the front-matter block
//	A l LEAF AOFF BOFF       make a link of a range
//	A u N                    undo N steps of the author
//	A w N                    redo N steps of the author
//
// Leaf indexes resolve against the live tree (modulo count), offsets clamp
// into their leaves — deterministic for a given script, so all
// permutations share one op set.
func FuzzMergeConverge(f *testing.F) {
	for _, s := range []string{
		"A i 0 5 !\nB i 0 5 ?\n",
		"A i 0 0 X\nA d 0 0 1 3\nB i 0 1 Y\n",
		"A s 0 5\nB i 0 7 !\nA j 1\n",
		"A m 0 0 5 bold 1\nB d 0 0 2 4\nA i 1 0 >\n",
		"A r 0 0 5 hello\nB r 0 0 5 world\nA i 2 3 !\n",
		"B d 0 0 0 100\nA i 0 0 start\nB s 1 2\nA j 2\n",
		"A i 0 1 a\nB i 0 1 b\nA i 0 1 c\nB i 0 1 d\n",
		"A d 1 1 0 6\nB i 1 0 +\nA s 1 3\nB m 0 0 2 italic 1\n",
		"0 r 0 0 0 0\n0 d 0 1 0 0\n",
		"A k 0 x\nB k 0 y\nA k 1 z\n",
		"A b hi\nB k 1 v\nA x 0\n",
		"A z\nB k 2 w\nA b q\nB x 1\n",
		"A l 0 6 11\nB i 0 0 !\nA u 1\nB i 0 8 ?\nA w 1\n",
		"A m 0 0 5 bold 1\nA u 1\nA w 1\nB d 0 0 2 4\nA u 1\nB u 1\n",
		"A s 0 5\nB i 1 1 x\nA u 1\nB s 0 3\nA w 1\nB u 2\n",
		"A j 1\nB i 0 2 y\nA u 1\nA w 1\nA u 1\nB u 1\n",
		"A k 0 x\nB k 0 y\nA u 1\nB u 1\nA w 1\n",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, script string) {
		opBytes, base := runMergeScript(script)
		if len(opBytes) == 0 {
			return
		}
		var want string
		for k := 0; k < 4; k++ {
			// Fresh decode per permutation: bytes are immutable, so
			// replicas can never share mutable node objects (the same
			// isolation the codec transport gives production).
			var ops []Op
			for _, b := range opBytes {
				op, err := UnmarshalOp(b, fmFlavor(), fmFlavor().EmbedFactory)
				if err != nil {
					t.Fatalf("unmarshal: %v", err)
				}
				ops = append(ops, op)
			}
			perm := permuteOps(ops, uint64(k+1))
			log := NewMergeOpLog(base.Clone())
			left := log.Converge(perm)
			if len(left) != 0 {
				t.Fatalf("leftovers: %d ops unapplied (seed %d)\nsrc: %q", len(left), k, script)
			}
			got := fmFlavor().Serialize(log.doc)
			// Live Receive, in a delivery order the transport guarantees
			// (per-author FIFO and causal: an op never precedes one in its
			// Base), must write the same bytes as the exact replay.
			rlog := NewMergeOpLog(base.Clone())
			for _, op := range causalPermute(decodeAllFuzz(t, opBytes), uint64(k+11)) {
				rlog.Receive(op)
			}
			if rg := fmFlavor().Serialize(rlog.doc); rg != got {
				t.Fatalf("Receive diverged from Converge (seed %d):\n  receive:  %q\n  converge: %q\n  src: %q", k, rg, got, script)
			}
			if k == 0 {
				want = got
				continue
			}
			if got != want {
				t.Fatalf("permutation %d diverged:\n  want: %q\n  got:  %q\n  src: %q", k, want, got, script)
			}
		}
	})
}

// runMergeScript executes a gesture script on a MergeOpLog-backed editor,
// returning marshaled broadcast ops and a pristine snapshot clone for
// replicas. Bytes (not op pointers): receivers must never share mutable
// node objects with the sender or each other.
func runMergeScript(script string) ([][]byte, Node) {
	base := fmFlavor().Parse("---\ntitle: Base\nweight: 1\n---\n\nhello brave new world\n\nsecond para here")
	work := base.Clone()
	ed := NewEditor("fz", fmFlavor())
	ed.Doc = work
	mlog := NewMergeOpLog(work)
	ed.OpLog = mlog
	var broadcast [][]byte
	mlog.OnRemote(func(op Op) {
		data, err := MarshalOp(op)
		if err != nil {
			return
		}
		broadcast = append(broadcast, data)
	})
	for _, line := range strings.Split(script, "\n") {
		runMergeLine(ed, line)
	}
	return broadcast, base
}

// runMergeLine executes one script line; malformed lines are skipped.
func runMergeLine(ed *Editor, line string) {
	f := strings.Fields(line)
	if len(f) < 2 {
		return
	}
	ed.Author = "u" + f[0]
	leaves := LeavesInOrder(ed.Doc)
	if len(leaves) == 0 {
		return
	}
	at := func(i int) Node { return leaves[i%len(leaves)] }
	num := func(s string) int {
		n, _ := strconv.Atoi(s)
		if n < 0 {
			n = 0
		}
		return n
	}
	clamp := func(l Node, off int) int {
		if n := l.RuneCount(); off > n {
			return n
		} else {
			return off
		}
	}
	switch f[1] {
	case "i":
		if len(f) < 5 {
			return
		}
		l := at(num(f[2]))
		ed.InsertText(Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[3]))}, f[4])
	case "d":
		if len(f) < 6 {
			return
		}
		// Anchor and focus may land on different leaves by index.
		leaves2 := LeavesInOrder(ed.Doc)
		if len(leaves2) == 0 {
			return
		}
		la := leaves2[num(f[2])%len(leaves2)]
		lb := leaves2[num(f[3])%len(leaves2)]
		ed.DeleteRange(Range{
			Anchor: Position{NodeID: la.NodeID(), Offset: clamp(la, num(f[4]))},
			Focus:  Position{NodeID: lb.NodeID(), Offset: clamp(lb, num(f[5]))},
		})
	case "s":
		if len(f) < 4 {
			return
		}
		l := at(num(f[2]))
		ed.SplitNode(Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[3]))})
	case "j":
		if len(f) < 3 {
			return
		}
		ed.JoinNodes(at(num(f[2])).NodeID())
	case "m":
		if len(f) < 7 {
			return
		}
		l := at(num(f[2]))
		ed.Selection = Range{
			Anchor: Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[3]))},
			Focus:  Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[4]))},
		}
		if f[6] == "0" {
			ed.ApplyMark(ed.Selection, f[5], false)
		} else {
			ed.ApplyMark(ed.Selection, f[5], true)
		}
	case "k":
		if len(f) < 4 {
			return
		}
		ed.SetMetaValue([]string{"title", "weight", "extra"}[num(f[2])%3], metaStr(f[3]))
	case "x":
		if len(f) < 3 {
			return
		}
		ed.RemoveMetaKey([]string{"title", "weight", "extra"}[num(f[2])%3])
	case "b":
		if len(f) < 3 {
			return
		}
		ed.SetMetaText("title: " + f[2] + "\n")
	case "z":
		ed.RemoveMeta()
	case "l":
		if len(f) < 5 {
			return
		}
		l := at(num(f[2]))
		ed.SetLink(Range{
			Anchor: Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[3]))},
			Focus:  Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[4]))},
		}, "", "x.md")
	case "u", "w":
		if len(f) < 3 {
			return
		}
		for range num(f[2]) % 8 {
			if f[1] == "u" {
				ed.Undo()
			} else {
				ed.Redo()
			}
		}
	case "r":
		if len(f) < 6 {
			return
		}
		l := at(num(f[2]))
		ed.ReplaceRange(Range{
			Anchor: Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[3]))},
			Focus:  Position{NodeID: l.NodeID(), Offset: clamp(l, num(f[4]))},
		}, f[5])
	}
}

// permuteOps shuffles deterministically (mulberry-ish LCG on seed).
func permuteOps(ops []Op, seed uint64) []Op {
	out := append([]Op(nil), ops...)
	st := seed
	next := func(n int) int {
		st ^= st << 13
		st ^= st >> 7
		st ^= st << 17
		return int(st % uint64(n))
	}
	for i := len(out) - 1; i > 0; i-- {
		j := next(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// decodeAllFuzz decodes fresh ops from bytes, so each replica owns its objects.
func decodeAllFuzz(t *testing.T, raws [][]byte) []Op {
	t.Helper()
	var ops []Op
	for _, b := range raws {
		op, err := UnmarshalOp(b, fmFlavor(), fmFlavor().EmbedFactory)
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		ops = append(ops, op)
	}
	return ops
}

// causalPermute shuffles ops into a random delivery order that respects what a
// FIFO relay with version vectors guarantees: an op is delivered only after
// every op in its Base (same-author ops up to Base[author], which includes
// per-author FIFO order). Ops without a Base impose no constraint.
func causalPermute(ops []Op, seed uint64) []Op {
	st := seed
	next := func(n int) int {
		st ^= st << 13
		st ^= st >> 7
		st ^= st << 17
		return int(st % uint64(n))
	}
	remaining := append([]Op(nil), ops...)
	var out []Op
	for len(remaining) > 0 {
		var ready []int
		for i, op := range remaining {
			ok := true
			for j, p := range remaining {
				if i == j {
					continue
				}
				if b, has := op.Base()[p.Author()]; has && p.LTS() <= b {
					ok = false
					break
				}
			}
			if ok {
				ready = append(ready, i)
			}
		}
		if len(ready) == 0 { // cyclic bases cannot occur; deliver the rest as is
			return append(out, remaining...)
		}
		i := ready[next(len(ready))]
		out = append(out, remaining[i])
		remaining = append(remaining[:i], remaining[i+1:]...)
	}
	return out
}
