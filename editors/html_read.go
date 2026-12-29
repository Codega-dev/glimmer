package editors

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MarkdownFromHTML answers the GLFM source of an HTML fragment, as a browser, a
// mail program or a word processor puts it on the clipboard. It keeps what GLFM can
// say: headings, paragraphs, lists and task lists, quotes, code, rules, tables,
// links, pictures, and bold, italic, struck and code text. Colours, sizes and
// layout go, and so do scripts, styles and hidden parts.
//
// Text that has none of that structure answers "": its plain text says as much. So does
// a fragment that would make more than an editor can hold, or whose elements stand in
// each other hundreds deep; see maxHTMLWork.
func MarkdownFromHTML(src string) string {
	doc, _ := readHTML(src, MarkdownFlavor{})
	if doc == nil {
		return ""
	}
	return MarkdownFlavor{}.Serialize(doc)
}

// htmlReader turns an HTML tree into a document tree.
type htmlReader struct {
	flavor imageEmbedFlavor
	// structured is set by what a paste as plain text would lose.
	structured bool
	// pictures are the addresses of <img> elements. That of a frame is not among
	// them: it stands for a page, which no host can store as a picture.
	pictures []string
	// cells counts those of the tables read so far.
	cells int
}

// HTML is terse: a few characters ask for a hundred cells, or for all the open elements
// once more in each paragraph. These bounds keep the time a paste takes in step with the
// length of what is pasted, and under a ceiling. Above them it is pasted as plain text,
// so that nothing of it is lost.
const (
	// maxHTMLWork is how many nodes a browser's parser may make of a paste.
	maxHTMLWork = 300_000
	// maxHTMLCells is how many cells its tables may have together, with the empty ones
	// that fill up their rows. It is ten columns of five thousand rows.
	maxHTMLCells = 50_000
	// maxHTMLSpan is the column up to which joined cells take room.
	maxHTMLSpan = 100
	// maxHTMLNodes is how many leaves may go into the document.
	maxHTMLNodes = 20_000
)

// htmlFormatting are the elements that the parser opens again in each block, until they
// are closed.
var htmlFormatting = map[atom.Atom]bool{
	atom.A: true, atom.B: true, atom.Big: true, atom.Code: true, atom.Em: true, atom.Font: true, atom.I: true,
	atom.Nobr: true, atom.S: true, atom.Small: true, atom.Strike: true, atom.Strong: true, atom.Tt: true, atom.U: true,
}

// htmlTooLarge reports whether parsing src would take more than maxHTMLWork: each tag and
// text costs one, and as many more as there are elements to open again. A text that tags
// without a meaning part costs its length each time the parser adds to it.
func htmlTooLarge(src string) bool {
	z := html.NewTokenizer(strings.NewReader(src))
	work, open, text := 0, 0, 0
	for work <= maxHTMLWork {
		switch z.Next() {
		case html.ErrorToken:
			return false
		case html.StartTagToken:
			text = 0
			if name, _ := z.TagName(); htmlFormatting[atom.Lookup(name)] {
				open++
			}
		case html.EndTagToken:
			if name, _ := z.TagName(); htmlFormatting[atom.Lookup(name)] {
				open = max(0, open-1)
			}
		case html.TextToken:
			text += len(z.Raw())
			work += text / 4096
		}
		work += 1 + open
	}
	return true
}

// readHTML reads src into a document. It answers nil when src holds nothing that
// its plain text would not show too, or too much. pictures are the addresses of its
// <img>s.
func readHTML(src string, f imageEmbedFlavor) (doc *DocNode, pictures []string) {
	if strings.TrimSpace(src) == "" || htmlTooLarge(src) {
		return nil, nil
	}
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return nil, nil
	}
	r := &htmlReader{flavor: f}
	out := &htmlBlocks{r: r}
	out.children(root, htmlLook{})
	out.flush()
	if !r.structured || len(out.nodes) == 0 || r.cells > maxHTMLCells {
		return nil, nil
	}
	doc = NewDocNode()
	doc.SetChildren(joinWordLists(out.nodes))
	if len(LeavesInOrder(doc)) > maxHTMLNodes {
		return nil, nil
	}
	return doc, r.pictures
}

// htmlLook is what the elements around a text say of it.
type htmlLook struct {
	marks markSet
	// plain keeps bold off: a heading and a table's head are bold by themselves.
	plain bool
}

// htmlBlocks collects the blocks of one container, and the text of the paragraph
// it is in the middle of.
type htmlBlocks struct {
	r     *htmlReader
	nodes []Node
	line  []Node
	// more is the text of the last run of line, when some has been added to it.
	more strings.Builder
	// level is the heading level of the paragraphs that flush ends, 0 for text.
	level int
	// gap says that white space came since the last text.
	gap bool
}

// htmlSkipped are elements that hold no text of the page.
var htmlSkipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Head: true, atom.Title: true, atom.Meta: true, atom.Link: true,
	atom.Template: true, atom.Noscript: true, atom.Button: true, atom.Select: true, atom.Textarea: true,
	atom.Svg: true, atom.Object: true, atom.Audio: true, atom.Video: true, atom.Canvas: true,
}

// htmlInline are the elements that do not end the paragraph they stand in. Any
// other one does.
var htmlInline = map[atom.Atom]bool{
	atom.A: true, atom.Abbr: true, atom.B: true, atom.Bdi: true, atom.Bdo: true, atom.Big: true, atom.Cite: true,
	atom.Code: true, atom.Data: true, atom.Del: true, atom.Dfn: true, atom.Em: true, atom.Font: true, atom.I: true,
	atom.Ins: true, atom.Kbd: true, atom.Label: true, atom.Mark: true, atom.Q: true, atom.S: true, atom.Samp: true,
	atom.Small: true, atom.Span: true, atom.Strike: true, atom.Strong: true, atom.Sub: true, atom.Sup: true,
	atom.Time: true, atom.Tt: true, atom.U: true, atom.Var: true, atom.Wbr: true, atom.Picture: true,
}

func (b *htmlBlocks) children(n *html.Node, look htmlLook) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.node(c, look)
	}
}

func (b *htmlBlocks) node(n *html.Node, look htmlLook) {
	switch n.Type {
	case html.TextNode:
		b.text(n.Data, look)
		return
	case html.DocumentNode:
		b.children(n, look)
		return
	case html.ElementNode:
	default:
		return
	}
	style := htmlStyle(n)
	if htmlSkipped[n.DataAtom] || style["display"] == "none" || style["mso-list"] == "Ignore" || hasAttr(n, "hidden") {
		return
	}
	look = look.with(n, style)
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		b.r.structured = true
		look.plain, look.marks.bold = true, false
		b.block(n, look, int(n.Data[1]-'0'))
	case atom.Br:
		b.lineBreak()
	case atom.Hr:
		b.flush()
		b.r.structured = true
		b.nodes = append(b.nodes, NewThematicBreakNode())
	case atom.Pre:
		b.flush()
		b.code(n)
	case atom.Blockquote:
		b.flush()
		if kids := b.r.blocksOf(n, look); len(kids) > 0 {
			b.r.structured = true
			q := NewContainerNode(blockquoteChrome{})
			q.SetChildren(kids)
			b.nodes = append(b.nodes, q)
		}
	case atom.Ul, atom.Ol, atom.Menu:
		b.flush()
		b.list(n, look)
	case atom.Table:
		b.flush()
		b.table(n, look)
	case atom.Img:
		b.picture(n, look)
	case atom.Iframe:
		b.frame(n, look)
	case atom.Dt:
		look.marks.bold = true
		b.block(n, look, 0)
	default:
		if name := iconName(n); name != "" {
			b.r.structured = true
			b.embed(b.r.flavor.newImageEmbed("icon:"+name, attrOf(n, "aria-label")), look)
			return
		}
		if htmlInline[n.DataAtom] || strings.Contains(n.Data, ":") { // <o:p> and the like of a word processor
			b.children(n, look)
			return
		}
		if m := wordList(n, style); m != nil {
			b.wordItem(n, look, m)
			return
		}
		level := 0
		if class := attrOf(n, "class"); class == "MsoTitle" {
			level = 1
			b.r.structured = true
			look.plain, look.marks.bold = true, false
		}
		b.block(n, look, level)
	}
}

// with is look inside element n.
func (l htmlLook) with(n *html.Node, style map[string]string) htmlLook {
	switch n.DataAtom {
	case atom.B, atom.Strong:
		l.marks.bold = !l.plain
	case atom.I, atom.Em, atom.Cite, atom.Dfn, atom.Var:
		l.marks.italic = true
	case atom.S, atom.Strike, atom.Del:
		l.marks.strike = true
	case atom.Code, atom.Kbd, atom.Samp, atom.Tt:
		l.marks.code = true
	case atom.A:
		if u := htmlAddress(attrOf(n, "href")); u != "" {
			l.marks.linkURL, l.marks.linkTitle = u, strings.TrimSpace(attrOf(n, "title"))
		}
	}
	switch w := style["font-weight"]; {
	case w == "":
	case w == "bold" || w == "bolder":
		l.marks.bold = !l.plain
	default:
		if v, err := strconv.Atoi(w); err == nil || w == "normal" {
			l.marks.bold = v >= 600 && !l.plain
		}
	}
	switch style["font-style"] {
	case "italic", "oblique":
		l.marks.italic = true
	case "normal":
		l.marks.italic = false
	}
	if d := style["text-decoration"] + style["text-decoration-line"]; strings.Contains(d, "line-through") {
		l.marks.strike = true
	}
	return l
}

// htmlAddress is where a link of a page may lead, "" for one that leads nowhere
// outside the page or program it was copied from.
func htmlAddress(href string) string {
	href = strings.TrimSpace(href)
	scheme, _, ok := strings.Cut(href, ":")
	if ok && !strings.ContainsAny(scheme, "/?#") {
		switch strings.ToLower(scheme) {
		case "http", "https", "mailto", "tel", "ftp":
		default:
			return ""
		}
	}
	if strings.HasPrefix(href, "#") {
		return ""
	}
	return writtenAddress(href)
}

// writtenAddress is an address in which nothing needs an escape in markdown, so that
// it can be looked for in the source as it is.
func writtenAddress(u string) string { return addressEscapes.Replace(u) }

var addressEscapes = strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29", "<", "%3C", ">", "%3E", `\`, "%5C", `"`, "%22", "|", "%7C", "\n", "", "\t", "", "\r", "")

// text adds text to the paragraph, with white space as a page shows it.
func (b *htmlBlocks) text(s string, look htmlLook) {
	var out strings.Builder
	for _, c := range s {
		switch {
		case unicode.IsSpace(c): // a hard space too: it is there for the page's layout
			b.gap = true
			continue
		case c == '\u200b' || c == '\ufeff' || c == '\u00ad':
			continue
		}
		if b.gap {
			if out.Len() > 0 || len(b.line) > 0 && !isHardBreak(b.line[len(b.line)-1]) {
				out.WriteByte(' ')
			}
			b.gap = false
		}
		out.WriteRune(c)
	}
	if out.Len() == 0 {
		return
	}
	m := look.marks
	if m.bold || m.italic || m.strike || m.code || m.linkURL != "" {
		b.r.structured = true
	}
	t := out.String()
	// White space between two looks belongs to neither: "a <b>b</b>" and
	// "a<b> b</b>" show the same, and only the first can be written.
	if rest, spaced := strings.CutPrefix(t, " "); spaced && len(b.line) > 0 {
		if last := b.line[len(b.line)-1]; isTextRun(last) && last.Attr("code") == nil && last.Attr("linkURL") == nil {
			b.extend(" ")
		} else {
			b.put(NewTextRunNode(" "))
		}
		t = rest
	}
	if n := len(b.line); n > 0 && hasMarks(b.line[n-1], m) {
		b.extend(t)
		return
	}
	b.put(runWithMarks(t, m))
}

// put adds a leaf to the paragraph.
func (b *htmlBlocks) put(n Node) {
	b.settle()
	b.line = append(b.line, n)
}

// extend adds s to the last leaf, a run. The run has it when settle is called: a
// paragraph can be made of thousands of pieces.
func (b *htmlBlocks) extend(s string) {
	if b.more.Len() == 0 {
		b.more.WriteString(b.line[len(b.line)-1].Text())
	}
	b.more.WriteString(s)
}

func (b *htmlBlocks) settle() {
	if b.more.Len() > 0 {
		b.line[len(b.line)-1].SetText(b.more.String())
		b.more.Reset()
	}
}

// hasMarks reports whether run n has just the marks m.
func hasMarks(n Node, m markSet) bool {
	if !isTextRun(n) {
		return false
	}
	want := runWithMarks("", m).Attrs()
	for _, k := range []string{"bold", "italic", "strike", "code", "linkURL", "linkTitle"} {
		if n.Attr(k) != want[k] {
			return false
		}
	}
	return true
}

// lineBreak ends the line; a second one in a row ends the paragraph.
func (b *htmlBlocks) lineBreak() {
	b.gap = false
	if n := len(b.line); n == 0 || isHardBreak(b.line[n-1]) {
		b.flush()
		return
	}
	b.put(NewHardBreakNode())
}

func (b *htmlBlocks) embed(eb *EmbedNode, look htmlLook) {
	if b.gap && len(b.line) > 0 {
		b.put(NewTextRunNode(" "))
	}
	b.gap = false
	markEmbed(eb, look.marks)
	b.put(eb)
}

// block reads an element that is a paragraph of its own, or holds some.
func (b *htmlBlocks) block(n *html.Node, look htmlLook, level int) {
	b.flush()
	outer := b.level
	if level > 0 {
		b.level = level
	}
	b.children(n, look)
	b.flush()
	b.level = outer
}

// flush ends the paragraph.
func (b *htmlBlocks) flush() {
	b.settle()
	line := b.line
	b.line, b.gap = nil, false
	for len(line) > 0 && isHardBreak(line[len(line)-1]) {
		line = line[:len(line)-1]
	}
	if len(line) == 0 {
		return
	}
	p := NewParagraphNode()
	if b.level > 0 {
		p.SetAttr("headerLevel", b.level)
		for i, l := range line {
			if isHardBreak(l) { // a heading is one line
				line[i] = NewTextRunNode(" ")
			}
		}
	}
	p.SetChildren(line)
	EnsureHardBreakRuns(p)
	trimLeadingTextSpace(p)
	trimTrailingTextSpace(p)
	ensureNonEmptyPara(p)
	b.nodes = append(b.nodes, p)
}

// blocksOf reads the blocks inside n.
func (r *htmlReader) blocksOf(n *html.Node, look htmlLook) []Node {
	in := &htmlBlocks{r: r}
	in.children(n, look)
	in.flush()
	return joinWordLists(in.nodes)
}

func (b *htmlBlocks) code(n *html.Node) {
	text := strings.Trim(preText(n), "\n")
	if strings.TrimSpace(text) == "" {
		return
	}
	b.r.structured = true
	b.nodes = append(b.nodes, NewCodeBlockNode(text, codeLanguage(n)))
}

// preText is the text of a <pre>, white space and all.
func preText(n *html.Node) string {
	switch {
	case n.Type == html.TextNode:
		return strings.ReplaceAll(n.Data, "\u00a0", " ")
	case n.DataAtom == atom.Br:
		return "\n"
	case htmlSkipped[n.DataAtom]:
		return ""
	}
	var out strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		// A line in an element of its own ends without saying so.
		if c.DataAtom == atom.Div && out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteByte('\n')
		}
		out.WriteString(preText(c))
	}
	return out.String()
}

var codeLanguageRe = regexp.MustCompile(`(?:^|\s)(?:language|lang|highlight-source|brush:)[- ]?([A-Za-z0-9+#]+)`)

// codeLanguage is the language that highlighters name in the class of a <pre>, of
// what is around it or of the <code> in it.
func codeLanguage(pre *html.Node) string {
	for _, n := range []*html.Node{pre, pre.FirstChild, pre.Parent} {
		if n != nil && n.Type == html.ElementNode {
			if m := codeLanguageRe.FindStringSubmatch(attrOf(n, "class")); m != nil && !strings.EqualFold(m[1], "none") {
				return strings.ToLower(m[1])
			}
		}
	}
	return ""
}

func (b *htmlBlocks) list(n *html.Node, look htmlLook) {
	list := NewListNode(n.DataAtom == atom.Ol)
	list.SetAttr("tight", true)
	if list.Ordered() {
		start := 1
		if v, err := strconv.Atoi(attrOf(n, "start")); err == nil && v >= 0 {
			start = v
		}
		list.SetAttr("start", start)
	}
	last := func() Node {
		if kids := list.Children(); len(kids) > 0 {
			return kids[len(kids)-1]
		}
		return nil
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		kids := []Node(nil)
		task := ""
		if c.DataAtom == atom.Li {
			task = taskOf(c)
			in := &htmlBlocks{r: b.r}
			in.inside(c, look)
			in.flush()
			kids = in.nodes
		} else {
			// A list right inside a list, as some editors write a level: it belongs
			// to the item ahead of it.
			in := &htmlBlocks{r: b.r}
			in.node(c, look)
			in.flush()
			kids = in.nodes
			if item := last(); item != nil {
				for _, k := range kids {
					item.AppendChild(k)
				}
				continue
			}
			// With no item ahead, its own items take the place.
			if len(kids) == 1 {
				if inner, ok := kids[0].(*ListNode); ok {
					for _, it := range inner.Children() {
						list.AppendChild(it)
					}
					continue
				}
			}
		}
		if len(kids) == 0 {
			continue
		}
		list.AppendChild(listItem(kids, task))
	}
	if len(list.Children()) > 0 {
		b.r.structured = true
		b.nodes = append(b.nodes, list)
	}
}

// inside reads the inside of a list item, with the look its own style gives.
func (b *htmlBlocks) inside(n *html.Node, look htmlLook) {
	b.children(n, look.with(n, htmlStyle(n)))
}

// listItem is an item with blocks, the first of which is a paragraph: a marker with
// nothing beside it is not written well.
func listItem(blocks []Node, task string) *ListItemNode {
	item := NewListItemNode()
	if task != "" {
		item.SetAttr("task", task)
	}
	if p, ok := blocks[0].(*ParagraphNode); !ok {
		p := NewParagraphNode()
		p.AppendChild(NewTextRunNode(""))
		item.AppendChild(p)
	} else if p.Attr("headerLevel") != nil {
		p.SetAttr("headerLevel", nil)
		delete(p.Attrs(), "headerLevel")
	}
	for _, k := range blocks {
		item.AppendChild(k)
	}
	return item
}

// taskOf is the state of a list item that starts with a box to tick, "" for one
// that does not.
func taskOf(li *html.Node) string {
	switch attrOf(li, "aria-checked") {
	case "true":
		return "checked"
	case "false":
		return "unchecked"
	}
	for n := li.FirstChild; n != nil; {
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" || n.Type == html.CommentNode {
			n = n.NextSibling
			continue
		}
		if n.DataAtom == atom.Input {
			if attrOf(n, "type") != "checkbox" {
				return ""
			}
			if hasAttr(n, "checked") {
				return "checked"
			}
			return "unchecked"
		}
		if n.DataAtom != atom.P && n.DataAtom != atom.Label && n.DataAtom != atom.Div && n.DataAtom != atom.Span {
			return ""
		}
		n = n.FirstChild
	}
	return ""
}

func (b *htmlBlocks) picture(n *html.Node, look htmlLook) {
	src, alt := strings.TrimSpace(attrOf(n, "src")), strings.Join(strings.Fields(attrOf(n, "alt")), " ")
	w, _ := strconv.Atoi(strings.TrimSuffix(attrOf(n, "width"), "px"))
	h, _ := strconv.Atoi(strings.TrimSuffix(attrOf(n, "height"), "px"))
	if hasAttr(n, "width") && w <= 1 && hasAttr(n, "height") && h <= 1 {
		return // a mail's tracker
	}
	if isEmojiText(alt) {
		b.text(alt, look) // mail and chat programs draw emoji as pictures
		return
	}
	lower := strings.ToLower(src)
	if strings.HasPrefix(lower, "//") {
		src = "https:" + src
	} else if scheme, _, ok := strings.Cut(lower, ":"); ok && !strings.Contains(scheme, "/") {
		switch scheme {
		case "http", "https", "data", "icon":
		default:
			src = "" // a file of the computer it was copied on, or of a mail (cid:)
		}
	}
	if src == "" {
		return
	}
	b.r.structured = true
	src = writtenAddress(src)
	eb := b.r.flavor.newImageEmbed(src, alt)
	if w > 1 && w <= 10000 {
		eb.SetAttr("title", "width="+strconv.Itoa(w))
	}
	b.embed(eb, look)
	b.r.pictures = append(b.r.pictures, src)
}

// frame keeps a page shown inside the page: a card that opens it.
func (b *htmlBlocks) frame(n *html.Node, look htmlLook) {
	src := attrOf(n, "src")
	if strings.HasPrefix(src, "//") {
		src = "https:" + src
	}
	if !isRemoteImageURL(src) {
		return
	}
	b.flush()
	b.r.structured = true
	b.embed(b.r.flavor.newImageEmbed(htmlAddress(src), strings.Join(strings.Fields(attrOf(n, "title")), " ")), look)
	b.flush()
}

var iconNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// iconName is the icon that a page's icon font draws for n, which holds its name as
// its only text (`<span class="material-icons">home</span>`), "" for anything else.
func iconName(n *html.Node) string {
	font := func(c string) bool {
		return strings.HasPrefix(c, "material-icons") || strings.HasPrefix(c, "material-symbols")
	}
	if !slices.ContainsFunc(strings.Fields(attrOf(n, "class")), font) || n.FirstChild == nil || n.FirstChild != n.LastChild || n.FirstChild.Type != html.TextNode {
		return ""
	}
	if name := strings.TrimSpace(n.FirstChild.Data); iconNameRe.MatchString(name) {
		return name
	}
	return ""
}

func (b *htmlBlocks) table(n *html.Node, look htmlLook) {
	var rows []*html.Node
	var caption Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch c.DataAtom {
			case atom.Tr:
				rows = append(rows, c)
			case atom.Thead, atom.Tbody, atom.Tfoot:
				walk(c)
			case atom.Caption:
				if kids := b.r.blocksOf(c, look); len(kids) > 0 {
					caption = kids[0]
				}
			}
		}
	}
	walk(n)
	cellsOf := func(tr *html.Node) (out []*html.Node) {
		for c := tr.FirstChild; c != nil; c = c.NextSibling {
			if c.DataAtom == atom.Td || c.DataAtom == atom.Th {
				out = append(out, c)
			}
		}
		return out
	}
	// One column is a frame around something, which mail programs make of tables.
	single := true
	for _, tr := range rows {
		single = single && len(cellsOf(tr)) <= 1
	}
	if single {
		for _, tr := range rows {
			for _, c := range cellsOf(tr) {
				b.block(c, look, 0)
			}
		}
		return
	}
	var grid [][]gridCell
	below := map[int]int{} // the rows a cell of an earlier row still covers, by column
	width := 0
	for i, tr := range rows {
		var row []gridCell
		skip := func() {
			for below[len(row)] > 0 {
				below[len(row)]--
				row = append(row, gridCell{})
			}
		}
		for _, c := range cellsOf(tr) {
			skip()
			in := look
			if i == 0 || c.DataAtom == atom.Th {
				in.plain, in.marks.bold = true, false
			}
			src := cellSource(b.r.blocksOf(c, in))
			span := max(1, min(htmlInt(c, "colspan"), maxHTMLSpan-len(row)))
			down := max(1, htmlInt(c, "rowspan")) - 1
			for k := range span {
				if down > 0 && len(row) < maxHTMLSpan {
					below[len(row)] = down
				}
				cell := gridCell{}
				if k == 0 {
					cell = gridCell{plain: cellDisplayText(src), md: src}
				}
				row = append(row, cell)
			}
		}
		skip()
		width = max(width, len(row))
		grid = append(grid, row)
	}
	if b.r.cells += len(grid) * width; b.r.cells > maxHTMLCells {
		return // see readHTML
	}
	for i := range grid {
		for len(grid[i]) < width {
			grid[i] = append(grid[i], gridCell{})
		}
	}
	b.r.structured = true
	if caption != nil {
		b.nodes = append(b.nodes, caption)
	}
	t := newTableEmbedCells(grid[0], grid[1:], nil)
	p := NewParagraphNode()
	p.AppendChild(t)
	b.nodes = append(b.nodes, p)
}

// cellSource writes blocks as the source of a table's cell, which is one line.
func cellSource(blocks []Node) string {
	doc := NewDocNode()
	var flat func([]Node, string)
	flat = func(ns []Node, lead string) {
		for _, n := range ns {
			switch n := n.(type) {
			case *ListNode:
				for i, item := range n.Children() {
					mark := "• "
					if n.Ordered() {
						mark = strconv.Itoa(n.Start()+i) + ". "
					}
					flat(item.Children(), lead+mark)
				}
			case *ContainerNode:
				flat(n.Children(), lead)
			case *CodeBlockNode:
				for l := range strings.Lines(n.CodeText()) {
					p := NewParagraphNode()
					p.AppendChild(runWithMarks(strings.TrimRight(l, "\n"), markSet{code: true}))
					doc.AppendChild(p)
				}
			case *ParagraphNode:
				p := NewParagraphNode()
				if lead != "" {
					p.AppendChild(NewTextRunNode(lead))
				}
				lead = strings.Repeat(" ", len(lead)) // only its first line has the marker
				for _, k := range n.Children() {
					p.AppendChild(k)
				}
				doc.AppendChild(p)
			}
		}
	}
	flat(blocks, "")
	var lines []string
	for _, p := range doc.Children() {
		one := NewDocNode()
		one.AppendChild(p)
		for l := range strings.Lines(MarkdownFlavor{}.Serialize(one)) {
			if l = strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(l, "\n"), `\`)); l != "" {
				lines = append(lines, l)
			}
		}
	}
	return escapePipes(strings.Join(lines, "<br>"))
}

// escapePipes writes the pipes of a cell's source so that they do not end it.
func escapePipes(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			out.WriteString(s[i : i+2])
			i++
			continue
		}
		if s[i] == '|' {
			out.WriteByte('\\')
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// wordMark is what Word says of a paragraph that is an item of a list. It writes no
// list: the marker is text, and the level is in the style.
type wordMark struct {
	level   int
	ordered bool
}

const wordLevelAttr = "wordLevel" // on the items wordItem makes, until joinWordLists

var (
	wordLevelRe   = regexp.MustCompile(`\blevel(\d+)\b`)
	wordOrderedRe = regexp.MustCompile(`^\(?[0-9A-Za-z]{1,4}[.)]`)
)

// wordList reads the marker of a paragraph of Word's, nil when it has none.
func wordList(n *html.Node, style map[string]string) *wordMark {
	m := wordLevelRe.FindStringSubmatch(style["mso-list"])
	if m == nil {
		return nil
	}
	level, _ := strconv.Atoi(m[1])
	marker := ""
	var find func(*html.Node)
	find = func(n *html.Node) {
		if n.Type == html.ElementNode && htmlStyle(n)["mso-list"] == "Ignore" {
			marker = strings.TrimSpace(preText(n))
			return
		}
		for c := n.FirstChild; c != nil && marker == ""; c = c.NextSibling {
			find(c)
		}
	}
	find(n)
	if marker == "" {
		return nil
	}
	return &wordMark{level: max(1, min(level, 9)), ordered: wordOrderedRe.MatchString(marker) && marker != "o"}
}

func (b *htmlBlocks) wordItem(n *html.Node, look htmlLook, m *wordMark) {
	b.flush()
	kids := b.r.blocksOf(n, look)
	if len(kids) == 0 {
		return
	}
	b.r.structured = true
	list := NewListNode(m.ordered)
	list.SetAttr("tight", true)
	if m.ordered {
		list.SetAttr("start", 1)
	}
	list.SetAttr(wordLevelAttr, m.level)
	list.AppendChild(listItem(kids, ""))
	b.nodes = append(b.nodes, list)
}

// joinWordLists makes lists of the items that wordItem left side by side.
func joinWordLists(nodes []Node) []Node {
	var out []Node
	var open []*ListNode // the lists the last item is in, outermost first
	levels := []int{}
	for _, n := range nodes {
		l, ok := n.(*ListNode)
		level, word := 0, false
		if ok {
			level, word = l.Attr(wordLevelAttr).(int)
		}
		if !word {
			open, levels = nil, levels[:0]
			out = append(out, n)
			continue
		}
		delete(l.Attrs(), wordLevelAttr)
		for len(open) > 0 && (levels[len(levels)-1] > level || levels[len(levels)-1] == level && open[len(open)-1].Ordered() != l.Ordered()) {
			open, levels = open[:len(open)-1], levels[:len(levels)-1]
		}
		if len(open) > 0 && levels[len(levels)-1] == level {
			open[len(open)-1].AppendChild(l.Children()[0])
			continue
		}
		if len(open) > 0 {
			items := open[len(open)-1].Children()
			items[len(items)-1].AppendChild(l)
		} else {
			out = append(out, l)
		}
		open, levels = append(open, l), append(levels, level)
	}
	return out
}

// htmlStyle reads the style attribute of n, names in lower case. What a browser
// would make of it with the page's style sheets is not known here; what is copied
// carries what counts inline.
func htmlStyle(n *html.Node) map[string]string {
	s := attrOf(n, "style")
	if s == "" {
		return nil
	}
	out := map[string]string{}
	for d := range strings.SplitSeq(s, ";") {
		if k, v, ok := strings.Cut(d, ":"); ok {
			v = strings.TrimSpace(v)
			if k = strings.ToLower(strings.TrimSpace(k)); k != "mso-list" {
				v = strings.ToLower(v)
			}
			out[k] = v
		}
	}
	return out
}

func attrOf(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, name string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == name })
}

func htmlInt(n *html.Node, name string) int {
	v, _ := strconv.Atoi(attrOf(n, name))
	return v
}

// isEmojiText reports whether s is one or more emoji and nothing else.
func isEmojiText(s string) bool {
	seen := false
	for _, c := range s {
		switch {
		case c >= 0x1F000 && c <= 0x1FAFF, c >= 0x2600 && c <= 0x27BF, c >= 0x2300 && c <= 0x23FF, c >= 0x2B00 && c <= 0x2BFF:
			seen = true
		case c == 0x200D, c == 0xFE0F, c == 0x20E3:
		default:
			return false
		}
	}
	return seen
}
