package editors

import (
	"bytes"
	"regexp"
	"strings"
	"sync"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// cellBreakRe is the single copy of the <br> pattern: a table cell's only
// new-line marker. The display, edit and normalize codecs must agree on it.
var cellBreakRe = regexp.MustCompile(`(?i)<br[ \t]*/?>`)

// isCellBreakTag reports whether html is exactly one <br> tag, in any casing
// and with optional spaces or a slash.
func isCellBreakTag(html string) bool {
	loc := cellBreakRe.FindStringIndex(html)
	return loc != nil && loc[0] == 0 && loc[1] == len(html)
}

// IsTableCellBreak reports whether n is a raw embed carrying a <br> tag,
// which a table cell renders as a line break.
func IsTableCellBreak(n Node) bool {
	e, ok := n.(*EmbedNode)
	if !ok || e.Kind() != "raw" {
		return false
	}
	data, _ := e.Attr(rawDataAttr).(string)
	return isCellBreakTag(data)
}

const cellDisplayCacheLimit = 4096

var (
	cellDisplayMu    sync.Mutex
	cellDisplayCache = make(map[string]string)
)

// cellDisplayText returns the text the grid shows for a cell source.
// Memoised because the grid asks for it on every op, undo, redo and serialize.
func cellDisplayText(src string) string {
	cellDisplayMu.Lock()
	if display, ok := cellDisplayCache[src]; ok {
		cellDisplayMu.Unlock()
		return display
	}
	cellDisplayMu.Unlock()

	display := computeCellDisplayText(src)

	cellDisplayMu.Lock()
	if len(cellDisplayCache) >= cellDisplayCacheLimit {
		cellDisplayCache = make(map[string]string)
	}
	cellDisplayCache[src] = display
	cellDisplayMu.Unlock()
	return display
}

// computeCellDisplayText parses the cell as a one-column GFM table so the
// display text follows goldmark's inline parsing rather than ad-hoc scanning.
func computeCellDisplayText(src string) string {
	srcB := []byte("| h |\n| --- |\n| " + src + " |\n")
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	root := md.Parser().Parse(text.NewReader(srcB))

	var b strings.Builder
	table, ok := root.FirstChild().(*east.Table)
	if !ok {
		return ""
	}
	body := table.FirstChild()
	if body == nil {
		return ""
	}
	body = body.NextSibling()
	if body == nil {
		return ""
	}
	cell := body.FirstChild()
	if cell == nil {
		return ""
	}
	walkCellInline(&b, cell, srcB)
	return b.String()
}

func walkCellInline(b *strings.Builder, n gast.Node, src []byte) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		appendCellInline(b, c, src)
	}
}

func appendCellInline(b *strings.Builder, n gast.Node, src []byte) {
	switch v := n.(type) {
	case *gast.Text:
		b.WriteString(unescapeCellText(string(v.Segment.Value(src))))
	case *gast.String:
		b.WriteString(unescapeCellText(string(v.Value)))
	case *gast.CodeSpan:
		// Code-span content is literal: no backslash unescaping.
		b.WriteString(inlineText(v, src))
	case *gast.RawHTML:
		raw := string(v.Text(src))
		if isCellBreakTag(raw) {
			b.WriteByte('\n')
		} else {
			b.WriteString(raw)
		}
	case *gast.AutoLink:
		b.WriteString(string(v.Label(src)))
	default:
		// Marks (emphasis, strong, strike, link) are dropped; descend for
		// their text, and skip leaf nodes such as task checkboxes.
		walkCellInline(b, v, src)
	}
}

// unescapeCellText removes CommonMark backslash escapes (a backslash before
// an ASCII punctuation character) that goldmark keeps verbatim in text nodes.
func unescapeCellText(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && isASCIIPunctuation(s[i+1]) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isASCIIPunctuation(c byte) bool {
	return (c >= '!' && c <= '/') || (c >= ':' && c <= '@') ||
		(c >= '[' && c <= '`') || (c >= '{' && c <= '~')
}

// encodeCellEdit turns the text a user edits in a grid cell into its markdown
// cell source: a pipe is escaped and a newline becomes <br>, doubling any
// preceding backslash run so cellEditValue can invert the escapes exactly.
func encodeCellEdit(v string) string {
	var b strings.Builder
	pending := 0
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case '\\':
			pending++
		case '|':
			b.WriteString(strings.Repeat(`\`, 2*pending+1))
			b.WriteByte('|')
			pending = 0
		case '\n':
			b.WriteString(strings.Repeat(`\`, 2*pending))
			b.WriteString("<br>")
			pending = 0
		default:
			if pending > 0 {
				b.WriteString(strings.Repeat(`\`, pending))
				pending = 0
			}
			b.WriteByte(v[i])
		}
	}
	if pending > 0 {
		b.WriteString(strings.Repeat(`\`, pending))
	}
	return b.String()
}

// cellEditValue turns a markdown cell source back into the text the user
// edits, inverting encodeCellEdit's pipe and <br> escapes. Code spans get no
// special case, so a newline inside one round-trips as <br> text.
func cellEditValue(src string) string {
	var b strings.Builder
	for i := 0; i < len(src); {
		if src[i] == '\\' {
			j := i
			for j < len(src) && src[j] == '\\' {
				j++
			}
			k := j - i
			if j < len(src) && src[j] == '|' {
				if k%2 == 1 {
					b.WriteString(strings.Repeat(`\`, k/2))
					b.WriteByte('|')
				} else {
					b.WriteString(src[i:j])
					b.WriteByte('|')
				}
				i = j + 1
				continue
			}
			if loc := cellBreakRe.FindStringIndex(src[j:]); loc != nil && loc[0] == 0 {
				if k%2 == 0 {
					b.WriteString(strings.Repeat(`\`, k/2))
					b.WriteByte('\n')
				} else {
					b.WriteString(src[i:j])
					b.WriteString(src[j : j+loc[1]])
				}
				i = j + loc[1]
				continue
			}
			b.WriteString(src[i:j])
			i = j
			continue
		}
		if src[i] == '|' {
			b.WriteByte('|')
			i++
			continue
		}
		if loc := cellBreakRe.FindStringIndex(src[i:]); loc != nil && loc[0] == 0 {
			b.WriteByte('\n')
			i += loc[1]
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

// normalizeCell brings a grid cell into the codec's canonical pair: md is a
// valid one-cell source and plain is its display text. Plain-only cells encode
// from their display text; markdown handed in from another reader has its
// unescaped pipes escaped and its newlines turned into <br>.
func normalizeCell(c gridCell) gridCell {
	if c.md == "" {
		if c.plain != "" {
			c.md = encodeCellEdit(c.plain)
		}
		return c
	}
	c.md = normalizeCellSource(c.md)
	c.plain = cellDisplayText(c.md)
	return c
}

// normalizeCellSource makes a markdown cell source hold one table column:
// an even backslash run before a pipe gains a backslash, and a newline
// becomes <br> with a backslash added when an odd run precedes it.
func normalizeCellSource(md string) string {
	var b strings.Builder
	pending := 0
	for i := 0; i < len(md); i++ {
		switch md[i] {
		case '\\':
			pending++
		case '|':
			if pending%2 == 0 {
				pending++
			}
			b.WriteString(strings.Repeat(`\`, pending))
			b.WriteByte('|')
			pending = 0
		case '\n':
			if pending%2 == 1 {
				pending++
			}
			b.WriteString(strings.Repeat(`\`, pending))
			b.WriteString("<br>")
			pending = 0
		default:
			if pending > 0 {
				b.WriteString(strings.Repeat(`\`, pending))
				pending = 0
			}
			b.WriteByte(md[i])
		}
	}
	if pending > 0 {
		b.WriteString(strings.Repeat(`\`, pending))
	}
	return b.String()
}

// inlineCellReferences is a cell's source with the address of every reference
// link and picture (`![][pier]`) written in it (`![](pier.png)`). A document
// does not keep the definitions the references point to, so a cell that kept
// the reference would lose the link or the picture on the next save.
func inlineCellReferences(cell gast.Node, src []byte, seg text.Segment) string {
	type edit struct {
		from, to int
		with     string
	}
	var edits []edit
	_ = gast.Walk(cell, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if entering { // leaving: an inner reference comes before the outer one's end
			return gast.WalkContinue, nil
		}
		var ref *gast.ReferenceLink
		var dest, title []byte
		open := 1
		switch v := n.(type) {
		case *gast.Link:
			ref, dest, title = v.Reference, v.Destination, v.Title
		case *gast.Image:
			ref, dest, title = v.Reference, v.Destination, v.Title
			open = 2
		}
		if ref == nil || n.Pos() < seg.Start {
			return gast.WalkContinue, nil
		}
		// Where the text of the link ends, and where the reference does.
		from, to := n.Pos()+open+len(ref.Value), 0
		switch ref.Type {
		case gast.ReferenceLinkShortcut:
			to = from + 1
		case gast.ReferenceLinkCollapsed:
			to = from + 1 + bytes.IndexByte(src[min(from+1, seg.Stop):seg.Stop], ']') + 1
		default:
			from = n.Pos() + open
			if len(edits) > 0 {
				from = max(from, edits[len(edits)-1].to)
			}
			i := bytes.Index(src[from:seg.Stop], []byte("]["+string(ref.Value)+"]"))
			if i < 0 {
				return gast.WalkContinue, nil
			}
			from += i
			to = from + len(ref.Value) + 3
		}
		if to > seg.Stop || src[from] != ']' {
			return gast.WalkContinue, nil
		}
		with := "](" + linkDestinationFor(string(dest))
		if len(title) > 0 {
			with += " " + quoteTitle(string(title))
		}
		// A pipe of the definition ends the cell; one of the row is escaped.
		with = strings.ReplaceAll(strings.ReplaceAll(with, `\|`, "|"), "|", `\|`)
		edits = append(edits, edit{from, to, with + ")"})
		return gast.WalkContinue, nil
	})
	var b strings.Builder
	at := seg.Start
	for _, e := range edits {
		if e.from < at {
			continue
		}
		b.Write(src[at:e.from])
		b.WriteString(e.with)
		at = e.to
	}
	b.Write(src[at:seg.Stop])
	return b.String()
}
