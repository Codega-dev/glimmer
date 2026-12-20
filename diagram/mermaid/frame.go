package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// region is a stretch of the source the framing consumed before any kind's
// reader saw it, in source offsets.
type region struct {
	start, end int
	kind       string // "frontmatter" or "directive"
}

// frame is the framing of one diagram text: what Mermaid does to its input
// before a grammar sees it, with every byte of the result tied to its source
// offset. The passes and their order are Mermaid 12.4.1's preprocess.ts and
// Diagram.fromText: CRLF and tag-attribute quotes, front matter, directives,
// comment lines, entity codes, and the newline appended to the end.
type frame struct {
	src string
	// pre is the text after comment removal, the text kind detection starts from.
	pre string
	// text is what the lexers read. It ends with the appended newline.
	text    *buf
	regions []region
	// title and frontmatter come from the YAML front matter; frontmatter is
	// its body, whole, and hasFrontmatter says whether there was a block.
	title          string
	frontmatter    string
	hasFrontmatter bool
	// inits are the `%%{...}%%` directives, raw, in order.
	inits []string
}

var (
	tagRe       = regexp.MustCompile(`<(\w+)([^>]*)>`)
	tagAttrRe   = regexp.MustCompile(`="([^"]*)"`)
	styleLineRe = regexp.MustCompile(`style.*:\S*#.*;`)
	classLineRe = regexp.MustCompile(`classDef.*:\S*#.*;`)
	entityRe    = regexp.MustCompile(`#\w+;`)
)

// newFrame runs the shared preprocessing over src.
func newFrame(src string) *frame {
	f := &frame{src: src}

	var edits []edit
	for i := 0; i < len(src); i++ {
		if src[i] != '\r' {
			continue
		}
		if i+1 < len(src) && src[i+1] == '\n' {
			edits = append(edits, edit{i, i + 1, ""})
		} else {
			edits = append(edits, edit{i, i + 1, "\n"})
		}
	}
	x := newBuf(src).apply(edits)

	// Mermaid rewrites double-quoted tag attributes to single quotes so a
	// quoted label can hold them. The rewrite keeps every length.
	s := string(x.b)
	for _, m := range tagRe.FindAllStringSubmatchIndex(s, -1) {
		attrs := s[m[4]:m[5]]
		for _, am := range tagAttrRe.FindAllStringIndex(attrs, -1) {
			x.b[m[4]+am[0]+1] = '\''
			x.b[m[4]+am[1]-1] = '\''
		}
	}

	s = string(x.b)
	if indent, body, n, ok := matchFrontMatter(s); ok {
		f.hasFrontmatter = true
		f.frontmatter = dedent(body, indent)
		f.title = yamlTitle(f.frontmatter)
		f.regions = append(f.regions, region{0, x.o[n], "frontmatter"})
		x = x.apply([]edit{{0, n, ""}})
	}

	s = string(x.b)
	edits = edits[:0]
	for i := 0; ; {
		j := strings.Index(s[i:], "%%{")
		if j < 0 {
			break
		}
		a := i + j
		k := spaceRunEnd(s, a+3)
		if k >= len(s) || !isWordByte(s[k]) {
			i = a + 3
			continue
		}
		e := strings.Index(s[k:], "}%%")
		if e < 0 {
			i = a + 3
			continue
		}
		end := k + e + 3
		f.inits = append(f.inits, s[a:end])
		f.regions = append(f.regions, region{x.o[a], x.o[end], "directive"})
		edits = append(edits, edit{a, end, ""})
		i = end
	}
	x = x.apply(edits)

	x = x.apply(commentEdits(string(x.b)))
	x = x.apply([]edit{{0, spaceRunEnd(string(x.b), 0), ""}})
	f.pre = string(x.b)

	// encodeEntities: a trailing `;` after a colour in a style or classDef
	// line is dropped, and `#name;` becomes a marker with no `;` or `#`.
	for _, re := range []*regexp.Regexp{styleLineRe, classLineRe} {
		var cuts []edit
		for _, m := range re.FindAllStringIndex(string(x.b), -1) {
			cuts = append(cuts, edit{m[1] - 1, m[1], ""})
		}
		x = x.apply(cuts)
	}
	var ents []edit
	for _, m := range entityRe.FindAllStringIndex(string(x.b), -1) {
		inner := string(x.b[m[0]+1 : m[1]-1])
		mark := "ﬂ°" + inner + "¶ß"
		if isDigits(inner) {
			mark = "ﬂ°°" + inner + "¶ß"
		}
		ents = append(ents, edit{m[0], m[1], mark})
	}
	x = x.apply(ents)
	f.text = x.apply([]edit{{len(x.b), len(x.b), "\n"}})
	return f
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// decodeEntities turns the markers encodeEntities made back into the `#name;`
// the author wrote.
func decodeEntities(s string) string {
	if !strings.Contains(s, "ﬂ°") {
		return s
	}
	s = strings.ReplaceAll(s, "ﬂ°°", "#")
	s = strings.ReplaceAll(s, "ﬂ°", "#")
	return strings.ReplaceAll(s, "¶ß", ";")
}

// commentEdits finds what Mermaid's cleanupComments removes:
// `/^\s*%%(?!{)[^\n]+\n?/gm`, a line starting `%%` (not `%%{`) with at least
// one more character, together with the blank lines before it. A `%%` after
// other text on its line is not a comment, and a bare `%%` line is not removed.
func commentEdits(s string) []edit {
	var out []edit
	p := 0
	for p <= len(s) {
		if p == 0 || s[p-1] == '\n' {
			q := spaceRunEnd(s, p)
			if strings.HasPrefix(s[q:], "%%") && q+2 < len(s) && s[q+2] != '{' && s[q+2] != '\n' {
				e := len(s)
				if i := strings.IndexByte(s[q+2:], '\n'); i >= 0 {
					e = q + 2 + i + 1
				}
				out = append(out, edit{p, e, ""})
				p = e
				continue
			}
		}
		i := strings.IndexByte(s[p:], '\n')
		if i < 0 {
			break
		}
		p += i + 1
	}
	return out
}

func isLineBreak(c byte) bool { return c == '\n' || c == '\r' }

// lastLineBreakInSpaceRun is the index of the last line break in the run of
// whitespace starting at from, or -1 when the run has none.
func lastLineBreakInSpaceRun(text string, from int) int {
	idx := -1
	for i := from; i < len(text); {
		r, n := utf8.DecodeRuneInString(text[i:])
		if !isJSSpace(r) {
			break
		}
		if r == '\n' || r == '\r' {
			idx = i
		}
		i += n
	}
	return idx
}

// matchFrontMatter is Mermaid's matchFrontMatter: a `---` fence, a body, and a
// closing fence at the same indent followed by a line break. length counts the
// whole block and the whitespace after it.
func matchFrontMatter(text string) (indent, body string, length int, ok bool) {
	cursor := 0
	for cursor < len(text) {
		r, n := utf8.DecodeRuneInString(text[cursor:])
		if !isJSSpace(r) || r == '\n' || r == '\r' {
			break
		}
		cursor += n
	}
	indent = text[:cursor]
	if !strings.HasPrefix(text[cursor:], "---") {
		return
	}
	var openingEnds []int
	for i := cursor + 3; i < len(text); {
		r, n := utf8.DecodeRuneInString(text[i:])
		if !isJSSpace(r) {
			break
		}
		if r == '\n' || r == '\r' {
			openingEnds = append(openingEnds, i)
		}
		i += n
	}
	if len(openingEnds) == 0 {
		return
	}
	fence := indent + "---"
	closingEnd := func(i int) int {
		if i < len(text) && isLineBreak(text[i]) && strings.HasPrefix(text[i+1:], fence) {
			return lastLineBreakInSpaceRun(text, i+1+len(fence))
		}
		return -1
	}
	lastClosing := -1
	for i := openingEnds[0] + 1; i < len(text); i++ {
		if closingEnd(i) != -1 {
			lastClosing = i
		}
	}
	if lastClosing == -1 {
		return
	}
	openingEnd := openingEnds[0]
	for _, c := range openingEnds {
		if c < lastClosing {
			openingEnd = c
		}
	}
	bodyStart := openingEnd + 1
	for i := bodyStart; i <= lastClosing; i++ {
		if end := closingEnd(i); end != -1 {
			return indent, text[bodyStart:i], end + 1, true
		}
	}
	return
}

func dedent(body, indent string) string {
	if indent == "" {
		return body
	}
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, indent)
	}
	return strings.Join(lines, "\n")
}

// yamlTitle reads a top-level `title:` scalar. It is not a YAML parser: the
// other keys travel with the body untouched.
func yamlTitle(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, "\r")
		rest, ok := strings.CutPrefix(line, "title:")
		if !ok {
			continue
		}
		v := strings.TrimSpace(rest)
		switch {
		case strings.HasPrefix(v, `"`):
			return unquoteDouble(v)
		case strings.HasPrefix(v, "'"):
			end := strings.LastIndexByte(v, '\'')
			if end <= 0 {
				return v[1:]
			}
			return strings.ReplaceAll(v[1:end], "''", "'")
		}
		if i := strings.Index(v, " #"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		return v
	}
	return ""
}

// unquoteDouble reads a double-quoted YAML/JSON scalar's common escapes.
func unquoteDouble(v string) string {
	var b strings.Builder
	for i := 1; i < len(v); i++ {
		c := v[i]
		switch {
		case c == '"':
			return b.String()
		case c == '\\' && i+1 < len(v):
			i++
			switch v[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(v[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
