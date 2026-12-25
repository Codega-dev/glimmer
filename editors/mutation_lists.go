package editors

// ToggleHeader sets the header level of the block containing the caret.
// Passing the level that's already active clears the header.
func (e *Editor) ToggleHeader(level int) {
	if !e.effectiveEditable() {
		return
	}
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil || block == e.Doc {
		return
	}
	current, _ := block.Attr("headerLevel").(int)
	target := level
	if current == level {
		target = 0
	}
	op := &OpSetAttr{
		NodeID:   block.NodeID(),
		Key:      "headerLevel",
		Value:    target,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	_ = e.applyOp(op)
}

// SetHeaderLevel sets the caret block's headerLevel attr to level (0
// clears the heading). Unlike ToggleHeader, calling SetHeaderLevel with
// the current level is a no-op rather than a toggle — used by the
// toolbar's heading-level dropdown where the menu choice is the target,
// not a toggle.
func (e *Editor) SetHeaderLevel(level int) {
	if !e.effectiveEditable() {
		return
	}
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil || block == e.Doc {
		return
	}
	current, _ := block.Attr("headerLevel").(int)
	if current == level {
		return
	}
	_ = e.applyOp(&OpSetAttr{
		NodeID:   block.NodeID(),
		Key:      "headerLevel",
		Value:    level,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
}

// toggleTaskItem flips a task list item's checkbox state via OpSetAttr, so
// the toggle is undoable and broadcast to collaborators like any other edit.
// Returns false for a non-task item (no "task" attr). Shared by the Space-at-
// start gesture and the click-on-box handler so both mutate identically.
func (e *Editor) toggleTaskItem(item *ListItemNode) bool {
	var next string
	switch item.Task() {
	case "unchecked":
		next = "checked"
	case "checked":
		next = "unchecked"
	default:
		return false
	}
	_ = e.applyOp(&OpSetAttr{NodeID: item.NodeID(), Key: "task", Value: next, AuthorID: e.Author, Stamp: nextLamportTS()})
	return true
}

// toggleCheckboxAtCaret flips the "checked" attr on the checkbox embed
// that introduces the caret's block, when the caret sits at offset 0
// of the text leaf immediately after the embed. Returns true when it
// handled the action. Hooked from OnTextInput so Space at the start
// of a checkbox line toggles the box (Notion / Bear behavior) rather
// than inserting a literal space.
func (e *Editor) toggleCheckboxAtCaret() bool {
	if !e.effectiveEditable() {
		return false
	}
	if e.Selection.Focus.Offset != 0 {
		return false
	}
	// Task list item (GFM "- [ ]" / "- [x]" → a ListItemNode carrying a
	// "task" attr): Space at the start of its text toggles checked state.
	if _, item, _, _ := e.listItemContext(e.Selection.Focus); item != nil {
		if e.toggleTaskItem(item) {
			return true
		}
	}
	// Legacy standalone checkbox embed (toolbar-inserted, not a list item).
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil {
		return false
	}
	var embed *EmbedNode
	for _, ch := range block.Children() {
		if !ch.IsLeaf() {
			continue
		}
		if eb, ok := ch.(*EmbedNode); ok && eb.Kind() == "checkbox" {
			embed = eb
		}
		break
	}
	if embed == nil {
		return false
	}
	checked, _ := embed.Attr("checked").(bool)
	_ = e.SetEmbedAttr(embed.NodeID(), "checked", !checked)
	return true
}

// exitEmptyListItem detects "Enter pressed inside an empty list item"
// and, in that case, demotes the block to a plain paragraph instead of
// continuing the list. Returns true when it handled the event. Mirrors
// the de-facto behavior in Notion / Google Docs / Typora: a user
// presses Enter on an empty bullet to escape the list, not to insert a
// second empty bullet they then need a Backspace to clean up.
//
// "Empty" means the block has a list attr (bullet, ordered, or a
// leading checkbox embed for "- [ ] ") and the only text content is
// the empty string. A checkbox item with no text counts as empty even
// though its leaf list isn't empty — the checkbox embed is structural,
// not content.
func (e *Editor) exitEmptyListItem(p Position) bool {
	if !e.effectiveEditable() {
		return false
	}
	list, item, idx, block := e.listItemContext(p)
	if list == nil || item == nil || idx < 0 {
		return false
	}
	if !blockIsEmpty(block) {
		return false
	}
	// Only the item's sole (empty) block — a multi-block item with an
	// empty trailing paragraph shouldn't collapse the whole item.
	if len(item.Children()) != 1 {
		return false
	}
	e.exitListItem(list, item, idx)
	return true
}

// demoteBlockAtCaret strips the heading or list attribute from the
// block containing p, turning it back into a plain paragraph. Returns
// true if it actually changed something. Used by Backspace at offset 0:
// the first press demotes the block, a second press then joins with
// the previous block. Heading takes precedence over list (a heading
// can't also be a list item).
func (e *Editor) demoteBlockAtCaret(p Position) bool {
	if !e.effectiveEditable() {
		return false
	}
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil || block == e.Doc {
		return false
	}
	if hl, _ := block.Attr("headerLevel").(int); hl > 0 {
		// Step down one level at a time (## → # → paragraph) so the
		// user can dial the heading down without losing it in one
		// press. Matches Notion / Bear; Google Docs jumps straight
		// to paragraph but that's the minority behavior.
		_ = e.applyOp(&OpSetAttr{
			NodeID:   block.NodeID(),
			Key:      "headerLevel",
			Value:    hl - 1,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		return true
	}
	// List item: Backspace at the start unwraps it to a plain paragraph
	// (splitting the list around it), the standard "outdent off the list"
	// gesture.
	if list, item, idx, _ := e.listItemContext(p); list != nil && item != nil && idx >= 0 {
		e.unwrapListItem(list, item, idx)
		return true
	}
	return false
}

// ToggleListType turns the caret's block into a list of the given kind
// ("bullet" / "ordered"), or — when the block is already a list item of
// that kind — unwraps it back to a plain paragraph. Toggling to the
// other kind re-wraps. Operates on the ListNode model.
func (e *Editor) ToggleListType(kind string) {
	if !e.effectiveEditable() {
		return
	}
	p := e.Selection.Focus
	list, item, idx, _ := e.listItemContext(p)
	ordered := kind == "ordered"
	if list != nil && item != nil && idx >= 0 {
		if list.Ordered() == ordered {
			// Same kind → toggle off (unwrap to paragraph).
			e.unwrapListItem(list, item, idx)
			return
		}
		// Different kind → flip the whole list's ordering.
		_ = e.applyOp(&OpSetAttr{
			NodeID:   list.NodeID(),
			Key:      "ordered",
			Value:    ordered,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		return
	}
	e.wrapBlockInList(p, ordered, "")
}
