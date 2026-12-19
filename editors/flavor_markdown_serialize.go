package editors

import (
	"fmt"
	"regexp"
	"strings"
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
	for _, ch := range blocks {
		parts = append(parts, serializeBlockGLFM(ch))
	}
	return strings.Join(parts, sep)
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
		return serializeListGLFM(n)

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
	fence := tickRun(code, 3)
	return fence + info + "\n" + code + "\n" + fence
}

// codeSpanFor wraps text in a backtick run one longer than its longest
// interior run (minimum one). Content abutting the delimiters with a
// backtick is space-padded, per the CommonMark code-span rule.
func codeSpanFor(text string) string {
	fence := tickRun(text, 1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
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
func serializeListGLFM(list *ListNode) string {
	items := list.Children()
	sep := "\n"
	if !list.Tight() {
		sep = "\n\n"
	}
	parts := make([]string, 0, len(items))
	for i, it := range items {
		marker := listMarkerGLFM(list, i, it)
		// An item's own blocks (paragraph + nested sublist, or multiple
		// paragraphs in a loose item) join with the same separator as the
		// list's items — single newline when tight.
		body := serializeBlocksSep(it.Children(), sep)
		parts = append(parts, hangIndent(marker, body))
	}
	return strings.Join(parts, sep)
}

// listMarkerGLFM returns the leading marker for item i: a task checkbox
// when the item carries task state, an ordered number counting from the
// list's Start, or a bullet.
func listMarkerGLFM(list *ListNode, i int, item Node) string {
	if li, ok := item.(*ListItemNode); ok {
		switch li.Task() {
		case "checked":
			return "- [x] "
		case "unchecked":
			return "- [ ] "
		}
	}
	if list.Ordered() {
		return fmt.Sprintf("%d. ", list.Start()+i)
	}
	return "- "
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

// serializeParagraphGLFM writes one flat block — heading hashes, flat-list
// marker, then its inline body — the shape the editor creates directly.
func serializeParagraphGLFM(block Node, b *strings.Builder) {
	if hl, _ := block.Attr("headerLevel").(int); hl > 0 {
		for k := 0; k < hl && k < 6; k++ {
			b.WriteByte('#')
		}
		b.WriteByte(' ')
	}
	if lt, _ := block.Attr("listType").(string); lt != "" {
		switch lt {
		case "bullet":
			b.WriteString("- ")
		case "ordered":
			b.WriteString("1. ")
		}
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
	{markStrike, "~~"},
	{markBold, "**"},
	{markItalic, "*"},
}

// emphRun is one text run's marks and text, flattened for emission.
type emphRun struct {
	marks inlineMarks
	text  string
	raw   bool
}

// emphasisRun reports a text leaf's emphasis marks, and whether the leaf
// belongs to an emphasis group at all. Embeds, code spans, links and empty
// runs do not: their delimiters bracket exactly one span each, so two
// adjacent code spans must stay two rather than collapsing into one.
func emphasisRun(n Node) (inlineMarks, bool) {
	if eb, isEmbed := n.(*EmbedNode); isEmbed {
		if eb.Kind() != "raw" {
			return 0, false
		}
		if url, _ := n.Attr("linkURL").(string); url != "" {
			return 0, false
		}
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
		return m, true
	}
	if !n.IsLeaf() || n.Text() == "" {
		return 0, false
	}
	if url, _ := n.Attr("linkURL").(string); url != "" {
		return 0, false
	}
	if code, _ := n.Attr("code").(bool); code {
		return 0, false
	}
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
	return m, true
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
func emitEmphasis(runs []emphRun, active inlineMarks, b *strings.Builder) {
	for i := 0; i < len(runs); {
		open := runs[i].marks &^ active
		if open == 0 {
			b.WriteString(runs[i].text)
			i++
			continue
		}
		var mark inlineMarks
		var delim string
		for _, d := range markDelims {
			if open&d.mark != 0 {
				mark, delim = d.mark, d.delim
				break
			}
		}
		j := i
		for j < len(runs) && runs[j].marks&mark != 0 {
			j++
		}
		emitMarkedSpan(runs[i:j], active|mark, delim, b)
		i = j
	}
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
func emitMarkedSpan(runs []emphRun, active inlineMarks, delim string, b *strings.Builder) {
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
			b.WriteString(r.text)
		}
		return
	}
	b.WriteString(lead)
	b.WriteString(delim)
	emitEmphasis(trimmed, active, b)
	b.WriteString(delim)
	b.WriteString(trail)
}

// peelLeadingSpace strips ASCII spaces/tabs off the front of r.text,
// returning what was removed. Newlines are not spaces here: a soft break
// at a span edge belongs to the paragraph's line structure, not to the
// flanking of one delimiter pair.
func peelLeadingSpace(r *emphRun) string {
	if r.raw {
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
	if r.raw {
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
	serializeInlineLeaves(block.Children(), b)
}

// serializeInlineLeaves writes a sequence of leaf nodes into b: embeds
// from their attrs, links as whole spans (see writeLinkSpan), code spans
// and emphasis groups.
func serializeInlineLeaves(children []Node, b *strings.Builder) {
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
			if kind != "raw" {
				switch kind {
				case "checkbox":
					checked, _ := leaf.Attr("checked").(bool)
					if checked {
						b.WriteString("- [x] ")
					} else {
						b.WriteString("- [ ] ")
					}
				case "image":
					url, _ := leaf.Attr("url").(string)
					alt, _ := leaf.Attr("alt").(string)
					title, _ := leaf.Attr("title").(string)
					b.WriteString("![")
					b.WriteString(alt)
					b.WriteString("](")
					b.WriteString(url)
					if title != "" {
						b.WriteByte(' ')
						b.WriteString(quoteTitle(title))
					}
					b.WriteString(")")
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
			// A raw leaf falls through to the shared path below: one
			// with a linkURL opens a link span there, and an unlinked
			// one joins the emphasis group as raw text.
		}
		text := leaf.Text()
		if text == "" {
			continue
		}
		// A link is written whole, not per run: one bracketed span per
		// stretch of leaves sharing destination and title, with the
		// marks inside the brackets (see writeLinkSpan).
		if next := writeLinkSpan(children, i, b); next > i {
			i = next - 1 // the outer loop's i++ advances past the stretch
			continue
		}
		// Code spans bracket exactly one run each and take precedence
		// over emphasis; the emphasis marks nest inside, in markDelims
		// order.
		if v, _ := leaf.Attr("code").(bool); v {
			b.WriteString(codeSpanFor(text))
			continue
		}
		// Emphasis delimiters bracket a span, not a run, so the whole
		// adjacent group is gathered and emitted together — see
		// emitEmphasis. emphasisRun returns false for any leaf with a
		// linkURL, so a linked leaf never joins an unlinked group.
		var runs []emphRun
		for ; i < len(children); i++ {
			m, ok := emphasisRun(children[i])
			if !ok {
				break
			}
			txt := children[i].Text()
			raw := false
			if eb, ok := children[i].(*EmbedNode); ok && eb.Kind() == "raw" {
				raw = true
				if d, _ := eb.Attr(rawDataAttr).(string); d != "" {
					txt = d
				} else {
					txt = ""
				}
			}
			if txt == "\n" { // a hard break (MarkdownFlavor.HardBreaks)
				txt, raw = "\\\n", true
			}
			runs = append(runs, emphRun{marks: m, text: txt, raw: raw})
		}
		emitEmphasis(runs, 0, b)
		i-- // the outer loop's i++ must re-examine the child that stopped us
	}
}

// writeLinkSpan writes the link at children[i] as one bracketed span and
// returns the index just past it, or i when the leaf carries no linkURL.
//
// A link is written whole, not per run: the per-run form bracketed each
// linked leaf alone, so [a **b** c](u) saved as [a ](u)[b](u)[ c](u)
// (bold lost) and a link holding inline HTML split into one bracket per
// fragment. The maximal stretch of consecutive text/raw leaves sharing
// this leaf's destination and title becomes one [ ... ](url "title").
// The inside goes through the same inline writer over clones of the
// stretch's leaves with the link attrs removed, so marks, code spans and
// raw data inside the brackets survive.
func writeLinkSpan(children []Node, i int, b *strings.Builder) int {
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
	serializeInlineLeaves(inside, b)
	b.WriteString("](")
	b.WriteString(url)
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
// and must not split it, so a link edited down to nothing stays one link.
// Both ends land on a leaf that actually carries the linkURL.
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
// unmarked, untitled link whose text is a CommonMark absolute URI equal to
// its destination, or an email address whose destination is mailto: plus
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
	if text == url && absoluteURIRe.MatchString(text) {
		return text, true
	}
	if url == "mailto:"+text && emailAutolinkRe.MatchString(text) {
		return text, true
	}
	return "", false
}

// isLinkableLeaf reports whether n can sit inside a link span: the
// parser produces text runs and raw leaves as a link's content.
func isLinkableLeaf(n Node) bool {
	if _, ok := n.(*TextRunNode); ok {
		return true
	}
	eb, ok := n.(*EmbedNode)
	return ok && eb.Kind() == "raw"
}
