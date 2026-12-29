package emojinames

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed emoji.txt
var list string

// Emoji is one emoji: its text and its English name in lower case, as in
// "waving hand".
type Emoji struct {
	Text string
	Name string
}

// Group is one of Unicode's groups, as in "Food & Drink".
type Group struct {
	Name  string
	Emoji []Emoji
}

var parsed = sync.OnceValue(func() []Group { return parse(list) })

// Groups returns the groups in Unicode's order. The list is parsed on the
// first call; the result is shared, so a caller must not change it.
func Groups() []Group { return parsed() }

// parse reads the text cmd/genemoji writes.
func parse(text string) []Group {
	var groups []Group
	for line := range strings.Lines(text) {
		mark, name, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		switch {
		case !ok || mark == "#":
		case mark == "=":
			groups = append(groups, Group{Name: name})
		case len(groups) > 0:
			g := &groups[len(groups)-1]
			g.Emoji = append(g.Emoji, Emoji{Text: mark, Name: name})
		}
	}
	return groups
}
