package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The architecture lexer is architecture.langium's token set, in the order
// Langium gives it to Chevrotain, which takes the first token that matches at a
// position (not the longest). That order is part of the meaning:
//
//   - the keywords come first, longest first (`architecture-beta`, `junction`,
//     `service`, `column`, `group`, `align`, `row`, `--`, `in`, `:`, `-`);
//     a keyword that an ID matches at greater length is that ID (`inx`, `row2`),
//     and `--` or `-` that starts a `---` block is that block;
//   - then the terminals in the grammar's order: ARROW_DIRECTION (one of
//     L R T B, so an id that starts with one of them splits there), ARROW_GROUP,
//     ARROW_INTO, ACC_DESCR, ACC_TITLE, TITLE (which takes the spaces before
//     it, and `title` alone, so `titlex` is `title` and `x`), STRING, ID, NEWLINE,
//     WHITESPACE, YAML, DIRECTIVE, SINGLE_LINE_COMMENT, ARCH_ICON, ARCH_TITLE;
//   - what no token matches is an error of one character, which makes the
//     statement it sits in raw.
//
// WHITESPACE, YAML, DIRECTIVE and SINGLE_LINE_COMMENT are hidden: the parser
// never sees them, and the reader keeps the two that can span lines (YAML and
// DIRECTIVE) as comments of the source map.

// Token kinds of the architecture lexer.
const (
	atEOF = iota
	atNewline
	atHeader   // architecture-beta
	atWord     // group service junction in align row column
	atColon    // :
	atDashes   // --
	atDash     // -
	atDir      // L R T B
	atBoundary // {group}
	atInto     // < or >
	atAccDescr
	atAccTitle
	atTitle
	atString
	atID
	atIcon    // (name)
	atBracket // [title]
	atError
)

// atok is a token: its kind, its bytes and where they are in the lexed text.
type atok struct {
	kind       int
	text       string
	start, end int
}

// aspan is a stretch of the lexed text.
type aspan struct{ start, end int }

// archKeywords are the grammar's keywords, longest first.
var archKeywords = []string{"architecture-beta", "junction", "service", "column", "group", "align", "row", "--", "in", ":", "-"}

var (
	archStringRe  = regexp.MustCompile(`^(?:"(?:[^"\\]|\\[^\n\r\x{2028}\x{2029}])*"|'(?:[^'\\]|\\[^\n\r\x{2028}\x{2029}])*')`)
	archBracketRe = regexp.MustCompile(`^\[(?:"(?:[^"\\]|\\[^\n\r\x{2028}\x{2029}])*"|'(?:[^'\\]|\\[^\n\r\x{2028}\x{2029}])*'|[^\[\]\r\n]+)\]`)
	archIconRe    = regexp.MustCompile(`^\([\w:-]+\)`)
)

// archIDLen is the length of the ID token at the start of s, 0 when there is
// none: `[\w]([-\w]*\w)?`.
func archIDLen(s string) int {
	if s == "" || !isWordByte(s[0]) {
		return 0
	}
	j := 1
	for j < len(s) && (isWordByte(s[j]) || s[j] == '-') {
		j++
	}
	for s[j-1] == '-' {
		j--
	}
	return j
}

// archLineCut is where a line value ends: at the first `%%` on the line, else at
// the line's end. from is where the value starts.
func archLineCut(s string, from int) int {
	e := from
	for e < len(s) && s[e] != '\n' && s[e] != '\r' {
		e++
	}
	if k := strings.Index(s[from:e], "%%"); k >= 0 {
		return from + k
	}
	return e
}

func archBlanks(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// archAccDescrLen is the length of an ACC_DESCR token at the start of s:
// `[\t ]*accDescr` and then `[\t ]*:` and a line, or `\s*{` and everything to the
// next `}`.
func archAccDescrLen(s string) int {
	i := archBlanks(s, 0)
	if !strings.HasPrefix(s[i:], "accDescr") {
		return 0
	}
	j := i + len("accDescr")
	if k := archBlanks(s, j); k < len(s) && s[k] == ':' {
		return archLineCut(s, k+1)
	}
	k := j
	for k < len(s) {
		r, n := utf8.DecodeRuneInString(s[k:])
		if !isJSSpace(r) {
			break
		}
		k += n
	}
	if k < len(s) && s[k] == '{' {
		if e := strings.IndexByte(s[k+1:], '}'); e >= 0 {
			return k + 1 + e + 1
		}
	}
	return 0
}

// archAccTitleLen is the length of an ACC_TITLE token at the start of s.
func archAccTitleLen(s string) int {
	i := archBlanks(s, 0)
	if !strings.HasPrefix(s[i:], "accTitle") {
		return 0
	}
	k := archBlanks(s, i+len("accTitle"))
	if k >= len(s) || s[k] != ':' {
		return 0
	}
	return archLineCut(s, k+1)
}

// archTitleLen is the length of a TITLE token at the start of s: `title`, and
// when a space or tab follows it, the rest of the line up to a `%%`.
func archTitleLen(s string) int {
	i := archBlanks(s, 0)
	if !strings.HasPrefix(s[i:], "title") {
		return 0
	}
	j := i + len("title")
	if j < len(s) && (s[j] == ' ' || s[j] == '\t') {
		return archLineCut(s, j+1)
	}
	return j
}

// archDirectiveLen is the length of a DIRECTIVE token at the start of s:
// `[\t ]*%%{`, the shortest run up to a `}%%` that a line break, a space or the
// end of the text follows, and that line break.
func archDirectiveLen(s string) int {
	i := archBlanks(s, 0)
	if !strings.HasPrefix(s[i:], "%%{") {
		return 0
	}
	from := i + 3
	for {
		k := strings.Index(s[from:], "}%%")
		if k < 0 {
			return 0
		}
		after := from + k + 3
		switch {
		case after >= len(s):
			return after
		case s[after] == '\n':
			return after + 1
		case s[after] == '\r' && after+1 < len(s) && s[after+1] == '\n':
			return after + 2
		}
		if r, _ := utf8.DecodeRuneInString(s[after:]); isJSSpace(r) {
			return after
		}
		from = from + k + 1
	}
}

// archYAMLLen is the length of a YAML token at the start of s (pos 0): the
// reader of the pie grammar's identical terminal.
func archYAMLLen(t string, pos int) int {
	p := &pieParser{t: t, pos: pos}
	if end, ok := p.yamlBlock(); ok {
		return end - pos
	}
	return 0
}

// lexArch splits text (the framed text of a diagram) into the tokens the parser
// sees, ending with an atEOF, and lists the YAML and directive blocks the
// grammar hides, which the source map must keep as comments.
func lexArch(t string) (toks []atok, hidden []aspan) {
	add := func(kind, a, n int) {
		toks = append(toks, atok{kind: kind, text: t[a : a+n], start: a, end: a + n})
	}
next:
	for pos := 0; pos < len(t); {
		rest := t[pos:]
		for _, kw := range archKeywords {
			if !strings.HasPrefix(rest, kw) {
				continue
			}
			switch kw {
			case "--", "-":
				if n := archYAMLLen(t, pos); n > len(kw) {
					hidden = append(hidden, aspan{pos, pos + n})
					pos += n
					continue next
				}
			case ":":
			default:
				if n := archIDLen(rest); n > len(kw) {
					add(atID, pos, n)
					pos += n
					continue next
				}
			}
			kind := atWord
			switch kw {
			case "architecture-beta":
				kind = atHeader
			case ":":
				kind = atColon
			case "--":
				kind = atDashes
			case "-":
				kind = atDash
			}
			add(kind, pos, len(kw))
			pos += len(kw)
			continue next
		}
		switch c := rest[0]; {
		case c == 'L' || c == 'R' || c == 'T' || c == 'B':
			add(atDir, pos, 1)
			pos++
			continue
		case strings.HasPrefix(rest, "{group}"):
			add(atBoundary, pos, len("{group}"))
			pos += len("{group}")
			continue
		case c == '<' || c == '>':
			add(atInto, pos, 1)
			pos++
			continue
		}
		if n := archAccDescrLen(rest); n > 0 {
			add(atAccDescr, pos, n)
			pos += n
			continue
		}
		if n := archAccTitleLen(rest); n > 0 {
			add(atAccTitle, pos, n)
			pos += n
			continue
		}
		if n := archTitleLen(rest); n > 0 {
			add(atTitle, pos, n)
			pos += n
			continue
		}
		if m := archStringRe.FindString(rest); m != "" {
			add(atString, pos, len(m))
			pos += len(m)
			continue
		}
		if n := archIDLen(rest); n > 0 {
			add(atID, pos, n)
			pos += n
			continue
		}
		switch {
		case rest[0] == '\n':
			add(atNewline, pos, 1)
			pos++
			continue
		case strings.HasPrefix(rest, "\r\n"):
			add(atNewline, pos, 2)
			pos += 2
			continue
		case rest[0] == ' ' || rest[0] == '\t':
			pos += archBlanks(rest, 0)
			continue
		}
		if n := archYAMLLen(t, pos); n > 0 {
			hidden = append(hidden, aspan{pos, pos + n})
			pos += n
			continue
		}
		if n := archDirectiveLen(rest); n > 0 {
			hidden = append(hidden, aspan{pos, pos + n})
			pos += n
			continue
		}
		if strings.HasPrefix(rest, "%%") {
			pos += archLineEnd(rest)
			continue
		}
		if m := archIconRe.FindString(rest); m != "" {
			add(atIcon, pos, len(m))
			pos += len(m)
			continue
		}
		if m := archBracketRe.FindString(rest); m != "" {
			add(atBracket, pos, len(m))
			pos += len(m)
			continue
		}
		_, n := utf8.DecodeRuneInString(rest)
		add(atError, pos, n)
		pos += n
	}
	toks = append(toks, atok{kind: atEOF, start: len(t), end: len(t)})
	return toks, hidden
}

// archLineEnd is the length of the line at the start of s, its break excluded.
func archLineEnd(s string) int {
	e := 0
	for e < len(s) && s[e] != '\n' && s[e] != '\r' {
		e++
	}
	return e
}
