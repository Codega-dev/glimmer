package glimmer_test

import (
	"errors"
	"go/ast"
	"go/token"
	"strings"
)

// errIgnoreSyntax reports an ignore directive that does not follow
// `conformance:ignore <rule-name> -- <reason>`.
var errIgnoreSyntax = errors.New("ignore directive must read: conformance:ignore <rule-name> -- <reason>")

// conformanceIgnorePrefix starts every ignore directive comment.
const conformanceIgnorePrefix = "conformance:ignore"

// ignoreDirective is one parsed `conformance:ignore <rule-name> -- <reason>`
// comment.
type ignoreDirective struct {
	// Rule is the rule name the directive suppresses.
	Rule string
	// Reason is the non-empty explanation after the `--`.
	Reason string
	// Line is the 1-based line the comment starts on.
	Line int
	// Text is the comment as written, for messages.
	Text string
}

// parseIgnoreDirective parses one comment line. It reports ok=false when the
// text is not an ignore directive at all, and err non-nil when it is one but
// does not follow the syntax `conformance:ignore <rule-name> -- <reason>`.
func parseIgnoreDirective(text string) (d ignoreDirective, ok bool, err error) {
	// The directive may trail code on its line, so parse from the comment.
	idx := strings.Index(text, "// "+conformanceIgnorePrefix)
	if idx < 0 {
		idx = strings.Index(text, "//"+conformanceIgnorePrefix)
	}
	if idx < 0 {
		return ignoreDirective{}, false, nil
	}
	rest := text[idx:]
	rest = strings.TrimPrefix(rest, "//")
	rest = strings.TrimLeft(rest, " \t")
	rest = strings.TrimPrefix(rest, conformanceIgnorePrefix)
	if rest != "" && !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, "\t") {
		return ignoreDirective{}, false, nil
	}
	d.Text = text
	rule, reason, found := strings.Cut(rest, "--")
	d.Rule = strings.TrimSpace(rule)
	d.Reason = strings.TrimSpace(reason)
	if !found || d.Rule == "" || len(strings.Fields(d.Rule)) != 1 || d.Reason == "" {
		return d, true, errIgnoreSyntax
	}
	return d, true, nil
}

// ignoreDirectivesOf returns every ignore directive in f, keyed by the 1-based
// line its comment starts on, plus the syntax errors of malformed ones.
func ignoreDirectivesOf(fset *token.FileSet, f *ast.File) (map[int][]ignoreDirective, []string) {
	out := map[int][]ignoreDirective{}
	var bad []string
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			d, ok, err := parseIgnoreDirective(c.Text)
			if !ok {
				continue
			}
			d.Line = fset.Position(c.Pos()).Line
			if err != nil {
				bad = append(bad, fset.Position(c.Pos()).String()+": "+c.Text)
				continue
			}
			out[d.Line] = append(out[d.Line], d)
		}
	}
	return out, bad
}

// ignoresOnLine reports whether the directives suppress rule for a finding on
// the 1-based line: a directive on that line, or on the line immediately
// above it (the declaration a directive precedes), names it.
func ignoresOnLine(directives map[int][]ignoreDirective, rule string, line int) bool {
	for _, l := range []int{line, line - 1} {
		for _, d := range directives[l] {
			if d.Rule == rule {
				return true
			}
		}
	}
	return false
}
