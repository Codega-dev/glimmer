package mermaid

import "strings"

// The block lexer is block.jison's rule table, in the file's order, over the
// scanner's conventions (a stack of start conditions, the first rule that
// matches wins). Every start condition is exclusive (`%x`), so a rule with no
// condition applies in the initial state only, and the grammar is not
// case-insensitive. Where the file says `"word"`, jison appends `\b` to a
// pattern that ends in a word character, and the table spells it out.
//
// Three things in the file are easy to get wrong, and all three are copied as
// they are:
//
//   - the rule for white space comes before the one for a line break, so the
//     grammar never sees a line break: statements are told apart by their
//     tokens alone, and `A B C` on one line is three statements;
//   - the rules for a string and a markdown string come twice, in the plain part
//     of the file (where a string gives STR, a markdown string MD_STR) and again
//     under "Handling of strings in node" (NODE_DESCR); the first of two rules
//     for one state wins, so the second set never runs and NODE_DESCR is never
//     produced, and a markdown string, which the grammar does not accept, is an
//     error;
//   - the rule for a node id comes before the rules for links, so `x` and `o`
//     in front of a link are ids (`A x--x B` has a node named x), and only `<`
//     starts a link with a head.
//
// Like the mindmap lexer, this one is read a token at a time over a text it can
// be pointed back into, because when a statement is rejected the reader goes on
// at the next line.

// Token kinds of block.jison, in the grammar's names.
const (
	bkBlockKey = iota + 1 // block-beta, block
	bkIDBlock             // block:
	bkColumns
	bkMDStr // an error to the grammar
	bkStr
	bkSpaceBlock
	bkDefault
	bkLinkStyle
	bkInterpolate
	bkClassDef
	bkDefaultClassDefID
	bkClassDefID
	bkClassDefStyleOpts
	bkClass
	bkClassEntityIDs
	bkStyleClass
	bkStyle
	bkStyleEntityIDs
	bkStyleDefinitionData
	bkAccTitle
	bkAccTitleValue
	bkAccDescr
	bkAccDescrValue
	bkAccDescrMultiline
	bkEnd
	bkNodeDStart
	bkNodeDEnd
	bkBlockArrowStart
	bkBlockArrowEnd
	bkDir
	bkNodeID
	bkLink
	bkStartLink
	bkLinkLabel
	bkSize
)

// Start conditions of block.jison.
const (
	bsInit = iota
	bsAccTitle
	bsAccDescr
	bsAccDescrML
	bsString
	bsMDString
	bsNode
	bsBlockArrow
	bsArrowDir
	bsLLabel
	bsClass
	bsClassStyle
	bsClassDef
	bsClassDefID
	bsStyleStmnt
	bsStyleDef
)

// blkDot is JavaScript's `.`: any character but a line terminator.
const blkDot = `[^\n\r\x{2028}\x{2029}]`

var blockRules = buildBlockRules()

func buildBlockRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	emit := func(kind int) func(*scanner, *string) int { return func(*scanner, *string) int { return kind } }
	push := func(state, kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.push(state); return kind }
	}
	pop := func(kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.pop(); return kind }
	}
	// swap leaves one state for another (a pop and a push), then gives kind.
	swap := func(state, kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.pop(); sc.push(state); return kind }
	}
	init := in(bsInit)

	add(init, jsRe(`block-beta\b`), emit(bkBlockKey))
	add(init, lit("block:"), emit(bkIDBlock))
	add(init, jsRe(`block\b`), emit(bkBlockKey))
	add(init, jsRe(`\s+`), func(*scanner, *string) int { return tkNone })
	// (the rules for `[\n]+` and for a CRLF or LF never run: the one above takes the line break)
	add(init, jsRe(`columns\s+auto\b`), func(_ *scanner, t *string) int { *t = "-1"; return bkColumns })
	add(init, jsRe(`columns\s+[0-9]+`), func(_ *scanner, t *string) int {
		i := len(*t)
		for i > 0 && (*t)[i-1] >= '0' && (*t)[i-1] <= '9' {
			i--
		}
		*t = (*t)[i:]
		return bkColumns
	})
	add(init, lit("\"`"), push(bsMDString, tkNone))
	add(in(bsMDString), jsRe("[^`\"]+"), emit(bkMDStr))
	add(in(bsMDString), lit("`\""), pop(tkNone))
	add(init, lit(`"`), push(bsString, tkNone))
	add(in(bsString), lit(`"`), pop(tkNone))
	addZero(in(bsString), jsRe(`[^"]*`), emit(bkStr))
	add(init, jsRe(`space:[0-9]+`), func(_ *scanner, t *string) int { *t = (*t)[len("space:"):]; return bkSpaceBlock })
	add(init, jsRe(`space\b`), func(_ *scanner, t *string) int { *t = "1"; return bkSpaceBlock })
	add(init, jsRe(`default\b`), emit(bkDefault))
	add(init, jsRe(`linkStyle\b`), emit(bkLinkStyle))
	add(init, jsRe(`interpolate\b`), emit(bkInterpolate))

	add(init, jsRe(`classDef\s+`), push(bsClassDef, bkClassDef))
	add(in(bsClassDef), jsRe(`DEFAULT\s+`), swap(bsClassDefID, bkDefaultClassDefID))
	add(in(bsClassDef), jsRe(`\w+\s+`), swap(bsClassDefID, bkClassDefID))
	addZero(in(bsClassDefID), jsRe(`[^\n]*`), pop(bkClassDefStyleOpts))

	add(init, jsRe(`class\s+`), push(bsClass, bkClass))
	add(in(bsClass), jsRe(`\w+(,\s*\w+)*`), swap(bsClassStyle, bkClassEntityIDs))
	addZero(in(bsClassStyle), jsRe(`[^\n]*`), pop(bkStyleClass))

	add(init, jsRe(`style\s+`), push(bsStyleStmnt, bkStyle))
	add(in(bsStyleStmnt), jsRe(`\w+(,\s*\w+)*`), swap(bsStyleDef, bkStyleEntityIDs))
	addZero(in(bsStyleDef), jsRe(`[^\n]*`), pop(bkStyleDefinitionData))

	add(init, jsRe(`accTitle\s*:\s*`), push(bsAccTitle, bkAccTitle))
	addZero(in(bsAccTitle), jsRe(`[^\n]*`), pop(bkAccTitleValue))
	add(init, jsRe(`accDescr\s*:\s*`), push(bsAccDescr, bkAccDescr))
	addZero(in(bsAccDescr), jsRe(`[^\n]*`), pop(bkAccDescrValue))
	add(init, jsRe(`accDescr\s*\{\s*`), push(bsAccDescrML, tkNone))
	add(in(bsAccDescrML), lit("}"), pop(tkNone))
	addZero(in(bsAccDescrML), jsRe(`[^}]*`), emit(bkAccDescrMultiline))
	add(init, jsRe(`end\b\s*`), emit(bkEnd))

	// the end of a shape
	node := in(bsNode)
	for _, s := range []string{"(((", ")))", "))", "}}", "}", "(-", "-)", "((", "]]", "(", "])", `\]`, "/]", ")]", ")", "]>", "]"} {
		add(node, lit(s), pop(bkNodeDEnd))
	}
	// the start of a shape
	for _, s := range []string{"-)", "(-", "))", ")", "(((", "((", "{{", "{", ">", "([", "(", "[[", "[|", "[(", ")))", `[\`, "[/", `[\`, "["} {
		add(init, lit(s), push(bsNode, bkNodeDStart))
	}
	add(init, lit("<["), push(bsBlockArrow, bkBlockArrowStart))
	add(init, jsRe(`[^\(\[\n\-\)\{\}`+jsSpace+`<>:=]+`), emit(bkNodeID))

	// strings inside a shape and a block arrow
	add(in(bsBlockArrow), lit("\"`"), push(bsMDString, tkNone))
	add(node, lit("\"`"), push(bsMDString, tkNone))
	add(node, lit(`"`), push(bsString, tkNone))
	add(in(bsBlockArrow), lit(`"`), push(bsString, tkNone))

	// the directions of a block arrow
	add(in(bsBlockArrow), jsRe(`\]>\s*\(`), push(bsArrowDir, tkNone))
	dir := in(bsArrowDir)
	for _, w := range []string{"right", "left", "x", "y", "up", "down"} {
		add(dir, jsRe(`,?\s*`+w+`\s*`), func(_ *scanner, t *string) int {
			*t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(*t), ","))
			return bkDir
		})
	}
	add(dir, jsRe(`\)\s*`), func(sc *scanner, t *string) int {
		*t = "]>"
		sc.pop()
		sc.pop()
		return bkBlockArrowEnd
	})

	// links
	add(init, jsRe(`\s*[xo<]?--+[-xo>]\s*`), emit(bkLink))
	add(init, jsRe(`\s*[xo<]?==+[=xo>]\s*`), emit(bkLink))
	add(init, jsRe(`\s*[xo<]?-?\.+-[xo>]?\s*`), emit(bkLink))
	add(init, jsRe(`\s*~~~+\s*`), emit(bkLink))
	add(init, jsRe(`\s*[xo<]?--\s*`), push(bsLLabel, bkStartLink))
	add(init, jsRe(`\s*[xo<]?==\s*`), push(bsLLabel, bkStartLink))
	add(init, jsRe(`\s*[xo<]?-\.\s*`), push(bsLLabel, bkStartLink))
	add(in(bsLLabel), lit("\"`"), push(bsMDString, tkNone))
	add(in(bsLLabel), lit(`"`), push(bsString, bkLinkLabel))
	add(in(bsLLabel), jsRe(`\s*[xo<]?--+[-xo>]\s*`), pop(bkLink))
	add(in(bsLLabel), jsRe(`\s*[xo<]?==+[=xo>]\s*`), pop(bkLink))
	add(in(bsLLabel), jsRe(`\s*[xo<]?-?\.+-[xo>]?\s*`), pop(bkLink))
	add(init, jsRe(`:[0-9]+`), func(_ *scanner, t *string) int { *t = (*t)[1:]; return bkSize })
	return r
}

// blockLexer hands out the tokens of text one at a time. After a rejected
// statement the reader calls restart to lex again from a line start.
type blockLexer struct {
	sc *scanner
	// look is the tokens read ahead and not yet taken.
	look []token
	// lastEnd is where the token taken last ends.
	lastEnd int
}

func newBlockLexer(text string) *blockLexer {
	return &blockLexer{sc: newScanner(text, blockRules)}
}

// at returns the token n places ahead of the next one (0 is the next).
func (l *blockLexer) at(n int) token {
	for len(l.look) <= n {
		l.look = append(l.look, l.read())
	}
	return l.look[n]
}

func (l *blockLexer) peek() token { return l.at(0) }

func (l *blockLexer) next() token {
	t := l.at(0)
	if t.kind != tkEOF {
		l.look = l.look[1:]
		l.lastEnd = t.end
	}
	return t
}

// restart drops what was read ahead and lexes again from pos in the initial
// state.
func (l *blockLexer) restart(pos int) {
	l.look = nil
	l.lastEnd = pos
	l.sc.pos = pos
	l.sc.stack = l.sc.stack[:1]
}

// read is one turn of the scanner's loop: the next token, tkEOF at the end,
// and tkError for text no rule takes and for the end of the text inside a
// string, a shape, a block arrow or a link label.
func (l *blockLexer) read() token {
	sc := l.sc
	for {
		if sc.pos >= len(sc.text) {
			// The text ends in a line break, so a value that runs to the end of
			// its line has been read by now; the one state that can still be
			// open and complete is the style of a classDef (`\w+\s+` took the
			// break).
			switch sc.state() {
			case bsInit:
			case bsClassDefID:
				sc.pop()
				return token{kind: bkClassDefStyleOpts, start: len(sc.text), end: len(sc.text)}
			default:
				sc.stack = sc.stack[:1]
				return token{kind: tkError, start: len(sc.text), end: len(sc.text)}
			}
			return token{kind: tkEOF, start: len(sc.text), end: len(sc.text)}
		}
		rest := sc.text[sc.pos:]
		bit := uint64(1) << uint(sc.state())
		matched := false
		for i := range sc.rules {
			r := &sc.rules[i]
			if r.states&bit == 0 {
				continue
			}
			n := r.match(rest)
			if n < 0 || n == 0 && !r.zeroOK {
				continue
			}
			text := rest[:n]
			start := sc.pos
			sc.pos += n
			kind := r.act(sc, &text)
			matched = true
			if kind != tkNone {
				return token{kind: kind, text: text, start: start, end: sc.pos}
			}
			break
		}
		if matched {
			continue
		}
		end := 0
		for end < len(rest) && rest[end] != '\n' {
			end++
		}
		end = max(end, 1)
		t := token{kind: tkError, text: rest[:end], start: sc.pos, end: sc.pos + end}
		sc.pos += end
		sc.stack = sc.stack[:1]
		return t
	}
}
