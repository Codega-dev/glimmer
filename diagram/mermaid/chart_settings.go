package mermaid

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Chart settings. A pie, xychart or sankey diagram may carry options in its
// front matter (`config:`) or in an init directive (`%%{init: {...}}%%`).
// Mermaid merges the two, the directive winning, and hands the diagram's own
// section to its renderer. The reader copies the options a view can honour
// into the model and ignores the rest; the writer never writes them, because
// the front matter and the directives are kept as written.
//
// The front matter is read with a small subset of YAML (nested mappings of
// scalars and flow mappings, which is all `config:` holds in practice), the
// directive as JSON after the quote swap Mermaid makes (`'` becomes `"`).
// Anything it cannot read is skipped, never an error.

// chartConfig is the merged configuration of f, with a directive's top-level
// `config` key moved to the diagram's own key, as Mermaid's detectInit does.
// typ is the diagram type id (`pie`, `xychart`, `sankey`).
func chartConfig(f *frame, typ string) map[string]any {
	out := map[string]any{}
	if f.hasFrontmatter {
		if cfg, ok := chartYAML(f.frontmatter)["config"].(map[string]any); ok {
			out = cfg
		}
	}
	dir := map[string]any{}
	for _, init := range f.inits {
		inner := strings.TrimSuffix(strings.TrimPrefix(init, "%%{"), "}%%")
		m := chartDirectiveRe.FindStringSubmatch(inner)
		if m == nil {
			continue
		}
		var v any
		if json.Unmarshal([]byte(strings.ReplaceAll(strings.TrimSpace(m[2]), "'", `"`)), &v) != nil {
			continue
		}
		if obj, ok := v.(map[string]any); ok {
			chartMerge(dir, obj)
		}
	}
	if c, ok := dir["config"]; ok {
		delete(dir, "config")
		dir[typ] = c
	}
	chartMerge(out, dir)
	return out
}

// chartDirectiveRe splits the inside of `%%{ ... }%%` into its word and its
// arguments. Only `init` and `initialize` configure a diagram.
var chartDirectiveRe = regexp.MustCompile(`(?s)^\s*(init|initialize)\b\s*:\s*(.*)$`)

// chartMerge copies src into dst, mappings merging and any other value
// replacing, as Mermaid's assignWithDepth does.
func chartMerge(dst, src map[string]any) {
	for k, v := range src {
		if k == "__proto__" || k == "constructor" || k == "prototype" {
			continue
		}
		if sm, ok := v.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				chartMerge(dm, sm)
				continue
			}
			c := map[string]any{}
			chartMerge(c, sm)
			dst[k] = c
			continue
		}
		dst[k] = v
	}
}

func chartMap(m map[string]any, key string) map[string]any {
	v, _ := m[key].(map[string]any)
	return v
}

func chartNum(m map[string]any, key string) *float64 {
	if f, ok := m[key].(float64); ok && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return &f
	}
	return nil
}

func chartBool(m map[string]any, key string) *bool {
	if b, ok := m[key].(bool); ok {
		return &b
	}
	return nil
}

func chartStr(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

// --- the YAML subset ------------------------------------------------------------

// chartYAML reads nested `key: value` mappings. A line more indented than
// the key above it belongs to that key; a `- item` line and anything it
// cannot read is skipped.
func chartYAML(body string) map[string]any {
	type level struct {
		indent int
		m      map[string]any
	}
	root := map[string]any{}
	stack := []level{{-1, root}}
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r", ""), "\n") {
		trim := strings.TrimLeft(line, " ")
		if trim == "" || trim[0] == '#' || strings.HasPrefix(trim, "- ") || trim == "-" {
			continue
		}
		indent := len(line) - len(trim)
		key, rest, ok := chartYAMLKey(trim)
		if !ok {
			continue
		}
		for len(stack) > 1 && indent <= stack[len(stack)-1].indent {
			stack = stack[:len(stack)-1]
		}
		cur := stack[len(stack)-1].m
		rest = strings.TrimSpace(rest)
		if rest == "" || rest[0] == '#' {
			child := map[string]any{}
			cur[key] = child
			stack = append(stack, level{indent, child})
			continue
		}
		cur[key] = chartYAMLValue(rest)
	}
	return root
}

// chartYAMLKey splits `key: rest` (the key bare or quoted).
func chartYAMLKey(line string) (key, rest string, ok bool) {
	if line[0] == '"' || line[0] == '\'' {
		q := line[0]
		for i := 1; i < len(line); i++ {
			if line[i] == '\\' && q == '"' {
				i++
				continue
			}
			if line[i] == q {
				after := strings.TrimLeft(line[i+1:], " ")
				if !strings.HasPrefix(after, ":") {
					return "", "", false
				}
				if q == '"' {
					return unquoteDouble(line[:i+1]), after[1:], true
				}
				return strings.ReplaceAll(line[1:i], "''", "'"), after[1:], true
			}
		}
		return "", "", false
	}
	i := strings.Index(line, ":")
	for i >= 0 && i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '\t' {
		j := strings.Index(line[i+1:], ":")
		if j < 0 {
			i = -1
			break
		}
		i += 1 + j
	}
	if i <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), line[i+1:], true
}

var chartYAMLNum = regexp.MustCompile(`^[-+]?(0|[1-9][0-9]*)(\.[0-9]*)?([eE][-+]?[0-9]+)?$|^[-+]?\.[0-9]+([eE][-+]?[0-9]+)?$`)

// chartYAMLValue reads one value: a quoted string, a flow mapping, a number,
// a boolean, null, or a plain string (up to a ` #` comment).
func chartYAMLValue(v string) any {
	switch {
	case v[0] == '"':
		return unquoteDouble(v)
	case v[0] == '\'':
		end := strings.LastIndexByte(v, '\'')
		if end <= 0 {
			return v[1:]
		}
		return strings.ReplaceAll(v[1:end], "''", "'")
	case v[0] == '{':
		if m, ok := chartYAMLFlow(v); ok {
			return m
		}
		return v
	}
	if i := strings.Index(v, " #"); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	switch v {
	case "true", "True", "TRUE":
		return true
	case "false", "False", "FALSE":
		return false
	case "null", "Null", "NULL", "~":
		return nil
	}
	if chartYAMLNum.MatchString(v) {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return v
}

// chartYAMLFlow reads `{a: 1, b: 'x', c: {d: true}}`.
func chartYAMLFlow(s string) (map[string]any, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return nil, false
	}
	out := map[string]any{}
	body := s[1 : len(s)-1]
	var parts []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
		case c == ',' && depth == 0:
			parts = append(parts, body[start:i])
			start = i + 1
		}
	}
	parts = append(parts, body[start:])
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		key, rest, ok := chartYAMLKey(p)
		if !ok {
			return nil, false
		}
		out[key] = chartYAMLValue(strings.TrimSpace(rest))
	}
	return out, true
}

// --- JavaScript's parseFloat ----------------------------------------------------

// jsFloatPrefix finds the number parseFloat reads at the start of s: leading
// white space is skipped, then an optional sign, `Infinity`, digits with an
// optional fraction and exponent, or a fraction alone. The number is s[from:to];
// ok is false where JavaScript gives NaN.
func jsFloatPrefix(s string) (from, to int, ok bool) {
	from = len(s) - len(strings.TrimLeftFunc(s, func(r rune) bool { return isJSSpace(r) }))
	i := from
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	if strings.HasPrefix(s[i:], "Infinity") {
		return from, i + len("Infinity"), true
	}
	digits := func() int {
		n := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			n++
		}
		return n
	}
	whole := digits()
	frac := 0
	if i < len(s) && s[i] == '.' {
		// `1.` is a number, `.` alone is not.
		j := i
		i++
		frac = digits()
		if whole == 0 && frac == 0 {
			i = j
		}
	}
	if whole == 0 && frac == 0 {
		return from, from, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if digits() == 0 {
			i = j
		}
	}
	return from, i, true
}

// jsParseFloat is JavaScript's parseFloat: the number jsFloatPrefix finds. An
// infinite result is returned as it is; ok is false for NaN.
func jsParseFloat(s string) (f float64, ok bool) {
	from, to, ok := jsFloatPrefix(s)
	if !ok {
		return 0, false
	}
	lit := s[from:to]
	if strings.HasSuffix(lit, "Infinity") {
		if strings.HasPrefix(lit, "-") {
			return math.Inf(-1), true
		}
		return math.Inf(1), true
	}
	v, err := strconv.ParseFloat(lit, 64)
	if err != nil && !math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}
