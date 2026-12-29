package editors

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/util"
)

// How a run's text stands in markdown source.
//
// A text run holds what the reader sees. What markdown needs a spelling for,
// a backslash escape (`\-`) or a character reference (`&nbsp;`), is a run of
// its own with the character as its text and the spelling in the spelledAttr
// attr, so that a save writes it back as it was. All other text is literal:
// the writer escapes in it whatever would be read as markup.

// spelledAttr is the attr that holds a run's source spelling.
const spelledAttr = "spelled"

// spelling is one piece of inline source: shown is what it stands for, and
// source is its spelling, "" for literal text.
type spelling struct{ shown, source string }

// readSpellings splits the source of an inline text segment into its literal
// text, its escapes and its character references.
func readSpellings(src string) []spelling { return splitSpellings(src, true) }

// splitSpellings is readSpellings, or without escapes only its references.
func splitSpellings(src string, escapes bool) []spelling {
	var out []spelling
	from := 0
	put := func(at, n int, shown string) {
		if at > from {
			out = append(out, spelling{shown: src[from:at]})
		}
		out = append(out, spelling{shown: shown, source: src[at : at+n]})
		from = at + n
	}
	for i := 0; i < len(src); i++ {
		switch {
		case escapes && src[i] == '\\' && i+1 < len(src) && isASCIIPunctuation(src[i+1]):
			put(i, 2, src[i+1:i+2])
			i++
		case src[i] == '&':
			if shown, n := characterReference(src[i:]); n > 0 {
				put(i, n, shown)
				i += n - 1
			}
		}
	}
	if from < len(src) {
		out = append(out, spelling{shown: src[from:]})
	}
	return out
}

// longestReference is more than any character reference takes. Without it, a text of
// ampersands is looked through to its end for each.
const longestReference = 64

// characterReference reads the character reference s starts with: what stands
// for it on screen, and its length, 0 when there is none. A reference to
// something with no shape of its own (a line feed, a soft hyphen, a joiner)
// shows as its spelling, or nobody could see that it is there.
func characterReference(s string) (shown string, n int) {
	end := strings.IndexByte(s[:min(len(s), longestReference)], ';')
	if end < 2 || s[0] != '&' {
		return "", 0
	}
	ref := s[:end+1]
	got := string(util.ResolveEntityNames(util.ResolveNumericReferences([]byte(ref))))
	if got == ref {
		return "", 0
	}
	for _, r := range got {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || string(r) == embedReplacementChar {
			return ref, len(ref)
		}
	}
	return got, len(ref)
}

// appendText appends the runs of an inline text segment to para.
func appendText(para *ParagraphNode, src string, marks markSet) {
	appendPieces(para, readSpellings(src), marks)
}

// appendAutolinkText is appendText for the label of an autolink, where a
// backslash is no escape.
func appendAutolinkText(para *ParagraphNode, label string, marks markSet) {
	appendPieces(para, splitSpellings(label, false), marks)
}

func appendPieces(para *ParagraphNode, pieces []spelling, marks markSet) {
	if len(pieces) == 0 {
		pieces = []spelling{{}}
	}
	for _, p := range pieces {
		run := runWithMarks(p.shown, marks)
		if p.source != "" {
			run.SetAttr(spelledAttr, p.source)
		}
		para.AppendChild(run)
	}
}

// spelledPieces is a run's text as literal text and spellings. Text typed or
// pasted into a spelled run is literal beside it.
func spelledPieces(run Node) []spelling {
	text := run.Text()
	source, _ := run.Attr(spelledAttr).(string)
	if source == "" {
		return []spelling{{shown: text}}
	}
	read := readSpellings(source)
	if len(read) != 1 || read[0].source == "" || read[0].shown == "" {
		return []spelling{{shown: text}}
	}
	var out []spelling
	for i, literal := range strings.Split(text, read[0].shown) {
		if i > 0 {
			out = append(out, read[0])
		}
		if literal != "" {
			out = append(out, spelling{shown: literal})
		}
	}
	return out
}

// sourceLeaves is a block's leaves with the text of each run as its markdown
// source spells it, except that nothing literal is escaped yet that is only
// markup in some places (see escapeInlineText). Adjacent runs that look the
// same become one, because what a character means depends on the next one.
func sourceLeaves(children []Node) []Node {
	out := make([]Node, 0, len(children))
	for i := 0; i < len(children); i++ {
		run, ok := children[i].(*TextRunNode)
		if !ok || run.Text() == "" || isCodeRun(run) {
			out = append(out, children[i])
			continue
		}
		pieces := spelledPieces(run)
		j := i + 1
		for ; j < len(children); j++ {
			next, ok := children[j].(*TextRunNode)
			if !ok || !mergeableTextRuns(run, next) {
				break
			}
			for _, p := range spelledPieces(next) {
				if last := &pieces[len(pieces)-1]; p.source == "" && last.source == "" {
					last.shown += p.shown
				} else {
					pieces = append(pieces, p)
				}
			}
		}
		// What comes behind: markup, which starts with punctuation, or nothing.
		markup := leafMarks(run) != 0
		if u, _ := run.Attr("linkURL").(string); u != "" {
			markup = true
		}
		for _, l := range children[j:] {
			markup = markup || !isTextRun(l) || l.Text() != ""
		}
		var b strings.Builder
		for k, p := range pieces {
			if p.source != "" {
				b.WriteString(p.source)
				continue
			}
			b.WriteString(literalSource(p.shown, markup || k+1 < len(pieces)))
		}
		merged := run.CloneFresh()
		merged.SetText(b.String())
		out = append(out, merged)
		i = j - 1
	}
	return out
}

// literalSource writes text so that no backslash or ampersand in it makes an
// escape, a line break or a character reference: "\-" is `\\-` and "&amp;" is
// `\&amp;`. markup says that markup follows the text.
func literalSource(text string, markup bool) string {
	if !strings.ContainsAny(text, `\&`) {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\\':
			next, _ := utf8.DecodeRuneInString(text[i+1:])
			if i+1 == len(text) && markup || i+1 < len(text) && (isASCIIPunct(next) || next == '\n') {
				b.WriteByte('\\')
			}
		case '&':
			if _, n := characterReference(text[i:]); n > 0 {
				b.WriteByte('\\')
			}
		}
		b.WriteByte(text[i])
	}
	return b.String()
}
