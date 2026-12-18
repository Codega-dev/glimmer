package mermaid

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindSankey, readSankey) }

// readSankey reads a `sankey` document per sankey.jison, sankeyDB.ts and
// sankeyUtils.ts at Mermaid 12.4.1.
//
// The grammar is the keyword, a line break and CSV: three fields a row
// (source, target, value), a field plain text or quoted, a quote inside a
// quoted field doubled. The text goes through Mermaid's prepareTextForParsing
// first, which trims the whole text and collapses every run of line breaks
// to one, so a blank line is nothing, a line of spaces is a one-field row, and
// a quoted field holds one line break where it had a blank line.
//
// The model follows the database:
//   - a row is a SankeyLink; the two names are trimmed (a quoted one is
//     unquoted, its doubled quotes made single) and a node is the name's first
//     appearance, so repeated rows, rows from a node to itself and cycles are
//     all links, kept in order;
//   - the value is JavaScript's parseFloat of the third field (`12abc` is 12,
//     `1e3` is 1000), and the field's text is kept as written.
//
// A row the database would keep but nothing can draw, a value with no number
// in it (parseFloat gives NaN) or an infinite one, is a raw statement here.
// A row the grammar rejects is a raw statement spanning its line; the rest
// still reads, where Mermaid would reject the whole text. Plain text takes
// printable ASCII only (a tab or `é` outside quotes is a lexical error).
func readSankey(f *frame, d *diagram.Doc) []core {
	d.Sankey = &diagram.Sankey{}
	x := prepareSankeyText(f.text)
	p := &sankeyParser{f: f, x: x, t: string(x.b)}
	if !p.header() {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	p.rows(d.Sankey)
	p.settings(d.Sankey)
	return p.cores
}

var (
	sankeyBetaRe = regexp.MustCompile(`(?i)^sankey-beta\b`)
	sankeyRe     = regexp.MustCompile(`(?i)^sankey\b`)
)

// prepareSankeyText is sankeyUtils.prepareTextForParsing on a buffer that
// keeps every byte's source offset: the horizontal white space at the very
// start and end goes, each run of line breaks becomes one, and the text is
// trimmed.
func prepareSankeyText(b *buf) *buf {
	horizontal := func(r rune) bool { return isJSSpace(r) && r != '\n' && r != '\r' }
	s := string(b.b)
	var edits []edit
	a := 0
	for a < len(s) {
		r, n := utf8.DecodeRuneInString(s[a:])
		if !horizontal(r) {
			break
		}
		a += n
	}
	if a > 0 {
		edits = append(edits, edit{0, a, ""})
	}
	e := len(s)
	for e > a {
		r, n := utf8.DecodeLastRuneInString(s[:e])
		if !horizontal(r) {
			break
		}
		e -= n
	}
	if e < len(s) {
		edits = append(edits, edit{e, len(s), ""})
	}
	b = b.apply(edits)

	s = string(b.b)
	edits = edits[:0]
	for i := 0; i < len(s); {
		if s[i] != '\n' && s[i] != '\r' {
			i++
			continue
		}
		j := i
		for j < len(s) && (s[j] == '\n' || s[j] == '\r') {
			j++
		}
		if j-i > 1 || s[i] != '\n' {
			edits = append(edits, edit{i, j, "\n"})
		}
		i = j
	}
	b = b.apply(edits)

	s = string(b.b)
	lo := spaceRunEnd(s, 0)
	hi := spaceRunStart(s, len(s))
	if hi < lo {
		hi = lo
	}
	edits = edits[:0]
	if lo > 0 {
		edits = append(edits, edit{0, lo, ""})
	}
	if hi < len(s) {
		edits = append(edits, edit{hi, len(s), ""})
	}
	return b.apply(edits)
}

type sankeyParser struct {
	f     *frame
	x     *buf
	t     string
	pos   int
	cores []core
}

// sankeyField is one field of a row as it was written: its value (quotes
// removed, doubled quotes made single, trimmed) and its span in the prepared
// text, quotes included.
type sankeyField struct {
	val  string
	a, b int
}

func (p *sankeyParser) srcAt(i int) int { return min(p.x.o[min(i, len(p.x.o)-1)], len(p.f.src)) }

// lineEnd is the source offset after the line break that ends the line of the
// prepared text [a, b), or the end of the source.
func (p *sankeyParser) lineEnd(a, b int) int {
	s := p.srcAt(a)
	if b > a {
		s = min(p.x.o[b-1]+1, len(p.f.src))
	}
	src := p.f.src
	for i := s; i < len(src); i++ {
		switch src[i] {
		case '\n':
			return i + 1
		case '\r':
			if i+1 < len(src) && src[i+1] == '\n' {
				return i + 2
			}
			return i + 1
		}
	}
	return len(src)
}

// header reads the keyword and its line break.
func (p *sankeyParser) header() bool {
	m := sankeyBetaRe.FindString(p.t)
	if m == "" {
		m = sankeyRe.FindString(p.t)
	}
	if m == "" {
		return false
	}
	kw := len(m)
	nl := strings.IndexByte(p.t, '\n')
	if nl < 0 {
		// A header alone: the grammar wants a row after it.
		nl = len(p.t)
	}
	if nl == kw {
		p.cores = append(p.cores, core{start: p.srcAt(0), end: p.lineEnd(0, nl), kind: "header"})
		p.pos = min(nl+1, len(p.t))
		return true
	}
	// Anything else on the header's line is outside the grammar.
	p.cores = append(p.cores, core{start: p.srcAt(0), end: p.srcAt(kw-1) + 1, kind: "header"})
	p.cores = append(p.cores, core{start: p.srcAt(kw-1) + 1, end: p.lineEnd(kw, nl), kind: kindRaw})
	p.pos = min(nl+1, len(p.t))
	return true
}

// textdata reports whether c is in the grammar's TEXTDATA: printable ASCII
// but the double quote and the comma.
func textdata(c byte) bool { return c >= 0x20 && c <= 0x7e && c != '"' && c != ',' }

// field reads one field at i. It returns the field and the position after it,
// or ok false with the position where the lexer stopped; unterminated says the
// field is a quote that never closes.
func (p *sankeyParser) field(i int) (fld sankeyField, end int, ok, unterminated bool) {
	t := p.t
	if i < len(t) && t[i] == '"' {
		j := i + 1
		for j < len(t) {
			c := t[j]
			switch {
			case c == '"' && j+1 < len(t) && t[j+1] == '"':
				j += 2
			case c == '"':
				if j == i+1 {
					// `""`: the grammar needs text between the quotes.
					return sankeyField{}, j, false, false
				}
				val := strings.TrimSpace(strings.ReplaceAll(t[i+1:j], `""`, `"`))
				return sankeyField{val: decodeEntities(val), a: i, b: j + 1}, j + 1, true, false
			case textdata(c) || c == ',' || c == '\n' || c == '\r':
				j++
			default:
				return sankeyField{}, j, false, false
			}
		}
		return sankeyField{}, len(t), false, true
	}
	j := i
	for j < len(t) && textdata(t[j]) {
		j++
	}
	if j == i {
		return sankeyField{}, i, false, false
	}
	return sankeyField{val: decodeEntities(strings.TrimSpace(t[i:j])), a: i, b: j}, j, true, false
}

// rows reads the rows after the header, each a core, and fills the model.
func (p *sankeyParser) rows(s *diagram.Sankey) {
	t := p.t
	for p.pos < len(t) {
		if t[p.pos] == '\n' {
			p.pos++
			continue
		}
		start := p.pos
		var flds [3]sankeyField
		i := start
		okRow, unterminated := true, false
		stop := start
		for k := 0; k < 3 && okRow; k++ {
			if k > 0 {
				if i >= len(t) || t[i] != ',' {
					okRow, stop = false, i
					break
				}
				i++
			}
			var ok bool
			flds[k], i, ok, unterminated = p.field(i)
			if !ok {
				okRow, stop = false, i
			}
		}
		if okRow && i < len(t) && t[i] != '\n' {
			okRow, stop = false, i
		}
		lineEnd := strings.IndexByte(t[start:], '\n')
		if lineEnd < 0 {
			lineEnd = len(t)
		} else {
			lineEnd += start
		}
		if !okRow {
			// Raw: from the row's start to the end of the line where the lexer
			// stopped (an unclosed quote takes its first line only).
			end := lineEnd
			if !unterminated && stop > lineEnd {
				if k := strings.IndexByte(t[stop:], '\n'); k >= 0 {
					end = stop + k
				} else {
					end = len(t)
				}
			}
			p.cores = append(p.cores, core{start: p.srcAt(start), end: p.lineEnd(start, end), kind: kindRaw})
			p.pos = min(end+1, len(t))
			continue
		}
		v, ok := jsParseFloat(flds[2].val)
		if !ok || v-v != 0 {
			// parseFloat gives NaN or an infinity: the database keeps the row,
			// nothing can draw it.
			p.cores = append(p.cores, core{start: p.srcAt(start), end: p.lineEnd(start, i), kind: kindRaw})
			p.pos = min(i+1, len(t))
			continue
		}
		key := "l" + strconv.Itoa(len(s.Links))
		s.Links = append(s.Links, &diagram.SankeyLink{Key: key, Source: flds[0].val, Target: flds[1].val, Value: v, ValueText: flds[2].val})
		el := "link:" + key
		p.cores = append(p.cores, core{start: p.srcAt(start), end: p.lineEnd(start, i), kind: "link",
			refs: []diagram.Ref{{Elem: el, Part: "source"}, {Elem: el, Part: "target"}, {Elem: el, Part: "value"}}})
		p.pos = min(i+1, len(t))
	}
}

// settings copies the options of the `sankey` section of the document's
// configuration. Left out: the sizes (`width`, `height`, `nodeWidth`,
// `nodePadding`, `useMaxWidth`), which the page decides.
func (p *sankeyParser) settings(s *diagram.Sankey) {
	cfg := chartMap(chartConfig(p.f, "sankey"), "sankey")
	st := diagram.SankeySettings{
		ShowValues:    chartBool(cfg, "showValues"),
		LinkColor:     chartStr(cfg, "linkColor"),
		NodeAlignment: chartStr(cfg, "nodeAlignment"),
		Prefix:        chartStr(cfg, "prefix"),
		Suffix:        chartStr(cfg, "suffix"),
		LabelStyle:    chartStr(cfg, "labelStyle"),
	}
	if m := chartMap(cfg, "nodeColors"); len(m) > 0 {
		st.NodeColors = map[string]string{}
		for k, v := range m {
			if c, ok := v.(string); ok {
				st.NodeColors[k] = c
			}
		}
	}
	s.Settings = st
}
