package editors

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"
)

// EngineVersion says which rules make a document of a set of ops. Everybody who
// edits one document together must have the same: the wire format says what was
// done, and this package what comes of it. A host puts it in the name of the channel
// people meet on, so that an old client and a new one never do.
//
// It goes up with every change to what an op does to a document, to the op codec, to
// DocSnapshot, or to the runs that a parsed document has. It is opCodecVersion, so
// there is one number to think of.
const EngineVersion = opCodecVersion

// MergeOpLog lets several people edit one document at once. Replicas open the
// same document (stable NodeIDs), exchange codec-serialized ops, and converge:
// the same op SET yields the same tree regardless of arrival order.
//
// How: the document is what its ops, taken in (LTS, Author) TOTAL order, make of
// the one it was opened with (mergeState). An op that arrives in order is applied to
// the live tree. One that belongs earlier takes the log back to a checkpoint before
// it and on from there, and the live tree is brought in line with the result. So
// every replica runs the same ops in the same order, whatever order they came
// in: convergence does not hang on how ops transform against each other.
//
// What an op means is a second question. Its offsets and indexes count what its
// sender saw, which its Base says; strips find those places again in the document
// as it is when the op's turn comes. An op whose sender had seen one that is not
// here yet waits for that one, so the version vector never has a gap in it, and
// two peers that compare theirs know what the other lacks (Missing).
//
// Deletion wins over concurrent edits beneath it: a removed node takes along what
// others typed in it, at the cost of dropping overlapped concurrent inserts. The
// ops stay in history for audit. A removed node comes back, under its own id and
// with what was typed in it meanwhile, when an insertion that had seen the removal
// brings it: that is how undoing a removal, and moving a block, work.
//
// One that can have no effect any more, because its target is gone, is recorded and
// does nothing.
//
// A save changes nothing here. The ops go on counting from the document as it was
// opened, so what is on its way when somebody saves still fits, and undo reaches
// back past the save. History is as unbounded as LocalOpLog's.
//
// Ops come from other people's programs. One that no editor writes (wellFormed)
// takes its turn and does nothing. One that breaks the fold does nothing either, and
// the document is made again without it.
//
// **invariant:** ops are in total order; the live document is always what folding
// them onto the document it was opened with gives; vv covers an op only when it
// covers all its sender had seen; Close is idempotent.
type MergeOpLog struct {
	doc Node
	// state is what ops have made of the document so far. It holds doc itself. Nil
	// until the first op, so a document nobody edits costs nothing.
	state *mergeState
	ops   []*mergeEntry
	known map[opStamp]bool // the ops in ops and held
	// held are ops whose sender had seen some that are not here yet, in total order.
	held []Op
	// aside are ops for another document than this (Origin), the latest: this
	// editor may be about to take that one over.
	aside []Op
	// checkpoints are earlier states, oldest first. The first holds the document as
	// it was opened, and no ops. Not to be changed: they share nodes and strips.
	checkpoints []mergeCheckpoint
	arrived     int // counts entries as they come
	// vv is the local version vector: highest folded LTS per author.
	// Local sends snapshot it into the op's Base, which tells receivers what
	// the sender saw.
	vv      map[string]uint64
	remotes []func(op Op)
	replica string // see SetReplica
	origin  uint64 // see Origin; 0 until the first op
	epoch   uint64 // see Epoch

	turn    opStamp     // the op whose turn it is
	hand    *mergeEntry // the op being folded: that one, or one that waited for it
	broken  []*mergeEntry
	refused int // ops that were not even recorded
}

// mergeEntry is one op as it was sent, and where it came in the order of arrival.
type mergeEntry struct {
	op   Op
	at   int
	void bool // no editor writes such an op (wellFormed)
	// broke is the turn at which folding op broke the fold. From then on it does
	// nothing. A late op ahead of that turn gives it another chance: whether an op
	// breaks must hang on the ops alone, not on when they came.
	broke opStamp
}

// mergeCheckpoint is the state after the first n ops.
type mergeCheckpoint struct {
	n     int
	state *mergeState
}

const (
	// checkpointEvery is how many ops apart the latest checkpoints are: how much
	// work an op that comes a little late can cause. Older ones are further apart
	// (thin).
	checkpointEvery = 64
	// heldMost and asideMost bound what a peer can make this log keep. A peer that
	// finds an op missing asks for it again.
	heldMost, asideMost = 1 << 16, 1 << 14
)

// NewMergeOpLog binds a merge log to doc.
func NewMergeOpLog(doc Node) *MergeOpLog {
	l := &MergeOpLog{}
	l.SetDoc(doc)
	return l
}

// SetReplica names the author of what is written here from now on, in place of the
// one an op comes with (Editor.Author), which goes on naming the person: whose undo
// steps, suggestions and comments they are. Somebody who has a document open twice is
// two writers, and peers tell ops apart by author and time, so each needs an id of its
// own. What a review writes (SyncReview) has the same id with a mark behind it.
func (l *MergeOpLog) SetReplica(id string) { l.replica = id }

// Origin names the document the ops count from: it is worked out of the text, the
// node ids and the marks doc had when it was opened, so people who open the same have
// the same without asking. Peers whose origins differ do not understand each other's
// ops; one of them takes over the document of the other (AdoptSnapshot).
func (l *MergeOpLog) Origin() uint64 {
	if l.origin != 0 {
		return l.origin
	}
	doc := l.doc
	if l.state != nil {
		doc = l.checkpoints[0].state.doc
	}
	origin := originOf(doc)
	if l.state != nil {
		l.origin = origin
	}
	return origin
}

func originOf(doc Node) uint64 {
	h := fnv.New64a()
	if doc != nil {
		data, _ := json.Marshal(encodeNode(doc)) // of maps, whose keys are sorted
		h.Write(data)
		if m := MetaOf(doc); m != nil {
			_, _ = io.WriteString(h, m.Block())
		}
	}
	return max(h.Sum64(), 1)
}

// Epoch counts the saves of the document that this log knows of. It says nothing
// about the ops: a host uses it to tell a new save from an old one.
func (l *MergeOpLog) Epoch() uint64 { return l.epoch }

// BeginNewEpoch counts a save made here, and returns the epoch to announce.
func (l *MergeOpLog) BeginNewEpoch() uint64 {
	l.epoch++
	return l.epoch
}

// AdoptEpoch takes over the count of a peer that has saved, and reports whether the
// save was news: duplicate announcements are none.
func (l *MergeOpLog) AdoptEpoch(e uint64) bool {
	if e <= l.epoch {
		return false
	}
	l.epoch = e
	return true
}

// VersionVector copies the local vector (highest applied LTS per author)
// for transport hellos; Missing answers a peer's.
func (l *MergeOpLog) VersionVector() map[string]uint64 { return l.snapshotVV() }

// Covers reports whether this log has every op that a peer with the version vector
// vv has.
func (l *MergeOpLog) Covers(vv map[string]uint64) bool {
	for author, at := range vv {
		if l.vv[author] < at {
			return false
		}
	}
	return true
}

// Missing returns the ops a peer with the version vector vv lacks, whoever wrote
// them, each behind those it needs. They are the log's own: a caller sends them, and
// changes nothing in them.
func (l *MergeOpLog) Missing(vv map[string]uint64) []Op {
	var out []Op
	for _, e := range l.ops {
		if e.op.LTS() > vv[e.op.Author()] {
			out = append(out, e.op)
		}
	}
	return out
}

// SetDoc rebinds the log to a freshly loaded tree (host reload path). Nothing of
// the ops so far means anything there, so the log starts over; the epoch, which
// counts saves, carries on.
func (l *MergeOpLog) SetDoc(doc Node) {
	l.doc, l.origin = doc, 0
	l.state, l.ops, l.checkpoints, l.arrived, l.aside, l.broken = nil, nil, nil, 0, nil, nil
	l.known, l.held, l.vv = map[opStamp]bool{}, nil, map[string]uint64{}
}

// snapshotVV copies the local version vector for an outgoing op.
func (l *MergeOpLog) snapshotVV() map[string]uint64 { return maps.Clone(l.vv) }

// observe records an op's stamp in the version vector.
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
	if l.replica != "" {
		who := l.replica
		if strings.HasSuffix(op.Author(), reviewer) {
			who += reviewer
		}
		setAuthor(op, who)
	}
	if n := len(l.ops); op.LTS() == 0 || n > 0 && !stampOf(l.ops[n-1].op).before(stampOf(op)) {
		setStamp(op, nextLamportTS())
	}
	// Local sends carry the sender's causality: fill a missing Base from
	// the version vector.
	if op.Base() == nil {
		op.SetBase(l.snapshotVV())
	}
	op.SetOrigin(l.Origin())
	if jn, ok := op.(*OpJoinNodes); ok && jn.LeftBlockID == "" {
		if parent, at := FindParent(l.doc, jn.RightBlockID); at > 0 {
			jn.LeftBlockID = parent.Children()[at-1].NodeID()
		}
	}
	if err := checkPlace(l.doc, op); err != nil {
		return err
	}
	if err := wellFormed(op, l.doc.NodeID()); err != nil {
		return err
	}
	e := &mergeEntry{op: cloneOp(op), at: l.arrived}
	var err error
	if !l.guard(func() { err = l.state.fold(op, true) }) {
		l.play(l.back(len(l.ops)), -1)
		return fmt.Errorf("%s: cannot be folded", op.Type())
	}
	if err != nil && !errors.Is(err, errRetired) {
		return err
	}
	l.arrived++
	l.ops = append(l.ops, e)
	l.known[stampOf(op)] = true
	l.observe(op)
	l.turn = stampOf(op)
	if !l.guard(l.retry) {
		l.play(l.back(len(l.ops)-1), -1)
	}
	l.checkpointAt(len(l.ops), checkpointEvery)
	for _, fn := range l.remotes {
		if fn != nil {
			fn(cloneOp(e.op))
		}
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

// setAuthor makes op somebody else's.
func setAuthor(op Op, who string) {
	switch o := op.(type) {
	case *OpInsertText:
		o.AuthorID = who
	case *OpDeleteRange:
		o.AuthorID = who
	case *OpReplaceRange:
		o.AuthorID = who
	case *OpSplitNode:
		o.AuthorID = who
	case *OpSplitRun:
		o.AuthorID = who
	case *OpJoinRuns:
		o.AuthorID = who
	case *OpJoinNodes:
		o.AuthorID = who
	case *OpInsertNode:
		o.AuthorID = who
	case *OpRemoveNode:
		o.AuthorID = who
	case *OpSetAttr:
		o.AuthorID = who
	case *OpSetMeta:
		o.AuthorID = who
	case *OpSetMetaBlock:
		o.AuthorID = who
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
//
// Every late op makes the log run again from where the op belongs. A host that has
// several at hand gives them to Converge, which does so once.
func (l *MergeOpLog) Receive(op Op) {
	if l.accept(op) {
		l.release()
	}
}

// Converge takes a set of ops at once and returns those that still wait for
// others. Same input set always yields the same tree: the permutation fuzzer asserts
// exactly this.
func (l *MergeOpLog) Converge(ops []Op) []Op {
	taken := map[Op]bool{}
	for _, op := range ops {
		if l.accept(op) {
			taken[op] = true
		}
	}
	if len(taken) == 0 {
		return nil
	}
	l.release()
	var left []Op
	for _, e := range l.state.waiting {
		if taken[e.op] {
			left = append(left, e.op)
		}
	}
	for _, op := range l.held {
		if taken[op] {
			left = append(left, op)
		}
	}
	return left
}

// accept takes a received op in, unless it is here, is for another document or has a
// stamp that cannot be. release folds it.
func (l *MergeOpLog) accept(op Op) bool {
	by := stampOf(op)
	if !saneStamp(op) {
		l.refused++
		return false
	}
	l.begin()
	if o := op.Origin(); o != 0 && o != l.Origin() {
		if len(l.aside) >= asideMost {
			l.aside = slices.Delete(l.aside, 0, asideMost/4)
		}
		l.aside = append(l.aside, op)
		return false
	}
	if l.known[by] {
		return false
	}
	ObserveLTS(op.LTS())
	if len(l.held) >= heldMost && !l.Covers(op.Base()) {
		l.refused++
		return false
	}
	l.known[by] = true
	at := sort.Search(len(l.held), func(i int) bool { return by.before(stampOf(l.held[i])) })
	l.held = slices.Insert(l.held, at, op)
	return true
}

// release folds the ops of held that have what their senders had seen. An op comes
// after all of that (saneStamp), so going through them once, in order, finds them all.
// It goes on until nothing moves for the sake of ops that name one nobody wrote: a
// later one stands for that, and which come free must not hang on how they came.
func (l *MergeOpLog) release() {
	folded := len(l.ops)
	from := folded
	for n := -1; n != len(l.held); {
		n = len(l.held)
		l.held = slices.DeleteFunc(l.held, func(op Op) bool {
			if !l.Covers(op.Base()) {
				return false
			}
			by := stampOf(op)
			at := sort.Search(len(l.ops), func(i int) bool { return by.before(stampOf(l.ops[i].op)) })
			l.ops = slices.Insert(l.ops, at, &mergeEntry{op: op, at: l.arrived, void: wellFormed(op, l.doc.NodeID()) != nil})
			l.arrived++
			l.observe(op)
			from = min(from, at)
			return true
		})
	}
	if len(l.ops) > folded {
		l.foldFrom(from, folded)
	}
}

// begin makes the state, and the checkpoint before the first op.
func (l *MergeOpLog) begin() {
	if l.state != nil {
		return
	}
	l.state = newMergeState(l.doc)
	l.checkpoints = []mergeCheckpoint{{0, l.state.keep(nil)}}
}

// foldFrom brings the document in line with ops, of which those from at on are
// new or have moved. folded is how many ops there were when it last was.
func (l *MergeOpLog) foldFrom(at, folded int) {
	late, from := -1, at
	if at < folded {
		// Most likely the next one to come late belongs right behind this one.
		late = at + 1
		turn := stampOf(l.ops[at].op)
		l.broken = slices.DeleteFunc(l.broken, func(e *mergeEntry) bool {
			again := !e.broke.before(turn)
			if again {
				e.broke = opStamp{}
			}
			return again
		})
		from = l.back(at)
	}
	l.play(from, late)
}

// play folds the ops from at on onto state, and makes the live document what comes
// of it. late is as in run.
func (l *MergeOpLog) play(from, late int) {
	for !l.guard(func() { l.run(from, late) }) {
		at, _ := slices.BinarySearchFunc(l.ops, l.turn, func(e *mergeEntry, s opStamp) int {
			return opOrder(e.op.LTS(), e.op.Author(), s.hlc, s.author)
		})
		from = l.back(at)
	}
	if st := l.state; st.doc != l.doc {
		graft(l.doc, st.doc)
		st.doc = l.doc
	}
	l.checkpointAt(len(l.ops), checkpointEvery)
}

// back makes state a copy of the last checkpoint with no more than n ops, and
// returns how many it has.
func (l *MergeOpLog) back(n int) int {
	i := len(l.checkpoints) - 1
	for i > 0 && l.checkpoints[i].n > n {
		i--
	}
	l.checkpoints = l.checkpoints[:i+1]
	l.state = l.checkpoints[i].state.clone()
	return l.checkpoints[i].n
}

// run folds the ops from at on, and keeps checkpoints on the way: one after late ops
// too.
func (l *MergeOpLog) run(at, late int) {
	for i, e := range l.ops[at:] {
		l.turn = stampOf(e.op)
		if l.try(e) {
			l.retry()
		} else {
			l.state.waiting = append(l.state.waiting, e)
		}
		if n := at + i + 1; n == late {
			l.checkpointAt(n, checkpointEvery/8)
		} else if n < len(l.ops) {
			l.checkpointAt(n, checkpointEvery)
		}
	}
}

// guard runs fn, which folds ops, and reports whether it came through. When it did
// not, the op it broke at is marked, and the state is not fit for use.
func (l *MergeOpLog) guard(fn func()) (ok bool) {
	l.hand = nil
	defer func() {
		if ok {
			return
		}
		_ = recover()
		l.refused++
		if e := l.hand; e != nil {
			e.broke = l.turn
			l.broken = append(l.broken, e)
		}
	}()
	fn()
	return true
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

// try folds one op and reports false when it names a node that nobody here has heard
// of. That one waits.
func (l *MergeOpLog) try(e *mergeEntry) bool {
	if e.void || e.broke != (opStamp{}) && !l.turn.before(e.broke) {
		return true
	}
	l.hand = e
	return !errors.Is(l.state.fold(e.op, false), errUnknownNode)
}

// checkpointAt keeps a copy of the state, which holds the first n ops, when the
// last copy is at least every ops back.
func (l *MergeOpLog) checkpointAt(n, every int) {
	last := l.checkpoints[len(l.checkpoints)-1]
	if n-last.n < every {
		return
	}
	l.checkpoints = append(l.checkpoints, mergeCheckpoint{n, l.state.keep(last.state)})
	l.thin()
}

// thin drops checkpoints so that the gaps between them grow with their age: going
// back to any op costs no more than half as much again as there are ops behind it,
// for a number of copies that hardly grows with the log.
func (l *MergeOpLog) thin() {
	c := l.checkpoints
	total := c[len(c)-1].n
	for i := len(c) - 2; i > 0; i-- {
		if c[i+1].n-c[i-1].n <= max(checkpointEvery, (total-c[i+1].n)/2) {
			c = slices.Delete(c, i, i+1)
		}
	}
	l.checkpoints = c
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
	entries := slices.DeleteFunc(slices.Clone(l.ops), func(e *mergeEntry) bool { return waiting[e] || e.void })
	slices.SortFunc(entries, func(a, b *mergeEntry) int { return a.at - b.at })
	out := make([]Op, len(entries))
	for i, e := range entries {
		out[i] = e.op
	}
	return out
}

// Close is idempotent; it drops remotes.
func (l *MergeOpLog) Close() { l.remotes = nil }

// Pending returns the count of ops that wait for others. One that stays above zero
// is a sign of ops that got lost on the way.
func (l *MergeOpLog) Pending() int {
	n := 0
	if l.state != nil {
		n = len(l.state.waiting)
	}
	return n + len(l.held)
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
