package mermaid

import (
	"strings"
	"unicode/utf8"
)

// The sequence lexer is sequenceDiagram.jison's rule table, in the file's order,
// over the scanner of scan.go. The grammar says `case-insensitive`, so every
// keyword rule is compiled with (?i); jison appends `\b` to a rule whose
// pattern ends in a word character, and the table spells it out. Every start
// condition is exclusive (`%x`), so a rule with no condition applies in the
// initial state only. Rules with a lookahead, which Go's regexp lacks, are
// functions.

// Token kinds of sequenceDiagram.jison, in the grammar's names. qkComment is
// not a token of the grammar: a comment is skipped without one. It is made one
// here so the reader knows where comments are, and the parser takes it out of
// the stream. qkAccDescrOpen and qkAccDescrClose are the braces of
// `accDescr { }`, which the grammar's actions consume without a token.
const (
	qkNewline = iota + 1
	qkSD
	qkParticipant
	qkActorKw
	qkCreate
	qkDestroy
	qkBox
	qkActor
	qkAs
	qkRest
	qkCfgStart
	qkCfgContent
	qkCfgEnd
	qkLoop
	qkRect
	qkOpt
	qkAlt
	qkElse
	qkPar
	qkParOver
	qkAnd
	qkCritical
	qkOption
	qkBreak
	qkEnd
	qkLeftOf
	qkRightOf
	qkLinks
	qkLink
	qkProperties
	qkDetails
	qkOver
	qkNote
	qkActivate
	qkDeactivate
	qkTitle
	qkLegacyTitle
	qkAccTitle
	qkAccTitleValue
	qkAccDescr
	qkAccDescrValue
	qkAccDescrOpen
	qkAccDescrML
	qkAccDescrClose
	qkAutonumber
	qkOff
	qkNum
	qkComma
	qkArrow
	qkTxt
	qkPlus
	qkMinus
	qkParens
	qkInvalid
	qkComment
)

// Start conditions of sequenceDiagram.jison.
const (
	qsInit = iota
	qsID
	qsAlias
	qsLine
	qsConfig
	qsAccTitle
	qsAccDescr
	qsAccDescrML
)

// sqNoNL is JavaScript's \s without the line feed: the class of `((?!\n)\s)+`.
var sqNoNL = strings.Replace(jsSpace, `\n`, "", 1)

func qEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func qPushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func qPopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

// jsTrimSpace is JavaScript's String.prototype.trim.
func jsTrimSpace(s string) string { return strings.TrimFunc(s, isJSSpace) }

// qWord matches a keyword the way a jison literal does: case-insensitively,
// with `\b` after it when it ends in a word character.
func qWord(word string) func(string) int {
	n := len(word)
	return func(rest string) int {
		if len(rest) < n || !strings.EqualFold(rest[:n], word) {
			return -1
		}
		if isWordByte(word[n-1]) && len(rest) > n && isWordByte(rest[n]) {
			return -1
		}
		return n
	}
}

// qFold matches a literal case-insensitively with no boundary after it: the
// rules of the arrows, which end in a bracket class or a symbol.
func qFold(lit string) func(string) int {
	n := len(lit)
	return func(rest string) int {
		if len(rest) >= n && strings.EqualFold(rest[:n], lit) {
			return n
		}
		return -1
	}
}

// qLookWord is a keyword followed by the lookahead of the links rules:
// `[ \t]+` and then a character that is not one of `/\+()<>:\n,;`, a space or `-`.
func qLookWord(word string) func(string) int {
	n := len(word)
	return func(rest string) int {
		if len(rest) < n || !strings.EqualFold(rest[:n], word) {
			return -1
		}
		i := n
		for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t') {
			i++
		}
		if i == n || i >= len(rest) {
			return -1
		}
		r, _ := utf8.DecodeRuneInString(rest[i:])
		if strings.ContainsRune("/\\+()<>:\n,;-", r) || isJSSpace(r) {
			return -1
		}
		return n
	}
}

// qRunEnd is the end of the longest run of runes at the start of s for which
// ok holds.
func qRunEnd(s string, ok func(rune) bool) int {
	i := 0
	for i < len(s) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if !ok(r) {
			break
		}
		i += n
	}
	return i
}

// qEOLAhead is the lookahead `\s*[\n;#]|$` at s[p:].
func qEOLAhead(s string, p int) bool {
	if p >= len(s) {
		return true
	}
	e := spaceRunEnd(s, p)
	if strings.IndexByte(s[p:e], '\n') >= 0 {
		return true
	}
	return e < len(s) && (s[e] == ';' || s[e] == '#')
}

// qIDStopper holds the characters an actor id stops at in the ID state.
func qIDStopper(r rune) bool { return strings.ContainsRune("<>:\n,;@", r) }

// qIDWithSpaceEOL is `<ID>[^<>:\n,;@]+(?=\s*[\n;#]|$)`, backtracking as the
// regular expression does: the longest run that is followed by the end of the
// statement.
func qIDWithSpaceEOL(rest string) int {
	e := qRunEnd(rest, func(r rune) bool { return !qIDStopper(r) })
	for p := e; p > 0; {
		if qEOLAhead(rest, p) {
			return p
		}
		_, n := utf8.DecodeLastRuneInString(rest[:p])
		p -= n
	}
	return -1
}

// qIDBeforeAs is `<ID>[^<>:\n,;@\s]+(?=\s+as\s)`.
func qIDBeforeAs(rest string) int {
	e := qRunEnd(rest, func(r rune) bool { return !qIDStopper(r) && !isJSSpace(r) })
	if e == 0 {
		return -1
	}
	s := spaceRunEnd(rest, e)
	if s == e || s+2 >= len(rest) || !strings.EqualFold(rest[s:s+2], "as") {
		return -1
	}
	if r, _ := utf8.DecodeRuneInString(rest[s+2:]); !isJSSpace(r) {
		return -1
	}
	return e
}

// qIDBeforeConfig is `<ID>[^<>:\n,;@\s]+(?=\s*\@\{)`.
func qIDBeforeConfig(rest string) int {
	e := qRunEnd(rest, func(r rune) bool { return !qIDStopper(r) && !isJSSpace(r) })
	if e == 0 {
		return -1
	}
	s := spaceRunEnd(rest, e)
	if !strings.HasPrefix(rest[s:], "@{") {
		return -1
	}
	return e
}

// qIDInvalidLT is `<ID>[^<>:\n,;@]*\<[^\n]*`.
func qIDInvalidLT(rest string) int {
	e := qRunEnd(rest, func(r rune) bool { return !qIDStopper(r) })
	if e >= len(rest) || rest[e] != '<' {
		return -1
	}
	if i := strings.IndexByte(rest[e:], '\n'); i >= 0 {
		return e + i
	}
	return len(rest)
}

// qAfterConfig is `\}(?=\s+as\s)`.
func qAfterConfig(rest string) int {
	if !strings.HasPrefix(rest, "}") {
		return -1
	}
	s := spaceRunEnd(rest, 1)
	if s == 1 || s+2 >= len(rest) || !strings.EqualFold(rest[s:s+2], "as") {
		return -1
	}
	if r, _ := utf8.DecodeRuneInString(rest[s+2:]); !isJSSpace(r) {
		return -1
	}
	return 1
}

// qNum is `([0-9]+(\.[0-9]{1,2})?|\.[0-9]{1,2})(?=[ \n]+)`.
var qNumLook = erLook(`([0-9]+(?:\.[0-9]{1,2})?|\.[0-9]{1,2})[ \n]+`)

// qMidComment is `[^\}]\%\%[^\n]*`: any character but `}`, then `%%` and the
// rest of the line.
func qMidComment(rest string) int {
	r, n := utf8.DecodeRuneInString(rest)
	if rest == "" || r == '}' || !strings.HasPrefix(rest[n:], "%%") {
		return -1
	}
	if i := strings.IndexByte(rest[n:], '\n'); i >= 0 {
		return n + i
	}
	return len(rest)
}

// qActorSet1 and qActorSet2 are the characters the first and the later
// segments of an actor name cannot hold.
func qActorBad1(r rune) bool { return strings.ContainsRune("/\\+()<->:\n,;", r) }
func qActorBad2(r rune) bool { return strings.ContainsRune("+<->:\n,;", r) }

// qActorStops are the arrow-like prefixes the actor rule's negative lookahead
// refuses to continue a name at.
var qActorStops = []string{"-x", "--x", "-)", "--)", `-|\`, `-\`, "-/", "-//", "-|/", "/|-", `\|-`, "//-", `\\-`, `--|\`, "--", "()"}

func qActorStopAt(s string) bool {
	for _, st := range qActorStops {
		if len(s) >= len(st) && strings.EqualFold(s[:len(st)], st) {
			return true
		}
	}
	return false
}

// qActor is the ACTOR rule: a run of characters outside the first set, then any
// number of segments, each a run of dashes and characters outside the second
// set that does not start at an arrow.
func qActor(rest string) int {
	e := qRunEnd(rest, func(r rune) bool { return !qActorBad1(r) })
	if e == 0 {
		return -1
	}
	for e < len(rest) {
		if qActorStopAt(rest[e:]) {
			break
		}
		d := e
		for d < len(rest) && rest[d] == '-' {
			d++
		}
		n := qRunEnd(rest[d:], func(r rune) bool { return !qActorBad2(r) })
		if n == 0 {
			break
		}
		e = d + n
	}
	return e
}

var sqRules = buildSeqRules()

func buildSeqRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	init, id, alias, line := in(qsInit), in(qsID), in(qsAlias), in(qsLine)
	skip := func(*scanner, *string) int { return tkNone }
	trim := func(kind int) func(*scanner, *string) int {
		return func(_ *scanner, t *string) int { *t = jsTrimSpace(*t); return kind }
	}

	add(init, jsRe(`\n+`), qEmit(qkNewline))
	add(init, jsRe(`\s+`), skip)
	add(in(qsID, qsAlias, qsLine), jsRe(`[`+sqNoNL+`]+`), skip)
	add(in(qsInit, qsID, qsAlias, qsLine), jsRe(`#[^\n]*`), qEmit(qkComment))
	add(init, percentComment, qEmit(qkComment))
	add(init, qMidComment, qEmit(qkComment))
	add(init, qNumLook, qEmit(qkNum))
	add(id, lit("@{"), func(sc *scanner, _ *string) int { sc.push(qsConfig); return qkCfgStart })
	add(in(qsConfig), jsRe(`[^\}]+`), qEmit(qkCfgContent))
	add(in(qsConfig), qAfterConfig, func(sc *scanner, _ *string) int { sc.pop(); sc.push(qsAlias); return qkCfgEnd })
	add(in(qsConfig), lit("}"), func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); return qkCfgEnd })
	add(id, qIDBeforeConfig, trim(qkActor))
	add(id, qIDBeforeAs, func(sc *scanner, t *string) int { *t = jsTrimSpace(*t); sc.push(qsAlias); return qkActor })
	add(id, qIDWithSpaceEOL, func(sc *scanner, t *string) int { *t = jsTrimSpace(*t); sc.pop(); return qkActor })
	add(id, qIDInvalidLT, qPopEmit(qkInvalid))
	add(id, jsRe(`[^\n]+`), func(sc *scanner, t *string) int { *t = jsTrimSpace(*t); sc.pop(); return qkInvalid })
	add(init, qWord("box"), qPushEmit(qsLine, qkBox))
	add(init, qWord("participant"), qPushEmit(qsID, qkParticipant))
	add(init, qWord("actor"), qPushEmit(qsID, qkActorKw))
	add(init, qWord("create"), qEmit(qkCreate))
	add(init, qWord("destroy"), qPushEmit(qsID, qkDestroy))
	add(alias, qWord("as"), func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); sc.push(qsLine); return qkAs })
	addZero(alias, func(string) int { return 0 }, func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); return qkNewline })
	for _, k := range []struct {
		word string
		kind int
	}{{"loop", qkLoop}, {"rect", qkRect}, {"opt", qkOpt}, {"alt", qkAlt}, {"else", qkElse}, {"par", qkPar},
		{"par_over", qkParOver}, {"and", qkAnd}, {"critical", qkCritical}, {"option", qkOption}, {"break", qkBreak}} {
		add(init, qWord(k.word), qPushEmit(qsLine, k.kind))
	}
	addZero(line, jsRe(`[^#\n;]*`), qPopEmit(qkRest))
	add(init, qWord("end"), qEmit(qkEnd))
	add(init, qWord("left of"), qEmit(qkLeftOf))
	add(init, qWord("right of"), qEmit(qkRightOf))
	add(init, qLookWord("links"), qEmit(qkLinks))
	add(init, qLookWord("link"), qEmit(qkLink))
	add(init, qLookWord("properties"), qEmit(qkProperties))
	add(init, qLookWord("details"), qEmit(qkDetails))
	add(init, qWord("over"), qEmit(qkOver))
	add(init, qWord("note"), qEmit(qkNote))
	add(init, qWord("activate"), qPushEmit(qsID, qkActivate))
	add(init, qWord("deactivate"), qPushEmit(qsID, qkDeactivate))
	add(init, ire(`title\s[^#\n;]+`), qEmit(qkTitle))
	add(init, ire(`title:\s[^#\n;]+`), qEmit(qkLegacyTitle))
	add(init, ire(`accTitle\s*:\s*`), qPushEmit(qsAccTitle, qkAccTitle))
	addZero(in(qsAccTitle), jsRe(`[^\n]*`), qPopEmit(qkAccTitleValue))
	add(init, ire(`accDescr\s*:\s*`), qPushEmit(qsAccDescr, qkAccDescr))
	addZero(in(qsAccDescr), jsRe(`[^\n]*`), qPopEmit(qkAccDescrValue))
	add(init, ire(`accDescr\s*\{\s*`), qPushEmit(qsAccDescrML, qkAccDescrOpen))
	add(in(qsAccDescrML), jsRe(`\}`), qPopEmit(qkAccDescrClose))
	add(in(qsAccDescrML), jsRe(`[^\}]*`), qEmit(qkAccDescrML))
	add(init, qWord("sequenceDiagram"), qEmit(qkSD))
	add(init, qWord("autonumber"), qEmit(qkAutonumber))
	add(init, qWord("off"), qEmit(qkOff))
	add(init, lit(","), qEmit(qkComma))
	add(init, lit(";"), qEmit(qkNewline))
	add(init, qActor, trim(qkActor))
	// The arrow tokens, in the grammar's order. The first that matches wins, so
	// `->>` is tried before `->` and the dotted forms before the solid.
	for _, a := range []string{"->>", "<<->>", "-->>", "<<-->>", "->", "-->", "-x", "--x", "-)", "--)",
		`--|\`, "--|/", `--\\`, "--//", "/|--", `\|--`, "//--", `\\--`,
		`-|\`, "-|/", `-\\`, "-//", "/|-", `\|-`, "//-", `\\-`} {
		add(init, qFold(a), qEmit(qkArrow))
	}
	add(init, jsRe(`:[^#\n;]*`), qEmit(qkTxt))
	add(init, lit("+"), qEmit(qkPlus))
	add(init, lit("-"), qEmit(qkMinus))
	add(init, lit("()"), qEmit(qkParens))
	add(init, jsRe(erDot), qEmit(qkInvalid))
	return r
}
