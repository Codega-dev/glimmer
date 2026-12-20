package mermaid

import "strings"

// The C4 lexer is c4Diagram.jison's rule table, in the file's order, over the
// scanner of scan.go. Every start condition of the grammar is exclusive, so a
// rule with no condition applies in the initial state only. The macro states
// (one for each of `person`, `system_db`, `container_boundary`, ..., which all
// have the same rules) are one state here, sMacro.
//
// jison appends `\b` to a rule whose whole pattern ends in a word character, so
// `Rel` does not match `Rel_Up`, and `Person` does not match the start of
// `Person_Ext`; the macro rules below carry it.
//
// Where Mermaid's lexer would carry on in a state a faulty statement left it
// in (an unquoted argument is `[^,]+`, which swallows the `)` and the lines
// after it), the rule ends at the line break and the token is an error, so the
// line is a raw statement and the next one is read as it was meant.

// Token kinds of c4Diagram.jison. c4kOpen and c4kClose are not tokens of the
// grammar (the `(` and `)` rules only change state); they are made tokens here
// so a statement knows where it starts and ends. c4kStrQ is a quoted STR, whose
// quotes belong to no token; c4kStr an unquoted one.
const (
	c4kHeader = iota + 1
	c4kNewline
	c4kMacro
	c4kLBrace
	c4kRBrace
	c4kOpen
	c4kClose
	c4kEmpty
	c4kStr
	c4kStrQ
	c4kKey
	c4kVal
	c4kTitle
	c4kAccDescription
	c4kAccTitle
	c4kAccTitleVal
	c4kAccDescr
	c4kAccDescrVal
	c4kAccDescrOpen
	c4kAccDescrML
	c4kAccDescrClose
	c4kDir
	c4kComment
)

// Start conditions of c4Diagram.jison.
const (
	c4sInit = iota
	c4sMacro
	c4sAttr
	c4sStr
	c4sKV
	c4sKVKey
	c4sKVVal
	c4sAccTitle
	c4sAccDescr
	c4sAccDescrML
)

// c4Header maps a header word to the model's Sub.
var c4Header = map[string]string{
	"C4Context": "context", "C4Container": "container", "C4Component": "component",
	"C4Dynamic": "dynamic", "C4Deployment": "deployment",
}

// c4HeaderWord is the header word of a Sub.
func c4HeaderWord(sub string) string {
	for w, s := range c4Header {
		if s == sub {
			return w
		}
	}
	return "C4Context"
}

// c4Macros lists every macro word of the grammar in the order of the rules:
// the statement category, the element or relation type the database is given,
// and for a boundary the word spliced in as its third argument.
var c4Macros = []c4Macro{
	{"Person_Ext", "person", "external_person", ""},
	{"Person", "person", "person", ""},
	{"SystemQueue_Ext", "person", "external_system_queue", ""},
	{"SystemDb_Ext", "person", "external_system_db", ""},
	{"System_Ext", "person", "external_system", ""},
	{"SystemQueue", "person", "system_queue", ""},
	{"SystemDb", "person", "system_db", ""},
	{"System", "person", "system", ""},
	{"Boundary", "boundary", "", ""},
	{"Enterprise_Boundary", "boundary", "", "ENTERPRISE"},
	{"System_Boundary", "boundary", "", "SYSTEM"},
	{"ContainerQueue_Ext", "container", "external_container_queue", ""},
	{"ContainerDb_Ext", "container", "external_container_db", ""},
	{"Container_Ext", "container", "external_container", ""},
	{"ContainerQueue", "container", "container_queue", ""},
	{"ContainerDb", "container", "container_db", ""},
	{"Container", "container", "container", ""},
	{"Container_Boundary", "boundary", "", "CONTAINER"},
	{"ComponentQueue_Ext", "container", "external_component_queue", ""},
	{"ComponentDb_Ext", "container", "external_component_db", ""},
	{"Component_Ext", "container", "external_component", ""},
	{"ComponentQueue", "container", "component_queue", ""},
	{"ComponentDb", "container", "component_db", ""},
	{"Component", "container", "component", ""},
	{"Deployment_Node", "deploy", "node", ""},
	{"Node", "deploy", "node", ""},
	{"Node_L", "deploy", "nodeL", ""},
	{"Node_R", "deploy", "nodeR", ""},
	{"Rel", "rel", "rel", ""},
	{"BiRel", "rel", "birel", ""},
	{"Rel_Up", "rel", "rel_u", ""},
	{"Rel_U", "rel", "rel_u", ""},
	{"Rel_Down", "rel", "rel_d", ""},
	{"Rel_D", "rel", "rel_d", ""},
	{"Rel_Left", "rel", "rel_l", ""},
	{"Rel_L", "rel", "rel_l", ""},
	{"Rel_Right", "rel", "rel_r", ""},
	{"Rel_R", "rel", "rel_r", ""},
	{"Rel_Back", "rel", "rel_b", ""},
	{"RelIndex", "relindex", "rel", ""},
	{"UpdateElementStyle", "updel", "", ""},
	{"UpdateRelStyle", "updrel", "", ""},
	{"UpdateLayoutConfig", "layout", "", ""},
}

// c4Macro describes one macro word. cat is "person" (person or system: alias,
// label, description), "container" (container or component: alias, label,
// technology, description), "boundary", "deploy", "rel", "relindex", "updel",
// "updrel" or "layout". typ is the type the database stores; splice is the word
// a boundary macro inserts as its third argument.
type c4Macro struct {
	word, cat, typ, splice string
}

var c4MacroByWord = func() map[string]*c4Macro {
	m := map[string]*c4Macro{}
	for i := range c4Macros {
		m[c4Macros[i].word] = &c4Macros[i]
	}
	return m
}()

// c4Rules is the rule table. The text it reads is the frame's, which ends with
// a line break.
var c4Rules = buildC4Rules()

func c4Emit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func c4Skip(*scanner, *string) int { return tkNone }

func buildC4Rules() []scanRule {
	var r []scanRule
	add := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act})
	}
	addZero := func(states uint64, match func(string) int, act func(*scanner, *string) int) {
		r = append(r, scanRule{states: states, match: match, act: act, zeroOK: true})
	}
	push := func(state, kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.push(state); return kind }
	}
	pop := func(kind int) func(*scanner, *string) int {
		return func(sc *scanner, _ *string) int { sc.pop(); return kind }
	}
	init, macro, attr := in(c4sInit), in(c4sMacro), in(c4sAttr)

	for _, d := range []string{"TB", "BT", "RL", "LR"} {
		add(init, jsRe(`[^\n\x{2028}\x{2029}]*direction\s+`+d+`[^\n]*`), c4Emit(c4kDir))
	}
	add(init, jsRe(`title\s[^#\n;]+`), c4Emit(c4kTitle))
	add(init, jsRe(`accDescription\s[^#\n;]+`), c4Emit(c4kAccDescription))
	add(init, jsRe(`accTitle\s*:\s*`), push(c4sAccTitle, c4kAccTitle))
	addZero(in(c4sAccTitle), jsRe(`[^\n]*`), pop(c4kAccTitleVal))
	add(init, jsRe(`accDescr\s*:\s*`), push(c4sAccDescr, c4kAccDescr))
	addZero(in(c4sAccDescr), jsRe(`[^\n]*`), pop(c4kAccDescrVal))
	add(init, jsRe(`accDescr\s*\{\s*`), push(c4sAccDescrML, c4kAccDescrOpen))
	add(in(c4sAccDescrML), jsRe(`\}`), pop(c4kAccDescrClose))
	add(in(c4sAccDescrML), jsRe(`[^\}]*`), c4Emit(c4kAccDescrML))

	// A `%%` comment (one on the line of a statement: the framing removed the
	// lines that are only a comment) takes the line breaks after it in Mermaid's
	// lexer, so the statement before it has no NEWLINE and the one after it
	// follows it directly, which the grammar rejects. Here it is a token of its
	// own that no statement takes: the statement it trails is raw, and the line
	// break stays a NEWLINE so the next one reads.
	add(init, jsRe(`%%[^\n]*`), c4Emit(c4kComment))
	// `\s*(\r?\n)+`: white space up to and including its last line break.
	add(init, func(rest string) int {
		end := spaceRunEnd(rest, 0)
		if i := strings.LastIndexByte(rest[:end], '\n'); i >= 0 {
			return i + 1
		}
		return -1
	}, c4Emit(c4kNewline))
	add(init, jsRe(`\s+`), c4Skip)

	for w := range c4Header {
		add(init, jsRe(w+`\b`), c4Emit(c4kHeader))
	}
	for i := range c4Macros {
		add(init, jsRe(c4Macros[i].word+`\b`), push(c4sMacro, c4kMacro))
	}

	add(macro, jsRe(`\([ ]*,`), func(sc *scanner, _ *string) int { sc.push(c4sAttr); return c4kEmpty })
	add(macro, jsRe(`\(`), func(sc *scanner, _ *string) int { sc.push(c4sAttr); return c4kOpen })
	add(macro|attr, jsRe(`\)`), func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); return c4kClose })

	add(attr, jsRe(`,,`), c4Emit(c4kEmpty))
	add(attr, jsRe(`,`), c4Skip)
	add(attr, jsRe(`[ ]*""`), c4Emit(c4kEmpty))
	add(attr, jsRe(`[ ]*"`), func(sc *scanner, _ *string) int { sc.push(c4sStr); return tkNone })
	add(in(c4sStr), jsRe(`"`), func(sc *scanner, _ *string) int { sc.pop(); return tkNone })
	addZero(in(c4sStr), jsRe(`[^"]*`), c4Emit(c4kStrQ))
	add(attr, jsRe(`[ ]*\$`), func(sc *scanner, _ *string) int { sc.push(c4sKV); return tkNone })
	add(in(c4sKV), jsRe(`[^=]*`), func(sc *scanner, _ *string) int { sc.push(c4sKVKey); return c4kKey })
	add(in(c4sKVKey), jsRe(`=[ ]*"`), func(sc *scanner, _ *string) int { sc.pop(); sc.push(c4sKVVal); return tkNone })
	add(in(c4sKVVal), jsRe(`[^"]+`), c4Emit(c4kVal))
	add(in(c4sKVVal), jsRe(`"`), func(sc *scanner, _ *string) int { sc.pop(); sc.pop(); return tkNone })
	// An unquoted argument. One that runs past a line break has swallowed the
	// `)` (the grammar then reads on through the following lines): it ends at
	// the break instead and is an error.
	add(attr, func(rest string) int {
		i := strings.IndexByte(rest, ',')
		if i < 0 {
			i = len(rest)
		}
		if i == 0 {
			return -1
		}
		if k := strings.IndexByte(rest[:i], '\n'); k >= 0 {
			return k
		}
		return i
	}, func(sc *scanner, _ *string) int {
		if sc.pos < len(sc.text) && sc.text[sc.pos] == ',' {
			return c4kStr
		}
		sc.stack = sc.stack[:1]
		return tkError
	})

	add(init, jsRe(`\{`), c4Emit(c4kLBrace))
	add(init, jsRe(`\}`), c4Emit(c4kRBrace))
	return r
}

// c4StateMask is the start conditions in which the end of the text is an error:
// a macro, an argument list or a string that was never closed. (The grammar
// reads the end of text in an argument list as the end of the statement; the
// parser makes the statement raw instead.)
var c4StateMask = in(c4sMacro, c4sAttr, c4sStr, c4sKV, c4sKVKey, c4sKVVal)

// c4Tokens lexes the frame's text.
func c4Tokens(text string) []token {
	sc := newScanner(text, c4Rules)
	sc.eofErr = c4StateMask
	return sc.tokens()
}
