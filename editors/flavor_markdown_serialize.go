package editors

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// The two autolink forms CommonMark recognizes (CommonMark 6.5 Autolinks):
// a link whose text equals its absolute URI destination, and a link whose
// text is an email address and whose destination is mailto: plus that text.
// Only those can be written as <text> and re-parse as a link; a relative
// destination like [page](page) would turn into inline raw HTML.
var (
	absoluteURIRe   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]{1,31}:[^\x00-\x20<>]*$`)
	emailAutolinkRe = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
)

// serializeGLFM renders a DocNode tree back to GLFM markdown, the inverse
// of parseGoldmark. It is the canonical writer: its output is a fixed
// point, and the normalizations it applies are specified in
// docs/kb/glfm.md, with the round-trip tests in this package as that
// page's ground truth. It separates blocks with a
// BLANK line so a real CommonMark reader (goldmark included) re-parses
// them as distinct blocks. It handles the nested model the goldmark
// front-end produces — ListNode / ListItemNode (nested, ordered
// numbering), CodeBlockNode (fenced), ThematicBreakNode, nested
// blockquote ContainerNodes — plus the flat paragraph / heading / embed
// shapes the editor still creates directly.
//
// MarkdownFlavor.Serialize calls it.
func serializeGLFM(root Node) string {
	if root == nil {
		return ""
	}
	return serializeBlocksGLFM(root.Children())
}

// serializeGLFMLead is serializeGLFM, except that when starSafe is true a
// leading thematic break is written "***" rather than "---": a document that
// opens with "---" could be read back as front matter. A "***" break is the
// same node, so the tree is unchanged.
func serializeGLFMLead(root Node, starSafe bool) string {
	if root == nil {
		return ""
	}
	blocks := root.Children()
	if starSafe && len(blocks) > 0 {
		if _, ok := blocks[0].(*ThematicBreakNode); ok {
			rest := serializeBlocksGLFM(blocks[1:])
			if rest == "" {
				return "***"
			}
			return "***\n\n" + rest
		}
	}
	return serializeBlocksGLFM(blocks)
}

// serializeBlocksGLFM joins top-level blocks with a blank line.
func serializeBlocksGLFM(blocks []Node) string {
	return serializeBlocksSep(blocks, "\n\n")
}

// serializeBlocksSep joins blocks with sep. List items pass a single "\n"
// for tight lists (so a paragraph and its sublist stack on consecutive
// lines) and "\n\n" for loose lists.
func serializeBlocksSep(blocks []Node, sep string) string {
	parts := make([]string, 0, len(blocks))
	// Two adjacent lists of the same type need different markers, or a
	// CommonMark reader folds them into one list (and a blank line makes it
	// loose). Alternate marker and delimiter so each stays its own list.
	bullet, orderedDelim := byte('-'), byte('.')
	var lastBullet, lastOrderedDelim byte
	prevOrdered, prevList := false, false
	for _, ch := range blocks {
		if list, ok := ch.(*ListNode); ok {
			var forbid byte
			if prevList && list.Ordered() == prevOrdered {
				if list.Ordered() {
					if lastOrderedDelim == '.' {
						orderedDelim = ')'
					} else {
						orderedDelim = '.'
					}
				} else {
					bullet = nextBullet(lastBullet)
					forbid = lastBullet
				}
			} else {
				if list.Ordered() {
					orderedDelim = '.'
				} else {
					bullet = '-'
				}
			}
			prevList, prevOrdered = true, list.Ordered()
			text, chosen := serializeListGLFM(list, bullet, orderedDelim, forbid)
			lastBullet, lastOrderedDelim = chosen, orderedDelim
			parts = append(parts, text)
			continue
		}
		prevList = false
		parts = append(parts, serializeBlockGLFM(ch))
	}
	return strings.Join(parts, sep)
}

func nextBullet(b byte) byte {
	switch b {
	case '-':
		return '*'
	case '*':
		return '+'
	default:
		return '-'
	}
}

// serializeBlockGLFM renders one block (no trailing newline; the caller
// inserts blank-line separators).
func serializeBlockGLFM(block Node) string {
	switch n := block.(type) {
	case *CodeBlockNode:
		return fenceFor(n.CodeText(), n.Info())

	case *ThematicBreakNode:
		return "---"

	case *ListNode:
		text, _ := serializeListGLFM(n, '-', '.', 0)
		return text

	case *ContainerNode:
		if n.ChromeKind() == "blockquote" {
			inner := serializeBlocksGLFM(n.Children())
			return prefixBlockquote(inner)
		}
		// Unknown chrome: emit the children unprefixed rather than lose them.
		return serializeBlocksGLFM(n.Children())

	default:
		// ParagraphNode and friends: heading hashes / flat-list marker /
		// embeds / inline runs. Uses serializeParagraphGLFM so the flat
		// shapes the editor creates today (flat listType, checkbox embed,
		// table embed, image) keep serializing identically.
		var b strings.Builder
		serializeParagraphGLFM(block, &b)
		return b.String()
	}
}

// fenceFor renders a fenced code block as fence+info, code, fence. The
// fence run is one backtick longer than the longest run inside the code
// (minimum three), so a body containing ``` re-parses instead of closing
// the block early — CommonMark accepts any run length >= 3. Info may be
// empty for a bare fence.
func fenceFor(code, info string) string {
	ch := byte('`')
	if strings.Contains(info, "`") {
		ch = '~'
	}
	fence := fenceRun(code, ch, 3)
	sep := ""
	if len(info) > 0 && info[0] == ch {
		sep = " "
	}
	return fence + sep + info + "\n" + code + "\n" + fence
}

// fenceRun returns a run of ch one longer than the longest run of ch in s,
// floored at n.
func fenceRun(s string, ch byte, n int) string {
	longest, cur := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == ch {
			cur++
			if cur > longest {
				longest = cur
			}
		} else {
			cur = 0
		}
	}
	if longest+1 > n {
		n = longest + 1
	}
	return strings.Repeat(string(ch), n)
}

// codeSpanFor wraps text in a backtick run one longer than its longest
// interior run (minimum one). CommonMark strips one padding space from each
// end of a code span when the content both begins and ends with a space and
// is not all whitespace, so any content abutting the delimiters with a
// backtick or a space is padded on both sides to make that stripping a
// no-op. Whitespace-only content is left unpadded: CommonMark does not strip
// it, and padding would grow the content on every save.
func codeSpanFor(text string) string {
	fence := tickRun(text, 1)
	if text == "" {
		return fence + fence
	}
	needsPad := strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") ||
		strings.HasPrefix(text, " ") || strings.HasSuffix(text, " ")
	if needsPad && strings.TrimSpace(text) != "" {
		return fence + " " + text + " " + fence
	}
	return fence + text + fence
}

// tickRun returns a backtick run one longer than the longest run in s,
// floored at min.
func tickRun(s string, min int) string {
	longest, cur := 0, 0
	for _, r := range s {
		if r == '`' {
			cur++
			if cur > longest {
				longest = cur
			}
			continue
		}
		cur = 0
	}
	if n := longest + 1; n > min {
		return strings.Repeat("`", n)
	}
	return strings.Repeat("`", min)
}

// linkDestinationFor writes a link or image destination. A bare destination
// has no spaces or control characters and balanced parentheses; anything
// else (such as a URL carrying a lone "(") goes in the angle-bracket form,
// which may hold spaces and unbalanced parentheses. The URL is compared and
// written without source escape backslashes, then re-escaped for the angle
// form, so the canonical spelling is the same on every save.
func linkDestinationFor(url string) string {
	semantic := unescapeCellText(url)
	if semantic == "" {
		return ""
	}
	if bareLinkDestinationOK(semantic) {
		return strings.ReplaceAll(semantic, `\`, `\\`)
	}
	var b strings.Builder
	b.WriteByte('<')
	for i := 0; i < len(semantic); i++ {
		c := semantic[i]
		if c == '\\' || c == '<' || c == '>' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	b.WriteByte('>')
	return b.String()
}

func bareLinkDestinationOK(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= ' ' || c == 0x7f {
			return false
		}
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// quoteTitle writes a link or image title: always double-quoted, with a
// backslash before each " that is not already preceded by an odd run of
// backslashes. goldmark hands titles back with the source's backslash
// escapes intact, so an already-escaped quote goes back out untouched
// and a source "Ti \"q\"" round-trips byte for byte. Nothing else in
// the title changes.
func quoteTitle(title string) string {
	var sb strings.Builder
	sb.Grow(len(title) + 2)
	sb.WriteByte('"')
	escapes := 0
	for i := 0; i < len(title); i++ {
		c := title[i]
		switch c {
		case '\\':
			escapes++
		case '"':
			if escapes%2 == 0 {
				sb.WriteByte('\\')
			}
			escapes = 0
		default:
			escapes = 0
		}
		sb.WriteByte(c)
	}
	sb.WriteByte('"')
	return sb.String()
}

// serializeListGLFM renders a ListNode: each item gets a marker and its
// body hang-indented under that marker, so nested lists and multi-block
// (loose) items indent correctly. Tight lists pack items on consecutive
// lines; loose lists separate them with a blank line.
func serializeListGLFM(list *ListNode, bullet, orderedDelim, forbid byte) (string, byte) {
	items := list.Children()
	sep := "\n"
	if !list.Tight() {
		sep = "\n\n"
	}
	bodies := make([]string, len(items))
	for i, it := range items {
		// An item's own blocks (paragraph + nested sublist, or multiple
		// paragraphs in a loose item) join with the same separator as the
		// list's items — single newline when tight.
		bodies[i] = serializeBlocksSep(it.Children(), sep)
		if li, ok := it.(*ListItemNode); ok && li.Task() == "" {
			bodies[i] = escapeTaskBoxStart(bodies[i])
		}
	}
	if !list.Ordered() {
		bullet = chooseBulletMarker(list, items, bodies, bullet, orderedDelim, forbid)
	}
	parts := make([]string, 0, len(items))
	for i, it := range items {
		marker := listMarkerGLFM(list, i, it, bullet, orderedDelim)
		parts = append(parts, hangIndent(marker, bodies[i]))
	}
	return fixNestedListBreaks(strings.Join(parts, sep)), bullet
}

// escapeTaskBoxStart keeps an ordinary list item's literal "[ ]" / "[x]"
// text from being read as a GFM task checkbox on the next parse.
func escapeTaskBoxStart(body string) string {
	if len(body) >= 3 && body[0] == '[' && body[2] == ']' &&
		(body[1] == ' ' || body[1] == 'x' || body[1] == 'X') {
		return `\` + body
	}
	return body
}

// chooseBulletMarker picks one bullet character for every item of the list:
// a marker whose line with an item's body would read as a thematic break
// ("- ---") is avoided, since that would lose the list item, and a marker
// equal to forbid (the previous sibling list's) would merge the lists. All
// items use the same character so they stay one list.
func chooseBulletMarker(list *ListNode, items []Node, bodies []string, preferred, orderedDelim, forbid byte) byte {
	candidates := []byte{preferred}
	for _, c := range []byte{'-', '*', '+'} {
		if c != preferred {
			candidates = append(candidates, c)
		}
	}
	for _, c := range candidates {
		if c == forbid {
			continue
		}
		ok := true
		for i, it := range items {
			line := bodies[i]
			if nl := strings.IndexByte(line, '\n'); nl >= 0 {
				line = line[:nl]
			}
			if isThematicBreak(listMarkerGLFM(list, i, it, c, orderedDelim) + line) {
				ok = false
				break
			}
		}
		if ok {
			return c
		}
	}
	return preferred
}

// fixNestedListBreaks changes one bullet marker on a chain of three or more
// single-marker nested list items on one line ("- - -"): CommonMark reads
// that as a thematic break, not a list. Mixed bullet markers still nest the
// same lists.
func fixNestedListBreaks(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		b := strings.TrimLeft(line, " ")
		fields := strings.Fields(b)
		if len(fields) < 3 || (fields[0] != "-" && fields[0] != "*") {
			continue
		}
		same := true
		for _, f := range fields {
			if f != fields[0] {
				same = false
				break
			}
		}
		if !same {
			continue
		}
		alt := "*"
		if fields[0] == "*" {
			alt = "-"
		}
		at := len(line) - len(b)
		lines[i] = line[:at] + alt + line[at+1:]
	}
	return strings.Join(lines, "\n")
}

// listMarkerGLFM returns the leading marker for item i: a task checkbox
// when the item carries task state, an ordered number counting from the
// list's Start, or a bullet.
func listMarkerGLFM(list *ListNode, i int, item Node, bullet, orderedDelim byte) string {
	box := ""
	if li, ok := item.(*ListItemNode); ok {
		switch li.Task() {
		case "checked":
			box = "[x] "
		case "unchecked":
			box = "[ ] "
		}
	}
	if list.Ordered() {
		return fmt.Sprintf("%d%c ", list.Start()+i, orderedDelim) + box
	}
	return string(bullet) + " " + box
}

// hangIndent prefixes the first line of body with marker and every
// continuation line with marker-width spaces, producing the hanging
// indent markdown lists use. Blank continuation lines stay blank (no
// trailing spaces).
func hangIndent(marker, body string) string {
	indent := strings.Repeat(" ", len([]rune(marker)))
	lines := strings.Split(body, "\n")
	var b strings.Builder
	for i, l := range lines {
		if i == 0 {
			b.WriteString(marker)
			b.WriteString(l)
			continue
		}
		b.WriteByte('\n')
		if l != "" {
			b.WriteString(indent)
			b.WriteString(l)
		}
	}
	return b.String()
}

// prefixBlockquote prefixes every line of inner with "> " ("&gt;" for a
// blank line, per CommonMark blockquote continuation).
func prefixBlockquote(inner string) string {
	lines := strings.Split(inner, "\n")
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		if l == "" {
			b.WriteByte('>')
			continue
		}
		b.WriteString("> ")
		b.WriteString(l)
	}
	return b.String()
}

// inlineMode selects how the inline writer spells a hard break.
type inlineMode int

const (
	// inlineParagraph writes a hard break as a backslash followed by a
	// newline, the canonical GLFM form.
	inlineParagraph inlineMode = iota
	// inlineSingleLine writes a hard break as a single space; H3-H6
	// cannot hold a line break.
	inlineSingleLine
)

// inlineState carries the block's inline mode and the output offsets of
// the hard breaks written so far. Offsets record the start of the line
// after each break; serializeInline's line-start pass visits them.
type inlineState struct {
	mode       inlineMode
	breaks     []int
	inLink     bool
	hasLink    bool
	tickCounts map[int]int
}

// writeBreak writes one hard break into b and records where the next line
// starts in inlineParagraph mode.
func (st *inlineState) writeBreak(b *strings.Builder) {
	if st.mode == inlineSingleLine {
		b.WriteByte(' ')
		return
	}
	b.WriteString("\\\n")
	st.breaks = append(st.breaks, b.Len())
}

func flatListMarker(lt string) string {
	switch lt {
	case "bullet":
		return "- "
	case "ordered":
		return "1. "
	}
	return ""
}

// serializeParagraphGLFM writes one flat block — heading hashes, flat-list
// marker, then its inline body — the shape the editor creates directly.
func serializeParagraphGLFM(block Node, b *strings.Builder) {
	hl, _ := block.Attr("headerLevel").(int)
	lt, _ := block.Attr("listType").(string)

	if hl == 1 || hl == 2 {
		var body strings.Builder
		serializeInline(block, &body, inlineParagraph)
		s := body.String()
		if strings.Contains(s, "\n") {
			// A setext heading is the only heading form goldmark reads a
			// hard break from; ATX cannot hold one.
			b.WriteString(escapeFirstLineBlockStart(s))
			b.WriteByte('\n')
			if hl == 1 {
				b.WriteString("===")
			} else {
				b.WriteString("---")
			}
			return
		}
		s = escapeHeadingClose(s)
		for k := 0; k < hl; k++ {
			b.WriteByte('#')
		}
		b.WriteByte(' ')
		if marker := flatListMarker(lt); marker != "" {
			b.WriteString(hangIndent(marker, s))
		} else {
			b.WriteString(s)
		}
		return
	}
	if hl > 2 {
		var body strings.Builder
		serializeInline(block, &body, inlineSingleLine)
		s := body.String()
		if marker := flatListMarker(lt); marker != "" {
			s = hangIndent(marker, s)
		}
		for k := 0; k < hl && k < 6; k++ {
			b.WriteByte('#')
		}
		b.WriteByte(' ')
		b.WriteString(escapeHeadingClose(s))
		return
	}
	if marker := flatListMarker(lt); marker != "" {
		var body strings.Builder
		serializeInlineAt(block, &body, inlineParagraph, true)
		b.WriteString(hangIndent(marker, body.String()))
		return
	}
	serializeBlockBody(block, b)
}

// inlineMarks is the set of emphasis marks a text run carries. Code spans
// and links are deliberately absent: their delimiters wrap one span each,
// so two adjacent ones must stay separately delimited.
type inlineMarks uint8

const (
	markStrike inlineMarks = 1 << iota
	markBold
	markItalic
)

// markDelims pairs each mark with its delimiter, outermost nesting first.
// The order is fixed so Serialize is deterministic; goldmark is lenient
// about how emphasis and strike nest, so any consistent order round-trips.
var markDelims = []struct {
	mark  inlineMarks
	delim string
}{
	{markBold, "**"},
	{markItalic, "*"},
	{markStrike, "~~"},
}

// emphRun is one text run's marks and text, flattened for emission.
type emphRun struct {
	marks inlineMarks
	text  string
	src   string
	raw   bool
	code  bool
	brk   bool
	// tildeOpen and tildeClose mark a strike span whose delimiter fuses
	// with a literal tilde beside it (the single-tilde form), so the two
	// runs read as one literal tilde plus a one-tilde span.
	tildeOpen  bool
	tildeClose bool
}

// crossingEmphasis reports whether two emphasis marks have partially
// overlapping spans among runs, a shape CommonMark's nested delimiters
// cannot spell without literal markers surviving the next read.
func crossingEmphasis(runs []emphRun) bool {
	type iv struct{ s, e int }
	intervals := func(bit inlineMarks) []iv {
		var out []iv
		for i := 0; i < len(runs); {
			if runs[i].marks&bit == 0 || runs[i].brk {
				i++
				continue
			}
			j := i + 1
			for j < len(runs) && runs[j].marks&bit != 0 && !runs[j].brk {
				j++
			}
			out = append(out, iv{i, j})
			i = j
		}
		return out
	}
	marks := []inlineMarks{markBold, markItalic, markStrike}
	for a := 0; a < len(marks); a++ {
		as := intervals(marks[a])
		for b := a + 1; b < len(marks); b++ {
			bs := intervals(marks[b])
			for _, x := range as {
				for _, y := range bs {
					if x.s < y.s && y.s < x.e && x.e < y.e {
						return true
					}
					if y.s < x.s && x.s < y.e && y.e < x.e {
						return true
					}
				}
			}
		}
	}
	return false
}

// strikeTildeText reports a literal tilde that would touch a strike delimiter
// in front of it or behind it. Goldmark will not read a tilde delimiter right
// after a backslash escape, so an escaped literal tilde cannot stand there;
// plain text keeps the content.
func strikeTildeText(runs []emphRun) bool {
	tilde := func(i int) bool { return i >= 0 && i < len(runs) && !runs[i].raw && !runs[i].brk }
	struck := func(i int) bool { return i >= 0 && i < len(runs) && runs[i].marks&markStrike != 0 }
	for i := 0; i <= len(runs); i++ {
		if struck(i-1) == struck(i) {
			continue
		}
		before := tilde(i-1) && strings.HasSuffix(runs[i-1].src, "~")
		if struck(i - 1) { // white space at a span's end goes outside it
			before = tilde(i-1) && strings.HasSuffix(strings.TrimRight(runs[i-1].src, " \t"), "~")
		}
		after := !struck(i) && tilde(i) && strings.HasPrefix(strings.TrimPrefix(runs[i].src, `\`), "~")
		if before || after {
			return true
		}
	}
	return false
}

// tightEmphasis reports adjacent runs with different emphasis marks and no
// whitespace between them. Their delimiter runs touch inside a word, where
// CommonMark's flanking and rule-of-three rules read them differently.
func tightEmphasis(runs []emphRun) bool {
	space := func(r rune) bool { return r == 0 || r == ' ' || r == '\t' || r == '\n' }
	for i := 0; i+1 < len(runs); i++ {
		a, b := runs[i], runs[i+1]
		if a.raw || b.raw || a.marks == 0 || b.marks == 0 || a.marks == b.marks {
			continue
		}
		if !space(lastRune(a.src)) && !space(firstRune(b.src)) {
			return true
		}
	}
	return false
}

// adjacentCodeRuns reports back-to-back code spans in one run group. Two
// single-backtick spans written together read as one span carrying the
// inner backticks as text; merge their content into one span instead.
func adjacentCodeRuns(runs []emphRun) bool {
	for i := 0; i+1 < len(runs); i++ {
		if runs[i].code && runs[i+1].code {
			return true
		}
	}
	return false
}

// badEmphasisFlanking reports an emphasis span boundary where CommonMark's
// flanking rule cannot open or close the delimiter: a word character on one
// side and punctuation on the other (e.g. "0" followed by italic "!").
// Plain escaped text keeps the content.
func badEmphasisFlanking(runs []emphRun) bool {
	for i := 0; i+1 < len(runs); i++ {
		a, b := runs[i], runs[i+1]
		if a.raw || b.raw || a.brk || b.brk || a.marks == b.marks {
			continue
		}
		pa, nb := lastRune(a.src), firstRune(b.src)
		word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }
		if b.marks != 0 && word(pa) && isDelimPunct(nb) {
			return true
		}
		if a.marks != 0 && isDelimPunct(pa) && word(nb) {
			return true
		}
	}
	return false
}

// crossRunBracketRisk reports link-like bracket syntax assembled across
// several runs (for example "[" plain, italic "0", "]" plain, "()" plain):
// escaping one run alone cannot see it, so the group falls back to one
// plain escaped text run.
func crossRunBracketRisk(runs []emphRun) bool {
	if len(runs) < 2 {
		return false
	}
	var b strings.Builder
	for _, r := range runs {
		if r.brk {
			b.WriteByte('\n')
		} else if r.raw {
			// Code, inline HTML and pictures are read before links are: no
			// bracket in them is part of one around them.
			b.WriteByte('x')
		} else {
			b.WriteString(r.src)
		}
	}
	rs := []rune(b.String())
	unclosed := 0
	for i := range rs {
		if rs[i] != '[' || isEscapedPunctAt(rs, i) {
			continue
		}
		starts, closed := bracketStartsLink(rs, i)
		if !closed {
			unclosed++
		}
		if starts || unclosed > unclosedMost {
			return true
		}
	}
	return false
}

// plainEmphasisRuns drops the emphasis marks from a crossing group: the
// text, code spans, embeds and breaks stay, written as plain escaped text.
func plainEmphasisRuns(runs []emphRun, st *inlineState) []emphRun {
	var out []emphRun
	for i := 0; i < len(runs); {
		r := runs[i]
		if r.code {
			var code strings.Builder
			for i < len(runs) && runs[i].code {
				code.WriteString(runs[i].src)
				i++
			}
			out = append(out, emphRun{text: codeSpanFor(code.String()), src: code.String(), raw: true, code: true})
			continue
		}
		if r.brk || r.raw {
			r.marks = 0
			r.tildeOpen, r.tildeClose = false, false
			out = append(out, r)
			i++
			continue
		}
		var plain strings.Builder
		j := i
		for j < len(runs) && !runs[j].brk && !runs[j].raw && !runs[j].code {
			plain.WriteString(runs[j].src)
			j++
		}
		prev, next := rune(0), rune(0)
		if n := len(out); n > 0 {
			prev = runBoundary(&out[n-1], true)
		}
		if j < len(runs) {
			next = runBoundary(&runs[j], false)
		}
		txt := escapeInlineText(plain.String(), 0, st.inLink, st.tickCounts, prev, next, st.hasLink)
		out = append(out, emphRun{text: txt})
		i = j
	}
	return out
}

func runBoundary(r *emphRun, prev bool) rune {
	if r.brk {
		return ' '
	}
	if r.code {
		return '`'
	}
	if r.text == "" {
		return 0
	}
	if prev {
		return lastRune(r.text)
	}
	return firstRune(r.text)
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func lastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}

// fuseStrikeTildes joins a literal tilde directly beside a strike span into
// the single-tilde delimiter form. A backslash before the span's delimiter
// stops goldmark reading it as strikethrough, so escaping the literal tilde
// would turn the span into plain text; fusing leaves the literal tilde and
// uses one tilde for the delimiter instead.
func fuseStrikeTildes(runs []emphRun) {
	fused := false
	for i := 0; i < len(runs); i++ {
		if runs[i].marks != markStrike {
			continue
		}
		if i > 0 && runs[i-1].marks&markStrike == 0 && stripTrailingTildeEscape(&runs[i-1]) {
			runs[i].tildeOpen = true
			fused = true
		}
		if i+1 < len(runs) && runs[i+1].marks&markStrike == 0 && stripLeadingTildeEscape(&runs[i+1]) {
			runs[i].tildeClose = true
			fused = true
		}
	}
	if fused {
		for i := range runs {
			if runs[i].marks == markStrike {
				runs[i].tildeOpen = true
			}
		}
	}
}

func stripTrailingTildeEscape(r *emphRun) bool {
	if r.raw || r.brk || !strings.HasSuffix(r.text, "~") {
		return false
	}
	if n := len(r.text); n >= 2 && r.text[n-2] == '\\' {
		r.text = r.text[:n-2] + "~"
	}
	return true
}

func stripLeadingTildeEscape(r *emphRun) bool {
	if r.raw || r.brk || !strings.HasPrefix(r.text, "~") && !strings.HasPrefix(r.text, `\~`) {
		return false
	}
	if strings.HasPrefix(r.text, `\~`) {
		r.text = "~" + r.text[2:]
	}
	return true
}

// leafMarks extracts the emphasis marks stamped on a leaf.
func leafMarks(n Node) inlineMarks {
	var m inlineMarks
	if v, _ := n.Attr("strike").(bool); v {
		m |= markStrike
	}
	if v, _ := n.Attr("bold").(bool); v {
		m |= markBold
	}
	if v, _ := n.Attr("italic").(bool); v {
		m |= markItalic
	}
	return m
}

// breakCommonMarks gives a hard break the marks shared by the nearest
// non-empty text run or raw leaf on each side of it in the block, so a
// span crossing the break stays one span and a break at a span edge stays
// outside the delimiters. No marks when either side has none.
func breakCommonMarks(children []Node, i int) inlineMarks {
	before, okB := nearestInlineMarks(children, i, -1)
	after, okA := nearestInlineMarks(children, i, 1)
	if !okB || !okA {
		return 0
	}
	return before & after
}

func nearestInlineMarks(children []Node, i, step int) (inlineMarks, bool) {
	for j := i + step; j >= 0 && j < len(children); j += step {
		ch := children[j]
		if isHardBreak(ch) {
			continue
		}
		if isTextRun(ch) {
			if ch.Text() == "" {
				continue
			}
			return leafMarks(ch), true
		}
		if eb, ok := ch.(*EmbedNode); ok && isMarkableEmbed(eb) {
			return leafMarks(eb), true
		}
	}
	return 0, false
}

// emphasisRun reports the emphasis marks of the leaf at children[i], and
// whether the leaf belongs to an emphasis group at all. Embeds, links and
// empty runs do not: their delimiters bracket exactly one span each. A code
// span joins a group but keeps its own run and backtick delimiter, so two
// adjacent code spans stay two, and the emphasis marks nest around them. A
// hard break joins the group with the marks common to its neighbours.
func emphasisRun(children []Node, i int) (inlineMarks, bool) {
	n := children[i]
	if isHardBreak(n) {
		return breakCommonMarks(children, i), true
	}
	if eb, isEmbed := n.(*EmbedNode); isEmbed {
		if !isMarkableEmbed(eb) {
			return 0, false
		}
		if url, _ := n.Attr("linkURL").(string); url != "" {
			return 0, false
		}
		return leafMarks(n), true
	}
	if !n.IsLeaf() || n.Text() == "" {
		return 0, false
	}
	if url, _ := n.Attr("linkURL").(string); url != "" {
		return 0, false
	}
	return leafMarks(n), true
}

// emitEmphasis writes runs with their emphasis delimiters, opening each
// mark once around the longest adjacent span that shares it.
//
// The document model carries marks per run, and one run is not one authored
// span: goldmark ends a text segment at every soft line break, and a nested
// mark splits its parent in three. Wrapping each run separately therefore
// turned `**bold across\na break**` into `**bold across ****a break**` and
// `**a *b* c**` into `**a *****b***** c**` — both still render bold, and
// both survive a re-parse, but every save of a hand-wrapped document
// rewrote it into markup nobody typed.
//
// active is the set of marks already open in an enclosing call; every run
// in runs carries it.
func emitEmphasis(runs []emphRun, active inlineMarks, b *strings.Builder, st *inlineState) {
	for i := 0; i < len(runs); {
		open := runs[i].marks &^ active
		if open == 0 || !runs[i].raw && !runs[i].brk && strings.TrimSpace(runs[i].text) == "" {
			writeEmphRun(runs[i], b, st) // white space opens nothing
			i++
			continue
		}
		var mark inlineMarks
		var delim string
		longest, best := 0, 0
		for _, d := range markDelims {
			if open&d.mark == 0 {
				continue
			}
			j, text := i, i
			for ; j < len(runs) && runs[j].marks&d.mark != 0; j++ {
				if runs[j].raw || strings.TrimSpace(runs[j].text) != "" {
					text = j
				}
			}
			// White space at a span's end goes outside its delimiters, so the
			// next read does not count it, and neither may this choice.
			if text+1-i > longest {
				longest, best, mark, delim = text+1-i, j-i, d.mark, d.delim
			}
		}
		if mark == markStrike && (runs[i].tildeOpen || runs[i+best-1].tildeClose) {
			delim = "~"
		}
		emitMarkedSpan(runs[i:i+best], active|mark, delim, b, st)
		i += best
	}
}

func writeEmphRun(r emphRun, b *strings.Builder, st *inlineState) {
	if r.brk {
		st.writeBreak(b)
		return
	}
	b.WriteString(r.text)
}

// emitMarkedSpan writes one delimiter pair around runs, which all carry
// mark. Boundary whitespace peels outside the delimiters: a bold run of
// "fancy, " must emit `**fancy,** `, not `**fancy, **`. The latter is not
// right-flanking in CommonMark, so goldmark reads it back as literal
// asterisks — a serializer that emits shapes Parse cannot read back
// turns every save/reload (and every host commit/rebuild) into
// marker litter that no re-parse heals. Only segment edges move;
// interior spacing (including soft breaks) stays inside.
//
// A segment whose runs hold nothing but whitespace emits bare, with no
// delimiters: markers around nothing are literal text on re-parse.
func emitMarkedSpan(runs []emphRun, active inlineMarks, delim string, b *strings.Builder, st *inlineState) {
	trimmed := make([]emphRun, len(runs))
	copy(trimmed, runs)
	lead := peelLeadingSpace(&trimmed[0])
	trail := peelTrailingSpace(&trimmed[len(trimmed)-1])
	empty := true
	for _, r := range trimmed {
		if r.text != "" {
			empty = false
			break
		}
	}
	if empty {
		for _, r := range runs {
			writeEmphRun(r, b, st)
		}
		return
	}
	b.WriteString(lead)
	b.WriteString(delim)
	emitEmphasis(trimmed, active, b, st)
	b.WriteString(delim)
	b.WriteString(trail)
}

// peelLeadingSpace strips ASCII spaces/tabs off the front of r.text,
// returning what was removed. Newlines are not spaces here: a soft break
// at a span edge belongs to the paragraph's line structure, not to the
// flanking of one delimiter pair.
func peelLeadingSpace(r *emphRun) string {
	if r.raw || r.brk {
		return ""
	}
	t := strings.TrimLeft(r.text, " \t")
	lead := r.text[:len(r.text)-len(t)]
	r.text = t
	return lead
}

// peelTrailingSpace strips ASCII spaces/tabs off the end of r.text,
// returning what was removed. See peelLeadingSpace for why newlines
// stay put.
func peelTrailingSpace(r *emphRun) string {
	if r.raw || r.brk {
		return ""
	}
	t := strings.TrimRight(r.text, " \t")
	trail := r.text[len(t):]
	r.text = t
	return trail
}

// serializeBlockBody writes a block's inline content — embeds (checkbox,
// image, table, sentinel) and text runs with their inline marks — into b.
// Shared by serializeParagraphGLFM and the goldmark mapper so inline-mark
// emission has one source of truth. Block-level prefixes (heading hashes,
// list markers) are the caller's responsibility.
func serializeBlockBody(block Node, b *strings.Builder) {
	escapeFirst := true
	for _, ch := range block.Children() {
		if tr, ok := ch.(*TextRunNode); ok && tr.Text() == "" {
			continue
		}
		if _, ok := ch.(*EmbedNode); ok {
			// Embeds write block-level markup of their own (raw HTML, a
			// fence, a table, a task box); their opening line is not literal
			// paragraph text and must not be escaped.
			escapeFirst = false
		}
		break
	}
	serializeInlineAt(block, b, inlineParagraph, escapeFirst)
}

// serializeInline writes a block's inline content in the given mode without
// treating its first line as a block start. serializeInlineAt does that; this
// wrapper is for callers that prepend their own block marker (ATX headings,
// single-line headings).
func serializeInline(block Node, b *strings.Builder, mode inlineMode) {
	serializeInlineAt(block, b, mode, false)
}

// serializeInlineAt writes a block's inline content in the given mode and
// then runs the line-start pass over every line: the first line too when
// escapeFirst is true, and every line after a hard break. A line goldmark
// would read as a new block gets one backslash inserted to keep it text.
// Offsets are processed last to first so earlier offsets stay valid while
// the string is edited.
func serializeInlineAt(block Node, b *strings.Builder, mode inlineMode, escapeFirst bool) {
	children := sourceLeaves(writtenRuns(block.Children()))
	hasLink := false
	for _, ch := range children {
		if url, _ := ch.Attr("linkURL").(string); url != "" {
			hasLink = true
			break
		}
	}
	st := &inlineState{mode: mode, hasLink: hasLink, tickCounts: countBacktickRuns(children)}
	serializeInlineLeaves(children, b, st)
	if len(st.breaks) == 0 && !escapeFirst {
		return
	}
	s := b.String()
	changed := false
	for k := len(st.breaks) - 1; k >= 0; k-- {
		off := st.breaks[k]
		if off > len(s) {
			continue
		}
		// Leading spaces and tabs right after a break are dropped on save.
		j := off
		for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
			j++
		}
		if j > off {
			s = s[:off] + s[j:]
			changed = true
		}
		if off == len(s) {
			// Nothing follows the break: never write a trailing backslash.
			if off >= 2 && s[off-2] == '\\' && s[off-1] == '\n' {
				s = s[:off-2]
				changed = true
			}
			continue
		}
		end := strings.IndexByte(s[off:], '\n')
		line := s[off:]
		if end >= 0 {
			line = line[:end]
		}
		if esc := lineStartEscapeIndex(line); esc >= 0 {
			s = insertLineStartEscape(s, off+esc)
			changed = true
		}
	}
	if escapeFirst && len(s) > 0 {
		end := strings.IndexByte(s, '\n')
		line := s
		if end >= 0 {
			line = s[:end]
		}
		if esc := lineStartBlockEscapeIndex(line); esc >= 0 {
			s = insertLineStartEscape(s, esc)
			changed = true
		}
	}
	if changed {
		b.Reset()
		b.WriteString(s)
	}
}

// writtenRuns is children without the runs that hold no text, and with code that is in
// several runs in one. A merge and an undo leave such, for somebody who may be typing
// there. Between two others an empty run would hide from each what it stands beside,
// and two code spans cannot be written side by side.
func writtenRuns(children []Node) []Node {
	out := make([]Node, 0, len(children))
	for _, n := range children {
		if isTextRun(n) && n.Text() == "" {
			continue
		}
		if k := len(out) - 1; k >= 0 && isCodeRun(n) && isCodeRun(out[k]) && lookOf(n) == lookOf(out[k]) {
			out[k] = cloneTextRunWithText(out[k], out[k].Text()+n.Text())
			continue
		}
		out = append(out, n)
	}
	return out
}

// insertLineStartEscape puts a backslash at at so the block marker there is
// literal.
func insertLineStartEscape(s string, at int) string {
	return s[:at] + "\\" + s[at:]
}

// escapeFirstLineBlockStart inserts a line-start escape on s's first line
// when that line would otherwise open a new block.
func escapeFirstLineBlockStart(s string) string {
	end := strings.IndexByte(s, '\n')
	line := s
	if end >= 0 {
		line = s[:end]
	}
	if esc := lineStartEscapeIndex(line); esc >= 0 {
		return insertLineStartEscape(s, esc)
	}
	return s
}

// escapeHeadingClose keeps an ATX heading's trailing # run from being read
// as its optional closing sequence: a run at the start of the body or after
// a space is escaped once, so the next read keeps the hashes as text.
func escapeHeadingClose(s string) string {
	end := len(s)
	for end > 0 && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	start := end
	for start > 0 && s[start-1] == '#' {
		start--
	}
	if start == end {
		return s
	}
	if start > 0 && s[start-1] != ' ' && s[start-1] != '\t' {
		return s
	}
	return s[:start] + "\\" + s[start:]
}

// serializeInlineLeaves writes a sequence of leaf nodes, as sourceLeaves gives
// them, into b: embeds from their attrs, links as whole spans (see
// writeLinkSpan), code spans and emphasis groups.
func serializeInlineLeaves(children []Node, b *strings.Builder, st *inlineState) {
	for i := 0; i < len(children); i++ {
		leaf := children[i]
		if !leaf.IsLeaf() {
			continue
		}
		// Embed nodes: serialize back from Attrs. Done before the empty-text
		// skip because EmbedNode.Text is U+FFFC, which is non-empty but also
		// not what we want to emit.
		if eb, isEmbed := leaf.(*EmbedNode); isEmbed {
			kind, _ := eb.Attr("kind").(string)
			if !isMarkableEmbed(eb) {
				switch kind {
				case "checkbox":
					checked, _ := leaf.Attr("checked").(bool)
					if checked {
						b.WriteString("- [x] ")
					} else {
						b.WriteString("- [ ] ")
					}
				case "table":
					grid, _ := leaf.Attr(tableGridAttr).(map[string]any)
					serializeGFMTable(decodeGrid(grid), b)
				case "fence":
					// Read from the attrs, not the renderer, so the fence
					// round-trips even when no builder is registered in this
					// process (Renderer nil → placeholder paint).
					info, _ := leaf.Attr(fenceInfoAttr).(string)
					body, _ := leaf.Attr(fenceBodyAttr).(string)
					b.WriteString(fenceFor(body, info))
				default:
					// Generic {{kind:id}} sentinel for non-image embeds.
					// This is round-trip-safe for the GlimmerDocFlavor
					// grammar; bare MarkdownFlavor passes the sentinel
					// through unchanged so no data is lost.
					if kind == "" {
						continue
					}
					id, _ := leaf.Attr("id").(string)
					b.WriteString("{{")
					b.WriteString(kind)
					b.WriteByte(':')
					b.WriteString(id)
					b.WriteString("}}")
				}
				continue
			}
			// Inline HTML and pictures fall through to the shared path below:
			// one with a linkURL opens a link span there, and an unlinked one
			// joins the emphasis group as raw text.
		}
		text := leaf.Text()
		if text == "" {
			continue
		}
		// A link is written whole, not per run: one bracketed span per
		// stretch of leaves sharing destination and title, with the
		// marks inside the brackets (see writeLinkSpan).
		if next := writeLinkSpan(children, i, b, st); next > i {
			i = next - 1 // the outer loop's i++ advances past the stretch
			continue
		}
		// Emphasis delimiters bracket a span, not a run, so the whole
		// adjacent group is gathered and emitted together — see
		// emitEmphasis. emphasisRun returns false for any leaf with a
		// linkURL, so a linked leaf never joins an unlinked group.
		var runs []emphRun
		for ; i < len(children); i++ {
			if isTextRun(children[i]) && children[i].Text() == "" {
				// Empty runs pad a break and emit nothing; skip them so
				// they do not end the group around it.
				continue
			}
			m, ok := emphasisRun(children, i)
			if !ok {
				break
			}
			if isHardBreak(children[i]) {
				if breakPrecedesRawHTMLBlock(children, i) {
					runs = append(runs, emphRun{marks: m, text: " ", raw: true})
				} else {
					runs = append(runs, emphRun{marks: m, text: "\\\n", brk: true})
				}
				continue
			}
			src := children[i].Text()
			txt := src
			raw := false
			code := false
			if isCode, _ := children[i].Attr("code").(bool); isCode {
				raw = true
				code = true
				txt = codeSpanFor(txt)
			} else if eb, ok := children[i].(*EmbedNode); ok && isMarkableEmbed(eb) {
				raw = true
				txt = markableEmbedText(eb)
			}
			if !raw {
				curLink, _ := children[i].Attr("linkURL").(string)
				prevCtx := neighborTextRune(children, i, -1, m, curLink)
				nextCtx := neighborTextRune(children, i, 1, m, curLink)
				txt = escapeInlineText(txt, m, st.inLink, st.tickCounts, prevCtx, nextCtx, st.hasLink)
			}
			runs = append(runs, emphRun{marks: m, text: txt, src: src, raw: raw, code: code})
		}
		if crossingEmphasis(runs) || strikeTildeText(runs) || tightEmphasis(runs) ||
			badEmphasisFlanking(runs) || adjacentCodeRuns(runs) || crossRunBracketRisk(runs) {
			runs = plainEmphasisRuns(runs, st)
		}
		fuseStrikeTildes(runs)
		emitEmphasis(runs, 0, b, st)
		i-- // the outer loop's i++ must re-examine the child that stopped us
	}
}

// isMarkableEmbed reports whether marks and links can be around the embed:
// inline HTML and pictures, which are written as part of the text's line.
func isMarkableEmbed(eb *EmbedNode) bool {
	return eb.Kind() == "raw" || eb.Kind() == "image"
}

// markableEmbedText is the source of an embed that isMarkableEmbed accepts,
// without the marks and the link around it.
func markableEmbedText(eb *EmbedNode) string {
	if eb.Kind() == "raw" {
		return rawEmbedText(eb)
	}
	url, _ := eb.Attr("url").(string)
	alt, _ := eb.Attr("alt").(string)
	title, _ := eb.Attr("title").(string)
	s := "![" + alt + "](" + linkDestinationFor(url)
	if title != "" {
		s += " " + quoteTitle(title)
	}
	return s + ")"
}

func rawEmbedText(eb *EmbedNode) string {
	if eb.Kind() != "raw" {
		return ""
	}
	if d, _ := eb.Attr(rawDataAttr).(string); d != "" {
		return d
	}
	return ""
}

// breakPrecedesRawHTMLBlock reports whether the break at children[i] is
// followed directly by a raw leaf whose data would start an HTML block of
// types 1-6. Raw bytes are never escaped, so such a break becomes a space.
func breakPrecedesRawHTMLBlock(children []Node, i int) bool {
	for j := i + 1; j < len(children); j++ {
		ch := children[j]
		if isHardBreak(ch) {
			return false
		}
		if isTextRun(ch) && ch.Text() == "" {
			continue
		}
		eb, ok := ch.(*EmbedNode)
		if !ok || eb.Kind() != "raw" {
			return false
		}
		data := rawEmbedText(eb)
		if nl := strings.IndexAny(data, "\r\n"); nl >= 0 {
			data = data[:nl]
		}
		return isHTMLBlockStart(data)
	}
	return false
}

// writeLinkSpan writes the link at children[i] as one bracketed span and
// returns the index just past it, or i when the leaf carries no linkURL.
//
// A link is written whole, not per run: the per-run form bracketed each
// linked leaf alone, so [a **b** c](u) saved as [a ](u)[b](u)[ c](u)
// (bold lost) and a link holding inline HTML split into one bracket per
// fragment. The maximal stretch of consecutive text/raw leaves sharing
// this leaf's destination and title becomes one [ ... ](url "title"). A
// hard break joins the stretch when the nearest content leaves on both sides
// carry the same destination and title, so a link's text stays whole across
// the break; a break at a link's edge or between differing links stays out.
// The inside goes through the same inline writer over clones of the
// stretch's leaves with the link attrs removed, so marks, code spans and
// raw data inside the brackets survive.
func writeLinkSpan(children []Node, i int, b *strings.Builder, st *inlineState) int {
	if i >= len(children) || !children[i].IsLeaf() {
		return i
	}
	url, _ := children[i].Attr("linkURL").(string)
	if url == "" {
		return i
	}
	title, _ := children[i].Attr("linkTitle").(string)
	_, end := linkStretch(children, i)
	if text, ok := angleLinkText(children[i:end], url, title); ok {
		b.WriteByte('<')
		b.WriteString(text)
		b.WriteByte('>')
		return end
	}
	inside := make([]Node, 0, end-i)
	for _, l := range children[i:end] {
		cl := l.CloneFresh()
		if m := cl.Attrs(); m != nil {
			delete(m, "linkURL")
			delete(m, "linkTitle")
		}
		inside = append(inside, cl)
	}
	b.WriteByte('[')
	oldInLink := st.inLink
	st.inLink = true
	serializeInlineLeaves(inside, b, st)
	st.inLink = oldInLink
	b.WriteString("](")
	b.WriteString(linkDestinationFor(url))
	if title != "" {
		b.WriteByte(' ')
		b.WriteString(quoteTitle(title))
	}
	b.WriteByte(')')
	return end
}

// linkStretch returns the half-open index range of the maximal link span
// containing children[i]: consecutive linkable leaves that share a non-empty
// linkURL and linkTitle. Empty text runs inside the stretch carry no content
// and must not split it, so a link edited down to nothing stays one link. A
// hard break joins the stretch when the nearest content leaves on both sides
// carry the same destination and title, so a link whose text spans a line
// break is one link; a break at a link's edge or between differing links
// stays out. Both ends land on a leaf that actually carries the linkURL.
func linkStretch(children []Node, i int) (start, end int) {
	if i < 0 || i >= len(children) || !children[i].IsLeaf() {
		return i, i
	}
	url, _ := children[i].Attr("linkURL").(string)
	title, _ := children[i].Attr("linkTitle").(string)
	if url == "" {
		return i, i
	}
	start = i
	for j := i - 1; j >= 0; j-- {
		l := children[j]
		if !l.IsLeaf() {
			break
		}
		if isHardBreak(l) {
			if linkSpanSideMatches(children, j-1, -1, 0, url, title) {
				continue
			}
			break
		}
		if tr, ok := l.(*TextRunNode); ok && tr.Text() == "" {
			continue
		}
		if !isLinkableLeaf(l) {
			break
		}
		u, _ := l.Attr("linkURL").(string)
		t, _ := l.Attr("linkTitle").(string)
		if u == "" || u != url || t != title {
			break
		}
		start = j
	}
	end = i + 1
	for j := i + 1; j < len(children); j++ {
		l := children[j]
		if !l.IsLeaf() {
			break
		}
		if isHardBreak(l) {
			if linkSpanSideMatches(children, j+1, 1, j+1, url, title) {
				continue
			}
			break
		}
		if tr, ok := l.(*TextRunNode); ok && tr.Text() == "" {
			continue
		}
		if !isLinkableLeaf(l) {
			break
		}
		u, _ := l.Attr("linkURL").(string)
		t, _ := l.Attr("linkTitle").(string)
		if u == "" || u != url || t != title {
			break
		}
		end = j + 1
	}
	return start, end
}

// angleLinkText reports whether a link span can be written in angle-bracket
// autolink form, and the text to put between the brackets. Only a plain,
// unmarked, untitled link whose text is a CommonMark absolute URI spelled as
// its destination is, or an email address whose destination is mailto: plus
// the text, qualifies: anything else re-parses as raw HTML or loses marks.
func angleLinkText(span []Node, url, title string) (string, bool) {
	if title != "" {
		return "", false
	}
	var text string
	runs := 0
	for _, l := range span {
		tr, ok := l.(*TextRunNode)
		if !ok {
			return "", false
		}
		runs++
		if runs > 1 {
			return "", false
		}
		for _, attr := range [...]string{"bold", "italic", "strike", "code"} {
			if v, _ := tr.Attr(attr).(bool); v {
				return "", false
			}
		}
		text = tr.Text()
	}
	if runs != 1 {
		return "", false
	}
	if text == url {
		// Between the brackets a backslash is itself, not half an escape.
		label := unescapeCellText(text)
		if absoluteURIRe.MatchString(label) && linkAddress(autolinkSource(label)) == linkAddress(url) {
			return label, true
		}
	}
	if url == "mailto:"+text && emailAutolinkRe.MatchString(text) {
		return text, true
	}
	return "", false
}

// isLinkableLeaf reports whether n can sit inside a link span: the
// parser produces text runs, inline HTML and pictures as a link's content.
func isLinkableLeaf(n Node) bool {
	if _, ok := n.(*TextRunNode); ok {
		return true
	}
	eb, ok := n.(*EmbedNode)
	return ok && isMarkableEmbed(eb)
}

// linkSpanSideMatches reports whether the nearest non-empty content leaf
// from start in direction step (never before lo) is a linkable leaf carrying
// url and title. Breaks and empty runs are skipped so consecutive breaks or
// pad runs do not hide the link content beside them.
func linkSpanSideMatches(children []Node, start, step, lo int, url, title string) bool {
	for j := start; j >= lo && j < len(children); j += step {
		ch := children[j]
		if !ch.IsLeaf() {
			return false
		}
		if isHardBreak(ch) || ch.Text() == "" {
			continue
		}
		if !isLinkableLeaf(ch) {
			return false
		}
		u, _ := ch.Attr("linkURL").(string)
		t, _ := ch.Attr("linkTitle").(string)
		return u == url && t == title
	}
	return false
}

// unclosedMost is how many brackets of one run may be looked through to its end for
// nothing before escapeInlineTextOnce escapes the rest unseen: each costs the length
// of the run.
const unclosedMost = 200

// escapeInlineText backslash-escapes literal punctuation in a text run at
// the positions where leaving it bare would change how the line parses.
// text is source text already (see sourceLeaves): the escapes in it are passed
// through unchanged, so one is never doubled. Boundary characters are taken as
// punctuation when the run will sit inside generated emphasis or link
// delimiters, because those delimiters can otherwise merge with a literal
// run at the edge.
func escapeInlineText(text string, marks inlineMarks, inLink bool, tickCounts map[int]int, prevCtx, nextCtx rune, brackets bool) string {
	// The next read keeps each escape's spelling, so the escaped text is also
	// what the next save starts from. Escape until a pass adds nothing:
	// escaping one bracket can expose an earlier one as the start
	// of a reference link, and the first save must already be the fixed
	// point the next save keeps.
	for i := 0; i < 16; i++ {
		next := escapeInlineTextOnce(text, marks, inLink, tickCounts, prevCtx, nextCtx, brackets)
		if next == text {
			return text
		}
		text = next
	}
	return text
}

func escapeInlineTextOnce(text string, marks inlineMarks, inLink bool, tickCounts map[int]int, prevCtx, nextCtx rune, brackets bool) string {
	if text == "" {
		return text
	}
	rs := []rune(text)
	boundaryPunct := marks != 0 || inLink
	prevAt := func(i int) rune {
		if i > 0 {
			if isEscapedPunctAt(rs, i-1) {
				return ' '
			}
			return rs[i-1]
		}
		if prevCtx != 0 {
			return prevCtx
		}
		if boundaryPunct {
			return '*'
		}
		return ' '
	}
	nextAt := func(i int) rune {
		if i < len(rs) {
			if isEscapedPunctAt(rs, i) {
				return ' '
			}
			return rs[i]
		}
		if nextCtx != 0 {
			return nextCtx
		}
		if boundaryPunct {
			return '*'
		}
		return ' '
	}
	var b strings.Builder
	b.Grow(len(text) + 8)
	unclosed := 0 // brackets looked through to the end of the text for nothing
	for i := 0; i < len(rs); {
		r := rs[i]
		if r == '\\' {
			if i+1 < len(rs) && isASCIIPunct(rs[i+1]) {
				b.WriteRune(rs[i])
				b.WriteRune(rs[i+1])
				i += 2
				continue
			}
			b.WriteRune(r)
			i++
			continue
		}
		if !isASCIIPunct(r) {
			b.WriteRune(r)
			i++
			continue
		}
		switch r {
		case '*', '_', '~':
			j := i + 1
			for j < len(rs) && rs[j] == r {
				j++
			}
			risky := delimiterRunRisk(r, prevAt(i), nextAt(j))
			if risky {
				for k := i; k < j; k++ {
					b.WriteByte('\\')
					b.WriteRune(r)
				}
			} else {
				for k := i; k < j; k++ {
					b.WriteRune(r)
				}
			}
			i = j
		case '`':
			j := i + 1
			for j < len(rs) && rs[j] == '`' {
				j++
			}
			n := j - i
			// A literal run abutting a code span fence would merge into
			// that fence, and any literal backtick in a block with a code
			// span can be scanned as a delimiter; escape it as well as a
			// run that pairs with another.
			hasCode := tickCounts != nil && tickCounts[0] > 0
			if hasCode || (tickCounts != nil && tickCounts[n] >= 2) || prevAt(i) == '`' || nextAt(j) == '`' {
				for k := i; k < j; k++ {
					b.WriteByte('\\')
					b.WriteRune('`')
				}
			} else {
				for k := i; k < j; k++ {
					b.WriteRune('`')
				}
			}
			i = j
		case '[':
			// Escaping is always right; past unclosedMost it saves the look.
			starts, closed := true, true
			if !inLink && !brackets && unclosed < unclosedMost {
				starts, closed = bracketStartsLink(rs, i)
			}
			if !closed {
				unclosed++
			}
			if starts {
				b.WriteString(`\[`)
			} else {
				b.WriteRune(r)
			}
			i++
		case ']':
			if inLink || brackets {
				b.WriteString(`\]`)
			} else {
				b.WriteRune(r)
			}
			i++
		case '<':
			if i+1 < len(rs) && (isASCIILetter(rs[i+1]) || rs[i+1] == '/' || rs[i+1] == '!' || rs[i+1] == '?') {
				b.WriteString(`\<`)
			} else {
				b.WriteRune(r)
			}
			i++
		default:
			b.WriteRune(r)
			i++
		}
	}
	return b.String()
}

func isASCIIPunct(r rune) bool {
	return (r >= '!' && r <= '/') || (r >= ':' && r <= '@') ||
		(r >= '[' && r <= '`') || (r >= '{' && r <= '~')
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// isEscapedPunctAt reports whether rs[idx] is ASCII punctuation preceded by
// an odd backslash run, i.e. already carried as a literal escape.
func isEscapedPunctAt(rs []rune, idx int) bool {
	if idx < 0 || idx >= len(rs) || !isASCIIPunct(rs[idx]) {
		return false
	}
	n := 0
	for k := idx - 1; k >= 0 && rs[k] == '\\'; k-- {
		n++
	}
	return n%2 == 1
}

func isDelimPunct(r rune) bool {
	return isASCIIPunct(r) || unicode.IsPunct(r)
}

// delimiterRunRisk applies CommonMark's left/right-flanking rules and, for
// underscores, the additional intraword restriction. An inert run surrounded
// by whitespace (or an intraword underscore run) is safe literal punctuation.
func delimiterRunRisk(r, prev, next rune) bool {
	left := !unicode.IsSpace(next) && (!isDelimPunct(next) || unicode.IsSpace(prev) || isDelimPunct(prev))
	right := !unicode.IsSpace(prev) && (!isDelimPunct(prev) || unicode.IsSpace(next) || isDelimPunct(next))
	if r == '_' {
		canOpen := left && (!right || isDelimPunct(prev))
		canClose := right && (!left || isDelimPunct(next))
		return canOpen || canClose
	}
	return left || right
}

// bracketStartsLink reports whether rs[i] opens a complete inline link or
// image label, a reference link label, a link reference definition, or an
// image marker that can be read as markup on re-parse. An unmatched or
// incomplete bracket (e.g. "[Setup](") is literal text. closed is false when the
// text ended before that was known.
func bracketStartsLink(rs []rune, i int) (starts, closed bool) {
	depth := 1
	j := i + 1
	for j < len(rs) {
		if rs[j] == '\\' && j+1 < len(rs) && isASCIIPunct(rs[j+1]) {
			j += 2
			continue
		}
		switch rs[j] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				goto closed
			}
		}
		j++
	}
	return false, false
closed:
	k := j + 1
	if k >= len(rs) {
		return false, true
	}
	switch rs[k] {
	case '(':
		if j == i+1 {
			// An empty label followed by "(" is always a link start;
			// escape it even when the destination is incomplete, because
			// a following inline leaf can complete it.
			return true, true
		}
		depth = 1
		sawClose := false
		for k++; k < len(rs); k++ {
			if rs[k] == '\n' {
				return false, true
			}
			if rs[k] == '\\' && k+1 < len(rs) && isASCIIPunct(rs[k+1]) {
				k++
				continue
			}
			switch rs[k] {
			case '(':
				depth++
			case ')':
				depth--
				sawClose = true
				if depth == 0 {
					return true, true
				}
			}
		}
		// Goldmark can still end the destination at a close parenthesis
		// even when unbalanced; escape rather than let a literal bracket
		// become a link on the next read.
		return sawClose, sawClose
	case '[':
		k++
		for ; k < len(rs); k++ {
			if rs[k] == '\\' && k+1 < len(rs) && isASCIIPunct(rs[k+1]) {
				k++
				continue
			}
			if rs[k] == ']' {
				return true, true
			}
			if rs[k] == '[' || rs[k] == '\n' {
				return false, true
			}
		}
		return false, false
	case ':':
		return true, true
	}
	return false, true
}

// countBacktickRuns tallies the backtick delimiter runs that a block's children
// will emit: literal runs in text leaves plus two delimiters for each
// code-span leaf. A literal run is escaped only when another run of the same
// length exists to pair with it (or with a generated code span).
func countBacktickRuns(children []Node) map[int]int {
	counts := map[int]int{}
	for _, ch := range children {
		tr, ok := ch.(*TextRunNode)
		if !ok {
			continue
		}
		if code, _ := tr.Attr("code").(bool); code {
			fence := tickRun(tr.Text(), 1)
			counts[len(fence)] += 2
			counts[0]++ // sentinel: the block contains a code span
			continue
		}
		rs := []rune(tr.Text())
		for i := 0; i < len(rs); {
			if rs[i] == '\\' && i+1 < len(rs) && isASCIIPunct(rs[i+1]) {
				i += 2
				continue
			}
			if rs[i] == '`' {
				j := i + 1
				for j < len(rs) && rs[j] == '`' {
					j++
				}
				counts[j-i]++
				i = j
				continue
			}
			i++
		}
	}
	if len(counts) == 0 {
		return nil
	}
	return counts
}

// mergeableTextRuns reports whether two plain text runs carry the same marks and
// link target, so that they are written as one. Code spans stay separate
// (adjacent spans keep their own delimiters).
func mergeableTextRuns(a, b *TextRunNode) bool {
	return a.Text() != "" && b.Text() != "" && sameTextLook(a, b)
}

// sameTextLook reports whether neither run is code and both carry the same
// marks and link target.
func sameTextLook(a, b *TextRunNode) bool {
	if code, _ := a.Attr("code").(bool); code {
		return false
	}
	if code, _ := b.Attr("code").(bool); code {
		return false
	}
	if leafMarks(a) != leafMarks(b) {
		return false
	}
	ua, _ := a.Attr("linkURL").(string)
	ub, _ := b.Attr("linkURL").(string)
	if ua != ub {
		return false
	}
	ta, _ := a.Attr("linkTitle").(string)
	tb, _ := b.Attr("linkTitle").(string)
	return ta == tb
}

// neighborTextRune returns the inline character that will sit immediately
// beside leaf idx in direction step, as far as escaping flanking rules need
// it: neighboring literal text, generated mark/link/code delimiters, or the
// line/block boundary (0, resolved by the caller's boundary rule).
func neighborTextRune(children []Node, idx, step int, curMarks inlineMarks, curLink string) rune {
	for j := idx + step; j >= 0 && j < len(children); j += step {
		ch := children[j]
		if tr, ok := ch.(*TextRunNode); ok {
			if tr.Text() == "" {
				continue
			}
			if leafMarks(tr) != curMarks {
				return '*'
			}
			u, _ := tr.Attr("linkURL").(string)
			if u != curLink {
				if step < 0 {
					return ')'
				}
				return '['
			}
			if code, _ := tr.Attr("code").(bool); code {
				return '`'
			}
			rs := []rune(tr.Text())
			if step < 0 {
				last := len(rs) - 1
				if isEscapedPunctAt(rs, last) {
					return ' '
				}
				return rs[last]
			}
			if len(rs) > 1 && rs[0] == '\\' && isASCIIPunct(rs[1]) {
				return ' '
			}
			return rs[0]
		}
		if isHardBreak(ch) {
			return ' '
		}
		if eb, ok := ch.(*EmbedNode); ok {
			if eb.Kind() == "raw" {
				if txt := rawEmbedText(eb); txt != "" {
					rs := []rune(txt)
					if step < 0 {
						return rs[len(rs)-1]
					}
					return rs[0]
				}
			}
			return ')'
		}
	}
	return 0
}

// lineStartEscapeIndex reports where a backslash must be inserted in line so
// goldmark does not start a new block there, or -1 when the line is ordinary
// paragraph text. The interrupt set is CommonMark's: ATX heading, bullet or
// ordered list item (ordered only when numbered 1 and followed by a space),
// blockquote, fence, thematic break, setext underline, and HTML blocks of
// types 1-6. The ordered delimiter takes the escape before the '.' or ')'.
func lineStartEscapeIndex(line string) int {
	if line == "" {
		return -1
	}
	if n := countLeading(line, '#'); n >= 1 && n <= 6 {
		if n == len(line) || line[n] == ' ' || line[n] == '\t' {
			return 0
		}
	}
	if len(line) >= 1 && (line[0] == '-' || line[0] == '+' || line[0] == '*') &&
		(len(line) == 1 || line[1] == ' ' || line[1] == '\t') {
		return 0
	}
	if line[0] == '>' {
		return 0
	}
	if len(line) >= 3 && line[0] == '1' && (line[1] == '.' || line[1] == ')') &&
		(line[2] == ' ' || line[2] == '\t') {
		return 1
	}
	if isFenceStart(line) || isThematicBreak(line) || isSetextUnderline(line) || isHTMLBlockStart(line) {
		return 0
	}
	return -1
}

// lineStartBlockEscapeIndex is lineStartEscapeIndex for the first line of a
// block, where any ordered list marker begins a list, not only one that can
// interrupt a paragraph (the "1." rule).
func lineStartBlockEscapeIndex(line string) int {
	if esc := lineStartEscapeIndex(line); esc >= 0 {
		return esc
	}
	i := 0
	for i < len(line) && i < 9 && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	if i > 0 && i < len(line) && (line[i] == '.' || line[i] == ')') &&
		(i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t') {
		return i
	}
	return -1
}

func countLeading(s string, c byte) int {
	i := 0
	for i < len(s) && s[i] == c {
		i++
	}
	return i
}

func isFenceStart(line string) bool {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || len(s) < 3 {
		return false
	}
	c := s[0]
	if c != '`' && c != '~' {
		return false
	}
	n := countLeading(s, c)
	if n < 3 {
		return false
	}
	if c == '`' && strings.IndexByte(s[n:], '`') >= 0 {
		return false
	}
	return true
}

func isThematicBreak(line string) bool {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 {
		return false
	}
	s = strings.TrimRight(s, " \t")
	if s == "" {
		return false
	}
	var ch byte
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '*' && c != '-' && c != '_' {
			return false
		}
		if ch == 0 {
			ch = c
		} else if c != ch {
			return false
		}
		n++
	}
	return n >= 3
}

func isSetextUnderline(line string) bool {
	trimmedLeft := strings.TrimLeft(line, " ")
	if len(line)-len(trimmedLeft) > 3 {
		return false
	}
	s := strings.TrimRight(trimmedLeft, " \t")
	if s == "" {
		return false
	}
	ch := s[0]
	if ch != '=' && ch != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ch {
			return false
		}
	}
	return true
}

var htmlBlockTags = map[string]bool{
	"address": true, "article": true, "aside": true, "base": true,
	"basefont": true, "blockquote": true, "body": true, "caption": true,
	"center": true, "col": true, "colgroup": true, "dd": true,
	"details": true, "dialog": true, "dir": true, "div": true,
	"dl": true, "dt": true, "fieldset": true, "figcaption": true,
	"figure": true, "footer": true, "form": true, "frame": true,
	"frameset": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "head": true, "header": true, "hr": true,
	"html": true, "iframe": true, "legend": true, "li": true,
	"link": true, "main": true, "menu": true, "menuitem": true,
	"nav": true, "noframes": true, "ol": true, "optgroup": true,
	"option": true, "p": true, "param": true, "search": true,
	"section": true, "summary": true, "table": true, "tbody": true,
	"td": true, "tfoot": true, "th": true, "thead": true, "title": true,
	"tr": true, "track": true, "ul": true,
}

// isHTMLBlockStart reports whether line starts an HTML block of CommonMark
// types 1-6 (the types that can interrupt a paragraph).
func isHTMLBlockStart(line string) bool {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || len(s) < 2 || s[0] != '<' {
		return false
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "<!--") || strings.HasPrefix(lower, "<?") ||
		strings.HasPrefix(lower, "<![cdata[") {
		return true
	}
	if strings.HasPrefix(lower, "<!") && len(s) >= 3 && isASCIIAlpha(s[2]) {
		return true
	}
	for _, tag := range [...]string{"script", "pre", "style", "textarea"} {
		if strings.HasPrefix(lower, "<"+tag) {
			rest := lower[1+len(tag):]
			if rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '>' {
				return true
			}
		}
	}
	return isHTMLBlockType6(lower)
}

func isHTMLBlockType6(lower string) bool {
	rest := lower[1:]
	if strings.HasPrefix(rest, "/") {
		rest = rest[1:]
	}
	n := 0
	for n < len(rest) && (isASCIIAlpha(rest[n]) || (rest[n] >= '0' && rest[n] <= '9')) {
		n++
	}
	if n == 0 || !htmlBlockTags[rest[:n]] {
		return false
	}
	rest = rest[n:]
	if rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '>' {
		return true
	}
	return strings.HasPrefix(rest, "/>")
}

func isASCIIAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
