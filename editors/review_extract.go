package editors

import (
	"fmt"
	"sort"
)

// ExtractReview reads the review state off a live document: the threads of
// comments, and every pending suggestion marked in doc. held is what
// ApplyReview returned when the document was loaded: its suggestions that
// found no place are written back as they were, and so is its Removed. (Its
// Comments are for showing; those threads are in the store.) Pass the zero
// Review for a document that had none.
//
// Anchors are quotes of the stripped text, so the result belongs beside the
// document's Source(), which is that text. Neither argument is changed.
//
// A run marked as a suggestion by something that gave it no id (a Word file)
// gets one here, worked out from its content, so reading twice gives the same.
// One suggestion in several places is written as one item for each, the later
// ones under derived ids. A suggestion whose id is in held.Removed, which an
// undo brought back, is written under a derived id too, or the next merge
// would drop it.
func ExtractReview(doc Node, comments *CommentStore, held Review) Review {
	out := Review{}
	if len(held.Removed) > 0 {
		out.Removed = make(map[string]int64, len(held.Removed))
		for id, at := range held.Removed {
			out.Removed[id] = at
		}
	}
	if doc != nil {
		x := newExtractor(doc, held)
		out.Suggestions = x.items
		out.Comments = x.threads(comments)
	}
	have := map[string]bool{}
	for _, s := range out.Suggestions {
		have[s.ID] = true
	}
	for _, s := range held.Suggestions {
		if _, gone := held.Removed[s.ID]; !have[s.ID] && !gone {
			out.Suggestions = append(out.Suggestions, s)
		}
	}
	out.sort()
	return out
}

// extractor reads the suggestions off a document into items; from holds the
// block each came from.
type extractor struct {
	t       *reviewText
	items   []ReviewSuggestion
	from    []Node
	in      [][]Node        // the leaves each item was read from
	used    map[string]bool // ids written so far
	removed map[string]int64
	// reserved holds every id some mark or held suggestion has, which a
	// derived id must not take.
	reserved map[string]bool
	// leaves says what each pending leaf, by node id, was written as.
	leaves map[string]pendingLeaf
}

// pendingLeaf is the insertion a leaf was written under, and its text there.
type pendingLeaf struct {
	id   string
	text []rune
	lead int // runes of text ahead of the leaf's own
}

func newExtractor(doc Node, held Review) *extractor {
	x := &extractor{
		t: readReviewText(doc), removed: held.Removed,
		used: map[string]bool{}, reserved: map[string]bool{}, leaves: map[string]pendingLeaf{},
	}
	for _, s := range held.Suggestions {
		x.reserved[s.ID] = true
	}
	x.suggestions()
	return x
}

func (x *extractor) add(block Node, s ReviewSuggestion, leaves []Node) {
	x.items = append(x.items, s)
	x.from = append(x.from, block)
	x.in = append(x.in, leaves)
}

// claim turns a mark's id into one no other item has.
func (x *extractor) claim(m suggestMark, content ...string) string {
	id := m.ID
	if id == "" {
		id = "s_" + reviewHash(append(content, m.Kind, m.By, fmt.Sprint(m.At))...)
	}
	taken := func(id string) bool { _, gone := x.removed[id]; return gone || x.used[id] }
	out := id
	for n := 2; taken(out) || (out != id && x.reserved[out]); n++ {
		out = fmt.Sprintf("%s.%d", id, n)
	}
	x.used[out] = true
	return out
}

func (x *extractor) suggestions() {
	walkNodes(x.t.doc, func(n Node) bool {
		if n.IsLeaf() {
			for _, m := range suggestMarks(n) {
				x.reserved[m.ID] = true
			}
		}
		return true
	})
	for bi, b := range x.t.blocks {
		x.deletions(bi, b)
		x.insertions(b.node, b.leaves, b.points, func(p textPoint) ReviewAnchor { return x.t.anchorAt(bi, p.at, p.at) }, nil)
	}
	x.freshBlocks()
}

// deletions writes one item for each stretch of a block's text a suggestion
// deletes.
func (x *extractor) deletions(bi int, b *textBlock) {
	type piece struct {
		m        suggestMark
		from, to int
	}
	var pieces []piece
	if _, code := b.node.(*CodeBlockNode); code {
		return
	}
	for i := 0; i < len(b.cells); {
		j := i + 1
		for j < len(b.cells) && b.cells[j].leaf == b.cells[i].leaf {
			j++
		}
		leaf := b.leaves[b.cells[i].leaf]
		for _, m := range suggestMarks(leaf) {
			grown := false
			for k := range pieces {
				if p := &pieces[k]; p.to == i && p.m.ID == m.ID && p.m.By == m.By && (m.ID != "" || p.m.At == m.At) {
					p.to = j
					p.m.At, p.m.Updated = min(p.m.At, m.At), max(p.m.Updated, m.Updated)
					grown = true
					break
				}
			}
			if !grown {
				pieces = append(pieces, piece{m, i, j})
			}
		}
		i = j
	}
	for _, p := range pieces {
		a := x.t.anchorAt(bi, p.from, p.to)
		var in []Node
		for i := p.from; i < p.to; i++ {
			if l := b.leaves[b.cells[i].leaf]; len(in) == 0 || in[len(in)-1] != l {
				in = append(in, l)
			}
		}
		x.add(b.node, ReviewSuggestion{
			ID:   x.claim(p.m, a.Block, a.Quote),
			Kind: suggestDel, Anchor: a,
			By: p.m.By, At: p.m.At, Updated: p.m.Updated,
		}, in)
	}
}

// insertions writes one item for each run of pending leaves of one suggestion
// at one point. fresh, when set, places the item's block (it is given the
// item's id and the leaf index it starts at).
func (x *extractor) insertions(block Node, leaves []Node, points []textPoint, anchor func(textPoint) ReviewAnchor, fresh func(string) *ReviewNewBlock) {
	order, lastAt := 0, -1
	for i := 0; i < len(points); {
		first := points[i]
		m := suggestMarks(leaves[first.leaf])[0]
		j := i
		var runs []ReviewRun
		for ; j < len(points) && points[j].at == first.at; j++ {
			l := leaves[points[j].leaf]
			o := suggestMarks(l)[0]
			if o.ID != m.ID || o.By != m.By || (m.ID == "" && o.At != m.At) {
				break
			}
			m.At, m.Updated = min(m.At, o.At), max(m.Updated, o.Updated)
			for _, c := range points[j].before {
				runs = addRun(runs, string(c.r), c.brk, nil)
			}
			runs = addRun(runs, l.Text(), isHardBreak(l), runMarks(l))
			for _, c := range points[j].after {
				runs = addRun(runs, string(c.r), c.brk, nil)
			}
		}
		if first.at != lastAt {
			order, lastAt = 0, first.at
		}
		s := ReviewSuggestion{Kind: suggestIns, Order: order, By: m.By, At: m.At, Updated: m.Updated}
		s.Anchor = anchor(first)
		for _, r := range runs {
			s.Text += r.Text
		}
		if len(runs) > 1 || runs[0].Marks != nil || runs[0].Break {
			s.Runs = runs
		}
		s.ID = x.claim(m, s.Anchor.Block, s.Text, fmt.Sprint(order))
		if fresh != nil {
			s.New = fresh(s.ID)
		}
		var in []Node
		for k := i; k < j; k++ {
			p, l := points[k], leaves[points[k].leaf]
			in = append(in, l)
			var text []rune
			for _, c := range p.before {
				text = append(text, c.r)
			}
			text = append(text, []rune(l.Text())...)
			for _, c := range p.after {
				text = append(text, c.r)
			}
			x.leaves[l.NodeID()] = pendingLeaf{id: s.ID, text: text, lead: len(p.before)}
		}
		x.add(block, s, in)
		order++
		i = j
	}
}

// addRun adds text to an insertion's runs, to the last one when the marks are
// the same.
func addRun(runs []ReviewRun, text string, brk bool, marks ReviewAttrs) []ReviewRun {
	if brk {
		return append(runs, ReviewRun{Text: "\n", Break: true})
	}
	if n := len(runs); n > 0 && !runs[n-1].Break && sameAttrs(runs[n-1].Marks, marks) {
		runs[n-1].Text += text
		return runs
	}
	return append(runs, ReviewRun{Text: text, Marks: marks})
}

func sameAttrs(a, b ReviewAttrs) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// freshBlocks writes the insertions that bring their own paragraph.
func (x *extractor) freshBlocks() {
	type place struct {
		block, up int
		before    bool
	}
	lines := map[place]int{}
	keys := map[Node]string{}
	for _, f := range x.t.fresh {
		// top is the outermost ancestor that is only pending too; it hangs
		// next to a sibling that stays.
		top, path := f.node, []Node{f.node}
		parent, idx := FindParent(x.t.doc, top.NodeID())
		for parent != nil && parent != x.t.doc && pendingOnly(parent) {
			top = parent
			path = append([]Node{top}, path...)
			parent, idx = FindParent(x.t.doc, top.NodeID())
		}
		at := place{block: -1}
		if parent != nil {
			sibs := parent.Children()
			for i := idx - 1; i >= 0 && at.block < 0; i-- {
				at.block, at.up = x.edgeBlock(sibs[i], true)
			}
			if at.block < 0 {
				at.before = true
				for i := idx + 1; i < len(sibs) && at.block < 0; i++ {
					at.block, at.up = x.edgeBlock(sibs[i], false)
				}
			}
		}
		anchor := ReviewAnchor{Block: docHint}
		if at.block >= 0 {
			n := len(x.t.blocks[at.block].cells)
			if at.before {
				n = 0
			}
			anchor = x.t.anchorAt(at.block, n, n)
		} else {
			at = place{block: -1}
		}
		line := lines[at]
		lines[at]++

		// The whole paragraph is lost space and pending leaves; every lost
		// rune goes with the leaf it sits by.
		var points []textPoint
		var gap []lostRune
		for i, l := range f.leaves {
			if suggestKind(l) != suggestIns {
				for _, r := range l.Text() {
					gap = append(gap, lostRune{r, isHardBreak(l)})
				}
				continue
			}
			if l.Text() == "" {
				continue
			}
			points = append(points, textPoint{leaf: i, before: gap})
			gap = nil
		}
		if len(points) > 0 {
			points[len(points)-1].after = gap
		}
		x.insertions(f.node, f.leaves, points, func(textPoint) ReviewAnchor { return anchor }, func(id string) *ReviewNewBlock {
			nb := &ReviewNewBlock{Before: at.before, Up: at.up, Line: line}
			for depth, n := range path {
				if keys[n] == "" {
					keys[n] = fmt.Sprintf("%s/%d", id, depth)
				}
				nn := ReviewNewNode{Type: n.Type(), Key: keys[n], Attrs: plainAttrs(n.Attrs())}
				if c, ok := n.(*ContainerNode); ok {
					nn.Chrome = c.ChromeKind()
				}
				nb.Path = append(nb.Path, nn)
			}
			return nb
		})
	}
}

// edgeBlock finds the last (or first) text block in n and how many steps it
// sits below n; -1 when n has none.
func (x *extractor) edgeBlock(n Node, last bool) (block, up int) {
	block = -1
	walkNodes(n, func(m Node) bool {
		if i, ok := x.t.byNode[m.NodeID()]; ok && !m.IsLeaf() && (block < 0 || last) {
			block = i
		}
		return !m.IsLeaf()
	})
	if block < 0 {
		return -1, 0
	}
	for m := x.t.blocks[block].node; m != n; up++ {
		m, _ = FindParent(n, m.NodeID())
		if m == nil {
			return -1, 0
		}
	}
	return block, up
}

// threads writes the store's threads with fresh anchors.
func (x *extractor) threads(store *CommentStore) []ReviewThread {
	if store == nil {
		return nil
	}
	var out []ReviewThread
	for _, th := range store.Threads() {
		if _, gone := x.removed[th.ID]; gone {
			continue
		}
		t := ReviewThread{
			ID: th.ID, Anchor: x.threadAnchor(store, th), Author: th.Author, At: th.At, Text: th.Text,
			Open: th.Open, Updated: max(th.Updated, th.At), Replies: []ReviewReply{},
		}
		used := map[string]bool{}
		for i, rp := range th.Replies {
			id := rp.ID
			if id == "" {
				id = "r_" + reviewHash(th.ID, fmt.Sprint(i), rp.Author, fmt.Sprint(rp.At), rp.Text)
			}
			if _, gone := x.removed[id]; gone || used[id] {
				continue
			}
			used[id] = true
			t.Updated = max(t.Updated, rp.At)
			t.Replies = append(t.Replies, ReviewReply{ID: id, Author: rp.Author, At: rp.At, Text: rp.Text})
		}
		out = append(out, t)
	}
	return out
}

// threadAnchor writes a thread's anchor: from its place in the document, or,
// when it has none, the saved anchor it came with, or its quotes.
func (x *extractor) threadAnchor(store *CommentStore, th *CommentThread) ReviewAnchor {
	r, status := store.Resolve(th, x.t.doc)
	switch status {
	case AnchorDocLevel:
		return ReviewAnchor{Block: docHint}
	case AnchorAttached:
		whole := th.Anchor.Before == "" && th.Anchor.Target == "" && th.Anchor.After == ""
		if a, ok := x.rangeAnchor(r, whole); ok {
			return a
		}
	}
	if th.Anchor.saved != nil {
		return *th.Anchor.saved
	}
	return ReviewAnchor{Before: th.Anchor.Before, Quote: th.Anchor.Target, After: th.Anchor.After}
}

// rangeAnchor writes the anchor for a range of the live document.
func (x *extractor) rangeAnchor(r Range, whole bool) (ReviewAnchor, bool) {
	start, end := r.Start(x.t.doc), r.End(x.t.doc)
	if bi, ok := x.t.byNode[start.NodeID]; ok {
		b := x.t.blocks[bi]
		if whole {
			return x.t.anchorBlock(bi), true
		}
		from := b.cellAt(start)
		to := len(b.cells)
		if x.t.byNode[end.NodeID] == bi {
			to = max(from, b.cellAt(end))
		}
		if to > from || start == end {
			return x.t.anchorAt(bi, from, to), true
		}
		if a, ok := x.pendingAnchor(b.leaves, start, end); ok {
			return a, true
		}
		return x.t.anchorAt(bi, from, to), true
	}
	for _, f := range x.t.fresh {
		for _, l := range f.leaves {
			if l.NodeID() == start.NodeID {
				return x.pendingAnchor(f.leaves, start, end)
			}
		}
	}
	return ReviewAnchor{}, false
}

// cellAt is how many of the block's cells lie before p.
func (b *textBlock) cellAt(p Position) int {
	leaf := -1
	for i, l := range b.leaves {
		if l.NodeID() == p.NodeID {
			leaf = i
		}
	}
	return sort.Search(len(b.cells), func(i int) bool {
		c := b.cells[i]
		return c.leaf > leaf || (c.leaf == leaf && c.off >= p.Offset)
	})
}

// pendingAnchor writes the anchor of a range that covers only pending
// insertions: in the text of the first one it covers.
func (x *extractor) pendingAnchor(leaves []Node, start, end Position) (ReviewAnchor, bool) {
	id := ""
	texts := map[string][]rune{} // each insertion's text up to this leaf
	from, to := -1, -1
	in := false
	for _, l := range leaves {
		a, b := 0, l.RuneCount()
		if l.NodeID() == start.NodeID {
			in, a = true, min(start.Offset, b)
		}
		covers := in
		if l.NodeID() == end.NodeID {
			in, b = false, min(end.Offset, b)
		}
		p, ok := x.leaves[l.NodeID()]
		if !ok {
			continue
		}
		base := len(texts[p.id]) + p.lead
		if covers && a < b {
			if id == "" {
				id, from = p.id, base+a
			}
			if p.id == id {
				to = base + b
			}
		}
		texts[p.id] = append(texts[p.id], p.text...)
	}
	if id == "" {
		return ReviewAnchor{}, false
	}
	text := texts[id]
	return ReviewAnchor{
		In: id, Before: cutBefore(text, from), Quote: string(text[from:to]), After: cutAfter(text, to),
	}, true
}
