package editors

// mergeBlockInto appends src's remaining inline content to dst and removes src.
// It is the nesting-tolerant sibling of OpJoinNodes, which can only join a
// block into its immediate left sibling: after a cross-block delete the two
// ends are routinely in different list items, or one inside a list and one at
// the top level. Every step is an op, so the merge undoes with its group.
func (e *Editor) mergeBlockInto(dst, src Node) {
	if dst == nil || src == nil || dst.NodeID() == src.NodeID() {
		return
	}
	kids := append([]Node(nil), src.Children()...)
	i := 0
	// A leading checkbox embed is dropped on merge: the line joins the one
	// above it and loses its own indicator. Matches OpJoinNodes.
	if leadingCheckboxEmbed(src) != nil {
		i = 1
	}
	if dstLeaves := LeavesInOrder(dst); len(dstLeaves) > 0 && i < len(kids) {
		// Text appends only between two text runs: an embed on either
		// side moves whole instead. Appending an embed's U+FFFC slot (or
		// appending into one — SetText is a no-op there) used to inject
		// a replacement char into prose or silently drop the embed.
		if _, kok := kids[i].(*TextRunNode); kok {
			// Runs of different suggestions stay apart too, or document text
			// would become part of a pending insertion.
			if last := dstLeaves[len(dstLeaves)-1]; isTextRun(last) && sameSuggestion(last, kids[i]) {
				if text := kids[i].Text(); text != "" {
					op := &OpInsertText{
						NodeID:   last.NodeID(),
						Offset:   last.RuneCount(),
						Text:     text,
						AuthorID: e.Author,
						Stamp:    nextLamportTS(),
					}
					if err := e.applyOp(op); err != nil {
						return
					}
				}
				i++
			}
		}
	}
	// Anything past that first run — an embed, a second styled run — moves
	// across whole, as a remove + insert pair so both halves are undoable.
	for ; i < len(kids); i++ {
		kid := kids[i]
		rm := &OpRemoveNode{NodeID: kid.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}
		if err := e.applyOp(rm); err != nil {
			return
		}
		ins := &OpInsertNode{
			ParentID: dst.NodeID(),
			Index:    len(dst.Children()),
			Inserted: kid,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(ins); err != nil {
			return
		}
	}
	_ = e.applyOp(&OpRemoveNode{NodeID: src.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
}

// pruneEmptyContainers removes block containers left with no children at all —
// a list item whose paragraph was deleted, then the list that item belonged to.
// Empty PARAGRAPHS are deliberately kept: a blank line is content.
func (e *Editor) pruneEmptyContainers() {
	for range 16 {
		victim := ""
		walkNodes(e.Doc, func(n Node) bool {
			if victim != "" {
				return false
			}
			if n != e.Doc && isContainerBlock(n) && len(n.Children()) == 0 {
				victim = n.NodeID()
				return false
			}
			return true
		})
		if victim == "" {
			return
		}
		op := &OpRemoveNode{NodeID: victim, AuthorID: e.Author, Stamp: nextLamportTS()}
		if err := e.applyOp(op); err != nil {
			return
		}
	}
}

// isContainerBlock reports whether n holds other blocks rather than inline
// content, and is therefore meaningless once empty.
func isContainerBlock(n Node) bool {
	switch n.(type) {
	case *ListNode, *ListItemNode, *ContainerNode:
		return true
	}
	return false
}
