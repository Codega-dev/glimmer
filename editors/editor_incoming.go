package editors

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// ErrClashNotShown is what ApplyIncoming returns when a clash cannot be shown
// as a suggestion, for example one inside a code block or a table. The editor
// is unchanged, so the host keeps the file stale and the user's text safe.
var ErrClashNotShown = errors.New("editors: a clash cannot be shown as a suggestion")

// IncomingResult says what ApplyIncoming did.
//
// Changed is false when the other side's version added nothing to the
// editor's text. Clashes counts the body regions now showing as suggestions.
// MetaClashes lists front-matter keys that both sides changed to different
// values: the editor kept its own value, and each entry's Theirs holds the
// other, because front matter is not text and cannot carry a suggestion.
type IncomingResult struct {
	Changed     bool
	Clashes     int
	MetaClashes []Clash
	// Unplaced holds the suggestions that were pending in a block the merge
	// replaced and found no place in the new text. The editor keeps them for
	// the next SavePoint.
	Unplaced []ReviewSuggestion
}

// Private-use runes that mark a clash's halves while the merged text is
// parsed. They are cut out of the tree before anything is applied.
const (
	markMineOpen   = '\uE000'
	markMineClose  = '\uE001'
	markTheirsOpen = '\uE002'
	markTheirsEnd  = '\uE003'
)

func isClashMark(r rune) bool { return r >= markMineOpen && r <= markTheirsEnd }

// clashPlan says which halves of one clash got marks.
type clashPlan struct{ mine, theirs bool }

// clashMark is one mark found in the parsed text: which rune, the index of the
// top-level block it sits in, and its offset among that block's leaf runes.
type clashMark struct {
	r     rune
	block int
	off   int
}

// ApplyIncoming folds another version of the document into the editor: base is
// the text the editor was loaded from and theirs is what the file holds now.
// The editor's own unsaved text is kept; the other side's changes come in; and
// where both sides changed the same region, the editor's text is marked as a
// suggested deletion and theirs as a suggested insertion, both credited to by,
// so accepting gives theirs and rejecting gives mine.
//
// base and theirs are read through the flavor first, so they compare in the
// form Source() writes. The merge is Merge3's, applied as ops: front matter
// through one OpSetMetaBlock, and each changed top-level block removed and
// replaced, so untouched blocks keep their nodes, caret and suggestions, and
// a replaced block's suggestions are put back on its new text. A block in which
// only text changes is not replaced but edited, so what a co-editor writes in it
// at the same time stays. The
// whole call is one undo step. The caret stays where it was, or moves to the
// block that replaced its own. The saved baseline does not move and the
// editor stays dirty.
//
// **Requires:** the editor is editable.
// **Ensures:** every line either side added is in the text or in a suggestion
// (front matter: in the text or in IncomingResult.MetaClashes).
// **On ErrClashNotShown:** nothing changed, including undo history.
func (e *Editor) ApplyIncoming(base, theirs, by string) (IncomingResult, error) {
	if !e.effectiveEditable() {
		return IncomingResult{}, errors.New("editors: ApplyIncoming on a read-only editor")
	}
	if by == "" {
		by = "incoming"
	}
	fm := false
	if f, ok := e.Flavor.(frontMatterFlavor); ok {
		fm = f.readsFrontMatter()
	}
	norm := func(s string) string { return e.Flavor.Serialize(e.Flavor.Parse(s)) }
	mine := e.Source()
	nb, nt := norm(base), norm(theirs)
	for _, src := range []string{mine, nb, nt} {
		if strings.ContainsFunc(src, isClashMark) {
			return IncomingResult{}, fmt.Errorf("%w: the text holds a private-use character the merge needs", ErrClashNotShown)
		}
	}
	if nt == mine || nt == nb {
		return IncomingResult{}, nil
	}
	// Empty paragraphs that are not saved yet would pair the lines up wrongly.
	p := merge3Parts(nb, norm(mine), nt, fm)

	text, plans, err := incomingText(p)
	if err != nil {
		return IncomingResult{}, err
	}
	var plain strings.Builder
	for _, r := range text {
		if !isClashMark(r) {
			plain.WriteRune(r)
		}
	}
	parsed, ok := e.Flavor.Parse(text).(*DocNode)
	if !ok {
		return IncomingResult{}, errors.New("editors: ApplyIncoming needs a flavor that parses to a DocNode")
	}
	marks, flat, err := stripClashMarks(parsed)
	if err != nil {
		return IncomingResult{}, err
	}
	if e.Flavor.Serialize(parsed) != e.Flavor.Serialize(e.Flavor.Parse(plain.String())) {
		return IncomingResult{}, fmt.Errorf("%w: its marks would change the document's structure", ErrClashNotShown)
	}
	ranges, err := pairClashMarks(marks, plans, flat)
	if err != nil {
		return IncomingResult{}, err
	}

	// An empty paragraph is not in the text, and somebody may be about to write in it: it
	// stays, and what is left out of these pays no heed to it. Where every line is a
	// paragraph an empty one is in the text, and is a block like the others.
	unsaved := isEmptyLine
	if linesOnly, ok := e.Flavor.Parse("a\n\nb").(*DocNode); ok && slices.ContainsFunc(linesOnly.Children(), isEmptyLine) {
		unsaved = func(Node) bool { return false }
	}
	cur := slices.DeleteFunc(slices.Clone(e.Doc.Children()), unsaved)
	if len(cur) == 0 {
		cur = e.Doc.Children()
	}
	next := parsed.Children()
	marked := map[int]bool{}
	for _, m := range marks {
		marked[m.block] = true
	}
	oldSigs := make([]string, len(cur))
	for i, b := range cur {
		// As it will read once saved: a tight list item of two paragraphs, say, is one
		// in the text, which is no reason to replace the list.
		oldSigs[i] = norm(e.blockSig(b))
	}
	newSigs := make([]string, len(next))
	for i, b := range next {
		newSigs[i] = e.blockSig(b)
		if marked[i] {
			// A block with a clash is new whatever an old block reads like.
			newSigs[i] = fmt.Sprintf("\x00clash %d %s", i, newSigs[i])
		}
	}
	edits := diffLines(oldSigs, newSigs)

	var wantMeta *Meta
	curMeta := MetaOf(e.Doc)
	if fm {
		wantMeta = MetaOf(parsed)
	}
	metaChanged := fm && ((wantMeta == nil) != (curMeta == nil) ||
		(wantMeta != nil && wantMeta.Block() != curMeta.Block()))
	res := IncomingResult{MetaClashes: p.metaClashes}
	if len(edits) == 0 && !metaChanged {
		e.holdMetaClashes(p.metaClashes)
		return res, nil
	}

	anchor := caretSpot(cur, e.Selection.Anchor)
	focus := caretSpot(cur, e.Selection.Focus)

	edits, woven := weaveBlocks(cur, next, edits, marked)
	replaced := map[string]bool{}
	for _, ed := range edits {
		for _, b := range cur[ed.start:ed.end] {
			replaced[b.NodeID()] = true
		}
	}
	displaced := e.suggestionsIn(replaced)

	e.beginUndoGroup()
	if metaChanged {
		if wantMeta == nil {
			e.RemoveMeta()
		} else {
			e.setMetaBlock(wantMeta, false)
		}
	}
	placed := map[int]string{}
	for _, i := range slices.Sorted(maps.Keys(woven)) {
		placed[woven[i].to] = cur[i].NodeID()
		for _, t := range woven[i].edits {
			e.weaveIn(t)
		}
	}
	rootID := e.Doc.NodeID()
	for k := len(edits) - 1; k >= 0; k-- {
		ed := edits[k]
		at := 0
		if ed.start < ed.end {
			_, at = FindParent(e.Doc, cur[ed.start].NodeID())
		} else if ed.start > 0 {
			_, at = FindParent(e.Doc, cur[ed.start-1].NodeID())
			at++
		}
		for i := ed.end - 1; i >= ed.start; i-- {
			_ = e.applyOp(&OpRemoveNode{NodeID: cur[i].NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
		}
		for i := ed.bStart; i < ed.bEnd; i++ {
			// Parsed IDs repeat from one parse to the next, so the block gets
			// fresh ones before it joins this tree.
			fresh := next[i].CloneFresh()
			placed[i] = fresh.NodeID()
			_ = e.applyOp(&OpInsertNode{
				ParentID: rootID, Index: at + i - ed.bStart, Inserted: fresh,
				AuthorID: e.Author, Stamp: nextLamportTS(),
			})
		}
	}

	e.incomingSeq++
	for _, r := range ranges {
		kind := suggestIns
		if r.mine {
			kind = suggestDel
		}
		e.stampSuggestionRangeWith(Range{
			Anchor: e.flatPos(FindNode(e.Doc, placed[r.from.block]), r.from.off, false),
			Focus:  e.flatPos(FindNode(e.Doc, placed[r.to.block]), r.to.off, true),
		}, kind, by, map[string]any{clashAttr: fmt.Sprintf("%d.%d", e.incomingSeq, r.clash)})
	}
	var added map[string]bool
	res.Unplaced, added = e.restoreSuggestions(displaced)
	e.heldReview.Suggestions = append(slices.Clip(e.heldReview.Suggestions), res.Unplaced...)
	did := len(e.pendingUndoGroup) > 0
	e.endUndoGroup()
	if !did { // the clash was over a line with nothing in it on either side
		e.holdMetaClashes(p.metaClashes)
		return res, nil
	}
	if st := e.History.undos[e.Author]; len(st) > 0 && len(st[len(st)-1]) > 0 {
		e.incomingAnchor = st[len(st)-1][0]
	}
	e.holdMetaClashes(p.metaClashes)
	res.Changed = true
	res.Clashes = len(plans)

	var blocks []Node
	for _, b := range e.Doc.Children() {
		if !added[b.NodeID()] && !unsaved(b) {
			blocks = append(blocks, b)
		}
	}
	land := func(p Position, s spot) Position {
		if w := woven[s.block]; s.ok && w != nil {
			return e.flatPos(cur[s.block], w.where(s.off), true)
		}
		return e.landCaret(p, s, edits, blocks)
	}
	e.Selection = Range{Anchor: land(e.Selection.Anchor, anchor), Focus: land(e.Selection.Focus, focus)}
	return res, nil
}

// blockSig is a top-level block as the flavor writes it, to tell changed
// blocks from unchanged ones.
func (e *Editor) blockSig(b Node) string {
	d := NewDocNode()
	d.AppendChild(b)
	return e.Flavor.Serialize(d)
}

// markedRange is a span between two marks, tagged with whose text it holds.
type markedRange struct {
	clash    int
	mine     bool
	from, to clashMark
}

// pairClashMarks turns the marks, in document order, into the ranges to
// stamp. It follows plans, which says which halves each clash has. A theirs
// range is stretched back to the end of mine when only blank space lies
// between them, so rejecting it gives mine back byte for byte.
func pairClashMarks(marks []clashMark, plans []clashPlan, flat map[int][]rune) ([]markedRange, error) {
	var out []markedRange
	at := 0
	take := func(open, closeR rune) (clashMark, clashMark, bool) {
		if at+1 >= len(marks) || marks[at].r != open || marks[at+1].r != closeR {
			return clashMark{}, clashMark{}, false
		}
		at += 2
		return marks[at-2], marks[at-1], true
	}
	for ci, pl := range plans {
		var mine, theirs *markedRange
		if pl.mine {
			a, b, ok := take(markMineOpen, markMineClose)
			if !ok {
				return nil, fmt.Errorf("%w: a mark was lost in parsing", ErrClashNotShown)
			}
			mine = &markedRange{clash: ci, mine: true, from: a, to: b}
		}
		if pl.theirs {
			a, b, ok := take(markTheirsOpen, markTheirsEnd)
			if !ok {
				return nil, fmt.Errorf("%w: a mark was lost in parsing", ErrClashNotShown)
			}
			theirs = &markedRange{clash: ci, from: a, to: b}
		}
		if mine != nil && theirs != nil && mine.to.block == theirs.from.block &&
			blankRunes(flat[mine.to.block], mine.to.off, theirs.from.off) {
			theirs.from = mine.to
		}
		if mine != nil {
			out = append(out, *mine)
		}
		if theirs != nil {
			out = append(out, *theirs)
		}
	}
	if at != len(marks) {
		return nil, fmt.Errorf("%w: a mark was found that no clash owns", ErrClashNotShown)
	}
	return out, nil
}

// blankRunes reports whether text[from:to] is only white space.
func blankRunes(text []rune, from, to int) bool {
	if from < 0 || to > len(text) || from > to {
		return false
	}
	return strings.TrimSpace(string(text[from:to])) == ""
}

// stripClashMarks cuts the marks out of doc's text runs and returns where each
// was, in document order. A mark inside a code block is an error, and so is a
// mark that is not in a text run (a table cell is an embed), which the caller
// sees as a count that does not match its plan.
func stripClashMarks(doc *DocNode) ([]clashMark, map[int][]rune, error) {
	inCode := map[string]bool{}
	var walk func(n Node, code bool)
	walk = func(n Node, code bool) {
		if _, ok := n.(*CodeBlockNode); ok {
			code = true
		}
		if code && n.IsLeaf() {
			inCode[n.NodeID()] = true
		}
		for _, c := range n.Children() {
			walk(c, code)
		}
	}
	walk(doc, false)

	var marks []clashMark
	flat := map[int][]rune{}
	for bi, blk := range doc.Children() {
		cum := 0
		var text []rune
		for _, leaf := range LeavesInOrder(blk) {
			if _, ok := leaf.(*TextRunNode); !ok {
				cum += leaf.RuneCount()
				text = append(text, []rune(leaf.Text())...)
				continue
			}
			var kept []rune
			for _, r := range leaf.Text() {
				if !isClashMark(r) {
					kept = append(kept, r)
					continue
				}
				if inCode[leaf.NodeID()] {
					return nil, nil, fmt.Errorf("%w: it sits inside a code block", ErrClashNotShown)
				}
				marks = append(marks, clashMark{r: r, block: bi, off: cum + len(kept)})
			}
			if len(kept) != leaf.RuneCount() {
				leaf.SetText(string(kept))
			}
			cum += len(kept)
			text = append(text, kept...)
		}
		flat[bi] = text
	}
	return marks, flat, nil
}

// flatPos is the position of offset off among block's leaf runes.
func (e *Editor) flatPos(block Node, off int, end bool) Position {
	if block == nil {
		return FirstPosition(e.Doc)
	}
	leaves := LeavesInOrder(block)
	cum := 0
	for _, l := range leaves {
		n := l.RuneCount()
		if off < cum+n || (end && off <= cum+n) {
			return Position{NodeID: l.NodeID(), Offset: off - cum}
		}
		cum += n
	}
	if len(leaves) == 0 {
		return FirstPosition(e.Doc)
	}
	last := leaves[len(leaves)-1]
	return Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
}

// spot is where a caret sat before the merge: its top-level block and its
// offset among that block's leaf runes.
type spot struct {
	block int
	off   int
	ok    bool
}

func caretSpot(blocks []Node, p Position) spot {
	for i, blk := range blocks {
		if FindNode(blk, p.NodeID) == nil {
			continue
		}
		cum := 0
		for _, l := range LeavesInOrder(blk) {
			if l.NodeID() == p.NodeID {
				return spot{block: i, off: cum + p.Offset, ok: true}
			}
			cum += l.RuneCount()
		}
	}
	return spot{}
}

// isEmptyLine reports whether b is a paragraph with nothing in it.
func isEmptyLine(b Node) bool {
	_, ok := b.(*ParagraphNode)
	return ok && !slices.ContainsFunc(b.Children(), func(k Node) bool { return !isTextRun(k) || k.Text() != "" })
}

// landCaret returns where the caret goes after the merge: unchanged when its
// leaf survived, else the same offset in the block that took its block's place.
func (e *Editor) landCaret(p Position, s spot, edits []lineEdit, blocks []Node) Position {
	if FindNode(e.Doc, p.NodeID) != nil {
		return p
	}
	if !s.ok || len(blocks) == 0 {
		return FirstPosition(e.Doc)
	}
	idx, delta := s.block, 0
	for _, ed := range edits {
		if s.block < ed.start {
			break
		}
		if s.block >= ed.end {
			delta += (ed.bEnd - ed.bStart) - (ed.end - ed.start)
			idx = s.block + delta
			continue
		}
		idx = ed.start + delta
		if n := ed.bEnd - ed.bStart; n > 0 {
			idx += min(s.block-ed.start, n-1)
		} else {
			idx--
		}
		break
	}
	idx = min(max(idx, 0), len(blocks)-1)
	return e.flatPos(blocks[idx], s.off, true)
}

var (
	clashPrefix = regexp.MustCompile(`^[ \t]*(?:>[ \t]?)*(?:(?:[-*+]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?)*(?:#{1,6}[ \t]+)?`)
	clashRule   = regexp.MustCompile(`^(?:-[ \t]*){3,}$|^(?:\*[ \t]*){3,}$|^(?:_[ \t]*){3,}$`)
)

// incomingText flattens a merge into the text to parse: clean text, then for
// each clash its mine lines followed by its theirs lines, each half wrapped in
// marks. plans records which halves have marks.
func incomingText(p merged3) (string, []clashPlan, error) {
	var sb strings.Builder
	sb.WriteString(p.meta)
	var plans []clashPlan
	for _, s := range p.segs {
		if s.clash == nil {
			sb.WriteString(s.text)
			continue
		}
		if line, ok, err := markInline(s.clash.Mine, s.clash.Theirs); err != nil {
			return "", nil, err
		} else if ok {
			sb.WriteString(line)
			plans = append(plans, clashPlan{mine: true, theirs: true})
			continue
		}
		mine, mOK, err := markHalf(s.clash.Mine, markMineOpen, markMineClose)
		if err != nil {
			return "", nil, err
		}
		theirs, tOK, err := markHalf(s.clash.Theirs, markTheirsOpen, markTheirsEnd)
		if err != nil {
			return "", nil, err
		}
		if mine != "" && !strings.HasSuffix(mine, "\n") {
			mine += "\n"
		}
		if mOK && tOK && (hasBlankLine(s.clash.Mine) || hasBlankLine(s.clash.Theirs)) {
			// Halves of several paragraphs stay apart, so each paragraph is
			// whole on its own; one-paragraph halves share a paragraph.
			mine += "\n"
		}
		sb.WriteString(mine)
		sb.WriteString(theirs)
		plans = append(plans, clashPlan{mine: mOK, theirs: tOK})
	}
	return sb.String(), plans, nil
}

// markHalf wraps the text of lines in open and close marks, after the first
// line's block prefix and before the last line's trailing space. Blank lines
// at either edge stay outside. ok is false when text has no content to mark.
func markHalf(text string, open, closeR rune) (string, bool, error) {
	if strings.ContainsFunc(text, isClashMark) {
		return "", false, fmt.Errorf("%w: the text holds a private-use character the merge needs", ErrClashNotShown)
	}
	lines := splitKeepLines(text)
	first, last := -1, -1
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return text, false, nil
	}
	for _, i := range []int{first, last} {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") || clashRule.MatchString(t) {
			return "", false, fmt.Errorf("%w: it holds a code fence or a rule", ErrClashNotShown)
		}
	}
	l := lines[first]
	at := len(clashPrefix.FindString(l))
	lines[first] = l[:at] + string(open) + l[at:]
	l = lines[last]
	core := strings.TrimRight(l, "\r\n")
	eol := l[len(core):]
	trim := strings.TrimRight(core, " \t")
	lines[last] = trim + string(closeR) + core[len(trim):] + eol
	return strings.Join(lines, ""), true, nil
}

// markInline joins two one-line halves with the same block prefix into one
// line, mine's text then theirs', each marked. They then sit in one run of
// text with nothing between, so rejecting either leaves the other exactly.
// ok is false when the halves are not that shape: more than one line, other
// prefixes, trailing white space or a trailing backslash (a hard break), or a
// table row.
func markInline(mine, theirs string) (string, bool, error) {
	ml, tl := splitKeepLines(mine), splitKeepLines(theirs)
	if len(ml) != 1 || len(tl) != 1 {
		return "", false, nil
	}
	split := func(l string) (prefix, core, eol string, ok bool) {
		eol = rowEOL(l)
		body := strings.TrimSuffix(strings.TrimSuffix(l, "\n"), "\r")
		prefix = clashPrefix.FindString(body)
		core = body[len(prefix):]
		ok = core != "" && strings.TrimSpace(core) == core && !strings.HasSuffix(core, "\\") &&
			!strings.HasPrefix(core, "|") && !strings.ContainsFunc(l, isClashMark)
		return
	}
	mp, mc, meol, ok1 := split(ml[0])
	tp, tc, teol, ok2 := split(tl[0])
	if !ok1 || !ok2 || mp != tp {
		return "", false, nil
	}
	for _, c := range []string{mc, tc} {
		if strings.HasPrefix(c, "```") || strings.HasPrefix(c, "~~~") || clashRule.MatchString(c) {
			return "", false, nil
		}
	}
	eol := meol
	if eol == "" {
		eol = teol
	}
	return mp + string(markMineOpen) + mc + string(markMineClose) +
		string(markTheirsOpen) + tc + string(markTheirsEnd) + eol, true, nil
}

// hasBlankLine reports whether a blank line separates two non-blank lines of
// text.
func hasBlankLine(text string) bool {
	seen, gap := false, false
	for _, l := range splitKeepLines(text) {
		switch {
		case strings.TrimSpace(l) == "":
			gap = seen
		case gap:
			return true
		default:
			seen = true
		}
	}
	return false
}
