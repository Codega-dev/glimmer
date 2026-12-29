package slidescript

import (
	"fmt"
	"strings"
)

// Problem is something in a source that does not come out as it was meant.
type Problem struct {
	Span    Span // the line it is on
	Message string
	// Blocks marks a source that is not a deck at all. Any other problem leaves
	// a deck that can be shown.
	Blocks bool
}

// Check finds what is wrong with a source, in source order. It says nothing of
// a deck that has no mistakes.
func Check(src string) []Problem {
	if _, err := Parse(src); err != nil {
		first, _, _ := strings.Cut(src, "\n")
		return []Problem{{
			Span:    Span{0, len(strings.TrimSuffix(first, "\r"))},
			Message: "A deck starts with its settings between two lines of ---: " + reason(err),
			Blocks:  true,
		}}
	}
	var out []Problem
	add := func(l line, format string, args ...any) {
		out = append(out, Problem{Span: Span{l.start, l.end()}, Message: fmt.Sprintf(format, args...)})
	}
	slides, blank := pair(splitBlocks(src))
	for _, s := range blank {
		add(firstLine(*s.config), "This slide has no text, so it is not shown.")
	}
	for _, s := range slides {
		if s.config == nil && !s.bodyTurn && looksLikeConfig(s.body) {
			add(firstLine(s.body), "These settings cannot be read, so they are shown as text: %s", reason(unmarshal(s.body.text(), &SlideConfig{})))
		}
		checkFences(s.body.lines, add)
	}
	sortProblems(out)
	return out
}

func sortProblems(p []Problem) {
	for i := 1; i < len(p); i++ {
		for j := i; j > 0 && p[j].Span.Start < p[j-1].Span.Start; j-- {
			p[j], p[j-1] = p[j-1], p[j]
		}
	}
}

// reason is an error in one line, without the name of the library it is from.
func reason(err error) string {
	text := strings.TrimPrefix(err.Error(), "yaml: ")
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "unmarshal errors:", "")), " ")
}

func firstLine(b block) line {
	for _, l := range b.lines {
		if strings.TrimSpace(l.text) != "" {
			return l
		}
	}
	return line{start: b.start}
}

// slideKeys are the settings a slide has.
var slideKeys = []string{"title", "align", "valign", "background", "speaker", "crop"}

// looksLikeConfig reports whether a block read as text was meant as settings:
// it starts with one of a slide's keys and is not valid YAML.
func looksLikeConfig(b block) bool {
	if unmarshal(b.text(), &SlideConfig{}) == nil {
		return false
	}
	key, _, ok := strings.Cut(strings.TrimSpace(firstLine(b).text), ":")
	if !ok {
		return false
	}
	for _, k := range slideKeys {
		if key == k {
			return true
		}
	}
	return false
}

// checkFences reports the ":::" lines that open nothing or are never closed.
func checkFences(lines []line, add func(line, string, ...any)) {
	fences, _ := scanBody(lines)
	used := map[int]bool{}
	for _, f := range fences {
		used[f.open], used[f.close] = true, true
	}
	for i, l := range lines {
		text := strings.TrimSpace(l.text)
		if used[i] || !strings.HasPrefix(l.text, ":::") {
			continue
		}
		kind, _, _ := strings.Cut(strings.TrimPrefix(text, ":::"), " ")
		switch Kind(kind) {
		case KindNode, KindRegion, KindSpotlight:
			add(l, "This :::%s has no closing ::: line.", kind)
		case "":
			add(l, "This ::: closes nothing.")
		default:
			add(l, "There is no :::%s; a slide has :::node, :::region and :::spotlight.", kind)
		}
	}
}
