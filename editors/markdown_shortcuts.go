package editors

import (
	"strconv"
	"strings"
)

// mdShortcutArm is the state a markdown Space shortcut leaves behind: the
// caret it parked plus a fingerprint of the document (source text and
// mutation generation) at that moment. The fingerprint is what lets the
// next Backspace tell "nothing happened since the shortcut" from "the user
// moved on": every local or remote mutation bumps validateGen (and
// normally changes the source), undo/redo change the source, and any caret
// move changes the selection — any of those disarms. Unexported; only
// this file reads it.
type mdShortcutArm struct {
	caret  Position
	source string
	gen    int
}

// applySpaceShortcut is the Space half of the markdown block shortcuts.
// When the Space the user just typed completes a block trigger — heading
// hashes, a list marker, a quote marker, or a task checkbox — at the start
// of a paragraph's first leaf, it converts the block instead of inserting
// the literal Space. Every other Space returns false and lands as typed
// text. The triggers and the parents they fire under are documented on
// MarkdownFlavor.OnTextInput.
//
// The gate is deliberately strict — editable, not suggesting, collapsed
// selection, caret on a plain (non-code) leaf that is its paragraph's
// first leaf, and a paragraph that is not already a heading or list item —
// because a false negative (the Space types literally) is a hiccup while a
// false positive would mangle text the user never meant as markup.
func (e *Editor) applySpaceShortcut() bool {
	if !e.effectiveEditable() || e.Suggesting || !e.Selection.IsCollapsed() {
		return false
	}
	leaf, para, ok := e.shortcutContext()
	if !ok {
		return false
	}
	text := []rune(leaf.Text())
	caret := e.Selection.Focus.Offset
	if caret < 0 || caret > len(text) {
		return false
	}
	trig, ok := matchSpaceTrigger(string(text[:caret]))
	if !ok {
		return false
	}
	// The trigger's parent rule decides where the conversion may fire. The
	// task trigger's action depends on the parent (attribute vs. wrap), so
	// it is resolved here rather than in matchSpaceTrigger.
	parent, idx := FindParent(e.Doc, para.NodeID())
	if parent == nil {
		return false
	}
	if trig.action == actionTask {
		if item, isItem := parent.(*ListItemNode); isItem {
			// Only the item's first paragraph takes the attribute: a task
			// item renders its checkbox beside that paragraph.
			if idx != 0 || item.Task() != "" {
				return false
			}
			trig.action = actionTaskAttr
		} else if e.isDocOrBlockquote(parent) {
			trig.action = actionTaskWrap
		} else {
			return false
		}
	} else if !e.triggerAllowed(trig.action, parent) {
		return false
	}

	// The typed Space goes in first as its own undo entry; the group below
	// starts with the literal's OpDeleteRange, so undoing the group
	// re-inserts the whole literal last and snapCaretToOpEffect parks the
	// caret right after it.
	e.InsertText(e.Selection.Focus, " ")
	leafID := leaf.NodeID()
	literalOff := e.Selection.Focus.Offset
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if err := e.applyOp(&OpDeleteRange{
		Range: Range{
			Anchor: Position{NodeID: leafID},
			Focus:  Position{NodeID: leafID, Offset: literalOff},
		},
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		// Unreachable in practice (the leaf exists and the offset is in
		// range); the Space already went in, so the key is consumed and
		// one undo drops it.
		return true
	}
	switch trig.action {
	case actionHeading:
		e.SetHeaderLevel(trig.num)
	case actionBullet:
		e.wrapBlockInList(Position{NodeID: leafID}, false, "")
	case actionOrdered:
		// Joining an ordered list directly above keeps that list's start;
		// a new list takes the typed number. The check mirrors
		// wrapBlockInList's merge condition so the two never disagree.
		joins := false
		if idx > 0 {
			if prev, ok := parent.Children()[idx-1].(*ListNode); ok && prev.Ordered() {
				joins = true
			}
		}
		e.wrapBlockInList(Position{NodeID: leafID}, true, "")
		if !joins {
			if list, _, _, _ := e.listItemContext(Position{NodeID: leafID}); list != nil {
				_ = e.applyOp(&OpSetAttr{
					NodeID:   list.NodeID(),
					Key:      "start",
					Value:    trig.num,
					AuthorID: e.Author,
					Stamp:    nextLamportTS(),
				})
			}
		}
	case actionQuote:
		e.quoteWrapBlock(para, parent, idx)
	case actionTaskWrap:
		e.wrapBlockInList(Position{NodeID: leafID}, false, trig.task)
	case actionTaskAttr:
		item := parent.(*ListItemNode)
		_ = e.applyOp(&OpSetAttr{
			NodeID:   item.NodeID(),
			Key:      "task",
			Value:    trig.task,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	// Park the caret at the start of the (now trigger-free) first leaf and
	// arm the Backspace revert. Direct assignment, matching
	// caretToFirstLeaf: the structural ops already ran their invalidation.
	e.Selection = Range{Anchor: Position{NodeID: leafID}, Focus: Position{NodeID: leafID}}
	e.armShortcut()
	return true
}

// applyEnterShortcut is the Enter half of the markdown block shortcuts.
// When Enter is pressed at the end of a paragraph whose whole text is a
// trigger — "```" followed by a backtick-free info string, or "---" — it
// converts the paragraph instead: a code fence needs its optional language
// before it is complete, and "---" converted as it is typed would stop
// anyone typing "----" or "---x". Every other Enter returns false so the
// default keymap handles it.
//
// The gate mirrors applySpaceShortcut's strictness: a false negative is a
// literal Enter while a false positive would rewrite text the user meant
// as prose. The triggers and parent rules are documented on
// MarkdownFlavor.OnTextInput.
func (e *Editor) applyEnterShortcut() bool {
	if !e.effectiveEditable() || e.Suggesting || !e.Selection.IsCollapsed() {
		return false
	}
	caret := e.Selection.Focus
	leaf, ok := FindNode(e.Doc, caret.NodeID).(*TextRunNode)
	if !ok {
		return false
	}
	if code, _ := leaf.Attr("code").(bool); code {
		return false
	}
	par, _ := FindParent(e.Doc, leaf.NodeID())
	p, ok := par.(*ParagraphNode)
	if !ok {
		return false
	}
	leaves := LeavesInOrder(p)
	if len(leaves) != 1 || leaves[0].NodeID() != leaf.NodeID() {
		return false
	}
	text := []rune(leaf.Text())
	if caret.Offset != len(text) {
		return false
	}
	if lvl, _ := p.Attr("headerLevel").(int); lvl != 0 {
		return false
	}
	if lt, _ := p.Attr("listType").(string); lt != "" {
		return false
	}
	parent, idx := FindParent(e.Doc, p.NodeID())
	if parent == nil || !e.isDocOrBlockquote(parent) {
		return false
	}
	whole := string(text)
	isFence := strings.HasPrefix(whole, "```") && !strings.ContainsRune(whole[3:], '`')
	isRule := whole == "---"
	if !isFence && !isRule {
		return false
	}

	// The group starts with the literal's OpDeleteRange so undo
	// re-inserts the trigger last and snapCaretToOpEffect parks the caret
	// right after it. The structural ops follow inside the same group so a
	// single undo (or the armed Backspace) restores the paragraph whole.
	leafID := leaf.NodeID()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if err := e.applyOp(&OpDeleteRange{
		Range: Range{
			Anchor: Position{NodeID: leafID},
			Focus:  Position{NodeID: leafID, Offset: len(text)},
		},
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return true
	}
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   p.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return true
	}
	if isFence {
		info := strings.TrimSpace(whole[3:])
		cb := NewCodeBlockNode("", info)
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    idx,
			Inserted: cb,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			return true
		}
		run := LeavesInOrder(cb)[0]
		at := Position{NodeID: run.NodeID()}
		e.Selection = Range{Anchor: at, Focus: at}
	} else {
		rule := NewThematicBreakNode()
		para := NewParagraphNode()
		run := NewTextRunNode("")
		para.AppendChild(run)
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    idx,
			Inserted: rule,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			return true
		}
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    idx + 1,
			Inserted: para,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			return true
		}
		at := Position{NodeID: run.NodeID()}
		e.Selection = Range{Anchor: at, Focus: at}
	}
	e.armShortcut()
	return true
}

// shortcutContext returns the caret's leaf and its paragraph when the
// shortcut gate allows them: a plain (non-code) TextRunNode that is its
// paragraph's first leaf, in a paragraph carrying no headerLevel and no
// listType. Everything else — a code leaf, a code block, a heading, list
// item text, a mid-paragraph leaf — fails the gate and the Space types
// literally.
func (e *Editor) shortcutContext() (leaf *TextRunNode, para *ParagraphNode, ok bool) {
	n := FindNode(e.Doc, e.Selection.Focus.NodeID)
	run, isRun := n.(*TextRunNode)
	if !isRun {
		return nil, nil, false
	}
	if code, _ := run.Attr("code").(bool); code {
		return nil, nil, false
	}
	par, _ := FindParent(e.Doc, run.NodeID())
	p, isPara := par.(*ParagraphNode)
	if !isPara {
		return nil, nil, false
	}
	leaves := LeavesInOrder(p)
	if len(leaves) == 0 || leaves[0].NodeID() != run.NodeID() {
		return nil, nil, false
	}
	if lvl, _ := p.Attr("headerLevel").(int); lvl != 0 {
		return nil, nil, false
	}
	if lt, _ := p.Attr("listType").(string); lt != "" {
		return nil, nil, false
	}
	return run, p, true
}

// shortcutAction is the structural change a Space trigger applies.
type shortcutAction int

const (
	actionHeading  shortcutAction = iota // num = heading level 1–6
	actionBullet                         // wrap P into a new bullet item
	actionOrdered                        // num = the new list's start
	actionQuote                          // wrap P into a new blockquote
	actionTask                           // task trigger, before parent resolution
	actionTaskWrap                       // wrap P into a new bullet task item (task)
	actionTaskAttr                       // task attr onto P's existing list item (task)
)

// spaceTrigger is one recognized trigger: the literal text typed before
// the Space, the structural change it applies, and the payload the change
// needs (heading level / list start number, or the task state).
type spaceTrigger struct {
	pre    string
	action shortcutAction
	num    int
	task   string
}

// matchSpaceTrigger reports the trigger whose literal is exactly pre, or
// ok false for anything else — "#######" included, which is one hash too
// many for a heading. Variable-length triggers (heading hashes, the
// ordered-list number) are matched by shape; the rest by exact text.
func matchSpaceTrigger(pre string) (spaceTrigger, bool) {
	if pre == "" {
		return spaceTrigger{}, false
	}
	if isAllRunes(pre, '#') && len([]rune(pre)) <= 6 {
		return spaceTrigger{pre: pre, action: actionHeading, num: len([]rune(pre))}, true
	}
	switch pre {
	case "-", "*":
		return spaceTrigger{pre: pre, action: actionBullet}, true
	case ">":
		return spaceTrigger{pre: pre, action: actionQuote}, true
	case "[ ]":
		return spaceTrigger{pre: pre, action: actionTask, task: "unchecked"}, true
	case "[x]":
		return spaceTrigger{pre: pre, action: actionTask, task: "checked"}, true
	case "[X]":
		return spaceTrigger{pre: pre, action: actionTask, task: "checked"}, true
	}
	if len(pre) >= 2 && pre[len(pre)-1] == '.' {
		digits := pre[:len(pre)-1]
		if isASCIIDigits(digits) && len([]rune(digits)) <= 9 {
			if n, err := strconv.Atoi(digits); err == nil {
				return spaceTrigger{pre: pre, action: actionOrdered, num: n}, true
			}
		}
	}
	return spaceTrigger{}, false
}

func isAllRunes(s string, target rune) bool {
	for _, r := range s {
		if r != target {
			return false
		}
	}
	return true
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// triggerAllowed reports whether the trigger's conversion is legal under
// parent. Headings may fire under the document, a blockquote, or a list
// item; bullets, ordered items, quotes, and fresh task wraps fire under
// the document or a blockquote only — a paragraph already inside a list
// item keeps its item (the task trigger's attribute path is the exception,
// resolved by the caller).
func (e *Editor) triggerAllowed(action shortcutAction, parent Node) bool {
	switch action {
	case actionHeading:
		if _, isItem := parent.(*ListItemNode); isItem {
			return true
		}
		return e.isDocOrBlockquote(parent)
	case actionBullet, actionOrdered, actionQuote, actionTaskWrap:
		return e.isDocOrBlockquote(parent)
	}
	return false
}

// isDocOrBlockquote reports whether n is the document root or a blockquote
// container — the parents a top-level conversion may sit under.
func (e *Editor) isDocOrBlockquote(n Node) bool {
	if n == e.Doc {
		return true
	}
	c, ok := n.(*ContainerNode)
	return ok && c.ChromeKind() == "blockquote"
}

// quoteWrapBlock moves block into a fresh blockquote container placed at
// idx in parent, as the container's only child. The trigger never joins an
// adjacent quote; the three ops join the caller's undo group so one undo
// lifts the paragraph back out.
func (e *Editor) quoteWrapBlock(block Node, parent Node, idx int) {
	q := NewContainerNode(blockquoteChrome{})
	if err := e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx, Inserted: q, AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
		return
	}
	if err := e.applyOp(&OpRemoveNode{NodeID: block.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()}); err != nil {
		return
	}
	_ = e.applyOp(&OpInsertNode{ParentID: q.NodeID(), Index: 0, Inserted: block, AuthorID: e.Author, Stamp: nextLamportTS()})
}

// armShortcut records that a markdown block shortcut just fired: the caret
// it parked plus the document's source and mutation generation at that
// moment. See mdShortcutArm for how the fingerprint disarms.
func (e *Editor) armShortcut() {
	e.mdShortcutArm = &mdShortcutArm{
		caret:  e.Selection.Focus,
		source: e.Source(),
		gen:    e.validateGen,
	}
}

// revertArmedShortcut backs the flavor keymap's Backspace binding: while a
// markdown block shortcut's arm is valid — document untouched (source and
// mutation generation unchanged) and the caret still at the armed
// position — it undoes the conversion with a single undo (the group starts
// with the literal's OpDeleteRange, so the typed text and the block
// structure both go back) and consumes the key. Any other case clears the
// arm and returns false so the default Backspace runs.
func (e *Editor) revertArmedShortcut() bool {
	arm := e.mdShortcutArm
	e.mdShortcutArm = nil
	if arm == nil {
		return false
	}
	if e.Source() != arm.source || e.validateGen != arm.gen {
		return false
	}
	if e.Selection.Anchor != arm.caret || e.Selection.Focus != arm.caret {
		return false
	}
	e.Undo()
	return true
}
