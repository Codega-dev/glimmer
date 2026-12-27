package editors

import (
	"fmt"
	"slices"
	"strings"
)

// Bringing an open editor in line with a review somebody else has changed.
//
// In a document of its own (LocalOpLog) it changes the tree without ops. Nodes a
// change touches get ids worked out from the ids that were there. What it leaves
// alone keeps its ids, and with them the caret and the undo steps, and what the undo
// steps say of the rest is put right when they are used (syncedNodes). In a shared one
// it writes ops (viaOps), and the merge log looks after the undo steps.

// syncedNodes remembers what SyncReview did to nodes that undo steps, made
// before it, still name. It stays empty in a shared document.
//
// **invariant:** the pieces of a cut run, in order, hold the text the run would
// have now, and nothing a suggestion added.
type syncedNodes struct {
	gen   int                   // calls so far that changed the tree
	cuts  map[string]cutRun     // a run that is gone, by its id
	added map[string]int        // a node a call put in → that call's gen
	steps map[*OpInsertNode]int // an undo step's insertion → the gen it was made in
}

type cutRun struct {
	gen    int
	pieces []string
}

// SyncReview brings the threads and suggestion marks of an open document in
// line with r, the whole review state it should show now: marks r does not have
// go, as if declined, marks it has are put in, and the threads of Comments
// become r's. It returns what found no place, which the editor keeps for the
// next SavePoint, as LoadReview does.
//
// It is not an edit. Source() is the same before and after, so text that is not
// saved stays, and stays unsaved. The caret stays in the text it was in. Undo
// keeps its steps, and undoing one leaves r's marks alone.
//
// In a shared document peers get the marks as ops. A host still calls it on each of
// them, for the threads: whoever comes first writes the ops, those who come later
// find the marks there, and when several do it at once it counts once.
//
// r must hold what this editor should keep. A host that has changes of its own
// to send takes r from RebaseReview.
func (e *Editor) SyncReview(r Review) Review {
	if e.Doc == nil {
		return Review{}
	}
	wasPending := e.savedPending == e.pendingState()
	places := map[string]ReviewAnchor{}
	for _, t := range newExtractor(e.Doc, e.heldReview).threads(e.Comments) {
		places[t.ID] = t.Anchor
	}

	_, want := reviewIndex(r)
	for id := range r.Removed {
		delete(want, id)
	}
	changed := false
	l, shared := e.OpLog.(*MergeOpLog)
	var here func(ReviewAnchor) ReviewAnchor
	var unplaced []ReviewSuggestion
	change := func() {
		x := newExtractor(e.Doc, e.heldReview)
		for i, it := range x.items {
			w, ok := want[it.ID]
			if ok && sameSuggested(it, w) {
				delete(want, it.ID)
				e.restamp(x.in[i], w)
				continue
			}
			changed = true
			if ok && shared && e.reword(it, w, x.in[i]) {
				delete(want, it.ID)
				continue
			}
			e.dropSuggestion(it.ID, x.from[i], x.in[i])
		}
		here = e.anchorsHere()
		var add []ReviewSuggestion
		as := map[string]ReviewSuggestion{}
		for _, s := range r.Suggestions {
			if _, ok := want[s.ID]; ok {
				as[s.ID] = s
				s.Anchor = here(s.Anchor)
				add = append(add, s)
			}
		}
		unplaced = e.placeSuggestions(add)
		for i, s := range unplaced {
			unplaced[i] = as[s.ID] // as it was stored
		}
		changed = changed || len(unplaced) < len(add)
	}
	landed := e.landed
	if shared {
		landed, e.Selection = e.viaOps(l, change)
	} else {
		change()
		e.Selection = Range{Anchor: landed(e.Selection.Anchor), Focus: landed(e.Selection.Focus)}
	}

	e.heldReview = Review{Suggestions: unplaced, Removed: r.Removed}
	e.heldReview.Comments = e.syncThreads(r, places, here, changed)
	if changed {
		e.storedMarksAt = landed(e.storedMarksAt)
		for i, d := range e.Diagnostics {
			if d.InBody() {
				e.Diagnostics[i].Range = Range{Anchor: landed(d.Range.Anchor), Focus: landed(d.Range.Focus)}
			}
		}
		// A check that is out names nodes that may be gone.
		e.validateGen++
		e.framesSinceEdit = 0
		e.dismissHover()
		e.invalidateLayout()
	}
	if wasPending && !e.ReviewApart {
		// What is stored now is r beside the saved text.
		saved := e.Flavor.Parse(e.savedBaseline)
		ApplyReview(saved, r)
		e.savedPending = e.pendingStateOf(saved)
	}
	e.publishDirty()
	e.Repaint()
	return e.heldReview
}

// anchorsHere answers a function that turns an anchor written for the saved text
// into one for the text as it stands with what has been typed since. Quotes
// alone may not find a place in a paragraph that is being written; where it was
// in the saved text, and what has changed around it, does. An anchor whose own
// text has changed comes back as it was, and so does one that has no place in
// the saved text.
func (e *Editor) anchorsHere() func(ReviewAnchor) ReviewAnchor {
	if e.Source() == e.savedBaseline {
		return func(a ReviewAnchor) ReviewAnchor { return a }
	}
	var was, now *reviewText
	blocks := map[int]int{}
	load := func() {
		was, now = readReviewText(e.Flavor.Parse(e.savedBaseline)), readReviewText(e.Doc)
		sigs := func(t *reviewText) []string {
			out := make([]string, len(t.blocks))
			for i, b := range t.blocks {
				out[i] = b.own
			}
			return out
		}
		a, b := 0, 0
		same := func(to int) {
			for ; a < to; a, b = a+1, b+1 {
				blocks[a] = b
			}
		}
		for _, ed := range diffLines(sigs(was), sigs(now)) {
			same(ed.start)
			if ed.end-ed.start == ed.bEnd-ed.bStart {
				same(ed.end) // each was written on, as far as can be told
			}
			a, b = ed.end, ed.bEnd
		}
		same(len(was.blocks))
	}
	runes := func(b *textBlock) []string {
		out := make([]string, len(b.text))
		for i, r := range b.text {
			out[i] = string(r)
		}
		return out
	}
	return func(an ReviewAnchor) ReviewAnchor {
		if an.Block == docHint || an.In != "" {
			return an
		}
		if was == nil {
			load()
		}
		if _, ok := now.locate(an); ok {
			return an
		}
		sp, ok := was.locate(an)
		if !ok {
			return an
		}
		bi, ok := blocks[sp.block]
		if !ok {
			return an
		}
		from, to := sp.from, sp.to
		shift := 0
		for _, ed := range diffLines(runes(was.blocks[sp.block]), runes(now.blocks[bi])) {
			if ed.start >= to && (ed.start > from || from != to) || ed.start > to {
				break
			}
			if ed.end > from {
				return an // the text itself has changed
			}
			shift = ed.bEnd - ed.end
		}
		if an.Before+an.Quote+an.After == "" {
			return now.anchorBlock(bi)
		}
		return now.anchorAt(bi, from+shift, to+shift)
	}
}

// restamp gives the marks of one suggestion the id, author and times it has in
// w.
func (e *Editor) restamp(leaves []Node, w ReviewSuggestion) {
	for _, l := range leaves {
		marks := suggestMarks(l)
		for i, m := range marks {
			// The id differs when undo brought back one that was removed.
			if m.isOneOf(map[string]bool{w.ID: true}) {
				clash := l.Attr(clashAttr)
				marks[i].ID, marks[i].By, marks[i].At, marks[i].Updated = w.ID, w.By, w.At, w.Updated
				setAttrs(l, markAttrs(marks))
				if clash != nil {
					l.SetAttr(clashAttr, clash)
				}
				break
			}
		}
	}
}

// dropSuggestion takes one suggestion out of the tree as declining it would.
func (e *Editor) dropSuggestion(id string, block Node, leaves []Node) {
	alone := pendingOnly(block)
	for _, l := range leaves {
		marks := suggestMarks(l)
		if len(marks) == 0 {
			continue
		}
		if marks[0].Kind == suggestDel {
			setAttrs(l, markAttrs(slices.DeleteFunc(marks, func(m suggestMark) bool { return m.isOneOf(map[string]bool{id: true}) })))
			continue
		}
		at := slices.Index(block.Children(), l)
		if at < 0 {
			continue
		}
		block.RemoveChildAt(at)
		e.leave(l, block, at)
	}
	if !alone || hasSuggestions(block) {
		if len(block.Children()) == 0 {
			block.AppendChild(e.syncedRun("blank", block.NodeID()))
		}
		return
	}
	// Nothing else held the block up.
	for block != nil && block != e.Doc {
		parent, at := FindParent(e.Doc, block.NodeID())
		if parent == nil {
			return
		}
		parent.RemoveChildAt(at)
		if e.Selection.Anchor.NodeID == "" || FindNode(block, e.Selection.Anchor.NodeID) != nil || FindNode(block, e.Selection.Focus.NodeID) != nil {
			p := FirstPosition(e.Doc)
			if prev := LeavesInOrder(parent); at > 0 && len(prev) > 0 {
				last := prev[len(prev)-1]
				if kids := LeavesInOrder(parent.Children()[at-1]); len(kids) > 0 {
					last = kids[len(kids)-1]
				}
				p = Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
			}
			e.Selection = Range{Anchor: p, Focus: p}
		}
		if len(parent.Children()) > 0 {
			return
		}
		block = parent
	}
	if len(e.Doc.Children()) == 0 {
		p := NewParagraphNode()
		baseOf(p).id = syncedID("blank", e.Doc.NodeID(), 0)
		p.AppendChild(e.syncedRun("blank", p.NodeID()))
		e.Doc.AppendChild(p)
		first := FirstPosition(e.Doc)
		e.Selection = Range{Anchor: first, Focus: first}
	}
}

// leave moves a caret that stood in l, which was child at of block, beside it.
func (e *Editor) leave(l, block Node, at int) {
	move := func(p Position) Position {
		if p.NodeID != l.NodeID() {
			return p
		}
		kids := block.Children()
		if at > 0 {
			return Position{NodeID: kids[at-1].NodeID(), Offset: kids[at-1].RuneCount()}
		}
		if at < len(kids) {
			return Position{NodeID: kids[at].NodeID()}
		}
		n := e.syncedRun("blank", block.NodeID())
		block.AppendChild(n)
		return Position{NodeID: n.NodeID()}
	}
	e.Selection.Anchor, e.Selection.Focus = move(e.Selection.Anchor), move(e.Selection.Focus)
}

func syncedID(kind, from string, n int) string {
	return fmt.Sprintf("r-%s", reviewHash(kind, from, fmt.Sprint(n)))
}

func (e *Editor) syncedRun(kind, from string) Node {
	n := NewTextRunNode("")
	baseOf(n).id = syncedID(kind, from, 0)
	return n
}

// placeSuggestions puts sugs in the tree without ops and returns the ones with
// no place.
func (e *Editor) placeSuggestions(sugs []ReviewSuggestion) (unplaced []ReviewSuggestion) {
	if len(sugs) == 0 {
		return nil
	}
	before := map[string][]Node{} // the leaves of each block
	known := map[Node]bool{}
	walkNodes(e.Doc, func(n Node) bool {
		known[n] = true
		if holdsLeaves(n) {
			before[n.NodeID()] = slices.Clone(n.Children())
		}
		return true
	})
	unplaced = applySuggestions(e.Doc, sugs)
	if len(unplaced) == len(sugs) {
		return unplaced
	}

	s := &e.synced
	if s.cuts == nil {
		s.cuts, s.added, s.steps = map[string]cutRun{}, map[string]int{}, map[*OpInsertNode]int{}
	}
	for _, stacks := range []map[string][]undoGroup{e.History.undos, e.History.redos} {
		for _, stack := range stacks {
			for _, group := range stack {
				for _, op := range group {
					if in, ok := op.(*OpInsertNode); ok {
						if _, had := s.steps[in]; !had {
							s.steps[in] = s.gen
						}
					}
				}
			}
		}
	}
	s.gen++
	walkNodes(e.Doc, func(n Node) bool {
		if !known[n] {
			e.nameNew(n)
			return false
		}
		if !holdsLeaves(n) {
			return true
		}
		e.nameCuts(n, before[n.NodeID()], known)
		return false
	})
	return unplaced
}

// nameNew gives the nodes of a block that a suggestion brought their ids, from
// that of the suggestion.
func (e *Editor) nameNew(top Node) {
	id := top.NodeID()
	for _, l := range LeavesInOrder(top) {
		if ms := suggestMarks(l); len(ms) > 0 {
			id = ms[0].ID
			break
		}
	}
	n := 0
	walkNodes(top, func(x Node) bool {
		baseOf(x).id = syncedID("new", id, n)
		e.synced.added[x.NodeID()] = e.synced.gen
		n++
		return true
	})
}

// nameCuts gives the new leaves of a block that stood before their ids: the
// pieces of a run from the run's, the text of a suggestion from the
// suggestion's.
func (e *Editor) nameCuts(block Node, old []Node, known map[Node]bool) {
	s := &e.synced
	kids := block.Children()
	i := 0
	put := func(n Node, kind, from string, k int) {
		baseOf(n).id = syncedID(kind, from, k)
	}
	added := map[string]int{}
	pending := func(n Node) bool {
		// A new leaf that is a pending insertion is a suggestion's own text,
		// unless it was cut out of one that was there.
		return !known[n] && suggestKind(n) == suggestIns
	}
	blanks := 0
	fresh := func(n Node) {
		if ms := suggestMarks(n); len(ms) > 0 && ms[0].Kind == suggestIns {
			put(n, "ins", ms[0].ID, added[ms[0].ID])
			added[ms[0].ID]++
		} else {
			put(n, "pad", block.NodeID(), blanks)
			blanks++
		}
		s.added[n.NodeID()] = s.gen
	}
	for _, x := range old {
		if slices.Contains(kids, x) {
			for ; i < len(kids) && kids[i] != x; i++ {
				fresh(kids[i])
			}
			i++
			continue
		}
		wasIns := suggestKind(x) == suggestIns
		var pieces []string
		left := x.RuneCount()
		for ; i < len(kids) && left > 0; i++ {
			n := kids[i]
			if pending(n) && !wasIns || n.RuneCount() == 0 {
				fresh(n)
				continue
			}
			put(n, "cut", x.NodeID(), len(pieces))
			pieces = append(pieces, n.NodeID())
			left -= n.RuneCount()
		}
		s.cuts[x.NodeID()] = cutRun{s.gen, pieces}
	}
	for ; i < len(kids); i++ {
		if !known[kids[i]] {
			fresh(kids[i])
		}
	}
}

// syncThreads makes the threads of Comments r's, in the store that is there, and
// returns those with no place. places are where the threads this editor had
// stood, here turns an anchor of the saved text into one of this text, and moved says that the tree has changed since.
func (e *Editor) syncThreads(r Review, places map[string]ReviewAnchor, here func(ReviewAnchor) ReviewAnchor, moved bool) (orphans []ReviewThread) {
	if e.Comments == nil {
		if len(r.Comments) == 0 {
			return nil
		}
		e.Comments = NewCommentStore()
	}
	old := e.Comments.threads
	next := NewCommentStore()
	var at *threadPlacer
	place := func(a ReviewAnchor) (CommentAnchor, bool) {
		if at == nil {
			at = &threadPlacer{t: readReviewText(e.Doc)}
		}
		return at.place(a)
	}
	for _, t := range r.Comments {
		if _, gone := r.Removed[t.ID]; gone {
			continue
		}
		th := old[t.ID]
		saved := t.Anchor
		if th == nil {
			th = &CommentThread{ID: t.ID}
		} else if here, ok := places[t.ID]; ok {
			saved = here
		}
		fresh := old[t.ID] == nil
		if !fresh {
			_, status := e.Comments.Resolve(th, e.Doc)
			fresh = moved || status == AnchorOrphaned
		}
		if fresh {
			anchor, ok := place(saved)
			if !ok {
				if a := here(t.Anchor); a != saved {
					anchor, ok = place(a)
				}
			}
			if !ok {
				anchor = CommentAnchor{Before: saved.Before, Target: saved.Quote, After: saved.After}
				orphans = append(orphans, t)
			}
			th.Anchor = anchor
		}
		th.Anchor.saved = &saved
		th.Open, th.Author, th.Text, th.At, th.Updated = t.Open, t.Author, t.Text, t.At, t.Updated
		th.Replies = nil
		for _, rp := range t.Replies {
			if _, gone := r.Removed[rp.ID]; !gone {
				th.Replies = append(th.Replies, CommentReply{ID: rp.ID, Author: rp.Author, Text: rp.Text, At: rp.At})
			}
		}
		next.put(th)
	}
	// The same store, which a host's margin holds.
	*e.Comments = *next
	return orphans
}

// ReattachComments finds the threads again whose surroundings an edit has
// changed, by what still stands of the quotes, and reports whether it did. A
// margin calls it before it shows a thread as having lost its place. A thread
// whose own text was edited stays without one.
func (e *Editor) ReattachComments() bool {
	if e.Comments == nil || e.Doc == nil {
		return false
	}
	var lost []*CommentThread
	stale := false
	for _, th := range e.Comments.Threads() {
		if _, status := e.Comments.Resolve(th, e.Doc); status == AnchorOrphaned {
			lost = append(lost, th)
		} else if th.Anchor.saved == nil {
			stale = true
		}
	}
	if len(lost) == 0 && !stale {
		return false
	}
	at := &threadPlacer{t: readReviewText(e.Doc)}
	found := false
	for _, th := range lost {
		if th.Anchor.saved == nil {
			continue
		}
		if a, ok := at.place(*th.Anchor.saved); ok {
			th.Anchor, found, stale = a, true, true
		}
	}
	if stale {
		x := newExtractor(e.Doc, e.heldReview)
		for _, t := range x.threads(e.Comments) {
			th := e.Comments.Get(t.ID)
			if _, status := e.Comments.Resolve(th, e.Doc); status != AnchorOrphaned {
				a := t.Anchor
				th.Anchor.saved = &a
			}
		}
	}
	return found
}

// landed is where p is now, when SyncReview has cut the run it is in.
func (e *Editor) landed(p Position) Position {
	c, ok := e.synced.cuts[p.NodeID]
	if !ok || FindNode(e.Doc, p.NodeID) != nil {
		return p
	}
	var last Position
	for _, id := range c.pieces {
		for _, l := range e.piecesOf(id) {
			n := l.RuneCount()
			// At a seam text that is typed belongs to the unmarked side.
			if p.Offset < n || p.Offset == n && suggestKind(l) == "" {
				return Position{NodeID: l.NodeID(), Offset: p.Offset}
			}
			p.Offset -= n
			last = Position{NodeID: l.NodeID(), Offset: n}
		}
	}
	if last.NodeID == "" {
		return p
	}
	return last
}

// piecesOf are the leaves that stand for node id now: itself, or what it was cut
// into, however often.
func (e *Editor) piecesOf(id string) []Node {
	if n := FindNode(e.Doc, id); n != nil {
		return []Node{n}
	}
	var out []Node
	for _, p := range e.synced.cuts[id].pieces {
		out = append(out, e.piecesOf(p)...)
	}
	return out
}

// routed is an undo step's op for the tree as SyncReview has left it: the op
// itself, or what it comes to on the pieces of a run that was cut.
func (e *Editor) routed(op Op) []Op {
	if e.synced.gen == 0 {
		return []Op{op}
	}
	isCut := func(id string) bool {
		_, ok := e.synced.cuts[id]
		return ok && FindNode(e.Doc, id) == nil
	}
	// del is one deletion for each piece that [a,b) of the run covers.
	del := func(id string, a, b int, author string) []Op {
		var out []Op
		at := 0
		for _, l := range e.piecesOf(id) {
			n := l.RuneCount()
			lo, hi := max(a-at, 0), min(b-at, n)
			at += n
			if lo < hi {
				out = append(out, &OpDeleteRange{Range: Range{Anchor: Position{NodeID: l.NodeID(), Offset: lo}, Focus: Position{NodeID: l.NodeID(), Offset: hi}},
					AuthorID: author, Stamp: nextLamportTS()})
			}
		}
		return out
	}
	span := func(r Range) (a, b int) {
		a, b = r.Anchor.Offset, r.Focus.Offset
		return min(a, b), max(a, b)
	}
	switch o := op.(type) {
	case *OpInsertText:
		if isCut(o.NodeID) {
			p := e.landed(Position{NodeID: o.NodeID, Offset: o.Offset})
			return []Op{&OpInsertText{NodeID: p.NodeID, Offset: p.Offset, Text: o.Text, AuthorID: o.AuthorID, Stamp: nextLamportTS()}}
		}
	case *OpDeleteRange:
		if id := o.Range.Anchor.NodeID; isCut(id) && id == o.Range.Focus.NodeID {
			a, b := span(o.Range)
			return del(id, a, b, o.AuthorID)
		}
	case *OpReplaceRange:
		if id := o.Range.Anchor.NodeID; isCut(id) && id == o.Range.Focus.NodeID {
			a, b := span(o.Range)
			p := e.landed(Position{NodeID: id, Offset: a})
			// The deletions come after the point, or start at it.
			in := &OpInsertText{NodeID: p.NodeID, Offset: p.Offset, Text: o.NewText, AuthorID: o.AuthorID, Stamp: nextLamportTS()}
			return append(del(id, a, b, o.AuthorID), in)
		}
	case *OpSetAttr:
		if isCut(o.NodeID) {
			var out []Op
			for _, l := range e.piecesOf(o.NodeID) {
				if isSuggestAttr(o.Key) && suggestKind(l) != "" {
					continue
				}
				out = append(out, &OpSetAttr{NodeID: l.NodeID(), Key: o.Key, Value: o.Value, AuthorID: o.AuthorID, Stamp: nextLamportTS()})
			}
			return out
		}
	case *OpRemoveNode:
		if isCut(o.NodeID) {
			var out []Op
			for _, l := range e.piecesOf(o.NodeID) {
				out = append(out, &OpRemoveNode{NodeID: l.NodeID(), AuthorID: o.AuthorID, Stamp: nextLamportTS()})
			}
			return out
		}
	case *OpInsertNode:
		if gen, ok := e.synced.steps[o]; ok && gen < e.synced.gen {
			cp := *o
			cp.Index = e.indexNow(FindNode(e.Doc, o.ParentID), o.Index, gen)
			return []Op{&cp}
		}
	}
	return []Op{op}
}

// rerun does an undo step's op that joins or splits runs when SyncReview has cut
// them up, marked one, or put something between them, and returns its inverse; nil when the op
// can go its own way. The runs are made whole for it, and lose the suggestions of
// others that are in them: keepSynced puts those back.
func (e *Editor) rerun(op Op) (inverse Op) {
	if e.synced.gen == 0 {
		return nil
	}
	switch o := op.(type) {
	case *OpJoinRuns:
		left, right := e.piecesOf(o.LeftID), e.piecesOf(o.RightID)
		if len(left) == 0 || len(right) == 0 {
			return nil
		}
		parent, at := FindParent(e.Doc, right[0].NodeID())
		if at > 0 && parent.Children()[at-1] == left[0] && left[0].NodeID() == o.LeftID && right[0].NodeID() == o.RightID && slices.Equal(suggestMarks(left[0]), suggestMarks(right[0])) {
			return nil
		}
		n := e.settled(o.LeftID, left)
		size := n.RuneCount()
		n.SetText(n.Text() + e.settled(o.RightID, right).Text())
		e.rewrite(append(left, right...), o.AuthorID, n)
		return &OpSplitRun{LeafID: o.LeftID, Offset: size, NewLeafID: o.RightID, AuthorID: o.AuthorID, Stamp: nextLamportTS()}
	case *OpSplitRun:
		pieces := e.piecesOf(o.LeafID)
		if len(pieces) == 0 || FindNode(e.Doc, o.LeafID) != nil {
			return nil
		}
		left := e.settled(o.LeafID, pieces)
		text := []rune(left.Text())
		at := min(max(o.Offset, 0), len(text))
		right := cloneTextRunWithText(left, string(text[at:]))
		baseOf(right).id = o.NewLeafID
		left.SetText(string(text[:at]))
		e.rewrite(pieces, o.AuthorID, left, right)
		return &OpJoinRuns{LeftID: o.LeafID, RightID: o.NewLeafID, AuthorID: o.AuthorID, Stamp: nextLamportTS()}
	}
	return nil
}

// cutInverse is the inverse of an undo step's op on a run that SyncReview has cut
// up, in terms of that run: its pieces may be others by the time it is used. Nil
// for any other op.
func (e *Editor) cutInverse(op Op) Op {
	var id string
	switch o := op.(type) {
	case *OpInsertText:
		id = o.NodeID
	case *OpDeleteRange:
		id = o.Range.Anchor.NodeID
	case *OpReplaceRange:
		id = o.Range.Anchor.NodeID
	case *OpSetAttr:
		id = o.NodeID
	}
	if _, ok := e.synced.cuts[id]; !ok || FindNode(e.Doc, id) != nil {
		return nil
	}
	pieces := e.piecesOf(id)
	if len(pieces) == 0 {
		return nil
	}
	return op.Inverse(e.settled(id, pieces))
}

// settled is the run id as it would be had SyncReview not cut it: the text of its
// pieces, without the suggestions of others on them.
func (e *Editor) settled(id string, pieces []Node) Node {
	n := pieces[0].Clone()
	baseOf(n).id = id
	var text strings.Builder
	for _, l := range pieces {
		text.WriteString(l.Text())
	}
	n.SetText(text.String())
	setAttrs(n, markAttrs(slices.DeleteFunc(suggestMarks(n), func(m suggestMark) bool { return m.By != e.Author })))
	return n
}

// rewrite puts runs in the place of pieces, siblings in order, and of the suggested
// text between them.
func (e *Editor) rewrite(pieces []Node, author string, runs ...Node) {
	parent, from := FindParent(e.Doc, pieces[0].NodeID())
	to := slices.Index(parent.Children(), pieces[len(pieces)-1])
	for i := to; i >= from; i-- {
		_ = e.OpLog.Apply(&OpRemoveNode{NodeID: parent.Children()[i].NodeID(), AuthorID: author, Stamp: nextLamportTS()})
	}
	for i, n := range runs {
		_ = e.OpLog.Apply(&OpInsertNode{ParentID: parent.NodeID(), Index: from + i, Inserted: n, AuthorID: author, Stamp: nextLamportTS()})
	}
}

// indexNow is where child at of parent is, for an at counted before the calls of
// SyncReview after gen put nodes in and cut runs up.
func (e *Editor) indexNow(parent Node, at, gen int) int {
	if parent == nil {
		return at
	}
	root := map[string]string{} // piece → the run it was cut from after gen
	var trace func(id, top string)
	trace = func(id, top string) {
		root[id] = top
		for _, p := range e.synced.cuts[id].pieces {
			trace(p, top)
		}
	}
	for id, c := range e.synced.cuts {
		if c.gen > gen && root[id] == "" {
			trace(id, id)
		}
	}
	kids := parent.Children()
	last := ""
	for i, n := range kids {
		if e.synced.added[n.NodeID()] > gen {
			continue
		}
		if r := root[n.NodeID()]; r != "" {
			if r == last {
				continue
			}
			last = r
		} else {
			last = ""
		}
		if at == 0 {
			return i
		}
		at--
	}
	return len(kids)
}

// keepSynced puts back the suggestions of had that undoing a step made before
// they arrived has taken out of the tree with the text around them. As in
// SyncReview that is no edit: redo, whose steps are in produced, leaves them alone.
func (e *Editor) keepSynced(had []ReviewSuggestion, produced undoGroup) {
	now := map[string]bool{}
	for _, s := range newExtractor(e.Doc, Review{}).items {
		now[s.ID] = true
	}
	var gone []ReviewSuggestion
	for _, s := range had {
		if !now[s.ID] && s.By != e.Author {
			gone = append(gone, s)
		}
	}
	for _, op := range produced {
		if in, ok := op.(*OpInsertNode); ok {
			e.synced.steps[in] = e.synced.gen
		}
	}
	unplaced := e.placeSuggestions(gone)
	e.heldReview.Suggestions = append(slices.Clip(e.heldReview.Suggestions), unplaced...)
}
