package mermaid

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/diagram"
)

// Text the writer composes from the model. Everything here is the canonical
// spelling of a fact: the one the writer chooses when a statement has to be
// re-emitted. A statement the model did not change is never passed through
// these functions.

// splitStmt splits a statement's bytes into the indentation before it, its
// content, and the terminator after it (spaces, an optional `;`, an optional
// line break). Indent+body+term is the input again.
func splitStmt(text string) (indent, body, term string) {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	indent, rest := text[:i], text[i:]
	j := len(rest)
	if j > 0 && rest[j-1] == '\n' {
		j--
	}
	if j > 0 && rest[j-1] == '\r' {
		j--
	}
	trim := func() {
		for j > 0 && (rest[j-1] == ' ' || rest[j-1] == '\t') {
			j--
		}
	}
	trim()
	if j > 0 && rest[j-1] == ';' {
		j--
		trim()
	}
	return indent, rest[:j], rest[j:]
}

// docNL is the line break the document uses: CRLF when the source has one,
// else LF.
func docNL(src string) string {
	if strings.Contains(src, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// reserved are words a bare label must not contain: the lexer would read them
// as statements.
var reserved = map[string]bool{
	"end": true, "graph": true, "subgraph": true, "style": true, "class": true, "classDef": true,
	"click": true, "default": true, "linkStyle": true, "direction": true, "flowchart": true,
	"interpolate": true, "href": true, "call": true, "callback": true,
}

// labelSafe reports whether s can sit unquoted inside a bracket or between
// pipes: plain words, digits and a few marks, nothing the lexer treats as
// punctuation.
func labelSafe(s string) bool {
	if s == "" || s != strings.TrimSpace(s) {
		return false
	}
	for i, r := range s {
		ok := unicode.IsLetter(r) || unicode.IsDigit(r)
		if !ok && i > 0 {
			ok = r == ' ' || strings.ContainsRune("_.,:!?+-", r)
		}
		if !ok {
			return false
		}
	}
	if strings.Contains(s, "--") || strings.Contains(s, "::") || strings.Contains(s, "  ") {
		return false
	}
	for _, w := range strings.Fields(s) {
		if reserved[w] {
			return false
		}
	}
	return true
}

// labelSrc is a label as it is written inside a shape's delimiters or between
// edge pipes: bare when that is safe, else quoted (a markdown label in
// backticks), with `"` as the entity `#quot;`.
func labelSrc(t diagram.Text) string {
	if t.Markdown {
		return "\"`" + t.Raw + "`\""
	}
	if labelSafe(t.Raw) {
		return t.Raw
	}
	return `"` + strings.ReplaceAll(t.Raw, `"`, "#quot;") + `"`
}

// classicBrackets are the open and close delimiters of the bracket syntax.
var classicBrackets = map[diagram.Shape][2]string{
	diagram.ShapeRect: {"[", "]"}, diagram.ShapeRound: {"(", ")"}, diagram.ShapeStadium: {"([", "])"},
	diagram.ShapeSubroutine: {"[[", "]]"}, diagram.ShapeCylinder: {"[(", ")]"},
	diagram.ShapeCircle: {"((", "))"}, diagram.ShapeDoubleCircle: {"(((", ")))"},
	diagram.ShapeDiamond: {"{", "}"}, diagram.ShapeHexagon: {"{{", "}}"},
	diagram.ShapeLeanRight: {"[/", "/]"}, diagram.ShapeLeanLeft: {`[\`, `\]`},
	diagram.ShapeTrapezoid: {"[/", `\]`}, diagram.ShapeTrapezoidAlt: {`[\`, "/]"},
	diagram.ShapeAsymmetric: {">", "]"}, diagram.ShapeEllipse: {"(-", "-)"},
}

// shapeNames is the `@{ shape: name }` spelling of each shape, for a shape
// the bracket syntax cannot say.
var shapeNames = map[diagram.Shape]string{
	diagram.ShapeRect: "rect", diagram.ShapeRound: "rounded", diagram.ShapeStadium: "stadium",
	diagram.ShapeSubroutine: "subroutine", diagram.ShapeCylinder: "cyl", diagram.ShapeCircle: "circle",
	diagram.ShapeDoubleCircle: "dbl-circ", diagram.ShapeDiamond: "diam", diagram.ShapeHexagon: "hex",
	diagram.ShapeLeanRight: "lean-r", diagram.ShapeLeanLeft: "lean-l", diagram.ShapeTrapezoid: "trap-b",
	diagram.ShapeTrapezoidAlt: "trap-t", diagram.ShapeAsymmetric: "odd", diagram.ShapeMindBang: "bang",
	diagram.ShapeMindCloud: "cloud", diagram.ShapeFork: "fork", diagram.ShapeChoice: "choice",
	diagram.ShapeNote: "note", diagram.ShapeStateStart: "sm-circ", diagram.ShapeStateEnd: "fr-circ",
	diagram.ShapeC4Person: "person",
}

// linkToken is the arrow of an edge: stroke, length and the two ends. Mermaid
// has one head per end and a double arrow needs the same head at both, so an
// edge with different heads (or a head only at its start) is written with one
// head at its end.
func linkToken(e *diagram.Edge) string {
	n := min(max(e.MinLen, 1), 10)
	start, end := e.FromMarker, e.ToMarker
	if e.Line == diagram.LineInvisible {
		return strings.Repeat("~", n+2)
	}
	if end == diagram.MarkerNone {
		start, end = diagram.MarkerNone, start
	}
	if start != end {
		start = diagram.MarkerNone
	}
	head := func(m diagram.Marker, first bool) string {
		switch m {
		case diagram.MarkerArrow:
			if first {
				return "<"
			}
			return ">"
		case diagram.MarkerCross:
			return "x"
		case diagram.MarkerCircle:
			return "o"
		}
		return ""
	}
	h, s := head(end, false), head(start, true)
	var line string
	switch e.Line {
	case diagram.LineDotted:
		line = "-" + strings.Repeat(".", n) + "-"
	case diagram.LineThick:
		line = strings.Repeat("=", n+1)
		if h == "" {
			line += "="
		}
	default:
		line = strings.Repeat("-", n+1)
		if h == "" {
			line += "-"
		}
	}
	return s + line + h
}

// styleSrc is a declaration list as `prop:value,prop:value`.
func styleSrc(decls []diagram.Decl) string {
	parts := make([]string, len(decls))
	for i, d := range decls {
		parts[i] = d.Prop + ":" + d.Value
	}
	return strings.Join(parts, ",")
}

// dirWord is the direction word of a header or `direction` statement.
func dirWord(d diagram.Direction) string {
	switch d {
	case diagram.DirBT:
		return "BT"
	case diagram.DirLR:
		return "LR"
	case diagram.DirRL:
		return "RL"
	}
	return "TD"
}

// dataValue renders one value of a `@{ ... }` block. A string with a line
// break is written with `\n` escapes: a real line break would turn the block
// into the line-per-key form.
func dataValue(v any) string {
	switch t := v.(type) {
	case string:
		if t != "" && strings.IndexFunc(t, func(r rune) bool {
			return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-')
		}) < 0 {
			return t
		}
		if strings.Contains(t, `"`) {
			return "'" + strings.ReplaceAll(t, "'", "''") + "'"
		}
		return `"` + strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(t) + `"`
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	return "null"
}

// dataSrc renders the text between `@{` and `}` for a changed block.
func dataSrc(doc shapeDoc) string {
	parts := make([]string, len(doc))
	for i, e := range doc {
		parts[i] = e.key + ": " + dataValue(e.val)
	}
	return " " + strings.Join(parts, ", ") + " "
}

// tipSrc is a `click` tooltip or href: a double-quoted string, `"` as an entity.
func quoted(s string) string { return `"` + strings.ReplaceAll(s, `"`, "#quot;") + `"` }
