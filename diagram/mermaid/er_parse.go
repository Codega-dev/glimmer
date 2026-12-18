package mermaid

import "strings"

// The entity relationship parser is erDiagram.jison's grammar as recursive
// descent over the scanner's tokens. It builds the statement tree the database
// walks (erDb.ts, er_read.go) and one core per statement, in source order. The
// grammar has no statement separator, so a statement ends where its last token
// does, and several can share a line.

// eSpan is a stretch of the source, offsets from the parsed text; the zero
// value means the part is not there. The writer re-reads one statement and
// patches the spans of the parts an edit changed.
type eSpan struct{ s, e int }

// eAttr is one attribute of an entity block.
type eAttr struct {
	typ, name  string
	keys       []string
	comment    string
	hasComment bool
	core       int
	// idx is the attribute's place in its entity's list, over all its blocks.
	idx int
	// sp is the whole attribute; typeSp, nameSp, keysSp, commentSp its parts.
	sp, typeSp, nameSp, keysSp, commentSp eSpan
}

// eEnd is one end of a relationship.
type eEnd struct {
	name    string
	classes []string
	nameSp  eSpan
	clsSp   eSpan
}

// eNode is one statement of the grammar's `document`, as the parser read it.
type eNode struct {
	// kind is "entity", "relation", "classDef", "style", "class", "dir",
	// "accTitle", "accDescr", "subgraph" or "ignored" (valid, but Mermaid's
	// database does nothing with it).
	kind string
	// core is the statement's core; for an entity with a block, its header's.
	core int
	// closer is the core of an entity block's `}` or a subgraph's `end`, else -1.
	closer int

	// entity: its name, alias and `:::` classes, and its block.
	end      eEnd
	alias    string
	hasAlias bool
	aliasSp  eSpan
	hasBlock bool
	openSp   eSpan
	attrs    []*eAttr

	// relation: the ends, the two cardinalities in text order, the role.
	a, b         *eEnd
	cardL, cardR int
	identifying  bool
	role         string
	relSp        eSpan
	roleSp       eSpan

	// classDef, style, class
	ids    []string
	styles []string
	// class: the class names that follow the ids.
	names []string
	// dir, accTitle, accDescr
	value string
	// subgraph
	id, title string
	hasTitle  bool
	titleSp   eSpan
	idSp      eSpan
	body      []*eNode
	// word is the text of the keyword token of classDef, class, style and
	// accTitle statements: erDb.ts's statement value, which a subgraph lists.
	word string
}

type erParser struct {
	tokParser
}

func newERParser(f *frame) *erParser {
	return &erParser{tokParser: newTokParser(f, ekNewline, "er")}
}

func (p *erParser) fail() { panic(parseFail{"er"}) }

// dec turns the markers encodeEntities made back into the `#name;` written.
func dec(s string) string { return decodeEntities(s) }

func unquote(s string) string { return strings.ReplaceAll(s, `"`, "") }

// document reads statements until the `end` that closes a subgraph (inSub) or
// the end of the text.
func (p *erParser) document(inSub bool) []*eNode {
	var out []*eNode
	for {
		t := p.peek()
		switch {
		case t.kind == tkEOF:
			return out
		case t.kind == ekNewline:
			p.next()
			continue
		case t.kind == ekEnd && inSub:
			return out
		}
		start := p.i
		var n *eNode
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

func (p *erParser) span(first, last token) eSpan {
	return eSpan{p.tokStart(first), p.tokEnd(last)}
}

func (p *erParser) statement() *eNode {
	first := p.peek()
	switch first.kind {
	case ekEntityName, ekUnicode, ekNum, ekDecimal, ekEntityOne:
		return p.entityStatement()
	case ekClassDef:
		return p.classDef()
	case ekStyle:
		p.next()
		ids, _ := p.idList()
		styles, last := p.stylesOpt()
		end := p.separator(&last)
		n := &eNode{kind: "style", ids: ids, styles: styles, closer: -1, word: first.text}
		n.core = p.finishTo(first, last, "style", end)
		return n
	case ekClass:
		p.next()
		ids, _ := p.idList()
		names, last := p.idList()
		n := &eNode{kind: "class", ids: ids, names: names, closer: -1, word: first.text}
		n.core = p.finish(first, last, "class")
		return n
	case ekSubgraph:
		return p.subgraph()
	case ekAccTitle:
		p.next()
		v := p.expect(ekAccTitleValue)
		n := &eNode{kind: "accTitle", value: strings.TrimSpace(dec(v.text)), closer: -1}
		n.core = p.finish(first, v, "accTitle")
		return n
	case ekAccDescr:
		p.next()
		v := p.expect(ekAccDescrValue)
		n := &eNode{kind: "accDescr", value: strings.TrimSpace(dec(v.text)), closer: -1}
		n.core = p.finish(first, v, "accDescr")
		return n
	case ekAccDescrOpen:
		p.next()
		var body token
		hasBody := false
		if p.peek().kind == ekAccDescrML {
			body = p.next()
			hasBody = true
		}
		last := p.expect(ekAccDescrClose)
		if !hasBody {
			// An empty block makes no statement in the grammar.
			n := &eNode{kind: "ignored", closer: -1}
			n.core = p.finish(first, last, kindRaw)
			return n
		}
		// Mermaid's database trims every line of a block description.
		lines := strings.Split(strings.TrimSpace(dec(body.text)), "\n")
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		n := &eNode{kind: "accDescr", value: strings.Join(lines, "\n"), closer: -1}
		n.core = p.finish(first, last, "accDescr")
		return n
	case ekDirTB, ekDirBT, ekDirRL, ekDirLR:
		p.next()
		v := map[int]string{ekDirTB: "TB", ekDirBT: "BT", ekDirRL: "RL", ekDirLR: "LR"}[first.kind]
		n := &eNode{kind: "dir", value: v, closer: -1}
		n.core = p.finish(first, first, "direction")
		return n
	}
	p.fail()
	return nil
}

// separator takes the NEWLINE, `;` or end of input a classDef or style statement
// ends with; a `;` is part of the statement. It returns where the statement's
// core ends when that is the line break the separator is, else -1.
func (p *erParser) separator(last *token) int {
	switch t := p.peek(); t.kind {
	case ekNewline:
		p.next()
		return min(p.text.o[t.start]+1, len(p.src))
	case ekSemi:
		*last = p.next()
	case tkEOF:
	default:
		p.fail()
	}
	return -1
}

// finishTo adds the core of a statement that ended with a line break at end, or
// as finish does when end is -1.
func (p *erParser) finishTo(first, last token, kind string, end int) int {
	if end < 0 {
		return p.finish(first, last, kind)
	}
	return p.addCore(core{start: p.tokStart(first), end: end, kind: kind})
}

// idList reads `ID (, ID)*`, where an ID is a UNICODE_TEXT or a STYLE_TEXT.
func (p *erParser) idList() ([]string, token) {
	t := p.peek()
	if t.kind != ekUnicode && t.kind != ekStyleText {
		p.fail()
	}
	p.next()
	ids, last := []string{dec(t.text)}, t
	for p.peek().kind == ekComma {
		p.next()
		t := p.peek()
		if t.kind != ekUnicode && t.kind != ekStyleText {
			p.fail()
		}
		p.next()
		ids, last = append(ids, dec(t.text)), t
	}
	return ids, last
}

// stylesOpt reads `style (, style)*`, each style a run of STYLE_TEXT, `:` and
// `#` tokens joined with nothing between them.
func (p *erParser) stylesOpt() ([]string, token) {
	var out []string
	var last token
	one := func() {
		var b strings.Builder
		n := 0
		for {
			t := p.peek()
			if t.kind != ekStyleText && t.kind != ekNum && t.kind != ekColon && t.kind != ekBrkt {
				break
			}
			p.next()
			b.WriteString(t.text)
			last = t
			n++
		}
		if n == 0 {
			p.fail()
		}
		out = append(out, dec(b.String()))
	}
	one()
	for p.peek().kind == ekComma {
		p.next()
		one()
	}
	return out, last
}

func (p *erParser) classDef() *eNode {
	first := p.next()
	ids, _ := p.idList()
	styles, last := p.stylesOpt()
	end := p.separator(&last)
	n := &eNode{kind: "classDef", ids: ids, styles: styles, closer: -1, word: first.text}
	n.core = p.finishTo(first, last, "classDef", end)
	return n
}

// entityName reads one name: a quoted one loses its quotes.
func (p *erParser) entityName() (string, token) {
	t := p.peek()
	switch t.kind {
	case ekEntityName, ekUnicode, ekNum, ekDecimal, ekEntityOne:
		p.next()
		return dec(unquote(t.text)), t
	}
	p.fail()
	return "", t
}

// classes reads an optional `:::ID,ID`.
func (p *erParser) classes() (cls []string, sp eSpan, last token, ok bool) {
	if p.peek().kind != ekStyleSep {
		return nil, eSpan{}, last, false
	}
	sep := p.next()
	ids, l := p.idList()
	return ids, p.span(sep, l), l, true
}

func cardinality(kind int) bool {
	switch kind {
	case ekZeroOrOne, ekZeroOrMore, ekOneOrMore, ekOnlyOne, ekMDParent:
		return true
	}
	return false
}

// entityStatement reads every statement that starts with an entity name: the
// entity itself (with an alias, classes and a block of attributes) or a
// relationship.
func (p *erParser) entityStatement() *eNode {
	first := p.peek()
	name, nameTok := p.entityName()
	n := &eNode{kind: "entity", closer: -1}
	n.end = eEnd{name: name, nameSp: p.span(nameTok, nameTok)}
	last := nameTok

	if p.peek().kind == ekSQS {
		open := p.next()
		alias, _ := p.entityName()
		cl := p.expect(ekSQE)
		n.alias, n.hasAlias = alias, true
		n.aliasSp = p.span(open, cl)
		last = cl
	}
	if cls, sp, l, ok := p.classes(); ok {
		n.end.classes, n.end.clsSp, last = cls, sp, l
	}
	if !n.hasAlias && cardinality(p.peek().kind) {
		return p.relationship(first, n)
	}
	if p.peek().kind == ekBlockStart {
		open := p.next()
		n.hasBlock = true
		n.openSp = p.span(open, open)
		n.core = p.finish(first, open, "entity")
		n.attrs = p.attributes()
		stop := p.expect(ekBlockStop)
		n.closer = p.finish(stop, stop, "subgraph-end")
		return n
	}
	n.core = p.finish(first, last, "node")
	return n
}

// relationship reads what follows `NAME [:::CLASSES]` of a relationship.
func (p *erParser) relationship(first token, head *eNode) *eNode {
	n := &eNode{kind: "relation", closer: -1}
	a := head.end
	n.a = &a
	l := p.next()
	rt := p.peek()
	if rt.kind != ekIdentifying && rt.kind != ekNonIdentifying {
		p.fail()
	}
	p.next()
	r := p.peek()
	if !cardinality(r.kind) {
		p.fail()
	}
	p.next()
	n.cardL, n.cardR, n.identifying = l.kind, r.kind, rt.kind == ekIdentifying
	n.relSp = p.span(l, r)
	// A cardinality token of its own: `u` and the like are told apart by kind
	// only; the writer re-reads the text.
	name, nameTok := p.entityName()
	b := eEnd{name: name, nameSp: p.span(nameTok, nameTok)}
	n.b = &b
	if cls, sp, _, ok := p.classes(); ok {
		b.classes, b.clsSp = cls, sp
	}
	p.expect(ekColon)
	role := p.peek()
	switch role.kind {
	case ekWord, ekEntityName, ekUnicode:
		p.next()
	default:
		p.fail()
	}
	n.role = dec(unquote(role.text))
	n.roleSp = p.span(role, role)
	n.core = p.finish(first, role, "edge")
	return n
}

// attributes reads the attributes of a block up to its `}`, which it leaves.
func (p *erParser) attributes() []*eAttr {
	var out []*eAttr
	for p.peek().kind != ekBlockStop {
		a := p.attribute()
		a.idx = len(out)
		out = append(out, a)
	}
	return out
}

// attrWord reads one ATTRIBUTE_WORD, which may sit in backticks: the first and
// last tokens give its span, the backticks included.
func (p *erParser) attrWord() (text string, first, last token) {
	if p.peek().kind != ekBQOpen {
		t := p.expect(ekAttrWord)
		return dec(t.text), t, t
	}
	first = p.next()
	w := p.expect(ekAttrWord)
	last = p.expect(ekBQClose)
	return dec(w.text), first, last
}

func (p *erParser) attribute() *eAttr {
	typ, first, last := p.attrWord()
	a := &eAttr{typ: typ, typeSp: p.span(first, last)}
	if t := p.peek(); t.kind == ekChar && t.text == "?" {
		p.next()
		a.typ += "?"
		a.typeSp.e = p.tokEnd(t)
	}
	name, nf, nl := p.attrWord()
	a.name, a.nameSp, last = name, p.span(nf, nl), nl
	if p.peek().kind == ekAttrKey {
		k := p.next()
		a.keys = []string{k.text}
		a.keysSp = p.span(k, k)
		last = k
		for p.peek().kind == ekChar && p.peek().text == "," {
			p.next()
			k := p.expect(ekAttrKey)
			a.keys = append(a.keys, k.text)
			a.keysSp.e = p.tokEnd(k)
			last = k
		}
	}
	if t := p.peek(); t.kind == ekComment {
		p.next()
		a.comment, a.hasComment = dec(unquote(t.text)), true
		a.commentSp = p.span(t, t)
		last = t
	}
	a.sp = p.span(first, last)
	a.core = p.finish(first, last, "attribute")
	return a
}

// subgraph reads `subgraph ID [title]`, a document and `end`.
func (p *erParser) subgraph() *eNode {
	first := p.next()
	n := &eNode{kind: "subgraph", closer: -1}
	id, idTok := p.entityName()
	n.id, n.title, n.idSp = id, id, p.span(idTok, idTok)
	last := idTok
	if p.peek().kind == ekSQS {
		open := p.next()
		var words []string
		w, _ := p.entityName()
		words = append(words, w)
		for {
			t := p.peek()
			if t.kind != ekEntityName && t.kind != ekUnicode && t.kind != ekNum && t.kind != ekDecimal && t.kind != ekEntityOne {
				break
			}
			w, _ := p.entityName()
			words = append(words, w)
		}
		cl := p.expect(ekSQE)
		n.title, n.hasTitle = strings.Join(words, " "), true
		n.titleSp = p.span(open, cl)
		last = cl
	}
	switch p.peek().kind {
	case ekNewline:
		// The separator is the line break; the statement's core ends with it.
	case tkEOF:
	default:
		p.fail()
	}
	n.core = p.finish(first, last, "subgraph")
	if p.peek().kind == ekNewline {
		p.next()
	}
	n.body = p.document(true)
	end := p.expect(ekEnd)
	// The `end` token takes the white space after it, line breaks included: the
	// statement ends at the first of them, or with the token when there is none.
	endTok := end
	endTok.end = endTok.start + 3
	kwEnd := p.tokEnd(endTok)
	stop := min(p.text.o[end.end-1]+1, len(p.src))
	cend := stop
	if k := strings.IndexByte(p.src[kwEnd:stop], '\n'); k >= 0 {
		cend = kwEnd + k + 1
	}
	n.closer = p.addCore(core{start: p.tokStart(end), end: cend, kind: "subgraph-end"})
	return n
}
