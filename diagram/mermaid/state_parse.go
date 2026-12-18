package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// The state parser is stateDiagram.jison's grammar as recursive descent over
// the scanner's tokens. It builds the statement tree the database walks
// (stateDb.ts and dataFetcher.ts, state_read.go) and one core per statement,
// in source order. The grammar has no statement separator, so a statement
// ends where its last token does, and several can share a line.

// sNode is one statement of the grammar's `document`, as the parser read it.
type sNode struct {
	// kind is "state", "relation", "classDef", "style", "class", "dir",
	// "accTitle", "accDescr", "divider" or "ignored" (valid, but Mermaid's
	// database does nothing with it).
	kind string
	// core is the statement's core; for a composite, its header's.
	core int
	// closer is the core of a composite's `}`, else -1.
	closer int

	// state
	id      string
	typ     string // "default", "fork", "join", "choice", "divider"; "" for a note's state
	descr   string
	hasDesc bool
	// form says how a state was spelled: "bare" (`A`), "descr" (`A : text`),
	// "as" (`state "text" as A`), "type" (`state A <<fork>>`), "composite"
	// (`state A {`, with or without `"text" as`), "note".
	form      string
	classes   []string // the `:::` classes
	composite bool
	doc       []*sNode
	note      *sNote
	// pos is 1 for a start `[*]`, 2 for an end, once translated.
	pos       int
	edgeState bool

	// relation
	a, b   *sNode
	rdescr string

	// region marks a node the database made out of a `--` split; divID is the
	// id a `--` statement was given, in text order.
	region bool
	divID  string

	// classDef, style, class
	name   string
	ids    []string
	styles string
	// dir, accTitle, accDescr
	value string
}

// sNote is a note's position and text.
type sNote struct {
	position string // "left of" or "right of"
	text     string
}

type stParser struct {
	f     *frame
	src   string
	text  *buf
	toks  []token
	i     int
	cores []core
	divs  int
}

func (p *stParser) fail() { panic(parseFail{"state"}) }

func (p *stParser) peek() token { return p.toks[p.i] }

func (p *stParser) next() token {
	t := p.toks[p.i]
	if t.kind != tkEOF {
		p.i++
	}
	return t
}

func (p *stParser) expect(kind int) token {
	if p.peek().kind != kind {
		p.fail()
	}
	return p.next()
}

func (p *stParser) tokStart(t token) int { return p.text.o[t.start] }

func (p *stParser) tokEnd(t token) int {
	if t.end <= t.start {
		return p.text.o[t.start]
	}
	return min(p.text.o[t.end-1]+1, len(p.src))
}

// lineEndAt is the source offset after the first line break at or after pos.
func (p *stParser) lineEndAt(pos int) int {
	pos = min(max(pos, 0), len(p.src))
	if i := strings.IndexByte(p.src[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	if i := strings.IndexByte(p.src[pos:], '\r'); i >= 0 {
		return pos + i + 1
	}
	return len(p.src)
}

// stmtEnd is where a statement whose last token is last ends: at the first
// line break between it and the next token, so a comment after it on its line
// goes with it; at its last token when the next statement is on the same line.
func (p *stParser) stmtEnd(last token) int {
	end := p.tokEnd(last)
	next := p.toks[p.i]
	if next.kind == skNL {
		return min(p.text.o[next.start]+1, len(p.src))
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
func (p *stParser) try(f func()) (ok bool) {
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

// recoverRaw makes a raw statement of everything from token start to the end
// of the line the parser stopped on (the line of the token it could not take),
// and resumes after it. A statement that is still open at the end of the text
// (a composite with no `}`) takes only its first line, so what follows it is
// read as statements of its own.
func (p *stParser) recoverRaw(start int) {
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

// document reads statements until the `}` that closes a composite (inStruct)
// or the end of the text.
func (p *stParser) document(inStruct bool) []*sNode {
	var out []*sNode
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			return out
		case t.kind == skNL:
			p.next()
			continue
		case t.kind == skStructStop && inStruct:
			return out
		}
		start := p.i
		var n *sNode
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

// addCore appends a statement's core and returns its index.
func (p *stParser) addCore(c core) int {
	p.cores = append(p.cores, c)
	return len(p.cores) - 1
}

// finish adds the core of a statement that began at token first and ended at
// last, with the statement's kind.
func (p *stParser) finish(first, last token, kind string) int {
	return p.addCore(core{start: p.tokStart(first), end: p.stmtEnd(last), kind: kind})
}

func (p *stParser) statement() *sNode {
	first := p.peek()
	switch first.kind {
	case skID, skEdge:
		return p.idStatement()
	case skClassDef:
		return p.classDef()
	case skStyle:
		p.next()
		ids := p.expect(skStyleIDs)
		opts := p.expect(skStyleOpts)
		n := &sNode{kind: "style", ids: splitIDs(ids.text), styles: opts.text, closer: -1}
		n.core = p.finish(first, opts, "style")
		return n
	case skClass:
		p.next()
		ids := p.expect(skClassIDs)
		cls := p.expect(skStyleClass)
		n := &sNode{kind: "class", ids: splitIDs(ids.text), styles: cls.text, closer: -1}
		n.core = p.finish(first, cls, "class")
		return n
	case skStateKw:
		return p.stateStatement()
	case skNote:
		return p.noteStatement()
	case skAccTitle:
		p.next()
		v := p.expect(skAccTitleValue)
		n := &sNode{kind: "accTitle", value: strings.TrimSpace(v.text), closer: -1}
		n.core = p.finish(first, v, "accTitle")
		return n
	case skAccDescr:
		p.next()
		v := p.expect(skAccDescrValue)
		n := &sNode{kind: "accDescr", value: strings.TrimSpace(v.text), closer: -1}
		n.core = p.finish(first, v, "accDescr")
		return n
	case skAccDescrOpen:
		p.next()
		var body token
		hasBody := false
		if p.peek().kind == skAccDescrML {
			body = p.next()
			hasBody = true
		}
		last := p.expect(skAccDescrClose)
		if !hasBody {
			// An empty block makes no statement in the grammar.
			n := &sNode{kind: "ignored", closer: -1}
			n.core = p.finish(first, last, kindRaw)
			return n
		}
		// Mermaid's database trims every line of a block description.
		lines := strings.Split(strings.TrimSpace(body.text), "\n")
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		n := &sNode{kind: "accDescr", value: strings.Join(lines, "\n"), closer: -1}
		n.core = p.finish(first, last, "accDescr")
		return n
	case skDirTB, skDirBT, skDirRL, skDirLR:
		p.next()
		v := map[int]string{skDirTB: "TB", skDirBT: "BT", skDirRL: "RL", skDirLR: "LR"}[first.kind]
		n := &sNode{kind: "dir", value: v, closer: -1}
		n.core = p.finish(first, first, "direction")
		return n
	case skConcurrent:
		p.next()
		p.divs++
		n := &sNode{kind: "divider", divID: "divider-id-" + strconv.Itoa(p.divs), closer: -1}
		n.core = p.finish(first, first, "subgraph-end")
		return n
	case skHide:
		p.next()
		return p.ignored(first, first)
	case skScale:
		p.next()
		w := p.expect(skWidth)
		return p.ignored(first, w)
	}
	// `click` (a lexical form of its own) and everything else the grammar
	// does not take at the start of a statement.
	p.fail()
	return nil
}

// ignored makes a statement the grammar accepts and the database does nothing
// with: its core is raw, the editor flags it, and the writer keeps it.
func (p *stParser) ignored(first, last token) *sNode {
	n := &sNode{kind: "ignored", closer: -1}
	n.core = p.finish(first, last, kindRaw)
	return n
}

func splitIDs(s string) []string {
	var out []string
	for _, id := range strings.Split(s, ",") {
		out = append(out, strings.TrimSpace(id))
	}
	return out
}

// idStatement reads `idStatement`, then `DESCR` or `--> idStatement DESCR?`.
func (p *stParser) idStatement() *sNode {
	first := p.peek()
	a, last := p.endpoint()
	if p.peek().kind == skArrow {
		p.next()
		b, l2 := p.endpoint()
		last = l2
		n := &sNode{kind: "relation", a: a, b: b, closer: -1, form: "relation"}
		if p.peek().kind == skDescr {
			d := p.next()
			last = d
			n.rdescr = trimColon(d.text)
		}
		n.core = p.finish(first, last, "edge")
		return n
	}
	a.form = "bare"
	if p.peek().kind == skDescr {
		d := p.next()
		last = d
		a.descr, a.hasDesc = trimColon(d.text), true
		a.form = "descr"
	}
	a.core = p.finish(first, last, "node")
	return a
}

// trimColon is stateDb's trimColon.
func trimColon(s string) string {
	if strings.HasPrefix(s, ":") {
		return strings.TrimSpace(s[1:])
	}
	return strings.TrimSpace(s)
}

// endpoint reads one idStatement: an id or `[*]`, with an optional `:::class`.
func (p *stParser) endpoint() (*sNode, token) {
	t := p.peek()
	if t.kind != skID && t.kind != skEdge {
		p.fail()
	}
	p.next()
	n := &sNode{kind: "state", id: strings.TrimSpace(t.text), typ: "default", closer: -1, edgeState: t.kind == skEdge}
	last := t
	if p.peek().kind == skStyleSep {
		p.next()
		c := p.expect(skID)
		n.classes = []string{strings.TrimSpace(c.text)}
		last = c
	}
	return n, last
}

func (p *stParser) classDef() *sNode {
	first := p.next()
	var name token
	switch p.peek().kind {
	case skClassDefID:
		name = p.next()
	default:
		// `classDef default ...` lexes as DEFAULT_CLASSDEF_ID, a token the
		// grammar has no rule for.
		p.fail()
	}
	opts := p.expect(skClassDefOpts)
	n := &sNode{kind: "classDef", name: strings.TrimSpace(name.text), styles: strings.TrimSpace(opts.text), closer: -1}
	n.core = p.finish(first, opts, "classDef")
	return n
}

// stateStatement reads what follows the `state` keyword.
func (p *stParser) stateStatement() *sNode {
	kw := p.next()
	t := p.peek()
	switch t.kind {
	case skFork, skJoin, skChoice:
		p.next()
		typ := map[int]string{skFork: "fork", skJoin: "join", skChoice: "choice"}[t.kind]
		n := &sNode{kind: "state", id: strings.TrimSpace(t.text), typ: typ, form: "type", closer: -1}
		n.core = p.finish(kw, t, "node")
		return n
	case skComposit:
		p.next()
		id := strings.TrimSpace(t.text)
		if p.peek().kind != skStructStart {
			// `state X` alone is a bare string to the grammar.
			return p.ignored(kw, t)
		}
		return p.composite(kw, id, "", false)
	case skStateDescr:
		p.next()
		p.expect(skAs)
		idTok := p.expect(skID)
		id, descr := strings.TrimSpace(idTok.text), strings.TrimSpace(t.text)
		if strings.Contains(idTok.text, ":") && p.peek().kind != skStructStart {
			// `state "a" as b : c` splits the id at the colon into two
			// descriptions; the database then builds a nested description.
			return p.ignored(kw, idTok)
		}
		if p.peek().kind == skStructStart {
			return p.composite(kw, id, descr, true)
		}
		n := &sNode{kind: "state", id: id, typ: "default", descr: descr, hasDesc: true, form: "as", closer: -1}
		n.core = p.finish(kw, idTok, "node")
		return n
	}
	p.fail()
	return nil
}

// composite reads `{ document }` after a composite's name.
func (p *stParser) composite(kw token, id, descr string, hasDesc bool) *sNode {
	open := p.expect(skStructStart)
	n := &sNode{kind: "state", id: id, typ: "default", descr: descr, hasDesc: hasDesc, form: "composite", composite: true, closer: -1}
	n.core = p.finish(kw, open, "subgraph")
	n.doc = p.document(true)
	stop := p.expect(skStructStop)
	n.closer = p.finish(stop, stop, "subgraph-end")
	return n
}

// noteStatement reads `note left of ID text`, `note right of ...`, and the
// floating `note "text" as ID`, which the database ignores.
func (p *stParser) noteStatement() *sNode {
	first := p.next()
	switch t := p.peek(); t.kind {
	case skLeftOf, skRightOf:
		p.next()
		id := p.expect(skID)
		text := p.expect(skNoteText)
		pos := "left of"
		if t.kind == skRightOf {
			pos = "right of"
		}
		n := &sNode{kind: "state", id: strings.TrimSpace(id.text), form: "note", closer: -1,
			note: &sNote{position: pos, text: strings.TrimSpace(text.text)}}
		n.core = p.finish(first, text, "note")
		return n
	case skNoteText:
		p.next()
		p.expect(skAs)
		id := p.expect(skID)
		return p.ignored(first, id)
	}
	p.fail()
	return nil
}

var _ = diagram.KindState
