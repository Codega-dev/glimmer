package editors

// Transform: pure functions of (op, total-ordered history). Every replica
// computes identical results for identical op sets, which is what makes
// arrival order irrelevant to convergence.

// transform remaps op's NodeIDs through split/join tables, absorbs it when
// it targets tombstoned state, and shifts same-leaf text offsets by prior
// (total-order) same-leaf edits. absorbed reports recording without
// application (deletion wins; dangling references).
func (l *MergeOpLog) transform(op Op, hist []Op) (Op, bool) {
	switch o := op.(type) {
	case *OpInsertText:
		leaf, off, ok := l.remapLeaf(o.NodeID, o.Offset, o.Base())
		if !ok {
			return op, true
		}
		cp := *o
		cp.NodeID = leaf
		off, absorbed := l.shiftInsert(leaf, off, o, hist)
		if absorbed {
			return op, true
		}
		cp.Offset = off
		return &cp, false
	case *OpDeleteRange:
		return l.transformDelete(o.Range, func(r Range) Op {
			cp := *o
			cp.Range = r
			return &cp
		}, o, hist)
	case *OpReplaceRange:
		// Collapsed + replacement text is a pure insert: route through
		// the insert path. The delete path collapses empty spans and
		// the text would be silently lost (receivers diverge, the op
		// dangles forever).
		if o.NewText != "" && o.Range.IsCollapsed() {
			p, ok := l.remapPos(o.Range.Anchor, o.Base())
			if !ok {
				return op, true
			}
			cp := *o
			noff, absorbed := l.shiftInsert(p.NodeID, p.Offset, o, hist)
			if absorbed {
				return op, true
			}
			cp.Range = Range{
				Anchor: Position{NodeID: p.NodeID, Offset: noff},
				Focus:  Position{NodeID: p.NodeID, Offset: noff},
			}
			return &cp, false
		}
		return l.transformDelete(o.Range, func(r Range) Op {
			cp := *o
			cp.Range = r
			cp.NewText = o.NewText
			return &cp
		}, o, hist)
	case *OpSplitNode:
		leaf, off, ok := l.remapLeaf(o.LeafID, o.Offset, o.Base())
		if !ok {
			return op, true
		}
		cp := *o
		cp.LeafID = leaf
		off, absorbed := l.shiftInsert(leaf, off, o, hist)
		if absorbed {
			return op, true
		}
		cp.Offset = off
		// Fresh IDs stay fresh: splits mint, never reuse.
		return &cp, false
	case *OpJoinNodes:
		if o.RightBlockID == "" {
			return op, true
		}
		if l.retired(o.RightBlockID) || l.retired(o.LeftBlockID) {
			return op, true
		}
		return op, false
	case *OpInsertNode:
		parent := o.ParentID
		if jb, ok := l.joinBlocks[parent]; ok && !seenEntry(o.Base(), jb.hlc, jb.author) {
			parent = jb.to
		}
		if l.retired(parent) {
			return op, true
		}
		if parent != o.ParentID {
			cp := *o
			cp.ParentID = parent
			// Appending keeps indices valid without inspecting the
			// survivor's length.
			cp.Index = 1 << 30
			return &cp, false
		}
		return op, false
	case *OpRemoveNode:
		if l.retired(o.NodeID) {
			return op, true
		}
		return op, false
	case *OpSetMeta, *OpSetMetaBlock:
		// Last writer wins: an op outranked by an unseen one is recorded
		// but not applied. The document root is never retired, so there
		// is nothing to remap. A new key is placed in stamp order.
		if metaLoses(op, hist) {
			return op, true
		}
		if k, ok := op.(*OpSetMeta); ok {
			return l.metaPlace(k), false
		}
		return op, false
	case *OpSetAttr:
		id, ok := l.remapID(o.NodeID, o.Base())
		if !ok {
			return op, true
		}
		cp := *o
		cp.NodeID = id
		return &cp, false
	}
	return op, true
}

// transformDelete remaps a range's endpoints, requires them in one block
// (cross-block merges replay as their decomposed structural ops, never as
// a raw range), and shifts the span. build reconstructs the op.
func (l *MergeOpLog) transformDelete(r Range, build func(Range) Op, self Op, hist []Op) (Op, bool) {
	a, ok1 := l.remapPos(r.Start(l.doc), self.Base())
	b, ok2 := l.remapPos(r.End(l.doc), self.Base())
	if !ok1 || !ok2 {
		return self, true
	}
	ba, bb := BlockOf(l.doc, a.NodeID), BlockOf(l.doc, b.NodeID)
	if ba == nil || bb == nil || ba.NodeID() != bb.NodeID() {
		return self, true
	}
	if a.Offset > b.Offset {
		a, b = b, a
	}
	na, nb, drop := l.shiftDelete(a.NodeID, a.Offset, b.Offset, self, hist)
	if drop {
		return self, true
	}
	return build(Range{
		Anchor: Position{NodeID: a.NodeID, Offset: na},
		Focus:  Position{NodeID: a.NodeID, Offset: nb},
	}), false
}

// retired follows join-block redirects; true when the live ID is
// tombstoned. Unknown IDs are live (a peer may create them later — causal
// buffering, not absorption, handles that ordering).
func (l *MergeOpLog) retired(id string) bool {
	for i := 0; i < 64 && id != ""; i++ {
		if _, ok := l.tombs[id]; ok {
			return true
		}
		if to, ok := l.joinBlocks[id]; ok {
			id = to.to
			continue
		}
		if j, ok := l.joins[id]; ok {
			id = j.into
			continue
		}
		return false
	}
	return false
}

// seenEntry reports whether an op carrying base observed the entry
// recorded at (hlc, author): same-author entries at or below the recorded
// max were seen, so remapping skips them. Nil base means unknown: remap.
func seenEntry(base map[string]uint64, hlc uint64, author string) bool {
	b, ok := base[author]
	return ok && hlc <= b
}

// remapID forwards an ID through split parents (left text keeps the ID —
// see OpSplitNode.Apply) and join tables; tombstones absorb. Entries the
// sender saw are skipped: its coordinates already account for them.
func (l *MergeOpLog) remapID(id string, base map[string]uint64) (string, bool) {
	for i := 0; i < 64 && id != ""; i++ {
		if _, ok := l.tombs[id]; ok {
			return "", false
		}
		if to, ok := l.joinBlocks[id]; ok && !seenEntry(base, to.hlc, to.author) {
			id = to.to
			continue
		}
		if j, ok := l.joins[id]; ok && !seenEntry(base, j.hlc, j.author) {
			id = j.into
			continue
		}
		return id, true
	}
	return "", false
}

// remapLeaf forwards a leaf position through split tables (offset-aware)
// then join tables. ok is false when tombstoned. Split parents keep
// their left text under the original ID (see OpSplitNode.Apply), so the
// left side only still checks joins; the right side continues resolving.
// Seen entries skip like remapID.
func (l *MergeOpLog) remapLeaf(id string, off int, base map[string]uint64) (string, int, bool) {
	for i := 0; i < 64 && id != ""; i++ {
		if _, ok := l.tombs[id]; ok {
			return "", 0, false
		}
		if s, ok := l.splits[id]; ok && !seenEntry(base, s.hlc, s.author) && off >= s.at {
			id, off = s.right, off-s.at
			continue
		}
		if j, ok := l.joins[id]; ok && !seenEntry(base, j.hlc, j.author) {
			id, off = j.into, j.at+off
			continue
		}
		return id, off, true
	}
	return "", 0, false
}

// remapPos remaps a position: same-leaf offsets travel with splits, and
// tombstones absorb.
func (l *MergeOpLog) remapPos(p Position, base map[string]uint64) (Position, bool) {
	id, off, ok := l.remapLeaf(p.NodeID, p.Offset, base)
	if !ok {
		return Position{}, false
	}
	return Position{NodeID: id, Offset: off}, true
}

// shiftInsert moves an insertion point past prior same-leaf inserts in
// hist (total order decides ties: priors always precede self). A point
// landing strictly inside a prior delete span is absorbed (delete wins);
// past it, the point shifts left by what was removed before it. Returns
// the shifted offset and whether the insert is absorbed.
// seen reports whether op's sender had observed p (same author, LTS at or
// below the sender's recorded max): seen ops need no shifting, since the
// sender authored against state already containing them. Nil Base means
// unknown: consider everything (safe default for hand-built ops).
func seen(self Op, p Op) bool {
	base := self.Base()
	if base == nil {
		return false
	}
	seen, ok := base[p.Author()]
	return ok && p.LTS() <= seen
}

// shiftInsert moves an insertion point past same-leaf inserts in hist.
// Ties at the same offset break by total order (earlier goes first), so
// concurrent same-spot inserts converge regardless of arrival order.
// Points strictly inside a delete span absorb (delete wins); past one,
// they shift left; boundaries survive.
func (l *MergeOpLog) shiftInsert(leaf string, off int, self Op, hist []Op) (int, bool) {
	for _, p := range hist {
		if seen(self, p) {
			continue
		}
		switch t := p.(type) {
		case *OpInsertText:
			if t.NodeID != leaf {
				continue
			}
			if t.Offset < off || (t.Offset == off &&
				opOrder(t.LTS(), t.AuthorID, self.LTS(), self.Author()) < 0) {
				off += len([]rune(t.Text))
			}
		case *OpDeleteRange:
			ra, rb := t.Range.Anchor, t.Range.Focus
			if ra.NodeID != leaf || rb.NodeID != leaf {
				continue
			}
			ta, tb := ra.Offset, rb.Offset
			if ta > tb {
				ta, tb = tb, ta
			}
			switch {
			case tb <= off:
				off -= tb - ta
			case ta < off:
				return off, true
			}
		case *OpReplaceRange:
			ra, rb := t.Range.Anchor, t.Range.Focus
			if ra.NodeID != leaf || rb.NodeID != leaf {
				continue
			}
			ta, tb := ra.Offset, rb.Offset
			if ta > tb {
				ta, tb = tb, ta
			}
			// Delete part first (same rules as OpDeleteRange above)...
			switch {
			case tb <= off:
				off -= tb - ta
			case ta < off:
				return off, true
			}
			// ...then the replacement text reads as an insert at the
			// span start (same tiebreak as OpInsertText above). An
			// empty span makes the delete part identity, so collapsed
			// replaces behave exactly like inserts.
			if n := len([]rune(t.NewText)); n > 0 {
				if ta < off || (ta == off &&
					opOrder(t.LTS(), t.AuthorID, self.LTS(), self.Author()) < 0) {
					off += n
				}
			}
		}
	}
	return off, false
}

// shiftDelete moves a delete span past same-leaf edits in hist: inserts
// at or before the start shift it (at the start counts as before, matching
// the insert-side boundary rule); inserts strictly inside extend it
// (delete wins); deletes shrink what they covered before, gated on what
// the sender had not seen. Returns the shifted span and whether it
// collapsed away entirely.
func (l *MergeOpLog) shiftDelete(leaf string, a, b int, self Op, hist []Op) (int, int, bool) {
	for _, p := range hist {
		if seen(self, p) {
			continue
		}
		switch t := p.(type) {
		case *OpInsertText:
			if t.NodeID != leaf {
				continue
			}
			n := len([]rune(t.Text))
			switch {
			case t.Offset <= a:
				a += n
				b += n
			case t.Offset < b:
				// Strictly inside: the span swallows the insert (delete
				// wins), extending over the inserted text.
				b += n
			}
		case *OpDeleteRange:
			ra, rb := t.Range.Anchor, t.Range.Focus
			if ra.NodeID != leaf || rb.NodeID != leaf {
				continue
			}
			ta, tb := ra.Offset, rb.Offset
			if ta > tb {
				ta, tb = tb, ta
			}
			removed := tb - ta
			switch {
			case tb <= a:
				a -= removed
				b -= removed
			case ta >= b:
				// After: untouched.
			default:
				// Overlap: clamp the span around the removed part.
				if ta > a {
					b = ta + (b - tb)
					if b < ta {
						b = ta
					}
				} else {
					shift := b - tb
					if shift < 0 {
						shift = 0
					}
					a = ta
					b = ta + shift
				}
			}
		case *OpReplaceRange:
			ra, rb := t.Range.Anchor, t.Range.Focus
			if ra.NodeID != leaf || rb.NodeID != leaf {
				continue
			}
			ta, tb := ra.Offset, rb.Offset
			if ta > tb {
				ta, tb = tb, ta
			}
			// Delete part first (same clamp as OpDeleteRange above;
			// an empty span is identity here)...
			removed := tb - ta
			switch {
			case tb <= a:
				a -= removed
				b -= removed
			case ta >= b:
				// After: untouched.
			default:
				if ta > a {
					b = ta + (b - tb)
					if b < ta {
						b = ta
					}
				} else {
					shift := b - tb
					if shift < 0 {
						shift = 0
					}
					a = ta
					b = ta + shift
				}
			}
			// ...then the replacement text reads as an insert at the
			// span start (same rules as OpInsertText above).
			if n := len([]rune(t.NewText)); n > 0 {
				switch {
				case ta <= a:
					a += n
					b += n
				case ta < b:
					b += n
				}
			}
		}
	}
	if b <= a {
		return a, a, true
	}
	return a, b, false
}

// absorbed reports whether an already-transformed op targets tombstoned
// state (apply as recorded no-op). Callers transform first; this is the
// backstop for direct applyInner use.
func (l *MergeOpLog) absorbed(op Op) bool {
	switch o := op.(type) {
	case *OpInsertText:
		return l.retired(o.NodeID)
	case *OpDeleteRange:
		return l.retired(o.Range.Anchor.NodeID)
	case *OpReplaceRange:
		return l.retired(o.Range.Anchor.NodeID)
	case *OpSplitNode:
		return l.retired(o.LeafID)
	case *OpJoinNodes:
		if o.RightBlockID == "" {
			return true
		}
		return l.retired(o.RightBlockID) || l.retired(o.LeftBlockID)
	case *OpInsertNode:
		parent := o.ParentID
		if to, ok := l.joinBlocks[parent]; ok {
			parent = to.to
		}
		return l.retired(parent)
	case *OpRemoveNode:
		return l.retired(o.NodeID)
	case *OpSetAttr:
		return l.retired(o.NodeID)
	case *OpSetMeta, *OpSetMetaBlock:
		return false
	}
	return true
}

// record books split remaps after a successful apply, deriving them from
// the (transformed) op itself. Tombstones capture pre-apply in applyInner
// (the subtree is gone afterwards); joins capture in recordJoin.
func (l *MergeOpLog) record(op Op) {
	if o, ok := op.(*OpSplitNode); ok {
		// OpSplitNode.Apply keeps [0,offset) on LeafID and moves the rest
		// to NewLeafID — the new block's first leaf by construction.
		l.splits[o.LeafID] = mergeSplit{left: o.LeafID, right: o.NewLeafID, at: o.Offset, hlc: o.LTS(), author: o.Author()}
	}
}

// recordJoin captures a join's leaf remap BEFORE application (needs the
// live left length): every right-block leaf forwards into the left block,
// the first shifted by the left's current length. No-op when the blocks
// are missing (Apply will fail and buffer instead).
func (l *MergeOpLog) recordJoin(o *OpJoinNodes) {
	left := FindNode(l.doc, o.LeftBlockID)
	right := FindNode(l.doc, o.RightBlockID)
	if left == nil || right == nil {
		return
	}
	leftLeaves := LeavesInOrder(left)
	rightLeaves := LeavesInOrder(right)
	if len(leftLeaves) == 0 || len(rightLeaves) == 0 {
		return
	}
	last := leftLeaves[len(leftLeaves)-1]
	at := last.RuneCount()
	l.joins[rightLeaves[0].NodeID()] = mergeJoin{into: last.NodeID(), at: at, hlc: o.LTS(), author: o.Author()}
	// Later leaves move whole in order behind the first: accumulate their
	// lengths so remapped offsets land sequentially.
	for _, rl := range rightLeaves[1:] {
		at += rl.RuneCount()
		l.joins[rl.NodeID()] = mergeJoin{into: last.NodeID(), at: at, hlc: o.LTS(), author: o.Author()}
	}
	l.joinBlocks[o.RightBlockID] = mergeJoinBlock{to: o.LeftBlockID, hlc: o.LTS(), author: o.Author()}
}

// tombSubtree marks id and every live descendant retired, stamped with
// the removing op's (hlc, author) for the retention policy.
func (l *MergeOpLog) tombSubtree(id string, hlc uint64, author string) {
	l.tombs[id] = mergeTomb{hlc: hlc, author: author}
	if n := FindNode(l.doc, id); n != nil {
		walkNodes(n, func(x Node) bool {
			if x != n {
				l.tombs[x.NodeID()] = mergeTomb{hlc: hlc, author: author}
			}
			return true
		})
	}
}
