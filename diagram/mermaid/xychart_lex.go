package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The xychart lexer is xychart.jison's rule table, in the file's order, over
// the scanner of scan.go. The grammar says `case-insensitive`, so every rule is
// compiled that way; jison appends `\b` to a rule whose pattern ends in a word
// character (that is what keeps `lines` from being `line` and a word), and the
// table spells it out. The states declared with `%x` are exclusive (a rule with
// no condition does not apply in them); those declared with `%s` are inclusive
// (it does).
//
// Four tokens are made here that the grammar does not have: the characters the
// lexer's actions consume without returning a token, round a string (xtQOpen,
// xtQClose) and round a block description (xtAccOpen, xtAccClose). They tell a
// statement where it starts and ends, and the parser ignores them (an empty
// string, whose open and close are next to each other, has no token in the
// grammar at all, and the parser drops the pair).
//
// The grammar also has markdown strings (a quote and a backtick, text, a
// backtick and a quote), but its lexer rule for them is lost in Mermaid
// 12.4.1's generated lexer (the pattern `(?:"`+"`"+`)` swallows the lines after
// it), so such a string is read as a plain one with its backticks in it, and
// this table has no rule for it.

const (
	xtXYChart = iota + 1
	xtOrient
	xtNewline
	xtSemi
	xtTitle
	xtAccTitle
	xtAccTitleVal
	xtAccDescr
	xtAccDescrVal
	xtAccDescrML
	xtXAxis
	xtYAxis
	xtLine
	xtBar
	xtLBrace
	xtRBrace
	xtArrow
	xtNumber
	xtStr
	xtAlpha
	xtColon
	xtPlus
	xtComma
	xtEquals
	xtMult
	xtBrkt
	xtUnderscore
	xtDot
	xtAmp
	xtMinus
	xtNum
	xtQOpen
	xtQClose
	xtAccOpen
	xtAccClose
)

// Start conditions of xychart.jison.
const (
	xsInit = iota
	xsString
	xsAccTitle
	xsAccDescr
	xsAccDescrML
	xsAxisData
	xsAxisBand
	xsData
	xsDataInner
)

// xsInclusive are the states in which a rule with no condition applies.
var xsInclusive = in(xsInit, xsAxisData, xsAxisBand, xsData, xsDataInner)

func xEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func xPushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func xPopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

func xSkip(*scanner, *string) int { return tkNone }

// xCI compiles a case-insensitive pattern anchored at the start, `\s` meaning
// JavaScript's.
func xCI(pattern string) func(string) int {
	return jsRe(`(?i:` + pattern + `)`)
}

// xKeyword is a rule for a word: the word, then a word boundary.
func xKeyword(word string) func(string) int {
	re := regexp.MustCompile(`^(?i:` + regexp.QuoteMeta(word) + `)`)
	return func(rest string) int {
		loc := re.FindStringIndex(rest)
		if loc == nil {
			return -1
		}
		if loc[1] < len(rest) && isWordByte(rest[loc[1]]) {
			return -1
		}
		return loc[1]
	}
}

// toEOL is the length of the run of characters that are not a line break.
func toEOL(s string) int {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return i
	}
	return len(s)
}

// xComment1 is `\%\%(?!\{)[^\n]*`.
func xComment1(rest string) int {
	if !strings.HasPrefix(rest, "%%") || strings.HasPrefix(rest[2:], "{") {
		return -1
	}
	return 2 + toEOL(rest[2:])
}

// xComment2 is `[^\}]\%\%[^\n]*`: a character that is not a closing brace, the
// comment, and the character goes with it.
func xComment2(rest string) int {
	r, n := utf8.DecodeRuneInString(rest)
	if r == '}' || n == 0 || !strings.HasPrefix(rest[n:], "%%") {
		return -1
	}
	return n + 2 + toEOL(rest[n+2:])
}

// xComment3 is `\%\%[^\n]*`.
func xComment3(rest string) int {
	if !strings.HasPrefix(rest, "%%") {
		return -1
	}
	return 2 + toEOL(rest[2:])
}

// xUntilNL is `[^\n]*`, the value of accTitle and accDescr.
func xUntilNL(rest string) int { return toEOL(rest) }

// xNotBrace is `[^\}]*`.
func xNotBrace(rest string) int {
	if i := strings.IndexByte(rest, '}'); i >= 0 {
		return i
	}
	return len(rest)
}

// xNotQuote is `[^"]*`.
func xNotQuote(rest string) int {
	if i := strings.IndexByte(rest, '"'); i >= 0 {
		return i
	}
	return len(rest)
}

var xyRules = []scanRule{
	{states: xsInclusive, match: xComment1, act: xSkip},
	{states: xsInclusive, match: xComment2, act: xSkip},
	{states: in(xsAxisData), match: xCI(`\r?\n`), act: xPopEmit(xtNewline)},
	{states: in(xsData), match: xCI(`\r?\n`), act: xPopEmit(xtNewline)},
	{states: xsInclusive, match: xCI(`[\n\r]+`), act: xEmit(xtNewline)},
	{states: xsInclusive, match: xComment3, act: xSkip},

	{states: xsInclusive, match: xKeyword("title"), act: xEmit(xtTitle)},

	{states: xsInclusive, match: xCI(`accTitle\s*:\s*`), act: xPushEmit(xsAccTitle, xtAccTitle)},
	{states: in(xsAccTitle), match: xUntilNL, zeroOK: true, act: xPopEmit(xtAccTitleVal)},
	{states: xsInclusive, match: xCI(`accDescr\s*:\s*`), act: xPushEmit(xsAccDescr, xtAccDescr)},
	{states: in(xsAccDescr), match: xUntilNL, zeroOK: true, act: xPopEmit(xtAccDescrVal)},
	{states: xsInclusive, match: xCI(`accDescr\s*\{\s*`), act: xPushEmit(xsAccDescrML, xtAccOpen)},
	{states: in(xsAccDescrML), match: lit("}"), act: xPopEmit(xtAccClose)},
	{states: in(xsAccDescrML), match: xNotBrace, act: xEmit(xtAccDescrML)},

	{states: xsInclusive, match: xKeyword("xychart-beta"), act: xEmit(xtXYChart)},
	{states: xsInclusive, match: xKeyword("xychart"), act: xEmit(xtXYChart)},
	{states: xsInclusive, match: xCI(`(?:vertical|horizontal)`), act: xEmit(xtOrient)},

	{states: xsInclusive, match: xKeyword("x-axis"), act: xPushEmit(xsAxisData, xtXAxis)},
	{states: xsInclusive, match: xKeyword("y-axis"), act: xPushEmit(xsAxisData, xtYAxis)},
	{states: in(xsAxisData), match: lit("["), act: xPushEmit(xsAxisBand, xtLBrace)},
	{states: in(xsAxisData), match: lit("-->"), act: xEmit(xtArrow)},

	{states: xsInclusive, match: xKeyword("line"), act: xPushEmit(xsData, xtLine)},
	{states: xsInclusive, match: xKeyword("bar"), act: xPushEmit(xsData, xtBar)},
	{states: in(xsData), match: lit("["), act: xPushEmit(xsDataInner, xtLBrace)},
	{states: in(xsAxisData, xsDataInner), match: xCI(`[+-]?(?:\d+(?:\.\d+)?|\.\d+)`), act: xEmit(xtNumber)},
	{states: in(xsDataInner, xsAxisBand), match: lit("]"), act: xPopEmit(xtRBrace)},

	{states: xsInclusive, match: lit(`"`), act: xPushEmit(xsString, xtQOpen)},
	{states: in(xsString), match: lit(`"`), act: xPopEmit(xtQClose)},
	{states: in(xsString), match: xNotQuote, act: xEmit(xtStr)},

	{states: xsInclusive, match: lit("["), act: xEmit(xtLBrace)},
	{states: xsInclusive, match: lit("]"), act: xEmit(xtRBrace)},
	{states: xsInclusive, match: xCI(`[A-Za-z]+`), act: xEmit(xtAlpha)},
	{states: xsInclusive, match: lit(":"), act: xEmit(xtColon)},
	{states: xsInclusive, match: lit("+"), act: xEmit(xtPlus)},
	{states: xsInclusive, match: lit(","), act: xEmit(xtComma)},
	{states: xsInclusive, match: lit("="), act: xEmit(xtEquals)},
	{states: xsInclusive, match: lit("*"), act: xEmit(xtMult)},
	{states: xsInclusive, match: lit("#"), act: xEmit(xtBrkt)},
	{states: xsInclusive, match: lit("_"), act: xEmit(xtUnderscore)},
	{states: xsInclusive, match: lit("."), act: xEmit(xtDot)},
	{states: xsInclusive, match: lit("&"), act: xEmit(xtAmp)},
	{states: xsInclusive, match: lit("-"), act: xEmit(xtMinus)},
	{states: xsInclusive, match: xCI(`[0-9]+`), act: xEmit(xtNum)},
	{states: xsInclusive, match: xCI(`\s+`), act: xSkip},
	{states: xsInclusive, match: lit(";"), act: xEmit(xtSemi)},
}
