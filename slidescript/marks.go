package slidescript

import "strings"

// MarkKind says what a stretch of source is, to colour it.
type MarkKind int

// The kinds of a [Mark].
const (
	MarkSeparator MarkKind = iota // a "---" line
	MarkKey                       // a setting's name
	MarkValue                     // a setting's value
	MarkComment                   // a comment among the settings
	MarkHeading                   // a "#" heading, whole
	MarkColumn                    // a "||" line, whole
	MarkFence                     // a ":::" line, up to its attributes
)

// Mark is a stretch of one line of source and what it is.
//
// **invariant:** Span holds no line end.
type Mark struct {
	Span Span
	Kind MarkKind
}

// Marks finds the parts of a source that are SlideScript rather than text, in
// source order. No two overlap and none crosses a line end. It works on any
// source, a deck or not.
func Marks(src string) []Mark {
	var out []Mark
	add := func(start, end int, kind MarkKind) {
		if start < end {
			out = append(out, Mark{Span{start, end}, kind})
		}
	}
	blocks := splitBlocks(src)
	config := map[int]bool{}
	if len(blocks) > 1 {
		config[blocks[1].start] = true
	}
	slides, blank := pair(blocks)
	for _, s := range append(slides, blank...) {
		if s.config != nil {
			config[s.config.start] = true
		}
	}
	for i, b := range blocks {
		if i > 0 {
			end := b.sep + strings.IndexByte(src[b.sep:]+"\n", '\n')
			add(b.sep, b.sep+len(strings.TrimRight(src[b.sep:end], "\r")), MarkSeparator)
		}
		if i > 0 && config[b.start] {
			markConfig(b.lines, add)
		} else {
			markBody(b.lines, add)
		}
	}
	return out
}

func markConfig(lines []line, add func(start, end int, kind MarkKind)) {
	for _, l := range lines {
		text := l.content()
		in := indent(text)
		if strings.HasPrefix(text[in:], "#") {
			add(l.start+in, l.end(), MarkComment)
			continue
		}
		// An indented line goes on with the value above it.
		if colon := strings.IndexByte(text, ':'); in == 0 && colon > 0 {
			add(l.start, l.start+colon+1, MarkKey)
			value := colon + 1 + indent(text[colon+1:])
			add(l.start+value, l.end(), MarkValue)
			continue
		}
		add(l.start+in, l.end(), MarkValue)
	}
}

func markBody(lines []line, add func(start, end int, kind MarkKind)) {
	code := ""
	for _, l := range lines {
		text := l.content()
		trimmed := strings.TrimLeft(text, " ")
		if code != "" {
			if strings.HasPrefix(trimmed, code) {
				code = ""
			}
			continue
		}
		switch {
		case strings.HasPrefix(trimmed, "```"), strings.HasPrefix(trimmed, "~~~"):
			code = trimmed[:3]
		case strings.HasPrefix(text, ":::"):
			head, attrs, _ := strings.Cut(text, " ")
			add(l.start, l.start+len(head), MarkFence)
			at := l.start + len(text) - len(attrs)
			attrFields(attrs, func(_, _ string, start, value, end int) {
				add(at+start, at+value, MarkKey)
				add(at+value, at+end, MarkValue)
			})
		case isColumnMarker(l.text):
			add(l.start, l.end(), MarkColumn)
		case isHeading(trimmed):
			add(l.start, l.end(), MarkHeading)
		}
	}
}

func isHeading(text string) bool {
	rest := strings.TrimLeft(text, "#")
	n := len(text) - len(rest)
	return n >= 1 && n <= 6 && (rest == "" || rest[0] == ' ' || rest[0] == '\t')
}
