package mermaid

import (
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// The flowchart parser is flow.jison's grammar as recursive descent over the
// scanner's tokens. A statement is parsed whole, into a list of actions, before
// any action runs: a statement that fails to parse changes nothing and becomes
// a raw statement, which is how "keep what you cannot read" and "Mermaid would
// reject this" meet.

// parseFail is panicked inside a statement and recovered at its boundary.
type parseFail struct{ why string }

type parser struct {
	src   string
	text  *buf
	toks  []token
	i     int
	b     *builder
	cores []core
	// ops are the actions of the statement being parsed.
	ops   []func(*builder)
	stack []*sgFrame
	seq   int
	// members and the direction are what the statement just parsed adds to the
	// subgraph it sits in.
	members  []string
	dirSet   bool
	dirValue string
	// headerWord and the direction word are what the header said.
	headerWord string
	dirWord    string
	hasHeader  bool

	// loose and the rs fields serve the writer, which re-reads one statement
	// to learn its shape (which ids, links and decorations it spelled). A
	// loose parse runs no builder actions, so context the statement depends on
	// (how many edges exist for a linkStyle index) is not checked.
	loose bool
	rs    rstmt
	recs  []rstmt
	// vtxBracket is set by vertex when the id carried a bracketed shape.
	vtxBracket bool
}

// sgFrame is a subgraph being read: its header, and what its body holds.
type sgFrame struct {
	headerCore int
	id, title  label
	same       bool
	members    []string
	dir        string
	// body lists the cores of its direct children, so they learn the group's
	// id (an anonymous subgraph is named only when it closes).
	body []int
	seq  int
}

func (p *parser) fail(why string) { panic(parseFail{why}) }

func (p *parser) peek() token { return p.toks[p.i] }

// peekAfterSpaces returns the first token past any spaces, and its index.
func (p *parser) peekAfterSpaces() (token, int) {
	j := p.i
	for p.toks[j].kind == tSpace {
		j++
	}
	return p.toks[j], j
}

func (p *parser) next() token {
	t := p.toks[p.i]
	if t.kind != tEOF {
		p.i++
	}
	return t
}

func (p *parser) skipSpaces() {
	for p.toks[p.i].kind == tSpace {
		p.i++
	}
}

func (p *parser) expect(kind int) token {
	if p.peek().kind != kind {
		p.fail("unexpected token")
	}
	return p.next()
}

func (p *parser) op(f func(*builder)) { p.ops = append(p.ops, f) }

// tokStart and tokEnd are a token's span in the source.
func (p *parser) tokStart(t token) int { return p.text.o[t.start] }

func (p *parser) tokEnd(t token) int {
	if t.end <= t.start {
		return p.text.o[t.start]
	}
	return min(p.text.o[t.end-1]+1, len(p.src))
}

// firstLineEnd is the end of the first line break inside a token, or the end
// of the token when it holds none.
func (p *parser) firstLineEnd(t token) int {
	if k := strings.IndexByte(t.text, '\n'); k >= 0 {
		return min(p.text.o[t.start+k]+1, len(p.src))
	}
	return p.tokEnd(t)
}

// nearestLineEnd is the end of the line a statement that ends at from sits on,
// when only blanks lie between: guess is where the newline token says it ends.
// The two differ after a `}`, where Mermaid's preprocessing drops the blank
// lines and the comment lines that follow, so the newline that is left is the
// last of them, or the one appended at the end of the text, and a statement
// that trusted it would swallow lines that are not its own.
func (p *parser) nearestLineEnd(from, guess int) int {
	i := from
	blanks := func() {
		for i < len(p.src) && (p.src[i] == ' ' || p.src[i] == '\t') {
			i++
		}
	}
	blanks()
	if i < len(p.src) && p.src[i] == '}' {
		// The brace that closes shape data makes no token, so a statement that
		// ends with one ends just before it.
		i++
		blanks()
	}
	switch {
	case i < len(p.src) && p.src[i] == '\n':
		i++
	case i+1 < len(p.src) && p.src[i] == '\r' && p.src[i+1] == '\n':
		i += 2
	case i < len(p.src) && p.src[i] == '\r':
		i++
	default:
		return guess
	}
	return min(i, guess)
}

// run parses a whole document of statements until the end token of the
// subgraph the caller is inside, or the end of the text.
func (p *parser) run() {
	p.header()
	p.document(false)
}

func (p *parser) document(inSub bool) {
	for {
		switch p.peek().kind {
		case tEOF:
			return
		case tNewline, tSpace, tSemi:
			p.next()
		case tEnd:
			if inSub {
				return
			}
			p.statement(func() (string, bool) { p.fail("end outside a subgraph"); return "", false })
		case tSubgraph:
			p.subgraphStmt()
		default:
			p.statement(p.dispatch)
		}
	}
}

// header reads graphConfig: the keyword, its direction, and the separator.
func (p *parser) header() {
	for p.peek().kind == tSpace || p.peek().kind == tNewline {
		p.next()
	}
	start := p.i
	t := p.peek()
	if t.kind == tEOF {
		return
	}
	var end int
	ok := p.try(func() {
		g := p.expect(tGraph)
		p.headerWord = g.text
		switch d := p.peek(); d.kind {
		case tNoDir:
			p.next()
			end = p.firstLineEnd(d)
			p.dirWord = ""
		case tDir:
			p.next()
			p.dirWord = strings.TrimSpace(d.text)
			switch s := p.peek(); s.kind {
			case tSemi, tNewline:
				p.next()
				end = p.firstLineEnd(s)
			case tSpace:
				p.skipSpaces()
				nl := p.expect(tNewline)
				end = p.firstLineEnd(nl)
			default:
				p.fail("direction must end the line")
			}
		default:
			p.fail("missing direction")
		}
	})
	if !ok {
		p.recoverRaw(start)
		return
	}
	p.hasHeader = true
	p.cores = append(p.cores, core{
		start: p.tokStart(p.toks[start]), end: end, kind: "header",
		refs: []diagram.Ref{{Elem: "doc", Part: "direction"}},
	})
}

// try runs f, reporting whether it parsed without a failure.
func (p *parser) try(f func()) (ok bool) {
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

// recoverRaw skips to the end of the statement that began at token start and
// records it as raw.
func (p *parser) recoverRaw(start int) {
	end := p.tokEnd(p.toks[start])
	for {
		t := p.peek()
		if t.kind == tEOF {
			break
		}
		p.next()
		end = p.tokEnd(t)
		if t.kind == tNewline || t.kind == tSemi {
			end = p.firstLineEnd(t)
			break
		}
	}
	first := p.toks[start]
	if first.kind == tEOF {
		return
	}
	p.addCore(core{start: p.tokStart(first), end: end, kind: kindRaw})
}

// addCore adds a statement under the open subgraph, if any.
func (p *parser) addCore(c core) int {
	p.cores = append(p.cores, c)
	idx := len(p.cores) - 1
	if n := len(p.stack); n > 0 {
		p.stack[n-1].body = append(p.stack[n-1].body, idx)
	}
	return idx
}

// statement parses one statement with parse, then runs its actions.
//
// parse returns the statement's kind; it leaves its separator unconsumed
// unless it consumed it itself, and reports through p.sepEnd where the
// statement ends.
func (p *parser) statement(parse func() (string, bool)) {
	start := p.i
	p.ops = nil
	p.members = nil
	p.dirSet = false
	p.rs = rstmt{}
	var kind string
	var noSep bool
	ok := p.try(func() { kind, noSep = parse() })
	if !ok {
		p.recoverRaw(start)
		return
	}
	last := p.toks[p.i-1]
	end := p.tokEnd(last)
	if !noSep {
		sep := p.peek()
		switch sep.kind {
		case tNewline:
			p.next()
			end = p.nearestLineEnd(end, p.firstLineEnd(sep))
		case tSemi:
			p.next()
			end = p.tokEnd(sep)
		case tEOF:
		default:
			p.recoverRaw(start)
			return
		}
	} else if nx := p.peek(); nx.kind == tNewline {
		end = p.nearestLineEnd(end, p.firstLineEnd(nx))
	}
	p.b.refs = nil
	p.rs.kind = kind
	p.recs = append(p.recs, p.rs)
	if !p.loose {
		for _, f := range p.ops {
			f(p.b)
		}
	}
	refs := p.b.refs
	if n := len(p.stack); n > 0 {
		fr := p.stack[n-1]
		fr.members = append(fr.members, p.members...)
		if p.dirSet {
			fr.dir = p.dirValue
		}
	}
	p.addCore(core{start: p.tokStart(p.toks[start]), end: end, kind: kind, refs: refs})
}
