package mermaid

import (
	"strings"
	"unicode/utf8"
)

// The architecture parser is architecture.langium's rules as a loop over the
// lexer's tokens (see architecture_lex.go):
//
//	Architecture: NEWLINE* "architecture-beta" (NEWLINE | TitleAndAccessibilities | Statement)*
//	Group:        'group' ID ARCH_ICON? ARCH_TITLE? ('in' ID)? EOL
//	Service:      'service' ID (STRING | ARCH_ICON)? ARCH_TITLE? ('in' ID)? EOL
//	Junction:     'junction' ID ('in' ID)? EOL
//	Edge:         ID ARROW_GROUP? ':' DIR ARROW_INTO? ('--' | '-' ARCH_TITLE '-') ARROW_INTO? DIR ':' ID ARROW_GROUP? EOL
//	Alignment:    'align' ('row' | 'column') ID ID+ EOL
//	TitleAndAccessibilities: ((ACC_DESCR | ACC_TITLE | TITLE) EOL)+
//	EOL:          NEWLINE+ | EOF
//
// The header is the one token that need not be followed by a line break, so a
// title or a statement can share its line. Every other statement ends with one.

// archStmt is a statement the parser read, as tokens: the indices are into the
// token list, -1 for a part that is not there.
type archStmt struct {
	// kind is "title", "accTitle", "accDescr", "group", "service", "junction",
	// "edge" or "align".
	kind string
	// first and last are the first and last token of the statement; nl is the
	// token of the line break that ends it.
	first, last, nl int

	// value is a title, an accTitle or an accDescr as the grammar's converter
	// gives it.
	value string

	// A group, a service or a junction.
	id             string
	idAt           int
	icon           string
	iconAt         int
	text           string
	textAt         int
	title          string
	titleAt        int
	in             string
	inAt, parentAt int
	// An edge: the ids, the boundary flags, the sides, the arrowheads, and the
	// tokens of its arrow (`--`, or the two dashes round a title).
	lhs, rhs               string
	lhsAt, rhsAt           int
	lhsGroup, rhsGroup     bool
	lhsGroupAt, rhsGroupAt int
	lhsDir, rhsDir         byte
	lhsDirAt, rhsDirAt     int
	lhsInto, rhsInto       bool
	lhsIntoAt, rhsIntoAt   int
	dashAt, dash2At        int
	label                  string
	labelAt                int
	// An alignment.
	dir      string
	dirAt    int
	members  []string
	memberAt []int
}

// archParser is a cursor over the tokens.
type archParser struct {
	toks []atok
	i    int
}

func (p *archParser) peek() atok { return p.toks[p.i] }

// is reports whether the next token is of this kind (and, for a word, this text).
func (p *archParser) is(kind int, word string) bool {
	t := p.toks[p.i]
	return t.kind == kind && (word == "" || t.text == word)
}

// take consumes the next token when it is of the kind and returns its index, -1
// when it is not.
func (p *archParser) take(kind int, word string) int {
	if !p.is(kind, word) {
		return -1
	}
	p.i++
	return p.i - 1
}

// eol consumes the end of a statement: the line break that ends it. It reports
// the break's token.
func (p *archParser) eol() (int, bool) {
	if p.toks[p.i].kind == atNewline {
		p.i++
		return p.i - 1, true
	}
	if p.toks[p.i].kind == atEOF {
		return p.i, true
	}
	return 0, false
}

// parseArchStmt reads the statement that starts at token i. When it cannot,
// ok is false and stop is the token it stopped at.
func parseArchStmt(toks []atok, i int) (st archStmt, next int, ok bool) {
	p := &archParser{toks: toks, i: i}
	st = archStmt{first: i, iconAt: -1, textAt: -1, titleAt: -1, inAt: -1, parentAt: -1,
		lhsGroupAt: -1, rhsGroupAt: -1, lhsIntoAt: -1, rhsIntoAt: -1, dashAt: -1, dash2At: -1, labelAt: -1, dirAt: -1}
	t := p.peek()
	switch {
	case t.kind == atTitle:
		st.kind, st.value = "title", archTitleValue(t.text)
		p.i++
	case t.kind == atAccTitle:
		st.kind, st.value = "accTitle", archAccTitleValue(t.text)
		p.i++
	case t.kind == atAccDescr:
		st.kind, st.value = "accDescr", archAccDescrValue(t.text)
		p.i++
	case t.kind == atWord && (t.text == "group" || t.text == "service" || t.text == "junction"):
		st.kind = t.text
		p.i++
		if st.idAt = p.take(atID, ""); st.idAt < 0 {
			return st, p.i, false
		}
		st.id = toks[st.idAt].text
		if st.kind != "junction" {
			if st.kind == "service" && p.is(atString, "") {
				st.textAt = p.take(atString, "")
				st.text = archUnquote(toks[st.textAt].text)
			} else if p.is(atIcon, "") {
				st.iconAt = p.take(atIcon, "")
				st.icon = archIconValue(toks[st.iconAt].text)
			}
			if p.is(atBracket, "") {
				st.titleAt = p.take(atBracket, "")
				st.title = archBracketValue(toks[st.titleAt].text)
			}
		}
		if st.inAt = p.take(atWord, "in"); st.inAt >= 0 {
			if st.parentAt = p.take(atID, ""); st.parentAt < 0 {
				return st, p.i, false
			}
			st.in = toks[st.parentAt].text
		}
	case t.kind == atWord && t.text == "align":
		st.kind = "align"
		p.i++
		if p.is(atWord, "row") || p.is(atWord, "column") {
			st.dirAt = p.i
			st.dir = p.peek().text
			p.i++
		} else {
			return st, p.i, false
		}
		for p.is(atID, "") {
			st.memberAt = append(st.memberAt, p.i)
			st.members = append(st.members, p.peek().text)
			p.i++
		}
		if len(st.members) < 2 {
			return st, p.i, false
		}
	case t.kind == atID:
		st.kind = "edge"
		st.lhsAt = p.i
		st.lhs = t.text
		p.i++
		st.lhsGroupAt = p.take(atBoundary, "")
		st.lhsGroup = st.lhsGroupAt >= 0
		if p.take(atColon, "") < 0 || !p.is(atDir, "") {
			return st, p.i, false
		}
		st.lhsDirAt, st.lhsDir = p.i, p.peek().text[0]
		p.i++
		if st.lhsIntoAt = p.take(atInto, ""); st.lhsIntoAt >= 0 {
			st.lhsInto = true
		}
		switch {
		case p.is(atDashes, ""):
			st.dashAt = p.i
			st.dash2At = p.i
			p.i++
		case p.is(atDash, ""):
			st.dashAt = p.i
			p.i++
			if !p.is(atBracket, "") {
				return st, p.i, false
			}
			st.labelAt = p.i
			st.label = archBracketValue(p.peek().text)
			p.i++
			if st.dash2At = p.take(atDash, ""); st.dash2At < 0 {
				return st, p.i, false
			}
		default:
			return st, p.i, false
		}
		if st.rhsIntoAt = p.take(atInto, ""); st.rhsIntoAt >= 0 {
			st.rhsInto = true
		}
		if !p.is(atDir, "") {
			return st, p.i, false
		}
		st.rhsDirAt, st.rhsDir = p.i, p.peek().text[0]
		p.i++
		if p.take(atColon, "") < 0 || !p.is(atID, "") {
			return st, p.i, false
		}
		st.rhsAt = p.i
		st.rhs = p.peek().text
		p.i++
		st.rhsGroupAt = p.take(atBoundary, "")
		st.rhsGroup = st.rhsGroupAt >= 0
	default:
		return st, p.i, false
	}
	st.last = p.i - 1
	nl, good := p.eol()
	if !good {
		return st, p.i, false
	}
	st.nl = nl
	return st, nl + 1, true
}

// --- values ------------------------------------------------------------------

// archCollapse trims s and makes one space of each run of two or more spaces and
// tabs, as the common value converter does.
func archCollapse(s string) string {
	return pieTitleSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
}

// archTitleValue is the value of a TITLE token (`title` and the rest of its
// line), as the common value converter gives it.
func archTitleValue(tok string) string {
	i := strings.Index(tok, "title") + len("title")
	rest := tok[i:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		rest = ""
	}
	return decodeEntities(archCollapse(rest))
}

// archAccTitleValue is the value of an ACC_TITLE token.
func archAccTitleValue(tok string) string {
	i := strings.Index(tok, "accTitle") + len("accTitle")
	rest := strings.TrimLeft(tok[i:], " \t")
	return decodeEntities(archCollapse(strings.TrimPrefix(rest, ":")))
}

// archAccDescrValue is the value of an ACC_DESCR token: the rest of its line, or
// the text of its braces with each line trimmed and the blank lines gone.
func archAccDescrValue(tok string) string {
	i := strings.Index(tok, "accDescr") + len("accDescr")
	rest := tok[i:]
	if k := strings.TrimLeft(rest, " \t"); strings.HasPrefix(k, ":") {
		return decodeEntities(archCollapse(k[1:]))
	}
	body := strings.TrimLeftFunc(rest, isJSSpace)
	body = strings.TrimSuffix(strings.TrimPrefix(body, "{"), "}")
	body = pieBlockLeadRe.ReplaceAllString(body, "")
	body = pieBlockTrailRe.ReplaceAllString(body, "")
	body = pieTitleSpaceRe.ReplaceAllString(body, " ")
	body = pieBlockBlankRe.ReplaceAllString(body, "\n")
	return decodeEntities(body)
}

// archIconValue is the name inside an ARCH_ICON's parentheses.
func archIconValue(tok string) string {
	return strings.TrimFunc(strings.Trim(tok, "()"), isJSSpace)
}

// archBracketValue is the text of an ARCH_TITLE: the brackets and the spaces
// round it are gone, and when it is wrapped in one kind of quote the quotes are
// gone and `\"` and `\'` are their characters.
func archBracketValue(tok string) string {
	r := strings.TrimFunc(strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]"), isJSSpace)
	if q := r[:min(1, len(r))]; (q == `"` || q == "'") && strings.HasSuffix(r, q) {
		if len(r) < 2 {
			r = ""
		} else {
			r = r[1 : len(r)-1]
		}
		r = strings.ReplaceAll(strings.ReplaceAll(r, `\"`, `"`), `\'`, "'")
	}
	return decodeEntities(strings.TrimFunc(r, isJSSpace))
}

// archUnquote is the value of a STRING token: its quotes are gone and a
// backslash and a letter are the control character the letter names, any other
// escaped character itself.
func archUnquote(tok string) string {
	if len(tok) < 2 {
		return ""
	}
	in := tok[1 : len(tok)-1]
	var b strings.Builder
	for i := 0; i < len(in); i++ {
		c := in[i]
		if c != '\\' || i+1 >= len(in) {
			b.WriteByte(c)
			continue
		}
		i++
		r, n := utf8.DecodeRuneInString(in[i:])
		switch r {
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v')
		case '0':
			b.WriteByte(0)
		default:
			b.WriteRune(r)
		}
		i += n - 1
	}
	return decodeEntities(b.String())
}
