package mermaid

import "strings"

// The block parser is block.jison's grammar as a loop over the lexer's tokens:
//
//	start     : BLOCK_DIAGRAM_KEY document EOF
//	document  : statement+
//	statement : nodeStatement | COLUMNS | SPACE_BLOCK | blockStatement
//	          | classDef (CLASSDEF_ID | DEFAULT) CLASSDEF_STYLEOPTS
//	          | class CLASSENTITY_IDS STYLECLASS
//	          | style STYLE_ENTITY_IDS STYLE_DEFINITION_DATA
//	blockStatement : id-block nodeStatement document end
//	               | BLOCK_DIAGRAM_KEY document end
//	nodeStatement  : node SIZE | node | nodeStatement link node
//	node      : NODE_ID | NODE_ID NODE_DSTART STR NODE_DEND
//	          | NODE_ID BLOCK_ARROW_START STR DIR+ BLOCK_ARROW_END
//	link      : LINK | START_LINK LINK_LABEL STR LINK
//
// The grammar needs no separator, so statements may share a line; and the
// statements have no `accTitle`, `accDescr`, `title` or `direction`: Mermaid
// rejects them, so they are raw statements here.
//
// Mermaid stops at the first error. The reader goes on: the statement it could
// not read is a raw statement that runs to the end of its line, the lexer
// starts again at the next line, and the statements after it are read as they
// would be. A `block` with no `end` before the end of the text is raw on its
// header line, and what follows the header is read as statements of the block
// around it.

// bNode is a `node` as written. A token with kind 0 is not there.
type bNode struct {
	id token
	// open and close are the delimiters of a shape (NODE_DSTART and NODE_DEND, or
	// BLOCK_ARROW_START and BLOCK_ARROW_END for a block arrow); str is the label.
	open, close, str token
	// dirs are the DIR tokens of a block arrow.
	dirs  []token
	arrow bool
	// size is the SIZE token (`:2`) of the first node of a statement.
	size token
}

// typeStr is the database's typeStr of a shape: its opening and closing
// delimiters joined.
func (n *bNode) typeStr() string {
	if n.open.kind == 0 {
		return ""
	}
	return n.open.text + n.close.text
}

// bLink is a `link`: the LINK token, or START_LINK, LINK_LABEL, STR and LINK.
type bLink struct {
	start, label, str, link token
	labelled                bool
}

// bStmt is one statement the parser read.
type bStmt struct {
	kind string // "node", "edge", "columns", "space", "classDef", "class", "style", "block", "raw"
	// s and e are the span of the statement in the lexed text: the start of its
	// first token and the end of its last. A block's span is its header's.
	s, e int
	// nodes and links are a nodeStatement's, or a block header's.
	nodes []bNode
	links []bLink
	// num is the COLUMNS or SPACE_BLOCK token.
	num token
	// a and b are the two values of a classDef, class or style statement.
	a, b token
	// defaultID marks a classDef whose name is DEFAULT in capitals, which
	// the grammar has no rule for.
	defaultID bool
	// block: whether it has an id, its statements, its `end` token and whether it
	// has one.
	idBlock bool
	key     token
	kids    []*bStmt
	end     token
	closed  bool
	// raw statements: bare says why nothing more is known.
	why string
}

type blockParser struct {
	text string
	lx   *blockLexer
	// unclosed holds the starts of the `block` tokens known to have no `end`.
	unclosed map[int]bool
	// header is the first token, the one that names the diagram.
	header token
	// headerEnd is where the header statement ends.
	headerEnd int
}

func newBlockParser(text string) *blockParser {
	return &blockParser{text: text, lx: newBlockLexer(text), unclosed: map[int]bool{}}
}

// lineEnd is the position after the first line break at or after pos, or the
// end of the text.
func (p *blockParser) lineEnd(pos int) int {
	pos = min(max(pos, 0), len(p.text))
	if i := strings.IndexByte(p.text[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	return len(p.text)
}

// parseHeader reads the keyword that names the diagram; false when the text
// does not start with one.
func (p *blockParser) parseHeader() bool {
	t := p.lx.peek()
	if t.kind != bkBlockKey {
		return false
	}
	p.lx.next()
	p.header = t
	p.headerEnd = t.end
	return true
}

// parseDocument reads statements to the end of the text.
func (p *blockParser) parseDocument() []*bStmt {
	kids, _ := p.document(false)
	return kids
}

// document reads statements up to an `end` (nested) or the end of the text. It
// reports whether it found the `end`.
func (p *blockParser) document(nested bool) (kids []*bStmt, end *bStmt) {
	for {
		t := p.lx.peek()
		switch t.kind {
		case tkEOF:
			return kids, nil
		case bkEnd:
			p.lx.next()
			e := &bStmt{kind: "end", s: t.start, e: t.end, end: t}
			if nested {
				return kids, e
			}
			// `end` with no block open: the word is raw, and what follows it is read.
			kids = append(kids, &bStmt{kind: "raw", s: t.start, e: t.start + len("end"), why: "stray end"})
			continue
		}
		kids = append(kids, p.statement())
	}
}

// rawFrom makes a raw statement of everything from token first to the end of
// the line the parser had reached, and lexes again from there. The token
// first, if it has been taken already, ends the statement when nothing was
// read after it.
func (p *blockParser) rawFrom(first token, why string) *bStmt {
	at := p.lx.peek()
	pos := max(first.start, p.lx.lastEnd-1)
	if first.end > first.start {
		pos = max(pos, first.end-1)
	}
	if at.kind == tkEOF || at.kind == tkError && at.start >= len(p.text) {
		pos = max(first.start, first.end-1)
	}
	end := p.lineEnd(pos)
	if end <= first.start {
		end = min(len(p.text), first.start+1)
	}
	p.lx.restart(end)
	return &bStmt{kind: "raw", s: first.start, e: end, why: why}
}

// statement reads one statement, or makes a raw one of what the grammar rejects.
func (p *blockParser) statement() *bStmt {
	t := p.lx.peek()
	switch t.kind {
	case bkColumns:
		p.lx.next()
		return &bStmt{kind: "columns", s: t.start, e: t.end, num: t}
	case bkSpaceBlock:
		p.lx.next()
		return &bStmt{kind: "space", s: t.start, e: t.end, num: t}
	case bkClassDef:
		return p.classDef()
	case bkClass:
		return p.twoValues("class", bkClassEntityIDs, bkStyleClass)
	case bkStyle:
		return p.twoValues("style", bkStyleEntityIDs, bkStyleDefinitionData)
	case bkIDBlock, bkBlockKey:
		return p.block()
	case bkNodeID:
		return p.nodeStatement("node")
	}
	p.lx.next()
	return p.rawFrom(t, "no statement starts here")
}

// classDef reads `classDef NAME STYLES`.
func (p *blockParser) classDef() *bStmt {
	first := p.lx.next()
	id := p.lx.peek()
	if id.kind != bkClassDefID && id.kind != bkDefaultClassDefID {
		return p.rawFrom(first, "classDef without a name")
	}
	p.lx.next()
	opts := p.lx.peek()
	if opts.kind != bkClassDefStyleOpts {
		return p.rawFrom(first, "classDef without styles")
	}
	p.lx.next()
	return &bStmt{kind: "classDef", s: first.start, e: opts.end, a: id, b: opts, defaultID: id.kind == bkDefaultClassDefID}
}

// twoValues reads a `class` or `style` statement: the keyword and two values.
func (p *blockParser) twoValues(kind string, ka, kb int) *bStmt {
	first := p.lx.next()
	a := p.lx.peek()
	if a.kind != ka {
		return p.rawFrom(first, kind+" without ids")
	}
	p.lx.next()
	b := p.lx.peek()
	if b.kind != kb {
		return p.rawFrom(first, kind+" without a value")
	}
	p.lx.next()
	return &bStmt{kind: kind, s: first.start, e: max(b.end, a.end), a: a, b: b}
}

// node reads a node; ok is false when the grammar rejects it, with what it
// could read in n.
func (p *blockParser) node() (n bNode, ok bool) {
	id := p.lx.peek()
	if id.kind != bkNodeID {
		return n, false
	}
	p.lx.next()
	n.id = id
	switch p.lx.peek().kind {
	case bkNodeDStart:
		n.open = p.lx.next()
		if p.lx.peek().kind != bkStr {
			return n, false
		}
		n.str = p.lx.next()
		if p.lx.peek().kind != bkNodeDEnd {
			return n, false
		}
		n.close = p.lx.next()
	case bkBlockArrowStart:
		n.arrow = true
		n.open = p.lx.next()
		if p.lx.peek().kind != bkStr {
			return n, false
		}
		n.str = p.lx.next()
		for p.lx.peek().kind == bkDir {
			n.dirs = append(n.dirs, p.lx.next())
		}
		if len(n.dirs) == 0 || p.lx.peek().kind != bkBlockArrowEnd {
			return n, false
		}
		n.close = p.lx.next()
	}
	return n, true
}

// nodeStatement reads `node [SIZE] (link node)*`. kind names the statement
// ("node" for one, "edge" once a link is there).
func (p *blockParser) nodeStatement(kind string) *bStmt {
	first := p.lx.peek()
	st := &bStmt{kind: kind, s: first.start}
	if r, ok := p.statementNodes(st, first); !ok {
		return r
	}
	return st
}

// statementNodes reads the nodes and links of st into it; when the grammar
// rejects them it returns the raw statement, which starts at the token rawAt.
func (p *blockParser) statementNodes(st *bStmt, rawAt token) (*bStmt, bool) {
	fail := func(why string) (*bStmt, bool) {
		return p.rawFrom(rawAt, why), false
	}
	n, ok := p.node()
	if !ok {
		return fail("a shape that is not finished")
	}
	st.nodes = append(st.nodes, n)
	st.e = p.lx.lastEnd
	if p.lx.peek().kind == bkSize {
		st.nodes[0].size = p.lx.next()
		st.e = p.lx.lastEnd
	}
	for {
		switch k := p.lx.peek().kind; k {
		case bkLink:
			l := bLink{link: p.lx.next()}
			st.links = append(st.links, l)
		case bkStartLink:
			l := bLink{start: p.lx.next(), labelled: true}
			if p.lx.peek().kind != bkLinkLabel {
				return fail("a link label that is not quoted")
			}
			l.label = p.lx.next()
			if p.lx.peek().kind != bkStr {
				return fail("an empty link label")
			}
			l.str = p.lx.next()
			if p.lx.peek().kind != bkLink {
				return fail("a link label with no link after it")
			}
			l.link = p.lx.next()
			st.links = append(st.links, l)
		default:
			if len(st.links) > 0 && st.kind == "node" {
				st.kind = "edge"
			}
			return nil, true
		}
		n, ok := p.node()
		if !ok {
			return fail("a link with no node after it")
		}
		st.nodes = append(st.nodes, n)
		st.e = p.lx.lastEnd
	}
}

// block reads a nested block. A `block` that is never closed is raw on its
// header, and the statements after the header are read in the scope outside.
func (p *blockParser) block() *bStmt {
	first := p.lx.next()
	if p.unclosed[first.start] {
		return p.rawHeader(first, "a block that is never closed")
	}
	st := &bStmt{kind: "block", s: first.start, key: first, idBlock: first.kind == bkIDBlock}
	st.e = first.end
	if st.idBlock {
		if p.lx.peek().kind != bkNodeID {
			return p.rawFrom(first, "block: with no id")
		}
		if r, ok := p.statementNodes(st, first); !ok {
			return r
		}
	}
	hdrEnd := p.lx.lastEnd
	kids, end := p.document(true)
	if end == nil {
		p.unclosed[first.start] = true
		// Read again, from the line after the header, with this block raw.
		p.lx.restart(p.lineEnd(max(first.start, hdrEnd-1)))
		return &bStmt{kind: "raw", s: first.start, e: p.lineEnd(max(first.start, hdrEnd-1)), why: "a block that is never closed"}
	}
	st.kids = kids
	st.end = end.end
	st.closed = true
	return st
}

// rawHeader makes a raw statement of the header of a block known to have no
// end: the line the keyword is on, and what the header itself takes up.
func (p *blockParser) rawHeader(first token, why string) *bStmt {
	end := p.lineEnd(first.end - 1)
	if first.kind == bkIDBlock && p.lx.peek().kind == bkNodeID {
		st := &bStmt{kind: "block", s: first.start}
		if _, ok := p.statementNodes(st, first); !ok {
			return p.rawFrom(first, why)
		}
		end = p.lineEnd(max(first.start, p.lx.lastEnd-1))
	}
	p.lx.restart(end)
	return &bStmt{kind: "raw", s: first.start, e: end, why: why}
}
