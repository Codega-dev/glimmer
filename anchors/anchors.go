package anchors

import (
	"strconv"
	"strings"
	"unicode"
)

// Slug is the anchor of a heading with this visible text, before a repeated one
// is numbered: lower case, letters and digits of any script, "-" and "_" kept,
// each space a "-", and everything else (punctuation, emoji, tabs) dropped.
// Nothing trims what is left, so "🤝 Welcome" is "-welcome".
//
// **Ensures:** Slug(Slug(s)) == Slug(s), so a fragment may be passed through it
// as well. "" is a text with nothing to name it by, such as a lone emoji.
func Slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Namer gives the headings of one document their anchors, in order. The zero
// value is ready to use.
//
// **invariant:** used holds every anchor given so far, and nothing else.
type Namer struct {
	used map[string]int // anchor given -> headings numbered from it
}

// Name is the anchor of the next heading: its Slug, and for one that is taken
// already the first free of "-1", "-2" and so on after it.
//
// **Ensures:** no two headings get the same anchor. A heading whose Slug is ""
// has none, and gets "".
func (n *Namer) Name(text string) string {
	slug := Slug(text)
	if slug == "" {
		return ""
	}
	if n.used == nil {
		n.used = map[string]int{}
	}
	name := slug
	for {
		if _, taken := n.used[name]; !taken {
			break
		}
		n.used[slug]++
		name = slug + "-" + strconv.Itoa(n.used[slug])
	}
	n.used[name] = 0
	return name
}
