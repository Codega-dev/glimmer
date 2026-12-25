package editors

// ToggleBlockquote wraps the selected blocks in a blockquote, or lifts them
// one level out when a quote already contains the whole selection — the
// md-toolbar-block-commands button relies on this name, and a toolbar quote
// toggle should lift on a second click rather than nest another quote. The
// decision is made at the selection's endpoints: when one blockquote contains
// both endpoint leaves, the innermost such quote is split (lift); otherwise
// the blocks spanning the selection are wrapped in a new quote. Like
// SetHeaderLevel / ToggleListType it does not consult e.Suggesting: the
// structural move is not a content suggestion. All of its ops run inside one
// undo group, so one Ctrl+Z reverts the whole toggle.
func (e *Editor) ToggleBlockquote() {
	if !e.effectiveEditable() {
		return
	}
	s := leafAtPosition(e, e.Selection.Start(e.Doc))
	t := leafAtPosition(e, e.Selection.End(e.Doc))
	if s == nil || t == nil {
		return
	}
	if q, i, j, ok := quoteSpanningBoth(e, s, t); ok {
		e.liftFromQuote(q, i, j)
		return
	}
	e.wrapSelectionInQuote(s, t)
}

// blockquoteActiveAtCaret reports whether the caret sits inside a blockquote:
// the leaf at the selection's focus has a ContainerNode ancestor whose
// ChromeKind() is "blockquote". Used by toolbar quote buttons to highlight
// the active state.
func blockquoteActiveAtCaret(e *Editor) bool {
	cur := leafAtPosition(e, e.Selection.Focus)
	if cur == nil {
		return false
	}
	for {
		p, _ := FindParent(e.Doc, cur.NodeID())
		if p == nil {
			return false
		}
		if c, ok := p.(*ContainerNode); ok && c.ChromeKind() == "blockquote" {
			return true
		}
		cur = p
	}
}

// leafAtPosition returns the leaf node a selection position addresses.
// Positions normally name a leaf; if one names a block (a stale endpoint
// after structural ops), descend to its first leaf so the callers below
// always work on leaves. Returns nil when the position names nothing.
func leafAtPosition(e *Editor, p Position) Node {
	n := FindNode(e.Doc, p.NodeID)
	for n != nil && !n.IsLeaf() {
		kids := n.Children()
		if len(kids) == 0 {
			return nil
		}
		n = kids[0]
	}
	return n
}

// quoteSpanningBoth returns the innermost blockquote ContainerNode that
// contains both s and t, plus the indices of its children containing s and
// t. ok is false when no quote ancestor of s also holds t — the selection
// then spans something other than a single quote's content (wrap path).
func quoteSpanningBoth(e *Editor, s, t Node) (q *ContainerNode, i, j int, ok bool) {
	cur := s
	for {
		p, _ := FindParent(e.Doc, cur.NodeID())
		if p == nil {
			return nil, 0, 0, false
		}
		c, isQuote := p.(*ContainerNode)
		if !isQuote || c.ChromeKind() != "blockquote" {
			cur = p
			continue
		}
		if FindNode(c, t.NodeID()) == nil {
			// Not this quote: an enclosing one may still span both.
			cur = p
			continue
		}
		si := childIndexContaining(c, s)
		ti := childIndexContaining(c, t)
		if si < 0 || ti < 0 || si > ti {
			return nil, 0, 0, false
		}
		return c, si, ti, true
	}
}

// liftFromQuote moves the children of quote q between indices i and j
// (inclusive) one level out: they leave q and land in q's parent directly
// after it. Children before i stay in q; children after j move into a new
// blockquote placed directly after the moved children, so the quote's tail
// survives the split. q itself is removed once no child remains in it.
// Leaves keep their node IDs, so the selection still points at the same
// text afterwards.
func (e *Editor) liftFromQuote(q *ContainerNode, i, j int) {
	parent, qi := FindParent(e.Doc, q.NodeID())
	if parent == nil || qi < 0 {
		return
	}
	// Copy before operating: RemoveChildAt shifts the live slice in place.
	kids := append([]Node(nil), q.Children()...)
	if i < 0 || i > j || j >= len(kids) {
		return
	}

	e.beginUndoGroup()
	defer e.endUndoGroup()

	for m := i; m <= j; m++ {
		ch := kids[m]
		if err := e.applyOp(&OpRemoveNode{NodeID: ch.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			return
		}
		if err := e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: qi + 1 + (m - i), Inserted: ch, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			return
		}
	}

	if j < len(kids)-1 {
		trailing := NewContainerNode(blockquoteChrome{})
		if err := e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: qi + 1 + (j - i + 1), Inserted: trailing, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			return
		}
		for m := j + 1; m < len(kids); m++ {
			ch := kids[m]
			if err := e.applyOp(&OpRemoveNode{NodeID: ch.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
				return
			}
			if err := e.applyOp(&OpInsertNode{ParentID: trailing.NodeID(), Index: m - j - 1, Inserted: ch, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
				return
			}
		}
	}

	if i == 0 {
		_ = e.applyOp(&OpRemoveNode{NodeID: q.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
}

// wrapSelectionInQuote wraps the blocks spanning s and t in a new
// blockquote. A = BlockOf(s) and B = BlockOf(t); P is their nearest common
// ancestor, hoisted out of any list so a selection inside a list wraps the
// whole outermost list. The range of P's children from A's container to B's
// container is moved, in order, into a new blockquote placed at the range's
// first index. When any child in the range is a paragraph holding a table
// embed, nothing happens: the editor's table focus and caret code
// (placeCaretAdjacentToEmbed) assumes a table's paragraph is a child of the
// document, so quotes must never take one.
func (e *Editor) wrapSelectionInQuote(s, t Node) {
	a := BlockOf(e.Doc, s.NodeID())
	b := BlockOf(e.Doc, t.NodeID())
	if a == nil || b == nil || a == e.Doc || b == e.Doc {
		return
	}
	p := commonAncestor(e, a, b)
	if p == nil {
		return
	}
	for {
		_, isList := p.(*ListNode)
		_, isItem := p.(*ListItemNode)
		if !isList && !isItem {
			break
		}
		par, _ := FindParent(e.Doc, p.NodeID())
		if par == nil {
			return
		}
		p = par
	}
	ia := childIndexContaining(p, a)
	ib := childIndexContaining(p, b)
	if ia < 0 || ib < 0 || ia > ib {
		return
	}
	// Copy before operating: the moves below shift P's live slice in place.
	kids := append([]Node(nil), p.Children()[ia:ib+1]...)
	if len(kids) == 0 {
		return
	}
	for _, ch := range kids {
		if tableEmbedOf(ch) != nil {
			return
		}
	}

	e.beginUndoGroup()
	defer e.endUndoGroup()

	q := NewContainerNode(blockquoteChrome{})
	if err := e.applyOp(&OpInsertNode{ParentID: p.NodeID(), Index: ia, Inserted: q, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
		return
	}
	for k, ch := range kids {
		if err := e.applyOp(&OpRemoveNode{NodeID: ch.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			return
		}
		if err := e.applyOp(&OpInsertNode{ParentID: q.NodeID(), Index: k, Inserted: ch, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
			return
		}
	}
}

// commonAncestor returns the nearest node on the path from a's parent up to
// the root that also contains b. When a == b that is a's parent, which is
// what lets a caret inside one paragraph wrap that paragraph.
func commonAncestor(e *Editor, a, b Node) Node {
	cur := a
	for {
		p, _ := FindParent(e.Doc, cur.NodeID())
		if p == nil {
			return nil
		}
		if FindNode(p, b.NodeID()) != nil {
			return p
		}
		cur = p
	}
}

// childIndexContaining returns the index of the child of p whose subtree
// holds target, or -1. The target may be the child itself or sit any depth
// below it — a block's position in its container is what the wrap and lift
// ranges are cut at.
func childIndexContaining(p Node, target Node) int {
	for i, ch := range p.Children() {
		if FindNode(ch, target.NodeID()) != nil {
			return i
		}
	}
	return -1
}
