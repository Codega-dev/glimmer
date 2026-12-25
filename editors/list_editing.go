package editors

// List editing on the ListNode / ListItemNode model. The goldmark parser
// (and the editor's own editing) represent lists as a ListNode group of
// ListItemNodes, each holding block content — so all list gestures
// manipulate that structure rather than a per-paragraph "listType" attr.
// Every mutation routes through applyOp (within an undo group where the
// gesture is compound) so undo / redo / collab stay uniform.

// listItemContext locates the list structure around position p: the
// enclosing ListNode, its ListItemNode, the item's index within the
// list, and the block (usually a ParagraphNode) inside the item that
// holds p. Returns (nil, nil, -1, block) when p isn't inside a list
// item — block is still the nearest block so callers can fall through.
func (e *Editor) listItemContext(p Position) (list *ListNode, item *ListItemNode, idx int, block Node) {
	block = BlockOf(e.Doc, p.NodeID)
	if block == nil || block == e.Doc {
		return nil, nil, -1, block
	}
	par, _ := FindParent(e.Doc, block.NodeID())
	li, ok := par.(*ListItemNode)
	if !ok {
		return nil, nil, -1, block
	}
	listNode, lidx := FindParent(e.Doc, li.NodeID())
	ln, ok := listNode.(*ListNode)
	if !ok {
		return nil, li, -1, block
	}
	return ln, li, lidx, block
}

// wrapBlockInList converts the block containing p into a list item:
// it removes the block from its parent and inserts a ListItemNode
// (carrying that block) — appending to an adjacent same-kind ListNode
// when one sits directly before the insertion point, else creating a new
// ListNode. task is "" for a plain item or "unchecked"/"checked" for a
// GFM task item. Returns false when p isn't in a wrappable block.
func (e *Editor) wrapBlockInList(p Position, ordered bool, task string) bool {
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil || block == e.Doc {
		return false
	}
	parent, idx := FindParent(e.Doc, block.NodeID())
	if parent == nil {
		return false
	}

	e.beginUndoGroup()
	defer e.endUndoGroup()

	// Detach the block from its current parent.
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   block.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return false
	}

	item := NewListItemNode()
	if task != "" {
		item.SetAttr("task", task)
	}
	item.AppendChild(block)

	// Merge with an adjacent same-kind list directly before the slot.
	if idx > 0 {
		if prev, ok := parent.Children()[idx-1].(*ListNode); ok && prev.Ordered() == ordered {
			_ = e.applyOp(&OpInsertNode{
				ParentID: prev.NodeID(),
				Index:    len(prev.Children()),
				Inserted: item,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
			e.caretToFirstLeaf(block)
			return true
		}
	}

	list := NewListNode(ordered)
	list.AppendChild(item)
	_ = e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    idx,
		Inserted: list,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	e.caretToFirstLeaf(block)
	return true
}

// continueListAfter inserts a fresh empty ListItemNode after item (at
// idx+1 in list) and parks the caret in its empty paragraph. Used by
// Enter at the end of a non-empty list item.
func (e *Editor) continueListAfter(list *ListNode, idx int, task string) {
	para := NewParagraphNode()
	leaf := NewTextRunNode("")
	para.AppendChild(leaf)
	item := NewListItemNode()
	if task != "" {
		item.SetAttr("task", task)
	}
	item.AppendChild(para)
	_ = e.applyOp(&OpInsertNode{
		ParentID: list.NodeID(),
		Index:    idx + 1,
		Inserted: item,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 0},
	}
}

// exitListItem removes the item at idx from list and places an empty
// paragraph after the list (splitting the list when idx is interior).
// Used by Enter on an empty item and as the demote target. The caret
// lands in the new paragraph.
func (e *Editor) exitListItem(list *ListNode, item *ListItemNode, idx int) {
	listParent, listIdx := FindParent(e.Doc, list.NodeID())
	if listParent == nil {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()

	// Items after the exited one move into a second list that follows the
	// new paragraph, so the surrounding list ordering is preserved.
	var tail []Node
	for i := idx + 1; i < len(list.Children()); i++ {
		tail = append(tail, list.Children()[i])
	}

	// Remove the exited item and every tail item from the original list.
	for i := len(list.Children()) - 1; i >= idx; i-- {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   list.Children()[i].NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}

	para := NewParagraphNode()
	leaf := NewTextRunNode("")
	para.AppendChild(leaf)
	insertAt := listIdx + 1
	// If the original list is now empty (exited the only/first item),
	// drop it and put the paragraph in its place.
	if len(list.Children()) == 0 {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   list.NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		insertAt = listIdx
	}
	_ = e.applyOp(&OpInsertNode{
		ParentID: listParent.NodeID(),
		Index:    insertAt,
		Inserted: para,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	if len(tail) > 0 {
		// The tail becomes a fresh list (restarts numbering at 1) — a
		// list split by an exited item reads as a new list, matching
		// editor convention.
		tailList := NewListNode(list.Ordered())
		for _, it := range tail {
			tailList.AppendChild(it)
		}
		_ = e.applyOp(&OpInsertNode{
			ParentID: listParent.NodeID(),
			Index:    insertAt + 1,
			Inserted: tailList,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 0},
	}
}

// unwrapListItem converts the item at idx into a plain paragraph block in
// the list's parent, splitting the list around it. Reuses exitListItem's
// machinery but carries the item's existing block content out instead of
// inserting a fresh empty paragraph. Used by Backspace at the start of a
// list item.
func (e *Editor) unwrapListItem(list *ListNode, item *ListItemNode, idx int) {
	listParent, listIdx := FindParent(e.Doc, list.NodeID())
	if listParent == nil {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()

	carried := append([]Node(nil), item.Children()...)
	var tail []Node
	for i := idx + 1; i < len(list.Children()); i++ {
		tail = append(tail, list.Children()[i])
	}
	for i := len(list.Children()) - 1; i >= idx; i-- {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   list.Children()[i].NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	insertAt := listIdx + 1
	if len(list.Children()) == 0 {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   list.NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		insertAt = listIdx
	}
	// Insert the carried blocks where the list item used to be.
	for i, blk := range carried {
		_ = e.applyOp(&OpInsertNode{
			ParentID: listParent.NodeID(),
			Index:    insertAt + i,
			Inserted: blk,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	if len(tail) > 0 {
		tailList := NewListNode(list.Ordered())
		for _, it := range tail {
			tailList.AppendChild(it)
		}
		_ = e.applyOp(&OpInsertNode{
			ParentID: listParent.NodeID(),
			Index:    insertAt + len(carried),
			Inserted: tailList,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	if len(carried) > 0 {
		e.caretToFirstLeaf(carried[0])
	}
}

// splitListItem implements Enter inside a non-empty list item: it splits
// the caret's block, then moves the tail (the new block plus any blocks
// after it in the item) into a fresh ListItemNode right after the current
// one — so Enter continues the list with a new item rather than adding a
// second paragraph inside the same bullet. The new item inherits the
// original's task state. Caret lands at the start of the moved tail.
func (e *Editor) splitListItem(list *ListNode, item *ListItemNode, idx int, p Position) {
	// Access-only: a SetEditable(false) editor previously reached this
	// through the keymap and was stopped by the mutation gates below.
	if e.accessLocked() {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()

	// A continued task item starts fresh-unchecked (GFM convention: Enter
	// after a "- [x] done" gives a new "- [ ]" to tick, never a pre-checked
	// one). A plain item continues plain.
	task := item.Task()
	if task != "" {
		task = "unchecked"
	}
	e.SplitNode(p) // new block becomes a sibling inside item; caret moves into it
	tail := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if tail == nil {
		return
	}
	// Collect the tail block and any item-blocks after it.
	var moved []Node
	collecting := false
	for _, ch := range item.Children() {
		if ch.NodeID() == tail.NodeID() {
			collecting = true
		}
		if collecting {
			moved = append(moved, ch)
		}
	}
	for i := len(moved) - 1; i >= 0; i-- {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   moved[i].NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	newItem := NewListItemNode()
	if task != "" {
		newItem.SetAttr("task", task)
	}
	for _, m := range moved {
		newItem.AppendChild(m)
	}
	_ = e.applyOp(&OpInsertNode{
		ParentID: list.NodeID(),
		Index:    idx + 1,
		Inserted: newItem,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	if len(moved) > 0 {
		e.caretToFirstLeaf(moved[0])
	}
}

// indentListItemAtCaret nests the caret's list item under the previous
// sibling item, creating (or extending) a sub-list — the Tab "demote to
// sub-bullet" gesture. Returns false when the caret isn't in a list item or
// the item is first in its list (no previous sibling to nest under), so the
// caller can let the key fall through. The caret stays on the same text.
func (e *Editor) indentListItemAtCaret() bool {
	if !e.effectiveEditable() {
		return false
	}
	list, item, idx, _ := e.listItemContext(e.Selection.Focus)
	if list == nil || item == nil || idx < 1 {
		return false
	}
	prev, ok := list.Children()[idx-1].(*ListItemNode)
	if !ok {
		return false
	}
	sel := e.Selection // restore after the structural move (NodeIDs are stable)

	e.beginUndoGroup()
	defer e.endUndoGroup()

	if err := e.applyOp(&OpRemoveNode{
		NodeID:   item.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return false
	}
	// Append into prev's trailing sub-list of the same kind, or start one.
	if sub, ok := trailingSubList(prev, list.Ordered()); ok {
		_ = e.applyOp(&OpInsertNode{
			ParentID: sub.NodeID(),
			Index:    len(sub.Children()),
			Inserted: item,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	} else {
		newSub := NewListNode(list.Ordered())
		newSub.AppendChild(item)
		_ = e.applyOp(&OpInsertNode{
			ParentID: prev.NodeID(),
			Index:    len(prev.Children()),
			Inserted: newSub,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	e.Selection = sel
	return true
}

// outdentListItemAtCaret moves the caret's item out one nesting level: it
// becomes a sibling of its parent item in the grandparent list, just after
// that parent — the Shift+Tab "promote" gesture. Returns false at the top
// level (the item's list isn't nested in another item), so the caller can let
// the key fall through. Trailing siblings in the sub-list stay nested; the
// sub-list is dropped when it empties.
func (e *Editor) outdentListItemAtCaret() bool {
	if !e.effectiveEditable() {
		return false
	}
	list, item, idx, _ := e.listItemContext(e.Selection.Focus)
	if list == nil || item == nil || idx < 0 {
		return false
	}
	parentNode, _ := FindParent(e.Doc, list.NodeID())
	parentItem, ok := parentNode.(*ListItemNode)
	if !ok {
		return false // top-level list — nothing to promote into
	}
	grandNode, gidx := FindParent(e.Doc, parentItem.NodeID())
	grandList, ok := grandNode.(*ListNode)
	if !ok {
		return false
	}
	sel := e.Selection

	e.beginUndoGroup()
	defer e.endUndoGroup()

	if err := e.applyOp(&OpRemoveNode{
		NodeID:   item.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return false
	}
	// Drop the sub-list if removing the item emptied it.
	if len(list.Children()) == 0 {
		_ = e.applyOp(&OpRemoveNode{
			NodeID:   list.NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	_ = e.applyOp(&OpInsertNode{
		ParentID: grandList.NodeID(),
		Index:    gidx + 1,
		Inserted: item,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	e.Selection = sel
	return true
}

// trailingSubList returns item's last child when it is a ListNode of the
// given ordering, so indent can append into an existing sub-list rather than
// spawning a second one beside it.
func trailingSubList(item *ListItemNode, ordered bool) (*ListNode, bool) {
	kids := item.Children()
	if len(kids) == 0 {
		return nil, false
	}
	if ln, ok := kids[len(kids)-1].(*ListNode); ok && ln.Ordered() == ordered {
		return ln, true
	}
	return nil, false
}

// caretToFirstLeaf parks the caret at offset 0 of block's first leaf.
func (e *Editor) caretToFirstLeaf(block Node) {
	leaves := LeavesInOrder(block)
	if len(leaves) == 0 {
		return
	}
	e.Selection = Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaves[0].NodeID(), Offset: 0},
	}
}

// blockIsEmpty reports whether block's only content is empty text (no
// non-empty text leaves, no embeds). An empty list item's paragraph is
// "empty" in this sense.
func blockIsEmpty(block Node) bool {
	for _, leaf := range LeavesInOrder(block) {
		if _, isEmbed := leaf.(*EmbedNode); isEmbed {
			return false
		}
		if leaf.Text() != "" {
			return false
		}
	}
	return true
}
