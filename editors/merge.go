package editors

import "sort"

// MergeOpLog: operation-based convergence over the shared op model.
// Replicas open the same snapshot (stable NodeIDs), exchange codec-serialized
// ops, and converge: the same op SET yields the same tree regardless of
// arrival order.
//
// How: every transform reads history in (LTS, Author) TOTAL order, never
// arrival order, so all replicas compute identical shifts, remaps, and
// absorptions for identical sets. Same-leaf text offsets shift by prior
// same-leaf edits; structural ops address stable NodeIDs and commute;
// split/join retire IDs through remap tables; removals tombstone.
//
// Two entry paths share the machinery:
//   - Receive (live): transform against total-ordered applied history,
//     apply or causally buffer, retry on progress. Converges whenever ops
//     arrive without late smaller-stamp overlap on the same leaf runs —
//     i.e. everything a dumb FIFO relay delivers in practice. Adversarial
//     same-spot concurrency under reordering is best-effort (documented);
//     rollback-replay is the follow-up, not v1.
//   - Converge (closed set: catch-up sync, fuzz): sorts by total order and
//     replays to fixpoint, returning leftovers. Exact by construction.
//
// Deletion wins over concurrent edits beneath it (absorb): deterministic
// on all replicas, at the cost of dropping overlapped concurrent inserts.
// The ops stay in history for audit; only their effect is dropped.
//
// Tombstones are never GC'd in v1 (decided retention: epoch-on-save
// compaction with Phase 5; each tomb carries its removing op's stamp for
// it). The set grows with deletions: one small entry per removed node.
// Op logs are small (keystroke-scale ops on document-scale trees); history
// itself is likewise unbounded, matching LocalOpLog.
//
// Editor-generated delete/replace ranges are always intra-leaf (cross-leaf
// gestures decompose into intra-leaf trims plus structural ops before
// reaching the log), so cross-block ranges absorb deterministically rather
// than replaying merges.
//
// **invariant:** history holds applied ops in arrival order; tombs and the
// remap tables grow monotonically; Close is idempotent.
type MergeOpLog struct {
	doc     Node
	history []Op
	tombs   map[string]mergeTomb
	splits  map[string]mergeSplit
	joins   map[string]mergeJoin
	// joinBlocks maps a retired right block to its surviving left sibling
	// for parent remapping (OpInsertNode under a joined-away block).
	joinBlocks map[string]mergeJoinBlock
	// vv is the local version vector: highest applied LTS per author.
	// Local sends snapshot it into the op's Base; receivers gate
	// transforms on it (seen ops need no shifting).
	vv      map[string]uint64
	// metaTail stamps the front-matter keys currently at the block's tail
	// that an op appended, so concurrent appends land in stamp order.
	metaTail map[string]mergeTomb
	pending  []Op
	remotes []func(op Op)
	// epoch is the document epoch: bumped by BeginNewEpoch on save
	// (epoch-on-save compaction clears the tables below). Local sends
	// stamp it; Receive/Converge refuse foreign-epoch ops, whose
	// coordinates belong to a compacted past.
	epoch uint64
}

// mergeSplit remembers a split leaf's children for ID remapping: ops
// addressing the retired parent at offset p land on left (p < at) or
// right (p - at). hlc/author stamp when the entry was recorded so
// remapping applies only to senders that had not seen the split.
type mergeSplit struct {
	left, right string
	at          int
	hlc         uint64
	author      string
}

// mergeJoin remembers a join's survivor: retired right-side leaves map
// onto the left leaf shifted by the left length at join time.
type mergeJoin struct {
	into   string
	at     int
	hlc    uint64
	author string
}

// mergeJoinBlock remembers a retired right block's survivor for parent
// remapping, stamped like the leaf entries.
type mergeJoinBlock struct {
	to     string
	hlc    uint64
	author string
}

// mergeTomb stamps when an ID retired. Tombstones are never GC'd in v1;
// the stamp is the data the retention policy reasons over (epoch
// compaction, then vv-min pruning only if measured growth hurts).
type mergeTomb struct {
	hlc    uint64
	author string
}

// NewMergeOpLog binds a merge log to doc.
func NewMergeOpLog(doc Node) *MergeOpLog {
	return &MergeOpLog{
		doc:        doc,
		tombs:      map[string]mergeTomb{},
		splits:     map[string]mergeSplit{},
		joins:      map[string]mergeJoin{},
		joinBlocks: map[string]mergeJoinBlock{},
		vv:         map[string]uint64{},
		metaTail:   map[string]mergeTomb{},
	}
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
// History, tables, tombstones, pending, and vv all reference node IDs
// and stamps from the pre-compaction tree; carrying any of them across
// an epoch would misroute or wrongly absorb new ops.
func (l *MergeOpLog) clearEpochState() {
	l.history = nil
	l.tombs = map[string]mergeTomb{}
	l.splits = map[string]mergeSplit{}
	l.joins = map[string]mergeJoin{}
	l.joinBlocks = map[string]mergeJoinBlock{}
	l.vv = map[string]uint64{}
	l.metaTail = map[string]mergeTomb{}
	l.pending = nil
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

// Apply records a LOCAL op: authored against the live tree, so coordinates
// are current and no transform applies. Fans the ORIGINAL out to remote
// handlers (in-process broadcast; Phase 5 replaces fan-out with the dumb
// relay, which must not echo back to the sender).
func (l *MergeOpLog) Apply(op Op) error {
	ObserveLTS(op.LTS())
	// Local sends carry the sender's causality: fill a missing Base from
	// the version vector (replayed ops keep the sender's). The epoch is
	// always current: local ops are authored against the live tree.
	if op.Base() == nil {
		op.SetBase(l.snapshotVV())
	}
	op.SetEpoch(l.epoch)
	if err := l.applyInner(op); err != nil {
		return err
	}
	for _, fn := range l.remotes {
		if fn != nil {
			fn(cloneOp(op))
		}
	}
	return nil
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

// Receive applies an inbound op (no rebroadcast): transform, apply, or
// causally buffer with retry on progress. Receipt takes ownership of the
// op object: node subtrees append into the tree and later ops mutate them
// in place, so callers must not retain or reuse received ops (codec
// transport gives fresh objects per receipt, satisfying this by
// construction).
func (l *MergeOpLog) Receive(op Op) {
	// Foreign-epoch ops belong to a compacted past (epoch-on-save):
	// their coordinates are meaningless here. Drop, never buffer — no
	// future local state makes them appliable.
	if op.Epoch() != l.epoch {
		return
	}
	ObserveLTS(op.LTS())
	t, absorbed := l.transform(op, l.sortedHistory())
	if absorbed {
		l.history = append(l.history, op)
		l.drainPending()
		return
	}
	if l.applyInner(t) != nil {
		l.pending = append(l.pending, op)
		return
	}
	l.drainPending()
}

// Converge replays a closed op set to fixpoint in total order and returns
// leftover (dangling-reference) ops. Same input set always yields the same
// tree: the permutation fuzzer asserts exactly this.
func (l *MergeOpLog) Converge(ops []Op) []Op {
	ordered := append([]Op(nil), ops...)
	sortOps(ordered)
	pending := append([]Op(nil), ordered...)
	for round := 0; round < 1000 && len(pending) > 0; round++ {
		progress := false
		var rest []Op
		for _, op := range pending {
			// Foreign-epoch ops are dropped, not buffered: same rule as
			// Receive, and they must not count as progress or leftovers.
			if op.Epoch() != l.epoch {
				continue
			}
			ObserveLTS(op.LTS())
			t, absorbed := l.transform(op, l.sortedHistory())
			if absorbed {
				l.history = append(l.history, op)
				progress = true
				continue
			}
			if l.applyInner(t) != nil {
				rest = append(rest, op)
				continue
			}
			progress = true
		}
		pending = rest
		if !progress {
			break
		}
	}
	l.pending = append(l.pending, pending...)
	return pending
}

// drainPending retries buffered ops until no progress (bounded). The
// retry list is a fresh slice: aliasing the backing array while ranging
// over it loops forever.
func (l *MergeOpLog) drainPending() {
	for round := 0; round < 100 && len(l.pending) > 0; round++ {
		progress := false
		var rest []Op
		for _, op := range l.pending {
			t, absorbed := l.transform(op, l.sortedHistory())
			if absorbed {
				l.history = append(l.history, op)
				progress = true
				continue
			}
			if l.applyInner(t) != nil {
				rest = append(rest, op)
				continue
			}
			progress = true
		}
		l.pending = rest
		if !progress {
			return
		}
	}
}

// applyInner is the single choke for application: absorb check, join
// capture and tomb capture (both need pre-apply tree state), apply,
// record, append. Never broadcasts; never transforms (callers transform
// first).
func (l *MergeOpLog) applyInner(op Op) error {
	if l.absorbed(op) {
		l.history = append(l.history, op)
		return nil
	}
	if jn, ok := op.(*OpJoinNodes); ok {
		l.recordJoin(jn)
	}
	if rm, ok := op.(*OpRemoveNode); ok {
		// Tombstones need the live subtree: capture before removal.
		l.tombSubtree(rm.NodeID, rm.LTS(), rm.Author())
	}
	var err error
	if k, ok := op.(*OpSetMeta); ok {
		err = l.metaApply(k)
	} else {
		err = op.Apply(l.doc)
	}
	if err != nil {
		return err
	}
	if b, ok := op.(*OpSetMetaBlock); ok {
		l.metaReplay(b)
	}
	l.record(op)
	l.observe(op)
	l.history = append(l.history, op)
	return nil
}

// OnRemote registers a broadcast handler (in-process fan-out; see Apply).
func (l *MergeOpLog) OnRemote(handler func(op Op)) {
	l.remotes = append(l.remotes, handler)
}

// History returns applied ops in arrival order.
func (l *MergeOpLog) History() []Op { return l.history }

// Close is idempotent; it drops pending and remotes.
func (l *MergeOpLog) Close() {
	l.pending = nil
	l.remotes = nil
}

// Pending returns the count of buffered (causally unready) ops.
func (l *MergeOpLog) Pending() int { return len(l.pending) }

// Tombstones returns the retired NodeIDs.
func (l *MergeOpLog) Tombstones() map[string]bool {
	out := make(map[string]bool, len(l.tombs))
	for k := range l.tombs {
		out[k] = true
	}
	return out
}

// tombStamps reports when each retired ID was captured, for the retention
// policy (epoch compaction) and retention-policy tests.
func (l *MergeOpLog) tombStamps() map[string]mergeTomb {
	out := make(map[string]mergeTomb, len(l.tombs))
	for k, v := range l.tombs {
		out[k] = v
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

// sortOps orders ops by (LTS, Author). Ties are impossible for well-formed
// replicas (unique authors); Go's sort is deterministic for a given input
// order otherwise.
func sortOps(ops []Op) {
	sort.Slice(ops, func(i, j int) bool {
		return opOrder(ops[i].LTS(), ops[i].Author(), ops[j].LTS(), ops[j].Author()) < 0
	})
}

// sortedHistory returns applied history in total order. Transforms must
// use this, never arrival order: same set, same shifts, every replica.
func (l *MergeOpLog) sortedHistory() []Op {
	out := append([]Op(nil), l.history...)
	sortOps(out)
	return out
}
