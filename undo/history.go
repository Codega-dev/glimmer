package undo

// DefaultMaxDepth is the default cap on the undo stack length. Past this,
// the oldest entry is evicted. 200 matches editors.EditorHistory.
const DefaultMaxDepth = 200

// History is a single linear undo/redo timeline scoped to one document or
// widget subtree. Consumers route every mutation through Apply rather than
// touching state directly: Apply captures the inverse, applies the op,
// pushes the inverse onto the undo stack, and clears the redo stack.
//
// **invariant:** every method on *History is safe to call on a nil
// receiver. Apply returns nil, Undo/Redo/Can* return false, Subscribe
// returns a no-op unsubscribe. This lets widgets that haven't been
// enrolled (history field is nil) still execute mutations safely.
// **invariant:** the redo stack is cleared on every Apply that does not
// originate from a Redo — once the user makes a new edit, any prior
// redos become unreachable.
// **invariant:** undos and redos never exceed maxDepth; the oldest entry
// is evicted to make room.
// **invariant:** subscriber storage is compacted whenever no change
// notification is in flight, so it holds at most the peak number of live
// subscriptions rather than every subscription ever made.
type History struct {
	state    any
	undos    []Op
	redos    []Op
	maxDepth int
	subs     []*historySub
	firing   int

	// inRedo is true only while Redo is replaying the replayed op's own
	// Apply call. A Push (or Apply) that the op triggers during its Apply
	// therefore keeps the redo stack. It is reset before Redo notifies
	// change subscribers, so edits made by subscribers still clear redo.
	inRedo bool
}

type historySub struct {
	fn     func()
	active bool
}

// New returns a History bound to state. state is whatever the consumer's
// Op.Apply / Op.Inverse expect — a *Document, a *Widget, anything. It is
// passed verbatim to op methods.
func New(state any) *History {
	return &History{state: state, maxDepth: DefaultMaxDepth}
}

// SetMaxDepth changes the per-stack cap. Existing over-cap entries are
// evicted from the front (oldest). A non-positive value is ignored.
func (h *History) SetMaxDepth(n int) {
	if h == nil || n <= 0 {
		return
	}
	h.maxDepth = n
	h.undos = trimFront(h.undos, n)
	h.redos = trimFront(h.redos, n)
}

// Push records an explicit inverse op on the undo stack without applying
// anything. Use when the mutation has already been performed by other
// code (typically a widget's existing mutation primitive that this
// History is being retrofitted onto): pass the inverse that would
// reverse the just-completed change. Like Apply, Push clears the redo
// stack on a fresh push (not coming from Redo).
//
// Push on a nil receiver is a no-op.
func (h *History) Push(inverse Op) {
	if h == nil || inverse == nil {
		return
	}
	h.pushUndo(inverse)
	if !h.inRedo {
		h.redos = nil
	}
	h.fireChanged()
}

// Apply captures op.Inverse(state) on the pre-mutation state, runs
// op.Apply, and pushes the inverse onto the undo stack. Returns the
// error from op.Apply if any (in which case nothing is pushed).
//
// Apply on a nil receiver is a no-op that returns nil — useful so
// callers can route through `widget.History().Apply(op)` without
// nil-checking. (Important: the mutation in question STILL has to
// happen by some other path if the consumer wants the visible effect
// even when no history is attached. In practice, consumers that care
// always set a history; widgets that mutate on the focused-widget
// keystroke path always have a non-nil local history.)
func (h *History) Apply(op Op) error {
	if h == nil || op == nil {
		return nil
	}
	if err := h.applyAndRecord(op, false); err != nil {
		return err
	}
	if !h.inRedo {
		h.redos = nil
	}
	h.fireChanged()
	return nil
}

// Undo pops the top of the undo stack and applies it. The inverse-of-the-
// inverse is captured beforehand and pushed onto the redo stack so a
// subsequent Redo replays the original op. Returns false if the undo
// stack is empty.
func (h *History) Undo() bool {
	if h == nil || len(h.undos) == 0 {
		return false
	}
	op := h.undos[len(h.undos)-1]
	h.undos = h.undos[:len(h.undos)-1]
	redoOp := op.Inverse(h.state)
	if err := op.Apply(h.state); err != nil {
		// Op apply failed mid-undo. Don't push to redos; just drop
		// the entry. State may now be inconsistent but the user
		// pressed Ctrl+Z — discarding the entry is the least-bad
		// recovery.
		h.fireChanged()
		return false
	}
	h.pushRedo(redoOp)
	h.fireChanged()
	return true
}

// applyAndRecord captures op.Inverse on the pre-mutation state, applies
// op, and pushes the inverse onto the undo stack. It does not notify
// subscribers. When redo is true, inRedo is set only around op.Apply and
// reset with a defer so a panic cannot leave it set.
func (h *History) applyAndRecord(op Op, redo bool) error {
	inverse := op.Inverse(h.state)
	err := func() error {
		if redo {
			h.inRedo = true
			defer func() { h.inRedo = false }()
		}
		return op.Apply(h.state)
	}()
	if err != nil {
		return err
	}
	h.pushUndo(inverse)
	return nil
}

// Redo pops the top of the redo stack and replays it, recapturing the
// inverse against the post-undo state. The redo stack is preserved for
// the replay: inRedo covers only the replayed op's own Apply, so a push
// the op makes through its own primitive keeps the stack, while a fresh
// edit (including one made by a subscriber) clears it. Subscribers are
// notified once, after inRedo is false.
func (h *History) Redo() bool {
	if h == nil || len(h.redos) == 0 {
		return false
	}
	op := h.redos[len(h.redos)-1]
	h.redos = h.redos[:len(h.redos)-1]
	if err := h.applyAndRecord(op, true); err != nil {
		h.fireChanged()
		return false
	}
	h.fireChanged()
	return true
}

// CanUndo reports whether there is at least one entry on the undo stack.
func (h *History) CanUndo() bool {
	return h != nil && len(h.undos) > 0
}

// CanRedo reports whether there is at least one entry on the redo stack.
func (h *History) CanRedo() bool {
	return h != nil && len(h.redos) > 0
}

// SubscribeChanged registers fn for notifications on every mutation
// (Apply / Undo / Redo). Returns a handle that unsubscribes.
func (h *History) SubscribeChanged(fn func()) func() {
	if h == nil || fn == nil {
		return func() {}
	}
	s := &historySub{fn: fn, active: true}
	h.subs = append(h.subs, s)
	return func() {
		if !s.active {
			return
		}
		s.active = false
		if h.firing == 0 {
			h.compactSubs()
		}
	}
}

func (h *History) fireChanged() {
	h.firing++
	defer func() {
		h.firing--
		if h.firing == 0 {
			h.compactSubs()
		}
	}()
	n := len(h.subs)
	for i := 0; i < n; i++ {
		s := h.subs[i]
		if s.active {
			s.fn()
		}
	}
}

func (h *History) compactSubs() {
	w := 0
	for _, s := range h.subs {
		if s.active {
			h.subs[w] = s
			w++
		}
	}
	for i := w; i < len(h.subs); i++ {
		h.subs[i] = nil
	}
	h.subs = h.subs[:w]
}

// Clear empties both stacks. Use when the underlying state is being
// reset (e.g., loading a new document into the same History).
func (h *History) Clear() {
	if h == nil {
		return
	}
	h.undos = nil
	h.redos = nil
	h.fireChanged()
}

// ReplaceTop swaps the top of the undo stack with op. Used by widget
// coalescers: TextInput's typing run replaces the prior opSetText with
// a combined one rather than pushing a separate entry per keystroke.
// Returns false if the stack is empty (caller should Apply instead).
//
// ReplaceTop does NOT clear the redo stack — coalescing a typing run is
// a continuation of the prior edit, not a fresh edit. (However the
// initial Apply that started the run already cleared redos.)
func (h *History) ReplaceTop(op Op) bool {
	if h == nil || op == nil || len(h.undos) == 0 {
		return false
	}
	h.undos[len(h.undos)-1] = op
	h.fireChanged()
	return true
}

// PeekUndo returns the top of the undo stack without popping. Used by
// coalescers to inspect the prior op's type / timestamp. Returns nil
// if the stack is empty.
func (h *History) PeekUndo() Op {
	if h == nil || len(h.undos) == 0 {
		return nil
	}
	return h.undos[len(h.undos)-1]
}

func (h *History) pushUndo(op Op) {
	h.undos = append(h.undos, op)
	if len(h.undos) > h.maxDepth {
		h.undos = h.undos[len(h.undos)-h.maxDepth:]
	}
}

func (h *History) pushRedo(op Op) {
	h.redos = append(h.redos, op)
	if len(h.redos) > h.maxDepth {
		h.redos = h.redos[len(h.redos)-h.maxDepth:]
	}
}

func trimFront(s []Op, n int) []Op {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
