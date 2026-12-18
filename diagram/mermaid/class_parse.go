package mermaid

import (
	"regexp"
	"strings"
)

// The class parser is classDiagram.jison's grammar as recursive descent over
// the scanner's tokens. It builds the statement tree the database walks
// (classDb.ts, class_read.go) and one core per statement, in source order. The
// grammar separates statements with NEWLINE tokens, so a statement that is
// followed on its line by anything but the end of the line, or by the `}` of a
// namespace, is a parse error and the line is raw.

// Relation ends and lines, in classDb.ts's numbering.
const (
	clRelAggregation = iota
	clRelExtension
	clRelComposition
	clRelDependency
	clRelLollipop
	clRelNone = -1
)

// cNode is one statement of the grammar, as the parser read it.
type cNode struct {
	// kind is "class", "member", "bare", "relation", "annotation", "click",
	// "style", "cssClass", "note", "classDef", "dir", "accTitle", "accDescr",
	// "namespace" or "ignored" (valid, and nothing to the database).
	kind string
	// core is the statement's core; for a class with a body or a namespace,
	// its header's. closer is the core of the `}` that ends it, else -1.
	core, closer int

	// class: the name as the grammar spells it (`Foo~T~`), the `["label"]`, the
	// `:::css` name, the `<<annotation>>`, and the body.
	cname              string
	label, sep, annot  string
	hasLabel, hasSep   bool
	hasAnnot, hasBlock bool
	// body is the members of the block, one per MEMBER token, each with the
	// core of its line.
	body []cMember

	// member: `Class : text`, text as the database sees it (cleaned).
	text string

	// relation
	id1, id2     string
	type1, type2 int
	dotted       bool
	title1       string // the quoted cardinality at id1; "none" when absent
	title2       string
	label2       string // the `: label` after the relation
	hasLabel2    bool

	// click: form is "callback", "link", "call" or "href".
	form         string
	href, target string
	hasTarget    bool
	tooltip      string
	hasTooltip   bool
	fn, args     string
	hasArgs      bool
	// style, cssClass, classDef: the ids or names and the style entries.
	ids    []string
	styles []string
	// note: for says the note is `note for Class "text"`.
	hasFor bool
	// dir, accTitle, accDescr
	value string
	// namespace: its name, its `["label"]` and its statements.
	children []*cNode
}

// cMember is one line of a class body.
type cMember struct {
	text string // the line as the lexer gave it, untrimmed
	core int
}

type clParser struct {
	f     *frame
	src   string
	text  *buf
	toks  []token
	i     int
	cores []core
}

func (p *clParser) fail() { panic(parseFail{"class"}) }

func (p *clParser) peek() token { return p.toks[p.i] }

func (p *clParser) next() token {
	t := p.toks[p.i]
	if t.kind != tkEOF {
		p.i++
	}
	return t
}

func (p *clParser) expect(kind int) token {
	if p.peek().kind != kind {
		p.fail()
	}
	return p.next()
}

// clDelimited are the tokens whose opening and closing characters (a quote, a
// backtick, a tilde) the lexer consumes without a token of their own; the
// token's span takes them in, so a statement that starts or ends on one has
// no stray byte in front of or behind it.
func clDelimited(k int) (closer byte, ok bool) {
	switch k {
	case ckStr:
		return '"', true
	case ckBQuote:
		return '`', true
	case ckGeneric:
		return '~', true
	}
	return 0, false
}

func (p *clParser) tokStart(t token) int {
	if _, ok := clDelimited(t.kind); ok && t.start > 0 {
		return p.text.o[t.start-1]
	}
	return p.text.o[t.start]
}

func (p *clParser) tokEnd(t token) int {
	end := t.end
	if c, ok := clDelimited(t.kind); ok && end < len(p.text.b) && p.text.b[end] == c {
		end++
	}
	if end <= t.start {
		return p.text.o[t.start]
	}
	return min(p.text.o[end-1]+1, len(p.src))
}

// lineEndAt is the source offset after the first line break at or after pos.
func (p *clParser) lineEndAt(pos int) int {
	pos = min(max(pos, 0), len(p.src))
	if i := strings.IndexByte(p.src[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	if i := strings.IndexByte(p.src[pos:], '\r'); i >= 0 {
		return pos + i + 1
	}
	return len(p.src)
}

// stmtEnd is where a statement whose last token is last ends: after the first
// line break between it and the next token, so a comment after it on its line
// goes with it; at its last token when the next token is on the same line.
func (p *clParser) stmtEnd(last token) int {
	end := p.tokEnd(last)
	next := p.toks[p.i]
	if next.kind == ckNL {
		if k := strings.IndexByte(next.text, '\n'); k >= 0 {
			return min(p.text.o[next.start+k]+1, len(p.src))
		}
	}
	from, to := last.end, next.start
	if next.kind == tkEOF {
		to = len(p.text.b)
	}
	if from < to {
		if k := strings.IndexByte(string(p.text.b[from:to]), '\n'); k >= 0 {
			return min(p.text.o[from+k]+1, len(p.src))
		}
	}
	return end
}

// try runs f, reporting whether it parsed without a failure.
func (p *clParser) try(f func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, is := r.(parseFail); !is {
				panic(r)
			}
			ok = false
		}
	}()
	f()
	return true
}

// recoverRaw makes a raw statement of everything from token start to the end of
// the line the parser stopped on, and resumes after it.
func (p *clParser) recoverRaw(start int) {
	first := p.toks[start]
	if first.kind == tkEOF {
		return
	}
	stop := p.toks[min(p.i, len(p.toks)-1)]
	var end int
	if stop.kind == tkEOF || p.i <= start {
		end = p.lineEndAt(max(p.tokStart(first), p.tokEnd(first)-1))
	} else {
		end = p.lineEndAt(max(p.tokStart(stop), p.tokEnd(stop)-1))
	}
	p.i = start + 1
	for p.peek().kind != tkEOF && p.tokStart(p.peek()) < end {
		end = max(end, p.lineEndAt(max(p.tokStart(p.peek()), p.tokEnd(p.peek())-1)))
		p.next()
	}
	p.cores = append(p.cores, core{start: p.tokStart(first), end: end, kind: kindRaw})
}

func (p *clParser) addCore(c core) int {
	p.cores = append(p.cores, c)
	return len(p.cores) - 1
}

// finish adds the core of a statement that began at token first and ended at
// last, with the statement's kind.
func (p *clParser) finish(first, last token, kind string) int {
	return p.addCore(core{start: p.tokStart(first), end: p.stmtEnd(last), kind: kind})
}

// document reads statements until the end of the text. Between two statements
// the grammar needs a NEWLINE; a statement followed by anything else is an
// error and the line it is on is raw.
func (p *clParser) document() []*cNode {
	var out []*cNode
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			return out
		case t.kind == ckNL:
			p.next()
			continue
		}
		start := p.i
		var n *cNode
		coresBefore := len(p.cores)
		ok := p.try(func() {
			n = p.statement()
			if k := p.peek().kind; k != ckNL && k != tkEOF {
				p.fail()
			}
		})
		if !ok {
			p.cores = p.cores[:coresBefore]
			p.recoverRaw(start)
			continue
		}
		if n != nil {
			out = append(out, n)
		}
	}
}

func clAlphaNum(k int) bool { return k == ckUnicode || k == ckNum || k == ckAlpha || k == ckMinus }

// className reads the grammar's className: alphaNumToken, `.` and backtick
// names in any run, ending in an optional generic. Spaces are skipped by the
// lexer, so `Class 01` is `Class01`.
func (p *clParser) className() (string, token) {
	var b strings.Builder
	var last token
	more := false
	for {
		t := p.peek()
		switch {
		case clAlphaNum(t.kind):
			last = p.next()
			b.WriteString(last.text)
			more = false
			switch p.peek().kind {
			case ckDot:
				last = p.next()
				b.WriteByte('.')
				more = true
			case ckGeneric:
				last = p.next()
				b.WriteString("~" + last.text + "~")
				return b.String(), last
			}
			continue
		case t.kind == ckBQuote:
			last = p.next()
			b.WriteString(last.text)
			if p.peek().kind == ckGeneric {
				last = p.next()
				b.WriteString("~" + last.text + "~")
			}
			return b.String(), last
		}
		if more || b.Len() == 0 {
			p.fail()
		}
		return b.String(), last
	}
}

func (p *clParser) statement() *cNode {
	first := p.peek()
	switch k := first.kind; {
	case k == ckClass:
		return p.classStatement()
	case k == ckNamespace:
		return p.namespaceStatement()
	case clAlphaNum(k) || k == ckBQuote:
		return p.nameStatement()
	case k == ckAnnStart:
		p.next()
		a := p.next()
		if !clAlphaNum(a.kind) {
			p.fail()
		}
		p.expect(ckAnnEnd)
		name, last := p.className()
		n := &cNode{kind: "annotation", annot: a.text, cname: name, closer: -1}
		n.core = p.finish(first, last, "annotation")
		return n
	case k == ckClick || k == ckCallback || k == ckLink:
		return p.clickStatement()
	case k == ckStyle:
		p.next()
		id := p.expect(ckAlpha)
		styles, last := p.stylesOpt()
		n := &cNode{kind: "style", ids: []string{id.text}, styles: styles, closer: -1}
		n.core = p.finish(first, last, "style")
		return n
	case k == ckCssClass:
		p.next()
		s := p.expect(ckStr)
		a := p.expect(ckAlpha)
		n := &cNode{kind: "cssClass", ids: strings.Split(s.text, ","), value: a.text, closer: -1}
		n.core = p.finish(first, a, "cssClass")
		return n
	case k == ckNote || k == ckNoteFor:
		return p.noteStatement()
	case k == ckClassDef:
		p.next()
		var names []string
		a := p.expect(ckAlpha)
		names = append(names, a.text)
		for p.peek().kind == ckComma {
			p.next()
			a = p.expect(ckAlpha)
			names = append(names, a.text)
		}
		styles, last := p.stylesOpt()
		n := &cNode{kind: "classDef", ids: names, styles: styles, closer: -1}
		n.core = p.finish(first, last, "classDef")
		return n
	case k == ckDirTB || k == ckDirBT || k == ckDirRL || k == ckDirLR:
		p.next()
		v := map[int]string{ckDirTB: "TB", ckDirBT: "BT", ckDirRL: "RL", ckDirLR: "LR"}[k]
		n := &cNode{kind: "dir", value: v, closer: -1}
		n.core = p.finish(first, first, "direction")
		return n
	case k == ckAccTitle || k == ckAccDescr:
		// A value the lexer left empty (the text ended after the colon) is
		// an empty value to the grammar's zero-length rule.
		p.next()
		last := first
		val := ""
		if want := map[int]int{ckAccTitle: ckAccTitleValue, ckAccDescr: ckAccDescrValue}[k]; p.peek().kind == want {
			last = p.next()
			val = strings.TrimSpace(last.text)
		}
		kind := map[int]string{ckAccTitle: "accTitle", ckAccDescr: "accDescr"}[k]
		n := &cNode{kind: kind, value: clAccText(val), closer: -1}
		n.core = p.finish(first, last, kind)
		return n
	case k == ckAccDescrOpen:
		p.next()
		var body token
		hasBody := false
		if p.peek().kind == ckAccDescrML {
			body = p.next()
			hasBody = true
		}
		last := p.peek()
		if last.kind == ckAccDescrClose {
			p.next()
		} else {
			// Unclosed: the value runs to the end of the text.
			last = body
			if !hasBody {
				last = first
			}
		}
		if !hasBody {
			// An empty block makes no statement in the grammar.
			n := &cNode{kind: "ignored", closer: -1}
			n.core = p.finish(first, last, kindRaw)
			return n
		}
		n := &cNode{kind: "accDescr", value: clAccText(strings.TrimSpace(body.text)), closer: -1}
		n.core = p.finish(first, last, "accDescr")
		return n
	case k == ckMember:
		// The grammar takes a MEMBER outside a body and does nothing with it.
		p.next()
		n := &cNode{kind: "ignored", closer: -1}
		n.core = p.finish(first, first, kindRaw)
		return n
	}
	p.fail()
	return nil
}

// nameStatement reads a statement that starts with a class name: a relation,
// a member (`Class : text`) or the bare name.
func (p *clParser) nameStatement() *cNode {
	first := p.peek()
	name, last := p.className()
	switch k := p.peek().kind; {
	case k == ckLabel:
		l := p.next()
		n := &cNode{kind: "member", cname: name, text: clCleanupLabel(l.text), closer: -1}
		n.core = p.finish(first, l, "member")
		return n
	case k == ckStr || clIsRelType(k) || k == ckLine || k == ckDotted:
		return p.relationStatement(first, name)
	}
	n := &cNode{kind: "bare", cname: name, closer: -1}
	n.core = p.finish(first, last, kindRaw)
	return n
}

func clIsRelType(k int) bool {
	return k == ckAggregation || k == ckExtension || k == ckComposition || k == ckDependency || k == ckLollipop
}

// clCleanupLabel is classDb.clCleanupLabel: one leading colon and the space around
// the text go.
func clCleanupLabel(s string) string {
	return strings.TrimSpace(strings.TrimPrefix(s, ":"))
}

func clRelationType(k int) int {
	switch k {
	case ckAggregation:
		return clRelAggregation
	case ckExtension:
		return clRelExtension
	case ckComposition:
		return clRelComposition
	case ckDependency:
		return clRelDependency
	}
	return clRelLollipop
}

// relationStatement reads what follows the first class name of a relation.
func (p *clParser) relationStatement(first token, id1 string) *cNode {
	n := &cNode{kind: "relation", id1: id1, type1: clRelNone, type2: clRelNone, title1: "none", title2: "none", closer: -1}
	if p.peek().kind == ckStr {
		n.title1 = p.next().text
	}
	if clIsRelType(p.peek().kind) {
		n.type1 = clRelationType(p.next().kind)
	}
	switch p.peek().kind {
	case ckLine:
		p.next()
	case ckDotted:
		p.next()
		n.dotted = true
	default:
		p.fail()
	}
	if clIsRelType(p.peek().kind) {
		n.type2 = clRelationType(p.next().kind)
	}
	if p.peek().kind == ckStr {
		n.title2 = p.next().text
	}
	var last token
	n.id2, last = p.className()
	if p.peek().kind == ckLabel {
		last = p.next()
		n.label2, n.hasLabel2 = clCleanupLabel(last.text), true
	}
	n.core = p.finish(first, last, "edge")
	return n
}

// classIdentifier reads `class Name` and its `["label"]`.
func (p *clParser) classIdentifier(n *cNode) token {
	p.expect(ckClass)
	var last token
	n.cname, last = p.className()
	if p.peek().kind == ckSQS {
		p.next()
		s := p.expect(ckStr)
		last = p.expect(ckSQE)
		n.label, n.hasLabel = s.text, true
	}
	return last
}

// classStatement reads a class declaration: its name, label, `:::css`,
// `<<annotation>>` and `{ members }`.
func (p *clParser) classStatement() *cNode {
	first := p.peek()
	n := &cNode{kind: "class", closer: -1}
	last := p.classIdentifier(n)
	switch p.peek().kind {
	case ckStyleSep:
		p.next()
		a := p.next()
		if !clAlphaNum(a.kind) {
			p.fail()
		}
		n.sep, n.hasSep = a.text, true
		last = a
	case ckAnnStart:
		p.next()
		a := p.next()
		if !clAlphaNum(a.kind) {
			p.fail()
		}
		last = p.expect(ckAnnEnd)
		n.annot, n.hasAnnot = a.text, true
	}
	if p.peek().kind != ckStructStart {
		n.core = p.finish(first, last, "class")
		return n
	}
	open := p.next()
	n.hasBlock = true
	n.core = p.finish(first, open, "subgraph")
	// The white space before a `}` on its own line is the `}`'s indentation,
	// not a member of its own.
	var firstOfCloser *token
	for p.peek().kind == ckMember {
		m := p.next()
		if jsTrim(m.text) == "" && p.peek().kind == ckStructStop {
			firstOfCloser = &m
			break
		}
		n.body = append(n.body, cMember{text: m.text, core: p.finish(m, m, "member")})
	}
	stop := p.expect(ckStructStop)
	from := stop
	if firstOfCloser != nil {
		from = *firstOfCloser
	}
	n.closer = p.finish(from, stop, "subgraph-end")
	return n
}

// namespaceStatement reads `namespace Name { statements }`.
func (p *clParser) namespaceStatement() *cNode {
	first := p.next()
	n := &cNode{kind: "namespace", closer: -1}
	var b strings.Builder
	more, any := false, false
	for {
		t := p.peek()
		switch {
		case clAlphaNum(t.kind):
			p.next()
			b.WriteString(t.text)
			any, more = true, false
			if p.peek().kind == ckDot {
				p.next()
				b.WriteByte('.')
				more = true
			}
			continue
		case t.kind == ckBQuote:
			p.next()
			b.WriteString(t.text)
			any, more = true, false
		}
		break
	}
	if !any || more {
		p.fail()
	}
	n.cname = b.String()
	if p.peek().kind == ckSQS {
		p.next()
		s := p.expect(ckStr)
		p.expect(ckSQE)
		n.label, n.hasLabel = s.text, true
	}
	open := p.expect(ckStructStart)
	n.core = p.finish(first, open, "subgraph")
	if p.peek().kind == ckNL {
		p.next()
	}
	n.children = p.classStatements()
	stop := p.expect(ckStructStop)
	n.closer = p.finish(stop, stop, "subgraph-end")
	return n
}

// classStatements reads the body of a namespace: classes, notes and namespaces
// in NEWLINE-separated order, at least one.
func (p *clParser) classStatements() []*cNode {
	var out []*cNode
	for {
		var n *cNode
		switch p.peek().kind {
		case ckClass:
			n = p.classStatement()
		case ckNote, ckNoteFor:
			n = p.noteStatement()
		case ckNamespace:
			n = p.namespaceStatement()
		default:
			p.fail()
		}
		out = append(out, n)
		if p.peek().kind == ckNL {
			p.next()
			if p.peek().kind == ckStructStop {
				return out
			}
			continue
		}
		if p.peek().kind == ckStructStop {
			return out
		}
		p.fail()
	}
}

func (p *clParser) noteStatement() *cNode {
	first := p.next()
	n := &cNode{kind: "note", closer: -1}
	if first.kind == ckNoteFor {
		n.hasFor = true
		n.cname, _ = p.className()
	}
	s := p.expect(ckStr)
	n.text = s.text
	n.core = p.finish(first, s, "note")
	return n
}

// stylesOpt reads the style list of classDef and style: components joined,
// entries split by COMMA tokens. The lexer takes a `:value,next` as one LABEL
// token, so commas usually do not reach the grammar.
func (p *clParser) stylesOpt() ([]string, token) {
	var entries []string
	var cur strings.Builder
	var last token
	have := false
	flush := func() {
		if !have {
			p.fail()
		}
		entries = append(entries, cur.String())
		cur.Reset()
		have = false
	}
	for {
		t := p.peek()
		switch t.kind {
		case ckAlpha, ckNum, ckColon, ckSpace, ckBrkt, ckStyle, ckPct, ckLabel:
			cur.WriteString(t.text)
			have = true
			last = p.next()
			continue
		case ckComma:
			flush()
			last = p.next()
			continue
		}
		flush()
		return entries, last
	}
}

func (p *clParser) clickStatement() *cNode {
	first := p.next()
	n := &cNode{kind: "click", closer: -1}
	var last token
	switch first.kind {
	case ckCallback:
		n.form = "callback"
		n.cname, _ = p.className()
		s := p.expect(ckStr)
		n.fn, last = s.text, s
		if p.peek().kind == ckStr {
			last = p.next()
			n.tooltip, n.hasTooltip = last.text, true
		}
	case ckLink:
		n.form = "link"
		n.cname, _ = p.className()
		s := p.expect(ckStr)
		n.href, last = s.text, s
		p.linkTail(n, &last)
	default:
		n.cname, _ = p.className()
		switch t := p.peek(); t.kind {
		case ckCallbackName:
			n.form = "call"
			last = p.next()
			n.fn = last.text
			if p.peek().kind == ckCallbackArgs {
				last = p.next()
				n.args, n.hasArgs = last.text, true
			}
			if p.peek().kind == ckStr {
				last = p.next()
				n.tooltip, n.hasTooltip = last.text, true
			}
		case ckHref:
			n.form = "href"
			p.next()
			s := p.expect(ckStr)
			n.href, last = s.text, s
			p.linkTail(n, &last)
		default:
			p.fail()
		}
	}
	n.core = p.finish(first, last, "click")
	return n
}

// linkTail reads the optional tooltip and target after a link's address.
func (p *clParser) linkTail(n *cNode, last *token) {
	if p.peek().kind == ckLinkTarget {
		*last = p.next()
		n.target, n.hasTarget = last.text, true
		return
	}
	if p.peek().kind == ckStr {
		*last = p.next()
		n.tooltip, n.hasTooltip = last.text, true
		if p.peek().kind == ckLinkTarget {
			*last = p.next()
			n.target, n.hasTarget = last.text, true
		}
	}
}

// clAccTextRe is commonDb's `/\n\s+/g`.
var clAccTextRe = regexp.MustCompile(`\n[` + jsSpace + `]+`)

// clAccText is what commonDb keeps of an accessibility text: a line break takes
// the white space after it.
func clAccText(s string) string { return clAccTextRe.ReplaceAllString(s, "\n") }
