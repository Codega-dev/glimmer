package slidescript

import (
	"strings"
	"unicode"
)

// A line is one source line without its "\n". The "\r" of a CRLF end stays in
// text, because the column marker test depends on it.
type line struct {
	text  string
	start int
}

// end is the offset after the line's content, before its "\r\n" or "\n".
func (l line) end() int { return l.start + len(strings.TrimSuffix(l.text, "\r")) }

func (l line) content() string { return strings.TrimSuffix(l.text, "\r") }

// A block is the run of lines between two "---" separator lines.
type block struct {
	sep   int // offset of the separator line that opens the block; 0 for the first
	start int
	end   int
	lines []line
}

func (b block) text() string {
	s := make([]string, len(b.lines))
	for i, l := range b.lines {
		s[i] = l.text
	}
	return strings.Join(s, "\n")
}

// splitBlocks splits src on lines that are exactly "---". The result has at
// least one element.
func splitBlocks(src string) []block {
	var blocks []block
	cur := block{}
	off := 0
	closeBlock := func() {
		cur.end = cur.start
		if n := len(cur.lines); n > 0 {
			cur.end = cur.lines[n-1].end()
		}
		blocks = append(blocks, cur)
	}
	for _, text := range strings.Split(src, "\n") {
		if strings.TrimSpace(text) == "---" {
			closeBlock()
			cur = block{sep: off, start: min(off+len(text)+1, len(src))}
		} else {
			cur.lines = append(cur.lines, line{text: text, start: off})
		}
		off += len(text) + 1
	}
	closeBlock()
	return blocks
}

// A rawSlide is the blocks one slide is made of.
type rawSlide struct {
	config *block // nil when the slide has no config block
	body   block
	// bodyTurn marks a slide with no config that sits where a body is expected,
	// right after the deck block: the separator above it closes the deck block.
	bodyTurn bool
}

// walk pairs the blocks after the deck block into slides. A block where a config
// is expected that is not one is a slide with an empty config. A slide whose
// body is blank is dropped.
func walk(blocks []block) []rawSlide {
	slides, _ := pair(blocks)
	return slides
}

// pair is walk together with the slides it dropped although they have a config.
func pair(blocks []block) (slides, blank []rawSlide) {
	if len(blocks) < 2 {
		return nil, nil
	}
	var config *block
	wantConfig := false
	add := func(b block, bodyTurn bool) {
		if strings.TrimSpace(b.text()) != "" {
			slides = append(slides, rawSlide{config: config, body: b, bodyTurn: bodyTurn})
		} else if config != nil {
			blank = append(blank, rawSlide{config: config, body: b})
		}
		config = nil
	}
	for i := 2; i < len(blocks); i++ {
		b := blocks[i]
		switch {
		case !wantConfig:
			add(b, config == nil)
			wantConfig = true
		case isConfig(b.text()):
			config = &b
			wantConfig = false
		default:
			add(b, false)
		}
	}
	return slides, blank
}

// isConfig reports whether a block is a slide config: valid YAML for one, with
// at least one "key: value" line.
func isConfig(text string) bool {
	var cfg SlideConfig
	if unmarshal(text, &cfg) != nil {
		return false
	}
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.Index(l, ":") > 0 {
			return true
		}
	}
	return false
}

// A fence is one ":::kind" block, as indices into a slide body's lines.
type fence struct {
	kind        Kind
	open, close int
	body        []int
}

// scanFences takes the closed fences of one kind out of the lines named by idx
// and returns them with the lines that remain. An unclosed node fence stays in
// the text with what follows it; an unclosed region or spotlight fence keeps
// only its opening line, and the lines after it are dropped.
func scanFences(lines []line, idx []int, kind Kind) (fences []fence, rest []int) {
	for i := 0; i < len(idx); {
		open := idx[i]
		i++
		if !strings.HasPrefix(lines[open].text, ":::"+string(kind)) {
			rest = append(rest, open)
			continue
		}
		var body []int
		closed := false
		for i < len(idx) {
			n := idx[i]
			i++
			if strings.TrimSpace(lines[n].text) == ":::" {
				fences = append(fences, fence{kind: kind, open: open, close: n, body: body})
				closed = true
				break
			}
			body = append(body, n)
		}
		if !closed {
			rest = append(rest, open)
			if kind == KindNode {
				rest = append(rest, body...)
			}
		}
	}
	return fences, rest
}

// scanBody takes every fence out of a slide body, nodes first, then regions,
// then spotlights.
func scanBody(lines []line) (fences []fence, rest []int) {
	rest = make([]int, len(lines))
	for i := range rest {
		rest[i] = i
	}
	for _, kind := range []Kind{KindNode, KindRegion, KindSpotlight} {
		var found []fence
		found, rest = scanFences(lines, rest, kind)
		fences = append(fences, found...)
	}
	return fences, rest
}

// isColumnMarker reports whether a line starts a column.
func isColumnMarker(text string) bool {
	return strings.HasPrefix(text, "|| ") || text == "||"
}

// attrFields splits a fence line's attribute text on white space and calls fn
// for each key=value token with the token's offset in s.
func attrFields(s string, fn func(key, value string, start, valueStart, end int)) {
	for off := 0; off < len(s); {
		rest := strings.TrimLeftFunc(s[off:], unicode.IsSpace)
		off = len(s) - len(rest)
		if rest == "" {
			return
		}
		tok := strings.Fields(rest)[0]
		start := off + strings.Index(rest, tok)
		off = start + len(tok)
		if eq := strings.IndexByte(tok, '='); eq > 0 {
			fn(strings.ToLower(tok[:eq]), tok[eq+1:], start, start+eq+1, off)
		}
	}
}

func parseAttrs(s string) map[string]string {
	out := map[string]string{}
	attrFields(s, func(k, v string, _, _, _ int) { out[k] = v })
	return out
}
