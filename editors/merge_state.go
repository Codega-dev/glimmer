package editors

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// mergeState is what a set of ops, taken one by one in their total order, makes
// of a document. It holds the document and what is needed to understand an op
// written against an earlier one.
//
// A node that is removed goes to the trash, not away: undoing the removal, or
// moving the node (which is a removal and an insertion), brings the same node
// back under its own id, and with it what others have written in it in the
// meantime. The node lives again only when the insertion had seen every removal
// that is still in force, so somebody else's concurrent removal holds.
//
// **invariant:** the state depends on the ops and their order alone; every node
// id is in the document and the trash together at most once; the strip of a node's
// children, where there is one, lists the children the node has.
type mergeState struct {
	doc   Node
	trash []Node
	// was is each trashed node as it stood when it was removed.
	was map[string]Node
	// gone holds the removals in force of each id. An id with an empty list has
	// been here and is, or was, brought back.
	gone map[string][]opStamp
	// born is the op that made each node the document was not opened with.
	born map[string]opStamp
	// text finds the strip a leaf's text is in, kids that of a node's children.
	// A leaf or node has none until an op needs it.
	text map[string]*strip
	kids map[string]*strip
	// touched holds, for each node, the last op of each author that changed what
	// it holds.
	touched map[string][]opStamp
	// wants holds, for a node that an insertion could not bring back because of
	// somebody else's removal, that insertion. When the other one turns out to have
	// moved the node too, and to have lost the node it was in, it goes there.
	wants map[string]*OpInsertNode
	// joins holds, for a paragraph that is away, a join that puts another behind
	// it. tails holds, for one that was broken in two while away, what was broken
	// off. Both come into force when it is back.
	joins map[string]*OpJoinNodes
	tails map[string][]string
	// hidden names the paragraph that a run is in which goes with a removal still
	// in force: joining put it there after somebody else had removed it.
	hidden map[string]string
	// styled holds who set which attribute of a node, the last time of each author.
	styled map[string][]style
	// cutoffs holds, for a run or a paragraph, those that were cut off it and are
	// something still, the latest, which is the nearest, last.
	cutoffs map[string][]string
	// heirs holds, for a block, the one its remover put in its place: a paragraph
	// becomes code by that.
	heirs map[string]string
	// heirOps holds the op that put in the one in heirs.
	heirOps map[string]*OpInsertNode
	// opened is what kind of node each id had that the document was opened with, never
	// written to, and kinds that of the others.
	opened, kinds map[string]nodeKind
	// twins holds, for an op, others that say the very same (twin).
	twins map[opStamp][]opStamp
	// inHand are the nodes an insertion has taken out and not put back yet.
	inHand []Node
	// waiting are the ops that name a node nobody here has heard of yet.
	waiting []*mergeEntry
}

func newMergeState(doc Node) *mergeState {
	opened := map[string]nodeKind{}
	walkNodes(doc, func(n Node) bool { opened[n.NodeID()] = kindOf(n); return true })
	return &mergeState{doc: doc, opened: opened, kinds: map[string]nodeKind{}, was: map[string]Node{}, wants: map[string]*OpInsertNode{}, joins: map[string]*OpJoinNodes{}, tails: map[string][]string{}, hidden: map[string]string{}, gone: map[string][]opStamp{}, born: map[string]opStamp{}, text: map[string]*strip{}, kids: map[string]*strip{}, touched: map[string][]opStamp{}, styled: map[string][]style{}, cutoffs: map[string][]string{}, heirs: map[string]string{}, heirOps: map[string]*OpInsertNode{}, twins: map[opStamp][]opStamp{}}
}

// clone is a copy that has everything of its own, but for strips, which a write to
// either copies.
func (m *mergeState) clone() *mergeState {
	return m.copy(m.doc.Clone(), Node.Clone)
}

// keep is a copy to go back to, never to be changed. It shares with prev, an earlier
// one, the blocks that are the same: most of a document is, from one checkpoint to
// the next.
func (m *mergeState) keep(prev *mergeState) *mergeState {
	d, ok := m.doc.(*DocNode)
	if !ok || prev == nil {
		return m.clone()
	}
	had := map[string]Node{}
	for _, n := range append(slices.Clone(prev.trash), prev.doc.Children()...) {
		had[n.NodeID()] = n
	}
	share := func(n Node) Node {
		if o := had[n.NodeID()]; o != nil && sameNode(o, n) {
			return o
		}
		return n.Clone()
	}
	doc := &DocNode{BaseNode: d.cloneBase(), meta: d.meta.Clone()}
	for _, k := range d.kids {
		doc.kids = append(doc.kids, share(k))
	}
	return m.copy(doc, share)
}

func (m *mergeState) copy(doc Node, node func(Node) Node) *mergeState {
	c := &mergeState{
		doc: doc, opened: m.opened, kinds: maps.Clone(m.kinds), was: maps.Clone(m.was), wants: maps.Clone(m.wants), joins: maps.Clone(m.joins), tails: maps.Clone(m.tails), hidden: maps.Clone(m.hidden), gone: maps.Clone(m.gone), born: maps.Clone(m.born), touched: maps.Clone(m.touched),
		styled: maps.Clone(m.styled), cutoffs: maps.Clone(m.cutoffs), heirs: maps.Clone(m.heirs), heirOps: maps.Clone(m.heirOps), twins: maps.Clone(m.twins),
		text: make(map[string]*strip, len(m.text)), kids: make(map[string]*strip, len(m.kids)), waiting: slices.Clone(m.waiting),
	}
	for _, n := range m.trash {
		c.trash = append(c.trash, node(n))
	}
	copies := map[*strip]*strip{}
	for _, t := range []struct{ from, to map[string]*strip }{{m.text, c.text}, {m.kids, c.kids}} {
		for id, s := range t.from {
			if copies[s] == nil {
				copies[s] = s.clone()
			}
			t.to[id] = copies[s]
		}
	}
	return c
}

// errUnknownNode is wrapped by the error of an op that names a node that has
// never been in the document.
var errUnknownNode = errors.New("no such node")

// errRetired is the error of an op that names a node that is gone.
var errRetired = errors.New("the node was removed")

// missing is the error for an op that names id, which the document lacks.
func (m *mergeState) missing(op Op, id string) error {
	if _, ok := m.gone[id]; ok {
		return errRetired
	}
	return fmt.Errorf("%s: %q: %w", op.Type(), id, errUnknownNode)
}

// find returns the node id and whether it stands in the document (and not in the
// trash).
func (m *mergeState) find(id string) (n Node, stands bool) {
	if id == "" {
		return nil, false
	}
	if n := FindNode(m.doc, id); n != nil {
		return n, true
	}
	for _, t := range m.trash {
		if n := FindNode(t, id); n != nil {
			return n, false
		}
	}
	return nil, false
}

// rootOf is the document or the piece of trash that node id is in, or nil.
func (m *mergeState) rootOf(id string) Node {
	for _, root := range append([]Node{m.doc}, m.trash...) {
		if FindNode(root, id) != nil {
			return root
		}
	}
	return nil
}

// retire adds a removal of id that is in force.
func (m *mergeState) retire(id string, by opStamp) {
	m.gone[id] = append(slices.Clip(m.gone[id]), by)
}

// touch records that by changed what the nodes ids hold.
func (m *mergeState) touch(by opStamp, ids ...string) {
	for _, id := range ids {
		list := slices.Clone(m.touched[id])
		i := slices.IndexFunc(list, func(s opStamp) bool { return s.author == by.author })
		if i < 0 {
			m.touched[id] = append(list, by)
			continue
		}
		list[i].hlc = max(list[i].hlc, by.hlc)
		m.touched[id] = list
	}
}

// touchLike marks node to, which has part of what node from had, as from is.
func (m *mergeState) touchLike(from, to string) {
	for _, by := range m.touched[from] {
		m.touch(by, to)
	}
}

// touchedUnseen reports whether anybody but the author named except has changed
// n, or a node in it, unknown to v's owner.
func (m *mergeState) touchedUnseen(n Node, v opView, except string) bool {
	found := false
	walkNodes(n, func(x Node) bool {
		found = found || m.changedUnseen(x.NodeID(), v, except)
		return !found
	})
	return found
}

// changedUnseen is touchedUnseen for the node id alone.
func (m *mergeState) changedUnseen(id string, v opView, except string) bool {
	other := func(s opStamp) bool { return s.author != except && !v(s) }
	if slices.ContainsFunc(m.touched[id], other) {
		return true
	}
	// It may have been typed in another leaf, and have come here since.
	s := m.text[id]
	return s != nil && slices.ContainsFunc(s.pieces, func(p piece) bool {
		return len(p.text) > 0 && p.belongs(id) && other(p.made)
	})
}

// textStrip is the strip that leaf id's text is in, made from the leaf when no op
// has needed it yet; nil when there is none.
func (m *mergeState) textStrip(id string) *strip {
	if s := m.text[id]; s != nil {
		return s
	}
	n, _ := m.find(id)
	if n == nil || !isTextRun(n) {
		return nil
	}
	s := newTextStrip(id, n.Text(), opStamp{})
	m.text[id] = s
	return s
}

// kidStrip is the strip that n's children are in. One that is out of step with n
// is not to be trusted with a place, so it starts afresh, on every replica alike. What
// is in it is as old as n, to those who ask.
func (m *mergeState) kidStrip(n Node) *strip {
	s := m.kids[n.NodeID()]
	if s == nil || !slices.Equal(s.kids(n.NodeID()), nodeIDs(n.Children())) {
		s = newKidStrip(n.NodeID(), n.Children(), m.born[n.NodeID()])
		m.kids[n.NodeID()] = s
	}
	return s
}

// show writes what the strip holds for leaf id into the document.
func (m *mergeState) show(id string) {
	s, n := m.text[id], FindNode(m.doc, id)
	if s == nil || n == nil {
		return
	}
	if text := s.textOf(id); text != n.Text() {
		n.SetText(text)
	}
}

// fold applies op as its sender meant it. An error leaves the state as it was:
// one that wraps errUnknownNode may pass once more ops are there; after any other
// the op has no effect, here and for everyone. own says that op was written
// against this very state, by the editor that holds the document, which may keep
// pointers to the nodes it inserts.
func (m *mergeState) fold(op Op, own bool) error {
	if err := m.learn(op); err != nil {
		return err
	}
	by, v := stampOf(op), m.viewOf(op)
	switch o := op.(type) {
	case *OpInsertText:
		return m.replace(op, Range{Anchor: Position{o.NodeID, o.Offset}, Focus: Position{o.NodeID, o.Offset}}, o.Text, by, v)
	case *OpDeleteRange:
		return m.replace(op, o.Range, "", by, v)
	case *OpReplaceRange:
		return m.replace(op, o.Range, o.NewText, by, v)
	case *OpSplitNode:
		return m.split(o, by, v)
	case *OpSplitRun:
		return m.splitRun(o, by, v)
	case *OpJoinRuns:
		return m.joinRuns(o, by, v)
	case *OpJoinNodes:
		return m.join(o, by, v)
	case *OpInsertNode:
		return m.insert(o, by, v, own)
	case *OpRemoveNode:
		return m.remove(o, by, v)
	case *OpSetAttr:
		return m.setAttr(o, by, v)
	}
	return op.Apply(m.doc) // the front matter: the last writer wins
}

// replace takes the text of r out and puts text where it began.
func (m *mergeState) replace(op Op, r Range, text string, by opStamp, v opView) error {
	id := r.Anchor.NodeID
	if id != r.Focus.NodeID {
		return fmt.Errorf("%s: a range over two nodes", op.Type())
	}
	s := m.textStrip(id)
	if s == nil {
		if n, _ := m.find(id); n != nil {
			return fmt.Errorf("%s: %q holds no text", op.Type(), id)
		}
		return m.missing(op, id)
	}
	if s.opening(id, v) < 0 {
		return errRetired
	}
	a, b := min(r.Anchor.Offset, r.Focus.Offset), max(r.Anchor.Offset, r.Focus.Offset)
	changed := map[string]bool{}
	if hit := s.seenRange(id, a, b, v); len(hit) > 0 {
		for i := hit[0]; i <= hit[len(hit)-1]; i++ {
			p := &s.pieces[i]
			// What others typed into the text goes with it.
			if slices.Contains(hit, i) || len(p.text) > 0 && !p.known(v) {
				s.cut(i, pieceCut{by: by})
				changed[p.home] = true
			}
		}
	}
	if text != "" {
		g, _ := s.place(id, a, v, by)
		p := s.fresh(pieceID{by: by}, g)
		p.text = []rune(text)
		if d, ok := s.buried(id, g, v); ok {
			p.cuts = []pieceCut{{by: d}}
		}
		s.put(g, p, v)
		changed[p.home] = true
	}
	for home := range changed {
		m.touch(by, home)
		m.show(home)
	}
	return nil
}

// split breaks the paragraph that holds the place in two.
func (m *mergeState) split(o *OpSplitNode, by opStamp, v opView) error {
	fresh := []string{o.NewBlockID, o.NewLeafID}
	if o.ContinueCheckbox && o.NewEmbedID != "" {
		fresh = append(fresh, o.NewEmbedID)
	}
	// Nothing of the new paragraph will be here: later ops in it are lost too.
	lost := func(err error) error {
		for _, id := range fresh {
			if _, ok := m.gone[id]; !ok {
				m.gone[id] = nil
			}
		}
		return err
	}
	s := m.textStrip(o.LeafID)
	if s == nil {
		if n, _ := m.find(o.LeafID); n != nil {
			return lost(fmt.Errorf("split-node: %q holds no text", o.LeafID))
		}
		if err := m.missing(o, o.LeafID); errors.Is(err, errUnknownNode) {
			return err
		}
		return lost(errRetired)
	}
	g, ok := s.place(o.LeafID, o.Offset, v, by)
	if !ok {
		return lost(errRetired)
	}
	home := s.pieces[g.behind].home
	root := m.rootOf(home)
	if root == nil || m.text[home] != s { // it has started afresh
		return lost(errRetired)
	}
	block := BlockOf(root, home)
	if !block.IsBlock() || block == m.doc {
		return lost(errRetired)
	}
	for _, id := range fresh {
		if FindNode(m.doc, id) != nil || m.held(id, v) {
			return lost(errRetired)
		}
		if n, _ := m.find(id); n != nil && FindNode(n, home) != nil {
			// It undoes a join that still waits for its left paragraph.
			for left, j := range m.joins {
				if j.RightBlockID == o.NewBlockID && v(stampOf(j)) {
					delete(m.joins, left)
				}
			}
			return errRetired
		}
	}
	for _, id := range fresh {
		delete(m.hidden, id) // it starts anew here, not where a join had put it
		m.answer(id, by, v)
		if _, ok := m.gone[id]; !ok {
			m.gone[id], m.born[id] = nil, by
		}
		m.unbin(id)
		forget(m.text, id, by)
		forget(m.kids, id, by)
	}
	inline := m.kidStrip(block)
	parent, _ := FindParent(root, block.NodeID())
	var rows *strip
	if parent == nil { // the paragraph lies in the trash by itself
		root = NewDocNode()
		root.AppendChild(block)
	} else {
		rows = m.kidStrip(parent)
	}
	cp := *o
	cp.LeafID, cp.Offset = home, s.liveBefore(home, g.at)
	if err := cp.Apply(root); err != nil {
		return lost(err)
	}
	tail := FindNode(root, o.NewBlockID)
	m.cutOffBehind(block.NodeID(), o.NewBlockID)
	if parent == nil {
		m.trash = append(m.trash, tail)
		m.tails[block.NodeID()] = append(slices.Clip(m.tails[block.NodeID()]), o.NewBlockID)
	} else {
		// Right behind the block, whatever its writer took out further on.
		next := rows.behind(parent.NodeID(), block.NodeID())
		if p := (piece{id: pieceID{by: by}, node: o.NewBlockID, made: by, first: parent.NodeID(), home: parent.NodeID()}); rows.restore(next, p, v) != restored {
			rows.seatTail(next, p)
		}
		arrange(parent, rows)
		m.sawBeside(o.NewBlockID, s.pieces[g.behind].where(v), parent, by, v)
		m.touch(by, parent.NodeID())
	}
	if root != m.doc {
		for _, id := range fresh {
			for _, s := range m.gone[block.NodeID()] {
				m.retire(id, s)
			}
		}
	}
	was := block.NodeID() // the paragraph, for the sender
	for i := range inline.pieces {
		if p := &inline.pieces[i]; p.node == o.LeafID && p.seenIn(p.where(v), v) {
			was = p.where(v)
		}
	}
	last := inline.behind(block.NodeID(), home)
	for i := last.at; i < len(inline.pieces); i++ {
		// A run that others have joined to the one before it was split where it stood,
		// and stays in the paragraph for its sender.
		p := &inline.pieces[i]
		if p.home != block.NodeID() || p.size() > 0 && p.live() {
			break
		}
		if p.node == o.LeafID && p.seenIn(was, v) {
			last = gap{i, i + 1}
			break
		}
	}
	start := inline.mark(last, o.NewBlockID, by)
	inline.carry(start+1, by, block.NodeID(), was, o.NewBlockID, v)
	m.kids[o.NewBlockID] = inline
	at := start
	here := func(s opStamp) bool { return s == by || v(s) } // what has just moved there counts
	for _, k := range tail.Children() {
		if i := inline.liveKid(o.NewBlockID, k.NodeID()); i >= 0 {
			at = i
			continue
		}
		p := piece{id: pieceID{by: by, src: k.NodeID()}, node: k.NodeID(), made: by, first: o.NewBlockID, home: o.NewBlockID}
		// A run that others have cut off the text behind the break stays behind it.
		if k.NodeID() == o.NewLeafID && slices.ContainsFunc(inline.pieces[at+1:], func(q piece) bool {
			return q.node != "" && q.live() && m.text[q.node] == s && s.start(q.node) > g.behind
		}) {
			if inline.restore(gap{at, at + 1}, p, here) != restored {
				inline.seat(gap{at, at + 1}, p)
			}
		} else {
			inline.put(gap{at, at + 1}, p, here)
		}
		at = inline.liveKid(o.NewBlockID, k.NodeID())
	}
	arrange(tail, inline)
	s.carry(s.mark(g, o.NewLeafID, by)+1, by, home, o.LeafID, o.NewLeafID, v)
	m.text[o.NewLeafID] = s
	m.show(home)
	m.show(o.NewLeafID)
	m.touch(by, home, block.NodeID(), o.NewBlockID, o.NewLeafID)
	m.touchLike(home, o.NewLeafID)
	m.touchLike(block.NodeID(), o.NewBlockID)
	return nil
}

// sawBeside makes by's writer see block id, new in parent, right behind the paragraph of
// run leaf where they saw that, if it was somewhere else.
func (m *mergeState) sawBeside(id, leaf string, parent Node, by opStamp, v opView) {
	para := m.seenParent(leaf, v)
	home := m.seenParent(para, v)
	if para == "" || home == "" || home == parent.NodeID() {
		return
	}
	rows := m.kidStrip(parent)
	at := rows.liveKid(parent.NodeID(), id)
	if at < 0 {
		return
	}
	seen := func(s opStamp) bool { return s == by || v(s) }
	var because opStamp
	if i := rows.liveKid(parent.NodeID(), para); i >= 0 {
		because = m.stranger(parent, i, seen)
	}
	because = cmp.Or(because, m.stranger(parent, at, seen))
	if s := m.kids[home]; s != nil && s != rows && because != (opStamp{}) {
		for i := range s.pieces {
			if p := &s.pieces[i]; p.node == para && p.seenIn(home, v) {
				to := i + 1
				for to < len(s.pieces) && !s.pieces[to].known(v) && slices.ContainsFunc(s.pieces[i:to], func(q piece) bool { return q.holds(s.pieces[to].after) }) {
					to++ // what has taken its place
				}
				s.haunt(gap{i, to}, id, by, because)
				rows.own()
				rows.pieces[at].with = because
				return
			}
		}
	}
}

// seenParent is the node that v's owner saw node id in, or "".
func (m *mergeState) seenParent(id string, v opView) string {
	up := ""
	for _, s := range m.kids {
		for i := range s.pieces {
			p := &s.pieces[i]
			if p.node != id {
				continue
			}
			if at := p.where(v); p.seenIn(at, v) && (up == "" || at < up) {
				up = at
			}
		}
	}
	if up == "" {
		up = m.blockOf(id)
	}
	return up
}

// arrange puts the children of n in the order its strip has them.
func arrange(n Node, s *strip) {
	want, kids := s.kids(n.NodeID()), slices.Clone(n.Children())
	if slices.Equal(want, nodeIDs(kids)) {
		return
	}
	slices.SortStableFunc(kids, func(a, b Node) int { return slices.Index(want, a.NodeID()) - slices.Index(want, b.NodeID()) })
	n.SetChildren(kids)
}

// join puts a paragraph's content at the end of the one before it. Where others
// have moved either one, unknown to the sender, it is still those two.
func (m *mergeState) join(o *OpJoinNodes, by opStamp, v opView) error {
	left, stands := m.find(o.LeftBlockID)
	if left == nil && m.kids[o.LeftBlockID] != nil {
		// It has become part of the paragraph ahead of it.
		s := m.kids[o.LeftBlockID]
		if i := s.opening(o.LeftBlockID, func(opStamp) bool { return true }); i < 0 {
			for i := range s.pieces {
				if s.pieces[i].opens == o.LeftBlockID {
					left, stands = m.find(s.pieces[i].home)
				}
			}
		}
	}
	right, _ := m.find(o.RightBlockID)
	if !stands {
		if h := m.standIn(o.LeftBlockID); h != nil && right != nil && !slices.ContainsFunc(right.Children(), func(k Node) bool { return !isTextRun(k) }) {
			left, stands = h, true
		}
	}
	if h := m.standIn(o.RightBlockID); h != nil && h != left && left != nil && stands {
		right = h
	}
	if left == nil || right == nil {
		// It waits for one that has never been here, not for one that is gone.
		if err := m.missing(o, o.LeftBlockID); left == nil && errors.Is(err, errUnknownNode) {
			return err
		}
		if err := m.missing(o, o.RightBlockID); right == nil && errors.Is(err, errUnknownNode) {
			return err
		}
		m.unlist(o.RightBlockID, by, v)
		m.joinedToo(o, by, v)
		return errRetired
	}
	m.unlist(o.RightBlockID, by, v)
	if left == right || isContainerBlock(left) || isContainerBlock(right) {
		return errors.New("join-nodes: not two paragraphs")
	}
	if !stands {
		m.joins[left.NodeID()] = o
		return errRetired
	}
	left = m.lastPart(left, right, v)
	parent, at := FindParent(m.doc, left.NodeID())
	if parent == nil {
		return errors.New("join-nodes: the paragraph has no parent")
	}
	if at++; at == len(parent.Children()) || parent.Children()[at] != right {
		m.detach(right, by)
		m.seat(parent, right, m.kidStrip(parent).behind(parent.NodeID(), left.NodeID()), by, everything) // for a moment
		if _, at = FindParent(m.doc, right.NodeID()); at == 0 || parent.Children()[at-1] != left {
			parent.RemoveChildAt(at)
			_, at = FindParent(m.doc, left.NodeID())
			parent.InsertChildAt(at+1, right)
			delete(m.kids, parent.NodeID())
		}
	}
	rows := m.kidStrip(parent)
	m.kidStrip(left)
	m.kidStrip(right)
	// As in OpJoinNodes.Apply: text flows into text, anything else moves whole. The
	// two runs that flow together are the ones the sender saw meet.
	into, from := m.edgeKid(o.LeftBlockID, v, true), m.edgeKid(o.RightBlockID, v, false)
	kids := slices.Clone(right.Children())
	dropped := leadingCheckboxEmbed(right)
	if dropped != nil {
		kids = kids[1:]
	}
	parent.RemoveChildAt(slices.Index(parent.Children(), right))
	left.SetChildren(append(slices.Clone(left.Children()), kids...))
	right.SetChildren(nil)
	rows.cut(rows.liveKid(parent.NodeID(), right.NodeID()), pieceCut{by: by})
	if s := flow(m.kids, right.NodeID(), left.NodeID(), by); s != nil {
		if dropped != nil {
			s.cut(s.liveKid(left.NodeID(), dropped.NodeID()), pieceCut{by: by})
		}
		s.follow(by, left.NodeID(), o.LeftBlockID, v)
		for i := range s.pieces {
			if s.pieces[i].home != left.NodeID() {
				s.recall(i, by, o.RightBlockID, o.LeftBlockID, nil)
			}
		}
	}
	m.retire(right.NodeID(), by)
	m.mend(left.NodeID(), right.NodeID())
	if dropped != nil {
		m.retire(dropped.NodeID(), by)
	}
	if into != "" && from != "" {
		m.fuse(into, from, by, opStamp{}, v, false)
	}
	for _, k := range kids {
		m.show(k.NodeID())
		// Somebody has removed it, unknown to the sender.
		if id := k.NodeID(); slices.Contains(left.Children(), k) && len(m.gone[id]) > 0 {
			s := m.kidStrip(left)
			s.cut(s.liveKid(left.NodeID(), id), pieceCut{by: m.gone[id][0], leaf: id})
			left.RemoveChildAt(slices.Index(left.Children(), k))
			m.trash = append(m.trash, k)
			m.hidden[id] = left.NodeID()
		}
	}
	m.touch(by, left.NodeID(), parent.NodeID())
	m.oneRun(left.NodeID(), by, v)
	return nil
}

// standIn is the block that has taken the place of paragraph id, which is gone, if
// that stands.
func (m *mergeState) standIn(id string) Node {
	if FindNode(m.doc, id) != nil {
		return nil
	}
	for range len(m.heirs) {
		h, ok := m.heirs[id]
		if !ok {
			return nil
		}
		if n := FindNode(m.doc, h); n != nil {
			if isContainerBlock(n) {
				return nil
			}
			return n
		}
		id = h
	}
	return nil
}

// joinedToo notes a join of two paragraphs that somebody else has made one before,
// unknown to v's owner: its sender counts them as one from now on.
func (m *mergeState) joinedToo(o *OpJoinNodes, by opStamp, v opView) {
	into, from := m.edgeKid(o.LeftBlockID, v, true), m.edgeKid(o.RightBlockID, v, false)
	m.unlist(o.RightBlockID, by, v)
	for _, p := range []struct {
		at          map[string]*strip
		left, right string
	}{{m.kids, o.LeftBlockID, o.RightBlockID}, {m.text, into, from}} {
		if s := p.at[p.left]; s != nil && s == p.at[p.right] {
			for i := range s.pieces {
				s.recall(i, by, p.right, p.left, nil)
			}
		}
	}
}

// lastPart is what holds the end of paragraph left now: itself, or where others have
// broken it in two, unknown to v's owner, the last part, also when they have put
// something between the two. right may be next.
func (m *mergeState) lastPart(left, right Node, v opView) Node {
	parent, at := FindParent(m.doc, left.NodeID())
	if parent == nil {
		return left
	}
	kids := parent.Children()
	for _, t := range m.fragments(left.NodeID(), v) {
		next := at + 1
		for next < len(kids) && kids[next].NodeID() != t && kids[next] != right && m.born[kids[next].NodeID()] != (opStamp{}) && !v(m.born[kids[next].NodeID()]) {
			next++
		}
		if next >= len(kids) || kids[next].NodeID() != t || kids[next] == right || isContainerBlock(kids[next]) {
			break
		}
		at = next
	}
	return kids[at]
}

// edgeKid is the last child of paragraph id as v's owner saw it, or the first one
// that is no checkbox, if that is a run of text; else "".
func (m *mergeState) edgeKid(id string, v opView, last bool) string {
	s := m.kids[id]
	if s == nil {
		return ""
	}
	edge := ""
	for i := range s.pieces {
		p := &s.pieces[i]
		if p.node == "" || !p.seenIn(id, v) {
			continue
		}
		n, _ := m.find(p.node)
		if e, ok := n.(*EmbedNode); ok && !last && edge == "" && e.Kind() == "checkbox" {
			continue
		}
		edge = ""
		if n != nil && isTextRun(n) || m.text[p.node] != nil {
			edge = p.node
		}
		if !last {
			break
		}
	}
	return edge
}

// flow moves what is in from behind what is in into, two leaves or two paragraphs
// with their strips in at, and returns the strip that holds both now. Nil means
// that each is to start afresh.
func flow(at map[string]*strip, from, into string, by opStamp) *strip {
	a, b := at[into], at[from]
	end := -1
	for i := range a.pieces {
		if a.pieces[i].home == into {
			end = i
		}
	}
	if a == b {
		if i := slices.IndexFunc(b.pieces, func(p piece) bool { return p.home == from }); i < end {
			// They were one, and have changed places since. Their old order cannot
			// hold the new one.
			forget(at, into, by)
			forget(at, from, by)
			return nil
		}
	} else {
		bury(at, b, by)
		a.insert(end+1, b.pieces...)
		for id, s := range at {
			if s == b {
				at[id] = a
			}
		}
	}
	for i := range a.pieces {
		if a.pieces[i].home == from {
			a.move(i, by, into)
		}
	}
	return a
}

// held reports whether a removal of id is in force that v's owner did not know.
func (m *mergeState) held(id string, v opView) bool {
	return slices.ContainsFunc(m.gone[id], func(s opStamp) bool { return !v(s) })
}

// answer lifts the removals of id that v's owner knew when they put it back, and
// returns text that went with the leaf.
func (m *mergeState) answer(id string, by opStamp, v opView) {
	list, ok := m.gone[id]
	if !ok {
		return
	}
	m.gone[id] = slices.DeleteFunc(slices.Clone(list), func(s opStamp) bool { return v(s) })
	if home, ok := m.hidden[id]; ok && len(m.gone[id]) == 0 {
		defer m.unhide(id, home, by)
	}
	s := m.text[id]
	if s == nil {
		return
	}
	for i := range s.pieces {
		if s.lift(i, by, func(c pieceCut) bool { return c.leaf == id && v(c.by) && !slices.ContainsFunc(c.back, v) }) && s.pieces[i].home != id {
			m.show(s.pieces[i].home)
		}
	}
}

// unhide puts run id, whose removal is answered, where a join has put it.
func (m *mergeState) unhide(id, home string, by opStamp) {
	delete(m.hidden, id)
	k, stands := m.find(id)
	s := m.kids[home]
	if k == nil || stands || s == nil {
		return
	}
	for i := range s.pieces {
		if p := &s.pieces[i]; p.node == id && s.lift(i, by, func(c pieceCut) bool { return c.leaf == id && len(c.back) == 0 }) {
			if n, _ := m.find(s.pieces[i].home); n != nil && s.pieces[i].live() {
				m.detach(k, by)
				n.InsertChildAt(s.liveBefore(n.NodeID(), i), k)
				m.show(id)
			}
			return
		}
	}
}

// remove takes a node out.
func (m *mergeState) remove(o *OpRemoveNode, by opStamp, v opView) error {
	n, stands := m.find(o.NodeID)
	if n == nil {
		err := m.missing(o, o.NodeID)
		if !errors.Is(err, errUnknownNode) {
			m.retire(o.NodeID, by)
		}
		return err
	}
	if n == m.doc {
		return errors.New("remove-node: the document itself")
	}
	if stands {
		m.unjoin(n, by, v)
	}
	if stands {
		walkNodes(n.Clone(), func(x Node) bool {
			m.was[x.NodeID()] = x
			return true
		})
	}
	if stands {
		m.rescue(n, by, v)
	}
	m.unlist(o.NodeID, by, v)
	m.detach(n, by)
	m.trash = append(m.trash, n)
	var moved []string
	if stands {
		moved = m.follow(n, by, v)
	}
	walkNodes(n, func(x Node) bool {
		id := x.NodeID()
		m.retire(id, by)
		s := m.text[id]
		if s == nil || !stands {
			return true
		}
		// The text the sender saw in this leaf goes, wherever it is now: a peer
		// may have broken the paragraph in two.
		for i := range s.pieces {
			if p := &s.pieces[i]; p.seenIn(id, v) {
				s.cut(i, pieceCut{by: by, leaf: id})
				if p.home != id {
					moved = append(moved, p.home)
				}
			}
		}
		return true
	})
	for _, id := range moved {
		m.show(id)
	}
	return nil
}

// unlist takes the child id out where v's owner saw it, when others have taken it from
// there already: they count without it from now on.
func (m *mergeState) unlist(id string, by opStamp, v opView) {
	done := map[*strip]bool{}
	for _, s := range m.kids {
		if done[s] {
			continue
		}
		done[s] = true
		for i := range s.pieces {
			if p := &s.pieces[i]; p.node == id && !p.live() && p.seenIn(p.where(v), v) {
				s.cut(i, pieceCut{by: by})
			}
		}
	}
}

// follow takes out the runs and embeds that v's owner saw in n's paragraphs and that
// others, breaking one in two, have carried off to a new one. Like the text of a run
// that was cut they go with what they were in, and come back where they are now. It
// returns the leaves that lose text by it.
func (m *mergeState) follow(n Node, by opStamp, v opView) (moved []string) {
	walkNodes(n, func(x Node) bool {
		id := x.NodeID()
		s := m.kids[id]
		for i := 0; s != nil && i < len(s.pieces); i++ {
			p := &s.pieces[i]
			if p.node == "" || p.home == id || !p.live() || !p.seenIn(id, v) || FindNode(n, p.home) != nil {
				continue
			}
			home, _ := m.find(p.home)
			k, stands := m.find(p.node)
			if home == nil || !stands || k.IsBlock() || !slices.Contains(home.Children(), k) {
				continue
			}
			kid := k.NodeID()
			m.was[kid] = k.Clone()
			s.cut(i, pieceCut{by: by, leaf: kid})
			home.RemoveChildAt(slices.Index(home.Children(), k))
			m.trash = append(m.trash, k)
			m.hidden[kid] = home.NodeID()
			m.retire(kid, by)
			if t := m.text[kid]; t != nil {
				for j := range t.pieces {
					if t.pieces[j].seenIn(kid, v) {
						t.cut(j, pieceCut{by: by, leaf: kid})
						moved = append(moved, t.pieces[j].home)
					}
				}
			}
			m.touch(by, home.NodeID())
		}
		return true
	})
	return moved
}

// unjoin breaks off the paragraphs of n, which is about to be removed, what others have
// joined to them unknown to v's owner, who saw it in a paragraph of its own outside of n
// and did not mean it. It gets that paragraph back.
func (m *mergeState) unjoin(n Node, by opStamp, v opView) {
	type seam struct {
		leaf, block, was string
		off              int
		blank            bool // was is a run of nothing, that nobody is to see
	}
	var seams []seam
	outside := func(block, last string) bool {
		return block != "" && block != last && FindNode(m.doc, block) == nil && !m.sawIn(block, n, v)
	}
	walkNodes(n, func(x Node) bool {
		if !holdsLeaves(x) {
			return true
		}
		last, rows := x.NodeID(), m.kids[x.NodeID()]
		for at, k := range x.Children() {
			if rows != nil && at > 0 && !rows.placed(x.NodeID(), k.NodeID(), v) {
				// It was joined on as a run of its own.
				if block := m.seenParent(k.NodeID(), v); v(m.born[k.NodeID()]) && outside(block, last) {
					last = block
					ahead := x.Children()[at-1]
					seams = append(seams, seam{ahead.NodeID(), block, "r-" + reviewHash("unjoin", block, by.author, fmt.Sprint(by.hlc)), ahead.RuneCount(), true})
				}
			}
			s := m.text[k.NodeID()]
			for i := 0; s != nil && i < len(s.pieces); i++ {
				p := &s.pieces[i]
				if p.home != k.NodeID() || p.size() == 0 || !p.live() || !p.known(v) {
					continue
				}
				leaf := p.where(v)
				if leaf == p.home {
					continue
				}
				if block := m.seenParent(leaf, v); outside(block, last) {
					last = block
					seams = append(seams, seam{k.NodeID(), block, leaf, s.liveBefore(k.NodeID(), i), false})
				}
			}
		}
		return true
	})
	for _, j := range slices.Backward(seams) {
		_ = m.split(&OpSplitNode{LeafID: j.leaf, Offset: j.off, NewBlockID: j.block, NewLeafID: j.was}, by, everything)
		if _, there := m.find(j.was); there && j.blank {
			_ = m.remove(&OpRemoveNode{NodeID: j.was}, by, everything)
		}
	}
}

// rescue takes out of n, which is about to be removed, the blocks that others
// have moved into it unknown to v's owner, who saw them elsewhere and did not
// mean them. They go right behind n.
func (m *mergeState) rescue(n Node, by opStamp, v opView) {
	var strays []Node
	ahead := map[string][]string{} // what stood ahead of each, the last first
	because := map[string]opStamp{}
	var look func(x Node, unseen bool)
	look = func(x Node, unseen bool) {
		s := m.kids[x.NodeID()]
		for _, k := range x.Children() {
			unseen := unseen || s != nil && !s.placed(x.NodeID(), k.NodeID(), v)
			if unseen && k.IsBlock() && (v(m.born[k.NodeID()]) || m.holdsOther(k, n, v)) {
				blocks := blocksOf(k)
				strays = append(strays, blocks...)
				for i := 0; s != nil && i < len(s.pieces) && len(blocks) > 0; i++ {
					p, first := &s.pieces[i], blocks[0].NodeID()
					if p.node == k.NodeID() && p.live() {
						because[first] = m.stranger(x, i, v)
						break
					} else if p.node != "" {
						ahead[first] = append([]string{p.node}, ahead[first]...)
					}
				}
				for i := 1; i < len(blocks); i++ {
					ahead[blocks[i].NodeID()] = []string{blocks[i-1].NodeID()}
					because[blocks[i].NodeID()] = because[blocks[0].NodeID()]
				}
				continue
			}
			look(k, unseen)
		}
	}
	look(n, false)
	if len(strays) == 0 {
		return
	}
	for i := len(strays) - 1; i >= 0; i-- {
		m.detach(strays[i], by)
	}
	// Those behind something that v's owner has moved out before go behind that.
	strays = slices.DeleteFunc(strays, func(k Node) bool {
		for _, id := range ahead[k.NodeID()] {
			parent, _ := FindParent(m.doc, id)
			if parent == nil || FindNode(n, id) != nil {
				continue
			}
			if _, list := parent.(*ListNode); list {
				continue
			}
			m.seatFor(parent, k, m.kidStrip(parent).behind(parent.NodeID(), id), by, because[k.NodeID()])
			return true
		}
		return false
	})
	if len(strays) > 0 {
		m.land(strays, n, by, v)
	}
}

// holdsOther reports whether there is text in k that v's owner saw in a run outside
// of n: k was broken off a paragraph they have put elsewhere.
func (m *mergeState) holdsOther(k, n Node, v opView) bool {
	found := false
	walkNodes(k, func(x Node) bool {
		s := m.text[x.NodeID()]
		for i := 0; s != nil && i < len(s.pieces); i++ {
			if p := &s.pieces[i]; p.home == x.NodeID() && p.live() && p.size() > 0 && p.known(v) {
				found = found || !m.sawIn(p.where(v), n, v)
			}
		}
		return !found
	})
	return found
}

// sawIn reports whether v's owner saw node id in n.
func (m *mergeState) sawIn(id string, n Node, v opView) bool {
	for range 1000 { // no document is that deep
		if FindNode(n, id) != nil {
			return true
		}
		if id = m.seenParent(id, v); id == "" {
			return false
		}
	}
	return false
}

// landBeside puts n, whose place o names is gone, next to what v's owner saw ahead of
// that place, or else behind it, wherever that is now, and reports whether there is
// any of it.
func (m *mergeState) landBeside(n Node, o *OpInsertNode, by opStamp, v opView) bool {
	s := m.kids[o.ParentID]
	if s == nil {
		return false
	}
	g, ok := s.place(o.ParentID, o.Index, v, by)
	if !ok {
		return false
	}
	// left is what stands of node id, the last of it or the first.
	var left func(id string, last bool, deep int) Node
	left = func(id string, last bool, deep int) Node {
		if x := FindNode(m.doc, id); x != nil {
			return x
		}
		s := m.kids[id]
		if s == nil || deep > 100 {
			return nil
		}
		for i := range s.pieces {
			if last {
				i = len(s.pieces) - 1 - i
			}
			if p := &s.pieces[i]; p.node != "" && p.first == id {
				if x := left(p.node, last, deep+1); x != nil && x.IsBlock() {
					return x
				}
			}
		}
		return nil
	}
	seen := func(i int) string {
		if p := &s.pieces[i]; p.node != "" && p.node != n.NodeID() && p.seenIn(o.ParentID, v) {
			return p.node
		}
		return ""
	}
	var beside Node
	ahead := true
	for i := g.behind; i >= 0 && beside == nil; i-- {
		if id := seen(i); id != "" {
			beside = left(id, true, 0)
		}
	}
	for i := g.at; i < len(s.pieces) && beside == nil; i++ {
		if id := seen(i); id != "" {
			beside, ahead = left(id, false, 0), false
		}
	}
	if beside == nil || FindNode(n, beside.NodeID()) != nil {
		return false
	}
	parent, _ := FindParent(m.doc, beside.NodeID())
	if parent == nil {
		return false
	}
	blocks := []Node{n}
	_, list := parent.(*ListNode)
	if _, item := n.(*ListItemNode); list != item {
		if list {
			return false
		}
		blocks = blocksOf(n)
	}
	because := m.goneFor(o.ParentID, v)
	if because == (opStamp{}) {
		if because = m.putBy(beside.NodeID()); v(because) {
			because = m.putFor(beside.NodeID())
		}
	}
	s.haunt(g, n.NodeID(), by, because)
	rows := m.kidStrip(parent)
	at := rows.liveKid(parent.NodeID(), beside.NodeID())
	if !ahead {
		at--
	}
	for i := at + 1; ahead && i < len(rows.pieces); i++ { // what others have cut off that is part of it
		p := &rows.pieces[i]
		if p.node == "" || !p.tail || p.known(v) || !slices.ContainsFunc(rows.pieces[at:i], func(q piece) bool { return q.holds(p.after) }) {
			break
		}
		at = i
	}
	for _, b := range blocks {
		m.seatFor(parent, b, gap{at, at + 1}, by, because)
		at++
	}
	m.touch(by, parent.NodeID())
	return true
}

// land puts blocks into the document next to where n stands or last stood.
func (m *mergeState) land(blocks []Node, n Node, by opStamp, v opView) {
	parent, behind := m.doc, 0
	tried := map[string]bool{} // of two quotes each may have been in the other last
	for id := n.NodeID(); ; {
		home, at := m.lastPlace(id)
		tried[id] = true
		if home == nil || tried[home.NodeID()] {
			behind = len(m.kidStrip(parent).pieces) - 1
			break
		}
		// A list holds nothing but items.
		if _, list := home.(*ListNode); !list && FindNode(m.doc, home.NodeID()) != nil {
			parent, behind = home, at
			break
		}
		id = home.NodeID()
	}
	for _, b := range blocks {
		m.seat(parent, b, gap{behind, behind + 1}, by, everything)
		behind++
	}
	m.touch(by, parent.NodeID())
}

// seat makes n a child of parent at g, a place v's owner saw.
func (m *mergeState) seat(parent, n Node, g gap, by opStamp, v opView) {
	s := m.kidStrip(parent)
	p := s.fresh(pieceID{by: by, src: n.NodeID()}, g)
	p.node = n.NodeID()
	s.put(g, p, v)
	parent.InsertChildAt(s.liveBefore(parent.NodeID(), s.liveKid(parent.NodeID(), n.NodeID())), n)
}

// seatFor is seat for a place that by's writer did not mean: n is there because of what
// they do not know, the op with, and they do not see it there.
func (m *mergeState) seatFor(parent, n Node, g gap, by, with opStamp) {
	m.seat(parent, n, g, by, everything)
	s := m.kidStrip(parent)
	if i := s.liveKid(parent.NodeID(), n.NodeID()); i >= 0 && s.pieces[i].made == by {
		s.own()
		s.pieces[i].with = with
	}
}

// goneFor is the first removal of id that v's owner does not know, or nothing.
func (m *mergeState) goneFor(id string, v opView) opStamp {
	var first opStamp
	for _, s := range m.gone[id] {
		if !v(s) && (first == (opStamp{}) || s.before(first)) {
			first = s
		}
	}
	return first
}

// lastPlace is the parent the node id is in, or was in last, and the index of its
// piece there.
func (m *mergeState) lastPlace(id string) (parent Node, at int) {
	for _, root := range append([]Node{m.doc}, m.trash...) {
		if p, _ := FindParent(root, id); p != nil {
			return p, m.kidStrip(p).liveKid(p.NodeID(), id)
		}
	}
	var last opStamp
	for home, s := range m.kids {
		for i := range s.pieces {
			p := &s.pieces[i]
			if p.node != id || p.home != home || p.live() || p.ghost {
				continue
			}
			put := p.since()
			if parent == nil || last.before(put) || last == put && (home < parent.NodeID() || home == parent.NodeID() && i > at) {
				if n, _ := m.find(home); n != nil {
					parent, at, last = n, i, put
				}
			}
		}
	}
	return parent, at
}

// blocksOf is n, or what it holds when it is an item, which stands in a list only.
func blocksOf(n Node) []Node {
	if _, item := n.(*ListItemNode); item {
		return slices.Clone(n.Children())
	}
	return []Node{n}
}

// detach takes n from where it is, in the document or the trash.
func (m *mergeState) detach(n Node, by opStamp) {
	for i, t := range m.trash {
		if t == n {
			m.trash = slices.Delete(m.trash, i, i+1)
			return
		}
	}
	roots := append([]Node{m.doc}, m.trash...)
	for _, root := range roots {
		parent, at := FindParent(root, n.NodeID())
		if parent == nil {
			continue
		}
		s := m.kidStrip(parent)
		s.cut(s.liveKid(parent.NodeID(), n.NodeID()), pieceCut{by: by})
		parent.RemoveChildAt(at)
		m.touch(by, parent.NodeID())
		return
	}
}

// bury takes out what stands in s for a node that has a new strip in at: it came
// after the old one was forgotten, and shows nowhere.
func bury(at map[string]*strip, s *strip, by opStamp) {
	for i := range s.pieces {
		if p := &s.pieces[i]; at[p.home] != s && p.size() > 0 && p.live() {
			s.cut(i, pieceCut{by: by})
		}
	}
}

// forget lets go of the strip id has in at, and takes what it lists for id out of
// it, before one that starts afresh takes its place.
func forget(at map[string]*strip, id string, by opStamp) {
	s := at[id]
	if s == nil {
		return
	}
	for i := range s.pieces {
		if p := &s.pieces[i]; p.home == id && p.size() > 0 && p.live() {
			s.cut(i, pieceCut{by: by})
		}
	}
	delete(at, id)
}

// unbin drops the trashed node id for good, keeping the children it has.
func (m *mergeState) unbin(id string) {
	n, stands := m.find(id)
	if n == nil || stands {
		return
	}
	m.detach(n, opStamp{})
	m.trash = append(m.trash, n.Children()...)
}

// insert puts a node in: a new one, or one that was here before.
func (m *mergeState) insert(o *OpInsertNode, by opStamp, v opView, own bool) error {
	if m.standsIn(o.ParentID, o.Inserted) {
		return errMisplaced
	}
	if n, _ := m.find(o.Inserted.NodeID()); n != nil && m.twin(by, o.Inserted.NodeID(), v) {
		return nil
	}
	var ids []string
	walkNodes(o.Inserted, func(n Node) bool { ids = append(ids, n.NodeID()); return true })
	err := m.putIn(o, by, v, own)
	if errors.Is(err, errUnknownNode) {
		return err
	}
	for _, id := range ids {
		_, stands := m.find(id)
		if !stands {
			stands = m.fetch(id, o, by, v)
		}
		if s := m.text[id]; s != nil {
			// What is part of it for its writer, others may be about to move.
			only, mixed := s.shares(id, v)
			for _, t := range append(only, mixed...) {
				w := m.wants[t]
				if w == nil || FindNode(m.doc, t) != nil {
					continue
				}
				if m.answer(t, by, v); len(m.gone[t]) == 0 {
					delete(m.wants, t)
					_ = m.putIn(w, stampOf(w), m.viewOf(w), false)
				}
			}
		}
		w := m.wants[id]
		switch {
		case stands:
			m.settle(id, by, v)
		case len(m.gone[id]) > 0:
			m.wants[id] = o
			for _, t := range m.fragments(id, v) {
				n, stands := m.find(t)
				if n == nil || stands || !n.IsBlock() {
					continue
				}
				// Its writer would have moved this along.
				cp := *o
				cp.Inserted = m.whole(n)
				if m.putIn(&cp, by, v, false) != nil && m.wants[t] == nil {
					m.wants[t] = &cp
				}
			}
		case w != nil:
			delete(m.wants, id)
			_ = m.putIn(w, stampOf(w), m.viewOf(w), false)
			if n, stands := m.find(id); n != nil && !stands && n.IsBlock() {
				m.detach(n, by)
				m.land(blocksOf(n), n, by, v)
			}
		}
	}
	for _, id := range append(ids, o.ParentID) {
		// What its writer had joined to a run of the block that stands in for id.
		if h := m.standIn(id); h != nil && m.heirOps[h.NodeID()] != nil {
			if id != o.ParentID {
				m.collect(h.NodeID(), by, v)
			}
			for _, k := range slices.Clone(h.Children()) {
				m.collect(k.NodeID(), by, m.viewOf(m.heirOps[h.NodeID()]))
			}
			id = h.NodeID()
		}
		m.oneRun(id, by, v)
	}
	return err
}

// sharesOut reports whether other leaves hold what v's owner saw in run id.
func (m *mergeState) sharesOut(id string, v opView) bool {
	s := m.text[id]
	if s == nil {
		return false
	}
	only, mixed := s.shares(id, v)
	return len(only)+len(mixed) > 0
}

// fetch gets back the block, unknown to v's owner, that others have put node id in, when
// by has taken that out with what it was in: it goes behind node beside, with which by
// has moved id. It reports whether there was one.
func (m *mergeState) fetch(id string, o *OpInsertNode, by opStamp, v opView) bool {
	root, beside := m.rootOf(id), o.Inserted.NodeID()
	parent, _ := FindParent(m.doc, beside)
	if root == nil || root == Node(m.doc) {
		return false
	}
	var block Node
	walkNodes(root, func(x Node) bool {
		if block == nil && x.IsBlock() && x.NodeID() != id && m.born[x.NodeID()] != by && !v(m.born[x.NodeID()]) && FindNode(x, id) != nil {
			block = x
		}
		return block == nil
	})
	if block == nil || FindNode(block, beside) != nil {
		return false
	}
	walkNodes(block, func(x Node) bool { m.answer(x.NodeID(), by, v); return true })
	if len(m.gone[block.NodeID()]) > 0 {
		return false
	}
	if parent == nil {
		if m.standIn(beside) != nil || !o.Inserted.IsBlock() {
			return false
		}
		m.detach(block, by)
		if !m.landBeside(block, o, by, v) {
			m.trash = append(m.trash, block)
			return false
		}
		walkNodes(block, func(x Node) bool { m.show(x.NodeID()); return true })
		_, stands := m.find(id)
		return stands
	}
	at := FindNode(m.doc, beside)
	for at != nil && !at.IsBlock() {
		if at = parent; at == Node(m.doc) {
			return false
		}
		parent, _ = FindParent(m.doc, at.NodeID())
	}
	m.detach(block, by)
	m.seatFor(parent, block, m.kidStrip(parent).behind(parent.NodeID(), at.NodeID()), by, m.born[block.NodeID()])
	walkNodes(block, func(x Node) bool { m.show(x.NodeID()); return true })
	_, stands := m.find(id)
	return stands
}

// settle does what had to wait until node id was back.
func (m *mergeState) settle(id string, by opStamp, v opView) {
	delete(m.wants, id)
	m.collect(id, by, v)
	if j := m.joins[id]; j != nil {
		delete(m.joins, id)
		_ = m.join(j, stampOf(j), m.viewOf(j))
	}
	tails := m.tails[id]
	delete(m.tails, id)
	for _, t := range tails {
		n, stands := m.find(t)
		if n == nil || stands {
			continue
		}
		walkNodes(n, func(x Node) bool { m.answer(x.NodeID(), by, v); return true })
		parent, _ := FindParent(m.doc, id)
		if len(m.gone[t]) > 0 || parent == nil {
			m.tails[id] = append(slices.Clip(m.tails[id]), t)
			continue
		}
		if w := m.wants[t]; w != nil {
			delete(m.wants, t)
			_ = m.putIn(w, stampOf(w), m.viewOf(w), false)
		}
		if _, stands := m.find(t); !stands {
			m.detach(n, by)
			m.seatFor(parent, n, m.kidStrip(parent).behind(parent.NodeID(), id), by, m.born[t])
		}
		walkNodes(n, func(x Node) bool { m.show(x.NodeID()); return true })
		m.settle(t, by, v)
	}
}

// putIn does what insert says, for one op.
func (m *mergeState) putIn(o *OpInsertNode, by opStamp, v opView, own bool) error {
	lost := func(err error) error {
		walkNodes(o.Inserted, func(n Node) bool {
			if _, ok := m.gone[n.NodeID()]; !ok {
				if x, _ := m.find(n.NodeID()); x == nil {
					m.gone[n.NodeID()] = nil
				}
			}
			return true
		})
		return err
	}
	parent, _ := m.find(o.ParentID)
	if parent == nil {
		if err := m.missing(o, o.ParentID); errors.Is(err, errUnknownNode) {
			return err
		}
		// It may have become part of the paragraph ahead of it.
		if s := m.kids[o.ParentID]; s != nil {
			if g, ok := s.place(o.ParentID, o.Index, v, by); ok {
				parent, _ = m.find(s.pieces[g.behind].home)
			}
		}
	}
	// What the sender put back is back even where the node it hangs from is not:
	// others may have moved it out of there.
	moved := false
	walkNodes(o.Inserted, func(n Node) bool {
		if _, ok := m.gone[n.NodeID()]; ok {
			moved = true
			m.answer(n.NodeID(), by, v)
			// What others have put in it comes back with it.
			if x, stands := m.find(n.NodeID()); x != nil && !stands {
				for _, k := range x.Children() {
					if !v(m.born[k.NodeID()]) {
						walkNodes(k, func(y Node) bool { m.answer(y.NodeID(), by, v); return true })
					}
				}
			}
		}
		if x, _ := m.find(n.NodeID()); parent != nil && x != nil && FindNode(x, o.ParentID) != nil {
			parent = nil
		}
		return true
	})
	_, known := m.gone[o.Inserted.NodeID()]
	fresh := !known
	carried := o.Inserted
	if !own {
		carried = carried.Clone()
	}
	if !carried.IsBlock() && moved && !m.roomFor(carried, parent) {
		if gone, _ := m.find(o.ParentID); gone != nil {
			parent = m.stepIn(gone, carried, by, v)
			if s := m.kids[o.ParentID]; parent != nil && parent != gone && s != nil {
				if g, ok := s.place(o.ParentID, o.Index, v, by); ok {
					defer s.haunt(g, carried.NodeID(), by, m.goneFor(o.ParentID, v))
				}
			}
		}
	}
	if parent == nil && !(moved && carried.IsBlock()) {
		return lost(errRetired)
	}
	var back []string
	defer func() {
		for _, id := range back {
			m.show(id)
		}
	}()
	n := m.bring(carried, by, v, &back)
	m.inHand = nil
	if parent != nil {
		m.kidStrip(parent)
	}
	if s := m.kids[o.ParentID]; s != nil {
		s.lay(o.Inserted.NodeID(), by)
		if n == nil {
			if g, ok := s.place(o.ParentID, o.Index, v, by); ok {
				if h := m.standIn(o.Inserted.NodeID()); h != nil && parent != nil {
					// Its sender sees it where that stands which has replaced it.
					if i := s.liveKid(parent.NodeID(), h.NodeID()); i >= 0 {
						g = gap{i, i + 1}
					}
				}
				s.haunt(g, o.Inserted.NodeID(), by, m.goneFor(o.Inserted.NodeID(), v))
			}
		}
	}
	if n == nil {
		return lost(errRetired)
	}
	if n.IsBlock() && fresh && parent != nil {
		from, there := m.inherit(n, parent, o, by, v)
		defer m.strays(from, n, by, v)
		if w := m.wants[from]; w != nil && !v(stampOf(w)) { // the move came first
			defer func() { _ = m.putIn(w, stampOf(w), m.viewOf(w), false) }()
		}
		if there {
			return nil
		}
	}
	if n.IsBlock() && moved && (parent == nil || FindNode(m.doc, parent.NodeID()) == nil) {
		// It was moved into something another has removed meanwhile, which was no
		// word about what is moved.
		if m.landBeside(n, o, by, v) {
			return nil
		}
		if s := m.kids[o.ParentID]; s != nil {
			if g, ok := s.place(o.ParentID, o.Index, v, by); ok {
				s.haunt(g, n.NodeID(), by, m.goneFor(o.ParentID, v))
			}
		}
		if parent == nil {
			parent = n
		}
		m.land(blocksOf(n), parent, by, v)
		return nil
	}
	if n.IsBlock() && moved {
		if parent != m.doc && isContainerBlock(parent) && len(parent.Children()) == 0 && m.born[parent.NodeID()].author == by.author {
			home, at := m.lastPlace(n.NodeID())
			m.wrapThere(parent, home, at, by, v)
		}
		// What else was in there, for its sender, others have put elsewhere.
		if _, quote := parent.(*ContainerNode); quote && len(parent.Children()) == 0 && m.landBeside(n, o, by, v) {
			return nil
		}
	}
	rows := m.kidStrip(parent)
	g, ok := rows.place(o.ParentID, o.Index, v, by)
	if !ok {
		g = rows.end(parent.NodeID())
	} else if home := rows.pieces[g.behind].home; home != parent.NodeID() {
		// The paragraph was broken in two there.
		if x, _ := m.find(home); x != nil {
			parent = x
			if s := m.kidStrip(x); s != rows {
				g = s.end(home) // it has started afresh since
			}
		}
	}
	if moved && m.cameOut(n.NodeID(), rows.pieces[g.behind].node, by) {
		s := m.kidStrip(parent)
		p := s.fresh(pieceID{by: by, src: n.NodeID()}, g)
		p.node = n.NodeID()
		at := s.past(g.behind, v)
		s.seat(gap{g.behind, at}, p)
		parent.InsertChildAt(s.liveBefore(parent.NodeID(), at), n)
	} else {
		m.seat(parent, n, g, by, v)
	}
	m.touch(by, parent.NodeID(), n.NodeID())
	return nil
}

// cameOut reports whether by's author has taken node id out of what is in block, to
// put it right behind it: a quote or a list that is unwrapped. Nothing of others
// comes between the two then.
func (m *mergeState) cameOut(id, block string, by opStamp) bool {
	b, _ := m.find(block)
	if b == nil {
		return false
	}
	found := false
	walkNodes(b, func(x Node) bool {
		if s := m.kids[x.NodeID()]; s != nil {
			for i := range s.pieces {
				p := &s.pieces[i]
				found = found || p.node == id && p.home == x.NodeID() && len(p.cuts) > 0 && p.cuts[len(p.cuts)-1].by.author == by.author
			}
		}
		return !found
	})
	return found
}

// inherit notes which block n, a new one, takes the place of: its writer has just
// taken that out there. When others had put it elsewhere before, unknown to n's
// writer, n goes to where it was, and there is true.
func (m *mergeState) inherit(n, parent Node, o *OpInsertNode, by opStamp, v opView) (from string, there bool) {
	rows := m.kidStrip(parent)
	g, ok := rows.place(o.ParentID, o.Index, v, by)
	if !ok {
		return "", false
	}
	var last opStamp
	for i := g.behind + 1; i < len(rows.pieces) && !rows.pieces[i].seenIn(o.ParentID, v); i++ {
		p := &rows.pieces[i]
		if p.node == "" || !p.known(v) || p.where(v) != o.ParentID {
			continue
		}
		for _, s := range m.gone[p.node] {
			if s.author == by.author && v(s) && last.before(s) {
				last, from = s, p.node
			}
		}
	}
	if x, _ := m.find(from); x == nil || !x.IsBlock() {
		return "", false
	}
	m.heirs[from], m.heirOps[n.NodeID()] = n.NodeID(), o
	m.cutoffs[n.NodeID()] = slices.Concat(m.cutoffs[from], m.cutoffs[n.NodeID()])
	if p := &rows.pieces[g.behind]; p.node != "" && p.made.author == by.author && last.before(p.made) {
		return from, false // it goes behind something else that came in the place of that
	}
	home, at := m.lastPlace(from)
	if home == nil || at < 0 || home == parent || FindNode(m.doc, home.NodeID()) == nil || m.knownPlace(home, at, v) {
		return from, false
	}
	with := m.stranger(home, at, v)
	rows.haunt(g, n.NodeID(), by, with)
	m.seatFor(home, n, gap{at, at + 1}, by, with)
	m.touch(by, home.NodeID(), n.NodeID())
	return from, true
}

// roomFor reports whether run or embed n can go in paragraph parent.
func (m *mergeState) roomFor(n, parent Node) bool {
	if parent == nil || FindNode(m.doc, parent.NodeID()) == nil {
		return false
	}
	_, code := parent.(*CodeBlockNode)
	return !code || isTextRun(n)
}

// stepIn is what takes run or embed n, which its sender has moved to paragraph gone,
// where that is gone: the block that has taken its place, or the paragraph itself, which
// comes back without what it held. Nil when there is no telling where.
func (m *mergeState) stepIn(gone, n Node, by opStamp, v opView) Node {
	x := gone
	for range len(m.heirs) {
		h, _ := m.find(m.heirs[x.NodeID()])
		if h == nil {
			break
		}
		if m.roomFor(n, h) {
			return h
		}
		x = h
	}
	if isContainerBlock(gone) || FindNode(m.doc, gone.NodeID()) != nil {
		return nil
	}
	m.revive(gone, by, func(id string) bool {
		k, _ := m.find(id)
		if m.putBy(id).author != by.author || k.IsBlock() {
			return false
		}
		m.gone[id] = nil
		if s := m.text[id]; s != nil {
			for i := range s.pieces {
				if s.lift(i, by, func(c pieceCut) bool { return c.leaf == id && len(c.back) == 0 }) {
					m.show(s.pieces[i].home)
				}
			}
		}
		return true
	})
	m.land([]Node{gone}, x, by, v)
	if parent, _ := FindParent(m.doc, gone.NodeID()); parent != nil {
		s := m.kidStrip(parent)
		if i := s.liveKid(parent.NodeID(), gone.NodeID()); i >= 0 {
			s.own()
			s.pieces[i].saved = true
		}
	}
	for _, leaf := range LeavesInOrder(gone) {
		m.show(leaf.NodeID())
	}
	return gone
}

// revive makes paragraph x, which is gone, ready to stand again with only those
// children that keep picks.
func (m *mergeState) revive(x Node, by opStamp, keep func(id string) bool) {
	for _, k := range slices.Clone(x.Children()) {
		if !keep(k.NodeID()) {
			m.detach(k, by)
			m.trash = append(m.trash, k)
		}
	}
	m.gone[x.NodeID()] = nil
	m.detach(x, by)
}

// wrapThere puts wrap, the new quote or list that by moves something to, where that
// was last: at index at in home's strip. When others had put it there, unknown to v's
// owner, as when they have quoted it too, what stands around it there keeps its place
// before or behind it.
func (m *mergeState) wrapThere(wrap, home Node, at int, by opStamp, v opView) {
	if home == nil || at < 0 || home == wrap || FindNode(m.doc, home.NodeID()) == nil || FindNode(wrap, home.NodeID()) != nil {
		return
	}
	because := m.stranger(home, at, v)
	if because == (opStamp{}) || because.author == by.author {
		return
	}
	ahead := m.kidStrip(home).liveBefore(home.NodeID(), at)
	into, to := home, gap{at, at + 1}
	switch _, list := home.(*ListNode); {
	case ahead == len(home.Children()):
		return // behind home, where it is, is right
	case ahead == 0:
		if into, _ = FindParent(m.doc, home.NodeID()); into == nil {
			return
		}
		i := m.kidStrip(into).liveKid(into.NodeID(), home.NodeID())
		to = gap{i - 1, i}
	case list:
		return
	}
	if _, list := into.(*ListNode); list || into == wrap || FindNode(wrap, into.NodeID()) != nil {
		return
	}
	old, i := FindParent(m.doc, wrap.NodeID())
	if old == nil {
		return
	}
	s := m.kidStrip(old)
	s.cut(s.liveKid(old.NodeID(), wrap.NodeID()), pieceCut{by: because})
	old.RemoveChildAt(i)
	if into == old && s != nil {
		at := m.kidStrip(into).liveKid(into.NodeID(), home.NodeID())
		if into != home {
			to = gap{at - 1, at}
		}
	}
	m.seatFor(into, wrap, to, by, because)
	m.touch(by, old.NodeID(), into.NodeID())
}

// strays gives n, which has taken the place of block from, what others had put into that
// one unknown to v's owner, as when they joined a paragraph to it. What n cannot hold
// brings from back, right behind n.
func (m *mergeState) strays(from string, n Node, by opStamp, v opView) {
	x, stands := m.find(from)
	if x == nil || stands || isContainerBlock(x) || isContainerBlock(n) || FindNode(m.doc, n.NodeID()) == nil {
		return
	}
	_, code := n.(*CodeBlockNode)
	s, stay := m.kidStrip(x), false
	for _, k := range slices.Clone(x.Children()) {
		id := k.NodeID()
		i := s.liveKid(from, id)
		if m.placed(id, v) {
			continue
		}
		with := m.putBy(id)
		if v(with) {
			with = m.putFor(id)
		}
		m.answer(id, by, v)
		if len(m.gone[id]) > 0 {
			continue
		}
		if code && !isTextRun(k) {
			stay = true
			continue
		}
		rows := m.kidStrip(n)
		g := gap{0, 1}
		for i--; i >= 0; i-- {
			if at := rows.liveKid(n.NodeID(), s.pieces[i].node); s.pieces[i].node != "" && at >= 0 {
				g = gap{at, at + 1}
				break
			}
		}
		m.detach(k, by)
		m.seatFor(n, k, g, by, with)
		m.show(id)
		m.touch(by, n.NodeID())
	}
	if parent, _ := FindParent(m.doc, n.NodeID()); stay && parent != nil {
		m.revive(x, by, func(id string) bool { return !m.placed(id, v) && len(m.gone[id]) == 0 })
		m.seat(parent, x, m.kidStrip(parent).behind(parent.NodeID(), n.NodeID()), by, everything)
		m.touch(by, parent.NodeID())
	}
}

// knownPlace reports whether v's owner knows that what is, or was, at index at in
// home's strip is there.
func (m *mergeState) knownPlace(home Node, at int, v opView) bool {
	return m.stranger(home, at, v) == opStamp{}
}

// stranger is an op that v's owner does not know and that is why what is, or was, at
// index at in home's strip is there; nothing when there is none.
func (m *mergeState) stranger(home Node, at int, v opView) opStamp {
	p := &m.kidStrip(home).pieces[at]
	for _, s := range []opStamp{p.since(), p.with} {
		if !v(s) {
			return s
		}
	}
	for n := home; n != nil && n != m.doc; n, _ = FindParent(m.doc, n.NodeID()) {
		for _, s := range []opStamp{m.born[n.NodeID()], m.putBy(n.NodeID()), m.putFor(n.NodeID())} {
			if !v(s) {
				return s
			}
		}
	}
	return opStamp{}
}

// heir is what stands in for block id, which somebody else has taken out while by,
// who has not heard of that, was moving it: the block they put in its place. Nil
// when there is none, or when that one has been moved itself.
func (m *mergeState) heir(carried Node, id string, by opStamp, v opView, back *[]string) Node {
	for tried := map[string]bool{}; !tried[id]; { // two may have replaced each other
		tried[id] = true
		h, ok := m.heirs[id]
		n, stands := m.find(h)
		if !ok || !m.held(id, v) || v(m.born[h]) || stands && m.putBy(h) != m.born[h] && !v(m.putBy(h)) {
			return nil
		}
		if n == nil || slices.ContainsFunc(m.inHand, func(x Node) bool { return FindNode(x, h) != nil }) {
			return nil
		}
		for _, x := range []Node{carried, n} {
			walkNodes(x, func(x Node) bool {
				m.answer(x.NodeID(), by, v)
				*back = append(*back, x.NodeID())
				return true
			})
		}
		if len(m.gone[h]) > 0 {
			id = h
			continue
		}
		m.detach(n, by)
		m.inHand = append(m.inHand, n)
		return n
	}
	return nil
}

// bring makes the node an insertion carries: where that one is here already, in
// the document or the trash, with what others have done to it since. back
// collects the leaves whose text must be written again. Nil means that the
// node stays removed.
func (m *mergeState) bring(carried Node, by opStamp, v opView, back *[]string) Node {
	id := carried.NodeID()
	m.answer(id, by, v)
	if len(m.gone[id]) > 0 {
		return m.heir(carried, id, by, v, back)
	}
	if slices.ContainsFunc(m.inHand, func(n Node) bool { return FindNode(n, id) != nil }) {
		return nil
	}
	if _, ok := m.gone[id]; !ok {
		m.gone[id] = nil // known from here on
		if x, _ := m.find(id); x == nil {
			m.born[id] = by
		}
	}
	n, stands := m.find(id)
	if n != nil && (stands || m.touchedUnseen(n, v, "") || sameNode(carried, m.was[id]) || m.sharesOut(id, v)) {
		m.detach(n, by)
		m.inHand = append(m.inHand, n)
		m.prune(n, by, v, back)
		m.reunite(n, carried, by, v, back)
		return n
	}
	if n != nil {
		m.unbin(id)
	} else if m.within(id, v) {
		return nil
	}
	if isTextRun(carried) {
		if s := m.text[id]; s != nil && s.textOf(id) != carried.Text() {
			// Not the leaf that went: what was typed in that one is not in this.
			forget(m.text, id, by)
			m.text[id] = newTextStrip(id, carried.Text(), by)
		}
		return carried
	}
	kids := carried.Children()
	if len(kids) == 0 {
		forget(m.kids, id, by)
		return carried
	}
	out := make([]Node, 0, len(kids))
	for _, k := range kids {
		if b := m.bring(k, by, v, back); b != nil {
			out = append(out, b)
		}
	}
	if len(out) == 0 && (isContainerBlock(carried) || !slices.ContainsFunc(kids, func(k Node) bool { return !m.within(k.NodeID(), v) })) {
		return nil // it was made only to hold what stays away
	}
	carried.SetChildren(out)
	if s := m.kids[id]; s != nil && !slices.Equal(s.kids(id), nodeIDs(out)) {
		forget(m.kids, id, by)
	}
	return carried
}

// within reports whether what v's owner saw in run id is in another run, which stands,
// unknown to them.
func (m *mergeState) within(id string, v opView) bool {
	s := m.text[id]
	return s != nil && slices.ContainsFunc(s.pieces, func(p piece) bool {
		if p.home == id || p.size() == 0 || !p.live() || !p.known(v) || p.where(v) != id || m.text[p.home] != s {
			return false
		}
		_, stands := m.find(p.home)
		return stands
	})
}

// prune answers the removals of what n holds, as bring does for n, and takes out
// what stays removed.
func (m *mergeState) prune(n Node, by opStamp, v opView, back *[]string) {
	*back = append(*back, n.NodeID())
	for _, k := range slices.Clone(n.Children()) {
		m.answer(k.NodeID(), by, v)
		if len(m.gone[k.NodeID()]) > 0 {
			// n is in neither the document nor the trash right now.
			s := m.kidStrip(n)
			s.cut(s.liveKid(n.NodeID(), k.NodeID()), pieceCut{by: m.gone[k.NodeID()][0]})
			n.RemoveChildAt(slices.Index(n.Children(), k))
			m.trash = append(m.trash, k)
			continue
		}
		m.prune(k, by, v, back)
	}
}

// reunite gives n, which has just been brought back, the children that carried
// has and that were taken from n since: they come back with it, but for those
// somebody has put elsewhere unknown to v's owner.
func (m *mergeState) reunite(n, carried Node, by opStamp, v opView, back *[]string) {
	at := -1
	for _, c := range carried.Children() {
		id := c.NodeID()
		if i := slices.Index(nodeIDs(n.Children()), id); i >= 0 {
			at = i
			m.reunite(n.Children()[i], c, by, v, back)
			continue
		}
		if FindNode(n, id) != nil {
			continue
		}
		m.answer(id, by, v)
		if !m.placed(id, v) && !m.saved(id) {
			continue
		}
		b := m.bring(c, by, v, back)
		if b == nil {
			continue
		}
		s := m.kidStrip(n)
		behind := s.start(n.NodeID())
		if at >= 0 {
			behind = s.liveKid(n.NodeID(), n.Children()[at].NodeID())
		}
		m.seat(n, b, gap{behind, behind + 1}, by, everything)
		at = slices.Index(n.Children(), b)
	}
}

// putFor is the op that node id is where it is for, unknown to the writer of the one
// that put it there.
func (m *mergeState) putFor(id string) opStamp {
	if parent, _ := FindParent(m.rootOf(id), id); parent != nil {
		if s := m.kids[parent.NodeID()]; s != nil {
			if i := s.liveKid(parent.NodeID(), id); i >= 0 {
				return s.pieces[i].with
			}
		}
	}
	return opStamp{}
}

// saved reports whether node id is where it is only because what held it was gone when
// something was put in it. It goes back with that.
func (m *mergeState) saved(id string) bool {
	parent, _ := FindParent(m.doc, id)
	if parent == nil {
		return false
	}
	s := m.kids[parent.NodeID()]
	if s == nil {
		return false
	}
	i := s.liveKid(parent.NodeID(), id)
	return i >= 0 && s.pieces[i].saved
}

// placed reports whether v's owner knows that node id is where it is.
func (m *mergeState) placed(id string, v opView) bool {
	if parent, _ := FindParent(m.rootOf(id), id); parent != nil {
		if s := m.kids[parent.NodeID()]; s != nil && !s.placed(parent.NodeID(), id, v) {
			return false
		}
	}
	return v(m.putBy(id))
}

// putBy is the op that put the node id where it is, in the document or in something
// that lies in the trash.
func (m *mergeState) putBy(id string) opStamp {
	for _, root := range append([]Node{m.doc}, m.trash...) {
		if parent, _ := FindParent(root, id); parent != nil {
			if s := m.kids[parent.NodeID()]; s != nil {
				if i := s.liveKid(parent.NodeID(), id); i >= 0 {
					p := &s.pieces[i]
					at := p.since()
					for _, mv := range p.moves {
						if at.before(mv.by) && len(mv.but) == 0 {
							at = mv.by
						}
					}
					return at
				}
			}
			return m.born[parent.NodeID()]
		}
	}
	return opStamp{}
}

func nodeIDs(nodes []Node) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.NodeID()
	}
	return out
}

// sameNode compares two nodes as a peer would: by what the codec sends of them.
func sameNode(a, b Node) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Type() != b.Type() || a.NodeID() != b.NodeID() || a.Text() != b.Text() || len(a.Children()) != len(b.Children()) || !sameWireAttrs(a.Attrs(), b.Attrs()) {
		return false
	}
	for i, k := range a.Children() {
		if !sameNode(k, b.Children()[i]) {
			return false
		}
	}
	return true
}

// highlightAttr is where a highlighter keeps its colours on a code block's text:
// each editor works them out for itself.
const highlightAttr = "spans"

func sameWireAttrs(a, b map[string]any) bool {
	covers := func(a, b map[string]any) bool {
		for k, v := range a {
			if o, ok := b[k]; k != highlightAttr && (!ok || !sameWireValue(encodeAttrValue(v), encodeAttrValue(o))) {
				return false
			}
		}
		return true
	}
	return covers(a, b) && covers(b, a)
}

// sameWireValue compares two values that encodeAttrValue made.
func sameWireValue(a, b any) bool {
	switch a := a.(type) {
	case []any:
		b, ok := b.([]any)
		return ok && slices.EqualFunc(a, b, sameWireValue)
	case map[string]any:
		b, ok := b.(map[string]any)
		return ok && maps.EqualFunc(a, b, sameWireValue)
	}
	switch b.(type) {
	case []any, map[string]any:
		return false
	}
	return a == b
}

// graft makes live the same document as want, keeping the nodes of live that
// are in both: embeds hold widgets, and layouts and callers hold on to nodes.
func graft(live, want Node) {
	had := map[string]Node{}
	walkNodes(live, func(n Node) bool {
		had[n.NodeID()] = n
		return true
	})
	var build func(w Node) Node
	build = func(w Node) Node {
		n := had[w.NodeID()]
		if n == nil || n.Type() != w.Type() {
			n = w
		} else {
			if n.Text() != w.Text() {
				n.SetText(w.Text())
			}
			if !sameWireAttrs(n.Attrs(), w.Attrs()) {
				baseOf(n).attrs = w.Attrs()
			}
		}
		kids := make([]Node, 0, len(w.Children()))
		for _, k := range w.Children() {
			kids = append(kids, build(k))
		}
		n.SetChildren(kids)
		return n
	}
	build(want)
	if d, ok := live.(*DocNode); ok {
		d.SetMeta(MetaOf(want))
	}
}
