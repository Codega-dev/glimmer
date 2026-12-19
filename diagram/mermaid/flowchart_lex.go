package mermaid

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The scanner's own kinds, under the names the parser uses.
const (
	tEOF   = tkEOF
	tError = tkError
)

// Token kinds of flow.jison, in the grammar's names.
const (
	tAccTitle = iota + 1
	tAccTitleValue
	tAccDescr
	tAccDescrValue
	tAccDescrML
	tShapeData
	tCallbackName
	tCallbackArgs
	tMdStr
	tStr
	tStyle
	tDefault
	tLinkStyle
	tInterpolate
	tClassDef
	tClass
	tHref
	tClick
	tGraph
	tSubgraph
	tEnd
	tLinkTarget
	tNoDir
	tDir
	tDirTB
	tDirBT
	tDirRL
	tDirLR
	tDirTD
	tLinkID
	tNum
	tBrkt
	tStyleSep
	tColon
	tAmp
	tSemi
	tComma
	tMult
	tLink
	tStartLink
	tEdgeText
	tEllipseEnd
	tText
	tEllipseStart
	tStadiumStart
	tStadiumEnd
	tSubroutineStart
	tSubroutineEnd
	tVertexWithProps
	tTagEnd
	tTagStart
	tCylinderStart
	tCylinderEnd
	tDoubleCircleStart
	tDoubleCircleEnd
	tTrapStart
	tTrapEnd
	tInvTrapStart
	tInvTrapEnd
	tUp
	tDown
	tNodeString
	tMinus
	tUnicode
	tPipe
	tPE
	tPS
	tSQE
	tSQS
	tDiamondStop
	tDiamondStart
	tNewline
	tSpace
	tAccDescrMLStart
	tAccDescrMLEnd
	tClickKw
)

// Start conditions of flow.jison. All are exclusive (`%x`), so a rule without
// a condition applies only in stInitial.
const (
	stInitial = iota
	stString
	stMdString
	stAccTitle
	stAccDescr
	stAccDescrML
	stDir
	stText
	stEllipse
	stTrap
	stEdge
	stThick
	stDotted
	stClick
	stCallbackName
	stCallbackArgs
	stShapeData
	stShapeDataStr
)

func emit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func emitPush(st, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(st); return kind }
}

func emitPop(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

func nothingPush(st int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(st); return tkNone }
}

func nothingPop(sc *scanner, _ *string) int { sc.pop(); return tkNone }

// runOf matches a run of at least one character for which keep is true.
func runOf(keep func(r rune) bool) func(string) int {
	return func(rest string) int {
		n := 0
		for n < len(rest) {
			r, sz := utf8.DecodeRuneInString(rest[n:])
			if !keep(r) {
				break
			}
			n += sz
		}
		if n == 0 {
			return -1
		}
		return n
	}
}

// notIn matches a run of characters none of which is in set.
func notIn(set string) func(string) int {
	return runOf(func(r rune) bool { return !strings.ContainsRune(set, r) })
}

// matchLinkID is `[^\s"\[\]\(\)\{\}\|]+\@(?=[^\{"])`. The run is greedy and
// may itself contain `@`, so the match ends at the last `@` that a character
// other than `{` or `"` follows.
func matchLinkID(rest string) int {
	n := runOf(func(r rune) bool { return !isJSSpace(r) && !strings.ContainsRune(`"[](){}|`, r) })(rest)
	for k := n - 1; k >= 1; k-- {
		if rest[k] == '@' && k+1 < len(rest) && rest[k+1] != '{' && rest[k+1] != '"' {
			return k + 1
		}
	}
	return -1
}

// matchNodeString is `([A-Za-z0-9!"\#$%&'*+\.`?\\_\/]|\-(?=[^\>\-\.])|=(?!=))+`
// as jison compiled it: `=(?!=)` came out as `(?!)`, which never matches, so
// `=` is not an id character in Mermaid 12.4.1.
func matchNodeString(rest string) int {
	i := 0
	for i < len(rest) {
		c := rest[i]
		switch {
		case isWordByte(c) || strings.IndexByte("!\"#$%&'*+.`?\\/", c) >= 0:
			i++
		case c == '-' && i+1 < len(rest) && !strings.ContainsRune(">-.", rune(rest[i+1])):
			i++
		default:
			if i == 0 {
				return -1
			}
			return i
		}
	}
	if i == 0 {
		return -1
	}
	return i
}

// matchEnd is `"end"\b\s*`.
// word matches a keyword the way jison compiles `"word"`: a pattern that ends
// in a word character gets `\b` appended (lex-parser does this unless the
// grammar sets `%options flex`), so `style1` is an id and not `style` and `1`.
func word(w string) func(string) int {
	return func(rest string) int {
		if !strings.HasPrefix(rest, w) || len(rest) > len(w) && isWordByte(rest[len(w)]) {
			return -1
		}
		return len(w)
	}
}

func matchEnd(rest string) int {
	if !strings.HasPrefix(rest, "end") || len(rest) > 3 && isWordByte(rest[3]) {
		return -1
	}
	return spaceRunEnd(rest, 3)
}

func isUnicodeText(r rune) bool {
	return r >= 0xAA && r <= 0xFFFF && unicode.IsLetter(r)
}

func matchUnicodeText(rest string) int {
	r, n := utf8.DecodeRuneInString(rest)
	if r == utf8.RuneError || !isUnicodeText(r) {
		return -1
	}
	return n
}

// matchEdgeText is the edge-text rule of one link kind: one character that is
// not sep. Only the edge text of a plain link also takes a `-` that is not
// followed by another; for `==` and `-.` the grammar's `\=(?!=)` and `\.(?!-)`
// compiled to `(?!)` (they never match), so a lone `=` or `.` in the text is a
// lexical error in Mermaid 12.4.1.
func matchEdgeText(sep byte, single bool) func(string) int {
	return func(rest string) int {
		if rest[0] != sep {
			return oneRune(rest)
		}
		if single && (len(rest) == 1 || rest[1] != '-') {
			return 1
		}
		return -1
	}
}

// matchTrapText is the TEXT rule of the trapText state.
func matchTrapText(rest string) int {
	switch rest[0] {
	case '/', '\\':
		if len(rest) > 1 && rest[1] == ']' {
			return -1
		}
		return 1
	}
	return notIn(`\[]()/{}`)(rest)
}

// matchTrapEnd is `[\\(?=\])][\]]`: one of \ ( ? = ] ) and then `]`.
func matchTrapEnd(rest string) int {
	if len(rest) >= 2 && strings.IndexByte(`\(?=])`, rest[0]) >= 0 && rest[1] == ']' {
		return 2
	}
	return -1
}

func matchUntil(stop byte) func(string) int {
	return func(rest string) int {
		i := strings.IndexByte(rest, stop)
		if i < 0 {
			return len(rest)
		}
		return i
	}
}

func matchNewlines(rest string) int {
	i := 0
	for i < len(rest) {
		switch {
		case rest[i] == '\n':
			i++
		case rest[i] == '\r' && i+1 < len(rest) && rest[i+1] == '\n':
			i += 2
		default:
			if i == 0 {
				return -1
			}
			return i
		}
	}
	return i
}

func matchHSpace(rest string) int {
	return runOf(func(r rune) bool { return isJSSpace(r) && r != '\n' && r != '\r' })(rest)
}

// shapeNewline is the `\n\s*` the shapeDataStr rule turns into a break.
var shapeNewline = regexp.MustCompile(`\n[` + jsSpace + `]*`)

var flowRules = buildFlowRules()

// buildFlowRules lists flow.jison's lexer rules in file order.
func buildFlowRules() []scanRule {
	var rs []scanRule
	add := func(states uint64, m func(string) int, act func(*scanner, *string) int) {
		rs = append(rs, scanRule{states: states, match: m, act: act})
	}
	addZero := func(states uint64, m func(string) int, act func(*scanner, *string) int) {
		rs = append(rs, scanRule{states: states, match: m, act: act, zeroOK: true})
	}
	ini := in(stInitial)

	add(ini, jsRe(`accTitle\s*:\s*`), emitPush(stAccTitle, tAccTitle))
	addZero(in(stAccTitle), matchUntil('\n'), emitPop(tAccTitleValue))
	add(ini, jsRe(`accDescr\s*:\s*`), emitPush(stAccDescr, tAccDescr))
	addZero(in(stAccDescr), matchUntil('\n'), emitPop(tAccDescrValue))
	add(ini, jsRe(`accDescr\s*\{\s*`), emitPush(stAccDescrML, tAccDescrMLStart))
	add(in(stAccDescrML), lit("}"), emitPop(tAccDescrMLEnd))
	add(in(stAccDescrML), matchUntil('}'), emit(tAccDescrML))

	add(ini, lit("@{"), func(sc *scanner, t *string) int { sc.push(stShapeData); *t = ""; return tShapeData })
	add(in(stShapeData), lit(`"`), emitPush(stShapeDataStr, tShapeData))
	add(in(stShapeDataStr), lit(`"`), emitPop(tShapeData))
	add(in(stShapeDataStr), notIn(`"`), func(_ *scanner, t *string) int {
		*t = shapeNewline.ReplaceAllString(*t, "<br/>")
		return tShapeData
	})
	add(in(stShapeData), notIn(`}^"`), emit(tShapeData))
	add(in(stShapeData), lit("}"), nothingPop)

	add(ini, jsRe(`call[`+jsSpace+`]+`), nothingPush(stCallbackName))
	add(in(stCallbackName), jsRe(`\([`+jsSpace+`]*\)`), nothingPop)
	add(in(stCallbackName), lit("("), func(sc *scanner, _ *string) int {
		sc.pop()
		sc.push(stCallbackArgs)
		return tkNone
	})
	add(in(stCallbackName), notIn("("), emit(tCallbackName))
	add(in(stCallbackArgs), lit(")"), nothingPop)
	add(in(stCallbackArgs), notIn(")"), emit(tCallbackArgs))

	add(in(stMdString), notIn("`\""), emit(tMdStr))
	add(in(stMdString), lit("`\""), nothingPop)
	add(anyState, lit("\"`"), nothingPush(stMdString))
	add(in(stString), notIn(`"`), emit(tStr))
	add(in(stString), lit(`"`), nothingPop)
	add(anyState, lit(`"`), nothingPush(stString))

	add(ini, word("style"), emit(tStyle))
	add(ini, word("default"), emit(tDefault))
	add(ini, word("linkStyle"), emit(tLinkStyle))
	add(ini, word("interpolate"), emit(tInterpolate))
	add(ini, word("classDef"), emit(tClassDef))
	add(ini, word("class"), emit(tClass))

	add(ini, jsRe(`href\s`), emit(tHref))
	add(ini, jsRe(`click\s+`), emitPush(stClick, tClickKw))
	add(in(stClick), func(rest string) int {
		if r, n := utf8.DecodeRuneInString(rest); isJSSpace(r) {
			return n
		}
		return -1
	}, nothingPop)
	add(in(stClick), runOf(func(r rune) bool { return !isJSSpace(r) }), emit(tClick))

	graph := func(sc *scanner, _ *string) int {
		if sc.firstGraph {
			sc.firstGraph = false
			sc.push(stDir)
		}
		return tGraph
	}
	for _, kw := range []string{"flowchart-elk", "swimlane-beta", "graph", "flowchart"} {
		add(ini, word(kw), graph)
	}
	add(ini, word("subgraph"), emit(tSubgraph))
	add(ini, matchEnd, emit(tEnd))
	for _, kw := range []string{"_self", "_blank", "_parent", "_top"} {
		add(ini, word(kw), emit(tLinkTarget))
	}

	add(in(stDir), jsRe(`(?:\r?\n)*\s*\n`), emitPop(tNoDir))
	for _, d := range []string{"LR", "RL", "TB", "BT", "TD", "BR", "<", ">", "^", "v"} {
		m := jsRe(`\s*` + regexpQuote(d))
		if isWordByte(d[len(d)-1]) {
			m = jsRe(`\s*` + regexpQuote(d) + `\b`)
		}
		add(in(stDir), m, emitPop(tDir))
	}

	for _, d := range []struct {
		word string
		kind int
	}{{"TB", tDirTB}, {"BT", tDirBT}, {"RL", tDirRL}, {"LR", tDirLR}, {"TD", tDirTD}} {
		add(ini, jsRe(`.*direction\s+`+d.word+`[^\n]*`), emit(d.kind))
	}

	add(ini, matchLinkID, emit(tLinkID))
	add(ini, runOf(func(r rune) bool { return r >= '0' && r <= '9' }), emit(tNum))
	add(ini, lit("#"), emit(tBrkt))
	add(ini, lit(":::"), emit(tStyleSep))
	add(ini, lit(":"), emit(tColon))
	add(ini, lit("&"), emit(tAmp))
	add(ini, lit(";"), emit(tSemi))
	add(ini, lit(","), emit(tComma))
	add(ini, lit("*"), emit(tMult))

	add(in(stInitial, stEdge), jsRe(`\s*[xo<]?--+[-xo>]\s*`), emitPop(tLink))
	add(ini, jsRe(`\s*[xo<]?--\s*`), emitPush(stEdge, tStartLink))
	add(in(stEdge), matchEdgeText('-', true), emit(tEdgeText))

	add(in(stInitial, stThick), jsRe(`\s*[xo<]?==+[=xo>]\s*`), emitPop(tLink))
	add(ini, jsRe(`\s*[xo<]?==\s*`), emitPush(stThick, tStartLink))
	add(in(stThick), matchEdgeText('=', false), emit(tEdgeText))

	add(in(stInitial, stDotted), jsRe(`\s*[xo<]?-?\.+-[xo>]?\s*`), emitPop(tLink))
	add(ini, jsRe(`\s*[xo<]?-\.\s*`), emitPush(stDotted, tStartLink))
	add(in(stDotted), matchEdgeText('.', false), emit(tEdgeText))

	add(anyState, jsRe(`\s*~~~+\s*`), emit(tLink))

	add(in(stEllipse), func(rest string) int {
		if len(rest) >= 2 && strings.IndexByte("-/)", rest[0]) >= 0 && rest[1] == ')' {
			return 2
		}
		return -1
	}, emitPop(tEllipseEnd))
	// One character at a time, so the `-)` that ends the text is seen.
	add(in(stEllipse), func(rest string) int {
		r, n := utf8.DecodeRuneInString(rest)
		if strings.ContainsRune("()[]{}", r) {
			return -1
		}
		return n
	}, emit(tText))
	add(anyState, lit("(-"), emitPush(stEllipse, tEllipseStart))

	add(in(stText), lit("])"), emitPop(tStadiumEnd))
	add(anyState, lit("(["), emitPush(stText, tStadiumStart))
	add(in(stText), lit("]]"), emitPop(tSubroutineEnd))
	add(anyState, lit("[["), emitPush(stText, tSubroutineStart))
	add(ini, lit("[|"), emit(tVertexWithProps))
	add(ini, lit(">"), emitPush(stText, tTagEnd))
	add(in(stText), lit(")]"), emitPop(tCylinderEnd))
	add(anyState, lit("[("), emitPush(stText, tCylinderStart))
	add(in(stText), lit(")))"), emitPop(tDoubleCircleEnd))
	add(anyState, lit("((("), emitPush(stText, tDoubleCircleStart))

	add(in(stTrap), matchTrapEnd, emitPop(tTrapEnd))
	add(in(stTrap), lit("/]"), emitPop(tInvTrapEnd))
	add(in(stTrap), matchTrapText, emit(tText))
	add(anyState, lit("[/"), emitPush(stTrap, tTrapStart))
	add(anyState, lit(`[\`), emitPush(stTrap, tInvTrapStart))

	add(ini, lit("<"), emit(tTagStart))
	add(ini, lit("^"), emit(tUp))
	add(ini, word("v"), emit(tDown))
	add(ini, matchNodeString, emit(tNodeString))
	add(ini, lit("-"), emit(tMinus))
	add(ini, matchUnicodeText, emit(tUnicode))

	add(in(stText), lit("|"), emitPop(tPipe))
	add(anyState, lit("|"), emitPush(stText, tPipe))
	add(in(stText), lit(")"), emitPop(tPE))
	add(anyState, lit("("), emitPush(stText, tPS))
	add(in(stText), lit("]"), emitPop(tSQE))
	add(anyState, lit("["), emitPush(stText, tSQS))
	add(in(stText), lit("}"), emitPop(tDiamondStop))
	add(anyState, lit("{"), emitPush(stText, tDiamondStart))
	add(in(stText), notIn("[](){}|\""), emit(tText))

	add(ini, matchNewlines, emit(tNewline))
	add(ini, matchHSpace, emit(tSpace))
	return rs
}

func regexpQuote(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\.+*?()|[]{}^$`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
