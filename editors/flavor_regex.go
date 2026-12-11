package editors

import (
	"context"
	"regexp"
	"strconv"
	"strings"
)

// RegexRule is one entry in a RegexFlavor's highlight table. Pattern is
// matched against each line; the first matching rule wins for any given
// run of characters. Kind names map to EditorStyles syntax slots
// (see SyntaxColor).
type RegexRule struct {
	Pattern *regexp.Regexp
	Kind    string
}

// RegexFlavor is a generic, composable flavor that highlights source via a
// list of regex rules. Used to power JSON / config / log viewers without
// hand-rolling per-language tokenizers. Use NewRegexFlavor to construct.
//
// Each line of source is parsed into a single TextRunNode. At paint time
// the highlighter walks the rules and applies a colorKey attr to matched
// substrings via per-rune marker spans inside the run. (Highlighting
// without changing run identity keeps caret math simple.)
//
// **invariant:** name and rules are set at construction and are immutable
// thereafter; structural, when set, runs as an additional validation pass
// after the highlighter.
type RegexFlavor struct {
	BaseFlavor
	name        string
	rules       []RegexRule
	mode        FlavorMode
	wrap        bool
	gutter      bool
	structural  Validator // optional structural pass (e.g. JSON parser)
	displayName string
}

// NewRegexFlavor returns a regex-based flavor with the given name and
// rules. mode controls proportional vs monospace; passing wrap=false is
// the right call for code-shaped formats (JSON, config) so long lines
// don't soft-wrap.
func NewRegexFlavor(name string, rules []RegexRule, mode FlavorMode, wrap bool) *RegexFlavor {
	return &RegexFlavor{
		name:  name,
		rules: rules,
		mode:  mode,
		wrap:  wrap,
	}
}

// WithGutter turns on the line-number gutter for this flavor. Returns the
// flavor for chaining.
func (f *RegexFlavor) WithGutter() *RegexFlavor {
	f.gutter = true
	return f
}

// WithStructuralValidator attaches a Validator that runs alongside any
// regex-only checks, e.g. to surface real parser errors (mismatched
// braces, trailing commas) in addition to syntax coloring.
func (f *RegexFlavor) WithStructuralValidator(v Validator) *RegexFlavor {
	f.structural = v
	return f
}

func (f *RegexFlavor) Name() string     { return f.name }
func (f *RegexFlavor) Mode() FlavorMode { return f.mode }
func (f *RegexFlavor) HasGutter() bool  { return f.gutter }
func (f *RegexFlavor) GutterText(line int) string {
	if !f.gutter {
		return ""
	}
	return strconv.Itoa(line + 1)
}
func (f *RegexFlavor) SoftWrap() bool { return f.wrap }

func (f *RegexFlavor) Parse(src string) Node {
	doc := NewDocNode()
	if src == "" {
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(""))
		doc.AppendChild(para)
		return finishParse(doc)
	}
	for _, line := range strings.Split(src, "\n") {
		para := NewParagraphNode()
		// One TextRunNode per line. Highlighting is conveyed via a
		// "spans" attr on the leaf — paint code reads this and renders
		// each span with its kind's color. The leaf's Text() remains
		// the raw line so caret math stays simple.
		leaf := NewTextRunNode(line)
		leaf.SetAttr("spans", f.scanLine(line))
		para.AppendChild(leaf)
		doc.AppendChild(para)
	}
	return finishParse(doc)
}

func (f *RegexFlavor) Serialize(root Node) string {
	if root == nil {
		return ""
	}
	var b strings.Builder
	for i, ch := range root.Children() {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, leaf := range LeavesInOrder(ch) {
			b.WriteString(leaf.Text())
		}
	}
	return b.String()
}

func (f *RegexFlavor) Validate(ctx context.Context, root Node) []Diagnostic {
	if f.structural == nil {
		return nil
	}
	return f.structural(ctx, root)
}

// scanLine applies every rule's regex to s and returns the merged set of
// highlight spans, sorted by start. Overlapping matches are won by the
// rule that comes first in the rule list.
func (f *RegexFlavor) scanLine(s string) []HighlightSpan {
	if len(f.rules) == 0 || s == "" {
		return nil
	}
	runes := []rune(s)
	covered := make([]bool, len(runes))
	var out []HighlightSpan
	for _, rule := range f.rules {
		if rule.Pattern == nil {
			continue
		}
		// regexp works on bytes; map matches to rune offsets.
		for _, m := range rule.Pattern.FindAllStringIndex(s, -1) {
			start, end := byteToRune(s, m[0]), byteToRune(s, m[1])
			if start < 0 || end < 0 || start >= end {
				continue
			}
			// Skip if any rune is already covered by a higher-priority rule.
			conflict := false
			for i := start; i < end && i < len(covered); i++ {
				if covered[i] {
					conflict = true
					break
				}
			}
			if conflict {
				continue
			}
			for i := start; i < end && i < len(covered); i++ {
				covered[i] = true
			}
			out = append(out, HighlightSpan{Start: start, End: end, Kind: rule.Kind})
		}
	}
	return out
}

// byteToRune converts a byte offset into s to a rune offset. Returns -1 on
// out-of-range.
func byteToRune(s string, byteOff int) int {
	if byteOff < 0 || byteOff > len(s) {
		return -1
	}
	count := 0
	for i := range s {
		if i >= byteOff {
			return count
		}
		count++
	}
	return count
}
