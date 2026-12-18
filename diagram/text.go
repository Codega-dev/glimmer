package diagram

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Text is a label as the codec holds it.
type Text struct {
	// Raw is the label text as written, markup included; a codec decides what
	// of the surrounding quoting it strips. Lines reads only Raw.
	Raw string
	// Markdown marks a Mermaid markdown string: `**bold**` and `*italic*`
	// apply, and nothing else in it is markdown.
	Markdown bool
}

// Run is a stretch of label text with one set of attributes.
type Run struct {
	Text         string
	Bold, Italic bool
	Super, Sub   bool
	Href         string
}

// Plain returns the label with markup resolved and lines joined by "\n".
func (t Text) Plain() string {
	var b strings.Builder
	for i, line := range t.Lines() {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, r := range line {
			b.WriteString(r.Text)
		}
	}
	return b.String()
}

var (
	// Mermaid's lineBreakRegex, case-insensitive.
	breakRe = regexp.MustCompile(`(?i)<br\s*/?>|\\n|\r\n|\n|\r`)
	// A tag is `<` then a letter or `/`: a bare `a < b` is text, not markup.
	tagRe  = regexp.MustCompile(`^<(/?)([a-zA-Z][a-zA-Z0-9]*)((?:\s[^>]*)?)>`)
	hrefRe = regexp.MustCompile(`(?i)href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	// Mermaid entity codes: #quot; and #35; (decimal).
	entityRe = regexp.MustCompile(`#([a-zA-Z][a-zA-Z0-9]*|[0-9]+);`)
)

// Lines parses the label into display lines of runs. It is the view's reading
// only; Raw is never altered. glimmer draws no HTML, so an unknown tag is
// dropped and its text kept.
func (t Text) Lines() [][]Run {
	var out [][]Run
	pieces := splitKeep(t.Raw)
	// Attribute state carries across a break: `<b>a<br>b</b>` bolds both lines.
	var st runState
	for _, p := range pieces {
		out = append(out, st.parseLine(p, t.Markdown))
	}
	return out
}

func splitKeep(s string) []string {
	var out []string
	last := 0
	for _, loc := range breakRe.FindAllStringIndex(s, -1) {
		out = append(out, s[last:loc[0]])
		last = loc[1]
	}
	return append(out, s[last:])
}

type runState struct {
	bold, italic, sup, sub int
	hrefs                  []string
}

func (st *runState) cur(text string) Run {
	r := Run{Text: text, Bold: st.bold > 0, Italic: st.italic > 0, Super: st.sup > 0, Sub: st.sub > 0}
	if n := len(st.hrefs); n > 0 {
		r.Href = st.hrefs[n-1]
	}
	return r
}

func (st *runState) parseLine(line string, md bool) []Run {
	var runs []Run
	var buf strings.Builder
	mdBold, mdItalic := false, false
	flush := func() {
		if buf.Len() == 0 {
			return
		}
		r := st.cur(decodeEntities(buf.String()))
		r.Bold = r.Bold || mdBold
		r.Italic = r.Italic || mdItalic
		buf.Reset()
		if n := len(runs); n > 0 && sameAttrs(runs[n-1], r) {
			runs[n-1].Text += r.Text
			return
		}
		runs = append(runs, r)
	}
	for i := 0; i < len(line); {
		c := line[i]
		if c == '<' {
			if m := tagRe.FindStringSubmatch(line[i:]); m != nil {
				flush()
				st.tag(strings.ToLower(m[2]), m[1] == "/", m[3])
				i += len(m[0])
				continue
			}
		}
		if md && (c == '*' || c == '_') {
			dbl := i+1 < len(line) && line[i+1] == c
			delim := string(c)
			if dbl {
				delim += delim
			}
			if on, ok := mdToggle(line, i, delim, dbl, mdBold, mdItalic); ok {
				flush()
				if dbl {
					mdBold = on
				} else {
					mdItalic = on
				}
				i += len(delim)
				continue
			}
		}
		buf.WriteByte(c)
		i++
	}
	flush()
	return runs
}

// mdToggle decides whether the delimiter at i opens or closes emphasis, and
// the state it leaves. A `_` inside a word is literal (snake_case), and an
// opener with no closer later in the line is literal text.
func mdToggle(line string, i int, delim string, dbl, bold, italic bool) (on, ok bool) {
	active := italic
	if dbl {
		active = bold
	}
	prev, next := byte(' '), byte(' ')
	if i > 0 {
		prev = line[i-1]
	}
	if j := i + len(delim); j < len(line) {
		next = line[j]
	}
	word := func(b byte) bool {
		return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	if delim[0] == '_' && word(prev) && word(next) {
		return false, false
	}
	if active {
		if prev == ' ' {
			return false, false
		}
		return false, true
	}
	if next == ' ' || !strings.Contains(line[i+len(delim):], delim) {
		return false, false
	}
	return true, true
}

func sameAttrs(a, b Run) bool {
	return a.Bold == b.Bold && a.Italic == b.Italic && a.Super == b.Super && a.Sub == b.Sub && a.Href == b.Href
}

func (st *runState) tag(name string, closing bool, attrs string) {
	delta := 1
	if closing {
		delta = -1
	}
	add := func(p *int) {
		if *p+delta >= 0 {
			*p += delta
		}
	}
	switch name {
	case "b", "strong":
		add(&st.bold)
	case "i", "em":
		add(&st.italic)
	case "sup":
		add(&st.sup)
	case "sub":
		add(&st.sub)
	case "a":
		switch {
		case closing && len(st.hrefs) > 0:
			st.hrefs = st.hrefs[:len(st.hrefs)-1]
		case !closing:
			href := ""
			if m := hrefRe.FindStringSubmatch(attrs); m != nil {
				href = m[1] + m[2] + m[3]
			}
			st.hrefs = append(st.hrefs, decodeEntities(href))
		}
	}
	// Any other tag is dropped; its text is kept by the caller.
}

// DecodeEntities resolves the entities a label may hold, HTML (`&amp;`) and
// Mermaid's (`#quot;`, `#35;`), for text a view draws as written, with no
// markup reading, such as a class member.
func DecodeEntities(s string) string { return decodeEntities(s) }

// decodeEntities resolves HTML entities (&amp; &#35;) and then Mermaid codes
// (#quot; #35;). HTML goes first: `&#35;` contains the Mermaid pattern `#35;`,
// and the other order would mangle it to `&#`.
func decodeEntities(s string) string {
	if strings.ContainsRune(s, '&') {
		s = html.UnescapeString(s)
	}
	if !strings.ContainsRune(s, '#') {
		return s
	}
	return entityRe.ReplaceAllStringFunc(s, func(m string) string {
		body := m[1 : len(m)-1]
		if n, err := strconv.Atoi(body); err == nil {
			if n > 0 && n <= 0x10FFFF {
				return string(rune(n))
			}
			return m
		}
		if d := html.UnescapeString("&" + body + ";"); d != "&"+body+";" {
			return d
		}
		return m
	})
}
