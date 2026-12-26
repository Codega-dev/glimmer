package editors

import (
	"bytes"
	"strings"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// parseGoldmark parses src as CommonMark + GFM via goldmark and maps the
// resulting AST into the editor's DocNode tree. This is the Phase-2
// front-end that supersedes the hand-rolled line parser: it handles the
// constructs the old parser couldn't — fenced code, nested lists, setext
// headings, thematic breaks, reference links, strikethrough, autolinks —
// by mapping goldmark's two-phase (block then inline) AST.
//
// It is a method on MarkdownFlavor so image embeds can route through the
// flavor's OnLoadImage host hook (no leaky abstractions: glimmer never
// touches the filesystem itself). The src []byte is threaded through the
// whole walk because goldmark stores node text as byte-segment positions
// into the source, not as strings.
func (f MarkdownFlavor) parseGoldmark(src string) Node {
	doc := NewDocNode()
	srcB := []byte(src)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	root := md.Parser().Parse(text.NewReader(srcB))

	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		if n := f.mapBlock(c, srcB); n != nil {
			doc.AppendChild(n)
		}
	}
	// An empty document still needs a single empty paragraph so the caret
	// has somewhere to live — matches the hand-rolled parser's contract.
	if len(doc.Children()) == 0 {
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(""))
		doc.AppendChild(para)
	}
	return doc
}

// mapBlock maps one block-level goldmark node into an editor Node, or nil
// to skip it (e.g. a link-reference definition, which carries no rendered
// content).
func (f MarkdownFlavor) mapBlock(n gast.Node, src []byte) Node {
	switch b := n.(type) {
	case *gast.Heading:
		para := NewParagraphNode()
		para.SetAttr("headerLevel", b.Level)
		f.mapInlineChildren(para, b, src, markSet{})
		EnsureHardBreakRuns(para)
		ensureNonEmptyPara(para)
		trimLeadingTextSpace(para)
		padInlineRawEdges(para)
		trimTrailingHardBreaks(para)
		trimTrailingTextSpace(para)
		trimTrailingHardBreaks(para)
		ensureNonEmptyPara(para)
		return para

	case *gast.Paragraph:
		para := NewParagraphNode()
		f.mapInlineChildren(para, b, src, markSet{})
		EnsureHardBreakRuns(para)
		if len(para.Children()) == 0 {
			return nil
		}
		ensureNonEmptyPara(para)
		trimLeadingTextSpace(para)
		padInlineRawEdges(para)
		trimTrailingHardBreaks(para)
		trimTrailingTextSpace(para)
		trimTrailingHardBreaks(para)
		ensureNonEmptyPara(para)
		return para

	case *gast.TextBlock:
		// A TextBlock is a paragraph with no surrounding blank lines —
		// produced for tight list items. Same mapping as Paragraph.
		para := NewParagraphNode()
		f.mapInlineChildren(para, b, src, markSet{})
		EnsureHardBreakRuns(para)
		if len(para.Children()) == 0 {
			return nil
		}
		ensureNonEmptyPara(para)
		trimLeadingTextSpace(para)
		padInlineRawEdges(para)
		trimTrailingHardBreaks(para)
		trimTrailingTextSpace(para)
		trimTrailingHardBreaks(para)
		ensureNonEmptyPara(para)
		return para

	case *gast.FencedCodeBlock:
		// A fence whose info string has a registered host builder becomes a
		// live widget embed (see RegisterFenceEmbed); anything else keeps
		// the plain code-block path byte-for-byte. An unclosed fence (one
		// that runs to the end of the source with no closing fence line) is
		// never an embed, even with a registered builder: it stays a code
		// block until its closing fence arrives.
		closed := fenceIsClosed(b, src)
		info := fenceInfoString(b, src)
		if closed && fenceEmbedBuilderFor(info) != nil {
			para := NewParagraphNode()
			para.AppendChild(newFenceEmbed(info, codeBlockText(b, src), fenceEmbedBuilderFor(info)))
			return para
		}
		lang := strings.TrimSpace(string(b.Language(src)))
		return NewCodeBlockNode(codeBlockText(b, src), lang)

	case *gast.CodeBlock:
		return NewCodeBlockNode(codeBlockText(b, src), "")

	case *gast.HTMLBlock:
		// No model for raw HTML: carry it as an opaque leaf so the
		// bytes survive a save instead of degrading to paragraph text
		// (or vanishing when Text() comes back empty).
		para := NewParagraphNode()
		data := codeBlockText(b, src)
		if b.HasClosure() {
			// The line that ends a comment or a <pre> is not one of the
			// block's lines. Without it the block runs on over the page.
			data += "\n" + string(b.ClosureLine.Value(src))
		}
		para.AppendChild(newRawEmbed("html", strings.TrimRight(data, "\r\n")))
		return para

	case *gast.Blockquote:
		bq := NewContainerNode(blockquoteChrome{})
		for c := b.FirstChild(); c != nil; c = c.NextSibling() {
			if inner := f.mapBlock(c, src); inner != nil {
				bq.AppendChild(inner)
			}
		}
		return bq

	case *gast.List:
		return f.mapList(b, src)

	case *gast.ThematicBreak:
		return NewThematicBreakNode()

	case *east.Table:
		return f.mapTable(b, src)

	default:
		// Unknown block: fall back to a paragraph of its rendered text so
		// no content silently vanishes (graceful degradation).
		if txt := string(n.Text(src)); txt != "" { //nolint:staticcheck // Text is the simplest fallback extractor
			para := NewParagraphNode()
			para.AppendChild(NewTextRunNode(txt))
			return para
		}
		return nil
	}
}

// mapList maps a goldmark List into a ListNode of ListItemNodes.
func (f MarkdownFlavor) mapList(l *gast.List, src []byte) Node {
	list := NewListNode(l.IsOrdered())
	if l.IsOrdered() {
		list.SetAttr("start", l.Start)
	}
	list.SetAttr("tight", l.IsTight)
	for c := l.FirstChild(); c != nil; c = c.NextSibling() {
		li, ok := c.(*gast.ListItem)
		if !ok {
			continue
		}
		item := NewListItemNode()
		for bc := li.FirstChild(); bc != nil; bc = bc.NextSibling() {
			// GFM task list: the item's first block leads with a
			// TaskCheckBox inline. Lift its state onto the item and let
			// mapInlineChildren skip the checkbox itself.
			if task, ok := leadingTaskCheckbox(bc); ok {
				if task {
					item.SetAttr("task", "checked")
				} else {
					item.SetAttr("task", "unchecked")
				}
			}
			if inner := f.mapBlock(bc, src); inner != nil {
				item.AppendChild(inner)
			}
		}
		if len(item.Children()) == 0 {
			p := NewParagraphNode()
			p.AppendChild(NewTextRunNode(""))
			item.AppendChild(p)
		}
		list.AppendChild(item)
	}
	return list
}

// mapTable maps a GFM table into the existing table embed (a paragraph
// holding one table EmbedNode), reusing newTableEmbed so editing / serialize
// stay on the one table path. Each cell keeps its exact source bytes
// alongside its display text, so an unedited cell serializes back
// byte-for-byte.
func (f MarkdownFlavor) mapTable(t *east.Table, src []byte) Node {
	aligns := make([]inputs.ColumnAlign, len(t.Alignments))
	for i, a := range t.Alignments {
		switch a {
		case east.AlignCenter:
			aligns[i] = inputs.ColumnAlignCenter
		case east.AlignRight:
			aligns[i] = inputs.ColumnAlignRight
		default:
			aligns[i] = inputs.ColumnAlignLeft
		}
	}
	var headers []gridCell
	var rows [][]gridCell
	for r := t.FirstChild(); r != nil; r = r.NextSibling() {
		plain, md := f.rowCells(r, src)
		cells := make([]gridCell, len(plain))
		for i := range plain {
			cells[i] = gridCell{plain: plain[i], md: md[i]}
		}
		if _, ok := r.(*east.TableHeader); ok {
			headers = cells
			continue
		}
		rows = append(rows, cells)
	}
	para := NewParagraphNode()
	table := newTableEmbedCells(headers, rows, aligns)
	table.Renderer.(*tableEmbedRenderer).flavor = f
	para.AppendChild(table)
	return para
}

// rowCells collects each cell's source bytes and display text of a table
// row. The source is the cell's exact trimmed bytes between the pipes —
// its durable value, written back byte for byte when untouched — with the
// addresses of reference links and pictures in place; the display text is
// what the grid shows.
func (f MarkdownFlavor) rowCells(row gast.Node, src []byte) (plain, md []string) {
	for c := row.FirstChild(); c != nil; c = c.NextSibling() {
		if cell, ok := c.(*east.TableCell); ok {
			var s string
			if lines := cell.Lines(); lines.Len() > 0 {
				s = inlineCellReferences(cell, src, lines.At(0))
			}
			md = append(md, s)
			plain = append(plain, cellDisplayText(s))
		}
	}
	return plain, md
}

// markSet is the inline-mark state carried down the inline AST. A Text or
// String leaf emits a TextRunNode stamped with the marks accumulated by
// the Emphasis / Strong / CodeSpan / Strikethrough / Link ancestors above
// it — so `**a *b* c**` correctly yields bold "a ", bold+italic "b", bold
// " c".
type markSet struct {
	bold      bool
	italic    bool
	code      bool
	strike    bool
	linkURL   string
	linkTitle string
}

// mapInlineChildren walks the inline children of block n, appending
// TextRunNodes / EmbedNodes to para with the accumulated marks.
func (f MarkdownFlavor) mapInlineChildren(para *ParagraphNode, n gast.Node, src []byte, marks markSet) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		f.mapInline(para, c, src, marks)
	}
}

func (f MarkdownFlavor) mapInline(para *ParagraphNode, n gast.Node, src []byte, marks markSet) {
	switch v := n.(type) {
	case *gast.Text:
		txt := string(v.Segment.Value(src))
		// A hard break is its own leaf so the serializer can write it back
		// as a line break instead of collapsing it to a space. goldmark
		// removes the backslash (or two trailing spaces) from the segment.
		if v.HardLineBreak() {
			if txt != "" {
				appendText(para, txt, marks)
			}
			para.AppendChild(NewHardBreakNode())
			break
		}
		// A soft line break renders as a space (HTML-renderer convention).
		if v.SoftLineBreak() {
			txt += " "
		}
		appendText(para, txt, marks)

	case *gast.String:
		para.AppendChild(runWithMarks(string(v.Value), marks))

	case *gast.CodeSpan:
		m := marks
		m.code = true
		para.AppendChild(runWithMarks(codeSpanText(n, src), m))

	case *gast.Emphasis:
		m := marks
		if v.Level >= 2 {
			m.bold = true
		} else {
			m.italic = true
		}
		f.mapInlineChildren(para, v, src, m)

	case *east.Strikethrough:
		m := marks
		m.strike = true
		f.mapInlineChildren(para, v, src, m)

	case *gast.Link:
		m := marks
		m.linkURL = string(v.Destination)
		m.linkTitle = string(v.Title)
		f.mapInlineChildren(para, v, src, m)

	case *gast.AutoLink:
		// Keep the visible label separate from the destination: an email
		// autolink's label has no scheme, and goldmark may omit mailto:, so
		// the destination must carry it or the link saves as relative.
		url := string(v.URL(src))
		if v.AutoLinkType == gast.AutoLinkEmail && !strings.HasPrefix(url, "mailto:") {
			url = "mailto:" + url
		}
		m := marks
		m.linkURL = autolinkSource(url)
		appendAutolinkText(para, string(v.Label(src)), m)

	case *gast.Image:
		// The title rides the embed as an attr so it survives the round
		// trip — hosts store image widths there (width=N) — kept
		// byte for byte as goldmark gives it, backslash escapes and all.
		embed := f.newImageEmbed(string(v.Destination), inlineText(n, src))
		if title := string(v.Title); title != "" {
			embed.SetAttr("title", title)
		}
		markEmbed(embed, marks)
		para.AppendChild(embed)

	case *east.TaskCheckBox:
		// Handled at the list-item level (lifted onto the item's task
		// attr); skip here so it doesn't emit a literal glyph.

	case *gast.RawHTML:
		// Keep the raw bytes as an opaque leaf so they survive a save
		// verbatim; never render them as HTML.
		var sb strings.Builder
		for i := 0; i < v.Segments.Len(); i++ {
			seg := v.Segments.At(i)
			sb.Write(seg.Value(src))
		}
		eb := newRawEmbed("html", sb.String())
		markEmbed(eb, marks)
		para.AppendChild(eb)

	default:
		// Unknown inline with children: descend so nested text survives.
		if n.HasChildren() {
			f.mapInlineChildren(para, n, src, marks)
		}
	}
}

// markEmbed stamps an embed inside marked or linked text with those marks, so
// that a save writes them around it again.
func markEmbed(eb *EmbedNode, marks markSet) {
	if marks.bold {
		eb.SetAttr("bold", true)
	}
	if marks.italic {
		eb.SetAttr("italic", true)
	}
	if marks.strike {
		eb.SetAttr("strike", true)
	}
	if marks.linkURL != "" {
		eb.SetAttr("linkURL", marks.linkURL)
	}
	if marks.linkTitle != "" {
		eb.SetAttr("linkTitle", marks.linkTitle)
	}
}

// runWithMarks builds a TextRunNode for text stamped with marks. Mirrors
// the attr names the serializer + inline renderer already understand
// (bold / italic / code / strike / linkURL / linkTitle), so a mapped run
// round-trips.
func runWithMarks(textStr string, m markSet) *TextRunNode {
	run := NewTextRunNode(textStr)
	if m.bold {
		run.SetAttr("bold", true)
	}
	if m.italic {
		run.SetAttr("italic", true)
	}
	if m.code {
		// Colour + chip background come from the theme at paint time
		// (ParagraphNode.Paint → codeTextColor), keyed off this mark —
		// not a fixed colour key — so inline code adapts to the theme.
		run.SetAttr("code", true)
	}
	if m.strike {
		run.SetAttr("strike", true)
	}
	if m.linkURL != "" {
		run.SetAttr("linkURL", m.linkURL)
		run.SetAttr("underline", true)
	}
	if m.linkTitle != "" {
		run.SetAttr("linkTitle", m.linkTitle)
	}
	return run
}

// inlineText returns the concatenated plain text of an inline subtree —
// used for image alt text and code-span content where marks don't apply.
// codeSpanText returns a code span's literal content with line endings
// converted to spaces, per CommonMark. A span written across source lines
// (e.g. `**requires:** / **ensures:**` wrapped in the source) otherwise
// carries a raw newline into the TextRunNode; the renderer's text.Draw
// treats that as a hard line break mid-run, drawing the tail on a second
// sub-line that overlaps the next line — visible as struck/garbled glyphs.
func codeSpanText(n gast.Node, src []byte) string {
	s := inlineText(n, src)
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func inlineText(n gast.Node, src []byte) string {
	var out []byte
	var walk func(gast.Node)
	walk = func(node gast.Node) {
		switch v := node.(type) {
		case *gast.Text:
			out = append(out, v.Segment.Value(src)...)
		case *gast.String:
			out = append(out, v.Value...)
		case *gast.RawHTML:
			for i := 0; i < v.Segments.Len(); i++ {
				seg := v.Segments.At(i)
				out = append(out, seg.Value(src)...)
			}
		default:
			for c := node.FirstChild(); c != nil; c = c.NextSibling() {
				walk(c)
			}
		}
	}
	walk(n)
	return string(out)
}

// fenceIsClosed reports whether a fenced code block has a closing fence line.
// goldmark keeps every remaining line in the body of an unclosed fence, so the
// closing line, when there is one, is the first line after the body (or after
// the opening line when the body is empty) and is made of at least as many
// fence characters as the opening line.
func fenceIsClosed(b *gast.FencedCodeBlock, src []byte) bool {
	if b.Info == nil {
		return true
	}
	start := b.Info.Segment.Start
	opener := bytes.TrimRight(src[bytes.LastIndexByte(src[:start], '\n')+1:start], " \t")
	n := len(opener)
	for n > 0 && opener[n-1] == opener[len(opener)-1] && (opener[n-1] == '`' || opener[n-1] == '~') {
		n--
	}
	opener = opener[n:]
	if len(opener) == 0 {
		return true
	}
	pos := -1
	if lines := b.Lines(); lines.Len() > 0 {
		pos = lines.At(lines.Len() - 1).Stop
	} else if nl := bytes.IndexByte(src[b.Info.Segment.Stop:], '\n'); nl >= 0 {
		pos = b.Info.Segment.Stop + nl + 1
	}
	if pos < 0 || pos >= len(src) {
		return false
	}
	rest := src[pos:]
	if nl := bytes.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[:nl]
	}
	rest = bytes.TrimRight(bytes.TrimLeft(rest, " \t>"), " \t\r")
	if len(rest) < len(opener) {
		return false
	}
	for _, c := range rest {
		if c != opener[0] {
			return false
		}
	}
	return true
}

// fenceInfoString returns a fenced code block's full info string, trimmed.
// The registry key is its first word (fenceEmbedBuilderFor), but the whole
// string is preserved as the embed's "info" attr so anything the author
// wrote after the language word survives the round-trip.
func fenceInfoString(b *gast.FencedCodeBlock, src []byte) string {
	if b.Info == nil {
		return ""
	}
	return strings.TrimSpace(string(b.Info.Segment.Value(src)))
}

// codeBlockText concatenates the raw lines of a code block (fenced or
// indented) into a single string with internal newlines, dropping the
// trailing newline goldmark keeps on the last line.
func codeBlockText(n gast.Node, src []byte) string {
	var out []byte
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		out = append(out, seg.Value(src)...)
	}
	// Code-block lines each include their trailing '\n'; strip one
	// trailing newline so the stored text is the code without a final
	// blank line.
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1]
	}
	return string(out)
}

// leadingTaskCheckbox reports whether block's first inline child is a GFM
// TaskCheckBox, and its checked state. Used to lift task state onto the
// ListItemNode.
func leadingTaskCheckbox(block gast.Node) (checked bool, ok bool) {
	first := block.FirstChild()
	if first == nil {
		return false, false
	}
	if cb, isCB := first.(*east.TaskCheckBox); isCB {
		return cb.IsChecked, true
	}
	return false, false
}

// trimLeadingTextSpace drops leading spaces/tabs from a block's first text
// run: CommonMark's line-start indentation does not become block content,
// and an empty link can otherwise leave a leading space the writer cannot
// re-emit.
func trimLeadingTextSpace(para *ParagraphNode) {
	for {
		kids := para.Children()
		if len(kids) == 0 {
			return
		}
		first, ok := kids[0].(*TextRunNode)
		if !ok {
			return
		}
		if code, _ := first.Attr("code").(bool); code {
			return
		}
		if url, _ := first.Attr("linkURL").(string); url != "" {
			return
		}
		before := first.Text()
		first.SetText(strings.TrimLeft(before, " \t"))
		if first.Text() != "" || before == "" || len(kids) <= 1 || isHardBreak(kids[1]) {
			return
		}
		para.RemoveChildAt(0)
	}
}

// trimTrailingHardBreaks drops a hard break with no content after it: the
// writer does not emit a trailing break, so the model must not keep one.
func trimTrailingHardBreaks(para *ParagraphNode) {
	for {
		kids := para.Children()
		n := len(kids)
		if n == 0 {
			return
		}
		if n >= 2 && isHardBreak(kids[n-2]) && isTextRun(kids[n-1]) && kids[n-1].Text() == "" {
			para.RemoveChildAt(n - 1)
			para.RemoveChildAt(n - 2)
			continue
		}
		if isHardBreak(kids[n-1]) {
			para.RemoveChildAt(n - 1)
			continue
		}
		return
	}
}

// trimTrailingTextSpace drops trailing spaces/tabs from a block's last text
// run: CommonMark does not carry trailing line whitespace into the block's
// content, and leaving one in the model (for instance before a silent empty
// link) made the writer emit a trailing space the next read strips.
func trimTrailingTextSpace(para *ParagraphNode) {
	for {
		kids := para.Children()
		if len(kids) == 0 {
			return
		}
		last, ok := kids[len(kids)-1].(*TextRunNode)
		if !ok {
			return
		}
		if code, _ := last.Attr("code").(bool); code {
			return
		}
		if url, _ := last.Attr("linkURL").(string); url != "" {
			return
		}
		before := last.Text()
		last.SetText(strings.TrimRight(before, " \t"))
		if last.Text() != "" || before == "" || len(kids) <= 1 {
			return
		}
		para.RemoveChildAt(len(kids) - 1)
	}
}

// ensureNonEmptyPara guarantees a paragraph has at least one leaf so the
// caret can land in it (an empty heading / paragraph still needs a run).
func ensureNonEmptyPara(para *ParagraphNode) {
	if len(para.Children()) == 0 {
		para.AppendChild(NewTextRunNode(""))
	}
}

// padInlineRawEdges adds empty text runs at the ends of a paragraph that
// holds an inline raw leaf when an end is occupied by a non-text leaf, so
// the paragraph keeps text positions and is not treated as an atomic block.
func padInlineRawEdges(para *ParagraphNode) {
	leaves := LeavesInOrder(para)
	hasRaw := false
	for _, l := range leaves {
		if eb, ok := l.(*EmbedNode); ok && eb.Kind() == "raw" {
			hasRaw = true
			break
		}
	}
	if !hasRaw {
		return
	}
	if len(leaves) == 0 {
		return
	}
	if _, ok := leaves[0].(*TextRunNode); !ok {
		para.InsertChildAt(0, NewTextRunNode(""))
	}
	leaves = LeavesInOrder(para)
	if len(leaves) == 0 {
		return
	}
	if _, ok := leaves[len(leaves)-1].(*TextRunNode); !ok {
		para.AppendChild(NewTextRunNode(""))
	}
}
