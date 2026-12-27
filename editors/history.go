package editors

// EditorHistory tracks per-author undo/redo stacks of inverse Ops.
// Snapshot-based history doesn't compose under collab — a snapshot would
// clobber concurrent peers' edits. Each user has their own
// stack, and undo emits the inverse op via the OpLog so peers see the undo.
//
// Each undo entry is a GROUP of inverse ops (an undoGroup) applied as one
// Ctrl+Z. A single keystroke pushes a one-op group; a compound gesture
// (paste, type-over-selection across blocks) pushes a multi-op group via
// PushGroup so the whole gesture undoes in one action. A group is stored
// in forward-apply order; undo applies its members in reverse (see
// Editor.applyOpGroup).
//
// Max depth is per-author so a high-volume user can't push out a quiet
// collaborator's history.
//
// **invariant:** undos and redos are keyed by the same author IDs as the
// Ops they contain; after Push / PushGroup the redo stack for that author
// is empty; maxDepth is positive and set at construction; every group is
// non-empty.
type EditorHistory struct {
	maxDepth int
	undos    map[string][]undoGroup
	redos    map[string][]undoGroup
	// breakNext[author]=true means the next Push must NOT coalesce
	// with the existing top of the stack — set by PushBreak / PushGroup so
	// a typing-run boundary stays a boundary even when the next typed rune
	// would otherwise be a contiguous-leaf continuation.
	breakNext map[string]bool
}

// undoGroup is a sequence of inverse ops that undo/redo as one unit,
// stored in forward-apply order.
type undoGroup = []Op

const defaultHistoryDepth = 200

// NewEditorHistory returns an empty history with a sensible default depth.
func NewEditorHistory() *EditorHistory {
	return &EditorHistory{
		maxDepth:  defaultHistoryDepth,
		undos:     map[string][]undoGroup{},
		redos:     map[string][]undoGroup{},
		breakNext: map[string]bool{},
	}
}

// Push records a single inverse Op as its own undo entry and clears the
// author's redo stack. (A new edit invalidates anything redoable.)
//
// Typing-run coalescing: when a typed character produces a DeleteRange
// inverse right-adjacent to the previous entry's DeleteRange inverse in
// the same leaf — and that previous entry is itself a single-op group —
// the two merge into one undo entry. A non-contiguous inverse, a
// multi-op group on top, or an armed break flag starts a fresh entry.
func (h *EditorHistory) Push(author string, inverse Op) {
	stack := h.undos[author]
	if !h.breakNext[author] && len(stack) > 0 && len(stack[len(stack)-1]) == 1 {
		if merged := coalesceTypingRun(stack[len(stack)-1][0], inverse); merged != nil {
			stack[len(stack)-1] = undoGroup{merged}
			h.undos[author] = stack
			h.redos[author] = nil
			return
		}
	}
	h.appendGroup(author, undoGroup{inverse})
	h.breakNext[author] = false
}

// refreshTop puts the author's latest entry, when it is one typing run, in terms
// of the document as it stands, so that what is typed next can still join it after
// a peer has moved the text.
func (h *EditorHistory) refreshTop(author string, l *MergeOpLog) {
	stack := h.undos[author]
	if len(stack) == 0 || len(stack[len(stack)-1]) != 1 {
		return
	}
	run, ok := stack[len(stack)-1][0].(*OpDeleteRange)
	if !ok || run.Base() == nil || l.upToDate(run) {
		return
	}
	if now := l.current(run, nil); len(now) == 1 {
		now[0].SetBase(l.snapshotVV())
		stack[len(stack)-1] = undoGroup{now[0]}
	}
}

// PushBreak records a single inverse Op as its own entry WITHOUT
// coalescing, and arms the break flag so the NEXT Push also starts fresh
// — keeping a typed whitespace / punctuation boundary a real boundary.
func (h *EditorHistory) PushBreak(author string, inverse Op) {
	h.appendGroup(author, undoGroup{inverse})
	h.breakNext[author] = true
}

// PushGroup records a multi-op gesture (paste, compound edit) as one undo
// entry. The group is stored in forward-apply order. Clears redo and arms
// the break flag so the next keystroke doesn't coalesce into the gesture.
// A nil/empty group is ignored.
func (h *EditorHistory) PushGroup(author string, group undoGroup) {
	if len(group) == 0 {
		return
	}
	h.appendGroup(author, group)
	h.breakNext[author] = true
}

// appendGroup pushes group onto the author's undo stack, clears redo, and
// enforces maxDepth.
func (h *EditorHistory) appendGroup(author string, group undoGroup) {
	stack := append(h.undos[author], group)
	if len(stack) > h.maxDepth {
		stack = stack[len(stack)-h.maxDepth:]
	}
	h.undos[author] = stack
	h.redos[author] = nil
}

// coalesceTypingRun returns the merged op when next is an OpDeleteRange
// right-adjacent to prev (also an OpDeleteRange) in the same leaf, else
// nil. Matches the inverses pushed for consecutive OpInsertText runs typed
// at the caret.
func coalesceTypingRun(prev, next Op) Op {
	if merged := coalesceMetaRun(prev, next); merged != nil {
		return merged
	}
	a, ok := prev.(*OpDeleteRange)
	if !ok {
		return nil
	}
	b, ok := next.(*OpDeleteRange)
	if !ok {
		return nil
	}
	if a.Range.Anchor.NodeID != b.Range.Anchor.NodeID ||
		a.Range.Focus.NodeID != b.Range.Focus.NodeID ||
		a.Range.Anchor.NodeID != a.Range.Focus.NodeID {
		return nil
	}
	if a.Range.Focus.Offset != b.Range.Anchor.Offset {
		return nil
	}
	merged := *a
	merged.Range.Focus.Offset = b.Range.Focus.Offset
	merged.Stamp = b.Stamp
	merged.BaseVec = b.BaseVec
	return &merged
}

// PopUndo returns and removes the next undo group for the author, or nil
// when there's nothing to undo.
func (h *EditorHistory) PopUndo(author string) undoGroup {
	stack := h.undos[author]
	if len(stack) == 0 {
		return nil
	}
	last := stack[len(stack)-1]
	h.undos[author] = stack[:len(stack)-1]
	return last
}

// PushRedo records a redo group. Called by Undo after applying so Ctrl+Y
// can replay the gesture.
func (h *EditorHistory) PushRedo(author string, group undoGroup) {
	if len(group) == 0 {
		return
	}
	stack := append(h.redos[author], group)
	if len(stack) > h.maxDepth {
		stack = stack[len(stack)-h.maxDepth:]
	}
	h.redos[author] = stack
}

// PushUndoPreserveRedo pushes an undo group without clearing the redo
// stack. Used by Redo() to restore the gesture to the undo stack while
// keeping the remaining redo entries intact.
func (h *EditorHistory) PushUndoPreserveRedo(author string, group undoGroup) {
	if len(group) == 0 {
		return
	}
	stack := append(h.undos[author], group)
	if len(stack) > h.maxDepth {
		stack = stack[len(stack)-h.maxDepth:]
	}
	h.undos[author] = stack
	// Do NOT clear h.redos[author] — caller preserves the remaining redo stack.
}

// PopRedo returns and removes the next redo group, or nil.
func (h *EditorHistory) PopRedo(author string) undoGroup {
	stack := h.redos[author]
	if len(stack) == 0 {
		return nil
	}
	last := stack[len(stack)-1]
	h.redos[author] = stack[:len(stack)-1]
	return last
}

// CanUndo reports whether the author has anything to undo.
func (h *EditorHistory) CanUndo(author string) bool { return len(h.undos[author]) > 0 }

// CanRedo reports whether the author has anything to redo.
func (h *EditorHistory) CanRedo(author string) bool { return len(h.redos[author]) > 0 }
