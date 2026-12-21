package mermaid

// The class diagram's lexer is classDiagram.jison's rule table, in the file's
// order, over the scanner of scan.go: a stack of start conditions and the first
// rule that matches wins. Every start condition is declared exclusive (`%x`),
// so a rule with no condition applies in the initial state only and a `<*>`
// rule applies in all of them. The grammar has no `case-insensitive` option,
// and jison adds `\b` to a rule that ends in a word character, which the table
// spells out (`class\b`, `\s*o\b`).

// Token kinds of classDiagram.jison, in the grammar's names. ckAccDescrOpen
// and ckAccDescrClose are not tokens of the grammar: its lexer actions consume
// the braces of `accDescr { }` without one. They are made tokens here so a
// statement knows where it starts and ends; the parser ignores them as the
// grammar does.
const (
	ckDirTB = iota + 1
	ckDirBT
	ckDirRL
	ckDirLR
	ckAccTitle
	ckAccTitleValue
	ckAccDescr
	ckAccDescrValue
	ckAccDescrOpen
	ckAccDescrML
	ckAccDescrClose
	ckNL
	ckClassDiagram
	ckEdgeState
	ckCallbackName
	ckCallbackArgs
	ckStr
	ckStyle
	ckClassDef
	ckNamespace
	ckStructStart
	ckStructStop
	ckEOFInStruct
	ckClass
	ckOpenInStruct
	ckMember
	ckCssClass
	ckCallback
	ckLink
	ckClick
	ckNoteFor
	ckNote
	ckAnnStart
	ckAnnEnd
	ckHref
	ckGeneric
	ckBQuote
	ckLinkTarget
	ckExtension
	ckDependency
	ckComposition
	ckAggregation
	ckLollipop
	ckLine
	ckDotted
	ckLabel
	ckStyleSep
	ckMinus
	ckDot
	ckPlus
	ckColon
	ckComma
	ckBrkt
	ckPct
	ckEquals
	ckAlpha
	ckSQS
	ckSQE
	ckPunct
	ckNum
	ckUnicode
	ckSpace
)

// Start conditions of classDiagram.jison that carry rules. The grammar also
// declares struct and href; no rule uses them.
const (
	csInit = iota
	csString
	csBQuote
	csGeneric
	csCbName
	csCbArgs
	csAccTitle
	csAccDescr
	csAccDescrML
	csClass
	csClassBody
	csNamespace
	csNamespaceBody
)

const clUnicodeText = `[` +
	`\x{00AA}\x{00B5}\x{00BA}\x{00C0}-\x{00D6}\x{00D8}-\x{00F6}\x{00F8}-\x{02C1}\x{02C6}-\x{02D1}` +
	`\x{02E0}-\x{02E4}\x{02EC}\x{02EE}\x{0370}-\x{0374}\x{0376}\x{0377}\x{037A}-\x{037D}\x{0386}` +
	`\x{0388}-\x{038A}\x{038C}\x{038E}-\x{03A1}\x{03A3}-\x{03F5}\x{03F7}-\x{0481}\x{048A}-\x{0527}` +
	`\x{0531}-\x{0556}\x{0559}\x{0561}-\x{0587}\x{05D0}-\x{05EA}\x{05F0}-\x{05F2}\x{0620}-\x{064A}` +
	`\x{066E}\x{066F}\x{0671}-\x{06D3}\x{06D5}\x{06E5}\x{06E6}\x{06EE}\x{06EF}\x{06FA}-\x{06FC}` +
	`\x{06FF}\x{0710}\x{0712}-\x{072F}\x{074D}-\x{07A5}\x{07B1}\x{07CA}-\x{07EA}\x{07F4}\x{07F5}` +
	`\x{07FA}\x{0800}-\x{0815}\x{081A}\x{0824}\x{0828}\x{0840}-\x{0858}\x{08A0}\x{08A2}-\x{08AC}` +
	`\x{0904}-\x{0939}\x{093D}\x{0950}\x{0958}-\x{0961}\x{0971}-\x{0977}\x{0979}-\x{097F}` +
	`\x{0985}-\x{098C}\x{098F}\x{0990}\x{0993}-\x{09A8}\x{09AA}-\x{09B0}\x{09B2}\x{09B6}-\x{09B9}` +
	`\x{09BD}\x{09CE}\x{09DC}\x{09DD}\x{09DF}-\x{09E1}\x{09F0}\x{09F1}\x{0A05}-\x{0A0A}\x{0A0F}` +
	`\x{0A10}\x{0A13}-\x{0A28}\x{0A2A}-\x{0A30}\x{0A32}\x{0A33}\x{0A35}\x{0A36}\x{0A38}\x{0A39}` +
	`\x{0A59}-\x{0A5C}\x{0A5E}\x{0A72}-\x{0A74}\x{0A85}-\x{0A8D}\x{0A8F}-\x{0A91}\x{0A93}-\x{0AA8}` +
	`\x{0AAA}-\x{0AB0}\x{0AB2}\x{0AB3}\x{0AB5}-\x{0AB9}\x{0ABD}\x{0AD0}\x{0AE0}\x{0AE1}` +
	`\x{0B05}-\x{0B0C}\x{0B0F}\x{0B10}\x{0B13}-\x{0B28}\x{0B2A}-\x{0B30}\x{0B32}\x{0B33}` +
	`\x{0B35}-\x{0B39}\x{0B3D}\x{0B5C}\x{0B5D}\x{0B5F}-\x{0B61}\x{0B71}\x{0B83}\x{0B85}-\x{0B8A}` +
	`\x{0B8E}-\x{0B90}\x{0B92}-\x{0B95}\x{0B99}\x{0B9A}\x{0B9C}\x{0B9E}\x{0B9F}\x{0BA3}\x{0BA4}` +
	`\x{0BA8}-\x{0BAA}\x{0BAE}-\x{0BB9}\x{0BD0}\x{0C05}-\x{0C0C}\x{0C0E}-\x{0C10}\x{0C12}-\x{0C28}` +
	`\x{0C2A}-\x{0C33}\x{0C35}-\x{0C39}\x{0C3D}\x{0C58}\x{0C59}\x{0C60}\x{0C61}\x{0C85}-\x{0C8C}` +
	`\x{0C8E}-\x{0C90}\x{0C92}-\x{0CA8}\x{0CAA}-\x{0CB3}\x{0CB5}-\x{0CB9}\x{0CBD}\x{0CDE}\x{0CE0}` +
	`\x{0CE1}\x{0CF1}\x{0CF2}\x{0D05}-\x{0D0C}\x{0D0E}-\x{0D10}\x{0D12}-\x{0D3A}\x{0D3D}\x{0D4E}` +
	`\x{0D60}\x{0D61}\x{0D7A}-\x{0D7F}\x{0D85}-\x{0D96}\x{0D9A}-\x{0DB1}\x{0DB3}-\x{0DBB}\x{0DBD}` +
	`\x{0DC0}-\x{0DC6}\x{0E01}-\x{0E30}\x{0E32}\x{0E33}\x{0E40}-\x{0E46}\x{0E81}\x{0E82}\x{0E84}` +
	`\x{0E87}\x{0E88}\x{0E8A}\x{0E8D}\x{0E94}-\x{0E97}\x{0E99}-\x{0E9F}\x{0EA1}-\x{0EA3}\x{0EA5}` +
	`\x{0EA7}\x{0EAA}\x{0EAB}\x{0EAD}-\x{0EB0}\x{0EB2}\x{0EB3}\x{0EBD}\x{0EC0}-\x{0EC4}\x{0EC6}` +
	`\x{0EDC}-\x{0EDF}\x{0F00}\x{0F40}-\x{0F47}\x{0F49}-\x{0F6C}\x{0F88}-\x{0F8C}\x{1000}-\x{102A}` +
	`\x{103F}\x{1050}-\x{1055}\x{105A}-\x{105D}\x{1061}\x{1065}\x{1066}\x{106E}-\x{1070}` +
	`\x{1075}-\x{1081}\x{108E}\x{10A0}-\x{10C5}\x{10C7}\x{10CD}\x{10D0}-\x{10FA}\x{10FC}-\x{1248}` +
	`\x{124A}-\x{124D}\x{1250}-\x{1256}\x{1258}\x{125A}-\x{125D}\x{1260}-\x{1288}\x{128A}-\x{128D}` +
	`\x{1290}-\x{12B0}\x{12B2}-\x{12B5}\x{12B8}-\x{12BE}\x{12C0}\x{12C2}-\x{12C5}\x{12C8}-\x{12D6}` +
	`\x{12D8}-\x{1310}\x{1312}-\x{1315}\x{1318}-\x{135A}\x{1380}-\x{138F}\x{13A0}-\x{13F4}` +
	`\x{1401}-\x{166C}\x{166F}-\x{167F}\x{1681}-\x{169A}\x{16A0}-\x{16EA}\x{1700}-\x{170C}` +
	`\x{170E}-\x{1711}\x{1720}-\x{1731}\x{1740}-\x{1751}\x{1760}-\x{176C}\x{176E}-\x{1770}` +
	`\x{1780}-\x{17B3}\x{17D7}\x{17DC}\x{1820}-\x{1877}\x{1880}-\x{18A8}\x{18AA}\x{18B0}-\x{18F5}` +
	`\x{1900}-\x{191C}\x{1950}-\x{196D}\x{1970}-\x{1974}\x{1980}-\x{19AB}\x{19C1}-\x{19C7}` +
	`\x{1A00}-\x{1A16}\x{1A20}-\x{1A54}\x{1AA7}\x{1B05}-\x{1B33}\x{1B45}-\x{1B4B}\x{1B83}-\x{1BA0}` +
	`\x{1BAE}\x{1BAF}\x{1BBA}-\x{1BE5}\x{1C00}-\x{1C23}\x{1C4D}-\x{1C4F}\x{1C5A}-\x{1C7D}` +
	`\x{1CE9}-\x{1CEC}\x{1CEE}-\x{1CF1}\x{1CF5}\x{1CF6}\x{1D00}-\x{1DBF}\x{1E00}-\x{1F15}` +
	`\x{1F18}-\x{1F1D}\x{1F20}-\x{1F45}\x{1F48}-\x{1F4D}\x{1F50}-\x{1F57}\x{1F59}\x{1F5B}\x{1F5D}` +
	`\x{1F5F}-\x{1F7D}\x{1F80}-\x{1FB4}\x{1FB6}-\x{1FBC}\x{1FBE}\x{1FC2}-\x{1FC4}\x{1FC6}-\x{1FCC}` +
	`\x{1FD0}-\x{1FD3}\x{1FD6}-\x{1FDB}\x{1FE0}-\x{1FEC}\x{1FF2}-\x{1FF4}\x{1FF6}-\x{1FFC}\x{2071}` +
	`\x{207F}\x{2090}-\x{209C}\x{2102}\x{2107}\x{210A}-\x{2113}\x{2115}\x{2119}-\x{211D}\x{2124}` +
	`\x{2126}\x{2128}\x{212A}-\x{212D}\x{212F}-\x{2139}\x{213C}-\x{213F}\x{2145}-\x{2149}\x{214E}` +
	`\x{2183}\x{2184}\x{2C00}-\x{2C2E}\x{2C30}-\x{2C5E}\x{2C60}-\x{2CE4}\x{2CEB}-\x{2CEE}\x{2CF2}` +
	`\x{2CF3}\x{2D00}-\x{2D25}\x{2D27}\x{2D2D}\x{2D30}-\x{2D67}\x{2D6F}\x{2D80}-\x{2D96}` +
	`\x{2DA0}-\x{2DA6}\x{2DA8}-\x{2DAE}\x{2DB0}-\x{2DB6}\x{2DB8}-\x{2DBE}\x{2DC0}-\x{2DC6}` +
	`\x{2DC8}-\x{2DCE}\x{2DD0}-\x{2DD6}\x{2DD8}-\x{2DDE}\x{2E2F}\x{3005}\x{3006}\x{3031}-\x{3035}` +
	`\x{303B}\x{303C}\x{3041}-\x{3096}\x{309D}-\x{309F}\x{30A1}-\x{30FA}\x{30FC}-\x{30FF}` +
	`\x{3105}-\x{312D}\x{3131}-\x{318E}\x{31A0}-\x{31BA}\x{31F0}-\x{31FF}\x{3400}-\x{4DB5}` +
	`\x{4E00}-\x{9FCC}\x{A000}-\x{A48C}\x{A4D0}-\x{A4FD}\x{A500}-\x{A60C}\x{A610}-\x{A61F}\x{A62A}` +
	`\x{A62B}\x{A640}-\x{A66E}\x{A67F}-\x{A697}\x{A6A0}-\x{A6E5}\x{A717}-\x{A71F}\x{A722}-\x{A788}` +
	`\x{A78B}-\x{A78E}\x{A790}-\x{A793}\x{A7A0}-\x{A7AA}\x{A7F8}-\x{A801}\x{A803}-\x{A805}` +
	`\x{A807}-\x{A80A}\x{A80C}-\x{A822}\x{A840}-\x{A873}\x{A882}-\x{A8B3}\x{A8F2}-\x{A8F7}\x{A8FB}` +
	`\x{A90A}-\x{A925}\x{A930}-\x{A946}\x{A960}-\x{A97C}\x{A984}-\x{A9B2}\x{A9CF}\x{AA00}-\x{AA28}` +
	`\x{AA40}-\x{AA42}\x{AA44}-\x{AA4B}\x{AA60}-\x{AA76}\x{AA7A}\x{AA80}-\x{AAAF}\x{AAB1}\x{AAB5}` +
	`\x{AAB6}\x{AAB9}-\x{AABD}\x{AAC0}\x{AAC2}\x{AADB}-\x{AADD}\x{AAE0}-\x{AAEA}\x{AAF2}-\x{AAF4}` +
	`\x{AB01}-\x{AB06}\x{AB09}-\x{AB0E}\x{AB11}-\x{AB16}\x{AB20}-\x{AB26}\x{AB28}-\x{AB2E}` +
	`\x{ABC0}-\x{ABE2}\x{AC00}-\x{D7A3}\x{D7B0}-\x{D7C6}\x{D7CB}-\x{D7FB}\x{F900}-\x{FA6D}` +
	`\x{FA70}-\x{FAD9}\x{FB00}-\x{FB06}\x{FB13}-\x{FB17}\x{FB1D}\x{FB1F}-\x{FB28}\x{FB2A}-\x{FB36}` +
	`\x{FB38}-\x{FB3C}\x{FB3E}\x{FB40}\x{FB41}\x{FB43}\x{FB44}\x{FB46}-\x{FBB1}\x{FBD3}-\x{FD3D}` +
	`\x{FD50}-\x{FD8F}\x{FD92}-\x{FDC7}\x{FDF0}-\x{FDFB}\x{FE70}-\x{FE74}\x{FE76}-\x{FEFC}` +
	`\x{FF21}-\x{FF3A}\x{FF41}-\x{FF5A}\x{FF66}-\x{FFBE}\x{FFC2}-\x{FFC7}\x{FFCA}-\x{FFCF}` +
	`\x{FFD2}-\x{FFD7}\x{FFDA}-\x{FFDC}` + `]`

// clNotLineBreak is JavaScript's `.`: any character but a line terminator.
const clNotLineBreak = `[^\n\r\x{2028}\x{2029}]`

// clKeyword is a literal keyword rule: jison adds `\b` to a pattern ending in a word
// character.
func clKeyword(word string) func(string) int { return jsRe(word + `\b`) }

func cEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func cPushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func cPopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

func cPush(state int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return tkNone }
}

func cPop(sc *scanner, _ *string) int { sc.pop(); return tkNone }

func cSkip(*scanner, *string) int { return tkNone }

var classRules = buildClassRules()

func buildClassRules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	init := in(csInit)
	all := anyState

	for _, d := range []struct {
		dir  string
		kind int
	}{{"TB", ckDirTB}, {"BT", ckDirBT}, {"RL", ckDirRL}, {"LR", ckDirLR}} {
		add(init, jsRe(clNotLineBreak+`*direction\s+`+d.dir+`[^\n]*`), cEmit(d.kind))
	}
	// `\%\%(?!\{)*[^\n]*(\r?\n?)+`: the lookahead is quantified, so it never
	// restricts; the comment takes the line breaks after it.
	add(init, jsRe(`%%[^\n]*(?:\r?\n?)+`), cSkip)
	add(init, jsRe(`accTitle\s*:\s*`), cPushEmit(csAccTitle, ckAccTitle))
	addZero(in(csAccTitle), jsRe(`[^\n]*`), cPopEmit(ckAccTitleValue))
	add(init, jsRe(`accDescr\s*:\s*`), cPushEmit(csAccDescr, ckAccDescr))
	addZero(in(csAccDescr), jsRe(`[^\n]*`), cPopEmit(ckAccDescrValue))
	add(init, jsRe(`accDescr\s*\{\s*`), cPushEmit(csAccDescrML, ckAccDescrOpen))
	add(in(csAccDescrML), jsRe(`\}`), cPopEmit(ckAccDescrClose))
	add(in(csAccDescrML), jsRe(`[^\}]*`), cEmit(ckAccDescrML))

	add(init, jsRe(`\s*(?:\r?\n)+`), cEmit(ckNL))
	add(init, jsRe(`\s+`), cSkip)
	add(init, clKeyword("classDiagram-v2"), cEmit(ckClassDiagram))
	add(init, clKeyword("classDiagram"), cEmit(ckClassDiagram))
	add(init, lit("[*]"), cEmit(ckEdgeState))

	// `call` starts a callback: its name runs to the next `(`, its arguments to
	// the next `)`.
	add(init, jsRe(`call\s+`), cPush(csCbName))
	add(in(csCbName), jsRe(`\(\s*\)`), cPop)
	add(in(csCbName), lit("("), func(sc *scanner, _ *string) int { sc.pop(); sc.push(csCbArgs); return tkNone })
	addZero(in(csCbName), jsRe(`[^(]*`), cEmit(ckCallbackName))
	add(in(csCbArgs), lit(")"), cPop)
	addZero(in(csCbArgs), jsRe(`[^)]*`), cEmit(ckCallbackArgs))

	add(in(csString), lit(`"`), cPop)
	addZero(in(csString), jsRe(`[^"]*`), cEmit(ckStr))
	add(all, lit(`"`), cPush(csString))
	add(init, clKeyword("style"), cEmit(ckStyle))
	add(init, clKeyword("classDef"), cEmit(ckClassDef))

	nsOrBody := in(csInit, csNamespace, csNamespaceBody)
	add(nsOrBody, clKeyword("namespace"), cPushEmit(csNamespace, ckNamespace))
	add(in(csNamespace), jsRe(`\s*(?:\r?\n)+`), cPopEmit(ckNL))
	add(in(csNamespace), jsRe(`\s+`), cSkip)
	add(in(csNamespace), lit("{"), cPushEmit(csNamespaceBody, ckStructStart))
	// `}` straight after the name is left for the state below to read.
	add(in(csNamespace), lit("}"), func(sc *scanner, text *string) int {
		sc.pop()
		sc.pos -= len(*text)
		return tkNone
	})
	add(in(csNamespaceBody), lit("}"), cPopEmit(ckStructStop))
	// The grammar's <<EOF>> rule for these two states is an error the
	// scanner raises itself (see eofErr).
	add(in(csNamespaceBody), jsRe(`\s*(?:\r?\n)+`), cEmit(ckNL))
	add(in(csNamespaceBody), jsRe(`\s+`), cSkip)
	add(in(csNamespaceBody), lit("[*]"), cEmit(ckEdgeState))

	add(in(csInit, csNamespaceBody), clKeyword("class"), cPushEmit(csClass, ckClass))
	add(in(csClass), jsRe(`\s*(?:\r?\n)+`), cPopEmit(ckNL))
	add(in(csClass), jsRe(`\s+`), cSkip)
	add(in(csClass), lit("}"), func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); return ckStructStop })
	add(in(csClass), lit("{"), cPushEmit(csClassBody, ckStructStart))
	add(in(csClassBody), lit("}"), cPopEmit(ckStructStop))
	add(in(csClassBody), lit("[*]"), cEmit(ckEdgeState))
	add(in(csClassBody), lit("{"), cEmit(ckOpenInStruct))
	add(in(csClassBody), lit("\n"), cSkip)
	addZero(in(csClassBody), jsRe(`[^{}\n]*`), cEmit(ckMember))

	add(all, clKeyword("cssClass"), cEmit(ckCssClass))
	add(all, clKeyword("callback"), cEmit(ckCallback))
	add(all, clKeyword("link"), cEmit(ckLink))
	add(all, clKeyword("click"), cEmit(ckClick))
	add(all, clKeyword("note for"), cEmit(ckNoteFor))
	add(all, clKeyword("note"), cEmit(ckNote))
	add(all, lit("<<"), cEmit(ckAnnStart))
	add(all, lit(">>"), cEmit(ckAnnEnd))
	add(all, clKeyword("href"), cEmit(ckHref))

	add(in(csGeneric), lit("~"), cPop)
	addZero(in(csGeneric), jsRe(`[^~]*`), cEmit(ckGeneric))
	add(all, lit("~"), cPush(csGeneric))

	add(in(csBQuote), lit("`"), cPop)
	add(in(csBQuote), jsRe("[^`]+"), cEmit(ckBQuote))
	add(all, lit("`"), cPush(csBQuote))

	for _, w := range []string{"_self", "_blank", "_parent", "_top"} {
		add(all, clKeyword(w), cEmit(ckLinkTarget))
	}

	add(all, jsRe(`\s*<\|`), cEmit(ckExtension))
	add(all, jsRe(`\s*\|>`), cEmit(ckExtension))
	add(all, jsRe(`\s*>`), cEmit(ckDependency))
	add(all, jsRe(`\s*<`), cEmit(ckDependency))
	add(all, jsRe(`\s*\*`), cEmit(ckComposition))
	add(all, jsRe(`\s*o\b`), cEmit(ckAggregation))
	add(all, jsRe(`\s*\(\)`), cEmit(ckLollipop))
	add(all, lit("--"), cEmit(ckLine))
	add(all, lit(".."), cEmit(ckDotted))
	add(all, jsRe(`:[^:\n;]+`), cEmit(ckLabel))
	add(all, lit(":::"), cEmit(ckStyleSep))
	add(all, lit("-"), cEmit(ckMinus))
	add(all, lit("."), cEmit(ckDot))
	add(all, lit("+"), cEmit(ckPlus))
	add(init, lit(":"), cEmit(ckColon))
	add(init, lit(","), cEmit(ckComma))
	add(init, lit("#"), cEmit(ckBrkt))
	add(all, lit("%"), cEmit(ckPct))
	add(all, lit("="), cEmit(ckEquals))
	add(all, jsRe(`\w+`), cEmit(ckAlpha))
	add(all, lit("["), cEmit(ckSQS))
	add(all, lit("]"), cEmit(ckSQE))
	add(all, jsRe("[!\"#$%&'*+,\\-.`?\\\\/]"), cEmit(ckPunct))
	add(all, jsRe(`[0-9]+`), cEmit(ckNum))
	add(all, jsRe(clUnicodeText), cEmit(ckUnicode))
	add(all, jsRe(`\s`), cEmit(ckSpace))
	return r
}

// classEOFErr is the start conditions in which the end of the text is an error
// to the grammar. In the body states the <<EOF>> rule returns EOF_IN_STRUCT.
// In a state with a rule that matches nothing (a string, a generic, a
// callback, a comment) jison runs that rule once more on the empty input
// instead of the <<EOF>> rule, so the explicit EOF token the grammar ends on
// never comes.
var classEOFErr = in(csString, csGeneric, csCbName, csCbArgs, csAccTitle, csAccDescr, csAccDescrML, csClassBody, csNamespaceBody)
