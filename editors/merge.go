package editors

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// MergeOpLog lets several people edit one document at once. Replicas open the
// same snapshot (stable NodeIDs), exchange codec-serialized ops, and converge:
// the same op SET yields the same tree regardless of arrival order.
//
// How: the document is what its ops, taken in (LTS, Author) TOTAL order, make of
// the snapshot (mergeState). An op that arrives in order is applied to the live
// tree. One that belongs earlier takes the log back to a checkpoint before it
// and on from there, and the live tree is brought in line with the result. So
// every replica runs the same ops in the same order, whatever order they came
// in: convergence does not hang on how ops transform against each other.
//
// What an op means is a second question. Its offsets and indexes count what its
// sender saw, which its Base says; strips find those places again in the document
// as it is when the op's turn comes.
//
// Deletion wins over concurrent edits beneath it: a removed node takes along what
// others typed in it, at the cost of dropping overlapped concurrent inserts. The
// ops stay in history for audit. A removed node comes back, under its own id and
// with what was typed in it meanwhile, when an insertion that had seen the removal
// brings it: that is how undoing a removal, and moving a block, work.
//
// An op that names a node nobody here has heard of waits until the op that brings
// the node is there. One that can have no effect any more, because its target is
// gone, is recorded and does nothing.
//
// Nothing is dropped before the next epoch (epoch-on-save compaction): a save
// clears history, strips and trash. Op logs are small, keystroke-scale ops on
// document-scale trees; history itself is likewise unbounded, matching
// LocalOpLog.
//
// Peers must run the same version of this engine: the wire format says what was
// done, and this file what comes of it.
//
// **invariant:** ops are in total order, but for those that came late for a tree
// that was changed without ops (treeChanged); the live document is always what
// folding ops onto the snapshot gives; Close is idempotent.
type MergeOpLog struct {
	doc Node
	// state is what ops have made of the document so far. It holds doc itself. Nil
	// until the first op, so a document nobody edits costs nothing.
	state *mergeState
	ops   []*mergeEntry
	known map[opStamp]bool // the ops in ops
	// frozen is how many ops the oldest checkpoint already holds.
	frozen int
	// checkpoints are earlier states, oldest first. The first holds frozen ops.
	checkpoints []mergeCheckpoint
	arrived     int // counts entries as they come
	// vv is the local version vector: highest applied LTS per author.
	// Local sends snapshot it into the op's Base, which tells receivers what
	// the sender saw.
	vv      map[string]uint64
	remotes []func(op Op)
	// epoch is the document epoch: bumped by BeginNewEpoch on save
	// (epoch-on-save compaction clears the tables below). Local sends
	// stamp it; Receive/Converge refuse foreign-epoch ops, whose
	// coordinates belong to a compacted past.
	epoch uint64
}

// mergeEntry is one op as it was sent, and where it came in the order of arrival.
type mergeEntry struct {
	op Op
	at int
	// lost marks a metadata op that came after one that outranks it had been
	// built into a tree that cannot be taken back.
	lost bool
}

// mergeCheckpoint is the state after the first n ops.
type mergeCheckpoint struct {
	n     int
	state *mergeState
}

const (
	// checkpointEvery is how many ops apart checkpoints are: how much work a
	// late op can cause at most, against a copy of the document each time.
	checkpointEvery = 64
	// checkpointsKept bounds the copies, the first not counted.
	checkpointsKept = 3
)

// NewMergeOpLog binds a merge log to doc.
func NewMergeOpLog(doc Node) *MergeOpLog {
	l := &MergeOpLog{doc: doc}
	l.clearEpochState()
	return l
}

// Epoch reports the log's current document epoch. Peers exchange it in
// transport hellos; a higher epoch adopted via AdoptEpoch.
func (l *MergeOpLog) Epoch() uint64 { return l.epoch }

// VersionVector copies the local vector (highest applied LTS per author)
// for transport hellos; peers resend ops above it during catch-up.
func (l *MergeOpLog) VersionVector() map[string]uint64 { return l.snapshotVV() }

// BeginNewEpoch compacts for a save: bump the epoch and drop every
// causality-domain state (history, remap tables, tombstones, pending,
// version vector). Post-save coordinates address the saved tree, so
// nothing retained would remap correctly anyway. Returns the new epoch
// for the transport's epoch announcement.
func (l *MergeOpLog) BeginNewEpoch() uint64 {
	l.epoch++
	l.clearEpochState()
	return l.epoch
}

// AdoptEpoch moves to a peer's newer epoch (announced over the
// transport), clearing the same state as BeginNewEpoch. Reports whether
// it adopted: stale or current epochs are no-ops, so duplicate
// announcements converge silently.
func (l *MergeOpLog) AdoptEpoch(e uint64) bool {
	if e <= l.epoch {
		return false
	}
	l.epoch = e
	l.clearEpochState()
	return true
}

// clearEpochState drops everything bound to the old causality domain.
// History, strips, trash and vv all reference node IDs and stamps from the
// pre-compaction tree; carrying any of them across an epoch would misroute or
// wrongly absorb new ops.
func (l *MergeOpLog) clearEpochState() {
	l.state, l.ops, l.checkpoints, l.frozen, l.arrived = nil, nil, nil, 0, 0
	l.known = map[opStamp]bool{}
	l.vv = map[string]uint64{}
}

// SetDoc rebinds the log to a freshly loaded tree (host reload path).
// New content is a new causality domain like a new epoch, minus the
// counter bump: merge state resets, the epoch number carries over.
func (l *MergeOpLog) SetDoc(doc Node) {
	l.doc = doc
	l.clearEpochState()
}

// snapshotVV copies the local version vector for an outgoing op.
func (l *MergeOpLog) snapshotVV() map[string]uint64 {
	out := make(map[string]uint64, len(l.vv))
	for k, v := range l.vv {
		out[k] = v
	}
	return out
}

// observe records an applied op's stamp in the version vector.
func (l *MergeOpLog) observe(op Op) {
	if op.LTS() > l.vv[op.Author()] {
		l.vv[op.Author()] = op.LTS()
	}
}

// Apply records a LOCAL op: authored against the live tree, so its coordinates
// are current. It gets a stamp above every op here if it has none, as the
// inverse of an old edit does: peers take an op by its stamp for one they have,
// and for one that what they write now has seen. Fans the ORIGINAL out to remote
// handlers (the relay must not echo it back to the sender).
//
// **On an error:** nothing changed, and nothing is sent. Text for a leaf
// that is gone is no error: the op is recorded, and does nothing.
func (l *MergeOpLog) Apply(op Op) error {
	ObserveLTS(op.LTS())
	l.begin()
	if n := len(l.ops); op.LTS() == 0 || n > 0 && !stampOf(l.ops[n-1].op).before(stampOf(op)) {
		setStamp(op, nextLamportTS())
	}
	// Local sends carry the sender's causality: fill a missing Base from
	// the version vector. The epoch is always current: local ops are
	// authored against the live tree.
	if op.Base() == nil {
		op.SetBase(l.snapshotVV())
	}
	op.SetEpoch(l.epoch)
	if jn, ok := op.(*OpJoinNodes); ok && jn.LeftBlockID == "" {
		if parent, at := FindParent(l.doc, jn.RightBlockID); at > 0 {
			jn.LeftBlockID = parent.Children()[at-1].NodeID()
		}
	}
	if err := checkPlace(l.doc, op); err != nil {
		return err
	}
	e := &mergeEntry{op: cloneOp(op), at: l.arrived}
	if err := l.state.fold(op, true); err != nil && !errors.Is(err, errRetired) {
		return err
	}
	l.arrived++
	l.ops = append(l.ops, e)
	l.known[stampOf(op)] = true
	l.observe(op)
	l.retry()
	l.checkpoint()
	for _, fn := range l.remotes {
		if fn != nil {
			fn(cloneOp(e.op))
		}
	}
	return nil
}

// checkPlace refuses a local op that names a place its leaf does not have, or a
// node to change that the document does not: the mutation primitives go by that,
// with a log of any kind, to skip what an earlier step of theirs took along.
func checkPlace(doc Node, op Op) error {
	var id string
	var from, to int
	switch o := op.(type) {
	case *OpInsertText:
		id, from, to = o.NodeID, o.Offset, o.Offset
	case *OpDeleteRange:
		id, from, to = o.Range.Anchor.NodeID, o.Range.Anchor.Offset, o.Range.Focus.Offset
	case *OpReplaceRange:
		id, from, to = o.Range.Anchor.NodeID, o.Range.Anchor.Offset, o.Range.Focus.Offset
	case *OpSplitNode:
		id, from, to = o.LeafID, o.Offset, o.Offset
	case *OpSplitRun:
		id, from, to = o.LeafID, o.Offset, o.Offset
	case *OpRemoveNode:
		return checkStands(doc, op, o.NodeID)
	case *OpSetAttr:
		return checkStands(doc, op, o.NodeID)
	case *OpInsertNode:
		return checkStands(doc, op, o.ParentID)
	default:
		return nil
	}
	leaf := FindNode(doc, id)
	if leaf == nil {
		return nil // the fold knows whether it was ever there
	}
	if n := leaf.RuneCount(); min(from, to) < 0 || max(from, to) > n {
		return fmt.Errorf("%s: [%d,%d] out of [0,%d]", op.Type(), from, to, n)
	}
	return nil
}

func checkStands(doc Node, op Op, id string) error {
	if FindNode(doc, id) == nil {
		return fmt.Errorf("%s: %q not found", op.Type(), id)
	}
	return nil
}

// setStamp gives op another Lamport time.
func setStamp(op Op, at uint64) {
	switch o := op.(type) {
	case *OpInsertText:
		o.Stamp = at
	case *OpDeleteRange:
		o.Stamp = at
	case *OpReplaceRange:
		o.Stamp = at
	case *OpSplitNode:
		o.Stamp = at
	case *OpSplitRun:
		o.Stamp = at
	case *OpJoinRuns:
		o.Stamp = at
	case *OpJoinNodes:
		o.Stamp = at
	case *OpInsertNode:
		o.Stamp = at
	case *OpRemoveNode:
		o.Stamp = at
	case *OpSetAttr:
		o.Stamp = at
	case *OpSetMeta:
		o.Stamp = at
	case *OpSetMetaBlock:
		o.Stamp = at
	}
}

// cloneOp deep-copies an op for fan-out. Node subtrees must clone:
// broadcast otherwise shares pointers with the live tree, and a later
// local SetText rewrites the already-emitted op (same object, two trees).
// Attr maps copy one level: mutations always replace attr maps wholesale,
// never mutate them in place. Struct copies suffice for the rest (strings
// and positions are immutable values).
func cloneOp(op Op) Op {
	switch o := op.(type) {
	case *OpInsertText:
		cp := *o
		return &cp
	case *OpDeleteRange:
		cp := *o
		return &cp
	case *OpReplaceRange:
		cp := *o
		return &cp
	case *OpSplitNode:
		cp := *o
		return &cp
	case *OpSplitRun:
		cp := *o
		return &cp
	case *OpJoinRuns:
		cp := *o
		return &cp
	case *OpJoinNodes:
		cp := *o
		return &cp
	case *OpInsertNode:
		cp := *o
		if o.Inserted != nil {
			cp.Inserted = o.Inserted.Clone()
		}
		return &cp
	case *OpRemoveNode:
		cp := *o
		return &cp
	case *OpSetMeta:
		cp := *o
		return &cp
	case *OpSetMetaBlock:
		cp := *o
		if o.Block != nil {
			s := *o.Block
			cp.Block = &s
		}
		return &cp
	case *OpSetAttr:
		cp := *o
		if m, ok := o.Value.(map[string]any); ok {
			c := make(map[string]any, len(m))
			for k, v := range m {
				c[k] = v
			}
			cp.Value = c
		}
		return &cp
	}
	return op
}

// Receive applies an inbound op (no rebroadcast), in its place in the total
// order. An op that is here already is ignored. Receipt takes ownership of the
// op object: callers must not retain or reuse received ops (codec transport gives
// fresh objects per receipt, satisfying this by construction).
func (l *MergeOpLog) Receive(op Op) {
	folded := len(l.ops)
	if at, ok := l.take(op); ok {
		l.foldFrom(at, folded)
	}
}

// Converge takes a set of ops at once and returns those that still wait for
// others (dangling references). Same input set always yields the same tree: the
// permutation fuzzer asserts exactly this.
func (l *MergeOpLog) Converge(ops []Op) []Op {
	folded := len(l.ops)
	from := folded
	taken := map[opStamp]bool{}
	for _, op := range ops {
		if at, ok := l.take(op); ok {
			from = min(from, at)
			taken[stampOf(op)] = true
		}
	}
	if len(taken) == 0 {
		return nil
	}
	l.foldFrom(from, folded)
	var left []Op
	for _, e := range l.state.waiting {
		if taken[stampOf(e.op)] {
			left = append(left, e.op)
		}
	}
	return left
}

// take puts a received op in its place in ops and returns the place.
func (l *MergeOpLog) take(op Op) (at int, ok bool) {
	// Foreign-epoch ops belong to a compacted past (epoch-on-save):
	// their coordinates are meaningless here. Drop, never buffer: no
	// future local state makes them appliable.
	if op.Epoch() != l.epoch {
		return 0, false
	}
	ObserveLTS(op.LTS())
	by := stampOf(op)
	if l.known[by] {
		return 0, false
	}
	l.begin()
	l.known[by] = true
	e := &mergeEntry{op: op, at: l.arrived}
	l.arrived++
	at = sort.Search(len(l.ops)-l.frozen, func(i int) bool { return by.before(stampOf(l.ops[l.frozen+i].op)) }) + l.frozen
	if at == l.frozen {
		e.lost = metaLoses(op, l.ops[:l.frozen])
	}
	l.ops = slices.Insert(l.ops, at, e)
	return at, true
}

// begin makes the state, and the checkpoint before the first op.
func (l *MergeOpLog) begin() {
	if l.state != nil {
		return
	}
	l.state = newMergeState(l.doc)
	l.checkpoints = []mergeCheckpoint{{0, l.state.clone()}}
}

// foldFrom brings the document in line with ops, of which those from at on are
// new or have moved. folded is how many ops there were when it last was.
func (l *MergeOpLog) foldFrom(at, folded int) {
	st := l.state
	if at < folded {
		i := len(l.checkpoints) - 1
		for l.checkpoints[i].n > at {
			i--
		}
		l.checkpoints = l.checkpoints[:i+1]
		at, st = l.checkpoints[i].n, l.checkpoints[i].state.clone()
	}
	l.state = st
	for i, e := range l.ops[at:] {
		l.step(e)
		if n := at + i + 1; n < len(l.ops) {
			l.checkpointAt(n)
		}
	}
	if st.doc != l.doc {
		graft(l.doc, st.doc)
		st.doc = l.doc
	}
	l.checkpoint()
}

// step folds one op, and then those that waited for what it brought.
func (l *MergeOpLog) step(e *mergeEntry) {
	st := l.state
	if !l.try(e) {
		st.waiting = append(st.waiting, e)
		return
	}
	l.retry()
}

// retry folds the ops that waited for what is there now.
func (l *MergeOpLog) retry() {
	st := l.state
	for again := len(st.waiting) > 0; again; {
		again = false
		for i, w := range st.waiting {
			if l.try(w) {
				st.waiting = slices.Delete(st.waiting, i, i+1)
				again = true
				break
			}
		}
	}
}

// try folds one op and reports false when it must wait.
func (l *MergeOpLog) try(e *mergeEntry) bool {
	if !e.lost && errors.Is(l.state.fold(e.op, false), errUnknownNode) {
		return false
	}
	l.observe(e.op)
	return true
}

func (l *MergeOpLog) checkpoint() { l.checkpointAt(len(l.ops)) }

// checkpointAt keeps a copy of the state, which holds the first n ops, when the
// last copy is far enough back.
func (l *MergeOpLog) checkpointAt(n int) {
	if n-l.checkpoints[len(l.checkpoints)-1].n < checkpointEvery {
		return
	}
	l.checkpoints = append(l.checkpoints, mergeCheckpoint{n, l.state.clone()})
	if len(l.checkpoints) > checkpointsKept+1 {
		l.checkpoints = slices.Delete(l.checkpoints, 1, 2)
	}
}

// treeChanged tells the log that the document was changed without ops, as
// SyncReview does on every replica. The ops so far are built into the tree as it
// stands, and one that arrives late comes after them.
func (l *MergeOpLog) treeChanged() {
	if l.state == nil {
		return
	}
	for id, s := range l.state.text {
		n, stands := l.state.find(id)
		if n == nil {
			l.state.gone[id] = slices.Clip(l.state.gone[id])
		}
		if n == nil || stands && n.Text() != s.textOf(id) {
			delete(l.state.text, id)
		}
	}
	for id, s := range l.state.kids {
		if n, _ := l.state.find(id); n == nil || !slices.Equal(s.kids(id), nodeIDs(n.Children())) {
			delete(l.state.kids, id)
		}
	}
	l.frozen = len(l.ops)
	l.checkpoints = []mergeCheckpoint{{l.frozen, l.state.clone()}}
}

// OnRemote registers a broadcast handler (in-process fan-out; see Apply).
func (l *MergeOpLog) OnRemote(handler func(op Op)) {
	l.remotes = append(l.remotes, handler)
}

// History returns the ops in the document, as they were sent, in arrival order.
func (l *MergeOpLog) History() []Op {
	waiting := map[*mergeEntry]bool{}
	if l.state != nil {
		for _, e := range l.state.waiting {
			waiting[e] = true
		}
	}
	entries := slices.DeleteFunc(slices.Clone(l.ops), func(e *mergeEntry) bool { return waiting[e] })
	slices.SortFunc(entries, func(a, b *mergeEntry) int { return a.at - b.at })
	out := make([]Op, len(entries))
	for i, e := range entries {
		out[i] = e.op
	}
	return out
}

// Close is idempotent; it drops remotes.
func (l *MergeOpLog) Close() { l.remotes = nil }

// Pending returns the count of ops that wait for others.
func (l *MergeOpLog) Pending() int {
	if l.state == nil {
		return 0
	}
	return len(l.state.waiting)
}

// Tombstones returns the retired NodeIDs: those whose removal is in force.
func (l *MergeOpLog) Tombstones() map[string]bool {
	out := map[string]bool{}
	for id := range l.tombStamps() {
		out[id] = true
	}
	return out
}

// tombStamps reports the op that retired each ID.
func (l *MergeOpLog) tombStamps() map[string]opStamp {
	out := map[string]opStamp{}
	if l.state != nil {
		for id, by := range l.state.gone {
			if len(by) > 0 {
				out[id] = by[0]
			}
		}
	}
	return out
}

// opOrder compares (hlc, author) pairs: negative when a precedes b. The
// total order behind every transform and replay.
func opOrder(aHLC uint64, aAuthor string, bHLC uint64, bAuthor string) int {
	if aHLC != bHLC {
		if aHLC < bHLC {
			return -1
		}
		return 1
	}
	switch {
	case aAuthor < bAuthor:
		return -1
	case aAuthor > bAuthor:
		return 1
	}
	return 0
}
