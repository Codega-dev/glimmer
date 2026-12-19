package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The scanner is a small emulation of the jison lexer Mermaid's grammars are
// generated with: a stack of start conditions, an ordered rule table, and the
// first rule that matches the remaining input wins (jison's default, not the
// longest match). The order of a kind's table is therefore part of its
// meaning, and each table is written in the order of the grammar's .jison file.

const (
	// tkNone is what a rule returns when it only changes state.
	tkNone = -1
	// tkEOF ends the input.
	tkEOF = 0
	// tkError covers text no rule matches, to the end of its line.
	tkError = -2
)

// anyState makes a rule apply in every start condition (jison's `<*>`).
const anyState = ^uint64(0)

// in returns the mask of the given start conditions.
func in(states ...int) uint64 {
	var m uint64
	for _, s := range states {
		m |= 1 << uint(s)
	}
	return m
}

// token is one lexeme. start and end are byte offsets in the scanned text;
// text is yytext, which a rule may have rewritten.
type token struct {
	kind       int
	text       string
	start, end int
}

type scanRule struct {
	states uint64
	// match returns the length of the match at the start of rest, or -1.
	match func(rest string) int
	// act runs after a match and returns the token kind, or tkNone. It may
	// change the scanner's state stack and rewrite *text.
	act func(sc *scanner, text *string) int
	// zeroOK allows a zero-length match (an empty value in a state that the
	// rule then leaves).
	zeroOK bool
}

type scanner struct {
	text  string
	pos   int
	stack []int
	rules []scanRule
	// firstGraph mirrors the db's flag: only the first header keyword
	// starts the direction state.
	firstGraph bool
	// eofErr, when not zero, limits the end-of-input error to these start
	// conditions; a grammar whose <<EOF>> rule is plain in the others uses it.
	eofErr uint64
}

func newScanner(text string, rules []scanRule) *scanner {
	return &scanner{text: text, stack: []int{0}, rules: rules, firstGraph: true}
}

func (sc *scanner) state() int { return sc.stack[len(sc.stack)-1] }
func (sc *scanner) push(s int) { sc.stack = append(sc.stack, s) }

// pop leaves the current state; the base state stays.
func (sc *scanner) pop() {
	if len(sc.stack) > 1 {
		sc.stack = sc.stack[:len(sc.stack)-1]
	}
}

// tokens scans the whole text. A stretch no rule matches becomes one
// tkError token running to the end of its line, with the state stack reset, so
// the parser can drop that statement and carry on with the next.
func (sc *scanner) tokens() []token {
	var out []token
	for {
		if sc.pos >= len(sc.text) {
			// Input that ends inside a string, bracket or block is an error
			// to the grammar: the statement holding it cannot be read.
			if sc.eofErr != 0 && sc.eofErr&(1<<uint(sc.state())) != 0 || sc.eofErr == 0 && len(sc.stack) > 1 {
				out = append(out, token{kind: tkError, start: len(sc.text), end: len(sc.text)})
			}
			out = append(out, token{kind: tkEOF, start: len(sc.text), end: len(sc.text)})
			return out
		}
		matched := false
		rest := sc.text[sc.pos:]
		bit := uint64(1) << uint(sc.state())
		for i := range sc.rules {
			r := &sc.rules[i]
			if r.states&bit == 0 {
				continue
			}
			n := r.match(rest)
			if n < 0 || (n == 0 && !r.zeroOK) {
				continue
			}
			text := rest[:n]
			start := sc.pos
			sc.pos += n
			kind := r.act(sc, &text)
			if kind != tkNone {
				out = append(out, token{kind: kind, text: text, start: start, end: sc.pos})
			}
			matched = true
			break
		}
		if matched {
			continue
		}
		end := strings.IndexByte(rest, '\n')
		if end < 0 {
			end = len(rest)
		}
		if end == 0 {
			end = 1
		}
		out = append(out, token{kind: tkError, text: rest[:end], start: sc.pos, end: sc.pos + end})
		sc.pos += end
		sc.stack = sc.stack[:1]
	}
}

// jsSpace is JavaScript's \s as a regexp character-class body.
const jsSpace = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// jsRe compiles pattern anchored at the start, with \s outside a character
// class read as JavaScript's \s. Inside a class write the body out with
// jsSpace instead.
func jsRe(pattern string) func(string) int {
	p := strings.ReplaceAll(pattern, `\s`, `[`+jsSpace+`]`)
	re := regexp.MustCompile(`^(?:` + p + `)`)
	return func(rest string) int {
		loc := re.FindStringIndex(rest)
		if loc == nil {
			return -1
		}
		return loc[1]
	}
}

// lit matches a literal.
func lit(s string) func(string) int {
	return func(rest string) int {
		if strings.HasPrefix(rest, s) {
			return len(s)
		}
		return -1
	}
}

// oneRune matches any single character.
func oneRune(rest string) int {
	_, n := utf8.DecodeRuneInString(rest)
	return n
}

// isWordByte reports whether c is in JavaScript's \w.
func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
