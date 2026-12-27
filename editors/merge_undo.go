package editors

import "slices"

// Undo beside other people. The inverse of an edit is written for the document as
// it was right after the edit; by the time it is wanted, others have typed before
// it, in it and around it. The log knows where everything went, so an inverse
// notes what had been seen when it was made (its Base), and is put in terms of the
// document as it stands when it is used.

// noted gives an inverse just captured the version it was written for.
func (l *MergeOpLog) noted(inverse Op) Op {
	inverse.SetBase(l.snapshotVV())
	return inverse
}

// upToDate reports whether nobody but the author of op has changed anything since
// op was noted.
func (l *MergeOpLog) upToDate(op Op) bool {
	base := op.Base()
	for author, at := range l.vv {
		if author != op.Author() && at > base[author] {
			return false
		}
	}
	return true
}

// allUpToDate is upToDate for every op of a group. Steps are undone last first, so the
// document is then as it was when the group was noted.
func (l *MergeOpLog) allUpToDate(group undoGroup) bool {
	return !slices.ContainsFunc(group, func(op Op) bool { return op.Base() == nil || !l.upToDate(op) })
}

// current is op, an inverse that was noted, for the document as it stands: the
// same characters wherever they are now, and none that others have put among them.
// It may take several ops, and none when what it was about is gone. back are the nodes
// that the group op is in puts back.
func (l *MergeOpLog) current(op Op, back map[string]bool) []Op {
	if op.Base() == nil || l.state == nil {
		return []Op{op}
	}
	m, v := l.state, l.state.viewOf(op)
	undone := opStamp{op.Base()[op.Author()], op.Author()}
	op = cloneOp(op)
	op.SetBase(nil)
	spot := func(id string, off int) (Position, bool) { return m.spot(Position{id, off}, v) }
	switch o := op.(type) {
	case *OpInsertText:
		p, ok := spot(o.NodeID, o.Offset)
		if !ok {
			return nil
		}
		if s := m.text[o.NodeID]; s != nil {
			if i := s.taken(undone); i >= 0 && s.pieces[i].home == p.NodeID {
				p.Offset = s.liveBefore(p.NodeID, i)
			}
		}
		o.NodeID, o.Offset = p.NodeID, p.Offset
	case *OpDeleteRange:
		return m.deletions(o.Range, v, o.AuthorID)
	case *OpReplaceRange:
		r := o.Range
		p, ok := spot(r.Anchor.NodeID, min(r.Anchor.Offset, r.Focus.Offset))
		dels := m.deletions(r, v, o.AuthorID)
		if !ok {
			return dels
		}
		if len(dels) == 1 {
			if d := dels[0].(*OpDeleteRange); d.Range.Anchor == p {
				o.Range = d.Range
				break
			}
		}
		// The deletions come after the point, or start at it.
		return append(dels, &OpInsertText{NodeID: p.NodeID, Offset: p.Offset, Text: o.NewText, AuthorID: o.AuthorID})
	case *OpSplitNode:
		p, ok := spot(o.LeafID, o.Offset)
		if !ok {
			return nil
		}
		o.LeafID, o.Offset = p.NodeID, p.Offset
	case *OpSplitRun:
		p, ok := spot(o.LeafID, o.Offset)
		if !ok {
			return nil
		}
		o.LeafID, o.Offset = p.NodeID, p.Offset
	case *OpJoinRuns:
		// They stay apart when others have changed what is there: it reads the same.
		parent, at := FindParent(m.doc, o.RightID)
		if at <= 0 {
			return nil
		}
		left, right := parent.Children()[at-1], parent.Children()[at]
		if !isTextRun(left) || !isTextRun(right) || !sameLook(left, right) {
			return nil
		}
		o.LeftID = left.NodeID()
	case *OpSetAttr:
		s := m.text[o.NodeID]
		if s == nil {
			break
		}
		var ops []Op
		for _, home := range s.looksOf(o.NodeID, v) {
			if FindNode(m.doc, home) != nil {
				cp := *o
				cp.NodeID = home
				ops = append(ops, &cp)
			}
		}
		return ops
	case *OpJoinNodes:
		return m.rejoin(o)
	case *OpRemoveNode:
		if FindNode(m.doc, o.NodeID) == nil {
			return nil
		}
		if back[o.NodeID] {
			// What others have cut off it comes along.
			var ops []Op
			for _, t := range m.fragments(o.NodeID, v) {
				if FindNode(m.doc, t) != nil && m.putBy(t) == m.born[t] {
					ops = append(ops, &OpRemoveNode{NodeID: t, AuthorID: o.AuthorID})
				}
			}
			return append(ops, op)
		}
		if o.blank && FindNode(m.doc, o.NodeID).Text() != "" || m.changedUnseen(o.NodeID, v, o.AuthorID) {
			// losesWork found nothing in it, so a step of this group has put it back,
			// with the text that somebody has moved to the run it had flowed into.
			return nil
		}
	case *OpInsertNode:
		parent, at := m.holder(o, v, undone)
		if parent == nil {
			return nil
		}
		o.ParentID, o.Index = parent.NodeID(), at
		o.Inserted = m.asItIs(o.Inserted, v, o.AuthorID)
		ops := []Op{op}
		behind := m.cutOff(o.Inserted, v, o.AuthorID)
		m.once(append([]Node{o.Inserted}, behind...))
		for i, n := range behind {
			ops = append(ops, &OpInsertNode{ParentID: o.ParentID, Index: at + 1 + i, Inserted: n, AuthorID: o.AuthorID})
		}
		return ops
	}
	return []Op{op}
}

// holder is the node in the document that o, an inverse whose author had seen v and
// took the node out with undone, is to put it back in, and the index there. That is
// another than o names when the paragraph has been joined to the one ahead of it
// since. Nil means that there is none.
func (m *mergeState) holder(o *OpInsertNode, v opView, undone opStamp) (Node, int) {
	s := m.kids[o.ParentID]
	if s == nil {
		return FindNode(m.doc, o.ParentID), o.Index
	}
	at, i := -1, s.taken(undone)
	if i >= 0 {
		at = i
	} else if g, ok := s.place(o.ParentID, o.Index, v, latest); ok {
		at, i = g.at, g.behind
	} else {
		return FindNode(m.doc, o.ParentID), o.Index
	}
	home := s.pieces[i].home
	return FindNode(m.doc, home), s.liveBefore(home, at)
}

// latest comes after every op there is.
var latest = opStamp{hlc: ^uint64(0)}

// spot is where in the document the place p, as v's owner saw it, is now.
func (m *mergeState) spot(p Position, v opView) (Position, bool) {
	s := m.textStrip(p.NodeID)
	if s == nil {
		return p, FindNode(m.doc, p.NodeID) != nil
	}
	g, ok := s.place(p.NodeID, p.Offset, v, latest)
	if !ok {
		return Position{}, false
	}
	home := s.pieces[g.behind].home
	return Position{home, s.liveBefore(home, g.at)}, FindNode(m.doc, home) != nil
}

// follow is where the place p is now that was seen when the version vector was
// seen: the caret of somebody others write next to. It is p itself when that text
// is gone.
func (l *MergeOpLog) follow(p Position, seen map[string]uint64) Position {
	if l.state != nil && l.state.text[p.NodeID] != nil {
		if at, ok := l.state.spot(p, viewAt(seen)); ok {
			return at
		}
	}
	return p
}

// deletions take out what stands of the text v's owner saw in r, last run first,
// so that each leaves the offsets of the next alone.
func (m *mergeState) deletions(r Range, v opView, author string) []Op {
	id := r.Anchor.NodeID
	s := m.textStrip(id)
	if s == nil {
		return nil
	}
	var out []Op
	for _, i := range s.seenRange(id, min(r.Anchor.Offset, r.Focus.Offset), max(r.Anchor.Offset, r.Focus.Offset), v) {
		p := &s.pieces[i]
		if !p.live() || FindNode(m.doc, p.home) == nil {
			continue
		}
		from := s.liveBefore(p.home, i)
		to := from + p.size()
		if n := len(out); n > 0 {
			if d := out[n-1].(*OpDeleteRange); d.Range.Focus == (Position{p.home, from}) {
				d.Range.Focus.Offset = to
				continue
			}
		}
		out = append(out, &OpDeleteRange{Range: Range{Position{p.home, from}, Position{p.home, to}}, AuthorID: author})
	}
	slices.Reverse(out)
	return out
}

// rejoin undoes a split: it puts the paragraph back to the one it was split from,
// if that still ends right ahead of it. Somebody may have put a paragraph between
// them, or have put the first one in a list.
func (m *mergeState) rejoin(o *OpJoinNodes) []Op {
	block := FindNode(m.doc, o.RightBlockID)
	parent, at := FindParent(m.doc, o.RightBlockID)
	if block == nil || at <= 0 {
		return nil
	}
	left := parent.Children()[at-1]
	holder := left
	if leaves := LeavesInOrder(left); len(leaves) > 0 {
		holder, _ = FindParent(left, leaves[len(leaves)-1].NodeID())
	}
	if leaves := LeavesInOrder(block); len(leaves) > 0 {
		if from := m.splitFrom(leaves[0].NodeID()); from != "" && (holder == nil || FindNode(holder, from) == nil) {
			return nil
		}
	}
	if !isContainerBlock(left) {
		return []Op{o}
	}
	if holder == nil || isContainerBlock(holder) {
		return nil
	}
	ops := []Op{&OpRemoveNode{NodeID: block.NodeID(), AuthorID: o.AuthorID}}
	for i, k := range block.Children() {
		ops = append(ops, &OpInsertNode{ParentID: holder.NodeID(), Index: len(holder.Children()) + i, Inserted: k.Clone(), AuthorID: o.AuthorID})
	}
	return ops
}

// splitFrom is the leaf with the text that leaf id was cut off behind, or that stands
// ahead of that in their strip; "" when there is none.
func (m *mergeState) splitFrom(id string) string {
	s := m.text[id]
	if s == nil {
		return ""
	}
	at := s.start(id)
	if at < 0 {
		return ""
	}
	i := at - 1
	for ; i > 0 && !s.pieces[i].holds(s.pieces[at].after); i-- {
	}
	for ; i >= 0; i-- {
		if p := &s.pieces[i]; (p.starts() || p.size() > 0 && p.live()) && p.home != id && FindNode(m.doc, p.home) != nil {
			return p.home
		}
	}
	return ""
}

// asItIs is a node to be put back, with what others have changed in it since v.
func (m *mergeState) asItIs(old Node, v opView, author string) Node {
	n, _ := m.find(old.NodeID())
	if n == nil || !m.touchedUnseen(n, v, author) {
		if kids := old.Children(); len(kids) > 0 {
			fresh := make([]Node, len(kids))
			for i, k := range kids {
				fresh[i] = m.asItIs(k, v, author)
			}
			old.SetChildren(fresh)
		}
		return old
	}
	return m.whole(n)
}

// whole is a copy of n with the text that went only because its leaf did.
func (m *mergeState) whole(n Node) Node {
	n = n.Clone()
	for _, leaf := range LeavesInOrder(n) {
		if m.text[leaf.NodeID()] != nil {
			leaf.SetText(m.textWith(leaf.NodeID()))
		}
	}
	return n
}

// cutOff puts into n, which author is about to put back, what others have cut off the
// runs and paragraphs in it since v and that went with them. It returns what belongs
// right behind n itself.
func (m *mergeState) cutOff(n Node, v opView, author string) (behind []Node) {
	for _, t := range m.fragments(n.NodeID(), v) {
		x, stands := m.find(t)
		kept := slices.ContainsFunc(m.gone[t], func(s opStamp) bool {
			return s.author != author && !slices.Contains(m.gone[n.NodeID()], s)
		})
		if x != nil && !stands && !kept {
			behind = append(behind, m.whole(x))
		}
	}
	var kids []Node
	has := nodeIDs(n.Children())
	for _, k := range n.Children() {
		kids = append(kids, k)
		for _, x := range m.cutOff(k, v, author) {
			if !slices.Contains(has, x.NodeID()) {
				kids = append(kids, x)
			}
		}
	}
	if len(kids) > len(has) {
		n.SetChildren(kids)
	}
	return behind
}

// once leaves of each node that is in trees twice the one that is where the node was
// last: cutOff finds what was broken off a paragraph as part of the new paragraph and
// as part of the run it was in.
func (m *mergeState) once(trees []Node) {
	count := map[string]int{}
	for _, t := range trees {
		walkNodes(t, func(n Node) bool { count[n.NodeID()]++; return true })
	}
	for _, home := range []bool{true, false} { // those elsewhere first, then any
		for _, t := range trees {
			walkNodes(t, func(n Node) bool {
				kids := slices.DeleteFunc(slices.Clone(n.Children()), func(k Node) bool {
					id := k.NodeID()
					if count[id] < 2 {
						return false
					}
					if p, _ := FindParent(m.rootOf(id), id); home && p != nil && p.NodeID() == n.NodeID() {
						return false
					}
					count[id]--
					return true
				})
				if len(kids) < len(n.Children()) {
					n.SetChildren(kids)
				}
				return true
			})
		}
	}
}

// textWith is the text of leaf id with what went only because the leaf did.
func (m *mergeState) textWith(id string) string {
	s := m.text[id]
	if s == nil {
		n, _ := m.find(id)
		return n.Text()
	}
	var text []rune
	for i := range s.pieces {
		if p := &s.pieces[i]; p.belongs(id) {
			text = append(text, p.text...)
		}
	}
	return string(text)
}

// rewritten reports whether somebody has, unknown to v's owner, taken out a leaf
// with text that del, whose offsets count what seen's owner saw, is to delete: they
// may have put the text into another one.
func (m *mergeState) rewritten(del *OpDeleteRange, seen, v opView) bool {
	r := del.Range
	s := m.textStrip(r.Anchor.NodeID)
	if s == nil {
		return false
	}
	for _, i := range s.seenRange(r.Anchor.NodeID, min(r.Anchor.Offset, r.Focus.Offset), max(r.Anchor.Offset, r.Focus.Offset), seen) {
		for _, c := range s.pieces[i].cuts {
			if c.leaf != "" && len(c.back) == 0 && !v(c.by) {
				return true
			}
		}
	}
	return false
}

// putBack are the nodes that group puts back, with what others have cut off them.
func (l *MergeOpLog) putBack(group undoGroup) map[string]bool {
	back := map[string]bool{}
	for _, op := range group {
		in, ok := op.(*OpInsertNode)
		if !ok {
			continue
		}
		walkNodes(in.Inserted, func(n Node) bool {
			back[n.NodeID()] = true
			if l.state != nil && op.Base() != nil {
				for _, t := range l.state.fragments(n.NodeID(), l.state.viewOf(op)) {
					if x, _ := l.state.find(t); x != nil {
						walkNodes(x, func(y Node) bool { back[y.NodeID()] = true; return true })
					}
				}
			}
			return true
		})
	}
	return back
}

// losesWork reports whether undoing group would lose something, or bring it twice:
//   - it removes a node that somebody else has written in since, and does not put
//     that node back;
//   - the node or the text it takes out is out already, by an edit that is not
//     undone. What it held may be in another place by now, and group would put
//     back what stood there before;
//   - it takes something out and cannot put back what was there, because the node
//     that was in is gone;
//   - it gives a node back an attribute that somebody else has changed since.
func (l *MergeOpLog) losesWork(group undoGroup) bool {
	if l.state == nil {
		return false
	}
	back := l.putBack(group)
	var own uint64 // the last edit that group undoes
	for _, op := range group {
		own = max(own, op.Base()[op.Author()])
	}
	homeless, takes := false, false
	for _, op := range group {
		if op.Base() == nil {
			continue
		}
		seen := l.state.viewOf(op)
		v := func(s opStamp) bool { return seen(s) || s.author == op.Author() && s.hlc <= own }
		switch o := op.(type) {
		case *OpSetAttr:
			homes := []string{o.NodeID}
			if s := l.state.text[o.NodeID]; s != nil {
				homes = s.looksOf(o.NodeID, seen)
			}
			for _, id := range homes {
				if slices.ContainsFunc(l.state.styled[id], func(s style) bool { return s.key == o.Key && s.by.author != op.Author() && !v(s.by) }) {
					return true
				}
			}
		case *OpDeleteRange:
			if len(back) > 0 && l.state.rewritten(o, seen, v) {
				return true
			}
		case *OpInsertNode:
			if !back[o.ParentID] {
				n, _ := l.state.holder(o, seen, opStamp{op.Base()[op.Author()], op.Author()})
				homeless = homeless || n == nil
			}
		case *OpRemoveNode:
			n := FindNode(l.doc, o.NodeID)
			if n == nil {
				if len(back) > 0 && slices.ContainsFunc(l.state.gone[o.NodeID], func(s opStamp) bool { return !v(s) }) {
					return true
				}
				continue
			}
			takes = true
			lost := false
			walkNodes(n, func(x Node) bool {
				if back[x.NodeID()] {
					return false
				}
				lost = lost || l.state.changedUnseen(x.NodeID(), v, op.Author())
				return !lost
			})
			if lost {
				return true
			}
		}
	}
	return homeless && takes
}
