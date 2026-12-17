package editors

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

// metaParts is src cut at the front-matter boundary. bom+block+gap+body is src
// minus nothing: the pieces concatenate back to src byte for byte.
type metaParts struct {
	bom, block, gap, body string
	syntax                MetaSyntax
}

// metaBOM is the UTF-8 byte-order mark (EF BB BF) a file may start with.
// Built from a rune, not written as a literal: it is never drawn.
const metaBOM = string(rune(0xFEFF))

// splitFrontMatter is the shared "has front matter" rule. It must agree with
// omni's frontmatter.Split byte for byte on every ---  block, so the two
// never disagree about where front matter ends:
//   - an optional UTF-8 BOM;
//   - the first line is exactly the delimiter (a trailing CR is allowed);
//   - the block ends at the next line that is exactly the delimiter, with or
//     without a final newline;
//   - blank (whitespace-only) lines after the block are the gap.
//
// The +++ (TOML) delimiter is glimmer's addition; omni reads --- only.
// ok is false without a closing delimiter; body is then src minus any BOM.
func splitFrontMatter(src string) (p metaParts, ok bool) {
	if strings.HasPrefix(src, metaBOM) {
		p.bom = metaBOM
		src = src[len(metaBOM):]
	}
	line := func(off int) (string, int) {
		nl := strings.IndexByte(src[off:], '\n')
		if nl < 0 {
			return src[off:], len(src)
		}
		return src[off : off+nl], off + nl + 1
	}
	first, off := line(0)
	delim := strings.TrimRight(first, "\r")
	if len(src) == 0 || (delim != "---" && delim != "+++") {
		p.body = src
		return p, false
	}
	if delim == "+++" {
		p.syntax = MetaTOML
	}
	for off < len(src) {
		l, next := line(off)
		if strings.TrimRight(l, "\r") == delim {
			p.block = src[:next]
			gapEnd := next
			for gapEnd < len(src) {
				gl, gn := line(gapEnd)
				if strings.TrimSpace(gl) != "" {
					break
				}
				gapEnd = gn
			}
			p.gap = src[next:gapEnd]
			p.body = src[gapEnd:]
			return p, true
		}
		off = next
	}
	p.body = src
	return p, false
}

// ParseFrontMatter splits src into its metadata block and the body.
// It returns a nil Meta, and src unchanged (BOM included), when src has no
// complete block.
//
// **invariant:** when meta is non-nil, meta.Block()+body == src.
func ParseFrontMatter(src string) (meta *Meta, body string) {
	p, ok := splitFrontMatter(src)
	if !ok {
		return nil, src
	}
	nl := strings.IndexByte(p.block, '\n')
	open := p.block[:nl+1]
	rest := p.block[nl+1:]
	// The closing line is the last line of the block; it may lack a terminator.
	closeAt := strings.LastIndexByte(strings.TrimSuffix(rest, "\n"), '\n') + 1
	m := &Meta{
		syntax: p.syntax, bom: p.bom, open: open,
		close: rest[closeAt:], gap: p.gap, eol: "\n",
	}
	if strings.HasSuffix(open, "\r\n") {
		m.eol = "\r\n"
	}
	m.install(rest[:closeAt])
	return m, p.body
}

// metaNodeBudget caps the values one block may expand to, so a block of
// nested aliases cannot exhaust memory.
const metaNodeBudget = 1 << 16

// parseYAMLInner reads inner as a YAML mapping and cuts it into segments.
// msg is "" on success. Every segment is whole source lines, and the segment
// raws always concatenate back to inner.
func parseYAMLInner(inner string) (segs []metaSeg, msg string) {
	if hasForeignLineBreak(inner) {
		return nil, "Page settings contain an unsupported line break."
	}
	lines := strings.SplitAfter(inner, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var doc yaml.Node
	dec := yaml.NewDecoder(strings.NewReader(inner))
	switch err := dec.Decode(&doc); {
	case errors.Is(err, io.EOF):
		return triviaSegs(lines), "" // empty or comments only
	case err != nil:
		return nil, yamlErrLine(err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, "Page settings must be a single YAML document."
	}
	root := &doc
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) == 0 {
			return triviaSegs(lines), ""
		}
		root = root.Content[0]
	}
	if root.Kind == yaml.AliasNode {
		root = root.Alias
	}
	if root.Kind != yaml.MappingNode || root.Style&yaml.FlowStyle != 0 {
		return nil, `Page settings must be a list of "key: value" lines.`
	}

	conv := &metaConv{budget: metaNodeBudget}
	type keyed struct {
		key  string
		line int // 0-based index into lines
		val  MetaValue
	}
	var keys []keyed
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Kind != yaml.ScalarNode || k.Value == "" {
			return nil, `Page settings keys must be plain text.`
		}
		if seen[k.Value] {
			return nil, fmt.Sprintf("Duplicate key %q.", k.Value)
		}
		seen[k.Value] = true
		if k.Column != 1 || k.Line < 1 || k.Line > len(lines) ||
			(len(keys) > 0 && k.Line-1 <= keys[len(keys)-1].line) {
			return nil, "Page settings keys must each start a line."
		}
		keys = append(keys, keyed{k.Value, k.Line - 1, conv.value(v, 0)})
	}
	if conv.over {
		return nil, "Page settings are too deeply nested."
	}

	at := 0 // first line not yet in a segment
	for i, k := range keys {
		segs = append(segs, triviaSegs(lines[at:k.line])...)
		limit := len(lines)
		if i+1 < len(keys) {
			limit = keys[i+1].line
		}
		// A value runs to its last line that is neither blank nor a column-0
		// comment; those trail as trivia so removing a key keeps them.
		end := k.line + 1
		for j := k.line + 1; j < limit; j++ {
			if strings.TrimSpace(lines[j]) != "" && !strings.HasPrefix(lines[j], "#") {
				end = j + 1
			}
		}
		segs = append(segs, metaSeg{key: k.key, raw: strings.Join(lines[k.line:end], ""), val: k.val})
		at = end
	}
	segs = append(segs, triviaSegs(lines[at:])...)

	var sum strings.Builder
	for _, s := range segs {
		sum.WriteString(s.raw)
	}
	if sum.String() != inner {
		return nil, "Page settings could not be split into keys."
	}
	return segs, ""
}

// triviaSegs groups lines into runs of blank lines and runs of anything else,
// so appending a key can skip a blank run but stay after a comment.
func triviaSegs(lines []string) []metaSeg {
	var segs []metaSeg
	for i := 0; i < len(lines); {
		blank := strings.TrimSpace(lines[i]) == ""
		j := i
		for j < len(lines) && (strings.TrimSpace(lines[j]) == "") == blank {
			j++
		}
		segs = append(segs, metaSeg{raw: strings.Join(lines[i:j], "")})
		i = j
	}
	return segs
}

func yamlErrLine(err error) string {
	msg, _, _ := strings.Cut(err.Error(), "\n")
	return strings.TrimPrefix(msg, "yaml: ")
}

// metaConv turns yaml.Node trees into MetaValues without reflection into
// caller types; Decode is used only for numbers and bools the library already
// resolved.
type metaConv struct {
	budget int
	over   bool
}

func (c *metaConv) value(n *yaml.Node, depth int) MetaValue {
	c.budget--
	if c.budget < 0 || depth > 64 {
		c.over = true
		return MetaValue{}
	}
	switch n.Kind {
	case yaml.AliasNode:
		if n.Alias == nil {
			return MetaValue{}
		}
		return c.value(n.Alias, depth+1)
	case yaml.SequenceNode:
		v := MetaValue{Kind: MetaList, Items: []MetaValue{}}
		for _, it := range n.Content {
			v.Items = append(v.Items, c.value(it, depth+1))
		}
		return v
	case yaml.MappingNode:
		v := MetaValue{Kind: MetaMap, Pairs: []MetaPair{}}
		for i := 0; i+1 < len(n.Content); i += 2 {
			v.Pairs = append(v.Pairs, MetaPair{Key: n.Content[i].Value, Value: c.value(n.Content[i+1], depth+1)})
		}
		return v
	case yaml.ScalarNode:
		return scalarValue(n)
	}
	return MetaValue{}
}

func scalarValue(n *yaml.Node) MetaValue {
	switch n.ShortTag() {
	case "!!null":
		return MetaValue{}
	case "!!bool":
		var b bool
		if n.Decode(&b) == nil {
			return MetaValue{Kind: MetaBool, Bool: b}
		}
	case "!!int", "!!float":
		var f float64
		if n.Decode(&f) == nil {
			return MetaValue{Kind: MetaNumber, Num: f}
		}
	case "!!timestamp":
		return MetaValue{Kind: MetaDate, Str: n.Value}
	}
	return MetaValue{Kind: MetaString, Str: n.Value}
}

// hasForeignLineBreak reports a break YAML counts as a line but the segment
// cutter does not (a lone CR, NEL, LS or PS), which would put the parser's line
// numbers out of step with ours. Such a block stays raw.
func hasForeignLineBreak(s string) bool {
	for _, r := range s {
		if r == '\u0085' || r == '\u2028' || r == '\u2029' {
			return true
		}
	}
	for i := strings.IndexByte(s, '\r'); i >= 0; {
		if i+1 >= len(s) || s[i+1] != '\n' {
			return true
		}
		j := strings.IndexByte(s[i+1:], '\r')
		if j < 0 {
			break
		}
		i += 1 + j
	}
	return false
}
