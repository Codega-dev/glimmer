package mermaid

import (
	"regexp"
	"strconv"
	"strings"
)

// The xychart parser is xychart.jison's grammar as recursive descent over the
// scanner's tokens. It builds one node per statement (what the database walks
// to build the model, xychart_read.go) and one core per statement, in source
// order. The grammar has no statement separator: a statement ends where its
// last token does, an optional `;` and line break after it belong to it, and
// several can share a line.

// xySpan is a stretch of the source: offsets from the parsed text. The zero
// value means the part is not there.
type xySpan struct{ a, b int }

func (s xySpan) ok() bool { return s.b > s.a }

// xyText is a `text` of the grammar: bare words run together (`Revenue in USD`
// is `RevenueinUSD`) or a quoted string. val is trimmed, as the database holds
// it; sp is the whole text with its quotes.
type xyText struct {
	val string
	sp  xySpan
}

// xyNum is a number as written.
type xyNum struct {
	text string
	v    float64
	sp   xySpan
}

// xyPt is one value of a series: the number and the quoted label after it.
type xyPt struct {
	num      xyNum
	label    string
	hasLabel bool
	labelSp  xySpan
}

// xyNode is one statement of the grammar's `document`.
type xyNode struct {
	// kind is "header", "title", "accTitle", "accDescr", "xaxis", "yaxis",
	// "series" or "ignored" (valid, but Mermaid's database does nothing with it).
	kind string
	core int

	// header: the orientation Mermaid reads (the word is `horizontal` or else
	// vertical), the word as written, and where it and the keyword are.
	orient    string
	word      string
	orientSp  xySpan
	keywordSp xySpan

	// title, an axis' title, a series' name.
	hasText bool
	text    xyText

	// an axis: categories in brackets, or a range.
	hasBand  bool
	cats     []xyText
	bandSp   xySpan
	hasRange bool
	lo, hi   xyNum
	rangeSp  xySpan

	// a series.
	isLine bool
	pts    []xyPt
	ptsSp  xySpan

	// accTitle and accDescr: the value and its span (empty when the statement
	// has none), whether it is the braced form.
	val   string
	valSp xySpan
	block bool

	// kwSp is the statement's keyword (`title`, `x-axis`, `bar`, `accTitle:` or
	// `accDescr {`) and closeSp the `}` that ends a braced description.
	kwSp    xySpan
	closeSp xySpan
}

// shift moves every span of the node by d.
func (n *xyNode) shift(d int) {
	mv := func(s *xySpan) {
		if s.ok() {
			s.a, s.b = s.a+d, s.b+d
		}
	}
	for _, s := range []*xySpan{&n.orientSp, &n.keywordSp, &n.text.sp, &n.bandSp, &n.lo.sp, &n.hi.sp, &n.rangeSp, &n.ptsSp, &n.valSp, &n.kwSp, &n.closeSp} {
		mv(s)
	}
	for i := range n.cats {
		mv(&n.cats[i].sp)
	}
	for i := range n.pts {
		mv(&n.pts[i].num.sp)
		mv(&n.pts[i].labelSp)
	}
}

type xyParser struct {
	tokParser
}

func newXYParser(f *frame) *xyParser {
	p := &xyParser{tokParser: newTokParser(f, xtNewline, "xychart")}
	sc := newScanner(string(f.text.b), xyRules)
	sc.eofErr = in(xsString, xsAccDescrML)
	p.toks = dropEmptyStrings(sc.tokens())
	return p
}

// dropEmptyStrings removes an open and close quote with nothing between, which
// the grammar does not see: `""` has no token in the lexer's output.
func dropEmptyStrings(toks []token) []token {
	out := toks[:0:0]
	for i := 0; i < len(toks); i++ {
		if i+1 < len(toks) && (toks[i].kind == xtQOpen && toks[i+1].kind == xtQClose) {
			i++
			continue
		}
		out = append(out, toks[i])
	}
	return out
}

func (p *xyParser) fail() { panic(parseFail{"xychart"}) }

func (p *xyParser) span(first, last token) xySpan {
	return xySpan{p.tokStart(first), p.tokEnd(last)}
}

// header reads the keyword and the orientation word. False when the text does
// not start with the keyword.
func (p *xyParser) header() (*xyNode, bool) {
	for p.peek().kind == xtNewline || p.peek().kind == xtSemi {
		p.next()
	}
	if p.peek().kind != xtXYChart {
		return nil, false
	}
	first := p.next()
	n := &xyNode{kind: "header", keywordSp: p.span(first, first)}
	last := first
	if p.peek().kind == xtOrient {
		o := p.next()
		n.word, n.orient = o.text, "vertical"
		if o.text == "horizontal" {
			n.orient = "horizontal"
		}
		n.orientSp = p.span(o, o)
		last = o
	}
	n.core = p.finish(first, last, "header")
	return n, true
}

// document reads statements until the end of the text.
func (p *xyParser) document() []*xyNode {
	var out []*xyNode
	for {
		t := p.peek()
		switch t.kind {
		case tkEOF:
			return out
		case xtNewline:
			p.next()
			continue
		case xtSemi:
			// A `;` with no statement before it ends nothing: it is a line of its
			// own, with whatever comment follows it.
			p.next()
			p.cores = append(p.cores, core{start: p.tokStart(t), end: p.stmtEnd(t), kind: kindComment})
			continue
		}
		start := p.i
		var n *xyNode
		if !p.try(func() { n = p.statement() }) {
			p.recoverRaw(start)
			continue
		}
		if n.kind == "ignored" {
			p.cores[n.core].kind = kindRaw
			continue
		}
		out = append(out, n)
	}
}

// done ends the statement that began at token index start: an optional `;`
// goes with it. It returns the statement's core.
func (p *xyParser) done(start int, kind string) int {
	if p.peek().kind == xtSemi {
		p.next()
	}
	return p.finish(p.toks[start], p.toks[p.i-1], kind)
}

func (p *xyParser) statement() *xyNode {
	start := p.i
	t := p.peek()
	n := &xyNode{kwSp: p.span(t, t)}
	switch t.kind {
	case xtTitle:
		p.next()
		n.kind = "title"
		n.text = p.text()
		n.hasText = true
	case xtAccTitle, xtAccDescr:
		p.next()
		n.kind = "accTitle"
		if t.kind == xtAccDescr {
			n.kind = "accDescr"
		}
		want := xtAccTitleVal
		if t.kind == xtAccDescr {
			want = xtAccDescrVal
		}
		if p.peek().kind == want {
			v := p.next()
			n.val, n.valSp = v.text, p.span(v, v)
		} else if p.peek().kind != tkEOF {
			p.fail()
		}
		n.val = strings.TrimSpace(n.val)
		if t.kind == xtAccTitle {
			n.val = strings.TrimLeft(n.val, " \t\n\r")
		} else {
			n.val = accDescrLines(n.val)
		}
	case xtAccOpen:
		p.next()
		n.kind, n.block = "accDescr", true
		if p.peek().kind == xtAccDescrML {
			v := p.next()
			n.val, n.valSp = accDescrLines(strings.TrimSpace(v.text)), p.span(v, v)
		} else {
			n.kind = "ignored"
		}
		c := p.expect(xtAccClose)
		n.closeSp = p.span(c, c)
	case xtXAxis:
		p.next()
		n.kind = "xaxis"
		p.axis(n, true)
	case xtYAxis:
		p.next()
		n.kind = "yaxis"
		p.axis(n, false)
	case xtLine, xtBar:
		p.next()
		n.kind, n.isLine = "series", t.kind == xtLine
		if k := p.peek().kind; k != xtLBrace {
			n.text, n.hasText = p.text(), true
		}
		p.plotData(n)
	default:
		p.fail()
	}
	n.core = p.done(start, n.kind)
	return n
}

var accDescrBreakRe = regexp.MustCompile("\n[" + jsSpace + "]+")

// accDescrLines is the database's reading of a description: a line break takes
// the white space after it.
func accDescrLines(s string) string { return accDescrBreakRe.ReplaceAllString(s, "\n") }

// alphaNumToken says whether a token is one the grammar's alphaNum takes.
func alphaNumToken(k int) bool {
	switch k {
	case xtAmp, xtNum, xtAlpha, xtPlus, xtEquals, xtMult, xtDot, xtBrkt, xtMinus, xtUnderscore:
		return true
	}
	return false
}

// text reads the grammar's `text`.
func (p *xyParser) text() xyText {
	t := p.peek()
	switch {
	case alphaNumToken(t.kind):
		first := p.next()
		last := first
		var b strings.Builder
		b.WriteString(first.text)
		for alphaNumToken(p.peek().kind) {
			last = p.next()
			b.WriteString(last.text)
		}
		return xyText{val: strings.TrimSpace(dec(b.String())), sp: p.span(first, last)}
	case t.kind == xtQOpen:
		first := p.next()
		s := p.expect(xtStr)
		last := p.expect(xtQClose)
		return xyText{val: strings.TrimSpace(dec(s.text)), sp: p.span(first, last)}
	}
	p.fail()
	return xyText{}
}

func (p *xyParser) number() xyNum {
	t := p.expect(xtNumber)
	v, err := strconv.ParseFloat(t.text, 64)
	if err != nil {
		p.fail()
	}
	return xyNum{text: t.text, v: v, sp: p.span(t, t)}
}

// axis reads what follows `x-axis` or `y-axis`: a title, then bracketed
// categories (x only) or a range, either of them optional but not both.
func (p *xyParser) axis(n *xyNode, isX bool) {
	if k := p.peek().kind; alphaNumToken(k) || k == xtQOpen {
		n.text, n.hasText = p.text(), true
	}
	switch k := p.peek().kind; {
	case k == xtLBrace && isX:
		first := p.next()
		for {
			n.cats = append(n.cats, p.text())
			if p.peek().kind != xtComma {
				break
			}
			p.next()
		}
		last := p.expect(xtRBrace)
		n.hasBand, n.bandSp = true, p.span(first, last)
	case k == xtNumber:
		n.lo = p.number()
		p.expect(xtArrow)
		n.hi = p.number()
		n.hasRange = true
		n.rangeSp = xySpan{n.lo.sp.a, n.hi.sp.b}
	}
	if !n.hasText && !n.hasBand && !n.hasRange {
		p.fail()
	}
}

// plotData reads `[ value "label"?, ... ]`.
func (p *xyParser) plotData(n *xyNode) {
	first := p.expect(xtLBrace)
	for {
		pt := xyPt{num: p.number()}
		if p.peek().kind == xtQOpen {
			a := p.next()
			s := p.expect(xtStr)
			b := p.expect(xtQClose)
			pt.label, pt.hasLabel, pt.labelSp = dec(s.text), true, p.span(a, b)
		}
		n.pts = append(n.pts, pt)
		if p.peek().kind != xtComma {
			break
		}
		p.next()
	}
	last := p.expect(xtRBrace)
	n.ptsSp = p.span(first, last)
}
