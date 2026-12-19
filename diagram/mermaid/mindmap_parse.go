package mermaid

import (
	"strings"
)

// The mindmap parser is mindmap.jison's grammar as a loop over the lexer's
// tokens:
//
//	start     : spaceLines? MINDMAP NL? document
//	document  : (statement stop)+
//	statement : SPACELIST node | SPACELIST ICON | SPACELIST CLASS | SPACELINE
//	          | node | ICON | CLASS | SPACELIST
//	stop      : (NL | EOF | SPACELINE) (NL | EOF)*
//	node      : NODE_ID | NODE_ID NODE_DSTART NODE_DESCR NODE_DEND
//	          | NODE_DSTART NODE_DESCR NODE_DEND
//
// A SPACELINE is a statement of its own when it starts one and a stop when it
// ends one, so two in a row, or one straight after the header, leave a
// statement with no stop; that is Mermaid's own rejection of a blank line
// that holds spaces right after the header, and of a trailing comment
// followed by a blank line.
//
// Mermaid stops at the first error. The reader goes on: the statement it could
// not read is a raw statement that runs to the end of its line, the lexer
// starts again at the next line, and a SPACELINE that has no stop is the raw
// statement itself, since the line after it is fine.

// mmSpan is a stretch of the lexed text; the zero value means "not there".
type mmSpan struct{ s, e int }

func (a mmSpan) ok() bool { return a.e > a.s }

// mmNode is the node a node statement holds, as written.
type mmNode struct {
	// level is the length of the indentation, as JavaScript counts it.
	level int
	// indent is the indentation, empty when the line has none.
	indent mmSpan
	// hasID says the text before the shape is an id; idSp is that text.
	id   string
	idSp mmSpan
	// descr is the label as the database holds it; descrSp where it is written.
	descr   string
	descrSp mmSpan
	// open and close are the delimiters as written, "" for a node with no
	// shape; openSp and closeSp are where.
	open, close     string
	openSp, closeSp mmSpan
	// quote is 0 for a label as it stands, 1 for "...", 2 for "`...`".
	quote int
	// typ is the database's node type (mindDefault ... mindHexagon).
	typ int
}

// Node types of mindmapDb.ts.
const (
	mindDefault = iota // DEFAULT and NO_BORDER, both 0
	mindRounded
	mindRect
	mindCircle
	mindCloud
	mindBang
	mindHexagon
)

// mmStmt is a statement the parser read: a node, an icon or a class.
type mmStmt struct {
	kind string // "node", "icon", "class"
	// start is the first byte of the statement's line (its indentation
	// included), end the byte after its terminator.
	start, end int
	node       *mmNode
	// value is the icon name or the class text, valSp where it is written.
	value string
	valSp mmSpan
	// indent is the indentation of an icon or class statement.
	indent mmSpan
}

// mmRaw is a stretch the parser rejected. bare marks a SPACELINE that had no
// stop: a line that holds nothing, which says nothing of the line before it.
type mmRaw struct {
	start, end int
	bare       bool
}

// mmItem is one thing the parser met, in text order: a statement or a rejected stretch.
type mmItem struct {
	stmt *mmStmt
	raw  *mmRaw
}

// mindParser reads a mindmap document, or a single statement.
type mindParser struct {
	text string
	lx   *mindLexer
	out  []mmItem
	// header is the span of the `mindmap` keyword, headerEnd where its
	// statement ends.
	header    mmSpan
	headerEnd int
}

func newMindParser(text string) *mindParser {
	return &mindParser{text: text, lx: newMindLexer(text)}
}

// lineEnd is the position after the first line break at or after pos, or the
// end of the text.
func (p *mindParser) lineEnd(pos int) int {
	pos = min(max(pos, 0), len(p.text))
	if i := strings.IndexByte(p.text[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	return len(p.text)
}

// parseHeader reads what comes before the document: lines that hold nothing,
// then the keyword. It reports false when the text has no keyword.
func (p *mindParser) parseHeader() bool {
	for {
		t := p.lx.peek()
		switch t.kind {
		case mkSpaceLine, mkNL:
			p.lx.next()
			continue
		case mkMindmap:
			p.lx.next()
			p.header = mmSpan{t.start, t.end}
			p.headerEnd = t.end
			if n := p.lx.peek(); n.kind == mkNL {
				p.headerEnd = p.lineEnd(t.end)
				p.lx.next()
			}
			return true
		}
		return false
	}
}

// parseDocument reads statements to the end of the text.
func (p *mindParser) parseDocument() {
	for p.lx.peek().kind != tkEOF {
		start := p.lx.peek()
		st, bare, ok := p.statement()
		if ok {
			if bare {
				// A SPACELINE statement needs a stop of its own.
				if !p.stop() {
					p.out = append(p.out, mmItem{raw: &mmRaw{start.start, start.end, true}})
				}
				continue
			}
			if p.stop() {
				if st != nil {
					p.out = append(p.out, mmItem{stmt: st})
				}
				continue
			}
		}
		p.reject(start)
	}
}

// reject makes a raw stretch of everything from the first token of the
// statement that failed to the end of the line it had reached, and lexes again
// from there.
func (p *mindParser) reject(first token) {
	at := p.lx.peek()
	from := p.statementStart(first)
	// The raw stretch runs to the end of the line the statement had reached; a
	// token on a later line is not part of it, and neither is the rest of the
	// text when a shape or a string is left open to the end.
	pos := max(from, p.lx.lastEnd)
	if at.kind == tkEOF || at.kind == tkError && at.start >= len(p.text) {
		pos = from
	}
	end := p.lineEnd(pos)
	if end <= from {
		end = min(len(p.text), from+1)
	}
	p.out = append(p.out, mmItem{raw: &mmRaw{from, end, false}})
	p.lx.restart(end)
}

// statementStart is where a statement whose first token is t begins: a token
// that follows text the lexer swallowed without a token (the opening of an
// icon or a class) starts before it.
func (p *mindParser) statementStart(t token) int {
	switch t.kind {
	case mkIcon:
		return max(0, t.start-len("::icon("))
	case mkClass:
		return max(0, t.start-len(":::"))
	}
	return t.start
}

// stop reads what must follow a statement.
func (p *mindParser) stop() bool {
	switch p.lx.peek().kind {
	case mkNL, mkSpaceLine:
		p.lx.next()
	case tkEOF:
	default:
		return false
	}
	for {
		switch p.lx.peek().kind {
		case mkNL:
			p.lx.next()
			continue
		}
		return true
	}
}

// statement reads one statement. bare is true for a SPACELINE standing alone,
// which holds nothing; ok with no statement and no bare is an indentation
// alone, which holds nothing either.
func (p *mindParser) statement() (st *mmStmt, bare, ok bool) {
	t := p.lx.peek()
	var indent token
	hasIndent := false
	if t.kind == mkSpaceList {
		indent, hasIndent = p.lx.next(), true
		t = p.lx.peek()
	}
	span := func(a token) mmSpan { return mmSpan{a.start, a.end} }
	start := t.start
	if hasIndent {
		start = indent.start
	}
	switch t.kind {
	case mkNodeID, mkNodeDStart:
		n := p.node()
		if n == nil {
			return nil, false, false
		}
		n.level = 0
		if hasIndent {
			n.level = len([]rune(indent.text))
			n.indent = span(indent)
		}
		return &mmStmt{kind: "node", start: start, end: p.stmtEnd(), node: n}, false, true
	case mkIcon, mkClass:
		p.lx.next()
		kind := "icon"
		if t.kind == mkClass {
			kind = "class"
		}
		s := &mmStmt{kind: kind, start: p.statementStart(t), end: p.stmtEnd(), value: t.text, valSp: span(t)}
		if hasIndent {
			s.start, s.indent = indent.start, span(indent)
		}
		return s, false, true
	case mkSpaceLine:
		if hasIndent {
			return nil, false, false
		}
		p.lx.next()
		return nil, true, true
	}
	if hasIndent {
		// SPACELIST alone: it holds nothing and the next token must stop it.
		return nil, false, true
	}
	return nil, false, false
}

// stmtEnd is where the statement whose last token was taken last ends: after
// the line break that follows the token, so a comment after it goes with it.
func (p *mindParser) stmtEnd() int {
	return p.lineEnd(p.lx.lastEnd)
}

// node reads a node; nil when the grammar rejects it.
func (p *mindParser) node() *mmNode {
	n := &mmNode{}
	span := func(a token) mmSpan { return mmSpan{a.start, a.end} }
	if p.lx.peek().kind == mkNodeID {
		t := p.lx.next()
		n.id, n.idSp = t.text, span(t)
		n.descr, n.descrSp = t.text, span(t)
		if p.lx.peek().kind != mkNodeDStart {
			n.typ = mindDefault
			return n
		}
	} else if p.lx.peek().kind != mkNodeDStart {
		return nil
	}
	open := p.lx.next()
	d := p.lx.peek()
	if d.kind != mkNodeDescr {
		return nil
	}
	p.lx.next()
	end := p.lx.peek()
	if end.kind != mkNodeDEnd {
		return nil
	}
	p.lx.next()
	if n.idSp.ok() == false {
		n.id = d.text
	}
	n.descr, n.descrSp = d.text, span(d)
	n.open, n.close = open.text, end.text
	n.openSp, n.closeSp = span(open), span(end)
	switch {
	case d.start == open.end+1 && p.text[open.end] == '"':
		n.quote = 1
	case d.start == open.end+2 && p.text[open.end:open.end+2] == "\"`":
		n.quote = 2
	}
	n.typ = mindType(open.text, end.text)
	return n
}

// mindType is mindmapDb.getType.
func mindType(start, end string) int {
	switch start {
	case "[":
		return mindRect
	case "(":
		if end == ")" {
			return mindRounded
		}
		return mindCloud
	case "((":
		return mindCircle
	case ")":
		return mindCloud
	case "))":
		return mindBang
	case "{{":
		return mindHexagon
	}
	return mindDefault
}
