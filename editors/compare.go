package editors

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// ComparisonOptions says how much of two versions a comparison shows.
type ComparisonOptions struct {
	// ChangesOnly leaves out the blocks that did not change, but for the ones
	// beside a change and the heading it is under. A mark stands for each
	// stretch left out. The zero value shows the whole document.
	ChangesOnly bool
}

// ShowComparison replaces the editor's document with one made of two versions of
// it, sources in the editor's flavor: the text of now, with what only now has
// marked as inserted, and what only was has put in ahead of that, marked as
// deleted. changes counts the places where they differ. The editor becomes
// read-only; Reload and SetEditable make it an ordinary one again.
//
// Blocks that say much the same are compared word by word, list by item, table
// by row and code by line; any other block is shown whole, once for each
// version. What cannot be marked in its text, such as a picture, stands beside
// a bar with a sign.
//
// What it shows is no version of the document: use an editor of its own, whose
// Source is never saved and which nobody else edits.
//
// **Ensures:** changes is 0 when the two versions show the same.
func (e *Editor) ShowComparison(was, now string, o ComparisonOptions) (changes int) {
	doc, changes := compare(e.Flavor, e.Flavor.Parse(was), e.Flavor.Parse(now), o)
	for _, l := range LeavesInOrder(doc) {
		if eb, ok := l.(*EmbedNode); ok {
			if t, ok := eb.Renderer.(*tableEmbedRenderer); ok {
				t.table.SetAccess(core.AccessRead)
			}
		}
	}
	e.SetEditable(false)
	e.load(doc)
	return changes
}

// compare is the document ShowComparison shows. It shares the renderers of
// embeds with was and now, which are of no other use after it.
func compare(flavor Flavor, was, now Node, o ComparisonOptions) (doc *DocNode, changes int) {
	c := &comparer{}
	c.cells, _ = flavor.(cellFlavor)
	doc = NewDocNode()
	kids, changed := c.blocks(was.Children(), now.Children())
	if o.ChangesOnly {
		kids = onlyChanges(kids, changed)
	}
	if m := c.meta(MetaOf(was), MetaOf(now)); m != nil {
		kids = slices.Insert(kids, 0, m)
	}
	if len(kids) == 0 {
		kids = []Node{NewParagraphNode()}
		kids[0].(*ParagraphNode).AppendChild(NewTextRunNode(""))
	}
	doc.SetChildren(kids)
	return doc, c.changes
}

// changeAttr is a leaf's side of a comparison, suggestIns or suggestDel. It is
// apart from suggestAttr because nobody proposed it: it has no author, and
// nothing to accept.
const changeAttr = "change"

// changeKind is how a leaf is drawn: as inserted, as deleted, or "" as itself.
func changeKind(leaf Node) string {
	if k, _ := leaf.Attr(changeAttr).(string); k != "" {
		return k
	}
	return suggestKind(leaf)
}

type comparer struct {
	cells   cellFlavor
	changes int
}

// blocks compares two runs of sibling blocks. changed tells of each result
// whether it differs.
func (c *comparer) blocks(was, now []Node) (out []Node, changed []bool) {
	add := func(n Node, differs bool) { out, changed = append(out, n), append(changed, differs) }
	same := func(to int) {
		for _, n := range now[to:] {
			add(n.CloneFresh(), false)
		}
	}
	at := 0 // of now
	for _, ed := range diffLines(blockKeys(was), blockKeys(now)) {
		for ; at < ed.bStart; at++ {
			add(now[at].CloneFresh(), false)
		}
		from := ed.start
		alone := func(i, j int) {
			any := false
			for ; from < i; from++ {
				if !blankBlock(was[from]) {
					any = true
					add(c.whole(was[from], suggestDel), true)
				}
			}
			for ; at < j; at++ {
				differs := !blankBlock(now[at])
				any = any || differs
				add(c.whole(now[at], suggestIns), differs)
			}
			if any {
				c.changes++
			}
		}
		a, b := was[ed.start:ed.end], now[ed.bStart:ed.bEnd]
		for i, j := range pairs(bagsOf(a), bagsOf(b), func(i, j int) bool { return versions(a[i], b[j]) }) {
			alone(ed.start+i, ed.bStart+j)
			add(c.both(was[from], now[at]), true)
			from, at = from+1, at+1
		}
		alone(ed.end, ed.bEnd)
	}
	same(at)
	return out, changed
}

// blankBlock reports whether a block is a paragraph with nothing to see.
func blankBlock(n Node) bool {
	_, ok := n.(*ParagraphNode)
	return ok && strings.TrimSpace(blockSourceText(n)) == ""
}

// blockKeys is a string for each block that only an equal one has.
func blockKeys(blocks []Node) []string {
	var write func(b *strings.Builder, n Node)
	write = func(b *strings.Builder, n Node) {
		b.WriteString(nodeFrame(n))
		if n.IsLeaf() || len(n.Children()) == 0 {
			b.WriteString("\x01" + n.Text())
		}
		b.WriteByte(2)
		for _, k := range n.Children() {
			write(b, k)
		}
		b.WriteByte(3)
	}
	out := make([]string, len(blocks))
	for i, n := range blocks {
		var b strings.Builder
		write(&b, n)
		out[i] = b.String()
	}
	return out
}

// pairReach is how many blocks of the new version are looked through for the one
// a block of the old version has become.
const pairReach = 60

// pairs yields, in order, the places of blocks that are versions of each other: may
// allows it, and their words are much the same.
func pairs(was, now []wordBag, may func(i, j int) bool) func(yield func(i, j int) bool) {
	return func(yield func(i, j int) bool) {
		at := 0
		for i, bag := range was {
			for j := at; j < min(len(now), at+pairReach); j++ {
				if may(i, j) && bag.like(now[j]) {
					if !yield(i, j) {
						return
					}
					at = j + 1
					break
				}
			}
		}
	}
}

func bagsOf(blocks []Node) []wordBag {
	out := make([]wordBag, len(blocks))
	for i, n := range blocks {
		out[i] = bagOf(n)
	}
	return out
}

// versions reports whether two blocks are of one kind, so that one can be shown
// as a change of the other.
func versions(a, b Node) bool {
	ta, tb := tableEmbedOf(a), tableEmbedOf(b)
	if ta == nil || tb == nil {
		return ta == tb && nodeFrame(a) == nodeFrame(b)
	}
	ga, gb := gridOf(a), gridOf(b)
	return slices.Equal(ga.headers, gb.headers) && slices.Equal(ga.aligns, gb.aligns)
}

func gridOf(table Node) gridSnapshot {
	attr, _ := table.Children()[0].Attr(tableGridAttr).(map[string]any)
	return decodeGrid(attr)
}

// wordBag counts the words of a block. A leaf that is no text counts as one.
type wordBag struct {
	words map[string]int
	size  int
}

func (b *wordBag) add(word string) {
	b.words[word]++
	b.size++
}

func (b *wordBag) addText(s string) {
	for _, w := range splitWords(s) {
		if strings.TrimSpace(w) != "" {
			b.add(w)
		}
	}
}

func bagOf(n Node) wordBag {
	b := wordBag{words: map[string]int{}}
	if tableEmbedOf(n) != nil {
		for _, row := range gridOf(n).rows {
			for _, cell := range row {
				b.addText(cell.md)
			}
		}
		return b
	}
	for _, l := range LeavesInOrder(n) {
		if isTextRun(l) {
			b.addText(l.Text())
		} else if !isHardBreak(l) {
			b.add(nodeFrame(l))
		}
	}
	return b
}

// like reports whether the smaller of the two is at least half in the other.
func (b wordBag) like(o wordBag) bool {
	kept := 0
	for w, n := range b.words {
		kept += min(n, o.words[w])
	}
	return kept > 0 && 2*kept >= min(b.size, o.size)
}

// splitWords cuts s into words, stretches of space, and single other characters.
// A character of a script without spaces between words is one by itself. An
// apostrophe between two letters is part of the word: "don't" is one.
//
// **Ensures:** the parts joined are s.
func splitWords(s string) []string {
	const word, space, other = 1, 2, 3
	class := func(r rune) int {
		switch {
		case unicode.IsSpace(r):
			return space
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer):
			return other
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r):
			return word
		}
		return other
	}
	var out []string
	from, last := 0, 0
	for i, r := range s {
		k := class(r)
		if (r == '\'' || r == '’') && last == word {
			if next, _ := utf8.DecodeRuneInString(s[i+utf8.RuneLen(r):]); class(next) == word {
				k = word
			}
		}
		if i > 0 && (k != last || k == other) {
			out = append(out, s[from:i])
			from = i
		}
		last = k
	}
	if from < len(s) {
		out = append(out, s[from:])
	}
	return out
}

// both is one block for two versions of it.
func (c *comparer) both(was, now Node) Node {
	switch now := now.(type) {
	case *CodeBlockNode:
		return c.code(was.(*CodeBlockNode).CodeText(), now.CodeText(), now.Info())
	case *ParagraphNode:
		if tableEmbedOf(now) != nil {
			return c.table(gridOf(was), gridOf(now))
		}
	}
	out := now.CloneFresh()
	set := out.(interface{ SetChildren([]Node) })
	if holdsLeaves(was) || holdsLeaves(now) {
		set.SetChildren(c.row(was.Children(), now.Children()))
		if p, ok := out.(*ParagraphNode); ok {
			EnsureHardBreakRuns(p)
		}
		return out
	}
	kids, _ := c.blocks(was.Children(), now.Children())
	set.SetChildren(kids)
	return out
}

// whole is a block that one version has alone. Text says so itself, and stays
// in its place in a list or a quote; around the rest goes a changeChrome.
func (c *comparer) whole(n Node, kind string) Node {
	if code, ok := n.(*CodeBlockNode); ok {
		return codeChange(strings.Split(code.CodeText(), "\n"), kind, code.Info())
	}
	out := n.CloneFresh()
	switch {
	case holdsLeaves(out):
		if !markLeaves(out.Children(), kind) && strings.TrimSpace(blockSourceText(out)) != "" {
			box := NewContainerNode(changeChrome{kind})
			box.AppendChild(out)
			return box
		}
	case len(out.Children()) > 0:
		kids := make([]Node, len(out.Children()))
		for i, k := range out.Children() {
			kids[i] = c.whole(k, kind)
		}
		out.(interface{ SetChildren([]Node) }).SetChildren(kids)
	default:
		box := NewContainerNode(changeChrome{kind})
		box.AppendChild(out)
		return box
	}
	return out
}

// markLeaves marks the leaves of a paragraph, and reports whether there is text
// among them to show it. Without any it marks none.
func markLeaves(leaves []Node, kind string) bool {
	if !slices.ContainsFunc(leaves, func(l Node) bool { return isTextRun(l) && strings.TrimSpace(l.Text()) != "" }) {
		return false
	}
	for _, l := range leaves {
		l.SetAttr(changeAttr, kind)
	}
	return true
}

// compareToken is a word of a run, or a leaf that is no run.
type compareToken struct {
	leaf Node
	text string
}

func (t compareToken) isSpace() bool { return isTextRun(t.leaf) && strings.TrimSpace(t.text) == "" }

func tokensOf(leaves []Node) (tokens []compareToken, keys []string) {
	for _, l := range leaves {
		if !isTextRun(l) {
			tokens, keys = append(tokens, compareToken{leaf: l}), append(keys, nodeFrame(l)+"\x00"+l.Text())
			continue
		}
		look := lookOf(l)
		for _, w := range splitWords(l.Text()) {
			tokens, keys = append(tokens, compareToken{l, w}), append(keys, w+"\x00"+look)
		}
	}
	return tokens, keys
}

// row compares the leaves of two versions of a paragraph.
func (c *comparer) row(was, now []Node) []Node {
	a, ka := tokensOf(was)
	b, kb := tokensOf(now)
	var edits []lineEdit
	for _, ed := range diffLines(ka, kb) {
		// Two changed words are one change, not two around a space.
		if n := len(edits); n > 0 && !slices.ContainsFunc(b[edits[n-1].bEnd:ed.bStart], func(t compareToken) bool { return !t.isSpace() }) {
			edits[n-1].end, edits[n-1].bEnd = ed.end, ed.bEnd
			continue
		}
		edits = append(edits, ed)
	}
	c.changes += len(edits)
	var out []Node
	put := func(tokens []compareToken, kind string) {
		for i := 0; i < len(tokens); {
			t, text := tokens[i], ""
			for ; i < len(tokens) && tokens[i].leaf == t.leaf; i++ {
				text += tokens[i].text
			}
			n := t.leaf.CloneFresh()
			if isTextRun(t.leaf) {
				n = cloneTextRunWithText(t.leaf, text)
			}
			if kind != "" {
				n.SetAttr(changeAttr, kind)
			}
			if len(out) > 0 && isCodeRun(n) && isCodeRun(out[len(out)-1]) {
				out = append(out, NewTextRunNode(" ")) // room for the ends of two chips
			}
			out = append(out, n)
		}
	}
	at := 0
	for _, ed := range edits {
		put(b[at:ed.bStart], "")
		put(a[ed.start:ed.end], suggestDel)
		put(b[ed.bStart:ed.bEnd], suggestIns)
		at = ed.bEnd
	}
	put(b[at:], "")
	if len(out) == 0 {
		out = append(out, NewTextRunNode(""))
	}
	return out
}

// table compares two tables with the same columns: by row, and a row that is a
// version of another by cell.
func (c *comparer) table(was, now gridSnapshot) Node {
	key := func(rows [][]gridCell) []string {
		out := make([]string, len(rows))
		for i, r := range rows {
			for _, cell := range r {
				out[i] += cell.md + "\x00"
			}
		}
		return out
	}
	g := gridSnapshot{headers: now.headers, aligns: now.aligns}
	changed := map[inputs.RowKey][][]Node{}
	add := func(show, was, now []gridCell) {
		if len(was)+len(now) > 0 {
			cells := make([][]Node, len(show))
			for i := range show {
				cells[i] = c.cell(cellAt(was, i), cellAt(now, i))
			}
			changed[tableRowKey(len(g.rows))] = cells
		}
		g.rows = append(g.rows, show)
	}
	at := 0
	for _, ed := range diffLines(key(was.rows), key(now.rows)) {
		for ; at < ed.bStart; at++ {
			add(now.rows[at], nil, nil)
		}
		c.changes++
		from := ed.start
		alone := func(i, j int) {
			for ; from < i; from++ {
				add(was.rows[from], was.rows[from], nil)
			}
			for ; at < j; at++ {
				add(now.rows[at], nil, now.rows[at])
			}
		}
		for i := ed.start; i < ed.end; i++ {
			bag := rowBag(was.rows[i])
			for j := at; j < min(ed.bEnd, at+pairReach); j++ {
				if bag.like(rowBag(now.rows[j])) {
					alone(i, j)
					add(now.rows[j], was.rows[i], now.rows[j])
					from, at = from+1, at+1
					break
				}
			}
		}
		alone(ed.end, ed.bEnd)
	}
	for ; at < len(now.rows); at++ {
		add(now.rows[at], nil, nil)
	}
	embed := newTableEmbedFromSnapshot(g)
	embed.Renderer.(*tableEmbedRenderer).changed = changed
	p := NewParagraphNode()
	p.AppendChild(embed)
	return p
}

func cellAt(row []gridCell, i int) string {
	if i < len(row) {
		return row[i].md
	}
	return ""
}

func rowBag(row []gridCell) wordBag {
	b := wordBag{words: map[string]int{}}
	for _, cell := range row {
		b.addText(cell.md)
	}
	return b
}

// cell is the lines of a cell for two versions of it, nil when they are equal.
func (c *comparer) cell(was, now string) []Node {
	if was == now || c.cells == nil {
		return nil
	}
	a, b := c.cells.parseCell(was), c.cells.parseCell(now)
	var out []Node
	if len(a) == 1 && len(b) == 1 {
		count := c.changes // the row is counted, whatever changed in it
		b[0].(*ParagraphNode).SetChildren(c.row(a[0].Children(), b[0].Children()))
		c.changes = count
		out = b
	} else {
		for _, side := range []struct {
			lines []Node
			kind  string
		}{{a, suggestDel}, {b, suggestIns}} {
			for _, l := range side.lines {
				for _, leaf := range l.Children() {
					leaf.SetAttr(changeAttr, side.kind)
				}
				out = append(out, l)
			}
		}
	}
	for _, l := range out {
		dressCellLine(l)
	}
	return out
}

// codeChangesAttr is the kind of change of each line of a code block that shows
// a comparison, a []string. Each line starts with its sign, too.
const codeChangesAttr = "changes"

var changeSigns = map[string]string{"": "  ", suggestIns: "+ ", suggestDel: "- "}

func (c *comparer) code(was, now, info string) Node {
	a, b := strings.Split(was, "\n"), strings.Split(now, "\n")
	var lines, kinds []string
	add := func(from []string, kind string) {
		for _, l := range from {
			lines, kinds = append(lines, changeSigns[kind]+l), append(kinds, kind)
		}
	}
	at := 0
	for _, ed := range diffLines(a, b) {
		c.changes++
		add(b[at:ed.bStart], "")
		add(a[ed.start:ed.end], suggestDel)
		add(b[ed.bStart:ed.bEnd], suggestIns)
		at = ed.bEnd
	}
	add(b[at:], "")
	return newCodeChange(lines, kinds, info)
}

// codeChange is a code block that one version has alone.
func codeChange(lines []string, kind, info string) Node {
	signed, kinds := make([]string, len(lines)), make([]string, len(lines))
	for i, l := range lines {
		signed[i], kinds[i] = changeSigns[kind]+l, kind
	}
	return newCodeChange(signed, kinds, info)
}

func newCodeChange(lines, kinds []string, info string) Node {
	n := NewCodeBlockNode(strings.Join(lines, "\n"), info)
	n.SetAttr(codeChangesAttr, kinds)
	return n
}

// meta compares two metadata blocks: the lines that differ, nil when none do.
func (c *comparer) meta(was, now *Meta) Node {
	lines := func(m *Meta) []string {
		if m == nil {
			return nil
		}
		all := strings.Split(strings.TrimSpace(m.Block()), "\n")
		if len(all) < 2 {
			return nil
		}
		return all[1 : len(all)-1] // without its delimiters
	}
	a, b := lines(was), lines(now)
	var out, kinds []string
	for _, ed := range diffLines(a, b) {
		c.changes++
		for _, l := range a[ed.start:ed.end] {
			out, kinds = append(out, changeSigns[suggestDel]+l), append(kinds, suggestDel)
		}
		for _, l := range b[ed.bStart:ed.bEnd] {
			out, kinds = append(out, changeSigns[suggestIns]+l), append(kinds, suggestIns)
		}
	}
	if out == nil {
		return nil
	}
	return newCodeChange(out, kinds, "metadata")
}

// onlyChanges leaves out the blocks far from any change. See
// ComparisonOptions.ChangesOnly.
func onlyChanges(blocks []Node, changed []bool) []Node {
	keep := make([]bool, len(blocks))
	for i, on := range changed {
		if !on {
			continue
		}
		for j := max(0, i-1); j <= min(len(blocks)-1, i+1); j++ {
			keep[j] = true
		}
		for j := i; j >= 0; j-- {
			if kind, _ := classifyBlock(blocks[j]); kind == blockKindHeading {
				keep[j] = true
				break
			}
		}
	}
	var out []Node
	for i, b := range blocks {
		if keep[i] {
			out = append(out, b)
		} else if i == 0 || keep[i-1] {
			gap := NewContainerNode(gapChrome{})
			p := NewParagraphNode()
			p.AppendChild(NewTextRunNode(""))
			gap.AppendChild(p)
			out = append(out, gap)
		}
	}
	return out
}
