package htmlmd

import (
	"bytes"
	"fmt"
	"html"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// place is where markdown is being written.
type place struct {
	cell    bool   // in a table cell: one line, and a break is <br>
	heading bool   // in a heading: no break
	item    bool   // in a list item
	deep    bool   // inside of an element that a blank line would end
	level   int    // of the heading this is under, 0 for none
	last    bool   // nothing but another fold or a heading follows
	next    string // the heading right after a fold that is never closed
}

// writer writes trees as markdown.
type writer struct {
	opts    Options
	changes []Change
	// before is the markdown written last, or that stands before the tree.
	before string
	// rest rewrites whole blocks of markdown that stand between tags.
	rest func(text string, line int) string
}

func (w *writer) note(n *node, kind, wrote, lost string) {
	w.changes = append(w.changes, Change{Line: n.line, Kind: kind, Old: n.tag.raw, New: wrote, Lost: lost})
}

// blocks writes nodes as blocks of markdown.
func (w *writer) blocks(nodes []*node, at place) []string {
	var out, run = []string(nil), []*node(nil)
	put := func(text string) {
		if strings.TrimSpace(text) != "" {
			out = append(out, text)
			w.before = text
		}
	}
	flush := func() {
		if len(run) > 0 {
			put(strings.Trim(w.inline(run, at), "\n"))
			run = nil
		}
	}
	// after[i] is what a reader sees next after node i.
	after := make([]*node, len(nodes))
	var next *node
	for i := len(nodes) - 1; i >= 0; i-- {
		after[i] = next
		n := nodes[i]
		if n.kind == tagPiece && (n.is("br", "!") || n.kids == nil && !void[n.tag.name]) || n.kind != tagPiece && strings.TrimSpace(n.text) == "" {
			continue
		}
		next = n
	}
	for i, n := range nodes {
		if n.kind == restPiece {
			flush()
			put(w.rest(n.text, n.line))
			if m := lastHeading(n.text); m > 0 {
				at.level = m
			}
			continue
		}
		if !w.isBlock(n) {
			run = append(run, n)
			continue
		}
		flush()
		if text, ok := w.own(n, at, w.before); ok {
			put(text)
			continue
		}
		here := at
		if next := after[i]; next != nil {
			here.last = next.is("details", "h1", "h2", "h3", "h4", "h5", "h6") || next.kind == restPiece && strings.HasPrefix(next.text, "#")
		}
		for _, b := range w.block(n, here) {
			put(b)
		}
	}
	flush()
	return out
}

// isBlock reports whether n stands on lines of its own.
func (w *writer) isBlock(n *node) bool {
	if n.kind == restPiece {
		return true
	}
	if n.kind != tagPiece {
		return false
	}
	if blocks[n.tag.name] {
		return true
	}
	if unseen[n.tag.name] {
		return false
	}
	for _, k := range n.kids { // a <span> or a <b> around a list
		if w.isBlock(k) {
			return true
		}
	}
	return false
}

// own asks the application for its markdown of n.
func (w *writer) own(n *node, at place, before string) (string, bool) {
	if w.opts.Element == nil {
		return "", false
	}
	text, ok := w.opts.Element(Element{Name: n.tag.name, Attrs: n.tag.attrs, Text: html.UnescapeString(n.plain()), Before: before, Cell: at.cell})
	if ok {
		w.note(n, n.tag.name, text, "")
	}
	return text, ok
}

func (w *writer) block(n *node, at place) []string {
	name := n.tag.name
	lost := ""
	switch name {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		at.heading = true
		text := strings.TrimSpace(w.inline(n.kids, at))
		w.note(n, name, "", "")
		if text == "" {
			return nil
		}
		return []string{strings.Repeat("#", int(name[1]-'0')) + " " + text}
	case "ul", "ol":
		w.note(n, name, "", "")
		return w.list(n, at)
	case "table":
		return w.table(n, at)
	case "pre":
		text := strings.Trim(html.UnescapeString(source(n)), "\n")
		w.note(n, name, "", "")
		if strings.TrimSpace(text) == "" {
			return nil
		}
		fence := strings.Repeat("`", max(3, longestRun(text, '`')+1))
		return []string{fence + "\n" + text + "\n" + fence}
	case "hr":
		w.note(n, name, "---", "")
		return []string{"---"}
	case "iframe", "video", "audio":
		if text := w.frame(n); text != "" {
			return []string{text}
		}
		return nil
	case "blockquote":
		w.note(n, name, "", "")
		inner := strings.Join(w.blocks(n.kids, at), "\n\n")
		if inner == "" {
			return nil
		}
		return []string{prefixed(inner, "> ", "> ")}
	case "details":
		return w.fold(n, at)
	case "dt":
		w.note(n, name, "", "")
		if text := w.wrap(n, "**", at); text != "" {
			return []string{text}
		}
		return nil
	case "li":
		w.note(n, name, "", "")
		return w.item(n, "- ", at)
	}
	if style := n.tag.attrs["style"]; style != "" || n.tag.attrs["align"] != "" || name == "center" {
		lost = "layout"
	}
	w.note(n, name, "", lost)
	return w.blocks(n.kids, at)
}

// fold writes a <details>, which has no counterpart: its summary as a heading where that
// takes in nothing that stands after it, and else in bold.
func (w *writer) fold(n *node, at place) []string {
	var summary *node
	var rest []*node
	for _, k := range n.kids {
		if summary == nil && k.is("summary") {
			summary = k
		} else {
			rest = append(rest, k)
		}
	}
	var out []string
	title := ""
	if summary != nil {
		head := at
		head.heading = true
		title = strings.TrimSpace(w.inline(summary.kids, head))
	}
	same := title != "" && n.open && strings.EqualFold(at.next, title)
	if len(rest) > 0 && !same { // the first line may say it again
		for _, k := range rest {
			if k.kind == restPiece {
				first, _, _ := strings.Cut(strings.TrimSpace(k.text), "\n")
				same = strings.HasPrefix(first, "#") && strings.EqualFold(strings.TrimSpace(strings.Trim(first, "# ")), title)
			}
			if k.kind != textPiece || strings.TrimSpace(k.text) != "" {
				break
			}
		}
	}
	if title != "" && !same {
		if at.last && !at.item && !at.cell {
			at.level = min(at.level+1, 6)
			title = strings.Repeat("#", at.level) + " " + title
		} else if strings.ContainsAny(title, "*") {
			title = strings.TrimSpace(title)
		} else {
			title = "**" + title + "**"
		}
		out = append(out, title)
		w.before = title
	}
	w.note(n, "details", title, "folding")
	return append(out, w.blocks(rest, at)...)
}

// list writes a <ul> or an <ol>.
func (w *writer) list(n *node, at place) []string {
	var items [][]string // each the lines of an item, and of the lists that follow it
	number := 1
	if v, err := strconv.Atoi(n.tag.attrs["start"]); err == nil && v >= 0 {
		number = v
	}
	for _, k := range n.kids {
		if k.kind != tagPiece && strings.TrimSpace(k.text) == "" || k.is("!") {
			continue
		}
		marker := "- "
		if n.is("ol") {
			marker = strconv.Itoa(number) + ". "
			number++
		}
		if !k.is("li") { // a list in a list, or text without its <li>
			k = &node{piece: piece{kind: tagPiece, line: k.line, tag: tag{name: "li"}}, kids: []*node{k}}
			if k.kids[0].is("ul", "ol") && len(items) > 0 {
				if inner := w.list(k.kids[0], at); len(inner) > 0 {
					items[len(items)-1] = append(items[len(items)-1], prefixed(inner[0], "  ", "  "))
				}
				continue
			}
		}
		if item := w.item(k, marker, at); item != nil {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return nil
	}
	return []string{strings.Join(slices.Concat(items...), "\n")}
}

func (w *writer) item(n *node, marker string, at place) []string {
	at.item = true
	parts := w.blocks(n.kids, at)
	if len(parts) == 0 {
		return nil
	}
	var text strings.Builder
	text.WriteString(parts[0])
	for i, p := range parts[1:] {
		gap := "\n\n"
		if listRe.MatchString(p) && !listRe.MatchString(parts[i]) {
			gap = "\n" // a list right under its text
		}
		text.WriteString(gap + p)
	}
	return []string{prefixed(text.String(), marker, strings.Repeat(" ", len(marker)))}
}

var listRe = regexp.MustCompile(`^(?:[-*+]|[0-9]{1,9}[.)]) `)

// prefixed puts first before the first line of text and other before the rest.
func prefixed(text, first, other string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		switch {
		case i == 0:
			lines[i] = first + l
		case l == "":
			lines[i] = strings.TrimRight(other, " ")
		default:
			lines[i] = other + l
		}
	}
	return strings.Join(lines, "\n")
}

// joinedColumns is how many columns joined cells may take. A few characters of HTML can ask
// for any number.
const joinedColumns = 100

// table writes a <table> as a pipe table.
func (w *writer) table(n *node, at place) []string {
	var rows [][]string
	var caption []string
	var stray []*node // what stands in no cell, which a browser shows above the table
	head, lost := false, ""
	down := map[int]int{} // columns that a cell above still takes, and for how many rows
	var walk func(*node)
	walk = func(n *node) {
		for _, k := range n.kids {
			switch {
			case k.is("caption"):
				caption = w.blocks(k.kids, at)
			case k.is("thead", "tbody", "tfoot"):
				walk(k)
			case k.is("tr"):
				var row []string
				first := len(rows) == 0
				over := func() {
					for down[len(row)] > 0 {
						down[len(row)]--
						row = append(row, "")
					}
				}
				for _, c := range k.kids {
					if !c.is("td", "th") {
						stray = append(stray, c)
						continue
					}
					over()
					if first && c.is("th") {
						head = true
					}
					wide, _ := strconv.Atoi(c.tag.attrs["colspan"])
					tall, _ := strconv.Atoi(c.tag.attrs["rowspan"])
					if wide > 1 || tall > 1 {
						lost = "joined cells"
					}
					text := w.cell(c)
					for i := range max(1, min(wide, joinedColumns-len(row))) {
						if tall > 1 && len(row) < joinedColumns {
							down[len(row)] = tall - 1
						}
						if i > 0 {
							text = ""
						}
						row = append(row, text)
					}
				}
				over()
				if len(row) > 0 {
					rows = append(rows, row)
				}
			default:
				stray = append(stray, k)
			}
		}
	}
	walk(n)
	caption = append(w.blocks(stray, at), caption...)
	w.note(n, "table", "", lost)
	if len(rows) == 0 {
		return caption
	}
	columns := 0
	for _, r := range rows {
		columns = max(columns, len(r))
	}
	if !head {
		rows = append([][]string{make([]string, columns)}, rows...)
	}
	var b strings.Builder
	for i, r := range rows {
		b.WriteByte('|')
		// GLFM adds the cells that a row lacks. They are written out for a reader of the
		// source, but not in a table too wide to read.
		wide := columns
		if i > 0 && columns > joinedColumns {
			wide = len(r)
		}
		for c := range wide {
			text := ""
			if c < len(r) {
				text = r[c]
			}
			if text != "" {
				b.WriteString(" " + text)
			}
			b.WriteString(" |")
		}
		b.WriteByte('\n')
		if i == 0 {
			b.WriteString("|" + strings.Repeat(" --- |", columns) + "\n")
		}
	}
	return append(caption, strings.TrimRight(b.String(), "\n"))
}

// cell is the content of a table cell, on one line.
func (w *writer) cell(n *node) string {
	at := place{cell: true, deep: true}
	was := w.before
	defer func() { w.before = was }()
	var parts []string
	for _, b := range w.blocks(n.kids, at) {
		for _, line := range strings.Split(b, "\n") {
			line = strings.TrimSpace(line)
			if m := listRe.FindString(line); m != "" && strings.HasPrefix(m, "- ") {
				line = "• " + line[2:]
			} else if m := headingRe.FindString(line); m != "" {
				line = "**" + strings.TrimSpace(line[len(m):]) + "**"
			}
			if line != "" {
				parts = append(parts, line)
			}
		}
	}
	return pipeRe.ReplaceAllString(strings.Join(parts, "<br>"), `$1\|`)
}

var (
	headingRe = regexp.MustCompile(`^#{1,6} `)
	pipeRe    = regexp.MustCompile(`(^|[^\\])\|`)
)

// frame writes what shows another page or a film as an image address.
func (w *writer) frame(n *node) string {
	a := n.tag.attrs
	src := strings.TrimSpace(a["src"])
	if src == "" {
		for _, k := range n.kids {
			if k.is("source") && src == "" {
				src = strings.TrimSpace(k.tag.attrs["src"])
			}
		}
	}
	if strings.HasPrefix(src, "//") {
		src = "https:" + src
	}
	dest, ok := destination(src)
	if !ok {
		w.note(n, n.tag.name, "", "it has no address")
		return ""
	}
	name := a["title"]
	if strings.TrimSpace(name) == "" {
		name = a["name"]
	}
	if strings.TrimSpace(name) == "" {
		name = CaptionBefore(w.before)
	}
	if strings.TrimSpace(name) == "" {
		if u, err := url.Parse(src); err == nil {
			name = u.Host
		}
	}
	text := "![" + EscapeText(name) + "](" + dest + sizeTitle(a["width"], a["height"], "", 0) + ")"
	w.note(n, n.tag.name, text, "")
	return text
}

// sizeTitle is GLFM's title for the size of an image, with a space before it. A width in
// percent is one of a page as wide as page, and says nothing when that is 0.
func sizeTitle(width, height, style string, page int) string {
	px := func(v string) int {
		v = strings.TrimSpace(v)
		if p, ok := strings.CutSuffix(v, "%"); ok {
			f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil || page <= 0 {
				return 0
			}
			return int(math.Round(f / 100 * float64(page)))
		}
		f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		if err != nil || f < 1 || f > 10000 {
			return 0
		}
		return int(math.Round(f))
	}
	percent := func(v string) bool { return strings.HasSuffix(strings.TrimSpace(v), "%") }
	if m := styleWidthRe.FindStringSubmatch(style); m != nil {
		width = m[1]
	}
	w, h := px(width), 0
	if !percent(height) { // of what is around the image, which has no height of its own
		h = px(height)
	}
	switch {
	case w > 0 && h > 0:
		return fmt.Sprintf(` "width=%d height=%d"`, w, h)
	case w > 0:
		return fmt.Sprintf(` "width=%d"`, w)
	case h > 0:
		return fmt.Sprintf(` "height=%d"`, h)
	}
	return ""
}

var styleWidthRe = regexp.MustCompile(`(?i)(?:^|;)\s*(?:max-)?width\s*:\s*([0-9.]+(?:px|%))`)

// inline writes nodes as text in one paragraph, or several where breaks part them.
func (w *writer) inline(nodes []*node, at place) string {
	var b []byte
	breaks, deep := 0, false
	var last *node   // the break written last
	idle := func() { // breaks at an end of a cell, which show nothing
		if breaks > 0 && at.cell && last.tag.raw == "<br>" {
			w.note(last, "br", "", "")
		}
	}
	put := func(text string) {
		if text == "" {
			return
		}
		if breaks > 0 {
			text = strings.TrimLeft(text, " \t\r\n")
			if text == "" {
				return
			}
			b = bytes.TrimRight(b, " \t\r\n")
			was := len(b)
			switch {
			case was == 0:
				idle()
			case at.heading:
				b = append(b, ' ')
			case at.cell:
				b = append(b, strings.Repeat("<br>", breaks)...)
			case breaks > 1 && !deep && !at.deep:
				b = append(b, "\n\n"...)
			default:
				if b[was-1] != '\\' {
					b = append(b, '\\')
				}
				b = append(b, '\n')
			}
			if was > 0 && !at.heading && !at.cell {
				text = plainStart(text)
			}
			breaks, deep = 0, false
		} else if len(b) == 0 || b[len(b)-1] == ' ' || b[len(b)-1] == '\n' {
			text = strings.TrimLeft(text, " ")
		}
		b = append(b, text...)
	}
	// after[i] is the character that follows the element i, 0 for none.
	after := make([]rune, len(nodes))
	next := rune(0)
	for i := len(nodes) - 1; i >= 0; i-- {
		after[i] = next
		if t := nodes[i].plain(); t != "" {
			next, _ = utf8.DecodeRuneInString(nodes[i].text + t)
		}
	}
	for i, n := range nodes {
		switch {
		case n.kind == markPiece:
			put(n.text)
		case n.kind == textPiece && n.tag.name == typed:
			w.changes = append(w.changes, Change{Line: n.line, Kind: "text", Old: n.text, New: `\` + n.text})
			put(`\` + n.text)
		case n.kind == textPiece:
			text := escapeLiteral(collapse(n.text))
			if len(bytes.TrimSpace(b)) == 0 {
				text = plainStart(strings.TrimLeft(text, " "))
			}
			put(text)
		case n.is("br"):
			breaks++
			last = n
			deep = deep || n.deep
			if raw := n.tag.raw; !at.cell || raw != "<br>" {
				w.note(n, "br", "", "")
			}
		default:
			put(w.element(n, at, b, after[i]))
		}
	}
	idle()
	text := strings.TrimRight(string(b), " \t\r\n")
	if !at.deep && len(nodes) > 0 && nodes[0].kind == tagPiece {
		text = plainStart(text) // what a tag stood before begins the paragraph now
	}
	if at.heading {
		text = strings.Join(strings.Fields(text), " ")
	}
	return text
}

// beforeMost is how much of what is written Element.Before holds, in bytes: a paragraph with
// thousands of elements would else be copied for each.
const beforeMost = 4096

// element writes one element inside of text. before is what is written already and next
// the character after the element, 0 for none.
func (w *writer) element(n *node, at place, before []byte, next rune) string {
	if w.opts.Element != nil {
		near := before[max(0, len(before)-beforeMost):]
		for len(near) > 0 && !utf8.RuneStart(near[0]) {
			near = near[1:]
		}
		if text, ok := w.own(n, at, string(near)); ok {
			return text
		}
	}
	prev, _ := utf8.DecodeLastRune(before)
	a := n.tag.attrs
	inside := at
	inside.deep = true
	switch name := n.tag.name; name {
	case "!":
		if body := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(n.tag.raw, "<!--"), "-->")); body != "" {
			w.note(n, "comment", "", "comment")
		} else {
			w.note(n, "comment", "", "")
		}
		return ""
	case "script", "style", "template", "svg":
		w.note(n, name, "", name)
		return ""
	case "b", "strong":
		w.note(n, name, "**", "")
		return w.mark(n, "**", inside, prev, next)
	case "i", "em", "cite", "var", "dfn":
		w.note(n, name, "*", "")
		return w.mark(n, "*", inside, prev, next)
	case "del", "s", "strike":
		w.note(n, name, "~~", "")
		return w.mark(n, "~~", inside, prev, next)
	case "code", "tt", "kbd", "samp":
		text := strings.Join(strings.Fields(html.UnescapeString(source(n))), " ")
		if text == "" {
			return ""
		}
		w.note(n, name, "`", "")
		return codeSpan(text)
	case "a":
		inner := w.inline(n.kids, inside)
		dest, ok := destination(strings.TrimSpace(a["href"]))
		switch {
		case !ok:
			w.note(n, "a", "", "anchor")
			return inner
		case strings.TrimSpace(inner) == "":
			w.note(n, "a", "", "a link without text")
			return ""
		}
		inner = autolinkRe.ReplaceAllString(inner, "$1")
		if linkInRe.MatchString(inner) { // a link that has one inside is no link in markdown
			w.note(n, "a", "", "the outer link of two")
			return inner
		}
		w.note(n, "a", "["+strings.TrimSpace(inner)+"]("+dest+")", "")
		return outside(inner, "[", "]("+dest+")")
	case "img":
		dest, ok := destination(strings.TrimSpace(a["src"]))
		if !ok {
			w.note(n, "img", "", "it has no address")
			return ""
		}
		text := "![" + EscapeText(a["alt"]) + "](" + dest + sizeTitle(a["width"], a["height"], a["style"], w.opts.PageWidth) + ")"
		w.note(n, "img", text, "")
		return text
	case "sup", "sub":
		inner := w.inline(n.kids, inside)
		if digits, ok := raise(inner, name == "sup"); ok {
			w.note(n, name, digits, "")
			return digits
		}
		if name == "sup" && powerRe.MatchString(strings.TrimSpace(inner)) {
			w.note(n, name, "^", "")
			return "^" + strings.TrimSpace(inner)
		}
		w.note(n, name, "", name)
		return inner
	case "q":
		w.note(n, name, "", "")
		return "“" + w.inline(n.kids, inside) + "”"
	case "wbr", "col", "source", "embed":
		w.note(n, name, "", "")
		return ""
	default:
		lost := ""
		switch {
		case name == "u" || name == "ins":
			lost = "underline"
		case name == "font" || a["style"] != "" || name == "small" || name == "big" || name == "mark":
			lost = "colour or size"
		}
		w.note(n, name, "", lost)
		return w.keepSpace(n.kids, inside)
	}
}

// keepSpace writes nodes with the space at their two ends, which inline takes away.
func (w *writer) keepSpace(nodes []*node, at place) string {
	text := w.inline(nodes, at)
	if text == "" || len(nodes) == 0 {
		return text
	}
	if t := nodes[0]; t.kind != tagPiece && startsWithSpace(t.text) {
		text = " " + text
	}
	if t := nodes[len(nodes)-1]; t.kind != tagPiece && endsWithSpace(t.text) {
		text += " "
	}
	return text
}

func startsWithSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

func endsWithSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}

func (w *writer) wrap(n *node, mark string, at place) string {
	return strings.TrimSpace(w.mark(n, mark, at, 0, 0))
}

// mark writes n's content between two marks, where markdown reads them as such. Where it
// would not, as in "a<b>(b)</b>c", the marks are left out.
func (w *writer) mark(n *node, mark string, at place, prev, next rune) string {
	inner := w.keepSpace(n.kids, at)
	text := strings.TrimSpace(inner)
	if text == "" {
		return inner
	}
	if startsWithSpace(inner) {
		prev = ' '
	}
	if endsWithSpace(inner) {
		next = ' '
	}
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	word := func(r rune) bool { return r != 0 && r != utf8.RuneError && !unicode.IsSpace(r) && !punct(r) }
	if word(prev) && punct(first) || word(next) && punct(last) || strings.Contains(text, "\n\n") ||
		strings.HasPrefix(text, mark) && strings.HasSuffix(text, mark) {
		if !strings.HasPrefix(text, mark) {
			w.changes[len(w.changes)-1].Lost = "emphasis"
		}
		return inner
	}
	return outside(inner, mark, mark)
}

func punct(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }

// outside puts open and shut around text, inside of the space at its ends.
func outside(text, open, shut string) string {
	core := strings.TrimSpace(text)
	i := strings.Index(text, core)
	return text[:i] + open + core + shut + text[i+len(core):]
}

// source is the text inside n as it is written, with its lines and without its tags.
func source(n *node) string {
	var b strings.Builder
	for _, k := range n.kids {
		if k.kind == markPiece {
			b.WriteString(unescapeRe.ReplaceAllString(k.text, "$1"))
		} else if k.kind != tagPiece {
			b.WriteString(k.text)
		} else if k.is("br") {
			b.WriteByte('\n')
		}
		b.WriteString(source(k))
	}
	return b.String()
}

// longestRun is how many c stand side by side in s at most.
func longestRun(s string, c byte) int {
	most, run := 0, 0
	for i := range len(s) {
		if s[i] != c {
			run = 0
			continue
		}
		run++
		most = max(most, run)
	}
	return most
}

func codeSpan(text string) string {
	fence := strings.Repeat("`", longestRun(text, '`')+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}
	return fence + text + fence
}

var (
	autolinkRe = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9+.-]*:[^<> ]*)>`)
	linkInRe   = regexp.MustCompile(`(?:^|[^!\\])\[[^\]]*\]\(`)
)

// Unicode's raised and lowered digits. It has signs too, which glimmer's font lacks.
const (
	raised  = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	lowered = "₀₁₂₃₄₅₆₇₈₉"
)

// raise writes digits raised, or else lowered. ok is false for any other text.
func raise(text string, up bool) (_ string, ok bool) {
	to := []rune(lowered)
	if up {
		to = []rune(raised)
	}
	var b strings.Builder
	for _, r := range strings.TrimSpace(text) {
		if r < '0' || r > '9' {
			return "", false
		}
		b.WriteRune(to[r-'0'])
	}
	return b.String(), b.Len() > 0
}

// powerRe is a raised number that raise cannot write. Without a sign for it, 10 to the
// power of -3 would read as 10-3.
var powerRe = regexp.MustCompile(`^[+−-][0-9]+$`)

// collapse makes every run of space one space.
func collapse(s string) string { return spaceRe.ReplaceAllString(s, " ") }

var spaceRe = regexp.MustCompile(`[ \t\r\n\f]+`)

// escapeLiteral escapes what markdown would read as more than text. s is HTML's: its
// character references mean the same in markdown.
func escapeLiteral(s string) string {
	var b strings.Builder
	for i, r := range s {
		switch r {
		case '\\', '[', ']', '`':
			b.WriteByte('\\')
		case '*', '_', '~':
			prev, _ := utf8.DecodeLastRuneInString(s[:i])
			next, _ := utf8.DecodeRuneInString(s[i+1:])
			alone := (i == 0 || unicode.IsSpace(prev)) && (i+1 == len(s) || unicode.IsSpace(next))
			inWord := r == '_' && i > 0 && i+1 < len(s) && !unicode.IsSpace(prev) && !punct(prev) && !unicode.IsSpace(next) && !punct(next)
			if !alone && !inWord && !(r == '~' && next != '~' && prev != '~') {
				b.WriteByte('\\')
			}
		case '<':
			if i+1 < len(s) && (s[i+1] == '/' || s[i+1] == '!' || s[i+1] == '?' || unicode.IsLetter(rune(s[i+1]))) {
				b.WriteByte('\\')
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

var (
	numberStartRe = regexp.MustCompile(`^([0-9]{1,9})([.)])(\s|$)`)
	blockStartRe  = regexp.MustCompile("^(?:[-+*](?:\\s|$)|>|#{1,6}(?:\\s|$)|```|~~~|[-=_*](?:[ \\t]*[-=_*]){2,}[ \\t]*(?:\\n|$)|=+[ \\t]*(?:\\n|$)|\\|)")
)

// plainStart keeps text, which begins a line, from being read as a list, a heading or
// another block.
func plainStart(text string) string {
	if m := numberStartRe.FindStringSubmatchIndex(text); m != nil {
		return text[:m[4]] + `\` + text[m[4]:]
	}
	if blockStartRe.MatchString(text) && !strings.HasPrefix(text, "**") {
		return `\` + text
	}
	return text
}

// EscapeText writes plain text as markdown that reads as it: for the text of a link, or
// the alt text of an image that [Options.Element] makes.
func EscapeText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case strings.IndexByte("\\[]*_`<|", c) >= 0, c == '&' && referenceRe.MatchString(s[i:]):
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var referenceRe = regexp.MustCompile(`^&#?[A-Za-z0-9]+;`)

// destination writes an address as markdown's destination of a link or an image.
func destination(address string) (string, bool) {
	if address == "" || strings.ContainsFunc(address, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return "", false
	}
	address = strings.NewReplacer("<", "%3C", ">", "%3E", `\`, `\\`).Replace(address)
	depth, balanced := 0, true
	for _, r := range address {
		if r == '(' {
			depth++
		} else if r == ')' {
			depth--
		}
		balanced = balanced && depth >= 0
	}
	if strings.ContainsFunc(address, unicode.IsSpace) || depth != 0 || !balanced {
		return "<" + address + ">", true
	}
	var b strings.Builder
	for i := 0; i < len(address); i++ {
		if address[i] == '&' && referenceRe.MatchString(address[i:]) {
			b.WriteByte('\\')
		}
		b.WriteByte(address[i])
	}
	return b.String(), true
}

var (
	linkEndRe  = regexp.MustCompile(`(?:^|[^!\\])\[((?:[^\[\]\\]|\\.)+)\]\((?:<[^<>]*>|[^()\s]|\([^()\s]*\))*(?:[ \t]+"[^"]*")?\)[*\s]*$`)
	titleRe    = regexp.MustCompile(`^(?:#{1,6} +(.+)|\*\*(.+)\*\*)$`)
	unescapeRe = regexp.MustCompile(`\\([!-/:-@\[-` + "`" + `{-~])`)
)

// CaptionBefore is the text of the link, the heading or the line in bold that markdown ends
// with, "" for none: what a page calls the picture or the frame that follows.
func CaptionBefore(markdown string) string {
	markdown = strings.TrimSpace(markdown)
	line := markdown[strings.LastIndexByte(markdown, '\n')+1:]
	text := ""
	if m := linkEndRe.FindStringSubmatch(line); m != nil {
		text = m[1]
	} else if m := titleRe.FindStringSubmatch(line); m != nil {
		text = m[1] + m[2]
	}
	return html.UnescapeString(unescapeRe.ReplaceAllString(strings.Trim(text, "* "), "$1"))
}

// lastHeading is the level of the last heading of markdown, 0 for none.
func lastHeading(markdown string) int {
	level, fenced := 0, false
	for _, l := range strings.Split(markdown, "\n") {
		if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
			fenced = !fenced
		}
		if m := headingRe.FindString(l); m != "" && !fenced {
			level = len(m) - 1
		}
	}
	return level
}
