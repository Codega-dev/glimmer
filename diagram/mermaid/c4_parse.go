package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The C4 parser is c4Diagram.jison's grammar as recursive descent over the
// scanner's tokens. It builds the statement tree the database walks (c4Db.ts,
// c4_read.go) and one core per statement, in source order.
//
// The grammar takes a line break between statements; a statement may be
// followed directly by the `}` of its boundary, and the title and accessibility
// statements by the next statement. Whatever the grammar would reject makes the
// statement it sits in a raw one and parsing goes on with the next line, so a
// text Mermaid rejects as a whole reads here except for its faulty lines.

// c4Arg is one argument of a macro: a positional value, or `$key="value"`.
type c4Arg struct {
	named bool
	// key is the name of a named argument, trimmed.
	key string
	// val is the value, trimmed, with its entity codes as written.
	val string
	// sp is the argument's span in the source, quotes (and a named one's `$key=`)
	// included. It is the zero value when the argument has no spelling of its
	// own: an empty one made by commas, `(,` or `,,`.
	sp eSpan
}

// c4Node is one statement of the grammar, as the parser read it.
type c4Node struct {
	// kind is "header", "title", "accTitle", "accDescr", "macro", "boundary",
	// "unclosed" (a boundary whose `}` is missing, which is raw), or "ignored" (valid,
	// but Mermaid's database does nothing with it).
	kind string
	core int
	// closer is a boundary's `}` core, else -1.
	closer int

	// header: the word. macro and boundary: the macro word and its entry.
	word string
	m    *c4Macro
	args []c4Arg
	// closeAt is the source offset of the `)` that ends the argument list, and
	// openAt that of its `(`. Both are -1 when the statement has none of its own.
	openAt, closeAt int
	// value is a title or accessibility statement's text.
	value string
	body  []*c4Node
}

type c4Parser struct {
	tokParser
}

func newC4Parser(f *frame) *c4Parser {
	p := &c4Parser{tokParser: newTokParser(f, c4kNewline, "c4")}
	p.delim = func(kind int) (byte, bool) {
		if kind == c4kStrQ || kind == c4kVal {
			return '"', true
		}
		return 0, false
	}
	return p
}

func (p *c4Parser) fail() { panic(parseFail{"c4"}) }

// document reads statements until the `}` that closes a boundary (inBody) or
// the end of the text.
func (p *c4Parser) document(inBody bool) []*c4Node {
	var out []*c4Node
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			return out
		case t.kind == c4kNewline:
			p.next()
			continue
		case t.kind == c4kRBrace && inBody:
			return out
		}
		start := p.i
		var n *c4Node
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

// terminated checks what follows a statement: a line break, the end of the
// text or a `}`; after a title or accessibility statement a macro may follow
// as well.
func (p *c4Parser) terminated(other bool) {
	switch p.peek().kind {
	case c4kNewline, tkEOF, c4kRBrace:
	case c4kMacro:
		if !other {
			p.fail()
		}
	default:
		p.fail()
	}
}

var c4AccBreak = regexp.MustCompile(`\n\s+`)

// c4AccText is commonDb's setAccDescription: a line break takes the white
// space after it.
func c4AccText(s string) string { return c4AccBreak.ReplaceAllString(s, "\n") }

func (p *c4Parser) statement() *c4Node {
	first := p.peek()
	switch first.kind {
	case c4kHeader:
		// A header word anywhere but the first line is a token the grammar has
		// no place for.
		p.fail()
	case c4kTitle:
		p.next()
		p.terminated(true)
		// `title` and the one character after it.
		_, n := utf8.DecodeRuneInString(first.text[5:])
		v := dec(first.text[5+n:])
		return &c4Node{kind: "title", value: v, closer: -1, core: p.finish(first, first, "title")}
	case c4kAccDescription:
		p.next()
		p.terminated(true)
		_, n := utf8.DecodeRuneInString(first.text[len("accDescription"):])
		v := c4AccText(dec(first.text[len("accDescription")+n:]))
		return &c4Node{kind: "accDescr", value: v, closer: -1, core: p.finish(first, first, "accDescr")}
	case c4kAccTitle:
		p.next()
		v := p.expect(c4kAccTitleVal)
		p.terminated(true)
		return &c4Node{kind: "accTitle", value: strings.TrimSpace(dec(v.text)), closer: -1, core: p.finish(first, v, "accTitle")}
	case c4kAccDescr:
		p.next()
		v := p.expect(c4kAccDescrVal)
		p.terminated(true)
		return &c4Node{kind: "accDescr", value: strings.TrimSpace(c4AccText(dec(v.text))), closer: -1, core: p.finish(first, v, "accDescr")}
	case c4kAccDescrOpen:
		p.next()
		var body token
		has := false
		if p.peek().kind == c4kAccDescrML {
			body, has = p.next(), true
		}
		last := p.expect(c4kAccDescrClose)
		p.terminated(true)
		if !has {
			// An empty block makes no statement in the grammar.
			n := &c4Node{kind: "ignored", closer: -1}
			n.core = p.finish(first, last, kindRaw)
			return n
		}
		return &c4Node{kind: "accDescr", value: strings.TrimSpace(c4AccText(dec(body.text))), closer: -1, core: p.finish(first, last, "accDescr")}
	case c4kMacro:
		return p.macroStatement()
	}
	// A direction line (the grammar takes it as the whole document), a stray
	// `}`, a header word and anything else no rule produced.
	p.fail()
	return nil
}

// macro reads `MACRO (args)`: the word, its entry and its arguments.
func (p *c4Parser) macro() *c4Node {
	first := p.next()
	n := &c4Node{kind: "macro", word: first.text, m: c4MacroByWord[first.text], closer: -1, openAt: -1, closeAt: -1}
	if n.m == nil {
		p.fail()
	}
	switch t := p.peek(); t.kind {
	case c4kOpen:
		p.next()
		n.openAt = p.text.o[t.start]
	case c4kEmpty:
		// `(,`: the grammar's ATTRIBUTE_EMPTY for an empty first argument.
		if !strings.HasPrefix(t.text, "(") {
			p.fail()
		}
		n.openAt = p.text.o[t.start]
		p.next()
		n.args = append(n.args, c4Arg{})
	default:
		p.fail()
	}
	for {
		t := p.peek()
		switch t.kind {
		case c4kStrQ:
			p.next()
			n.args = append(n.args, c4Arg{val: strings.TrimSpace(dec(t.text)), sp: eSpan{p.tokStart(t), p.tokEnd(t)}})
			continue
		case c4kStr:
			p.next()
			body := t.text
			lead := len(body) - len(strings.TrimLeft(body, " \t"))
			trail := len(strings.TrimRight(body, " \t"))
			a := c4Arg{val: strings.TrimSpace(dec(body))}
			if lead < trail {
				a.sp = eSpan{p.text.o[t.start+lead], min(p.text.o[t.start+trail-1]+1, len(p.src))}
			}
			n.args = append(n.args, a)
			continue
		case c4kEmpty:
			p.next()
			a := c4Arg{}
			if strings.Contains(t.text, `""`) {
				a.sp = eSpan{p.text.o[t.end-2], min(p.text.o[t.end-1]+1, len(p.src))}
			}
			n.args = append(n.args, a)
			continue
		case c4kKey:
			p.next()
			v := p.peek()
			if v.kind != c4kVal {
				p.fail()
			}
			p.next()
			n.args = append(n.args, c4Arg{named: true, key: strings.TrimSpace(dec(t.text)), val: strings.TrimSpace(dec(v.text)),
				sp: eSpan{p.text.o[t.start-1], p.tokEnd(v)}})
			continue
		case c4kClose:
			p.next()
			n.closeAt = p.text.o[t.start]
		default:
			p.fail()
		}
		break
	}
	if len(n.args) == 0 {
		// `PERSON attributes` needs at least one.
		p.fail()
	}
	return n
}

// macroStatement reads an element, relation, update or layout macro, or a
// boundary with its body.
func (p *c4Parser) macroStatement() *c4Node {
	startTok := p.peek()
	startIdx := p.i
	n := p.macro()
	lastClose := p.toks[p.i-1]
	switch n.m.cat {
	case "boundary", "deploy":
		return p.boundary(n, startTok, startIdx)
	}
	p.terminated(false)
	kind := map[string]string{"person": "element", "container": "element", "rel": "rel", "relindex": "rel",
		"updel": "update", "updrel": "update", "layout": "layout"}[n.m.cat]
	n.core = p.finish(startTok, lastClose, kind)
	return n
}

// boundary reads what follows a boundary's header: `{` and a line break, or a
// line break and `{`, then the statements and the closing `}`.
func (p *c4Parser) boundary(n *c4Node, startTok token, startIdx int) *c4Node {
	n.kind = "boundary"
	switch p.peek().kind {
	case c4kLBrace:
		p.next()
		if p.peek().kind != c4kNewline {
			p.fail()
		}
	case c4kNewline:
		p.next()
		if p.peek().kind != c4kLBrace {
			p.fail()
		}
		p.next()
	default:
		p.fail()
	}
	brace := p.toks[p.i-1]
	// The header is one statement from its macro word to the `{` (and the line
	// break after it). The body is read statement by statement; the header's
	// core is added now so it comes first in source order.
	n.core = p.addCore(core{start: p.tokStart(startTok), end: p.stmtEnd(brace), kind: "subgraph"})
	n.body = p.document(true)
	if p.peek().kind == tkEOF {
		// No `}`: Mermaid rejects the diagram. The header is the statement it
		// cannot read; what was inside it reads at the level the header sat.
		p.cores[n.core].kind = kindRaw
		n.kind = "unclosed"
		return n
	}
	closeTok := p.next()
	p.terminated(false)
	n.closer = p.addCore(core{start: p.tokStart(closeTok), end: p.stmtEnd(closeTok), kind: "subgraph-end"})
	return n
}
