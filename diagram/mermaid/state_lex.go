package mermaid

import (
	"strings"
	"unicode/utf8"
)

// The state diagram's lexer is stateDiagram.jison's rule table, in the file's
// order, over the scanner of scan.go. The grammar's options say
// `case-insensitive`, so every keyword rule is compiled with (?i); jison adds
// `\b` to a rule that ends in a word character, and the table spells it out.
// Every start condition is exclusive (`%x`), so a rule with no condition
// applies in the initial state only.

// Token kinds of stateDiagram.jison, in the grammar's names. skStateKw,
// skAccDescrOpen and skAccDescrClose are not tokens of the grammar: its lexer
// actions consume the `state` keyword and the braces of `accDescr { }` without
// a token. They are made tokens here so a statement knows where it starts and
// ends; the parser ignores them as the grammar does.
const (
	skSD = iota + 1
	skNL
	skClick
	skHref
	skString
	skDefault
	skDirTB
	skDirBT
	skDirRL
	skDirLR
	skScale
	skWidth
	skAccTitle
	skAccTitleValue
	skAccDescr
	skAccDescrValue
	skAccDescrOpen
	skAccDescrML
	skAccDescrClose
	skClassDef
	skClassDefDefault
	skClassDefID
	skClassDefOpts
	skClass
	skClassIDs
	skStyleClass
	skStyle
	skStyleIDs
	skStyleOpts
	skStateKw
	skFork
	skJoin
	skChoice
	skStateDescr
	skAs
	skID
	skComposit
	skStructStart
	skStructStop
	skNote
	skLeftOf
	skRightOf
	skNoteText
	skEdge
	skDescr
	skArrow
	skConcurrent
	skStyleSep
	skHide
	skInvalid
)

// Start conditions of stateDiagram.jison that carry rules. The grammar also
// declares ID, FORK_STATE, ALIAS, STYLE_IDS, STYLEDEF_STYLEOPTS and LINE; no
// rule leaves them on the stack, so only their shared rules mention them.
const (
	ssInit = iota
	ssState
	ssStateString
	ssStateID
	ssScale
	ssAccTitle
	ssAccDescr
	ssAccDescrML
	ssClassDef
	ssClassDefID
	ssClass
	ssClassStyle
	ssStyle
	ssStyleDef
	ssNote
	ssNoteID
	ssNoteText
	ssFloatNote
	ssFloatNoteID
	ssStruct
)

// sameLineSpace is `((?!\n)\s)+`, the whitespace rule of the states that read
// a line at a time.
const sameLineSpace = `[\t\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]+`

// notSpaceNotBrace and the like are character classes with `\s` written out.
const (
	idClass     = `[^:\n` + jsSpace + `\-\{]+`
	compositCls = `[^\n` + jsSpace + `\{]+`
	noteIDClass = `[^:\n` + jsSpace + `\-]+`
)

// ire compiles a case-insensitive rule pattern.
func ire(pattern string) func(string) int { return jsRe("(?i)" + pattern) }

// percentComment matches `%%` not followed by `{`, then the rest of the line:
// the rule `\%\%(?!\{)[^\n]*`, which has a lookahead Go's regexp lacks.
func percentComment(rest string) int {
	if !strings.HasPrefix(rest, "%%") || strings.HasPrefix(rest, "%%{") {
		return -1
	}
	if i := strings.IndexByte(rest, '\n'); i >= 0 {
		return i
	}
	return len(rest)
}

// processID is the jison header's processId: text that starts with `%%` is a
// comment and makes no token; a `%%` later in it ends the id and the rest is
// read again. It reports whether the rule yields a token.
func processID(sc *scanner, text *string) bool {
	i := strings.Index(*text, "%%")
	switch {
	case i == 0:
		return false
	case i > 0:
		sc.pos -= len(*text) - i
		*text = (*text)[:i]
	}
	return true
}

func sEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func sPushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func sPopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

// sSwap pops the current state, pushes another and emits the token.
func sSwap(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); sc.push(state); return kind }
}

func sSkip(*scanner, *string) int { return tkNone }

func sPopSkip(sc *scanner, _ *string) int { sc.pop(); return tkNone }

// sTrimTail drops n bytes from the end of the token text and trims it, the way
// the fork, join, choice and note-text actions do.
func sTrimTail(n int, kind int, pop bool) func(*scanner, *string) int {
	return func(sc *scanner, text *string) int {
		if pop {
			sc.pop()
		}
		t := *text
		if len(t) >= n {
			t = t[:len(t)-n]
		}
		*text = jsTrim(t)
		return kind
	}
}

// jsTrim is String.prototype.trim: JavaScript whitespace, not Go's.
func jsTrim(s string) string {
	from, to := spaceRunEnd(s, 0), spaceRunStart(s, len(s))
	if from >= to {
		return ""
	}
	return s[from:to]
}

// sID reads an id token that may carry an inline comment, popping the state
// when the rule says so.
func sID(pop bool) func(*scanner, *string) int {
	return func(sc *scanner, text *string) int {
		if !processID(sc, text) {
			return tkNone
		}
		if pop {
			sc.pop()
		}
		return skID
	}
}

func dirRule(states uint64, dir string, kind int) scanRule {
	return scanRule{states: states, match: ire(`.*direction\s+` + dir + `[^\n]*`), act: sEmit(kind)}
}

var stateRules = buildStateRules()

func buildStateRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	init, inits := in(ssInit), in(ssInit, ssStruct)
	line := in(ssState, ssStruct)

	add(init, ire(`click\b`), sEmit(skClick))
	add(init, ire(`href\b`), sEmit(skHref))
	add(init, jsRe(`"[^"]*"`), sEmit(skString))
	add(init, ire(`default\b`), sEmit(skDefault))
	r = append(r,
		dirRule(init, "TB", skDirTB), dirRule(init, "BT", skDirBT),
		dirRule(init, "RL", skDirRL), dirRule(init, "LR", skDirLR))
	add(init, jsRe(`\n+`), sEmit(skNL))
	add(init, jsRe(`\s+`), sSkip)
	add(line, jsRe(sameLineSpace), sSkip)
	add(in(ssInit, ssState, ssStruct), jsRe(`#[^\n]*`), sSkip)
	add(in(ssInit, ssState, ssStruct), percentComment, sSkip)
	add(init, ire(`scale\s+`), sPushEmit(ssScale, skScale))
	add(in(ssScale), jsRe(`\d+`), sEmit(skWidth))
	add(in(ssScale), ire(`\s+width\b`), sPopSkip)

	add(init, ire(`accTitle\s*:\s*`), sPushEmit(ssAccTitle, skAccTitle))
	addZero(in(ssAccTitle), jsRe(`[^\n]*`), sPopEmit(skAccTitleValue))
	add(init, ire(`accDescr\s*:\s*`), sPushEmit(ssAccDescr, skAccDescr))
	addZero(in(ssAccDescr), jsRe(`[^\n]*`), sPopEmit(skAccDescrValue))
	add(init, ire(`accDescr\s*\{\s*`), sPushEmit(ssAccDescrML, skAccDescrOpen))
	add(in(ssAccDescrML), jsRe(`\}`), sPopEmit(skAccDescrClose))
	add(in(ssAccDescrML), jsRe(`[^\}]*`), sEmit(skAccDescrML))

	add(inits, ire(`classDef\s+`), sPushEmit(ssClassDef, skClassDef))
	add(in(ssClassDef), ire(`default\s+`), sSwap(ssClassDefID, skClassDefDefault))
	add(in(ssClassDef), jsRe(`\w+\s+`), sSwap(ssClassDefID, skClassDefID))
	addZero(in(ssClassDefID), jsRe(`[^\n]*`), sPopEmit(skClassDefOpts))
	add(inits, ire(`class\s+`), sPushEmit(ssClass, skClass))
	add(in(ssClass), jsRe(`\w+(?:,\s*\w+)*`), sSwap(ssClassStyle, skClassIDs))
	addZero(in(ssClassStyle), jsRe(`[^\n]*`), sPopEmit(skStyleClass))
	add(inits, ire(`style\s+`), sPushEmit(ssStyle, skStyle))
	add(in(ssStyle), jsRe(`[\w,]+\s+`), sSwap(ssStyleDef, skStyleIDs))
	addZero(in(ssStyleDef), jsRe(`[^\n]*`), sPopEmit(skStyleOpts))

	add(inits, ire(`state\s+`), sPushEmit(ssState, skStateKw))
	add(in(ssState), ire(`.*<<fork>>`), sTrimTail(8, skFork, true))
	add(in(ssState), ire(`.*<<join>>`), sTrimTail(8, skJoin, true))
	add(in(ssState), ire(`.*<<choice>>`), sTrimTail(10, skChoice, true))
	add(in(ssState), ire(`.*\[\[fork\]\]`), sTrimTail(8, skFork, true))
	add(in(ssState), ire(`.*\[\[join\]\]`), sTrimTail(8, skJoin, true))
	add(in(ssState), ire(`.*\[\[choice\]\]`), sTrimTail(10, skChoice, true))
	r = append(r,
		dirRule(in(ssStruct), "TB", skDirTB), dirRule(in(ssStruct), "BT", skDirBT),
		dirRule(in(ssStruct), "RL", skDirRL), dirRule(in(ssStruct), "LR", skDirLR))

	add(in(ssState), jsRe(`"`), func(sc *scanner, _ *string) int { sc.push(ssStateString); return tkNone })
	add(in(ssState), ire(`\s*as\s+`), sPushEmit(ssStateID, skAs))
	addZero(in(ssStateID), jsRe(`[^\n\{]*`), sID(true))
	add(in(ssStateString), jsRe(`"`), sPopSkip)
	add(in(ssStateString), jsRe(`[^"]*`), sEmit(skStateDescr))
	// `state two words {` is an error the lexer itself raises.
	add(in(ssState), jsRe(`\w+\s+\w+.*?\{`), func(sc *scanner, _ *string) int {
		sc.stack = sc.stack[:1]
		return tkError
	})
	add(in(ssState), jsRe(compositCls), sEmit(skComposit))
	add(in(ssState), jsRe(`\n`), sPopSkip)
	add(in(ssInit, ssState), jsRe(`\{`), func(sc *scanner, _ *string) int {
		sc.pop()
		sc.push(ssStruct)
		return skStructStart
	})
	add(in(ssStruct), jsRe(`\}`), sPopEmit(skStructStop))
	add(in(ssStruct), jsRe(`\n`), sSkip)

	add(inits, ire(`note\s+`), sPushEmit(ssNote, skNote))
	add(in(ssNote), ire(`left of\b`), sSwap(ssNoteID, skLeftOf))
	add(in(ssNote), ire(`right of\b`), sSwap(ssNoteID, skRightOf))
	add(in(ssNote), jsRe(`"`), func(sc *scanner, _ *string) int { sc.pop(); sc.push(ssFloatNote); return tkNone })
	add(in(ssFloatNote), ire(`\s*as\s*`), sSwap(ssFloatNoteID, skAs))
	add(in(ssFloatNote), jsRe(`"`), sSkip)
	add(in(ssFloatNote), jsRe(`[^"]*`), sEmit(skNoteText))
	addZero(in(ssFloatNoteID), jsRe(`[^\n]*`), sID(true))
	add(in(ssNoteID), jsRe(`\s*`+noteIDClass), func(sc *scanner, text *string) int {
		if !processID(sc, text) {
			return tkNone
		}
		sc.pop()
		sc.push(ssNoteText)
		return skID
	})
	add(in(ssNoteText), jsRe(`\s*:[^:\n;]+`), func(sc *scanner, text *string) int {
		sc.pop()
		// substr(2): the colon and the character after it.
		t := *text
		for i := 0; i < 2 && t != ""; i++ {
			_, n := utf8.DecodeRuneInString(t)
			t = t[n:]
		}
		*text = jsTrim(t)
		return skNoteText
	})
	add(in(ssNoteText), ire(`(?s:.*?)\n\s*end note\b`), sTrimTail(8, skNoteText, true))

	add(init, ire(`stateDiagram\s+`), sEmit(skSD))
	add(init, ire(`stateDiagram-v2\s+`), sEmit(skSD))
	add(init, ire(`hide empty description\b`), sEmit(skHide))
	add(inits, jsRe(`\[\*\]`), sEmit(skEdge))
	add(inits, jsRe(idClass), sID(false))
	add(inits, jsRe(`\s*:(?:[^:\n;]|:[^:\n;])+`), func(_ *scanner, text *string) int {
		*text = jsTrim(*text)
		return skDescr
	})
	add(inits, jsRe(`-->`), sEmit(skArrow))
	add(in(ssStruct), jsRe(`--`), sEmit(skConcurrent))
	add(inits, jsRe(`:::`), sEmit(skStyleSep))
	add(init, oneRune, sEmit(skInvalid))
	return r
}
