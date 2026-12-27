package editors

import (
	"encoding/json"
	"maps"
	"slices"
)

// weaveEdit is one step of turning a block into its new version. At the rune off of
// leaf, del runes go, or text comes in, or nodes do. With parent set, nodes come in
// there as its children from at on. With gone set, that node goes.
type weaveEdit struct {
	leaf   string
	off    int
	del    int
	text   string
	nodes  []Node
	parent string
	at     int
	gone   string
}

// weaver works out how one block turns into another with as many of its nodes kept as
// can be.
type weaver struct {
	edits []weaveEdit
	// moved maps offsets among the block's leaf runes: at each pair's first, the
	// text after it has shifted by the second.
	moved [][2]int
	at    int
	// was, now and kept count the runes of both versions, and those in both.
	was, now, kept int
}

// weave returns what makes old read like fresh, last thing first, and where an offset
// in old is afterwards. ok is false when old is another kind of block, or its text has
// little to do with fresh's. Pending insertions in old are passed over and stay where
// they are, and pending deletions are text like any other.
//
// **invariant:** the runs of a block keep their identity through a merge wherever they
// can, so that what a co-editor types into the block at the same time has its place.
func weave(old, fresh Node) (edits []weaveEdit, where func(off int) int, ok bool) {
	w := &weaver{}
	if !w.node(old, fresh) || !w.alike() {
		return nil, nil, false
	}
	slices.Reverse(w.edits)
	return w.edits, func(off int) int {
		by := 0
		for _, m := range w.moved {
			if m[0] >= off {
				break
			}
			by += max(m[1], m[0]-off)
		}
		return off + by
	}, true
}

func (w *weaver) alike() bool { return 3*w.kept >= 2*min(w.was, w.now) }

// weaveIn does one step of weave.
func (e *Editor) weaveIn(t weaveEdit) {
	switch {
	case t.gone != "":
		_ = e.applyOp(&OpRemoveNode{NodeID: t.gone, AuthorID: e.Author, Stamp: nextLamportTS()})
	case t.text != "":
		_ = e.applyOp(&OpInsertText{NodeID: t.leaf, Offset: t.off, Text: t.text, AuthorID: e.Author, Stamp: nextLamportTS()})
	case t.del > 0:
		_ = e.applyOp(&OpDeleteRange{
			Range:    Range{Anchor: Position{NodeID: t.leaf, Offset: t.off}, Focus: Position{NodeID: t.leaf, Offset: t.off + t.del}},
			AuthorID: e.Author, Stamp: nextLamportTS(),
		})
	default:
		parent, at := t.parent, t.at
		if parent == "" {
			leaf := FindNode(e.Doc, t.leaf)
			if leaf == nil {
				return
			}
			p, i := FindParent(e.Doc, t.leaf)
			if parent, at = p.NodeID(), i; t.off > 0 {
				if at++; t.off < leaf.RuneCount() && !e.splitRun(leaf, t.off, nextNodeID()) {
					return
				}
			}
		}
		for i, n := range t.nodes {
			_ = e.applyOp(&OpInsertNode{ParentID: parent, Index: at + i, Inserted: n, AuthorID: e.Author, Stamp: nextLamportTS()})
		}
	}
}

// wovenBlock is a block that is edited, not replaced: by edits it becomes the block at
// to of the new version.
type wovenBlock struct {
	to    int
	edits []weaveEdit
	where func(off int) int
}

// weaveBlocks takes out of edits the blocks that turn into one of the new version by
// changes in them, and returns those by their place in cur. Of a block with a clash
// the text is there, with the other version of it beside: marks are put on that by its
// offsets, so it is not one of them while it has pending suggestions.
func weaveBlocks(cur, next []Node, edits []lineEdit, marked map[int]bool) ([]lineEdit, map[int]*wovenBlock) {
	woven := map[int]*wovenBlock{}
	var out []lineEdit
	for _, ed := range edits {
		from, to := ed.start, ed.bStart
		rest := func(end, bEnd int) {
			if end > from || bEnd > to {
				out = append(out, lineEdit{start: from, end: end, bStart: to, bEnd: bEnd})
			}
			from, to = end+1, bEnd+1
		}
		for i := ed.start; i < ed.end; i++ {
			for j := to; j < ed.bEnd; j++ {
				if marked[j] && hasSuggestions(cur[i]) {
					continue
				}
				if t, where, ok := weave(cur[i], next[j]); ok {
					woven[i] = &wovenBlock{j, t, where}
					rest(i, j)
					break
				}
			}
		}
		rest(ed.end, ed.bEnd)
	}
	return out, woven
}

func (w *weaver) node(old, fresh Node) bool {
	if nodeFrame(old) != nodeFrame(fresh) {
		return false
	}
	a, b := old.Children(), fresh.Children()
	if holdsLeaves(old) || holdsLeaves(fresh) {
		return w.row(a, b)
	}
	if len(a) == 0 && len(b) == 0 {
		w.at += old.RuneCount()
		return old.Text() == fresh.Text()
	}
	from := 0 // of b
	insert := func(at, to int) {
		if to <= from {
			return
		}
		in := weaveEdit{parent: old.NodeID(), at: at}
		for _, n := range b[from:to] {
			in.nodes = append(in.nodes, n.CloneFresh())
			size := leafRunes(n)
			w.now += size
			w.moved = append(w.moved, [2]int{w.at, size})
		}
		w.edits = append(w.edits, in)
	}
	for i, k := range a {
		found := false
		for j := from; j < len(b) && !found; j++ {
			sub := weaver{at: w.at}
			if found = sub.node(k, b[j]) && sub.alike(); found {
				insert(i, j)
				from = j + 1
				w.edits, w.moved = append(w.edits, sub.edits...), append(w.moved, sub.moved...)
				w.at, w.was, w.now, w.kept = sub.at, w.was+sub.was, w.now+sub.now, w.kept+sub.kept
			}
		}
		if found {
			continue
		}
		if hasSuggestions(k) {
			return false
		}
		size := leafRunes(k)
		w.edits = append(w.edits, weaveEdit{gone: k.NodeID()})
		w.moved = append(w.moved, [2]int{w.at, -size})
		w.at, w.was = w.at+size, w.was+size
	}
	insert(len(a), len(b))
	return true
}

func leafRunes(n Node) int {
	size := 0
	for _, l := range LeavesInOrder(n) {
		size += l.RuneCount()
	}
	return size
}

// nodeFrame is everything about a node but its text, its id and what is in it.
func nodeFrame(n Node) string {
	kind, chrome := "", ""
	if eb, ok := n.(*EmbedNode); ok {
		kind = eb.Kind()
	}
	if c, ok := n.(*ContainerNode); ok {
		chrome = c.ChromeKind()
	}
	return n.Type() + "\x00" + kind + "\x00" + chrome + "\x00" + lookOf(n)
}

// lookOf is the attributes of n but those of suggestions, for telling two apart.
func lookOf(n Node) string {
	attrs := maps.Clone(n.Attrs())
	maps.DeleteFunc(attrs, func(k string, v any) bool { return v == nil || k == highlightAttr || isSuggestAttr(k) })
	data, _ := json.Marshal(encodeAttrValue(attrs))
	return string(data)
}

// weaveCell is a character of a text run, or a leaf that is no run.
type weaveCell struct {
	leaf Node
	off  int
	size int
	flat int
	look string // of a run
}

// row works out the changes of the leaves of one paragraph or the like.
func (w *weaver) row(old, fresh []Node) bool {
	read := func(leaves []Node, at int, pending bool) (cells []weaveCell, keys []string, end int, ok bool) {
		for _, l := range leaves {
			if !l.IsLeaf() {
				return nil, nil, 0, false
			}
			n := l.RuneCount()
			switch {
			case !pending && suggestKind(l) == suggestIns:
			case isTextRun(l):
				look := lookOf(l)
				for i, r := range []rune(l.Text()) {
					cells = append(cells, weaveCell{l, i, 1, at + i, look})
					keys = append(keys, string(r)+look)
				}
			default:
				cells = append(cells, weaveCell{leaf: l, size: n, flat: at})
				keys = append(keys, nodeFrame(l)+"\x00"+l.Text())
			}
			at += n
		}
		return cells, keys, at, true
	}
	a, was, end, ok := read(old, w.at, false)
	b, now, _, fine := read(fresh, 0, true)
	if !ok || !fine {
		return false
	}
	size := func(cells []weaveCell) (n int) {
		for _, c := range cells {
			n += c.size
		}
		return n
	}
	w.was, w.now, w.kept = w.was+size(a), w.now+size(b), w.kept+size(a)
	for _, d := range diffLines(was, now) {
		w.kept -= size(a[d.start:d.end])
		if d.bEnd > d.bStart && !w.insert(old, a, d.start, b[d.bStart:d.bEnd], end) {
			return false
		}
		in := len(w.edits) - 1
		for i := d.start; i < d.end; {
			c, n := a[i], 1
			w.moved = append(w.moved, [2]int{c.flat, 0})
			if !isTextRun(c.leaf) {
				w.edits = append(w.edits, weaveEdit{gone: c.leaf.NodeID()})
			} else {
				for i+n < d.end && a[i+n].leaf == c.leaf {
					n++
				}
				w.edits = append(w.edits, weaveEdit{leaf: c.leaf.NodeID(), off: c.off, del: n})
			}
			w.moved[len(w.moved)-1][1] = -size(a[i : i+n])
			i += n
		}
		if d.bEnd > d.bStart && d.start < d.end && w.edits[in].leaf == a[d.start].leaf.NodeID() && !isTextRun(a[d.start].leaf) {
			// What is put before a leaf that goes is put there first.
			first := w.edits[in]
			w.edits = append(slices.Delete(w.edits, in, in+1), first)
		}
	}
	w.at = end
	return true
}

// insert puts cells of the new version in before the cell at of the old one, a, whose
// leaves are old: into the run beside them when that has their look, else as leaves of
// their own.
func (w *weaver) insert(old []Node, a []weaveCell, at int, cells []weaveCell, end int) bool {
	text, one := "", true
	var nodes []Node
	total := 0
	for i := 0; i < len(cells); {
		c, n := cells[i], 1
		total += c.size
		if !isTextRun(c.leaf) {
			nodes, one = append(nodes, c.leaf.CloneFresh()), false
			i++
			continue
		}
		for i+n < len(cells) && cells[i+n].leaf == c.leaf {
			total += cells[i+n].size
			n++
		}
		part := string([]rune(c.leaf.Text())[c.off : c.off+n])
		text += part
		one = one && c.look == cells[0].look
		nodes = append(nodes, cloneTextRunWithText(c.leaf, part))
		i += n
	}
	fits := func(l Node) bool { return one && isTextRun(l) && suggestKind(l) == "" && lookOf(l) == cells[0].look }
	t, flat := weaveEdit{nodes: nodes}, end
	switch {
	case at > 0 && (fits(a[at-1].leaf) || at == len(a) || !fits(a[at].leaf)):
		c := a[at-1]
		if t.leaf, t.off, flat = c.leaf.NodeID(), c.off+c.size, c.flat+c.size; fits(c.leaf) {
			t.text = text
		}
	case at < len(a):
		c := a[at]
		if t.leaf, t.off, flat = c.leaf.NodeID(), c.off, c.flat; fits(c.leaf) {
			t.text = text
		}
	case len(old) > 0:
		// Nothing in it but what is pending, or an empty run.
		l := old[len(old)-1]
		if t.leaf, t.off = l.NodeID(), l.RuneCount(); fits(l) {
			t.text = text
		}
	default:
		return false
	}
	if t.text != "" {
		t.nodes = nil
	}
	w.moved = append(w.moved, [2]int{flat, total})
	w.edits = append(w.edits, t)
	return true
}
