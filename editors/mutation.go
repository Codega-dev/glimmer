package editors

// applyOp is the central plumbing every mutation primitive funnels through.
// It captures the inverse, applies, records on history, and triggers the
// editor's invalidation paths (layout cache + validation debounce).
// opAllowsTypingRunCoalesce reports whether op's inverse can merge into
// the previous undo entry. True only for an OpInsertText that adds one
// or more non-whitespace runes — the classic "typing run" case. Any
// other op (whitespace insert, structural mutation, attr change)
// breaks the run, so the next Ctrl+Z stops at the boundary. This
// mirrors VS Code / browser contenteditable: a space or punctuation
// while typing carves the run into independently-undoable steps.
func opAllowsTypingRunCoalesce(op Op) bool {
	// A key edit (not a removal) joins a run of edits to the same key;
	// History decides by comparing the keys, so a body edit between two
	// title edits still splits them.
	if m, ok := op.(*OpSetMeta); ok {
		return !m.Remove
	}
	if b, ok := op.(*OpSetMetaBlock); ok {
		return b.typing
	}
	ins, ok := op.(*OpInsertText)
	if !ok {
		return false
	}
	for _, r := range ins.Text {
		if r == ' ' || r == '\t' || r == '\n' {
			return false
		}
	}
	return true
}

func (e *Editor) applyOp(op Op) error {
	inverse := op.Inverse(e.Doc)
	watch := e.watchMetaFor(undoGroup{op})
	if err := e.OpLog.Apply(op); err != nil {
		return err
	}
	if l, ok := e.OpLog.(*MergeOpLog); ok {
		l.noted(inverse)
		if e.undoGroupDepth == 0 && opAllowsTypingRunCoalesce(op) {
			e.History.refreshTop(e.Author, l)
		}
	}
	if e.undoGroupDepth > 0 {
		// Inside a transaction: accumulate the inverse in forward-apply
		// order. The whole batch becomes one undo entry at endUndoGroup,
		// so the gesture undoes in a single Ctrl+Z.
		e.pendingUndoGroup = append(e.pendingUndoGroup, inverse)
	} else if opAllowsTypingRunCoalesce(op) {
		e.History.Push(e.Author, inverse)
	} else {
		e.History.PushBreak(e.Author, inverse)
	}
	e.refreshAfterMutation()
	e.publishMetaIfChanged(watch)
	return nil
}

// refreshAfterMutation runs the editor's post-mutation invalidation:
// layout cache, embed renderers, validation generation, change and dirty
// publishers. applyOp calls it for local ops; the remote drain calls it
// once per batch for transport-applied work.
func (e *Editor) refreshAfterMutation() {
	e.invalidateLayout()
	e.syncEmbedRenderers()
	// Bump the validation generation so any in-flight worker result tagged
	// with the previous gen is discarded when it arrives.
	e.validateGen++
	e.framesSinceEdit = 0
	// Diagnostics computed against the pre-edit doc may now reference
	// nodes that no longer exist; clear them and let the next worker run
	// repopulate. Minimizes the window for stale fixes (footgun #15).
	// The hover popup describes the old doc too, so it goes with them.
	e.Diagnostics = nil
	e.dismissHover()
	e.changed.Publish(e.Source())
	// Halfway through a gesture the document can look saved, or not, for a
	// moment; only where it ends counts.
	if e.undoGroupDepth == 0 {
		e.publishDirty()
	}
}

// publishDirty announces IsDirty when it has moved.
func (e *Editor) publishDirty() {
	if d := e.IsDirty(); d != e.lastDirty {
		e.lastDirty = d
		e.dirtyChanged.Publish(d)
	}
}

// InsertText inserts text at p. Splits the leaf if p falls in the middle of
// a leaf with multiple-rune attrs (rich-text); for plain text the leaf
// holds a single run so we just OpInsertText.
func (e *Editor) InsertText(p Position, text string) {
	if !e.effectiveEditable() || text == "" || p.NodeID == "" {
		return
	}
	// The caret can rest on an atomic block-level embed — e.g. a click in
	// the empty space below a trailing table, which resolves to the embed
	// node itself. Text can't go into the embed, so redirect into an
	// adjacent paragraph, creating one when none exists.
	if eb, ok := FindNode(e.Doc, p.NodeID).(*EmbedNode); ok {
		if block := BlockOf(e.Doc, eb.NodeID()); block != nil && block != e.Doc &&
			len(block.Children()) == 1 {
			edge := EmbedEdgeTop
			if p.Offset >= eb.RuneCount() {
				edge = EmbedEdgeBottom
			}
			e.placeCaretAdjacentToEmbed(eb.NodeID(), edge)
			p = e.Selection.Focus
		}
	}
	// An inline embed or hard break has no text of its own, so a position
	// naming one is the gap beside it: offset 0 is before the leaf, offset 1
	// after it. When that side has no text run yet, create an empty one in
	// the same undo group as the insert so the net effect is still one step.
	grouped := false
	defer func() {
		if grouped {
			e.endUndoGroup()
		}
	}()
	if leaf := FindNode(e.Doc, p.NodeID); leaf != nil && isAtomicInlineLeaf(leaf) {
		before := p.Offset <= 0
		if pos, ok := adjacentTextRunPos(e.Doc, leaf, before); ok {
			p = pos
		} else {
			e.beginUndoGroup()
			grouped = true
			if pos, ok := e.insertEmptyTextRunBeside(leaf.NodeID(), before, true); ok {
				p = pos
			}
		}
	}
	if marks := e.takeStoredMarks(p); len(marks) > 0 {
		e.insertTextWithMarks(p, text, marks)
		return
	}
	// Suggesting mode records the insertion, in the same undo step: undoing
	// only the mark would leave the text in the document for good. Typing on
	// in a pending run needs no new mark, and coalesces as any typing does.
	if leaf := FindNode(e.Doc, p.NodeID); !grouped && e.suggesting(p) && leaf != nil && suggestKind(leaf) != suggestIns {
		e.beginUndoGroup()
		grouped = true
	}
	op := &OpInsertText{
		NodeID:   p.NodeID,
		Offset:   p.Offset,
		Text:     text,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	if err := e.applyOp(op); err != nil {
		return
	}
	// The stamp retires leaf IDs, so the caret re-anchors to its mapped
	// end rather than the pre-split position.
	if e.suggesting(p) {
		_, end := e.stampSuggestionRange(Range{
			Anchor: Position{NodeID: p.NodeID, Offset: p.Offset},
			Focus:  Position{NodeID: p.NodeID, Offset: p.Offset + len([]rune(text))},
		}, suggestIns)
		e.Selection = Range{Anchor: end, Focus: end}
		return
	}
	// Advance caret past the inserted text.
	e.Selection = Range{
		Anchor: Position{NodeID: p.NodeID, Offset: p.Offset + len([]rune(text))},
		Focus:  Position{NodeID: p.NodeID, Offset: p.Offset + len([]rune(text))},
	}
}

// adjacentTextRunPos maps the gap before or after an atomic inline leaf to the
// text-run position on that side. Only a directly adjacent text run counts:
// another atomic leaf or the block edge means the side has no run to hold text.
func adjacentTextRunPos(doc Node, leaf Node, before bool) (Position, bool) {
	parent, idx := FindParent(doc, leaf.NodeID())
	if parent == nil {
		return Position{}, false
	}
	kids := parent.Children()
	sib := idx + 1
	if before {
		sib = idx - 1
	}
	if sib < 0 || sib >= len(kids) {
		return Position{}, false
	}
	run, ok := kids[sib].(*TextRunNode)
	if !ok {
		return Position{}, false
	}
	if before {
		return Position{NodeID: run.NodeID(), Offset: run.RuneCount()}, true
	}
	return Position{NodeID: run.NodeID(), Offset: 0}, true
}

// insertEmptyTextRunBeside inserts an empty text run directly before or after
// leafID. A new run can otherwise start without the marks of the prose it
// joins, so callers that are inserting text copy the nearest run's attrs. The
// caller holds the undo group that makes the creation part of the gesture.
func (e *Editor) insertEmptyTextRunBeside(leafID string, before, copyAttrs bool) (Position, bool) {
	parent, idx := FindParent(e.Doc, leafID)
	if parent == nil {
		return Position{}, false
	}
	run := NewTextRunNode("")
	if copyAttrs {
		if nearest := nearestTextRunInBlock(parent, idx, before); nearest != nil {
			for k, v := range nearest.Attrs() {
				run.SetAttr(k, v)
			}
		}
	}
	insertIdx := idx
	if !before {
		insertIdx = idx + 1
	}
	op := &OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    insertIdx,
		Inserted: run,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	if err := e.applyOp(op); err != nil {
		return Position{}, false
	}
	return Position{NodeID: run.NodeID(), Offset: 0}, true
}

// nearestTextRunInBlock finds the text run nearest idx in the block, searching
// the side we are inserting on first so the new run inherits the marks of the
// prose it touches.
func nearestTextRunInBlock(parent Node, idx int, preferBefore bool) Node {
	kids := parent.Children()
	first, second := -1, 1
	if !preferBefore {
		first, second = 1, -1
	}
	for _, step := range [2]int{first, second} {
		for i := idx + step; i >= 0 && i < len(kids); i += step {
			ch := kids[i]
			if !ch.IsLeaf() {
				return nil
			}
			if isTextRun(ch) {
				return ch
			}
		}
	}
	return nil
}

// insertTextWithMarks inserts text at p so that the new characters
// carry the given marks even when they differ from the caret leaf's
// attrs. Splits the leaf into a left fragment, a new run carrying the
// merged attrs, and a right fragment; the empty-leaf shortcut just
// sets the marks on the leaf and falls back to the plain OpInsertText
// path. Caller has already taken (cleared) the stored marks.
func (e *Editor) insertTextWithMarks(p Position, text string, marks map[string]bool) {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return
	}
	// Suggesting mode folds provenance into every constructed run, so
	// formatted typing stays a suggestion too. One timestamp per gesture.
	// Inside a pending insertion the new run is part of it.
	var suggest map[string]any
	if e.suggesting(p) && suggestKind(leaf) != suggestIns {
		id := ""
		if p.Offset <= 0 {
			id = touchingID(e.suggestNeighbor(leaf, -1), suggestIns, e.Author)
		}
		if id == "" {
			id = newReviewID("s")
		}
		now := suggestNow()
		suggest = markAttrs([]suggestMark{{Kind: suggestIns, ID: id, By: e.Author, At: now, Updated: now}})
	}
	// Empty leaf — no splitting needed; stamp attrs in place and reuse
	// the normal insert path so coalescing and undo stay simple.
	if leaf.Text() == "" {
		for k, v := range marks {
			_ = e.applyOp(&OpSetAttr{
				NodeID:   leaf.NodeID(),
				Key:      k,
				Value:    v,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
		}
		for k, v := range suggest {
			if v == nil && leaf.Attr(k) == nil {
				continue
			}
			_ = e.applyOp(&OpSetAttr{
				NodeID:   leaf.NodeID(),
				Key:      k,
				Value:    v,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			})
		}
		e.InsertText(p, text)
		return
	}
	// Non-empty leaf — if the marks already match the leaf, plain
	// OpInsertText suffices (no split, preserves typing-run coalescing).
	differs := false
	for k, v := range marks {
		existing, _ := leaf.Attr(k).(bool)
		if existing != v {
			differs = true
			break
		}
	}
	if !differs {
		e.InsertText(p, text)
		return
	}
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return
	}
	runes := []rune(leaf.Text())
	a := p.Offset
	if a < 0 {
		a = 0
	}
	if a > len(runes) {
		a = len(runes)
	}
	leftText := string(runes[:a])
	rightText := string(runes[a:])

	makeRun := func(t string, override map[string]any) Node {
		n := &TextRunNode{BaseNode: BaseNode{id: nextNodeID(), leaf: true, text: t}}
		if leaf.Attrs() != nil {
			for k, v := range leaf.Attrs() {
				n.SetAttr(k, v)
			}
		}
		setAttrs(n, override)
		return n
	}

	// One step to undo, as in ApplyMark.
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   leaf.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return
	}
	insertAt := idx
	if leftText != "" {
		l := makeRun(leftText, nil)
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: l,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err == nil {
			insertAt++
		}
	}
	midMarks := map[string]any{}
	for k, v := range marks {
		midMarks[k] = v
	}
	for k, v := range suggest {
		midMarks[k] = v
	}
	mid := makeRun(text, midMarks)
	_ = e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    insertAt,
		Inserted: mid,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	insertAt++
	if rightText != "" {
		r := makeRun(rightText, nil)
		_ = e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: r,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	end := len([]rune(text))
	e.Selection = Range{
		Anchor: Position{NodeID: mid.NodeID(), Offset: end},
		Focus:  Position{NodeID: mid.NodeID(), Offset: end},
	}
}

// DeleteRange deletes the runes inside r. Intra-leaf ranges resolve to
// a single OpDeleteRange; cross-leaf ranges decompose into per-leaf
// trims, interior-block removes, and a final OpJoinNodes that fuses
// the remaining halves of the start and end blocks.
func (e *Editor) DeleteRange(r Range) {
	if !e.effectiveEditable() || r.IsCollapsed() {
		return
	}
	// Suggesting mode records deletions as marks instead of removing
	// text; accept/reject decides later. Structural removal never runs
	// here — interior blocks survive untouched. The caret re-anchors to
	// the mapped start (stamping retires leaf IDs).
	if e.Suggesting && !e.rangeInCodeBlock(r) {
		start := e.suggestDeletion(r)
		e.Selection = Range{Anchor: start, Focus: start}
		return
	}
	// A selection covering the entire document collapses it to one empty
	// paragraph rather than merging into whatever block it started in.
	if e.rangeCoversDocument(r) && !e.documentIsOnePlainParagraph() {
		e.clearDocument()
		return
	}
	// An endpoint naming an inline embed or hard break is the gap beside it:
	// offset 0 sits before the leaf, offset 1 after it. Replacing the endpoint
	// with the adjacent text run is also what makes the include/exclude rule
	// fall out: a start at offset 0 or an end at offset 1 spans the leaf, while
	// the other offsets put the endpoint past it. Creating a missing run stays
	// in the same undo group as the delete.
	grouped := false
	defer func() {
		if grouped {
			e.endUndoGroup()
		}
	}()
	rawStart, rawEnd := r.Start(e.Doc), r.End(e.Doc)
	normalizeEndpoint := func(p Position) Position {
		leaf := FindNode(e.Doc, p.NodeID)
		if leaf == nil || !isAtomicInlineLeaf(leaf) {
			return p
		}
		before := p.Offset <= 0
		if pos, ok := adjacentTextRunPos(e.Doc, leaf, before); ok {
			return pos
		}
		if !grouped {
			e.beginUndoGroup()
			grouped = true
		}
		if pos, ok := e.insertEmptyTextRunBeside(leaf.NodeID(), before, false); ok {
			return pos
		}
		return p
	}
	start := normalizeEndpoint(rawStart)
	end := normalizeEndpoint(rawEnd)
	r = Range{Anchor: start, Focus: end}
	if r.IsCollapsed() {
		// The endpoints named the same gap (for example a range that only
		// excluded the leaf between them); park the caret on the live run.
		e.Selection = collapsedSelection(start)
		return
	}
	if r.Anchor.NodeID == r.Focus.NodeID {
		op := &OpDeleteRange{
			Range:    r,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			return
		}
		start := r.Start(e.Doc)
		e.Selection = Range{Anchor: start, Focus: start}
		return
	}
	e.deleteRangeCrossLeaf(r)
}

// documentIsOnePlainParagraph reports whether the document is a single
// paragraph of ordinary text — no heading level, no list membership, no embeds.
// That shape is exactly what the intra-leaf replace and delete paths already
// handle, down to restoring the selection on undo, so a whole-document edit
// there is left alone; everything else routes through clearDocument.
func (e *Editor) documentIsOnePlainParagraph() bool {
	kids := e.Doc.Children()
	if len(kids) != 1 {
		return false
	}
	p, ok := kids[0].(*ParagraphNode)
	if !ok {
		return false
	}
	if lvl, _ := p.Attr("headerLevel").(int); lvl > 0 {
		return false
	}
	if lt, _ := p.Attr("listType").(string); lt != "" {
		return false
	}
	for _, ch := range p.Children() {
		if _, isRun := ch.(*TextRunNode); !isRun {
			return false
		}
	}
	return true
}

// rangeCoversDocument reports whether r spans the whole document, end to end.
func (e *Editor) rangeCoversDocument(r Range) bool {
	first, last := FirstPosition(e.Doc), LastPosition(e.Doc)
	if first.NodeID == "" || last.NodeID == "" {
		return false
	}
	return r.Start(e.Doc) == first && r.End(e.Doc) == last
}

// clearDocument replaces the whole document with one empty paragraph, as a
// single undoable step.
//
// This is what Ctrl+A followed by Backspace or a typed character does. Running
// the general delete instead would preserve the START block, leaving the user
// typing inside the heading or the bullet they had just selected away — and a
// document that is a single embed (a table) has no text range to delete at all,
// so it would survive being "deleted" entirely.
func (e *Editor) clearDocument() {
	e.beginUndoGroup()
	defer e.endUndoGroup()

	for len(e.Doc.Children()) > 0 {
		op := &OpRemoveNode{
			NodeID:   e.Doc.Children()[0].NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			break
		}
	}
	para := NewParagraphNode()
	para.AppendChild(NewTextRunNode(""))
	op := &OpInsertNode{
		ParentID: e.Doc.NodeID(),
		Index:    0,
		Inserted: para,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	if err := e.applyOp(op); err != nil {
		return
	}
	e.Selection = collapsedSelection(FirstPosition(e.Doc))
}

// deleteRangeWithinBlock handles a selection whose start and end leaves
// share a block — multiple text runs in a rich-text paragraph or a text
// run flanking an EmbedNode. Trims the start leaf's tail, removes every
// interior leaf (the embed in the markdown-image case), and trims the end
// leaf's head. Empty-after-trim leaves are left in place; callers that
// care can clean them up.
func (e *Editor) deleteRangeWithinBlock(start, end Position, block Node) {
	// Same reasoning as deleteRangeCrossLeaf: trimming two leaves and dropping
	// the runs between them is one gesture, so it is one undo entry.
	e.beginUndoGroup()
	defer e.endUndoGroup()

	// Collect interior leaves (between startLeaf and endLeaf, exclusive)
	// BEFORE mutating, so we reference them by stable NodeID.
	var interior []string
	removedHardBreak := false
	inSel := false
	for _, leaf := range LeavesInOrder(block) {
		if leaf.NodeID() == start.NodeID {
			inSel = true
			continue
		}
		if leaf.NodeID() == end.NodeID {
			break
		}
		if inSel {
			interior = append(interior, leaf.NodeID())
			if isHardBreak(leaf) {
				removedHardBreak = true
			}
		}
	}

	startLeaf := FindNode(e.Doc, start.NodeID)
	if startLeaf != nil {
		eol := startLeaf.RuneCount()
		if start.Offset < eol {
			op := &OpDeleteRange{
				Range: Range{
					Anchor: start,
					Focus:  Position{NodeID: start.NodeID, Offset: eol},
				},
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			}
			if err := e.applyOp(op); err != nil {
				return
			}
		}
	}
	if end.Offset > 0 {
		op := &OpDeleteRange{
			Range: Range{
				Anchor: Position{NodeID: end.NodeID, Offset: 0},
				Focus:  Position{NodeID: end.NodeID, Offset: end.Offset},
			},
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			return
		}
	}
	for _, id := range interior {
		op := &OpRemoveNode{
			NodeID:   id,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			return
		}
	}
	if removedHardBreak {
		e.tidyBlockAfterHardBreakRemoval(block.NodeID())
	}
	e.Selection = collapsedSelection(e.livePosition(start))
}

// tidyBlockAfterHardBreakRemoval restores the inline-leaf invariants in a
// block that just lost one or more hard breaks. Removing a break can leave two
// trimmed runs side by side empty, and dropping one of those empties can strip
// the run a remaining break relied on, so the empty runs go first and the
// breaks get missing runs back second. Every change is an op, keeping the
// cleanup inside the delete's undo group.
func (e *Editor) tidyBlockAfterHardBreakRemoval(blockID string) {
	for {
		block := FindNode(e.Doc, blockID)
		if block == nil {
			return
		}
		kids := block.Children()
		// Never remove the block's only leaf: an empty run is its caret host.
		if len(kids) <= 1 {
			break
		}
		victim := ""
		for i := 0; i+1 < len(kids); i++ {
			left, okLeft := kids[i].(*TextRunNode)
			right, okRight := kids[i+1].(*TextRunNode)
			if !okLeft || !okRight {
				continue
			}
			leftEmpty := left.RuneCount() == 0
			rightEmpty := right.RuneCount() == 0
			switch {
			case leftEmpty && rightEmpty:
				victim = right.NodeID()
			case leftEmpty:
				victim = left.NodeID()
			case rightEmpty:
				victim = right.NodeID()
			}
			if victim != "" {
				break
			}
		}
		if victim == "" {
			break
		}
		op := &OpRemoveNode{NodeID: victim, AuthorID: e.Author, Stamp: nextLamportTS()}
		if err := e.applyOp(op); err != nil {
			return
		}
	}
	for {
		block := FindNode(e.Doc, blockID)
		if block == nil {
			return
		}
		kids := block.Children()
		insertAt := -1
		for i, ch := range kids {
			if !isHardBreak(ch) {
				continue
			}
			if i == 0 || !isTextRun(kids[i-1]) {
				insertAt = i
				break
			}
			if i+1 >= len(kids) || !isTextRun(kids[i+1]) {
				insertAt = i + 1
				break
			}
		}
		if insertAt < 0 {
			return
		}
		op := &OpInsertNode{
			ParentID: blockID,
			Index:    insertAt,
			Inserted: NewTextRunNode(""),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			return
		}
	}
}

// deleteRangeCrossLeaf handles a selection that spans multiple leaves
// (paragraphs). Strategy:
//  1. Trim the start leaf from the start offset to its end.
//  2. Trim the end leaf from its start to the end offset.
//  3. Remove every interior block sitting between the start and
//     end blocks.
//  4. Join the (now-trimmed) end block back into the start block.
//
// Each step routes through applyOp so undo replays it inverse-by-inverse.
func (e *Editor) deleteRangeCrossLeaf(r Range) {
	// One gesture, one undo entry. The steps below emit several ops (trim the
	// start leaf, trim the end leaf, drop the blocks between, merge what is
	// left, prune the containers that emptied), and without a group each one
	// popped separately: reversing a single Backspace over three paragraphs
	// took four Ctrl+Z presses, and the three intermediate states were
	// half-deleted documents the user never typed.
	e.beginUndoGroup()
	defer e.endUndoGroup()

	start := r.Start(e.Doc)
	end := r.End(e.Doc)
	startBlock := BlockOf(e.Doc, start.NodeID)
	endBlock := BlockOf(e.Doc, end.NodeID)
	if startBlock == nil || endBlock == nil {
		return
	}
	if startBlock == endBlock {
		// Same block, different leaves — a rich-text paragraph with mixed
		// bold/normal runs, or a paragraph with an EmbedNode between two
		// text leaves.
		e.deleteRangeWithinBlock(start, end, startBlock)
		return
	}

	// The blocks strictly between the two, in document order. This walks the
	// TREE, not just the document's top-level children: the paragraph holding
	// a bullet's text sits two levels down (list > item > paragraph), so a
	// top-level scan matched neither end, collected no interior blocks, and
	// left the merge running on nodes that were not siblings. The document
	// came out mangled and the caret pointed at a node already removed.
	interior := blocksBetween(e.Doc, startBlock.NodeID(), endBlock.NodeID())

	// Step 1: trim trailing runes off the start leaf.
	if startLeaf := FindNode(e.Doc, start.NodeID); startLeaf != nil {
		if eol := startLeaf.RuneCount(); start.Offset < eol {
			op := &OpDeleteRange{
				Range: Range{
					Anchor: start,
					Focus:  Position{NodeID: start.NodeID, Offset: eol},
				},
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			}
			if err := e.applyOp(op); err != nil {
				return
			}
		}
	}

	// Step 2: trim leading runes off the end leaf.
	if end.Offset > 0 {
		op := &OpDeleteRange{
			Range: Range{
				Anchor: Position{NodeID: end.NodeID, Offset: 0},
				Focus:  Position{NodeID: end.NodeID, Offset: end.Offset},
			},
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(op); err != nil {
			return
		}
	}

	// Step 3: remove every block wholly inside the selection. Order does not
	// matter — each removal is independent, and a container left childless is
	// swept up by the prune below.
	for _, id := range interior {
		op := &OpRemoveNode{NodeID: id, AuthorID: e.Author, Stamp: nextLamportTS()}
		if err := e.applyOp(op); err != nil {
			return
		}
	}

	// Step 4: the surviving tail of the end block joins the start block, which
	// keeps its own kind — deleting from mid-paragraph into a bullet leaves a
	// paragraph, the way every editor merges INTO the block you started in.
	e.mergeBlockInto(startBlock, endBlock)

	// Step 5: a list item whose only paragraph just went away, and then the
	// list left holding no items, would otherwise serialize as stray markers.
	e.pruneEmptyContainers()

	// The caret lands where the deletion began. Re-resolve it: step 4 can
	// retire the node it names, and a caret pointing at a removed node makes
	// the next keystroke silently do nothing.
	e.Selection = collapsedSelection(e.livePosition(start))
}

// collapsedSelection is a zero-width selection at p.
func collapsedSelection(p Position) Range { return Range{Anchor: p, Focus: p} }

// livePosition returns p when its node is still in the document, and the
// nearest sane substitute when it is not: the document's last position, or its
// first when nothing is left.
func (e *Editor) livePosition(p Position) Position {
	if n := FindNode(e.Doc, p.NodeID); p.NodeID != "" && n != nil {
		if maxOff := n.RuneCount(); p.Offset > maxOff {
			p.Offset = maxOff
		}
		return p
	}
	if last := LastPosition(e.Doc); last.NodeID != "" {
		return last
	}
	return FirstPosition(e.Doc)
}

// blocksBetween returns, in document order, the IDs of the leaf-bearing blocks
// strictly between startID and endID. Blocks that only hold other blocks (a
// list, a list item, a container) are skipped here; pruneEmptyContainers takes
// them once their content is gone, which keeps this walk from removing an
// ancestor of either endpoint.
func blocksBetween(doc Node, startID, endID string) []string {
	var order []Node
	walkNodes(doc, func(n Node) bool {
		if n == doc {
			return true
		}
		if n.IsLeaf() {
			return false
		}
		if blockHasLeafChild(n) {
			order = append(order, n)
		}
		return true
	})

	startIdx, endIdx := -1, -1
	for i, n := range order {
		switch n.NodeID() {
		case startID:
			startIdx = i
		case endID:
			endIdx = i
		}
	}
	if startIdx < 0 || endIdx < 0 || endIdx <= startIdx+1 {
		return nil
	}
	out := make([]string, 0, endIdx-startIdx-1)
	for _, n := range order[startIdx+1 : endIdx] {
		out = append(out, n.NodeID())
	}
	return out
}

// ReplaceRange deletes the runes inside r and inserts newText at r's
// start in one undoable step. Intended for type-to-replace: a single
// Ctrl+Z reverts the whole gesture rather than just the insert half.
// Caller must ensure r is intra-leaf (Anchor.NodeID == Focus.NodeID).
func (e *Editor) ReplaceRange(r Range, newText string) {
	if !e.effectiveEditable() {
		return
	}
	// Suggesting mode records both halves: the replaced text stamps as a
	// suggested deletion, the new text inserts (and stamps itself as a
	// suggested insertion through InsertText below). One undo group. The
	// stamp retires leaf IDs, so insertion re-anchors to the mapped start.
	if e.Suggesting && !e.rangeInCodeBlock(r) {
		e.beginUndoGroup()
		defer e.endUndoGroup()
		e.InsertText(e.suggestDeletion(r), newText)
		return
	}
	// A replacement covering the whole document is the Ctrl+A-then-type
	// gesture. Clear to a single empty paragraph and insert into that, as one
	// undo entry: OpReplaceRange would keep the old block kind (typing over a
	// selected heading left the heading), and for a document that is a single
	// embed — a table — it does nothing at all, because an embed holds no text
	// to replace.
	if e.rangeCoversDocument(r) && !e.documentIsOnePlainParagraph() {
		e.beginUndoGroup()
		defer e.endUndoGroup()
		e.clearDocument()
		if newText != "" {
			e.InsertText(e.Selection.Focus, newText)
		}
		return
	}
	if r.Anchor.NodeID != r.Focus.NodeID {
		return
	}
	start := r.Anchor
	if r.Focus.Offset < start.Offset {
		start = r.Focus
	}
	op := &OpReplaceRange{
		Range:    r,
		NewText:  newText,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	if err := e.applyOp(op); err != nil {
		return
	}
	end := Position{NodeID: start.NodeID, Offset: start.Offset + len([]rune(newText))}
	e.Selection = Range{Anchor: end, Focus: end}
}

// ApplyMark sets the boolean mark on every leaf inside r, splitting leaves
// at the range boundaries when needed so the mark only covers the
// selected runes. A collapsed caret queues a stored mark for the next
// typed run (unchanged). A range whose ends name different leaves is
// applied across every leaf in between, in one undo group.
func (e *Editor) ApplyMark(r Range, mark string, value bool) {
	if !e.effectiveEditable() {
		return
	}
	if r.IsCollapsed() {
		leaf := FindNode(e.Doc, r.Focus.NodeID)
		if leaf == nil {
			return
		}
		leafVal, _ := leaf.Attr(mark).(bool)
		if e.storedMarks == nil {
			e.storedMarks = map[string]bool{}
		}
		if value == leafVal {
			delete(e.storedMarks, mark)
		} else {
			e.storedMarks[mark] = value
		}
		e.storedMarksAt = r.Focus
		return
	}
	if e.rangeInCodeBlock(r) {
		// A code block's text is one plain run by invariant; cutting it to
		// format a part would drop the rest from the saved source.
		return
	}
	if e.Suggesting {
		if !markRangeAlreadyHas(e.Doc, r, mark, value) {
			e.Selection = e.suggestMark(r, mark, value)
		}
		return
	}
	if r.Anchor.NodeID == r.Focus.NodeID {
		leaf := FindNode(e.Doc, r.Anchor.NodeID)
		if leaf == nil {
			return
		}
		parent, idx := FindParent(e.Doc, leaf.NodeID())
		if parent == nil {
			return
		}
		a, b := r.Anchor.Offset, r.Focus.Offset
		if a > b {
			a, b = b, a
		}
		runes := []rune(leaf.Text())
		if a < 0 {
			a = 0
		}
		if b > len(runes) {
			b = len(runes)
		}
		leftText := string(runes[:a])
		midText := string(runes[a:b])
		rightText := string(runes[b:])

		makeRun := func(text string, override map[string]bool) Node {
			n := &TextRunNode{BaseNode: BaseNode{id: nextNodeID(), leaf: true, text: text}}
			if leaf.Attrs() != nil {
				for k, v := range leaf.Attrs() {
					n.SetAttr(k, v)
				}
			}
			for k, v := range override {
				n.SetAttr(k, v)
			}
			return n
		}

		// One step to undo: half of it would leave a part of the text out.
		e.beginUndoGroup()
		defer e.endUndoGroup()
		removeOp := &OpRemoveNode{
			NodeID:   leaf.NodeID(),
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		if err := e.applyOp(removeOp); err != nil {
			return
		}
		insertAt := idx
		if leftText != "" {
			left := makeRun(leftText, nil)
			insOp := &OpInsertNode{
				ParentID: parent.NodeID(),
				Index:    insertAt,
				Inserted: left,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			}
			if err := e.applyOp(insOp); err == nil {
				insertAt++
			}
		}
		mid := makeRun(midText, map[string]bool{mark: value})
		insMid := &OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: mid,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}
		_ = e.applyOp(insMid)
		insertAt++
		if rightText != "" {
			right := makeRun(rightText, nil)
			insR := &OpInsertNode{
				ParentID: parent.NodeID(),
				Index:    insertAt,
				Inserted: right,
				AuthorID: e.Author,
				Stamp:    nextLamportTS(),
			}
			_ = e.applyOp(insR)
		}
		e.Selection = Range{
			Anchor: Position{NodeID: mid.NodeID(), Offset: 0},
			Focus:  Position{NodeID: mid.NodeID(), Offset: len([]rune(midText))},
		}
		return
	}

	if markRangeAlreadyHas(e.Doc, r, mark, value) {
		return
	}

	grouped := false
	ensureGroup := func() {
		if !grouped {
			e.beginUndoGroup()
			grouped = true
		}
	}
	defer func() {
		if grouped {
			e.endUndoGroup()
		}
	}()

	rawStart, rawEnd := r.Start(e.Doc), r.End(e.Doc)
	normalizeEndpoint := func(p Position) Position {
		leaf := FindNode(e.Doc, p.NodeID)
		if leaf == nil || !isAtomicInlineLeaf(leaf) {
			return p
		}
		before := p.Offset <= 0
		if pos, ok := adjacentTextRunPos(e.Doc, leaf, before); ok {
			return pos
		}
		ensureGroup()
		if pos, ok := e.insertEmptyTextRunBeside(leaf.NodeID(), before, false); ok {
			return pos
		}
		return p
	}
	start := normalizeEndpoint(rawStart)
	end := normalizeEndpoint(rawEnd)
	r = Range{Anchor: start, Focus: end}
	if r.IsCollapsed() {
		e.Selection = collapsedSelection(start)
		return
	}
	startPos := r.Start(e.Doc)
	endPos := r.End(e.Doc)

	isRawMark := mark == "bold" || mark == "italic" || mark == "strike"

	firstMarkedID := ""
	lastMarkedID := ""
	lastMarkedLen := 0
	recordMarked := func(id string, n int) {
		if firstMarkedID == "" {
			firstMarkedID = id
		}
		lastMarkedID = id
		lastMarkedLen = n
	}

	inRange := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		id := leaf.NodeID()
		isStart := id == startPos.NodeID
		isEnd := id == endPos.NodeID
		if isStart {
			inRange = true
		}

		var a, b int
		hasRange := false
		if _, ok := leaf.(*TextRunNode); ok {
			n := leaf.RuneCount()
			if isStart && isEnd {
				a, b = startPos.Offset, endPos.Offset
				if a > b {
					a, b = b, a
				}
				hasRange = true
			} else if isStart {
				a, b = startPos.Offset, n
				hasRange = true
			} else if isEnd {
				a, b = 0, endPos.Offset
				hasRange = true
			} else if inRange {
				a, b = 0, n
				hasRange = true
			}
		} else if emb, ok := leaf.(*EmbedNode); ok && emb.Kind() == "raw" {
			n := emb.RuneCount()
			if isStart && isEnd {
				a, b = startPos.Offset, endPos.Offset
				if a > b {
					a, b = b, a
				}
				hasRange = true
			} else if isStart {
				a, b = startPos.Offset, n
				hasRange = true
			} else if isEnd {
				a, b = 0, endPos.Offset
				hasRange = true
			} else if inRange {
				a, b = 0, n
				hasRange = true
			}
		}

		if hasRange {
			n := leaf.RuneCount()
			if a < 0 {
				a = 0
			}
			if b > n {
				b = n
			}
			if b > a {
				if tr, ok := leaf.(*TextRunNode); ok {
					if isStart || isEnd {
						runes := []rune(tr.Text())
						leftText := string(runes[:a])
						midText := string(runes[a:b])
						rightText := string(runes[b:])
						if midText != "" {
							parent, idx := FindParent(e.Doc, tr.NodeID())
							if parent != nil {
								ensureGroup()
								removeOp := &OpRemoveNode{
									NodeID:   tr.NodeID(),
									AuthorID: e.Author,
									Stamp:    nextLamportTS(),
								}
								if err := e.applyOp(removeOp); err == nil {
									insertAt := idx
									if leftText != "" {
										left := makeTextRun(leftText, tr)
										ins := &OpInsertNode{
											ParentID: parent.NodeID(),
											Index:    insertAt,
											Inserted: left,
											AuthorID: e.Author,
											Stamp:    nextLamportTS(),
										}
										if err := e.applyOp(ins); err == nil {
											insertAt++
										}
									}
									mid := makeTextRun(midText, tr)
									mid.SetAttr(mark, value)
									insMid := &OpInsertNode{
										ParentID: parent.NodeID(),
										Index:    insertAt,
										Inserted: mid,
										AuthorID: e.Author,
										Stamp:    nextLamportTS(),
									}
									if err := e.applyOp(insMid); err == nil {
										insertAt++
									}
									recordMarked(mid.NodeID(), len([]rune(midText)))
									if rightText != "" {
										right := makeTextRun(rightText, tr)
										insR := &OpInsertNode{
											ParentID: parent.NodeID(),
											Index:    insertAt,
											Inserted: right,
											AuthorID: e.Author,
											Stamp:    nextLamportTS(),
										}
										_ = e.applyOp(insR)
									}
								}
							}
						}
					} else {
						ensureGroup()
						_ = e.applyOp(&OpSetAttr{
							NodeID:   tr.NodeID(),
							Key:      mark,
							Value:    value,
							AuthorID: e.Author,
							Stamp:    nextLamportTS(),
						})
						recordMarked(tr.NodeID(), tr.RuneCount())
					}
				} else if emb, ok := leaf.(*EmbedNode); ok && emb.Kind() == "raw" && isRawMark {
					ensureGroup()
					_ = e.applyOp(&OpSetAttr{
						NodeID:   emb.NodeID(),
						Key:      mark,
						Value:    value,
						AuthorID: e.Author,
						Stamp:    nextLamportTS(),
					})
				}
			}
		}

		if isEnd {
			break
		}
	}

	if firstMarkedID != "" {
		e.Selection = Range{
			Anchor: Position{NodeID: firstMarkedID, Offset: 0},
			Focus:  Position{NodeID: lastMarkedID, Offset: lastMarkedLen},
		}
	} else {
		e.Selection = Range{Anchor: startPos, Focus: startPos}
	}
}

func makeTextRun(text string, src *TextRunNode) Node {
	n := &TextRunNode{BaseNode: BaseNode{id: nextNodeID(), leaf: true, text: text}}
	if src.Attrs() != nil {
		for k, v := range src.Attrs() {
			n.SetAttr(k, v)
		}
	}
	return n
}

func markRangeAlreadyHas(doc Node, r Range, mark string, value bool) bool {
	start := r.Start(doc)
	end := r.End(doc)
	inRange := false
	isRawMark := mark == "bold" || mark == "italic" || mark == "strike"
	for _, leaf := range LeavesInOrder(doc) {
		id := leaf.NodeID()
		isStart := id == start.NodeID
		isEnd := id == end.NodeID
		if isStart {
			inRange = true
		}
		var a, b int
		hasRange := false
		if isTextRun(leaf) {
			n := leaf.RuneCount()
			if isStart && isEnd {
				a, b = start.Offset, end.Offset
				if a > b {
					a, b = b, a
				}
				hasRange = true
			} else if isStart {
				a, b = start.Offset, n
				hasRange = true
			} else if isEnd {
				a, b = 0, end.Offset
				hasRange = true
			} else if inRange {
				a, b = 0, n
				hasRange = true
			}
		} else if emb, ok := leaf.(*EmbedNode); ok && emb.Kind() == "raw" && isRawMark {
			n := emb.RuneCount()
			if isStart && isEnd {
				a, b = start.Offset, end.Offset
				if a > b {
					a, b = b, a
				}
				hasRange = true
			} else if isStart {
				a, b = start.Offset, n
				hasRange = true
			} else if isEnd {
				a, b = 0, end.Offset
				hasRange = true
			} else if inRange {
				a, b = 0, n
				hasRange = true
			}
		}
		if hasRange {
			n := leaf.RuneCount()
			if a < 0 {
				a = 0
			}
			if b > n {
				b = n
			}
			if b > a {
				if isTextRun(leaf) {
					if leaf.RuneCount() > 0 {
						v, _ := leaf.Attr(mark).(bool)
						if v != value {
							return false
						}
					}
				} else {
					v, _ := leaf.Attr(mark).(bool)
					if v != value {
						return false
					}
				}
			}
		}
		if isEnd {
			break
		}
	}
	return true
}

// ToggleMark flips the boolean mark on the current selection (or the
// caret leaf if collapsed).
func (e *Editor) ToggleMark(mark string) {
	current := e.effectiveMarkAtCaret(mark)
	e.ApplyMark(e.Selection, mark, !current)
}

// ApplyStringAttr sets a string attribute on all leaves within the
// current selection. A collapsed caret is a no-op — select text first.
// Used for font-family assignment; not suitable for marks the user applies
// character-by-character (use ApplyMark for those).
func (e *Editor) ApplyStringAttr(key, value string) {
	if !e.effectiveEditable() || e.Selection.IsCollapsed() {
		return
	}
	r := e.Selection
	from, to := r.Anchor, r.Focus
	if from.NodeID == to.NodeID {
		leaf := FindNode(e.Doc, from.NodeID)
		if leaf == nil {
			return
		}
		e.applyOp(&OpSetAttr{NodeID: leaf.NodeID(), Key: key, Value: value})
		return
	}
	// Multi-leaf: apply to every leaf in document order between from and to.
	inRange := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		id := leaf.NodeID()
		if id == from.NodeID || id == to.NodeID {
			e.applyOp(&OpSetAttr{NodeID: id, Key: key, Value: value})
			inRange = !inRange
			continue
		}
		if inRange {
			e.applyOp(&OpSetAttr{NodeID: id, Key: key, Value: value})
		}
	}
}

// SetFontFamily applies family to the selected text. A no-op when nothing
// is selected; the caller should inform the user to select text first.
func (e *Editor) SetFontFamily(family string) {
	e.ApplyStringAttr("fontFamily", family)
}

// effectiveMarkAtCaret returns the mark state that the next typed
// character would carry: any stored override at the current caret
// position wins, otherwise the caret leaf's attr value. Used by
// ToggleMark so a second Ctrl+B at the same spot toggles the queued
// override off rather than re-reading the (unchanged) leaf attr.
func (e *Editor) effectiveMarkAtCaret(mark string) bool {
	if e.Selection.IsCollapsed() && e.storedMarksAt == e.Selection.Focus {
		if v, ok := e.storedMarks[mark]; ok {
			return v
		}
	}
	if leaf := FindNode(e.Doc, e.Selection.Focus.NodeID); leaf != nil {
		v, _ := leaf.Attr(mark).(bool)
		return v
	}
	return false
}

// takeStoredMarks returns the stored marks if they were queued at p,
// then clears them. A position mismatch (caret moved between toggle
// and type) discards the marks as stale.
func (e *Editor) takeStoredMarks(p Position) map[string]bool {
	if len(e.storedMarks) == 0 {
		return nil
	}
	if e.storedMarksAt != p {
		e.storedMarks = nil
		return nil
	}
	m := e.storedMarks
	e.storedMarks = nil
	return m
}

// beginUndoGroup opens an undo transaction: every op applied until the
// matching endUndoGroup accumulates into one undo entry, so a compound
// gesture (paste, multi-block edit) reverts in a single Ctrl+Z. Nesting
// is reference-counted — only the outermost endUndoGroup commits.
func (e *Editor) beginUndoGroup() { e.undoGroupDepth++ }

// endUndoGroup closes the transaction opened by beginUndoGroup and, at
// depth 0, commits the accumulated inverses as one undo entry.
func (e *Editor) endUndoGroup() {
	if e.undoGroupDepth == 0 {
		return
	}
	e.undoGroupDepth--
	if e.undoGroupDepth > 0 {
		return
	}
	group := e.pendingUndoGroup
	e.pendingUndoGroup = nil
	e.History.PushGroup(e.Author, group)
	if len(group) > 0 {
		e.publishDirty()
	}
}

// applyOpGroup applies an undo group's inverse ops to the doc and returns
// the produced inverses (the opposite group) so undo↔redo round-trips.
//
// A group is stored in forward-apply order [i1,i2,…]; to undo a gesture
// its inverses must run in REVERSE (i_last first). Each application
// captures its own inverse at the correct intermediate doc state — which
// is why grouping accumulates real per-op inverses rather than trying to
// invert the whole batch up front. Returns the produced inverses in
// application order, which is exactly the forward-apply order of the
// opposite group (so it can be stored and replayed symmetrically). The
// op last applied is returned for caret snapping.
//
// Beside other people the inverses are first put in terms of the document as it
// stands now. A group that would take out what somebody else has written since is
// not applied at all: half of it would leave the text twice, or not at all.
func (e *Editor) applyOpGroup(group undoGroup) (produced undoGroup, lastApplied Op) {
	l, shared := e.OpLog.(*MergeOpLog)
	if shared && l.losesWork(group) {
		return nil, nil
	}
	apply := func(op Op) {
		inv := op.Inverse(e.Doc)
		if err := e.OpLog.Apply(op); err != nil {
			return
		}
		if shared {
			l.noted(inv)
		}
		produced = append(produced, inv)
		lastApplied = op
	}
	var had []ReviewSuggestion
	if e.synced.gen > 0 && hasSuggestions(e.Doc) {
		had = newExtractor(e.Doc, Review{}).items
	}
	rerouted := false
	for i := len(group) - 1; i >= 0; i-- {
		ops := e.routed(group[i])
		rerouted = rerouted || len(ops) != 1 || ops[0] != group[i]
		for _, op := range ops {
			if !shared {
				apply(op)
				continue
			}
			for _, now := range l.current(op) {
				apply(now)
			}
		}
	}
	if rerouted && len(had) > 0 {
		e.beginUndoGroup()
		e.keepSynced(had)
		produced = append(produced, e.pendingUndoGroup...)
		e.pendingUndoGroup = nil
		e.endUndoGroup()
	}
	return produced, lastApplied
}

// Undo pops the local author's most recent undo group and applies it.
// The inverses go through OpLog like any other mutation, so collab
// peers see the undo as regular Ops.
//
// Reports whether anything was undone, so the Ctrl+Z binding can decline the
// key on an empty history and let it bubble to the host's own undo (matching
// requestSave's contract — see the Ctrl+S binding).
func (e *Editor) Undo() bool {
	// AccessRead gates Undo, but SetEditable(false) does not: this is the
	// only gate Undo has, and it must stay access-only so the setter keeps
	// its previous behaviour exactly.
	if e.accessLocked() {
		return false
	}
	group := e.History.PopUndo(e.Author)
	if group == nil {
		return false
	}
	before := e.watchMetaFor(group)
	if len(group) > 0 && e.incomingAnchor != nil && group[0] == e.incomingAnchor {
		// Undoing a merge takes its front-matter clashes with it.
		e.metaClashes, e.incomingAnchor = nil, nil
	}
	redoGroup, last := e.applyOpGroup(group)
	e.History.PushRedo(e.Author, redoGroup)
	e.refreshAfterMutation()
	e.publishMetaIfChanged(before)
	if last != nil {
		e.snapCaretToOpEffect(last)
	}
	return true
}

// Redo replays the most recently undone group. Reports whether anything was
// redone; see Undo.
func (e *Editor) Redo() bool {
	// Access-only, like Undo: SetEditable(false) does not gate Redo.
	if e.accessLocked() {
		return false
	}
	group := e.History.PopRedo(e.Author)
	if group == nil {
		return false
	}
	before := e.watchMetaFor(group)
	undoGroup, last := e.applyOpGroup(group)
	e.History.PushUndoPreserveRedo(e.Author, undoGroup)
	e.refreshAfterMutation()
	e.publishMetaIfChanged(before)
	if last != nil {
		e.snapCaretToOpEffect(last)
	}
	return true
}

// snapCaretToOpEffect parks the caret at the natural landing spot for
// the just-applied op so undo/redo doesn't leave the cursor stranded
// at a stale offset. Without this, typing `abc` then Ctrl+Z empties
// the leaf but leaves the caret at offset 3 — invisible until the
// next keystroke clamps it. Best-effort: for ops the harness doesn't
// know how to land precisely, the caret stays put and the next paint
// clamps to a valid offset.
func (e *Editor) snapCaretToOpEffect(op Op) {
	switch o := op.(type) {
	case *OpDeleteRange:
		// Delete leaves the caret at the range's start.
		e.Selection = Range{Anchor: o.Range.Anchor, Focus: o.Range.Anchor}
	case *OpInsertText:
		// Insert leaves the caret at the end of the inserted text.
		end := Position{NodeID: o.NodeID, Offset: o.Offset + len([]rune(o.Text))}
		e.Selection = Range{Anchor: end, Focus: end}
	case *OpReplaceRange:
		// Replace: select the NewText that just landed. For an undo
		// applying the captured "inverse" OpReplaceRange, that means
		// re-selecting the originally-deleted text — exactly what
		// Notion / Docs / VS Code do on Ctrl+Z over a type-to-replace.
		// For redo, it selects the typed character. The range is
		// always [Range.start, Range.start + len(NewText)] in the
		// post-apply leaf coords.
		start := o.Range.Anchor
		if o.Range.Focus.Offset < start.Offset {
			start = o.Range.Focus
		}
		end := Position{NodeID: start.NodeID, Offset: start.Offset + len([]rune(o.NewText))}
		e.Selection = Range{Anchor: start, Focus: end}
	}
	e.clampSelectionToDoc()
}

// clampSelectionToDoc forces both endpoints of e.Selection to land on
// a valid offset of a still-existing leaf. Used after undo/redo where
// the prior caret position may reference a stale node ID or an offset
// past the leaf's new rune count.
func (e *Editor) clampSelectionToDoc() {
	e.Selection.Anchor = clampPos(e.Doc, e.Selection.Anchor)
	e.Selection.Focus = clampPos(e.Doc, e.Selection.Focus)
}

func clampPos(doc Node, p Position) Position {
	if p.NodeID == "" {
		return LastPosition(doc)
	}
	leaf := FindNode(doc, p.NodeID)
	if leaf == nil {
		return LastPosition(doc)
	}
	n := leaf.RuneCount()
	if p.Offset < 0 {
		p.Offset = 0
	}
	if p.Offset > n {
		p.Offset = n
	}
	return p
}
