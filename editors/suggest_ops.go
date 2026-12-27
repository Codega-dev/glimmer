package editors

import (
	"maps"
	"slices"
)

// Reviews in a document others edit too. SyncReview works out what a review does to
// the tree on a copy, and this file says it to the document as ops: a run is cut with
// OpSplitRun and marked with OpSetAttr, so what others type there at the same moment
// stays. The ids of the nodes come from the suggestions and from the runs, and so
// people who are told of a review at the same moment write the same ops, which count
// once.

// reviewer marks the author of such ops. They are not the person's own edits: undo
// leaves them alone.
const reviewer = "~review"

// viaOps makes the change of the tree that change makes when it is run on a copy of
// it. The caret is left to the caller. landed is where a place in the document is
// afterwards, caret and focus where change left the selection.
func (e *Editor) viaOps(l *MergeOpLog, change func()) (landed func(Position) Position, selection Range) {
	live, had, synced := e.Doc, e.Selection, e.synced
	e.Doc, e.synced = live.Clone(), syncedNodes{}
	change()
	copied := &Editor{Doc: e.Doc, synced: e.synced}
	selection = e.Selection
	e.Doc, e.Selection, e.synced = live, had, synced

	s := &reviewOps{l: l, doc: live, by: e.Author + reviewer, cuts: copied.synced.cuts, names: map[string]string{}}
	s.sync(live.NodeID(), copied.Doc)
	landed = func(p Position) Position {
		p = copied.landed(p)
		if n, ok := s.names[p.NodeID]; ok {
			p.NodeID = n
		}
		if n := FindNode(live, p.NodeID); n != nil {
			p.Offset = min(p.Offset, n.RuneCount())
		}
		return p
	}
	return landed, Range{Anchor: landed(selection.Anchor), Focus: landed(selection.Focus)}
}

// sameNewBlock reports whether two insertions bring the same kind of block, or none.
func sameNewBlock(a, b *ReviewNewBlock) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.EqualFunc(a.Path, b.Path, func(x, y ReviewNewNode) bool { return x.Type == y.Type && x.Chrome == y.Chrome })
}

// reword gives a pending insertion, it on leaves, the text it has in w where it stands,
// and reports whether it could. Taken out and put in again it would lose what others
// type in it at that moment, and it may not find its place. New text is a run of its
// own, whose id comes from the change, so that it counts once when several make it.
func (e *Editor) reword(it, w ReviewSuggestion, leaves []Node) bool {
	if it.Kind != suggestIns || w.Kind != suggestIns || !sameNewBlock(it.New, w.New) || len(it.Runs)+len(w.Runs) > 0 || w.Text == "" || len(leaves) == 0 {
		return false
	}
	for _, l := range leaves {
		if !isTextRun(l) {
			return false
		}
	}
	was, now := []rune(it.Text), []rune(w.Text)
	from := 0
	for from < min(len(was), len(now)) && was[from] == now[from] {
		from++
	}
	to, end := len(was), len(now)
	for to > from && end > from && was[to-1] == now[end-1] {
		to, end = to-1, end-1
	}
	e.restamp(leaves, w)

	at := 0
	host, off := leaves[0], 0
	for _, l := range leaves {
		n := l.RuneCount()
		if at < from {
			host, off = l, min(from-at, n)
		}
		if lo, hi := max(from-at, 0), min(to-at, n); lo < hi {
			text := []rune(l.Text())
			l.SetText(string(text[:lo]) + string(text[hi:]))
		}
		at += n
	}
	if from == end {
		return true
	}
	add := cloneTextRunWithText(host, string(now[from:end]))
	baseOf(add).id = syncedID("ins", w.ID+"\x00"+w.Text+"\x00"+add.Text(), from)
	parent, i := FindParent(e.Doc, host.NodeID())
	if off > 0 {
		i++
	}
	if off > 0 && off < host.RuneCount() {
		id, text := host.NodeID(), []rune(host.Text())
		rest := cloneTextRunWithText(host, string(text[off:]))
		host.SetText(string(text[:off]))
		baseOf(host).id, baseOf(rest).id = syncedID("cut", id, 0), syncedID("cut", id, 1)
		if e.synced.cuts == nil {
			e.synced = syncedNodes{cuts: map[string]cutRun{}, added: map[string]int{}, steps: map[*OpInsertNode]int{}}
		}
		e.synced.cuts[id] = cutRun{e.synced.gen, []string{host.NodeID(), rest.NodeID()}}
		parent.InsertChildAt(i, rest)
	}
	parent.InsertChildAt(i, add)
	return true
}

type reviewOps struct {
	l     *MergeOpLog
	doc   Node
	by    string
	cuts  map[string]cutRun
	names map[string]string // nodes of the copy that go by another id in the document
}

func (s *reviewOps) do(op Op) { _ = s.l.Apply(op) }

// sync makes the children of node id those of want.
func (s *reviewOps) sync(id string, want Node) {
	n := FindNode(s.doc, id)
	if n == nil {
		return
	}
	stays := map[string]bool{}
	for _, w := range want.Children() {
		stays[w.NodeID()] = true
	}
	var gone []string
	for _, k := range slices.Clone(n.Children()) {
		if c := s.cuts[k.NodeID()]; stays[k.NodeID()] {
			continue
		} else if len(c.pieces) > 0 {
			s.cut(k, c.pieces, want)
			continue
		}
		gone = append(gone, k.NodeID())
	}
	prev := ""
	for _, w := range want.Children() {
		at := w.NodeID()
		if name, ok := s.names[at]; ok {
			at = name
		}
		if k := FindNode(s.doc, at); k != nil {
			s.style(k, w)
			if !k.IsLeaf() {
				s.sync(at, w)
			}
		} else {
			fresh := w.Clone()
			walkNodes(fresh, func(x Node) bool {
				was := x.NodeID()
				baseOf(x).id = s.fresh(was)
				s.names[was] = x.NodeID()
				return true
			})
			at = fresh.NodeID()
			i := 0
			if prev != "" {
				i = slices.Index(nodeIDs(n.Children()), prev) + 1
			}
			s.do(&OpInsertNode{ParentID: id, Index: i, Inserted: fresh, AuthorID: s.by})
		}
		prev = at
	}
	for _, id := range gone {
		s.do(&OpRemoveNode{NodeID: id, AuthorID: s.by})
	}
}

// cut splits run k into the pieces it has in want. The first goes on by k's id. The ids
// of the others depend on the text as well: two people who see another text there may
// mean another place.
func (s *reviewOps) cut(k Node, pieces []string, want Node) {
	at, text := k.NodeID(), k.Text()
	s.names[pieces[0]] = at
	for i, p := range pieces[1:] {
		next := s.fresh(syncedID("cut", at+"\x00"+text, i+1))
		s.do(&OpSplitRun{LeafID: at, Offset: FindNode(want, pieces[i]).RuneCount(), NewLeafID: next, AuthorID: s.by})
		s.names[p], at = next, next
	}
}

// style gives node k the attributes of w, and takes out of its text what w lacks.
func (s *reviewOps) style(k, w Node) {
	if was, now := []rune(k.Text()), []rune(w.Text()); isTextRun(k) && len(now) < len(was) {
		from := 0
		for from < len(now) && was[from] == now[from] {
			from++
		}
		at := func(off int) Position { return Position{NodeID: k.NodeID(), Offset: off} }
		s.do(&OpDeleteRange{Range: Range{Anchor: at(from), Focus: at(from + len(was) - len(now))}, AuthorID: s.by})
	}
	keys := map[string]bool{}
	for _, n := range []Node{k, w} {
		for key := range n.Attrs() {
			keys[key] = key != highlightAttr
		}
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		if v := w.Attr(key); keys[key] && !sameWireValue(encodeAttrValue(k.Attr(key)), encodeAttrValue(v)) {
			s.do(&OpSetAttr{NodeID: k.NodeID(), Key: key, Value: v, AuthorID: s.by})
		}
	}
}

// fresh is id, or one made from it when a node has gone by id before: a suggestion that
// was taken back and comes again is not the one that was here.
func (s *reviewOps) fresh(id string) string {
	for s.l.state != nil {
		_, was := s.l.state.gone[id]
		if n, _ := s.l.state.find(id); n == nil && !was {
			break
		}
		id = syncedID("again", id, 0)
	}
	return id
}
