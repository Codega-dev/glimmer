package editors

import (
	"sort"
	"strings"
)

// ApplyReview puts saved review state back on doc, a tree freshly parsed from
// the stripped text it was saved beside, or from a later version of that text.
// Pending insertions go in as marked runs, pending deletions are marked where
// they stand, and the threads come back in a store that resolves against doc.
// Every place is found before anything is changed, so the order of the items
// does not matter.
//
// held is what found no place, which ExtractReview takes back so that nothing
// is lost: each orphaned suggestion whole, each orphaned thread (it is in the
// store too, unattached), and r.Removed. Items whose id is in r.Removed are
// dropped. A suggestion doc already has pending is left alone.
//
// When doc carries the ids a parse gives, it is numbered afresh, so everyone
// who loads the same text and review has the same tree.
func ApplyReview(doc Node, r Review) (comments *CommentStore, held Review) {
	comments = NewCommentStore()
	held.Removed = r.Removed
	if doc == nil {
		held.Comments = append(held.Comments, r.Comments...)
		held.Suggestions = append(held.Suggestions, r.Suggestions...)
		return comments, held
	}
	parsed := hasParseIDs(doc)
	var sugs []ReviewSuggestion
	for _, s := range r.Suggestions {
		if _, gone := r.Removed[s.ID]; !gone {
			sugs = append(sugs, s)
		}
	}
	held.Suggestions = applySuggestions(doc, sugs)
	if parsed {
		RenumberDeterministic(doc)
	}

	x := &threadPlacer{t: readReviewText(doc)}
	for _, t := range r.Comments {
		if _, gone := r.Removed[t.ID]; gone {
			continue
		}
		saved := t.Anchor
		anchor, ok := x.place(saved)
		if !ok {
			anchor = CommentAnchor{Before: saved.Before, Target: saved.Quote, After: saved.After}
			held.Comments = append(held.Comments, t)
		}
		anchor.saved = &saved
		th := &CommentThread{ID: t.ID, Anchor: anchor, Open: t.Open, Author: t.Author, Text: t.Text, At: t.At, Updated: t.Updated}
		for _, rp := range t.Replies {
			if _, gone := r.Removed[rp.ID]; !gone {
				th.Replies = append(th.Replies, CommentReply{ID: rp.ID, Author: rp.Author, Text: rp.Text, At: rp.At})
			}
		}
		comments.put(th)
	}
	return comments, held
}

// applySuggestions marks suggestions in doc and returns the ones with no place.
func applySuggestions(doc Node, sugs []ReviewSuggestion) (held []ReviewSuggestion) {
	ap := &applier{t: readReviewText(doc)}
	pending := map[string]bool{}
	for _, l := range LeavesInOrder(doc) {
		if isTextRun(l) && l.Text() == "" {
			continue // what is left where one was typed and has gone
		}
		for _, m := range suggestMarks(l) {
			pending[m.ID] = true
		}
	}
	sugs = append([]ReviewSuggestion(nil), sugs...)
	sort.SliceStable(sugs, func(i, j int) bool {
		if sugs[i].At != sugs[j].At {
			return sugs[i].At < sugs[j].At
		}
		return sugs[i].ID < sugs[j].ID
	})
	for _, s := range sugs {
		if pending[s.ID] {
			continue
		}
		pending[s.ID] = true
		if !ap.place(s) {
			held = append(held, s)
		}
	}
	ap.editBlocks()
	ap.addBlocks()
	return held
}

// hasParseIDs reports whether doc is numbered the way a parse leaves it.
func hasParseIDs(doc Node) bool {
	ok := true
	walkNodes(doc, func(n Node) bool {
		ok = ok && strings.HasPrefix(n.NodeID(), "p-")
		return ok
	})
	return ok
}

// applier gathers where every suggestion goes and then edits the tree.
type applier struct {
	t     *reviewText
	edits map[int]*blockEdit
	fresh []freshEdit
}

type blockEdit struct {
	dels []delEdit
	ins  map[int][]ReviewSuggestion // by the cells before the point
}

type delEdit struct {
	from, to int
	m        suggestMark
}

type freshEdit struct {
	s     ReviewSuggestion
	block int  // text block the new one is placed by, or -1
	host  Node // the node it goes beside, or nil in an empty document
}

func markOf(s ReviewSuggestion) suggestMark {
	return suggestMark{Kind: s.Kind, ID: s.ID, By: s.By, At: s.At, Updated: s.Updated}
}

// place finds a suggestion's place, reporting false when it has none.
func (ap *applier) place(s ReviewSuggestion) bool {
	switch {
	case s.ID == "":
		return false
	case s.Kind == suggestIns && s.New != nil:
		return ap.placeFresh(s)
	case s.Kind == suggestIns && s.Text != "":
	case s.Kind == suggestDel && s.Anchor.Quote != "":
	default:
		return false
	}
	sp, ok := ap.t.locate(s.Anchor)
	if !ok {
		return false
	}
	b := ap.t.blocks[sp.block]
	if _, para := b.node.(*ParagraphNode); !para {
		return false
	}
	if s.Kind == suggestDel {
		// An embed cannot carry the mark, so a deletion of nothing else has
		// nothing to show.
		text := false
		for _, c := range b.cells[sp.from:sp.to] {
			text = text || c.r != []rune(embedReplacementChar)[0]
		}
		if !text {
			return false
		}
	}
	if ap.edits == nil {
		ap.edits = map[int]*blockEdit{}
	}
	ed := ap.edits[sp.block]
	if ed == nil {
		ed = &blockEdit{ins: map[int][]ReviewSuggestion{}}
		ap.edits[sp.block] = ed
	}
	if s.Kind == suggestDel {
		ed.dels = append(ed.dels, delEdit{sp.from, sp.to, markOf(s)})
	} else {
		ed.ins[sp.from] = append(ed.ins[sp.from], s)
	}
	return true
}

// placeFresh finds the place of a suggestion that brings its own block.
func (ap *applier) placeFresh(s ReviewSuggestion) bool {
	if s.Text == "" || !validPath(s.New.Path) {
		return false
	}
	f := freshEdit{s: s, block: -1}
	parent := ap.t.doc
	if s.Anchor.Block == docHint {
		if len(ap.t.blocks) > 0 {
			return false
		}
	} else {
		bi, ok := ap.t.locateBlock(s.Anchor)
		if !ok {
			return false
		}
		f.block, f.host = bi, ap.t.blocks[bi].node
		parent, _ = FindParent(ap.t.doc, f.host.NodeID())
		for i := 0; i < s.New.Up; i++ {
			if parent == nil || parent == ap.t.doc {
				return false
			}
			f.host = parent
			parent, _ = FindParent(ap.t.doc, parent.NodeID())
		}
	}
	// An item goes in a list and nothing else does.
	_, inList := parent.(*ListNode)
	if parent == nil || inList != (s.New.Path[0].Type == "list_item") {
		return false
	}
	ap.fresh = append(ap.fresh, f)
	return true
}

// validPath reports whether a saved path is a shape the document tree allows:
// containers down to one paragraph, with items in lists and only there.
func validPath(path []ReviewNewNode) bool {
	for i, n := range path {
		last := i == len(path)-1
		switch n.Type {
		case "paragraph":
			if !last {
				return false
			}
		case "list", "list_item", "container":
			if last {
				return false
			}
		default:
			return false
		}
		if n.Key == "" || (i > 0 && (path[i-1].Type == "list") != (n.Type == "list_item")) {
			return false
		}
	}
	return len(path) > 0
}

// pendingRuns builds the marked leaves of an insertion.
func pendingRuns(s ReviewSuggestion) []Node {
	runs := s.Runs
	if len(runs) == 0 {
		runs = []ReviewRun{{Text: s.Text}}
	}
	mark := markAttrs([]suggestMark{markOf(s)})
	var out []Node
	for _, r := range runs {
		var n Node
		switch {
		case r.Break:
			n = NewHardBreakNode()
		case r.Text == "":
			continue
		default:
			n = NewTextRunNode(r.Text)
			for k, v := range r.Marks {
				if !isSuggestAttr(k) {
					n.SetAttr(k, v)
				}
			}
		}
		setAttrs(n, mark)
		out = append(out, n)
	}
	return out
}

func sortInsertions(list []ReviewSuggestion) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Order != list[j].Order {
			return list[i].Order < list[j].Order
		}
		return list[i].ID < list[j].ID
	})
}

// editBlocks makes the edits inside existing blocks.
func (ap *applier) editBlocks() {
	for bi, ed := range ap.edits {
		b := ap.t.blocks[bi]
		for _, list := range ed.ins {
			sortInsertions(list)
		}
		var out []Node
		put := func(cells int) {
			for _, s := range ed.ins[cells] {
				out = append(out, pendingRuns(s)...)
			}
		}
		put(0)
		next := 0 // the block's next cell
		for li, l := range b.leaves {
			n := l.RuneCount()
			from := 0
			for from < n {
				// Grow a piece while the same deletions cover it and no
				// insertion comes between.
				marks, covered := ap.marksAt(b, ed, next, li, from)
				to, cells := from+1, next
				if covered {
					cells++
				}
				for to < n && (cells == next || len(ed.ins[cells]) == 0) {
					more, isCell := ap.marksAt(b, ed, cells, li, to)
					if !sameMarks(marks, more) {
						break
					}
					to++
					if isCell {
						cells++
					}
				}
				piece := l
				if from > 0 || to < n {
					_, piece, _ = splitTextRun(l, from, to, nil)
				}
				if len(marks) > 0 && !isEmbedNode(l) {
					all := append(suggestMarks(l), marks...)
					sortMarks(all)
					attrs := markAttrs(all)
					// An unresolved merge clash on the run is not settled by this.
					delete(attrs, clashAttr)
					setAttrs(piece, attrs)
				}
				out = append(out, piece)
				if cells > next {
					put(cells)
				}
				from, next = to, cells
			}
			if n == 0 {
				out = append(out, l)
			}
		}
		b.node.SetChildren(out)
		if p, ok := b.node.(*ParagraphNode); ok {
			EnsureHardBreakRuns(p)
		}
	}
}

// marksAt is the deletions covering rune off of leaf li, and whether that rune
// is the block's cell number cell.
func (ap *applier) marksAt(b *textBlock, ed *blockEdit, cell, li, off int) ([]suggestMark, bool) {
	if cell >= len(b.cells) || b.cells[cell].leaf != li || b.cells[cell].off != off {
		return nil, false
	}
	var out []suggestMark
	for _, d := range ed.dels {
		if d.from <= cell && cell < d.to {
			out = append(out, d.m)
		}
	}
	return out, true
}

func sameMarks(a, b []suggestMark) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// addBlocks puts in the blocks that pending insertions bring.
func (ap *applier) addBlocks() {
	key := func(f freshEdit) string { return f.s.New.Path[len(f.s.New.Path)-1].Key }
	sort.SliceStable(ap.fresh, func(i, j int) bool {
		a, b := ap.fresh[i], ap.fresh[j]
		switch {
		case a.block != b.block:
			return a.block < b.block
		case a.s.New.Before != b.s.New.Before:
			return a.s.New.Before
		case a.s.New.Up != b.s.New.Up:
			return a.s.New.Up < b.s.New.Up
		case a.s.New.Line != b.s.New.Line:
			return a.s.New.Line < b.s.New.Line
		case key(a) != key(b):
			return key(a) < key(b)
		case a.s.Order != b.s.Order:
			return a.s.Order < b.s.Order
		}
		return a.s.ID < b.s.ID
	})
	type side struct {
		host   Node
		before bool
	}
	made := map[string]Node{}
	after := map[side]Node{} // the last block put on this side of a host
	for _, f := range ap.fresh {
		at := ap.t.doc
		if f.host != nil {
			at, _ = FindParent(ap.t.doc, f.host.NodeID())
		} else if kids := at.Children(); len(made) == 0 && len(kids) == 1 && kids[0].Attr("headerLevel") == nil && holdsLeaves(kids[0]) {
			// The new block takes the place of the one blank paragraph an
			// empty document has.
			at.SetChildren(nil)
		}
		for depth, nn := range f.s.New.Path {
			n := made[nn.Key]
			if n == nil {
				n = newPathNode(nn)
				made[nn.Key] = n
				where := side{f.host, f.s.New.Before}
				switch _, idx := FindParent(at, idOf(f.host)); {
				case depth > 0 || f.host == nil:
					at.AppendChild(n)
				case f.s.New.Before:
					at.InsertChildAt(idx, n)
				case after[where] != nil:
					_, last := FindParent(at, after[where].NodeID())
					at.InsertChildAt(last+1, n)
					after[where] = n
				default:
					at.InsertChildAt(idx+1, n)
					after[where] = n
				}
			}
			at = n
		}
		for _, l := range pendingRuns(f.s) {
			at.AppendChild(l)
		}
	}
	for _, n := range made {
		if p, ok := n.(*ParagraphNode); ok {
			EnsureHardBreakRuns(p)
		}
	}
}

func idOf(n Node) string {
	if n == nil {
		return ""
	}
	return n.NodeID()
}

func newPathNode(nn ReviewNewNode) Node {
	n := genericNodeShell(nn.Type)
	if c, ok := n.(*ContainerNode); ok {
		restoreChrome(c, nn.Chrome)
	}
	// Only what was saved: a fresh list is tight unless told otherwise.
	clear(n.Attrs())
	for k, v := range nn.Attrs {
		n.SetAttr(k, v)
	}
	return n
}

// threadPlacer finds the places of threads once the suggestions are in.
type threadPlacer struct{ t *reviewText }

// place turns a saved anchor into one on the live tree.
func (x *threadPlacer) place(a ReviewAnchor) (CommentAnchor, bool) {
	if a.Block == docHint {
		return AnchorForDoc(x.t.doc), true
	}
	if a.In != "" {
		if r, ok := x.inPending(a); ok {
			return AnchorForRange(x.t.doc, r), true
		}
		// The suggestion is gone; when it was accepted its text is here.
		a.Block = ""
	}
	sp, ok := x.t.locate(a)
	if !ok {
		return CommentAnchor{}, false
	}
	b := x.t.blocks[sp.block]
	if a.Before+a.Quote+a.After == "" || len(b.cells) == 0 {
		return CommentAnchor{BlockHint: b.node.NodeID(), root: x.t.doc}, true
	}
	return AnchorForRange(x.t.doc, Range{Anchor: b.position(sp.from, false), Focus: b.position(sp.to, sp.to > sp.from)}), true
}

// position is the live place of cell offset at: at the end of the cell before
// it when end is set, else at the start of the cell after.
func (b *textBlock) position(at int, end bool) Position {
	if at >= len(b.cells) || (end && at > 0) {
		c := b.cells[at-1]
		return Position{NodeID: b.leaves[c.leaf].NodeID(), Offset: c.off + 1}
	}
	c := b.cells[at]
	return Position{NodeID: b.leaves[c.leaf].NodeID(), Offset: c.off}
}

// inPending finds an anchor inside the text of a pending insertion.
func (x *threadPlacer) inPending(a ReviewAnchor) (Range, bool) {
	var leaves []Node
	var text []rune
	for _, l := range LeavesInOrder(x.t.doc) {
		if ms := suggestMarks(l); len(ms) > 0 && ms[0].Kind == suggestIns && ms[0].ID == a.In {
			leaves = append(leaves, l)
			text = append(text, []rune(l.Text())...)
		}
	}
	m := findRunes(text, a.Before+a.Quote+a.After, 0, 2, false)
	if len(m) != 1 || a.Quote == "" {
		return Range{}, false
	}
	from := m[0].from + len([]rune(a.Before))
	to := from + len([]rune(a.Quote))
	start, ok1 := offsetToPosition(leaves, from)
	end, ok2 := offsetToPosition(leaves, to)
	return Range{Anchor: start, Focus: end}, ok1 && ok2
}
