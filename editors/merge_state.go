package editors

import (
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
	// inHand are the nodes an insertion has taken out and not put back yet.
	inHand []Node
	// waiting are the ops that name a node nobody here has heard of yet.
	waiting []*mergeEntry
}

func newMergeState(doc Node) *mergeState {
	return &mergeState{doc: doc, was: map[string]Node{}, wants: map[string]*OpInsertNode{}, joins: map[string]*OpJoinNodes{}, tails: map[string][]string{}, hidden: map[string]string{}, gone: map[string][]opStamp{}, born: map[string]opStamp{}, text: map[string]*strip{}, kids: map[string]*strip{}, touched: map[string][]opStamp{}}
}

func (m *mergeState) clone() *mergeState {
	c := &mergeState{
		doc: m.doc.Clone(), was: maps.Clone(m.was), wants: maps.Clone(m.wants), joins: maps.Clone(m.joins), tails: maps.Clone(m.tails), hidden: maps.Clone(m.hidden), gone: maps.Clone(m.gone), born: maps.Clone(m.born), touched: maps.Clone(m.touched),
		text: make(map[string]*strip, len(m.text)), kids: make(map[string]*strip, len(m.kids)), waiting: slices.Clone(m.waiting),
	}
	for _, n := range m.trash {
		c.trash = append(c.trash, n.Clone())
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
// is not to be trusted with a place, so it starts afresh, on every replica alike.
func (m *mergeState) kidStrip(n Node) *strip {
	s := m.kids[n.NodeID()]
	if s == nil || !slices.Equal(s.kids(n.NodeID()), nodeIDs(n.Children())) {
		s = newKidStrip(n.NodeID(), n.Children())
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
	by, v := stampOf(op), viewOf(op)
	switch o := op.(type) {
	case *OpInsertText:
		return m.replace(op, Range{Anchor: Position{o.NodeID, o.Offset}, Focus: Position{o.NodeID, o.Offset}}, o.Text, by, v)
	case *OpDeleteRange:
		return m.replace(op, o.Range, "", by, v)
	case *OpReplaceRange:
		return m.replace(op, o.Range, o.NewText, by, v)
	case *OpSplitNode:
		return m.split(o, by, v)
	case *OpJoinNodes:
		return m.join(o, by)
	case *OpInsertNode:
		return m.insert(o, by, v, own)
	case *OpRemoveNode:
		return m.remove(o, by, v)
	case *OpSetAttr:
		n, _ := m.find(o.NodeID)
		if n == nil {
			return m.missing(op, o.NodeID)
		}
		n.SetAttr(o.Key, o.Value)
		m.touch(by, o.NodeID)
		return nil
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
			if slices.Contains(hit, i) || len(p.text) > 0 && !v(p.made) {
				s.cut(i, pieceCut{by: by})
				changed[p.home] = true
			}
		}
	}
	if text != "" {
		g, _ := s.place(id, a, v, by)
		p := s.fresh(pieceID{by: by}, g, id, v)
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
	if root == nil {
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
	if parent == nil {
		m.trash = append(m.trash, tail)
		m.tails[block.NodeID()] = append(slices.Clip(m.tails[block.NodeID()]), o.NewBlockID)
	} else {
		rows.put(rows.behind(parent.NodeID(), block.NodeID()), piece{id: pieceID{by: by}, node: o.NewBlockID, made: by, first: parent.NodeID(), home: parent.NodeID()}, v)
		arrange(parent, rows)
		m.touch(by, parent.NodeID())
	}
	if root != m.doc {
		for _, id := range fresh {
			for _, s := range m.gone[block.NodeID()] {
				m.retire(id, s)
			}
		}
	}
	start := inline.mark(inline.behind(block.NodeID(), home), o.NewBlockID, by)
	for i := start + 1; i < len(inline.pieces); i++ {
		if inline.pieces[i].home == block.NodeID() {
			inline.move(i, by, o.NewBlockID)
		}
	}
	m.kids[o.NewBlockID] = inline
	at := start
	for _, k := range tail.Children() {
		if i := inline.liveKid(o.NewBlockID, k.NodeID()); i >= 0 {
			at = i
			continue
		}
		inline.put(gap{at, at + 1}, piece{id: pieceID{by: by, src: k.NodeID()}, node: k.NodeID(), made: by, first: o.NewBlockID, home: o.NewBlockID}, v)
		at = inline.liveKid(o.NewBlockID, k.NodeID())
	}
	arrange(tail, inline)
	for i := s.mark(g, o.NewLeafID, by) + 1; i < len(s.pieces); i++ {
		if s.pieces[i].home == home {
			s.move(i, by, o.NewLeafID)
		}
	}
	m.text[o.NewLeafID] = s
	m.show(home)
	m.show(o.NewLeafID)
	m.touch(by, home, block.NodeID(), o.NewBlockID, o.NewLeafID)
	return nil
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
func (m *mergeState) join(o *OpJoinNodes, by opStamp) error {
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
	if left == nil || right == nil {
		// It waits for one that has never been here, not for one that is gone.
		if err := m.missing(o, o.LeftBlockID); left == nil && errors.Is(err, errUnknownNode) {
			return err
		}
		if err := m.missing(o, o.RightBlockID); right == nil && errors.Is(err, errUnknownNode) {
			return err
		}
		return errRetired
	}
	if left == right || isContainerBlock(left) || isContainerBlock(right) {
		return errors.New("join-nodes: not two paragraphs")
	}
	if !stands {
		m.joins[left.NodeID()] = o
		return errRetired
	}
	parent, at := FindParent(m.doc, left.NodeID())
	if parent == nil {
		return errors.New("join-nodes: the paragraph has no parent")
	}
	if at++; at == len(parent.Children()) || parent.Children()[at] != right {
		m.detach(right, by)
		m.seat(parent, right, m.kidStrip(parent).behind(parent.NodeID(), left.NodeID()), parent.NodeID(), by, func(opStamp) bool { return true })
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
	// As in OpJoinNodes.Apply: text flows into text, anything else moves whole.
	var into, from Node
	kids := slices.Clone(right.Children())
	dropped := leadingCheckboxEmbed(right)
	if dropped != nil {
		kids = kids[1:]
	}
	if leaves := LeavesInOrder(left); len(left.Children()) > 0 && len(leaves) > 0 && len(kids) > 0 {
		if last := leaves[len(leaves)-1]; isTextRun(last) && isTextRun(kids[0]) {
			into, from = last, kids[0]
			m.textStrip(into.NodeID())
			m.textStrip(from.NodeID())
		}
	}
	cp := *o
	cp.LeftBlockID = left.NodeID()
	if err := cp.Apply(m.doc); err != nil {
		return err
	}
	rows.cut(rows.liveKid(parent.NodeID(), right.NodeID()), pieceCut{by: by})
	if s := flow(m.kids, right.NodeID(), left.NodeID(), by); s != nil {
		if dropped != nil {
			s.cut(s.liveKid(left.NodeID(), dropped.NodeID()), pieceCut{by: by})
		}
		if from != nil {
			s.cut(s.liveKid(left.NodeID(), from.NodeID()), pieceCut{by: by})
		}
	}
	m.retire(right.NodeID(), by)
	if dropped != nil {
		m.retire(dropped.NodeID(), by)
	}
	if from != nil {
		m.retire(from.NodeID(), by)
		flow(m.text, from.NodeID(), into.NodeID(), by)
		m.show(into.NodeID())
		m.touch(by, into.NodeID())
	}
	for _, k := range kids {
		m.show(k.NodeID())
		// Somebody has removed it, unknown to the sender.
		if id := k.NodeID(); (from == nil || k != from) && len(m.gone[id]) > 0 {
			s := m.kidStrip(left)
			s.cut(s.liveKid(left.NodeID(), id), pieceCut{by: m.gone[id][0], leaf: id})
			left.RemoveChildAt(slices.Index(left.Children(), k))
			m.trash = append(m.trash, k)
			m.hidden[id] = left.NodeID()
		}
	}
	m.touch(by, left.NodeID(), parent.NodeID())
	return nil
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
		a.pieces = slices.Insert(a.pieces, end+1, b.pieces...)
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
		walkNodes(n.Clone(), func(x Node) bool {
			m.was[x.NodeID()] = x
			return true
		})
	}
	if stands {
		m.rescue(n, by, v)
	}
	m.detach(n, by)
	m.trash = append(m.trash, n)
	var moved []string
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

// rescue takes out of n, which is about to be removed, the blocks that others
// have moved into it unknown to v's owner, who saw them elsewhere and did not
// mean them. They go right behind n.
func (m *mergeState) rescue(n Node, by opStamp, v opView) {
	var strays []Node
	var look func(x Node, unseen bool)
	look = func(x Node, unseen bool) {
		s := m.kids[x.NodeID()]
		for _, k := range x.Children() {
			unseen := unseen || s != nil && !v(s.sinceKid(x.NodeID(), k.NodeID()))
			if unseen && k.IsBlock() && v(m.born[k.NodeID()]) {
				strays = append(strays, blocksOf(k)...)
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
	m.land(strays, n, by, v)
}

// land puts blocks into the document next to where n stands or last stood.
func (m *mergeState) land(blocks []Node, n Node, by opStamp, v opView) {
	parent, behind := m.doc, 0
	for id := n.NodeID(); ; {
		home, at := m.lastPlace(id)
		if home == nil {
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
		m.seat(parent, b, gap{behind, behind + 1}, parent.NodeID(), by, func(opStamp) bool { return true })
		behind++
	}
	m.touch(by, parent.NodeID())
}

// seat makes n a child of parent at g, a place in home as v's owner saw it.
func (m *mergeState) seat(parent, n Node, g gap, home string, by opStamp, v opView) {
	s := m.kidStrip(parent)
	p := s.fresh(pieceID{by: by, src: n.NodeID()}, g, home, v)
	p.node = n.NodeID()
	s.put(g, p, v)
	parent.InsertChildAt(s.liveBefore(parent.NodeID(), s.liveKid(parent.NodeID(), n.NodeID())), n)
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
			if p := &s.pieces[i]; p.node == id && p.home == home && !p.live() {
				if cut := p.cuts[len(p.cuts)-1].by; parent == nil || last.before(cut) {
					if n, _ := m.find(home); n != nil {
						parent, at, last = n, i, cut
					}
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
	var ids []string
	walkNodes(o.Inserted, func(n Node) bool { ids = append(ids, n.NodeID()); return true })
	err := m.putIn(o, by, v, own)
	if errors.Is(err, errUnknownNode) {
		return err
	}
	for _, id := range ids {
		_, stands := m.find(id)
		w := m.wants[id]
		switch {
		case stands:
			m.settle(id, by, v)
		case len(m.gone[id]) > 0:
			m.wants[id] = o
		case w != nil:
			delete(m.wants, id)
			_ = m.putIn(w, stampOf(w), viewOf(w), false)
			if n, stands := m.find(id); n != nil && !stands && n.IsBlock() {
				m.detach(n, by)
				m.land(blocksOf(n), n, by, v)
			}
		}
	}
	return err
}

// settle does what had to wait until node id was back.
func (m *mergeState) settle(id string, by opStamp, v opView) {
	delete(m.wants, id)
	if j := m.joins[id]; j != nil {
		delete(m.joins, id)
		_ = m.join(j, stampOf(j))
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
			_ = m.putIn(w, stampOf(w), viewOf(w), false)
		}
		if _, stands := m.find(t); !stands {
			m.detach(n, by)
			m.seat(parent, n, m.kidStrip(parent).behind(parent.NodeID(), id), parent.NodeID(), by, func(opStamp) bool { return true })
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
		}
		if x, _ := m.find(n.NodeID()); parent != nil && x != nil && FindNode(x, o.ParentID) != nil {
			parent = nil
		}
		return true
	})
	carried := o.Inserted
	if !own {
		carried = carried.Clone()
	}
	if parent == nil && !(moved && carried.IsBlock()) {
		return lost(errRetired)
	}
	var back []string
	n := m.bring(carried, by, v, &back)
	m.inHand = nil
	if n == nil {
		return lost(errRetired)
	}
	defer func() {
		for _, id := range back {
			m.show(id)
		}
	}()
	if n.IsBlock() && moved && (parent == nil || FindNode(m.doc, parent.NodeID()) == nil) {
		// It was moved into something another has removed meanwhile, which was no
		// word about what is moved.
		if parent == nil {
			parent = n
		}
		m.land(blocksOf(n), parent, by, v)
		return nil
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
	m.seat(parent, n, g, o.ParentID, by, v)
	m.touch(by, parent.NodeID(), n.NodeID())
	return nil
}

// bring makes the node an insertion carries: where that one is here already, in
// the document or the trash, with what others have done to it since. back
// collects the leaves whose text must be written again. Nil means that the
// node stays removed.
func (m *mergeState) bring(carried Node, by opStamp, v opView, back *[]string) Node {
	id := carried.NodeID()
	m.answer(id, by, v)
	if len(m.gone[id]) > 0 || slices.ContainsFunc(m.inHand, func(n Node) bool { return FindNode(n, id) != nil }) {
		return nil
	}
	if _, ok := m.gone[id]; !ok {
		m.gone[id] = nil // known from here on
		if x, _ := m.find(id); x == nil {
			m.born[id] = by
		}
	}
	n, stands := m.find(id)
	if n != nil && (stands || m.touchedUnseen(n, v, "") || sameNode(carried, m.was[id])) {
		m.detach(n, by)
		m.inHand = append(m.inHand, n)
		m.prune(n, by, v, back)
		m.reunite(n, carried, by, v, back)
		return n
	}
	if n != nil {
		m.unbin(id)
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
	if len(out) == 0 && isContainerBlock(carried) {
		return nil // it was made only to hold what stays away
	}
	carried.SetChildren(out)
	if s := m.kids[id]; s != nil && !slices.Equal(s.kids(id), nodeIDs(out)) {
		forget(m.kids, id, by)
	}
	return carried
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
		if _, stands := m.find(id); stands && !v(m.putBy(id)) {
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
		m.seat(n, b, gap{behind, behind + 1}, n.NodeID(), by, func(opStamp) bool { return true })
		at = slices.Index(nodeIDs(n.Children()), id)
	}
}

// putBy is the op that put the node id, which stands in the document, where it is.
func (m *mergeState) putBy(id string) opStamp {
	parent, _ := FindParent(m.doc, id)
	if parent == nil || m.kids[parent.NodeID()] == nil {
		return opStamp{}
	}
	return m.kids[parent.NodeID()].sinceKid(parent.NodeID(), id)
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
