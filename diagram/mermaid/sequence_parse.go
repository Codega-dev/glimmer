package mermaid

import (
	"regexp"
	"strings"
)

// The sequence parser is sequenceDiagram.jison's grammar as recursive descent
// over the scanner's tokens. It builds the statement tree the database walks
// (sequenceDb.ts, sequence_read.go) and one core per statement, in source
// order. A statement ends with the NEWLINE token that follows it (a line break
// or a `;`), so several can share a line.

var seqLineIndent = regexp.MustCompile(`\n[` + jsSpace + `]+`)

// sqSpan is a stretch of the source, offsets from the parsed text; the zero
// value means the part is not there. The writer re-reads one statement and
// patches the spans of the parts an edit changed.
type sqSpan struct{ s, e int }

func (s sqSpan) none() bool { return s.s == 0 && s.e == 0 }

// sqNode is one statement of the grammar, as the parser read it.
type sqNode struct {
	// kind is "participant", "create", "destroy", "message", "note", "links",
	// "link", "properties", "details", "title", "accTitle", "accDescr",
	// "autonumber", "activate", "deactivate", "fragment", "box" or "ignored".
	kind string
	// core is the statement's core; for a fragment or box, its header's.
	core int
	// closer is the core of a fragment's or box's `end`, else -1.
	closer int

	// participant, create, destroy: the keyword (qkParticipant, qkActorKw),
	// the id, the `@{ }` text and its span (the `@` to the `}`), and the alias
	// text with the span of the word after `as`.
	draw   int
	id     string
	idSp   sqSpan
	cfg    string
	hasCfg bool
	cfgSp  sqSpan
	alias  string
	hasAs  bool
	asSp   sqSpan
	// restSp is the span of an alias, a fragment label or a box's text.
	restSp sqSpan
	// created holds the declaration a `create` statement made.
	created *sqNode

	// message and note: the actors in text order with their spans, the arrow
	// and what sits around it, the text and the span of its token (the colon
	// included).
	ids     []string
	idSps   []sqSpan
	arrow   string
	arrowSp sqSpan
	// pre is "()" when a central connection precedes the arrow; mid is "+",
	// "-" or "()" between the arrow and the target.
	pre, mid string
	midSp    sqSpan
	preSp    sqSpan
	text     string
	txtSp    sqSpan
	left     bool
	right    bool
	over     bool

	// autonumber: the numbers written and whether `off` was.
	nums []string
	off  bool

	// title, accTitle, accDescr: the value.
	value string

	// fragment: the keyword token kind, the label, the body and the sections
	// after the first.
	fkind    int
	label    string
	body     []*sqNode
	branches []*sqBranch

	// box: the participant statements it holds.
	inBox bool
}

// sqBranch is a further section of a fragment.
type sqBranch struct {
	kw     int
	core   int
	label  string
	restSp sqSpan
	body   []*sqNode
}

type sqParser struct {
	tokParser
	// comments are the spans the lexer skipped as comments, in source offsets.
	comments []sqSpan
}

func newSeqParser(f *frame) *sqParser {
	return &sqParser{tokParser: newTokParser(f, qkNewline, "sequence")}
}

func (p *sqParser) fail() { panic(parseFail{"sequence"}) }

func (p *sqParser) span(first, last token) sqSpan { return sqSpan{p.tokStart(first), p.tokEnd(last)} }

// setTokens installs the scanner's tokens with the comment tokens taken out;
// the spans they covered are kept for the reader.
func (p *sqParser) setTokens(all []token) {
	p.toks = all[:0:0]
	// The grammar's `<<EOF>>` rule gives a NEWLINE at the end of the text, which
	// ends a last statement whose line break the lexer's white space took.
	if n := len(all); n > 0 && all[n-1].kind == tkEOF && (n == 1 || all[n-2].kind != tkError) {
		eof := all[n-1]
		all = append(all[:n-1:n-1], token{kind: qkNewline, start: eof.start, end: eof.end}, eof)
	}
	for _, t := range all {
		if t.kind == qkComment {
			p.comments = append(p.comments, sqSpan{p.tokStart(t), p.tokEnd(t)})
			continue
		}
		p.toks = append(p.toks, t)
	}
}

// trimmedSpan is the span of a token whose text the lexer trimmed: the text
// still starts where the token does.
func (p *sqParser) trimmedSpan(t token) sqSpan {
	if len(t.text) == 0 {
		return sqSpan{p.tokStart(t), p.tokStart(t)}
	}
	return sqSpan{p.tokStart(t), min(p.text.o[t.start+len(t.text)-1]+1, len(p.src))}
}

// stops are the token kinds that end a body.
type sqStops []int

func (s sqStops) has(k int) bool {
	for _, x := range s {
		if x == k {
			return true
		}
	}
	return false
}

// document reads statements until a token of stops or the end of the text.
func (p *sqParser) document(stops sqStops) []*sqNode {
	var out []*sqNode
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			return out
		case t.kind == qkNewline:
			p.next()
			continue
		case stops.has(t.kind):
			return out
		}
		start := p.i
		var n *sqNode
		coresBefore := len(p.cores)
		if ok := p.try(func() { n = p.statement() }); !ok {
			p.cores = p.cores[:coresBefore]
			p.recoverRaw(start)
			continue
		}
		if n != nil {
			out = append(out, n)
		}
	}
}

func (p *sqParser) newlineAhead() {
	if p.peek().kind != qkNewline {
		p.fail()
	}
}

func (p *sqParser) statement() *sqNode {
	first := p.peek()
	switch first.kind {
	case qkParticipant, qkActorKw, qkDestroy:
		return p.participant(false)
	case qkCreate:
		p.next()
		switch p.peek().kind {
		case qkParticipant, qkActorKw, qkDestroy:
		default:
			p.fail()
		}
		n := p.participant(true)
		return n
	case qkBox:
		return p.box()
	case qkAutonumber:
		return p.autonumber()
	case qkActivate, qkDeactivate:
		p.next()
		a := p.expect(qkActor)
		p.newlineAhead()
		n := &sqNode{kind: "activate", closer: -1, id: a.text, idSp: p.trimmedSpan(a)}
		if first.kind == qkDeactivate {
			n.kind = "deactivate"
		}
		n.core = p.finish(first, a, n.kind)
		return n
	case qkNote:
		return p.note()
	case qkLinks, qkLink, qkProperties, qkDetails:
		return p.actorText()
	case qkTitle, qkLegacyTitle:
		p.next()
		skip := 6
		if first.kind == qkLegacyTitle {
			skip = 7
		}
		// The database keeps the rest of the line as it is: no trim.
		n := &sqNode{kind: "title", closer: -1, value: dec(skipRunes(first.text, skip))}
		n.core = p.finish(first, first, "title")
		return n
	case qkAccTitle:
		p.next()
		v := p.expect(qkAccTitleValue)
		n := &sqNode{kind: "accTitle", closer: -1, value: jsTrimSpace(dec(v.text))}
		n.core = p.finish(first, v, "accTitle")
		return n
	case qkAccDescr:
		p.next()
		v := p.expect(qkAccDescrValue)
		n := &sqNode{kind: "accDescr", closer: -1, value: jsTrimSpace(dec(v.text))}
		n.core = p.finish(first, v, "accDescr")
		return n
	case qkAccDescrOpen:
		p.next()
		var body token
		hasBody := false
		if p.peek().kind == qkAccDescrML {
			body = p.next()
			hasBody = true
		}
		last := p.expect(qkAccDescrClose)
		if !hasBody {
			// An empty block makes no statement in the grammar.
			n := &sqNode{kind: "ignored", closer: -1}
			n.core = p.finish(first, last, kindRaw)
			return n
		}
		// Mermaid's database takes the white space after each line break out of a
		// block description (`replace(/\n\s+/g, "\n")`), and the ends of the whole.
		n := &sqNode{kind: "accDescr", closer: -1, value: seqLineIndent.ReplaceAllString(jsTrimSpace(dec(body.text)), "\n")}
		n.core = p.finish(first, last, "accDescr")
		return n
	case qkLoop, qkRect, qkOpt, qkAlt, qkPar, qkParOver, qkCritical, qkBreak:
		return p.fragment()
	case qkActor:
		return p.signal()
	case qkInvalid:
		// The grammar reads a stray character as an empty line.
		p.next()
		n := &sqNode{kind: "ignored", closer: -1}
		n.core = p.finish(first, first, kindRaw)
		return n
	}
	p.fail()
	return nil
}

func skipRunes(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[i:]
		}
		n--
	}
	return ""
}

// actor reads `ACTOR | link`.
func (p *sqParser) actor() (string, sqSpan, token) {
	t := p.peek()
	switch t.kind {
	case qkActor:
		p.next()
		return t.text, p.trimmedSpan(t), t
	case qkLink:
		p.next()
		return t.text, p.span(t, t), t
	}
	p.fail()
	return "", sqSpan{}, t
}

// participant reads participant_statement: `participant|actor|destroy` and what
// follows. A create statement wraps one of them.
func (p *sqParser) participant(create bool) *sqNode {
	var createTok token
	first := p.peek()
	if create {
		createTok = p.toks[p.i-1]
		first = createTok
	}
	kw := p.next()
	n := &sqNode{kind: "participant", closer: -1, draw: kw.kind}
	if kw.kind == qkDestroy {
		n.kind = "destroy"
	}
	a, sp, last := p.actor()
	n.id, n.idSp = a, sp
	if kw.kind != qkDestroy && p.peek().kind == qkCfgStart {
		cs := p.next()
		c := p.expect(qkCfgContent)
		end := p.expect(qkCfgEnd)
		n.cfg, n.hasCfg = c.text, true
		n.cfgSp = sqSpan{p.tokStart(cs), p.tokEnd(end)}
		last = end
		if as := p.peek(); as.kind == qkAs {
			p.next()
			r := p.expect(qkRest)
			n.alias, n.hasAs = r.text, true
			n.asSp = p.span(as, as)
			n.restSp = p.span(r, r)
			last = r
		}
	} else if kw.kind != qkDestroy && p.peek().kind == qkAs {
		as := p.next()
		r := p.expect(qkRest)
		n.alias, n.hasAs = r.text, true
		n.asSp = p.span(as, as)
		n.restSp = p.span(r, r)
		last = r
	}
	p.newlineAhead()
	kind := "participant"
	if kw.kind == qkDestroy {
		kind = "destroy"
	}
	if create {
		c := &sqNode{kind: "create", closer: -1, created: n, id: n.id}
		c.core = p.finish(first, last, "create")
		n.core = c.core
		return c
	}
	n.core = p.finish(first, last, kind)
	return n
}

// box reads `box restOfLine box_section end`.
func (p *sqParser) box() *sqNode {
	first := p.next()
	r := p.expect(qkRest)
	n := &sqNode{kind: "box", closer: -1, label: r.text, restSp: p.span(r, r)}
	n.core = p.finish(first, r, "subgraph")
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			p.fail()
		case t.kind == qkNewline:
			p.next()
			continue
		case t.kind == qkEnd:
			end := p.next()
			n.closer = p.addCore(core{start: p.tokStart(end), end: p.stmtEnd(end), kind: "subgraph-end"})
			return n
		}
		start := p.i
		coresBefore := len(p.cores)
		var c *sqNode
		ok := p.try(func() {
			switch p.peek().kind {
			case qkParticipant, qkActorKw, qkDestroy:
				c = p.participant(false)
			default:
				p.fail()
			}
		})
		if !ok {
			p.cores = p.cores[:coresBefore]
			p.recoverRaw(start)
			continue
		}
		c.inBox = true
		n.body = append(n.body, c)
	}
}

// autonumber reads the four forms of `autonumber`.
func (p *sqParser) autonumber() *sqNode {
	first := p.next()
	n := &sqNode{kind: "autonumber", closer: -1}
	last := first
	switch t := p.peek(); t.kind {
	case qkOff:
		p.next()
		n.off = true
		last = t
	case qkNum:
		p.next()
		n.nums = append(n.nums, t.text)
		last = t
		if t2 := p.peek(); t2.kind == qkNum {
			p.next()
			n.nums = append(n.nums, t2.text)
			last = t2
		}
	}
	p.newlineAhead()
	n.core = p.finish(first, last, "autonumber")
	return n
}

// note reads note_statement.
func (p *sqParser) note() *sqNode {
	first := p.next()
	n := &sqNode{kind: "note", closer: -1}
	switch t := p.peek(); t.kind {
	case qkLeftOf, qkRightOf:
		p.next()
		n.left, n.right = t.kind == qkLeftOf, t.kind == qkRightOf
		n.arrowSp = p.span(t, t)
		id, sp, _ := p.actor()
		n.ids, n.idSps = []string{id}, []sqSpan{sp}
	case qkOver:
		p.next()
		n.over = true
		n.arrowSp = p.span(t, t)
		id, sp, _ := p.actor()
		n.ids, n.idSps = []string{id}, []sqSpan{sp}
		if p.peek().kind == qkComma {
			p.next()
			id, sp, _ := p.actor()
			n.ids, n.idSps = append(n.ids, id), append(n.idSps, sp)
		}
	default:
		p.fail()
	}
	txt := p.expect(qkTxt)
	n.text, n.txtSp = txt.text, p.span(txt, txt)
	p.newlineAhead()
	n.core = p.finish(first, txt, "note")
	return n
}

// actorText reads `links|link|properties|details actor text2`.
func (p *sqParser) actorText() *sqNode {
	first := p.next()
	n := &sqNode{closer: -1}
	switch first.kind {
	case qkLinks:
		n.kind = "links"
	case qkLink:
		n.kind = "link"
	case qkProperties:
		n.kind = "properties"
	default:
		n.kind = "details"
	}
	id, sp, _ := p.actor()
	n.ids, n.idSps = []string{id}, []sqSpan{sp}
	txt := p.expect(qkTxt)
	n.text, n.txtSp = txt.text, p.span(txt, txt)
	p.newlineAhead()
	n.core = p.finish(first, txt, n.kind)
	return n
}

// signal reads the signal productions: `actor [()] signaltype [+|-|()] actor text2`.
func (p *sqParser) signal() *sqNode {
	first := p.peek()
	n := &sqNode{kind: "message", closer: -1}
	id, sp, _ := p.actor()
	n.ids, n.idSps = []string{id}, []sqSpan{sp}
	if t := p.peek(); t.kind == qkParens {
		p.next()
		n.pre, n.preSp = "()", p.span(t, t)
	}
	at := p.expect(qkArrow)
	n.arrow, n.arrowSp = strings.ToLower(at.text), p.span(at, at)
	if n.pre == "" {
		switch t := p.peek(); t.kind {
		case qkPlus:
			p.next()
			n.mid, n.midSp = "+", p.span(t, t)
		case qkMinus:
			p.next()
			n.mid, n.midSp = "-", p.span(t, t)
		case qkParens:
			p.next()
			n.mid, n.midSp = "()", p.span(t, t)
		}
	} else if t := p.peek(); t.kind == qkParens {
		p.next()
		n.mid, n.midSp = "()", p.span(t, t)
	}
	id, sp, _ = p.actor()
	n.ids, n.idSps = append(n.ids, id), append(n.idSps, sp)
	txt := p.expect(qkTxt)
	n.text, n.txtSp = txt.text, p.span(txt, txt)
	p.newlineAhead()
	n.core = p.finish(first, txt, "message")
	return n
}

// fragment reads loop, rect, opt, alt, par, par_over, critical and break with
// their sections.
func (p *sqParser) fragment() *sqNode {
	first := p.next()
	r := p.expect(qkRest)
	n := &sqNode{kind: "fragment", closer: -1, fkind: first.kind, label: r.text, restSp: p.span(r, r)}
	n.core = p.finish(first, r, "subgraph")
	stops := sqStops{qkEnd}
	var branchKw int
	switch first.kind {
	case qkAlt:
		branchKw = qkElse
	case qkPar, qkParOver:
		branchKw = qkAnd
	case qkCritical:
		branchKw = qkOption
	}
	if branchKw != 0 {
		stops = append(stops, branchKw)
	}
	n.body = p.document(stops)
	for p.peek().kind == branchKw && branchKw != 0 {
		kw := p.next()
		br := p.expect(qkRest)
		b := &sqBranch{kw: kw.kind, label: br.text, restSp: p.span(br, br)}
		b.core = p.finish(kw, br, "branch")
		b.body = p.document(stops)
		n.branches = append(n.branches, b)
	}
	end := p.expect(qkEnd)
	n.closer = p.addCore(core{start: p.tokStart(end), end: p.stmtEnd(end), kind: "subgraph-end"})
	return n
}
