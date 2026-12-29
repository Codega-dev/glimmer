package editors

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// This is a rewrite of a part of the document as suggestions: a host has another
// version of the text, from a tool or a person elsewhere, and whoever is editing takes
// or leaves each change of it.

// Replacement is what SuggestReplacement did.
type Replacement struct {
	// Changes is how many separate changes it suggested.
	Changes int
	// Skipped is how many places differ in what cannot be a suggestion: a table, a
	// picture, code, a line break, or the kind of a block.
	Skipped int
}

// SourceIn is the source of the blocks that r reaches into, as they read when every
// pending suggestion is declined. A range inside one paragraph is the source of that
// range alone, so that a sentence can be asked about without its neighbors. It is what
// SuggestReplacement takes another version of.
func (e *Editor) SourceIn(r Range) string {
	src, _ := e.replaceable(r)
	return src
}

// SuggestReplacement suggests, as the person at the editor, what turns SourceIn(r) into
// src: words that go and words that come in, each stretch of them a suggestion of its
// own, and whole new paragraphs. Nothing outside r changes, and other pending
// suggestions stay. It is one step to undo.
//
// It works whether or not the editor is Suggesting. In an editor that may not be edited
// it does nothing.
func (e *Editor) SuggestReplacement(r Range, src string) Replacement {
	var done Replacement
	_, old := e.replaceable(r)
	if !e.effectiveEditable() || len(old) == 0 {
		return done
	}
	version := e.Flavor.Parse(src)
	next := replacementBlocks(version)
	e.beginUndoGroup()
	defer e.endUndoGroup()
	last := -1 // the old block that new paragraphs go after
	var fresh []replaceBlock
	flush := func() {
		if len(fresh) > 0 {
			e.suggestBlocks(version, old, last, fresh, &done)
			fresh = nil
		}
	}
	for _, m := range matchBlocks(old, next) {
		if m[0] < 0 {
			fresh = append(fresh, next[m[1]])
			continue
		}
		flush()
		last = m[0]
		if m[1] < 0 {
			e.suggestText(old[last], nil, &done)
			continue
		}
		if old[last].kind != next[m[1]].kind {
			done.Skipped++
		}
		e.suggestText(old[last], next[m[1]].tokens, &done)
	}
	flush()
	return done
}

// replaceBlock is a block with text of its own, in one version of the document.
type replaceBlock struct {
	node   Node
	kind   string // what the block is, apart from its text
	text   string
	tokens []replaceToken
	// from and to are the part of the block's settled text a change may touch, in
	// runes, and off is where tokens start in it.
	from, to, off int
}

// replaceToken is a word, a run of white space, a sign, or a leaf that is no text.
type replaceToken struct {
	leaf Node // that it comes from
	text string
	size int // in runes of the document
	key  string
}

func (t replaceToken) solid() bool { return !isTextRun(t.leaf) }

// replaceable is SourceIn(r) and the blocks it was read from.
func (e *Editor) replaceable(r Range) (string, []replaceBlock) {
	if e.Doc == nil || r.Anchor.IsZero() {
		return "", nil
	}
	start, end := r.Start(e.Doc), r.End(e.Doc)
	first, last := -1, -1
	for i, b := range e.Doc.Children() {
		if FindNode(b, start.NodeID) != nil {
			first = i
		}
		if FindNode(b, end.NodeID) != nil {
			last = i
		}
	}
	if first < 0 || last < first {
		return "", nil
	}
	part := NewDocNode()
	for _, b := range e.Doc.Children()[first : last+1] {
		part.AppendChild(b.Clone())
	}
	// Where the range starts and ends, in runes of its blocks as they are when nothing
	// pending counts.
	edge := func(p Position) (string, int) {
		b := BlockOf(e.Doc, p.NodeID)
		at := 0
		for _, l := range b.Children() {
			pending := suggestKind(l) == suggestIns
			if l.NodeID() == p.NodeID {
				if !pending {
					at += min(p.Offset, l.RuneCount())
				}
				break
			}
			if !pending {
				at += l.RuneCount()
			}
		}
		return b.NodeID(), at
	}
	startBlock, from := edge(start)
	endBlock, to := edge(end)
	settled := StripReview(part)
	blocks := replacementBlocks(settled)
	a := slices.IndexFunc(blocks, func(b replaceBlock) bool { return b.node.NodeID() == startBlock })
	b := slices.IndexFunc(blocks, func(b replaceBlock) bool { return b.node.NodeID() == endBlock })
	if a >= 0 {
		blocks[a].from = from
	}
	if b >= 0 {
		blocks[b].to = to
	}
	if a < 0 || a != b {
		return strings.TrimSpace(e.Flavor.Serialize(settled)), blocks
	}
	// Inside one block: that part of its text, as a paragraph.
	one := blocks[a]
	if from >= to {
		return "", nil
	}
	if from == 0 && to == runesOf(one.node) && len(blocks) == 1 {
		return strings.TrimSpace(e.Flavor.Serialize(settled)), blocks
	}
	para := NewParagraphNode()
	at := 0
	for _, l := range one.node.Children() {
		n := l.RuneCount()
		lo, hi := max(from-at, 0), min(to-at, n)
		at += n
		switch {
		case lo >= hi:
		case isTextRun(l):
			para.AppendChild(cloneTextRunWithText(l, string([]rune(l.Text())[lo:hi])))
		default:
			para.AppendChild(l.Clone())
		}
	}
	part = NewDocNode()
	part.AppendChild(para)
	read := replacementBlocks(part)
	if len(read) == 0 {
		return "", nil
	}
	one.tokens, one.text, one.off, one.kind = read[0].tokens, read[0].text, from, read[0].kind
	return strings.TrimSpace(e.Flavor.Serialize(part)), []replaceBlock{one}
}

func runesOf(block Node) (n int) {
	for _, l := range block.Children() {
		n += l.RuneCount()
	}
	return n
}

// replacementBlocks are the blocks of doc that hold text, in order.
func replacementBlocks(doc Node) []replaceBlock {
	var out []replaceBlock
	walkNodes(doc, func(n Node) bool {
		if n.IsLeaf() || !holdsLeaves(n) {
			return !n.IsLeaf()
		}
		b := replaceBlock{node: n, kind: replaceKind(doc, n), tokens: replaceTokens(n), to: runesOf(n)}
		var text strings.Builder
		for _, t := range b.tokens {
			text.WriteString(t.text)
		}
		b.text = text.String()
		out = append(out, b)
		return false
	})
	return out
}

// replaceKind tells what a block is by itself and by what holds it: a heading of a level,
// a paragraph of an ordered list in a quote.
func replaceKind(doc, n Node) string {
	kind := ""
	for ; n != nil && n != doc; n, _ = FindParent(doc, n.NodeID()) {
		kind += n.Type()
		if l, ok := n.Attr("headerLevel").(int); ok && l > 0 {
			kind += fmt.Sprint(l)
		}
		if l, ok := n.(*ListNode); ok && l.Ordered() {
			kind += "#"
		}
		kind += "/"
	}
	return kind
}

// replaceTokens divides the text of a block into what a change is made of. Text spelled
// in two ways, "a-b" and "a\-b", is the same.
func replaceTokens(block Node) []replaceToken {
	if _, code := block.(*CodeBlockNode); code {
		var out []replaceToken
		for _, l := range block.Children() {
			out = append(out, replaceToken{leaf: l, text: l.Text(), size: l.RuneCount(), key: l.Text()})
		}
		return out
	}
	class := func(r rune) int {
		switch {
		case unicode.IsSpace(r):
			return 1
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r), r == '\'', r == '’':
			return 2
		}
		return 0 // each sign for itself
	}
	var out []replaceToken
	for _, l := range block.Children() {
		if !isTextRun(l) {
			out = append(out, replaceToken{leaf: l, text: l.Text(), size: l.RuneCount(), key: nodeFrame(l) + "\x00" + l.Text()})
			continue
		}
		plain := l.Clone()
		setAttrs(plain, map[string]any{spelledAttr: nil})
		look := lookOf(plain)
		text := []rune(l.Text())
		for i := 0; i < len(text); {
			j := i + 1
			for c := class(text[i]); c != 0 && j < len(text) && class(text[j]) == c; j++ {
			}
			s := string(text[i:j])
			key := s
			if class(text[i]) == 1 {
				key = " "
			}
			out = append(out, replaceToken{leaf: l, text: s, size: j - i, key: key + "\x00" + look})
			i = j
		}
	}
	return out
}

// matchBlocks pairs the blocks of two versions, in order: {i, j} is block i of old that
// became block j of next, -1 is one without a counterpart. Blocks that share no words
// are never a pair, unless there are as many of them on both sides.
func matchBlocks(old, next []replaceBlock) [][2]int {
	if len(old) == len(next) {
		out := make([][2]int, len(old))
		for i := range out {
			out[i] = [2]int{i, i}
		}
		return out
	}
	// score[i][j] is the best of old[i:] and next[j:].
	score := make([][]float64, len(old)+1)
	like := make([][]float64, len(old))
	for i := range score {
		score[i] = make([]float64, len(next)+1)
	}
	words := func(b replaceBlock) map[string]int {
		w := map[string]int{}
		for _, t := range b.tokens {
			if s := strings.ToLower(strings.TrimSpace(t.text)); s != "" {
				w[s]++
			}
		}
		return w
	}
	nextWords := make([]map[string]int, len(next))
	for j := range next {
		nextWords[j] = words(next[j])
	}
	for i := range old {
		like[i] = make([]float64, len(next))
		a := words(old[i])
		for j := range next {
			like[i][j] = likeness(a, nextWords[j])
		}
	}
	const pair = 0.2 // less in common than that is another paragraph
	for i := len(old) - 1; i >= 0; i-- {
		for j := len(next) - 1; j >= 0; j-- {
			score[i][j] = max(score[i+1][j], score[i][j+1])
			if like[i][j] >= pair {
				score[i][j] = max(score[i][j], like[i][j]+score[i+1][j+1])
			}
		}
	}
	var out [][2]int
	i, j := 0, 0
	for i < len(old) && j < len(next) {
		switch {
		case like[i][j] >= pair && score[i][j] == like[i][j]+score[i+1][j+1]:
			out = append(out, [2]int{i, j})
			i, j = i+1, j+1
		case score[i][j] == score[i+1][j]:
			out = append(out, [2]int{i, -1})
			i++
		default:
			out = append(out, [2]int{-1, j})
			j++
		}
	}
	for ; i < len(old); i++ {
		out = append(out, [2]int{i, -1})
	}
	for ; j < len(next); j++ {
		out = append(out, [2]int{-1, j})
	}
	return out
}

// likeness is the part of the words that two texts share, from 0 to 1.
func likeness(a, b map[string]int) float64 {
	shared, all := 0, 0
	for w, n := range a {
		shared += 2 * min(n, b[w])
		all += n
	}
	for _, n := range b {
		all += n
	}
	if all == 0 {
		return 1
	}
	return float64(shared) / float64(all)
}

// suggestText suggests what turns the text of b into the tokens of next.
func (e *Editor) suggestText(b replaceBlock, next []replaceToken, done *Replacement) {
	keys := func(ts []replaceToken) []string {
		out := make([]string, len(ts))
		for i, t := range ts {
			out[i] = t.key
		}
		return out
	}
	starts := make([]int, len(b.tokens)+1)
	starts[0] = b.off
	for i, t := range b.tokens {
		starts[i+1] = starts[i] + t.size
	}
	// White space alone between two changes makes them one: "the big dog" that becomes
	// "a small dog" is a change of two words.
	var edits []lineEdit
	for _, d := range diffLines(keys(b.tokens), keys(next)) {
		if starts[d.start] < b.from || starts[d.end] > b.to {
			continue // outside what was asked about
		}
		if n := len(edits); n > 0 && blankTokens(b.tokens[edits[n-1].end:d.start]) {
			edits[n-1].end, edits[n-1].bEnd = d.end, d.bEnd
			continue
		}
		edits = append(edits, d)
	}
	code := false
	if _, ok := b.node.(*CodeBlockNode); ok {
		code = true
	}
	for _, d := range slices.Backward(edits) { // from the end, so that offsets stay right
		gone, come := b.tokens[d.start:d.end], next[d.bStart:d.bEnd]
		if blankTokens(gone) && blankTokens(come) && d.start == 0 && d.bStart == 0 {
			continue // white space at the edge of a paragraph says nothing
		}
		if code || slices.ContainsFunc(gone, replaceToken.solid) || slices.ContainsFunc(come, replaceToken.solid) {
			done.Skipped++
			continue
		}
		if e.suggestSpan(b.node.NodeID(), starts[d.start], starts[d.end], come) {
			done.Changes++
		}
	}
}

func blankTokens(ts []replaceToken) bool {
	return !slices.ContainsFunc(ts, func(t replaceToken) bool { return t.solid() || strings.TrimSpace(t.text) != "" })
}

// suggestSpan suggests come in place of the settled runes [from,to) of a block.
func (e *Editor) suggestSpan(blockID string, from, to int, come []replaceToken) bool {
	at, ok := e.settledPosition(blockID, from, to > from)
	if !ok {
		return false
	}
	after := at
	if to > from {
		end, ok := e.settledPosition(blockID, to, false)
		if !ok {
			return false
		}
		// The empty map keeps it apart from a suggestion that it touches.
		_, after = e.stampSuggestionRangeWith(Range{Anchor: at, Focus: end}, suggestDel, e.Author, map[string]any{})
	}
	runs := e.replacementRuns(come)
	if len(runs) == 0 {
		return to > from
	}
	leaf := FindNode(e.Doc, after.NodeID)
	parent, idx := FindParent(e.Doc, after.NodeID)
	if leaf == nil || parent == nil {
		return false
	}
	if after.Offset > 0 {
		if after.Offset < leaf.RuneCount() && !e.splitRun(leaf, after.Offset, nextNodeID()) {
			return false
		}
		idx++
	}
	for i, run := range runs {
		if e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx + i, Inserted: run, AuthorID: e.Author, Stamp: nextLamportTS()}) != nil {
			return i > 0
		}
	}
	return true
}

// settledPosition is the position at rune at of a block's text without pending
// insertions. At a seam it is the start of the next run when forward, else the end of
// the one before.
func (e *Editor) settledPosition(blockID string, at int, forward bool) (Position, bool) {
	block := FindNode(e.Doc, blockID)
	if block == nil {
		return Position{}, false
	}
	var out Position
	for _, l := range block.Children() {
		if suggestKind(l) == suggestIns {
			continue
		}
		n := l.RuneCount()
		if at <= n {
			out = Position{NodeID: l.NodeID(), Offset: at}
			if at < n || !forward {
				break
			}
		}
		at -= n
	}
	return out, !out.IsZero()
}

// newInsertion is the attributes of one new suggestion to insert, by the person at the
// editor.
func (e *Editor) newInsertion() map[string]any {
	now := suggestNow()
	return markAttrs([]suggestMark{{Kind: suggestIns, ID: newReviewID("s"), By: e.Author, At: now, Updated: now}})
}

// replacementRuns are the tokens as the runs of one new suggestion.
func (e *Editor) replacementRuns(tokens []replaceToken) []Node {
	mark := e.newInsertion()
	var out []Node
	for i := 0; i < len(tokens); {
		leaf, text := tokens[i].leaf, ""
		for ; i < len(tokens) && tokens[i].leaf == leaf; i++ {
			text += tokens[i].text
		}
		run := cloneTextRunWithText(leaf, text)
		if text != leaf.Text() {
			setAttrs(run, map[string]any{spelledAttr: nil})
		}
		setAttrs(run, mark)
		out = append(out, run)
	}
	return out
}

// suggestBlocks suggests the blocks fresh of version, which stand after old[last], or
// before old[0] when last is negative.
func (e *Editor) suggestBlocks(version Node, old []replaceBlock, last int, fresh []replaceBlock, done *Replacement) {
	isFresh := map[Node]bool{}
	for _, f := range fresh {
		isFresh[f.node] = true
	}
	allFresh := func(n Node) bool {
		return !slices.ContainsFunc(replacementBlocks(n), func(b replaceBlock) bool { return !isFresh[b.node] })
	}
	// before says on which side of beside the next one goes.
	beside, before := old[max(last, 0)].node.NodeID(), last < 0
	seen := map[Node]bool{}
	for _, f := range fresh {
		// top is all that is new around it: a list, or one item of a list that was there.
		top, in := f.node, Node(nil)
		for {
			in, _ = FindParent(version, top.NodeID())
			if in == nil || in == version || !allFresh(in) {
				break
			}
			top = in
		}
		if seen[top] {
			continue
		}
		seen[top] = true
		added, count := top.CloneFresh(), 0
		ok := true
		for _, b := range replacementBlocks(added) {
			if _, code := b.node.(*CodeBlockNode); code {
				ok = false
			}
			mark := e.newInsertion()
			for _, l := range b.node.Children() {
				ok = ok && (isTextRun(l) || isHardBreak(l))
				setAttrs(l, mark)
			}
			count++
		}
		parent, idx := e.besideOf(beside, top, in, in == version)
		if !ok || parent == nil {
			done.Skipped++
			continue
		}
		if !before {
			idx++
		}
		if e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx, Inserted: added, AuthorID: e.Author, Stamp: nextLamportTS()}) != nil {
			done.Skipped++
			continue
		}
		done.Changes += count
		beside, before = added.NodeID(), false
	}
}

// besideOf is the block that top, which is under in, goes next to: the one that holds
// the node id and stands as top does. For a block of the document's own, whole, that is
// one of the document's too.
func (e *Editor) besideOf(id string, top, in Node, whole bool) (parent Node, idx int) {
	for n := FindNode(e.Doc, id); n != nil && n != Node(e.Doc); n = parent {
		parent, idx = FindParent(e.Doc, n.NodeID())
		if parent == nil {
			return nil, 0
		}
		if whole && parent == Node(e.Doc) || !whole && n.Type() == top.Type() && parent.Type() == in.Type() {
			return parent, idx
		}
	}
	return nil, 0
}
