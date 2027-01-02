package htmlmd

import (
	"bytes"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Options tell Rewrite what it cannot know.
type Options struct {
	// Element, when it is set, is asked first about every element with a name that HTML
	// has, and answers the markdown for it. With ok false the element is written as any
	// other. An answer for an <iframe> or another block stands on its own; one for an
	// inline element stands in the text and must have no line break.
	Element func(Element) (markdown string, ok bool)
	// PageWidth is how many pixels wide the text of a page is. A picture's width in
	// percent becomes one in pixels by it. 0 leaves such a width out.
	PageWidth int
}

// Element is an element with its content, as Options.Element sees it.
type Element struct {
	Name  string            // in lower case
	Attrs map[string]string // names in lower case, values as a browser reads them
	Text  string            // what is inside, without tags
	// Before is the markdown right before it: for an inline element that of its own
	// paragraph up to it, or the last 4096 bytes of that, for a block the block before.
	Before string
	Cell   bool // it stands in a table cell
}

// Change is one thing Rewrite did.
type Change struct {
	Line int    // of the document, from 1
	Kind string // the element's name; "comment", or "text" for angle brackets that are no tag
	Old  string // the tag, or the whole comment
	New  string // what it became, "" when that is more than one place or nothing
	// Lost is what a web page showed and markdown has no way to say ("folding",
	// "underline"), or what was taken away ("comment", "script"). "" is nothing.
	Lost string
}

// Result is a document without HTML.
type Result struct {
	Text    string
	Changes []Change
}

// parser reads markdown as editors.MarkdownFlavor does.
var parser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

// Rewrite writes the HTML in a markdown document as GLFM.
//
// **Requires:** document is markdown, with or without front matter, its lines ending in \n
// or \r\n
// **Ensures:** see the package's invariants
func Rewrite(document string, o Options) Result {
	front := frontMatter(document)
	body := document[len(front):]
	if !strings.Contains(body, "<") {
		return Result{Text: document}
	}
	crlf := strings.Contains(body, "\r\n")
	if crlf {
		body = strings.ReplaceAll(body, "\r\n", "\n")
	}
	r := &rewriter{opts: o}
	first := 1 + strings.Count(front, "\n")
	parted, at := partComments(body)
	out := r.body(parted, first, 0)
	if out == body {
		return Result{Text: document}
	}
	for i := range r.changes { // the lines of document, without the breaks put in
		n, _ := slices.BinarySearch(at, r.changes[i].Line-first)
		r.changes[i].Line -= n
	}
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	slices.SortStableFunc(r.changes, func(a, b Change) int { return a.Line - b.Line })
	return Result{Text: front + out, Changes: r.changes}
}

// partComments starts a line at each comment that begins behind another one and ends on a
// later line: <!-- a --> <!-- b. Markdown ends its block of HTML with that line, and would
// show the rest of the comment, which a browser hides up to the end of the comment. at holds
// the lines of the result that a break was put in, from 0.
//
// A break changes how all that follows it is read. So the text is read in stretches, each
// long enough to tell its blocks, and only the stretch after a break is read again.
func partComments(body string) (parted string, at []int) {
	last := strings.LastIndex(body, "-->")
	if last < 0 || !commentBehindRe.MatchString(body) {
		return body, nil
	}
	var b strings.Builder
	line := 0 // of the result that body[from:] begins on
	size := commentStretch
	for from := 0; ; {
		to := len(body)
		if from+size < to {
			if end := strings.IndexByte(body[from+size:], '\n'); end >= 0 {
				to = from + size + end + 1
			}
		}
		stretch := body[from:to]
		cut, settled := -1, 0
		doc := parser.Parse(text.NewReader([]byte(stretch)))
		for n := doc.FirstChild(); n != nil && cut < 0; n = n.NextSibling() {
			if n.Type() == ast.TypeBlock && (n.Kind() == ast.KindHTMLBlock || n.Kind() == ast.KindParagraph) && n.Lines().Len() > 0 {
				settled = strings.LastIndexByte(stretch[:n.Lines().At(0).Start], '\n') + 1
			}
			h, ok := n.(*ast.HTMLBlock)
			if !ok || h.HTMLBlockType != ast.HTMLBlockType2 || h.Lines().Len() == 0 {
				continue
			}
			line := h.Lines().At(h.Lines().Len() - 1)
			if h.HasClosure() {
				line = h.ClosureLine
			}
			text := stretch[line.Start:line.Stop]
			open := strings.LastIndex(text, "<!--")
			if open > 0 && !strings.Contains(text[open:], "-->") && strings.Contains(text[:open], "-->") && from+line.Stop <= last {
				cut = line.Start + open
			}
		}
		done := ""
		switch {
		case cut >= 0:
			done = stretch[:cut]
			size = commentStretch
		case to == len(body):
			b.WriteString(stretch)
			return b.String(), at
		case settled > 0: // what stands before the last block no longer changes
			done = stretch[:settled]
			size = commentStretch
		default:
			size *= 2
			continue
		}
		b.WriteString(done)
		from += len(done)
		line += strings.Count(done, "\n")
		if cut >= 0 {
			b.WriteByte('\n')
			at = append(at, line)
			line++
		}
	}
}

// commentStretch is how much of a document partComments reads at first, in bytes.
const commentStretch = 512

// commentBehindRe finds a line on which a comment ends and another begins.
var commentBehindRe = regexp.MustCompile(`-->[^\n]*<!--`)

// frontMatter is the block of metadata that document opens with, its lines included.
func frontMatter(document string) string {
	for _, fence := range []string{"---", "+++"} {
		at := 0
		for i := 0; ; i++ {
			end := strings.IndexByte(document[at:], '\n')
			line := document[at:]
			if end >= 0 {
				line = line[:end]
			}
			is := strings.TrimSuffix(strings.TrimPrefix(line, string(rune(0xFEFF))), "\r") == fence
			if i == 0 && !is {
				break
			}
			if i > 0 && is {
				if end < 0 {
					return document
				}
				return document[:at+end+1]
			}
			if end < 0 {
				break
			}
			at += end + 1
		}
	}
	return ""
}

type rewriter struct {
	opts    Options
	changes []Change
	// astray counts the elements that nothing closed; see region.
	astray int
}

// Markup that is never closed must not cost a look at the whole document each time. After
// astrayFull such elements, an element that holds blocks looks no further than astrayAhead
// blocks for its end.
const (
	astrayFull  = 16
	astrayAhead = 200
)

type edit struct {
	from, to int
	text     string
	gone     bool // whole lines go
}

// body rewrites blocks of markdown. line is the line of the document that text begins on,
// and level that of the heading it stands under.
func (r *rewriter) body(source string, line, level int) string {
	if !strings.Contains(source, "<") {
		return source
	}
	src := []byte(source)
	p := &pass{rewriter: r, src: src, line: line, read: map[ast.Node]block{}}
	for i, c := range src {
		if c == '\n' {
			p.breaks = append(p.breaks, i)
		}
	}
	p.container(parser.Parse(text.NewReader(src)), "", level, false)
	sort.SliceStable(p.edits, func(i, j int) bool { return p.edits[i].from < p.edits[j].from })
	var b strings.Builder
	at := 0
	for _, e := range p.edits {
		if e.from < at {
			continue
		}
		b.Write(src[at:e.from])
		at = e.to
		open := b.Len() == 0 || strings.HasSuffix(b.String(), "\n\n") // a blank line stands before
		if e.gone && open {
			for at < len(src) && lineAt(src, at) == "" {
				at++
			}
		} else if e.gone && at < len(src) && lineAt(src, at) != "" {
			b.WriteByte('\n')
		}
		if open {
			e.text = strings.TrimPrefix(e.text, "\n")
		}
		b.WriteString(e.text)
	}
	b.Write(src[at:])
	return b.String()
}

// pass is one text being rewritten.
type pass struct {
	*rewriter
	src   []byte
	line  int
	edits []edit
	// breaks are the places of the line breaks in src.
	breaks []int
	// read are the blocks that a region has looked at.
	read map[ast.Node]block
}

// block is a block that may belong to a region.
type block struct {
	clean  clean
	pieces []piece
	html   bool // it is one of HTML, or a paragraph with an element that has to leave it
}

func (p *pass) lineAt(at int) int {
	n, _ := slices.BinarySearch(p.breaks, at)
	return p.line + n
}

// blockAt reads n, once.
func (p *pass) blockAt(n ast.Node) block {
	b, ok := p.read[n]
	if !ok {
		b.html = n.Kind() == ast.KindHTMLBlock || (n.Kind() == ast.KindParagraph || n.Kind() == ast.KindTextBlock) && p.holdsBlock(n)
		if b.html {
			b.clean = p.clean(n)
			b.pieces = p.pieces(n, b.clean)
		}
		p.read[n] = b
	}
	return b
}

// container goes through the blocks in n, whose lines begin with prefix.
func (p *pass) container(n ast.Node, prefix string, level int, item bool) {
	for c := n.FirstChild(); c != nil; {
		next := c.NextSibling()
		switch b := c.(type) {
		case *ast.Heading:
			p.inline(b, place{heading: true})
			level = b.Level
		case *ast.HTMLBlock:
			next = p.region(c, prefix, level, item)
		case *ast.Paragraph, *ast.TextBlock:
			if p.holdsBlock(c) {
				next = p.region(c, prefix, level, item)
			} else {
				p.paragraph(c, prefix, item)
			}
		case *ast.Blockquote:
			p.container(c, prefix+"> ", level, true)
		case *ast.ListItem:
			p.container(c, prefix+strings.Repeat(" ", b.Offset), level, true)
		case *ast.List:
			p.container(c, prefix, level, true)
		case *extast.Table:
			for row := b.FirstChild(); row != nil; row = row.NextSibling() {
				for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
					p.inline(cell, place{cell: true, deep: true})
				}
			}
		}
		c = next
	}
}

// clean is the text of a block without the marks of what it stands in, and where each of
// its lines is in the source.
type clean struct {
	text  string
	lines []text.Segment
	// starts is where each of lines begins in text.
	starts []int
	ends   int // in the source
}

func (p *pass) clean(n ast.Node) clean {
	var c clean
	var b strings.Builder
	add := func(s text.Segment) {
		c.starts = append(c.starts, b.Len())
		b.Write(s.Value(p.src))
		c.lines = append(c.lines, s)
		c.ends = s.Stop
	}
	for i := range n.Lines().Len() {
		add(n.Lines().At(i))
	}
	if h, ok := n.(*ast.HTMLBlock); ok && h.HasClosure() {
		add(h.ClosureLine)
	}
	c.text = b.String()
	for c.ends > 0 && len(c.lines) > 0 && c.ends > c.lines[len(c.lines)-1].Start && p.src[c.ends-1] == '\n' {
		c.ends--
	}
	return c
}

// at is the place in c.text of a place in the source.
func (c clean) at(source int) int {
	i, _ := slices.BinarySearchFunc(c.lines, source, func(s text.Segment, at int) int { return s.Stop - at })
	if i == len(c.lines) {
		return len(c.text)
	}
	return c.starts[i] + c.lines[i].Padding + max(0, source-c.lines[i].Start)
}

// pieces are the parts of a block's text.
func (p *pass) pieces(n ast.Node, c clean) []piece {
	var out []piece
	at := 0
	counted, number := 0, 0
	line := func(offset int) int { // asked in the order of the text
		number += strings.Count(c.text[counted:offset], "\n")
		counted = offset
		return number
	}
	kind := markPiece
	put := func(from, to int) {
		if to > from {
			out = append(out, piece{kind: kind, text: c.text[from:to], line: line(from)})
		}
	}
	if len(c.lines) == 0 {
		return nil
	}
	number = p.lineAt(c.lines[0].Start)
	if n.Kind() == ast.KindHTMLBlock {
		kind = textPiece
		for _, m := range looseTagRe.FindAllStringIndex(c.text, -1) {
			put(at, m[0])
			if t, ok := readTag(c.text[m[0]:m[1]]); ok {
				out = append(out, piece{kind: tagPiece, tag: t, line: line(m[0])})
			}
			at = m[1]
		}
		put(at, len(c.text))
		return out
	}
	_ = ast.Walk(n, func(k ast.Node, entering bool) (ast.WalkStatus, error) {
		raw, ok := k.(*ast.RawHTML)
		if !ok || !entering || raw.Segments.Len() == 0 {
			return ast.WalkContinue, nil
		}
		from, to := c.at(raw.Segments.At(0).Start), c.at(raw.Segments.At(raw.Segments.Len()-1).Stop)
		if from < at || to > len(c.text) {
			return ast.WalkContinue, nil
		}
		t, ok := readTag(c.text[from:to])
		if !ok {
			return ast.WalkContinue, nil
		}
		put(at, from)
		out = append(out, piece{kind: tagPiece, tag: t, line: line(from), deep: k.Parent() != n})
		at = to
		return ast.WalkContinue, nil
	})
	put(at, len(c.text))
	return out
}

// holdsBlock reports whether an element in a paragraph has to leave it.
func (p *pass) holdsBlock(n ast.Node) bool {
	found := false
	_ = ast.Walk(n, func(k ast.Node, entering bool) (ast.WalkStatus, error) {
		if raw, ok := k.(*ast.RawHTML); ok && entering {
			if t, ok := readTag(string(raw.Segments.Value(p.src))); ok && blocks[t.name] && !t.isText() {
				found = true
			}
		}
		return ast.WalkContinue, nil
	})
	return found
}

// writer is one for this text, with the markdown that stands before the place at.
func (p *pass) writer(at int) *writer {
	before := bytes.TrimSpace(p.src[:at])
	if i := bytes.LastIndex(before, []byte("\n\n")); i >= 0 {
		before = before[i+2:]
	}
	w := &writer{opts: p.opts, before: string(before)}
	return w
}

// inline rewrites the tags in a heading or a table cell.
func (p *pass) inline(n ast.Node, at place) {
	c := p.clean(n)
	pieces := p.pieces(n, c)
	if !hasTag(pieces) {
		return
	}
	w := p.writer(c.lines[0].Start)
	out := w.inline(build(pieces).kids, at)
	p.changes = append(p.changes, w.changes...)
	if from, to := c.lines[0].Start, c.ends; strings.TrimSpace(string(p.src[from:to])) != out {
		core := strings.TrimRight(string(p.src[from:to]), " \t")
		p.edits = append(p.edits, edit{from: from, to: from + len(core), text: out})
	}
}

func hasTag(pieces []piece) bool {
	return slices.ContainsFunc(pieces, func(p piece) bool { return p.kind == tagPiece })
}

// paragraph rewrites the tags in a paragraph.
func (p *pass) paragraph(n ast.Node, prefix string, item bool) {
	c := p.clean(n)
	pieces := p.pieces(n, c)
	if !hasTag(pieces) {
		return
	}
	w := p.writer(c.lines[0].Start)
	out := w.inline(build(pieces).kids, place{item: item})
	p.changes = append(p.changes, w.changes...)
	p.replace(c.lines[0].Start, c.ends, out, prefix, n)
}

// region rewrites the block at n with the blocks after it that its elements hold, and
// answers the block that follows.
func (p *pass) region(n ast.Node, prefix string, level int, item bool) ast.Node {
	first := p.blockAt(n)
	if len(first.clean.lines) == 0 {
		return n.NextSibling()
	}
	pieces := first.pieces
	from, to, last := first.clean.lines[0].Start, first.clean.ends, n
	open := holding{}
	open.add(pieces)
	more, end := slices.Clone(pieces), to
	ahead := math.MaxInt
	if p.astray >= astrayFull {
		ahead = astrayAhead
	}
	k := n.NextSibling()
	for ; open.any() && k != nil && ahead > 0; k = k.NextSibling() {
		ahead--
		b := p.blockAt(k)
		c := b.clean
		if !b.html || len(c.lines) == 0 {
			continue
		}
		if rest := unprefixed(string(p.src[end:c.lines[0].Start]), prefix); strings.TrimSpace(rest) != "" {
			lead := len(rest) - len(strings.TrimLeft(rest, "\n"))
			more = append(more, piece{kind: restPiece, text: strings.Trim(rest, "\n"), line: p.lineAt(end) + lead})
		}
		more = append(more, b.pieces...)
		end = c.ends
		if open.add(b.pieces); !open.any() {
			pieces, to, last = more, end, k
		}
	}
	if open.any() {
		p.astray++
	}
	w := p.writer(from)
	w.rest = func(text string, line int) string { return p.rewriter.body(text, line, level) }
	at := place{level: level, item: item, last: endsSection(last.NextSibling(), p.src)}
	if h, ok := last.NextSibling().(*ast.Heading); ok {
		at.next = strings.TrimSpace(string(h.Lines().Value(p.src)))
	}
	out := strings.Join(w.blocks(build(pieces).kids, at), "\n\n")
	p.changes = append(p.changes, w.changes...)
	p.replace(from, to, out, prefix, n)
	return last.NextSibling()
}

// endsSection reports whether nothing at n would come to stand under a heading before it.
func endsSection(n ast.Node, src []byte) bool {
	for ahead := astrayAhead; n != nil && ahead > 0; n = n.NextSibling() {
		ahead--
		if n.Kind() == ast.KindHeading {
			return true
		}
		if n.Kind() != ast.KindHTMLBlock || n.Lines().Len() == 0 {
			return false
		}
		s := strings.TrimSpace(string(n.Lines().Value(src)))
		if strings.HasPrefix(s, "<details") {
			return true
		}
		if strings.TrimSpace(tagRe.ReplaceAllString(s, "")) != "" || strings.Contains(s, "<i") {
			return false
		}
	}
	return true
}

// holding counts, by name, the open elements that hold the blocks after them.
type holding map[string]int

// add counts the tags in pieces, in their order.
func (h holding) add(pieces []piece) {
	for _, q := range pieces {
		if q.kind != tagPiece || !holders[q.tag.name] || q.tag.isText() {
			continue
		}
		if q.tag.closing {
			h[q.tag.name] = max(0, h[q.tag.name]-1)
		} else {
			h[q.tag.name]++
		}
	}
}

func (h holding) any() bool {
	for _, n := range h {
		if n > 0 {
			return true
		}
	}
	return false
}

// unprefixed takes prefix from the start of every line, or as much of it as is there.
func unprefixed(s, prefix string) string {
	if prefix == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		k := 0
		for k < len(prefix) && k < len(l) && l[k] == prefix[k] {
			k++
		}
		lines[i] = l[k:]
	}
	return strings.Join(lines, "\n")
}

// replace puts out, a paragraph or blocks, in the place of src[from:to], which began with n,
// with a blank line between it and what stands on the lines next to it. When out is "" its
// lines go.
func (p *pass) replace(from, to int, out, prefix string, n ast.Node) {
	start := bytes.LastIndexByte(p.src[:from], '\n') + 1
	alone := blank(string(p.src[start:from])) // no marker of a list before it
	next := to
	if next < len(p.src) && p.src[next] == '\n' {
		next++
	}
	if out == "" {
		if alone {
			p.edits = append(p.edits, edit{from: start, to: next, gone: prefix == ""})
		} else {
			p.edits = append(p.edits, edit{from: from, to: to})
		}
		return
	}
	text := prefixed(out, "", prefix)
	if alone {
		from, text = start, prefix+text
		if n.PreviousSibling() != nil && !blank(lineBefore(p.src, start)) {
			text = strings.TrimRight(prefix, " ") + "\n" + text
		}
	}
	if n.NextSibling() != nil && next > to && !blank(lineAt(p.src, next)) && strings.Contains(out, "\n") {
		text += "\n" + strings.TrimRight(prefix, " ")
	}
	p.edits = append(p.edits, edit{from: from, to: to, text: text})
}

func blank(line string) bool { return strings.Trim(line, " \t>") == "" }

func lineAt(src []byte, at int) string {
	line, _, _ := bytes.Cut(src[at:], []byte("\n"))
	return string(line)
}

func lineBefore(src []byte, at int) string {
	if at == 0 {
		return ""
	}
	return lineAt(src, bytes.LastIndexByte(src[:at-1], '\n')+1)
}
