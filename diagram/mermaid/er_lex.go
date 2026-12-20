package mermaid

import "regexp"

// The entity relationship lexer is erDiagram.jison's rule table, in the file's
// order, over the scanner of scan.go. The grammar says `case-insensitive`, so
// every rule is compiled with (?i); jison appends `\b` to a rule whose pattern
// ends in a word character (that is what makes `1` not match inside `12`, and
// `to` match at the start of `to-do`), and the table spells it out. Every
// start condition is exclusive (`%x`), so a rule with no condition applies in
// the initial state only.

// Token kinds of erDiagram.jison, in the grammar's names. ekAccDescrOpen and
// ekAccDescrClose are not tokens of the grammar: its lexer actions consume the
// braces of `accDescr { }` and the backticks round an attribute word without a
// token (ekBQOpen, ekBQClose). They are made tokens here so a statement knows
// where it starts and ends; the parser ignores them as the grammar does. ekChar is the grammar's `yytext[0]`, a single character no rule
// took.
const (
	ekERDiagram = iota + 1
	ekNewline
	ekEntityName
	ekWord
	ekBlockStart
	ekBlockStop
	ekBrkt
	ekComma
	ekStyleSep
	ekColon
	ekAttrKey
	ekAttrWord
	ekComment
	ekSQS
	ekSQE
	ekStyle
	ekClassDef
	ekClass
	ekSubgraph
	ekEnd
	ekZeroOrOne
	ekOneOrMore
	ekZeroOrMore
	ekOnlyOne
	ekMDParent
	ekEntityOne
	ekDecimal
	ekNum
	ekIdentifying
	ekNonIdentifying
	ekStyleText
	ekSemi
	ekUnicode
	ekChar
	ekAccTitle
	ekAccTitleValue
	ekAccDescr
	ekAccDescrValue
	ekAccDescrOpen
	ekAccDescrML
	ekAccDescrClose
	ekBQOpen
	ekBQClose
	ekDirTB
	ekDirBT
	ekDirRL
	ekDirLR
)

// Start conditions of erDiagram.jison.
const (
	esInit = iota
	esBlock
	esBlockBQ
	esAccTitle
	esAccDescr
	esAccDescrML
	esStyle
)

// erDot is JavaScript's `.`: any character but a line terminator.
const erDot = `[^\n\x{2028}\x{2029}]`

func eEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func ePushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func ePopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

func eSkip(*scanner, *string) int { return tkNone }

// erLook compiles a rule of the form `X(?=Y)`: pattern has the consumed part in
// its one capture group and the lookahead after it, which Go's regexp lacks.
func erLook(pattern string) func(string) int {
	re := regexp.MustCompile(`^(?i:(?:` + replaceJSSpace(pattern) + `))`)
	return func(rest string) int {
		m := re.FindStringSubmatchIndex(rest)
		if m == nil {
			return -1
		}
		return m[3]
	}
}

// replaceJSSpace spells `\s` outside a character class as JavaScript's.
func replaceJSSpace(p string) string {
	out := make([]byte, 0, len(p))
	for i := 0; i < len(p); i++ {
		if p[i] == '\\' && i+1 < len(p) {
			if p[i+1] == 's' {
				out = append(out, '[')
				out = append(out, jsSpace...)
				out = append(out, ']')
			} else {
				out = append(out, p[i], p[i+1])
			}
			i++
			continue
		}
		out = append(out, p[i])
	}
	return string(out)
}

var erRules = buildERRules()

func buildERRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	init, block, bq, style := in(esInit), in(esBlock), in(esBlockBQ), in(esStyle)

	add(init, ire(`accTitle\s*:\s*`), ePushEmit(esAccTitle, ekAccTitle))
	addZero(in(esAccTitle), jsRe(`[^\n]*`), ePopEmit(ekAccTitleValue))
	add(init, ire(`accDescr\s*:\s*`), ePushEmit(esAccDescr, ekAccDescr))
	addZero(in(esAccDescr), jsRe(`[^\n]*`), ePopEmit(ekAccDescrValue))
	add(init, ire(`accDescr\s*\{\s*`), ePushEmit(esAccDescrML, ekAccDescrOpen))
	add(in(esAccDescrML), jsRe(`\}`), ePopEmit(ekAccDescrClose))
	add(in(esAccDescrML), jsRe(`[^\}]*`), eEmit(ekAccDescrML))
	for _, d := range []struct {
		word string
		kind int
	}{{"TB", ekDirTB}, {"BT", ekDirBT}, {"RL", ekDirRL}, {"LR", ekDirLR}} {
		add(init, ire(erDot+`*direction\s+`+d.word+`[^\n]*`), eEmit(d.kind))
	}
	add(init, jsRe(`[ \t\r]+`), eSkip)
	add(init, jsRe(`\n+`), eEmit(ekNewline))
	add(init, jsRe(`"[^"%\r\n\x0b\x08\\]+"`), eEmit(ekEntityName))
	add(init, jsRe(`"[^"]*"`), eEmit(ekWord))
	add(init, ire(`erDiagram\b`), eEmit(ekERDiagram))
	add(init, jsRe(`\{`), ePushEmit(esBlock, ekBlockStart))
	add(init, jsRe(`#`), eEmit(ekBrkt))
	add(init, jsRe(`,`), eEmit(ekComma))
	add(init, jsRe(`:::`), eEmit(ekStyleSep))
	add(init, jsRe(`:`), eEmit(ekColon))

	add(block, jsRe(`\s+`), eSkip)
	add(block, ire(`\b(?:PK|FK|UK)\b`), eEmit(ekAttrKey))
	add(block, jsRe(`[^`+jsSpace+`]*~.*~[^`+jsSpace+`]*`), eEmit(ekAttrWord))
	add(block, jsRe(`[\*A-Za-z_\x{C0}-\x{10FFFF}][A-Za-z0-9\-_\[\]\(\)\.,\x{C0}-\x{10FFFF}\*]*`), eEmit(ekAttrWord))
	add(block, jsRe("`"), ePushEmit(esBlockBQ, ekBQOpen))
	add(bq, jsRe("[^`]+"), eEmit(ekAttrWord))
	add(bq, jsRe("`"), ePopEmit(ekBQClose))
	add(block, jsRe(`"[^"]*"`), eEmit(ekComment))
	add(block, jsRe(`\n+`), eSkip)
	add(block, jsRe(`\}`), ePopEmit(ekBlockStop))
	add(block, oneRune, eEmit(ekChar))

	add(init, jsRe(`\[`), eEmit(ekSQS))
	add(init, jsRe(`\]`), eEmit(ekSQE))

	add(init, ire(`style\b`), ePushEmit(esStyle, ekStyle))
	add(style, jsRe(`\n+`), ePopEmit(ekNewline))
	add(style, jsRe(`\s+`), eSkip)
	add(style, jsRe(`:`), eEmit(ekColon))
	add(style, jsRe(`,`), eEmit(ekComma))
	add(style, jsRe(`#`), eEmit(ekBrkt))
	add(init, ire(`classDef\b`), ePushEmit(esStyle, ekClassDef))
	add(init, ire(`class\b`), eEmit(ekClass))
	add(init, ire(`subgraph\b`), eEmit(ekSubgraph))
	add(init, ire(`end\b\s*`), eEmit(ekEnd))

	add(init, ire(`one or zero\b`), eEmit(ekZeroOrOne))
	add(init, ire(`one or more\b`), eEmit(ekOneOrMore))
	add(init, ire(`one or many\b`), eEmit(ekOneOrMore))
	add(init, jsRe(`1\+`), eEmit(ekOneOrMore))
	add(init, ire(`\|o\b`), eEmit(ekZeroOrOne))
	add(init, ire(`zero or one\b`), eEmit(ekZeroOrOne))
	add(init, ire(`zero or more\b`), eEmit(ekZeroOrMore))
	add(init, ire(`zero or many\b`), eEmit(ekZeroOrMore))
	add(init, jsRe(`0\+`), eEmit(ekZeroOrMore))
	add(init, ire(`\}o\b`), eEmit(ekZeroOrMore))
	add(init, ire(`many\(0\)`), eEmit(ekZeroOrMore))
	add(init, ire(`many\(1\)`), eEmit(ekOneOrMore))
	add(init, ire(`many\b`), eEmit(ekZeroOrMore))
	add(init, jsRe(`\}\|`), eEmit(ekOneOrMore))
	add(init, ire(`one\b`), eEmit(ekOnlyOne))
	add(init, ire(`only one\b`), eEmit(ekOnlyOne))
	add(init, jsRe(`[0-9]+\.[0-9]+`), eEmit(ekDecimal))
	add(init, erLook(`(1)\s+[A-Za-z_"']`), eEmit(ekOnlyOne))
	add(init, erLook(`(1)\s+[0-9]`), eEmit(ekOnlyOne))
	add(init, erLook(`(1)(?:--|\.\.|\.-|-\.)`), eEmit(ekOnlyOne))
	add(init, jsRe(`1\b`), eEmit(ekEntityOne))
	add(init, jsRe(`[0-9]+`), eEmit(ekNum))
	add(init, jsRe(`\|\|`), eEmit(ekOnlyOne))
	add(init, ire(`o\|`), eEmit(ekZeroOrOne))
	add(init, ire(`o\{`), eEmit(ekZeroOrMore))
	add(init, jsRe(`\|\{`), eEmit(ekOneOrMore))
	add(init, erLook(`(u)[\.\-\|]`), eEmit(ekMDParent))
	add(init, jsRe(`\.\.`), eEmit(ekNonIdentifying))
	add(init, jsRe(`\-\-`), eEmit(ekIdentifying))
	add(init, ire(`to\b`), eEmit(ekIdentifying))
	add(init, ire(`optionally to\b`), eEmit(ekNonIdentifying))
	add(init, jsRe(`\.\-`), eEmit(ekNonIdentifying))
	add(init, jsRe(`\-\.`), eEmit(ekNonIdentifying))
	add(style, jsRe(`(?:[^\x00-\x7F]|\w|\-|\*)+`), eEmit(ekStyleText))
	add(style, jsRe(`;`), eEmit(ekSemi))
	add(init, jsRe(`(?:[^\x00-\x7F]|\w|\-|\*|\.)+`), eEmit(ekUnicode))
	add(init, oneRune, eEmit(ekChar))
	return r
}
