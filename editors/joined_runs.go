package editors

import "strings"

// The parser divides text where the reader sees no seam: an escape or a
// character reference is a run of its own (see spelledAttr), so "a-b" is three
// runs when it is written "a\-b", and "Go to" is two. What goes by characters or
// words, the caret, a double-click, the find bar and the word count, takes such
// runs together.

// joinedRuns reports whether text runs a and b, side by side in one block, look
// the same and so read as one text.
func joinedRuns(a, b Node) bool {
	ra, ok := a.(*TextRunNode)
	if !ok {
		return false
	}
	rb, ok := b.(*TextRunNode)
	return ok && sameTextLook(ra, rb) && suggestKind(ra) == suggestKind(rb)
}

// joinedText is the text of runs that read as one.
type joinedText struct {
	runs []Node
	text []rune
}

// joinedTexts divides what is under n into the texts a reader sees, in order. A
// leaf that is joined to nothing is a text of its own.
func joinedTexts(n Node) []joinedText {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		return []joinedText{{runs: []Node{n}, text: []rune(n.Text())}}
	}
	var out []joinedText
	var before Node
	for _, c := range n.Children() {
		if before != nil && joinedRuns(before, c) {
			t := &out[len(out)-1]
			t.runs = append(t.runs, c)
			t.text = append(t.text, []rune(c.Text())...)
		} else {
			out = append(out, joinedTexts(c)...)
		}
		before = c
	}
	return out
}

// joinedTextAt is the text a position is in, and the position's place in it.
func joinedTextAt(doc Node, p Position) (joinedText, int, bool) {
	block := BlockOf(doc, p.NodeID)
	if block == nil {
		return joinedText{}, 0, false
	}
	for _, t := range joinedTexts(block) {
		at := 0
		for _, run := range t.runs {
			if run.NodeID() == p.NodeID {
				return t, at + min(max(p.Offset, 0), run.RuneCount()), true
			}
			at += run.RuneCount()
		}
	}
	return joinedText{}, 0, false
}

// span is the range of the runes from a to b, a before b: it starts in the run
// that holds rune a and ends in the one that holds the last rune before b.
func (t joinedText) span(a, b int) Range {
	var r Range
	at := 0
	for _, run := range t.runs {
		n := run.RuneCount()
		if r.Anchor.IsZero() && a < at+n {
			r.Anchor = Position{NodeID: run.NodeID(), Offset: a - at}
		}
		if b > at && b <= at+n {
			r.Focus = Position{NodeID: run.NodeID(), Offset: b - at}
		}
		at += n
	}
	return r
}

// joinedNeighbor reports whether next, the leaf after or before leaf, reads as
// one text with it, so that no caret position lies between them.
func joinedNeighbor(doc, leaf, next Node) bool {
	if !joinedRuns(leaf, next) {
		return false
	}
	a, i := FindParent(doc, leaf.NodeID())
	b, j := FindParent(doc, next.NodeID())
	return a != nil && a == b && (i-j == 1 || j-i == 1) // no line break between
}

// plainFragment is the text of a copied fragment that has nothing markdown
// would need a spelling for: one paragraph of unmarked text. It is copied as it
// shows, for a mail or a search field has no use for the escapes in "1\. a\_b".
func plainFragment(frag Node) (string, bool) {
	blocks := frag.Children()
	if len(blocks) != 1 || blocks[0].Attr("headerLevel") != nil {
		return "", false
	}
	if code, ok := blocks[0].(*CodeBlockNode); ok {
		return code.CodeText(), true
	}
	var b strings.Builder
	spelled := false
	for _, leaf := range blocks[0].Children() {
		run, ok := leaf.(*TextRunNode)
		if !ok || isCodeRun(run) || leafMarks(run) != 0 || run.Attr("linkURL") != nil {
			return "", false
		}
		spelled = spelled || run.Attr(spelledAttr) != nil
		b.WriteString(run.Text())
	}
	return b.String(), spelled
}

// lastCopied is the markdown source an editor of this program put on the
// clipboard last. The escapes in it are spellings and are read when it is
// pasted; in text from elsewhere a backslash is a backslash.
var lastCopied string

// readCopied is a line of source an editor copied, with its escapes and
// character references read. Code keeps its backslashes.
func readCopied(line string) string {
	var b strings.Builder
	read := func(text string) {
		for _, p := range readSpellings(text) {
			b.WriteString(p.shown)
		}
	}
	for {
		i := unescapedTick(line)
		if i < 0 {
			read(line)
			break
		}
		read(line[:i])
		n := len(line[i:]) - len(strings.TrimLeft(line[i:], "`"))
		end := i + n
		if j := closingTicks(line[end:], n); j >= 0 {
			end += j
		}
		b.WriteString(line[i:end])
		line = line[end:]
	}
	return b.String()
}

// unescapedTick is the index of the first backtick no backslash escapes, or -1.
func unescapedTick(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '`':
			return i
		}
	}
	return -1
}

// closingTicks is the index just past the run of exactly n backticks in s, or -1.
func closingTicks(s string, n int) int {
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := len(s[i:]) - len(strings.TrimLeft(s[i:], "`"))
		if i += run; run == n {
			return i
		}
	}
	return -1
}
