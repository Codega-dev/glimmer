package editors

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// The text review anchors are computed against, and how an anchor finds its
// place in it again.
//
// The text is the stripped document's (see StripReview) as a save and a
// reload would leave it: white space at the edge of a paragraph or beside a
// hard break is not in it, and neither are hard breaks at a paragraph's end,
// because markdown does not keep them. Blocks with no text are not counted. A live tree full of
// pending suggestions and the tree parsed from its saved text therefore give
// the same blocks, text and offsets.

// textCell is one rune of a block's text and the leaf rune it came from.
type textCell struct {
	r    rune
	leaf int // index into textBlock.leaves
	off  int
}

// textPoint is an insertion waiting between two cells of a block.
type textPoint struct {
	leaf   int        // index of the pending leaf
	at     int        // cells before it
	before []lostRune // white space lost just ahead of it
	after  []lostRune // white space lost just behind it
}

// lostRune is a rune a reload drops: white space, or a hard break.
type lostRune struct {
	r   rune
	brk bool
}

// textBlock is one block of the text.
type textBlock struct {
	node   Node
	leaves []Node
	cells  []textCell
	text   []rune
	fold   string // text with every run of white space as one space
	own    string // content hash
	above  string // hash of every block before this one
	below  string // hash of every block after it
	points []textPoint
}

// newBlock is a paragraph only pending insertions filled. It is not in the
// text.
type newBlock struct {
	node   Node
	leaves []Node
}

type reviewText struct {
	doc    Node
	blocks []*textBlock
	fresh  []newBlock
	byNode map[string]int // node id of a block or one of its leaves → block

	spelled *reviewText // see asSpelled
}

func reviewHash(parts ...string) string {
	h := fnv.New64a()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	return fmt.Sprintf("%016x", h.Sum64())[:10]
}

// readReviewText lays out doc's text.
func readReviewText(doc Node) *reviewText { return layReviewText(doc, runRunes) }

// asSpelled is the text with each escape and character reference as the source
// spells it, or nil when there is none. That is what the text was before a run
// held what the reader sees (source_spelling.go), so it is what anchors written
// then quote, count in and hash.
func (t *reviewText) asSpelled() *reviewText {
	if t.spelled == nil {
		for _, l := range LeavesInOrder(t.doc) {
			if source, _ := l.Attr(spelledAttr).(string); source != "" {
				t.spelled = layReviewText(t.doc, spelledRunes)
				break
			}
		}
	}
	return t.spelled
}

// placedRune is one rune of a leaf's text for a review, and the rune of the
// leaf it stands for.
type placedRune struct {
	r   rune
	off int
}

func runRunes(leaf Node) []placedRune {
	var out []placedRune
	for i, r := range []rune(leaf.Text()) {
		out = append(out, placedRune{r, i})
	}
	return out
}

func spelledRunes(leaf Node) []placedRune {
	if !isTextRun(leaf) {
		return runRunes(leaf)
	}
	var out []placedRune
	off := 0
	for _, p := range spelledPieces(leaf) {
		shown := []rune(p.shown)
		if p.source == "" {
			for i, r := range shown {
				out = append(out, placedRune{r, off + i})
			}
		} else {
			for _, r := range p.source {
				out = append(out, placedRune{r, off})
			}
		}
		off += len(shown)
	}
	return out
}

// here is a place in from, another layout of the same document, in t. A place
// that starts or ends inside a spelling takes in what it stands for.
func (t *reviewText) here(from *reviewText, s span) (span, bool) {
	was := from.blocks[s.block]
	bi, ok := t.byNode[was.node.NodeID()]
	if !ok {
		return span{}, false
	}
	cells := t.blocks[bi].cells
	upTo := func(at textCell, with bool) int {
		n := 0
		for n < len(cells) && (cells[n].leaf < at.leaf || cells[n].leaf == at.leaf && (cells[n].off < at.off || with && cells[n].off == at.off)) {
			n++
		}
		return n
	}
	out := span{bi, len(cells), len(cells)}
	if s.from < len(was.cells) {
		out.from = upTo(was.cells[s.from], false)
	}
	if s.to > s.from {
		out.to = upTo(was.cells[s.to-1], true)
	} else {
		out.to = out.from
	}
	return out, true
}

func layReviewText(doc Node, runesOf func(leaf Node) []placedRune) *reviewText {
	t := &reviewText{doc: doc, byNode: map[string]int{}}
	walkNodes(doc, func(n Node) bool {
		if n == doc || n.IsLeaf() {
			return true
		}
		if len(n.Children()) > 0 && !holdsLeaves(n) {
			return true
		}
		if pendingOnly(n) {
			t.fresh = append(t.fresh, newBlock{node: n, leaves: n.Children()})
			return false
		}
		b := layTextBlock(n, runesOf)
		if b == nil {
			return false
		}
		t.byNode[n.NodeID()] = len(t.blocks)
		for _, l := range b.leaves {
			t.byNode[l.NodeID()] = len(t.blocks)
		}
		t.blocks = append(t.blocks, b)
		return false
	})
	above := ""
	for _, b := range t.blocks {
		b.above = above
		above = reviewHash(above, b.own)
	}
	below := ""
	for i := len(t.blocks) - 1; i >= 0; i-- {
		t.blocks[i].below = below
		below = reviewHash(t.blocks[i].own, below)
	}
	return t
}

// layTextBlock lays out one block, or returns nil when a save would not keep
// it.
func layTextBlock(n Node, runesOf func(leaf Node) []placedRune) *textBlock {
	b := &textBlock{node: n, leaves: n.Children()}
	_, code := n.(*CodeBlockNode)
	if len(b.leaves) == 0 && !code {
		if _, ok := n.(*ThematicBreakNode); !ok {
			return nil
		}
		b.own = reviewHash("rule")
		return b
	}

	type rawCell struct {
		textCell
		solid bool
		brk   bool
		wrap  bool // a newline inside a run, which a save makes a line wrap
		lead  bool // lost ahead of the line's text
		lost  bool // lost after it
	}
	type rawPoint struct{ leaf, at int }
	var raw []rawCell
	var pts []rawPoint
	content := &strings.Builder{}
	for i, l := range b.leaves {
		if !code && suggestKind(l) == suggestIns {
			if l.Text() != "" {
				pts = append(pts, rawPoint{leaf: i, at: len(raw)})
			}
			continue
		}
		isCode, _ := l.Attr("code").(bool)
		solid := code || isCode || (!isTextRun(l) && !isHardBreak(l))
		if eb, ok := l.(*EmbedNode); ok {
			var src strings.Builder
			if isMarkableEmbed(eb) {
				// Without the marks around it, which are formatting.
				src.WriteString(markableEmbedText(eb))
			} else {
				serializeInlineLeaves([]Node{eb}, &src, &inlineState{tickCounts: map[int]int{}})
			}
			content.WriteString(strings.TrimSpace(foldSpace(src.String())))
			content.WriteByte(0)
		}
		for _, p := range runesOf(l) {
			r := p.r
			wrap := r == '\n' && !solid && !isHardBreak(l)
			if wrap {
				r = ' '
			}
			raw = append(raw, rawCell{
				textCell: textCell{r: r, leaf: i, off: p.off},
				solid:    solid || !isQuoteSpace(r),
				brk:      isHardBreak(l),
				wrap:     wrap,
			})
		}
	}

	// Mark what a reload drops: space at both ends and around each hard break,
	// and the breaks after the last of the text.
	if !code {
		last := -1
		for i := range raw {
			if raw[i].solid {
				last = i
			}
		}
		for i := last + 1; i < len(raw); i++ {
			raw[i].lost = true
		}
		lineStart := true
		for i := 0; i <= last; i++ {
			switch {
			case raw[i].brk || raw[i].wrap && !lineStart:
				for j := i - 1; j >= 0 && !raw[j].solid && !raw[j].brk && !raw[j].wrap && !raw[j].lead; j-- {
					raw[j].lost = true
				}
				lineStart = true
			case raw[i].solid:
				lineStart = false
			case lineStart:
				raw[i].lead = true
			}
		}
	}

	// kept[i] is how many cells survive before raw offset i.
	kept := make([]int, len(raw)+1)
	for i, c := range raw {
		kept[i+1] = kept[i]
		if !c.lead && !c.lost {
			b.cells = append(b.cells, c.textCell)
			b.text = append(b.text, c.r)
			kept[i+1]++
		}
	}
	// An insertion takes the lost space beside it along, so "a " plus a
	// pending "b" does not come back as "ab".
	for i, p := range pts {
		tp := textPoint{leaf: p.leaf, at: kept[p.at]}
		lo := 0
		if i > 0 {
			lo = pts[i-1].at
		}
		j := p.at
		for j > lo && raw[j-1].lost {
			j--
		}
		for ; j < p.at; j++ {
			tp.before = append(tp.before, lostRune{raw[j].r, raw[j].brk})
		}
		hi := len(raw)
		if i+1 < len(pts) {
			hi = pts[i+1].at
		}
		for j := p.at; j < hi && raw[j].lead; j++ {
			tp.after = append(tp.after, lostRune{raw[j].r, raw[j].brk})
		}
		b.points = append(b.points, tp)
	}
	if len(b.cells) == 0 && !code {
		return nil
	}
	b.fold = foldSpace(string(b.text))
	kind := "text"
	if code {
		kind = "code"
	}
	b.own = reviewHash(kind, b.fold, content.String())
	return b
}

// foldSpace writes every run of white space as one space.
func foldSpace(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if isQuoteSpace(r) {
			if !space {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// blockHint is what ReviewAnchor.Block holds. Node ids do not survive a
// reload, so a block is named by its content: the hash of its own text, and
// the hashes of all the text above and all the text below it, which tell
// repeats of one text apart. at is the offset in the block. The flags record
// what was unique in the document when the anchor was written, because a text
// that was ambiguous then proves nothing by being unique now:
//
//	b  the block's own text
//	u  before+quote+after
//	l  before+quote
//	r  quote+after
//
// and U, L and R the same within the block, when not in the whole document.
// index is for people reading the file; nothing uses it.
type blockHint struct {
	index             int
	at                int
	own, above, below string
	flags             string
}

const docHint = "doc"

func (h blockHint) String() string {
	return fmt.Sprintf("b%d+%d:%s:%s:%s:%s", h.index, h.at, h.own, h.above, h.below, h.flags)
}

// parseBlockHint reads a hint; ok is false for a string of any other form,
// which is no hint at all.
func parseBlockHint(s string) (h blockHint, ok bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 5 {
		return h, false
	}
	if n, err := fmt.Sscanf(parts[0], "b%d+%d", &h.index, &h.at); err != nil || n != 2 || h.at < 0 {
		return h, false
	}
	h.own, h.above, h.below, h.flags = parts[1], parts[2], parts[3], parts[4]
	return h, h.own != ""
}

func (h blockHint) has(flag string) bool { return strings.Contains(h.flags, flag) }

// hasIn is has for what was unique in the block, whatever the rest held.
func (h blockHint) hasIn(flag string) bool { return h.has(flag) || h.has(strings.ToUpper(flag)) }

// anchorAt writes the anchor for the cells [from,to) of block bi.
func (t *reviewText) anchorAt(bi, from, to int) ReviewAnchor {
	b := t.blocks[bi]
	a := ReviewAnchor{
		Before: cutBefore(b.text, from),
		Quote:  string(b.text[from:to]),
		After:  cutAfter(b.text, to),
	}
	h := blockHint{index: bi, at: from, own: b.own, above: b.above, below: b.below}
	if len(t.sameBlocks(b.own)) == 1 {
		h.flags += "b"
	}
	for _, c := range []struct{ flag, needle string }{
		{"u", a.Before + a.Quote + a.After}, {"l", a.Before + a.Quote}, {"r", a.Quote + a.After},
	} {
		switch {
		case c.needle == "":
		case len(t.find(c.needle, 2)) == 1:
			h.flags += c.flag
		case len(b.find(bi, c.needle, 2)) == 1:
			h.flags += strings.ToUpper(c.flag)
		}
	}
	a.Block = h.String()
	return a
}

// anchorBlock writes a quoteless anchor for all of block bi.
func (t *reviewText) anchorBlock(bi int) ReviewAnchor {
	a := t.anchorAt(bi, 0, 0)
	return ReviewAnchor{Block: a.Block}
}

func (t *reviewText) sameBlocks(own string) []int {
	var out []int
	for i, b := range t.blocks {
		if b.own == own {
			out = append(out, i)
		}
	}
	return out
}

// span is a found place: cells [from,to) of a block.
type span struct{ block, from, to int }

// find returns up to limit places where needle occurs, overlapping ones too.
func (t *reviewText) find(needle string, limit int) []span {
	var out []span
	for i := range t.blocks {
		out = append(out, t.blocks[i].find(i, needle, limit-len(out))...)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (b *textBlock) find(bi int, needle string, limit int) []span {
	return findRunes(b.text, needle, bi, limit, false)
}

// findFolded is find with any run of white space matching any other.
func (t *reviewText) findFolded(needle string, limit int) []span {
	folded := foldSpace(needle)
	var out []span
	for i, b := range t.blocks {
		if !strings.Contains(b.fold, folded) {
			continue
		}
		out = append(out, findRunes(b.text, folded, i, limit-len(out), true)...)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// findRunes finds needle in text. With fold set, a space in needle takes in a
// whole run of white space.
func findRunes(text []rune, needle string, bi, limit int, fold bool) []span {
	n := []rune(needle)
	var out []span
	if len(n) == 0 || (!fold && !strings.Contains(string(text), needle)) {
		return nil
	}
	for i := 0; i < len(text) && len(out) < limit; i++ {
		if fold && i > 0 && isQuoteSpace(text[i]) && isQuoteSpace(text[i-1]) {
			continue
		}
		if end, ok := matchRunes(text, i, n, fold); ok {
			out = append(out, span{bi, i, end})
		}
	}
	return out
}

func matchRunes(text []rune, at int, needle []rune, fold bool) (int, bool) {
	for _, r := range needle {
		if at >= len(text) {
			return 0, false
		}
		if fold && r == ' ' {
			if !isQuoteSpace(text[at]) {
				return 0, false
			}
			for at < len(text) && isQuoteSpace(text[at]) {
				at++
			}
			continue
		}
		if text[at] != r {
			return 0, false
		}
		at++
	}
	return at, true
}

// How many characters that are not white space one side's context and the quote
// must have together before they can place an anchor without the other side: in
// a block already known to be the right one, and in the whole document.
const (
	minOneSidedBlock = 8
	minOneSidedDoc   = 16
)

// locate finds an anchor's place. The rules, first to answer wins; each needs
// exactly one candidate, and none picks among equals:
//
//  1. The block the hint names, when its text is unchanged: the one block with
//     that text, or among repeats the one with the same text all above or all
//     below. The offset is checked against the quotes.
//  2. Within the only block of the document that changed (all above and all
//     below it are as they were), one match of the quotes, or of one side's
//     context with the quote.
//  3. In the whole document, one match of before+quote+after: as written, then
//     with white space folded.
//  4. In the whole document, one match of before+quote or of quote+after, when
//     that was unique before too and is long enough to mean something.
//
// Rules 3 and 4 do not apply when the text they rest on had been repeated in
// the document when the anchor was written: being unique now only means the
// other copy, perhaps the right one, is gone.
//
// An anchor that finds no place so is tried on the text as it is spelled.
func (t *reviewText) locate(a ReviewAnchor) (span, bool) {
	if s, ok := t.locateHere(a); ok {
		return s, true
	}
	if old := t.asSpelled(); old != nil {
		if s, ok := old.locateHere(a); ok {
			return t.here(old, s)
		}
	}
	return span{}, false
}

func (t *reviewText) locateHere(a ReviewAnchor) (span, bool) {
	h, hinted := parseBlockHint(a.Block)
	quoted := a.Before+a.Quote+a.After != ""
	if hinted {
		if bi, ok := t.hintedBlock(h); ok {
			if !quoted {
				return span{bi, 0, len(t.blocks[bi].cells)}, true
			}
			if s, ok := t.checkAt(bi, h.at, a); ok {
				return s, true
			}
			if s, ok := t.locateIn(bi, a, h); ok {
				return s, true
			}
		}
		if bi, ok := t.changedBlock(h); ok {
			if !quoted {
				return span{bi, 0, len(t.blocks[bi].cells)}, true
			}
			if s, ok := t.locateIn(bi, a, h); ok {
				return s, true
			}
		}
	}
	if !quoted {
		return span{}, false
	}
	if !hinted || h.has("u") {
		full := a.Before + a.Quote + a.After
		for _, find := range []func(string, int) []span{t.find, t.findFolded} {
			switch m := find(full, 2); len(m) {
			case 0:
			case 1:
				return t.quoteIn(m[0], a)
			default:
				return span{}, false
			}
		}
	}
	if !hinted {
		return span{}, false
	}
	return t.oneSided(a, h.has("l"), h.has("r"), minOneSidedDoc, func(needle string) []span { return t.findFolded(needle, 2) })
}

// locateBlock is locate for an anchor that only names its block.
func (t *reviewText) locateBlock(a ReviewAnchor) (int, bool) {
	if bi, ok := t.namedBlock(a); ok {
		return bi, true
	}
	if old := t.asSpelled(); old != nil {
		if bi, ok := old.namedBlock(a); ok {
			bi, ok = t.byNode[old.blocks[bi].node.NodeID()]
			return bi, ok
		}
	}
	s, ok := t.locate(a)
	return s.block, ok
}

// namedBlock is the block an anchor's hint names or leaves over.
func (t *reviewText) namedBlock(a ReviewAnchor) (int, bool) {
	h, ok := parseBlockHint(a.Block)
	if !ok {
		return 0, false
	}
	if bi, ok := t.hintedBlock(h); ok {
		return bi, true
	}
	return t.changedBlock(h)
}

// hintedBlock is the block whose text the hint names.
func (t *reviewText) hintedBlock(h blockHint) (int, bool) {
	same := t.sameBlocks(h.own)
	if len(same) == 1 && h.has("b") {
		return same[0], true
	}
	found, n := 0, 0
	for _, i := range same {
		if t.blocks[i].above == h.above || t.blocks[i].below == h.below {
			found = i
			n++
		}
	}
	return found, n == 1
}

// changedBlock is the one block of the document that differs from when the
// hint was written.
func (t *reviewText) changedBlock(h blockHint) (int, bool) {
	for i, b := range t.blocks {
		if b.above == h.above && b.below == h.below {
			return i, true
		}
	}
	return 0, false
}

// checkAt accepts the hint's own offset when the quotes are there.
func (t *reviewText) checkAt(bi, at int, a ReviewAnchor) (span, bool) {
	b := t.blocks[bi]
	before, quote, after := []rune(a.Before), []rune(a.Quote), []rune(a.After)
	from := at - len(before)
	if from < 0 {
		return span{}, false
	}
	end, ok := matchRunes(b.text, from, append(append(before, quote...), after...), false)
	if !ok {
		return span{}, false
	}
	return span{bi, at, end - len(after)}, true
}

// locateIn finds the quotes inside one block.
func (t *reviewText) locateIn(bi int, a ReviewAnchor, h blockHint) (span, bool) {
	b := t.blocks[bi]
	folded := func(needle string) []span { return findRunes(b.text, foldSpace(needle), bi, 2, true) }
	if h.hasIn("u") {
		full := a.Before + a.Quote + a.After
		m := b.find(bi, full, 2)
		if len(m) == 0 {
			m = folded(full)
		}
		if len(m) > 0 {
			if len(m) > 1 {
				return span{}, false
			}
			return t.quoteIn(m[0], a)
		}
	}
	return t.oneSided(a, h.hasIn("l"), h.hasIn("r"), minOneSidedBlock, folded)
}

// oneSided places an anchor by the context on one side. When both sides match,
// they must agree.
func (t *reviewText) oneSided(a ReviewAnchor, left, right bool, least int, find func(string) []span) (span, bool) {
	var got []span
	try := func(ok bool, part ReviewAnchor, side string) {
		solid := strings.Join(strings.Fields(part.Before+part.Quote+part.After), "")
		if !ok || strings.TrimSpace(side) == "" || len([]rune(solid)) < least {
			return
		}
		m := find(part.Before + part.Quote + part.After)
		if len(m) != 1 {
			return
		}
		if s, ok := t.quoteIn(m[0], part); ok {
			got = append(got, s)
		}
	}
	try(left, ReviewAnchor{Before: a.Before, Quote: a.Quote}, a.Before)
	try(right, ReviewAnchor{Quote: a.Quote, After: a.After}, a.After)
	if len(got) == 0 || (len(got) == 2 && got[0] != got[1]) {
		return span{}, false
	}
	return got[0], true
}

// quoteIn narrows a match of before+quote+after to the quote.
func (t *reviewText) quoteIn(m span, a ReviewAnchor) (span, bool) {
	text := t.blocks[m.block].text
	from, to := m.from, m.to
	if string(text[from:to]) == a.Before+a.Quote+a.After {
		from += len([]rune(a.Before))
		return span{m.block, from, from + len([]rune(a.Quote))}, true
	}
	if a.Before != "" {
		end, ok := matchFolded(text, m.from, a.Before)
		if !ok {
			return span{}, false
		}
		from = end
	}
	if a.After == "" {
		return span{m.block, from, to}, from <= to
	}
	if a.Quote == "" {
		return span{m.block, from, from}, true
	}
	end, ok := matchFolded(text, from, a.Quote)
	return span{m.block, from, end}, ok
}

func matchFolded(text []rune, at int, needle string) (int, bool) {
	return matchRunes(text, at, []rune(foldSpace(needle)), true)
}
