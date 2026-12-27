package editors

import (
	"cmp"
	"fmt"
	"slices"
)

// Text runs that are cut in two, put together again and given another look, by
// several people at once. What a mark covers is characters: the ones its sender saw
// in the run it names, in whatever runs they are by now.

// style is a change of one attribute of a node.
type style struct {
	by  opStamp
	key string
}

// restyle records that by has set key on node id.
func (m *mergeState) restyle(id, key string, by opStamp) {
	list := slices.DeleteFunc(slices.Clone(m.styled[id]), func(s style) bool { return s.key == key && s.by.author == by.author })
	m.styled[id] = append(list, style{by, key})
}

// splitRun folds an OpSplitRun.
func (m *mergeState) splitRun(o *OpSplitRun, by opStamp, v opView) error {
	id := o.NewLeafID
	lost := func(err error) error {
		if _, ok := m.gone[id]; !ok {
			m.gone[id] = nil // later ops in it are lost too, and do not wait
		}
		return err
	}
	if n, _ := m.find(id); n != nil {
		if s := m.textStrip(o.LeafID); !m.twin(by, id, v) && s != nil && s == m.text[id] {
			// The sender has joined it to the run ahead, where others wanted it apart, and
			// now takes that back: they see it on its own again, too.
			if g, ok := s.place(o.LeafID, o.Offset, v, by); ok {
				for i := g.behind + 1; i < len(s.pieces); i++ {
					s.recall(i, by, o.LeafID, id, nil)
				}
			}
		}
		return errRetired
	}
	s := m.textStrip(o.LeafID)
	if s == nil {
		if n, _ := m.find(o.LeafID); n != nil {
			return lost(fmt.Errorf("split-run: %q holds no text", o.LeafID))
		}
		err := m.missing(o, o.LeafID)
		if err == errRetired {
			return lost(err)
		}
		return err
	}
	g, ok := s.place(o.LeafID, o.Offset, v, by)
	if !ok {
		return lost(errRetired)
	}
	m.answer(id, by, v)
	if len(m.gone[id]) > 0 || !m.cutLeaf(s, g, o.LeafID, id, by, v) {
		return lost(errRetired)
	}
	m.oneRun(m.blockOf(id), by, v)
	return nil
}

// cutLeaf breaks the leaf that g, a gap in s, is in, and that the sender saw as seen:
// what is behind the gap goes to a new leaf id right behind it. It reports false when
// that leaf is no more.
func (m *mergeState) cutLeaf(s *strip, g gap, seen, id string, by opStamp, v opView) bool {
	home := s.pieces[g.behind].home
	leaf, _ := m.find(home)
	if leaf == nil || !isTextRun(leaf) || m.text[home] != s { // it has started afresh
		return false
	}
	parent, _ := FindParent(m.rootOf(home), home)
	if m.text[id] != s {
		forget(m.text, id, by)
	}
	s.carry(s.mark(g, id, by)+1, by, home, seen, id, v)
	m.text[id] = s
	tail := leaf.Clone()
	baseOf(tail).id = id
	leaf.SetText(s.textOf(home))
	tail.SetText(s.textOf(id))
	if _, ok := m.gone[id]; !ok {
		m.gone[id] = nil
		m.born[id] = by
	}
	for _, r := range m.gone[home] {
		m.retire(id, r)
	}
	m.styled[id] = m.styled[home]
	m.cutOffBehind(home, id)
	m.touch(by, home, id)
	m.touchLike(home, id)
	if parent == nil {
		m.trash = append(m.trash, tail)
		return true
	}
	// Right behind it, ahead of what others have put there.
	rows := m.kidStrip(parent)
	next := rows.behind(parent.NodeID(), home)
	p := rows.fresh(pieceID{by: by, src: id}, next)
	p.node = id
	if rows.restore(next, p, v) != restored {
		rows.seatTail(next, p)
	}
	parent.InsertChildAt(rows.liveBefore(parent.NodeID(), rows.liveKid(parent.NodeID(), id)), tail)
	m.touch(by, parent.NodeID())
	return true
}

// cutOffBehind notes that id was cut off home. What was cut off that before stands
// behind what id got, and so is off id now.
func (m *mergeState) cutOffBehind(home, id string) {
	if !slices.Contains(m.cutoffs[home], id) {
		m.cutoffs[id] = slices.Concat(m.cutoffs[home], m.cutoffs[id])
		m.cutoffs[home] = nil
	}
	m.cutoffs[home] = append(slices.Clip(m.cutoffs[home]), id)
}

// joinRuns folds an OpJoinRuns. The runs stay apart when somebody has, unknown to
// the sender, put something between them, or taken or moved one away, or made them
// look different: what they read is the same either way. The sender, and who has seen
// the join but not what stands against it, still count the text as one run.
func (m *mergeState) joinRuns(o *OpJoinRuns, by opStamp, v opView) error {
	for _, id := range []string{o.LeftID, o.RightID} {
		if n, _ := m.find(id); n == nil && m.text[id] == nil {
			return m.missing(o, id)
		}
	}
	if m.textStrip(o.LeftID) == nil || m.textStrip(o.RightID) == nil || o.LeftID == o.RightID {
		return fmt.Errorf("join-runs: %q and %q are not two runs", o.LeftID, o.RightID)
	}
	return m.fuse(o.LeftID, o.RightID, by, opStamp{}, v, true)
}

// fuse makes the run right part of the run left, which v's owner saw right ahead of
// it: the same leaf if that is so still, and else only in what they see. looks says that
// it takes two that look the same, and with is the op unknown to by's writer that it is
// for, if there is one.
func (m *mergeState) fuse(left, right string, by, with opStamp, v opView, looks bool) error {
	s := m.together(left, right, by, v)
	if s == nil {
		return m.fuseAfresh(left, right, by, v, looks)
	}
	at := s.opening(right, v)
	last := -1
	for i := 0; i < at; i++ {
		if p := &s.pieces[i]; p.known(v) && p.where(v) == left {
			last = i
		}
	}
	if last < 0 {
		return errRetired
	}
	// Others may have broken the paragraph right where left ends, and what they broke
	// off, empty, is what right is behind now.
	var broke opStamp
	if block := m.blockOf(right); block != "" && m.blockOf(s.pieces[last].home) != block {
		for i := last + 1; i < at; i++ {
			if p := &s.pieces[i]; p.starts() && p.home == p.opens && !v(p.made) && m.blockOf(p.home) == block {
				last, broke = i, p.made
			}
		}
	}
	into := s.pieces[last].home
	if into == right { // it is one with it already
		for i := range s.pieces {
			s.recall(i, by, right, left, nil)
		}
		return errRetired
	}
	apart, but := m.between(into, right, v, looks)
	if apart && len(but) == 0 {
		return fmt.Errorf("%q and %q are not two runs side by side", left, right)
	}
	s.own()
	for i := range s.pieces {
		if apart || s.pieces[i].home != right {
			s.recall(i, by, right, left, but)
			continue
		}
		p := &s.pieces[i]
		p.moves = append(slices.Clip(p.moves), pieceMove{by: by, from: right, to: left, with: with})
		on := left
		if broke != (opStamp{}) {
			p.moves = append(p.moves, pieceMove{by: by, from: left, to: into, with: broke})
		}
		for _, u := range s.pieces[last].moves {
			if v(u.by) && u.to == left {
				// Who knows why that one was not joined to left sees this in there.
				for _, why := range u.but {
					p.moves = append(p.moves, pieceMove{by: by, from: left, to: into, with: why})
				}
			}
			if !v(u.by) && u.from == on && len(u.but) == 0 {
				p.moves, on = append(p.moves, u), u.to
			}
		}
		p.home, p.shut = into, p.opens != ""
	}
	if apart {
		return errRetired
	}
	m.touchLike(right, into)
	parent, i := FindParent(m.rootOf(right), right)
	rows := m.kidStrip(parent)
	rows.cut(rows.liveKid(parent.NodeID(), right), pieceCut{by: by})
	parent.RemoveChildAt(i)
	m.retire(right, by)
	m.mend(into, right)
	if n, _ := m.find(into); n != nil {
		n.SetText(s.textOf(into))
	}
	m.touch(by, into, parent.NodeID())
	return nil
}

// oneRun makes the runs of a code block one, as they must be, when it is what others
// did, unknown to v's owner, that gave it more: somebody has put marks on what somebody
// else was making code of. An editor that puts in two runs is about to join them.
func (m *mergeState) oneRun(id string, by opStamp, v opView) {
	n, _ := m.find(id)
	code, ok := n.(*CodeBlockNode)
	unknown := func(id string) opStamp { // the last thing about id that the sender has not seen
		var last opStamp
		for _, s := range []opStamp{m.born[id], m.putBy(id), m.putFor(id)} {
			if s != by && !v(s) && last.before(s) {
				last = s
			}
		}
		for _, s := range m.styled[id] {
			if !v(s.by) && last.before(s.by) {
				last = s.by
			}
		}
		return last
	}
	if !ok || len(code.Children()) < 2 {
		return
	}
	with := unknown(id)
	for _, run := range code.Children() {
		with = cmp.Or(with, unknown(run.NodeID()))
	}
	for with != (opStamp{}) && len(code.Children()) > 1 && isTextRun(code.Children()[1]) {
		left, right := code.Children()[0].NodeID(), code.Children()[1].NodeID()
		if m.fuse(left, right, by, cmp.Or(unknown(right), unknown(left), with), everything, false) != nil {
			return
		}
	}
}

// blockOf is the id of the node that holds id, or "".
func (m *mergeState) blockOf(id string) string {
	if parent, _ := FindParent(m.rootOf(id), id); parent != nil {
		return parent.NodeID()
	}
	return ""
}

// fuseAfresh is fuse for runs that have changed places since they were one: their old
// order cannot hold the new one, so what they hold starts afresh.
func (m *mergeState) fuseAfresh(left, right string, by opStamp, v opView, looks bool) error {
	apart, _ := m.between(left, right, v, looks)
	forget(m.text, left, by)
	forget(m.text, right, by)
	if apart {
		return errRetired
	}
	l, _ := m.find(left)
	r, _ := m.find(right)
	parent, i := FindParent(m.rootOf(right), right)
	rows := m.kidStrip(parent)
	rows.cut(rows.liveKid(parent.NodeID(), right), pieceCut{by: by})
	parent.RemoveChildAt(i)
	m.retire(right, by)
	l.SetText(l.Text() + r.Text())
	m.touch(by, left, parent.NodeID())
	return nil
}

// together is the strip with both left and right in it, in that order, or nil when
// there is none, as when they have changed places since they were in one.
func (m *mergeState) together(left, right string, by opStamp, v opView) *strip {
	a, b := m.textStrip(left), m.textStrip(right)
	if a == nil || b == nil {
		return nil
	}
	end := -1
	for i := range a.pieces {
		if p := &a.pieces[i]; p.home == left || p.known(v) && p.where(v) == left {
			end = i
		}
	}
	if a == b {
		i := a.opening(right, v)
		if i >= 0 && a.pieces[i].home == left { // it is in there already
			for end >= 0 && !(a.pieces[end].known(v) && a.pieces[end].where(v) == left) {
				end--
			}
		}
		if i < end {
			return nil
		}
		return a
	}
	if end >= 0 {
		// Others may have written on where it ends, or have broken it there, and right
		// is behind what they broke off.
		homes := []string{a.pieces[end].home}
		if parent, i := FindParent(m.rootOf(right), right); parent != nil && i > 0 {
			homes = append(homes, parent.Children()[i-1].NodeID())
		}
		for i := end + 1; i < len(a.pieces); i++ {
			if slices.Contains(homes, a.pieces[i].home) {
				end = i
			}
		}
	}
	bury(m.text, b, by)
	a.insert(end+1, b.pieces...)
	for id, s := range m.text {
		if s == b {
			m.text[id] = a
		}
	}
	return a
}

// mend notes that right, which may have been cut off left, is part of it, and what was
// cut off right was so off left.
func (m *mergeState) mend(left, right string) {
	list := slices.Clone(m.cutoffs[left])
	if i := slices.Index(list, right); i >= 0 {
		list = slices.Replace(list, i, i+1, m.cutoffs[right]...)
	} else {
		list = slices.Concat(m.cutoffs[right], list)
	}
	m.cutoffs[left] = list
	delete(m.cutoffs, right)
}

// between reports whether something keeps two runs from being one, and which ops,
// unknown to v's owner, did it: without any of those they would be.
func (m *mergeState) between(left, right string, v opView, looks bool) (apart bool, but []opStamp) {
	block := func(s opStamp) {
		apart = true
		if !v(s) && !slices.Contains(but, s) {
			but = append(but, s)
		}
	}
	l, _ := m.find(left)
	r, _ := m.find(right)
	for _, id := range []string{left, right} {
		for _, by := range m.gone[id] {
			block(by)
		}
	}
	if l == nil || r == nil || !isTextRun(l) || !isTextRun(r) {
		return true, but
	}
	if looks && !sameLook(l, r) {
		// Of no matter when the sender saw it and joined them all the same.
		for _, st := range slices.Concat(m.styled[left], m.styled[right]) {
			if !v(st.by) && !sameWireValue(encodeAttrValue(l.Attr(st.key)), encodeAttrValue(r.Attr(st.key))) {
				block(st.by)
			}
		}
	}
	root := m.rootOf(right)
	parent, at := FindParent(root, right)
	if parent == nil {
		return true, but
	}
	kids := parent.Children()
	from := slices.Index(kids, l)
	if from >= 0 && from == at-1 {
		return apart, but
	}
	apart = true
	if from < 0 || from >= at { // one has gone elsewhere
		block(m.putBy(left))
		block(m.putFor(left))
		block(m.putBy(right))
		block(m.putFor(right))
		block(m.born[parent.NodeID()])
		if home, _ := FindParent(m.rootOf(left), left); home != nil {
			block(m.born[home.NodeID()])
		}
		return true, but
	}
	for _, k := range kids[from+1 : at] {
		block(m.born[k.NodeID()])
		block(m.putBy(k.NodeID()))
		block(m.putFor(k.NodeID()))
	}
	return true, but
}

// sameLook reports whether two runs differ in nothing but their text. An attribute
// that is nothing is none.
func sameLook(a, b Node) bool {
	bare := func(n Node) map[string]any {
		out := map[string]any{}
		for k, v := range n.Attrs() {
			if v != nil {
				out[k] = v
			}
		}
		return out
	}
	return sameWireAttrs(bare(a), bare(b))
}

// setAttr folds an OpSetAttr. On a text run it is about the characters its sender saw
// there: a run they have been cut off to since gets the attribute as well. Characters
// that a join has put into another run have that one's look, as they do when the
// join comes last.
func (m *mergeState) setAttr(o *OpSetAttr, by opStamp, v opView) error {
	n, _ := m.find(o.NodeID)
	s := m.text[o.NodeID]
	if s == nil && n == nil {
		return m.missing(o, o.NodeID)
	}
	homes := []string{o.NodeID}
	if s != nil {
		homes = s.looksOf(o.NodeID, v)
	}
	for _, home := range homes {
		if n, _ := m.find(home); n != nil {
			n.SetAttr(o.Key, o.Value)
			m.touch(by, home)
			m.restyle(home, o.Key, by)
		}
	}
	if n == nil && len(homes) == 1 {
		return errRetired
	}
	return nil
}

// looksOf are the leaves whose look is that of leaf id as v's owner saw it: id, and
// those that hold nothing but what they saw in it.
func (s *strip) looksOf(id string, v opView) []string {
	return slices.DeleteFunc(s.homesOf(id, v), func(home string) bool {
		return home != id && slices.ContainsFunc(s.pieces, func(p piece) bool {
			return p.home == home && p.size() > 0 && p.live() && p.known(v) && p.where(v) != id
		})
	})
}

// shares are the leaves other than id that hold nothing but what v's owner saw in leaf
// id while that was there, and those that hold more than that.
func (s *strip) shares(id string, v opView) (out, not []string) {
	for i := range s.pieces {
		p := &s.pieces[i]
		if p.home == id || p.size() == 0 || !p.known(v) || slices.ContainsFunc(p.cuts, func(c pieceCut) bool {
			return c.leaf == "" && v(c.by) && !slices.ContainsFunc(c.back, v)
		}) {
			continue
		}
		if p.where(v) != id {
			not = append(not, p.home)
		} else if !slices.Contains(out, p.home) {
			out = append(out, p.home)
		}
	}
	mixed := slices.DeleteFunc(slices.Clone(out), func(home string) bool { return !slices.Contains(not, home) })
	return slices.DeleteFunc(out, func(home string) bool { return slices.Contains(mixed, home) }), mixed
}

// homesOf are the leaves that now hold what v's owner saw in leaf id, and id.
func (s *strip) homesOf(id string, v opView) []string {
	out := []string{id}
	for i := range s.pieces {
		if p := &s.pieces[i]; p.seenIn(id, v) && !slices.Contains(out, p.home) {
			out = append(out, p.home)
		}
	}
	return out
}

// fragments are the runs that were cut off run id, or the paragraphs that were cut
// off paragraph id, and off those, unknown to v's owner, in the order they follow it.
// A run that v's owner has joined to run id, and that has stayed apart, is one too.
func (m *mergeState) fragments(id string, v opView) []string {
	var out []string
	seen := map[string]bool{id: true} // undone and done again, two may be off each other
	var walk func(id string)
	add := func(t string) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
			walk(t)
		}
	}
	walk = func(id string) {
		for _, t := range slices.Backward(m.cutoffs[id]) {
			if !v(m.born[t]) {
				add(t)
			}
		}
		if s := m.text[id]; s != nil {
			only, mixed := s.shares(id, v)
			for _, t := range mixed { // where it stands it is as well off
				if n, stands := m.find(t); n != nil && !stands {
					only = append(only, t)
				}
			}
			for _, t := range only {
				// One in a new paragraph goes where that goes, if that is anywhere.
				if _, stands := m.find(t); v(m.born[t]) || !stands {
					add(t)
				}
			}
		}
	}
	walk(id)
	return out
}

// collect puts behind run or paragraph id, which by has brought back or put
// elsewhere, what others had cut off it, unless they have put that elsewhere
// themselves.
func (m *mergeState) collect(id string, by opStamp, v opView) {
	for _, t := range m.fragments(id, v) {
		n, stands := m.find(t)
		if n == nil || slices.Contains(m.tails[id], t) {
			continue
		}
		walkNodes(n, func(x Node) bool { m.answer(x.NodeID(), by, v); return true })
		if !stands {
			_, stands = m.find(t) // it may have gone where it was
		}
		parent, _ := FindParent(m.doc, id)
		if parent == nil || len(m.gone[t]) > 0 {
			continue
		}
		home, at := FindParent(m.doc, t)
		if _, i := FindParent(m.doc, id); !stands || (home != parent || at < i) && (m.putBy(t) == m.born[t] || m.putFor(t) == m.born[t]) {
			m.detach(n, by)
			m.seatFor(parent, n, m.kidStrip(parent).behind(parent.NodeID(), id), by, m.born[t])
		} else if last := m.putBy(t); home != parent && !v(last) {
			// It stays where they have put it, which by's writer does not know.
			m.unlist(t, by, func(s opStamp) bool { return v(s) || s == m.born[t] })
			rows := m.kidStrip(parent)
			rows.haunt(rows.behind(parent.NodeID(), id), t, by, last)
		}
		walkNodes(n, func(x Node) bool { m.show(x.NodeID()); return true })
		id = t
	}
}

// everything is the view of somebody who has seen all there is.
func everything(opStamp) bool { return true }

// twin notes that by brought node id, which was there already: an op its sender did
// not know had made that very node. Ids are random, but for those that are worked out
// from what both had before them, and then the ops say the same. Who has seen one of
// the two has seen both.
func (m *mergeState) twin(by opStamp, id string, v opView) bool {
	first := m.born[id]
	if first == (opStamp{}) || v(first) || first == by {
		return false
	}
	m.twins[first] = append(slices.Clip(m.twins[first]), by)
	return true
}

// viewOf is what the sender of op had seen (its Base), twins included.
func (m *mergeState) viewOf(op Op) opView {
	v := viewOf(op)
	if len(m.twins) == 0 {
		return v
	}
	return func(s opStamp) bool { return v(s) || slices.ContainsFunc(m.twins[s], v) }
}
