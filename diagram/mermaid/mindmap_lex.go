package mermaid

import "unicode/utf8"

// The mindmap lexer is mindmap.jison's rule table, in the file's order, over
// the scanner of scan.go. The grammar says `case-insensitive`, so every rule
// is compiled with (?i), and every start condition is exclusive (`%x`), so a
// rule with no condition applies in the initial state only.
//
// A tokenizer for the whole text is not enough here: when a statement is
// rejected the reader goes on with the next line, so it has to start the lexer
// again in the initial state at a line start. mindLexer is the scanner's loop
// run one token at a time, over a text it can be pointed back into.

// Token kinds of mindmap.jison, in the grammar's names.
const (
	mkSpaceLine = iota + 1 // blank lines, or a trailing comment
	mkMindmap
	mkNL
	mkNodeID
	mkNodeDStart
	mkNodeDescr
	mkNodeDEnd
	mkIcon
	mkClass
	mkSpaceList // the indentation
)

// Start conditions of mindmap.jison.
const (
	msInit = iota
	msNode
	msNStr
	msNStr2
	msIcon
	msClass
)

// mmDot is JavaScript's `.`: any character but a line terminator.
const mmDot = `[^\n\r\x{2028}\x{2029}]`

var mindRules = buildMindRules()

func buildMindRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	emit := func(kind int) func(*scanner, *string) int { return func(*scanner, *string) int { return kind } }
	pushEmit := func(state, kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.push(state); return kind }
	}
	popEmit := func(kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.pop(); return kind }
	}
	init, node, nstr, nstr2, icon, class := in(msInit), in(msNode), in(msNStr), in(msNStr2), in(msIcon), in(msClass)

	add(init, ire(`\s*%%`+mmDot+`*`), emit(mkSpaceLine))
	add(init, ire(`mindmap`), emit(mkMindmap))
	add(init, lit(":::"), pushEmit(msClass, tkNone))
	add(class, jsRe(mmDot+`+`), popEmit(mkClass))
	add(class, lit("\n"), popEmit(tkNone))
	add(init, ire(`::icon\(`), pushEmit(msIcon, tkNone))
	add(init, blankRun, emit(mkSpaceLine))
	add(init, jsRe(`\n+`), emit(mkNL))
	add(icon, jsRe(`[^)]+`), emit(mkIcon))
	add(icon, lit(")"), popEmit(tkNone))
	for _, s := range []string{"-)", "(-", "))", ")", "((", "{{", "(", "["} {
		add(init, lit(s), pushEmit(msNode, mkNodeDStart))
	}
	add(init, jsRe(`\s+`), emit(mkSpaceList))
	add(init, jsRe(`[^(\[\n){}]+`), emit(mkNodeID))
	add(node, lit("\"`"), pushEmit(msNStr2, tkNone))
	add(nstr2, jsRe("[^`\"]+"), emit(mkNodeDescr))
	add(nstr2, lit("`\""), popEmit(tkNone))
	add(node, lit(`"`), pushEmit(msNStr, tkNone))
	add(nstr, jsRe(`[^"]+`), emit(mkNodeDescr))
	add(nstr, lit(`"`), popEmit(tkNone))
	for _, s := range []string{"))", ")", "]", "}}", "(-", "-)", "((", "("} {
		add(node, lit(s), popEmit(mkNodeDEnd))
	}
	add(node, jsRe(`[^)\](}]+`), emit(mkNodeDescr))
	add(node, jsRe(mmDot+`+`), emit(mkNodeDescr))
	return r
}

// blankRun is the rule `[\s]+[\n]`: white space that ends in a line break. The
// regular expression backtracks to the last break in the run, and so does this.
func blankRun(rest string) int {
	last := -1
	for i := 0; i < len(rest); {
		r, n := utf8.DecodeRuneInString(rest[i:])
		if !isJSSpace(r) {
			break
		}
		if r == '\n' && i > 0 {
			last = i
		}
		i += n
	}
	if last < 0 {
		return -1
	}
	return last + 1
}

// mindLexer hands out the tokens of text one at a time. After a rejected
// statement the reader calls restart to lex again from a line start.
type mindLexer struct {
	sc *scanner
	// look is the tokens read ahead and not yet taken.
	look []token
	// lastEnd is where the token taken last ends.
	lastEnd int
}

func newMindLexer(text string) *mindLexer {
	sc := newScanner(text, mindRules)
	return &mindLexer{sc: sc}
}

// at returns the token n places ahead of the next one (0 is the next).
func (l *mindLexer) at(n int) token {
	for len(l.look) <= n {
		l.look = append(l.look, l.read())
	}
	return l.look[n]
}

func (l *mindLexer) peek() token { return l.at(0) }

func (l *mindLexer) next() token {
	t := l.at(0)
	if t.kind != tkEOF {
		l.look = l.look[1:]
		l.lastEnd = t.end
	}
	return t
}

// restart drops what was read ahead and lexes again from pos in the initial
// state.
func (l *mindLexer) restart(pos int) {
	l.look = nil
	l.lastEnd = pos
	l.sc.pos = pos
	l.sc.stack = l.sc.stack[:1]
}

// read is one turn of the scanner's loop: the next token, tkEOF at the end,
// and tkError for text no rule takes and for the end of the text inside a
// string, an icon or a shape.
func (l *mindLexer) read() token {
	sc := l.sc
	for {
		if sc.pos >= len(sc.text) {
			if len(sc.stack) > 1 {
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
			if n <= 0 {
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
