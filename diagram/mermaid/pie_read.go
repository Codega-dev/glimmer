package mermaid

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindPie, readPie) }

// readPie reads a `pie` document per pie.langium (and the common grammar it
// imports) and pieDb.ts at Mermaid 12.4.1.
//
// The model follows the database, not the statements:
//   - `showData` after the keyword is Pie.ShowData;
//   - a slice is a PieSlice with the number as written beside its value, in
//     the order of the text; its label has its quotes and escapes resolved
//     (`\"` is a quote, `\n` a line break);
//   - `title`, `accTitle` and `accDescr` (a line, or a braced block) are the
//     document's; when one is given twice the last wins, and an earlier one
//     is a statement with no facet.
//
// Mermaid's database has habits the reader keeps:
//   - a second slice with a label the chart already has changes nothing, and
//     is a raw statement;
//   - a negative value is an error in the database, so the slice is raw (a
//     zero or `-0` is fine);
//   - the grammar wants a line break after every statement, so only the
//     header's own line can hold more than one: `pie showData title Pets`.
//
// A statement the grammar does not accept (`"a" : 1.`, `title` run into a
// word, a stray word) is a raw statement spanning its line; the rest still
// reads, where Mermaid would reject the whole text.
func readPie(f *frame, d *diagram.Doc) []core {
	d.Pie = &diagram.Pie{}
	t := string(f.text.b)
	p := &pieParser{f: f, t: t}
	if !p.header() {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	p.body(d)
	p.settings(d.Pie)
	return p.cores
}

type pieParser struct {
	f        *frame
	t        string
	pos      int
	cores    []core
	showData bool
}

// srcAt is the source offset of text position i.
func (p *pieParser) srcAt(i int) int {
	if i >= len(p.f.text.o) {
		return len(p.f.src)
	}
	return min(p.f.text.o[i], len(p.f.src))
}

// srcEnd is the source offset just after the text byte before position i.
func (p *pieParser) srcEnd(i int) int {
	if i <= 0 {
		return 0
	}
	return min(p.f.text.o[i-1]+1, len(p.f.src))
}

// hidden skips the spaces and tabs the grammar ignores and a `%%` comment to
// the end of its line.
func (p *pieParser) hidden() {
	for p.pos < len(p.t) {
		switch c := p.t[p.pos]; {
		case c == ' ' || c == '\t':
			p.pos++
		case c == '%' && strings.HasPrefix(p.t[p.pos:], "%%"):
			for p.pos < len(p.t) && p.t[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

// keywordAt reports whether the text at pos is word followed by white space,
// the end of the text, or a comment: the grammar's keyword boundary.
func (p *pieParser) keywordAt(word string) bool {
	if !strings.HasPrefix(p.t[p.pos:], word) {
		return false
	}
	rest := p.t[p.pos+len(word):]
	if rest == "" || strings.HasPrefix(rest, "%%") {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return isJSSpace(r)
}

// header reads `pie` and `showData`. False when the text does not start with
// the keyword.
func (p *pieParser) header() bool {
	if !p.keywordAt("pie") {
		return false
	}
	start := p.pos
	p.pos += 3
	end := p.pos
	p.hidden()
	show := false
	if p.keywordAt("showData") {
		p.pos += len("showData")
		end = p.pos
		show = true
		p.hidden()
	}
	p.cores = append(p.cores, core{start: p.srcAt(start), end: p.stmtEnd(end),
		kind: "header", refs: []diagram.Ref{{Elem: "doc", Part: "showData"}}})
	p.showData = show
	return true
}

// stmtEnd is where a statement that ends at text position tokEnd ends in the
// source: after the line break that follows it (a comment before the break is
// part of the statement), or at the token when another statement follows on
// the same line. p.pos is just after the hidden text that follows the token.
func (p *pieParser) stmtEnd(tokEnd int) int {
	if p.pos >= len(p.t) || p.t[p.pos] == '\n' {
		return p.srcEnd(min(p.pos+1, len(p.t)))
	}
	return p.srcEnd(tokEnd)
}

var (
	pieTitleSpaceRe = regexp.MustCompile(`[\t ]{2,}`)
	pieBlockLeadRe  = regexp.MustCompile(`(?m)^[` + jsSpace + `]*`)
	pieBlockTrailRe = regexp.MustCompile(`(?m)[` + jsSpace + `]+$`)
	pieBlockBlankRe = regexp.MustCompile(`[\n\r]{2,}`)
)

// lineToken reads `keyword` (then a colon, when colon is set) and a value to the end of the line, the
// value cut at the first `%%`. ok is false when the text there is not this
// token. end is the position after the token.
func (p *pieParser) lineToken(keyword string, colon bool) (value string, end int, ok bool) {
	i := p.pos + len(keyword)
	if !strings.HasPrefix(p.t[p.pos:], keyword) {
		return "", 0, false
	}
	if colon {
		for i < len(p.t) && (p.t[i] == ' ' || p.t[i] == '\t') {
			i++
		}
		if i >= len(p.t) || p.t[i] != ':' {
			return "", 0, false
		}
		i++
	} else if i < len(p.t) && p.t[i] != ' ' && p.t[i] != '\t' && p.t[i] != '\n' && !strings.HasPrefix(p.t[i:], "%%") {
		// `titleX` lexes as the token `title` and then a stray `X`.
		return "", 0, false
	}
	j := i
	for j < len(p.t) && p.t[j] != '\n' {
		if strings.HasPrefix(p.t[j:], "%%") {
			break
		}
		j++
	}
	v := p.t[i:j]
	return decodeEntities(strings.TrimSpace(pieTitleSpaceRe.ReplaceAllString(strings.TrimSpace(v), " "))), j, true
}

// block reads `accDescr {...}`.
func (p *pieParser) block() (value string, end int, ok bool) {
	i := p.pos + len("accDescr")
	if !strings.HasPrefix(p.t[p.pos:], "accDescr") {
		return "", 0, false
	}
	for i < len(p.t) && strings.ContainsRune(jsSpaceChars, rune(p.t[i])) {
		i++
	}
	if i >= len(p.t) || p.t[i] != '{' {
		return "", 0, false
	}
	e := strings.IndexByte(p.t[i+1:], '}')
	if e < 0 {
		return "", 0, false
	}
	body := p.t[i+1 : i+1+e]
	body = pieBlockLeadRe.ReplaceAllString(body, "")
	body = pieBlockTrailRe.ReplaceAllString(body, "")
	body = pieTitleSpaceRe.ReplaceAllString(body, " ")
	body = pieBlockBlankRe.ReplaceAllString(body, "\n")
	return decodeEntities(body), i + 1 + e + 1, true
}

const jsSpaceChars = " \t\n\v\f\r"

// stringToken reads a quoted string at pos: `"..."` or `'...'` with
// backslash escapes, line breaks allowed. Returns the label and the position
// after the closing quote.
func (p *pieParser) stringToken() (label string, end int, ok bool) {
	if p.pos >= len(p.t) || (p.t[p.pos] != '"' && p.t[p.pos] != '\'') {
		return "", 0, false
	}
	q := p.t[p.pos]
	var b strings.Builder
	for i := p.pos + 1; i < len(p.t); i++ {
		c := p.t[i]
		switch {
		case c == q:
			return decodeEntities(b.String()), i + 1, true
		case c == '\\':
			i++
			if i >= len(p.t) || p.t[i] == '\n' {
				return "", 0, false
			}
			r, n := utf8.DecodeRuneInString(p.t[i:])
			switch r {
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'v':
				b.WriteByte('\v')
			case '0':
				b.WriteByte(0)
			default:
				b.WriteRune(r)
			}
			i += n - 1
		default:
			b.WriteByte(c)
		}
	}
	return "", 0, false
}

// numberToken reads a slice's number: an optional minus, then digits with a
// fraction, or `0`, or digits starting 1-9; never followed by a point.
func (p *pieParser) numberToken() (text string, end int, ok bool) {
	i := p.pos
	if i < len(p.t) && p.t[i] == '-' {
		i++
	}
	digits := func(from int) int {
		for from < len(p.t) && p.t[from] >= '0' && p.t[from] <= '9' {
			from++
		}
		return from
	}
	whole := digits(i)
	if whole == i {
		return "", 0, false
	}
	e := whole
	if whole < len(p.t) && p.t[whole] == '.' {
		frac := digits(whole + 1)
		if frac == whole+1 {
			return "", 0, false
		}
		e = frac
	} else if p.t[i] == '0' {
		e = i + 1
	} else if p.t[i] >= '1' && p.t[i] <= '9' {
		e = whole
	}
	if e < len(p.t) && p.t[e] == '.' {
		return "", 0, false
	}
	return p.t[p.pos:e], e, true
}

// body reads the statements after the header.
func (p *pieParser) body(d *diagram.Doc) {
	pie := d.Pie
	pie.ShowData = p.showData
	seen := map[string]bool{}
	last := map[string]int{} // statement kind -> core index of the latest
	for {
		p.hidden()
		if p.pos >= len(p.t) {
			break
		}
		if p.t[p.pos] == '\n' {
			p.pos++
			continue
		}
		start := p.pos
		if end, ok := p.yamlBlock(); ok {
			// The grammar hides a `---` block wherever one starts; Mermaid's own
			// front matter handling only takes the first.
			p.pos = end
			p.cores = append(p.cores, core{start: p.srcAt(start), end: p.srcEnd(end), kind: kindComment})
			continue
		}
		if _, ok := p.statement(d, seen, last); !ok {
			p.rawLine(start)
		}
	}
	// The last of a repeated title, accTitle or accDescr is the one that counts.
	for kind, idx := range last {
		part := kind
		p.cores[idx].refs = []diagram.Ref{{Elem: "doc", Part: part}}
	}
}

// yamlBlock reports a hidden `---` block at pos: the grammar's YAML terminal,
// `---` and a line break, then everything up to a line that is `---` followed
// by a line break or the end of the text. end is just after it.
func (p *pieParser) yamlBlock() (end int, ok bool) {
	rest := p.t[p.pos:]
	if !strings.HasPrefix(rest, "---") {
		return 0, false
	}
	i := 3
	for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t') {
		i++
	}
	if i >= len(rest) || rest[i] != '\n' {
		return 0, false
	}
	i++
	// A closing fence starts a line: right after the opening line break or
	// after any later one.
	for j := i; j < len(rest); {
		if strings.HasPrefix(rest[j:], "---") {
			k := j + 3
			switch {
			case k >= len(rest):
				return p.pos + k, true
			case rest[k] == '\n':
				return p.pos + k + 1, true
			case isJSSpace(rune(rest[k])):
				return p.pos + k, true
			}
		}
		nl := strings.IndexByte(rest[j:], '\n')
		if nl < 0 {
			return 0, false
		}
		j += nl + 1
	}
	return 0, false
}

// rawLine makes a raw statement of everything from start to the end of its
// line, and goes on after it.
func (p *pieParser) rawLine(start int) {
	end := start
	for end < len(p.t) && p.t[end] != '\n' {
		end++
	}
	p.pos = min(end+1, len(p.t))
	p.cores = append(p.cores, core{start: p.srcAt(start), end: p.srcEnd(p.pos), kind: kindRaw})
}

// eol reads what must follow a statement: the end of the text or a line break
// (hidden text before it is skipped). It reports whether it is there, and sets
// p.pos to just after the hidden text, before the break.
func (p *pieParser) eol() bool {
	p.hidden()
	return p.pos >= len(p.t) || p.t[p.pos] == '\n'
}

// statement reads one statement at p.pos. It adds the core and updates the
// model; false means the grammar rejects it and nothing was added.
func (p *pieParser) statement(d *diagram.Doc, seen map[string]bool, last map[string]int) (int, bool) {
	pie := d.Pie
	start := p.pos
	add := func(end int, kind string, refs []diagram.Ref) int {
		p.cores = append(p.cores, core{start: p.srcAt(start), end: p.stmtEnd(end), kind: kind, refs: refs})
		return len(p.cores) - 1
	}
	switch {
	case strings.HasPrefix(p.t[p.pos:], "accTitle"):
		v, end, ok := p.lineToken("accTitle", true)
		if !ok {
			return 0, false
		}
		p.pos = end
		if !p.eol() {
			p.pos = start
			return 0, false
		}
		d.AccTitle = v
		i := add(end, "accTitle", nil)
		last["accTitle"] = i
		return i, true
	case strings.HasPrefix(p.t[p.pos:], "accDescr"):
		v, end, ok := p.lineToken("accDescr", true)
		if !ok {
			v, end, ok = p.block()
		}
		if !ok {
			return 0, false
		}
		p.pos = end
		if !p.eol() {
			p.pos = start
			return 0, false
		}
		d.AccDescr = v
		i := add(end, "accDescr", nil)
		last["accDescr"] = i
		return i, true
	case strings.HasPrefix(p.t[p.pos:], "title"):
		v, end, ok := p.lineToken("title", false)
		if !ok {
			return 0, false
		}
		p.pos = end
		if !p.eol() {
			p.pos = start
			return 0, false
		}
		d.Title = v
		i := add(end, "title", nil)
		last["title"] = i
		return i, true
	}
	label, end, ok := p.stringToken()
	if !ok {
		return 0, false
	}
	p.pos = end
	p.hidden()
	if p.pos >= len(p.t) || p.t[p.pos] != ':' {
		p.pos = start
		return 0, false
	}
	p.pos++
	p.hidden()
	text, end, ok := p.numberToken()
	if !ok {
		p.pos = start
		return 0, false
	}
	p.pos = end
	if !p.eol() {
		p.pos = start
		return 0, false
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil && v == 0 {
		p.pos = start
		return 0, false
	}
	if v < 0 {
		// pieDb.addSection throws on a negative value.
		p.pos = start
		return 0, false
	}
	if v == 0 {
		v = 0 // not -0
	}
	if seen[label] {
		// addSection ignores a label the chart already has.
		p.pos = start
		return 0, false
	}
	seen[label] = true
	key := "p" + strconv.Itoa(len(pie.Slices))
	pie.Slices = append(pie.Slices, &diagram.PieSlice{Key: key, Label: label, Value: v, Text: text})
	i := add(end, "slice", []diagram.Ref{{Elem: "slice:" + key, Part: "label"}, {Elem: "slice:" + key, Part: "value"}})
	return i, true
}

// settings copies the options of the `pie` section of the document's
// configuration. Left out: the sizes (`useWidth`, `useMaxWidth`), which the
// page decides, and the theme colours.
func (p *pieParser) settings(pie *diagram.Pie) {
	cfg := chartMap(chartConfig(p.f, "pie"), "pie")
	pie.Settings = diagram.PieSettings{
		TextPosition:   chartNum(cfg, "textPosition"),
		DonutHole:      chartNum(cfg, "donutHole"),
		LegendPosition: chartStr(cfg, "legendPosition"),
		HighlightSlice: chartStr(cfg, "highlightSlice"),
	}
}
