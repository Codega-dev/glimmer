package mermaid

import (
	"errors"
	"strconv"
	"strings"
)

// kv is one key of a `@{ ... }` block in the order written. Values follow
// js-yaml's JSON schema: a string, a float64, a bool, or nil for null.
type kv struct {
	key string
	val any
}

type shapeDoc []kv

const errNotPair = "entry is not key: value"

func (d shapeDoc) get(key string) (any, bool) {
	for _, e := range d {
		if e.key == key {
			return e.val, true
		}
	}
	return nil, false
}

// str returns a key's value as the string JavaScript would print.
func (d shapeDoc) str(key string) string {
	v, ok := d.get(key)
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return ""
}

// parseShapeData reads the text between `@{` and `}` the way flowDb.ts does:
// text with no newline is read as a flow mapping `{ k: v, ... }`, text with
// one as a block mapping, one `key: value` per line. It reads the subset the
// documented keys use (scalars, quoted strings); anything else is an error,
// which makes the statement raw instead of guessing.
func parseShapeData(meta string) (shapeDoc, error) {
	var out shapeDoc
	seen := map[string]bool{}
	add := func(key string, val any) error {
		if seen[key] {
			return errors.New("duplicated mapping key " + key)
		}
		seen[key] = true
		out = append(out, kv{key, val})
		return nil
	}
	if !strings.Contains(meta, "\n") {
		for _, e := range splitFlow(meta) {
			e = strings.TrimSpace(e)
			if e == "" {
				continue
			}
			key, rest, err := splitKey(e)
			if err != nil {
				// In a flow mapping `shape:circle` is one plain scalar: a
				// key with no value, which is valid and says nothing.
				if e[0] != '"' && e[0] != '\'' && err.Error() == errNotPair {
					if err := add(e, nil); err != nil {
						return nil, err
					}
					continue
				}
				return nil, err
			}
			val, err := scalar(strings.TrimSpace(rest))
			if err != nil {
				return nil, err
			}
			if err := add(key, val); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	lines := strings.Split(meta, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		key, rest, err := splitKey(strings.TrimSpace(line))
		if err != nil {
			return nil, err
		}
		rest = strings.TrimSpace(rest)
		if rest != "" && (rest[0] == '|' || rest[0] == '>') && len(rest) <= 2 {
			var block []string
			j := i + 1
			for ; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) != "" && len(lines[j])-len(strings.TrimLeft(lines[j], " ")) <= indent {
					break
				}
				block = append(block, lines[j])
			}
			i = j - 1
			if err := add(key, blockScalar(rest, block)); err != nil {
				return nil, err
			}
			continue
		}
		val, err := scalar(rest)
		if err != nil {
			return nil, err
		}
		if err := add(key, val); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// blockScalar reads a `|` (literal) or `>` (folded) block, indentation
// stripped, with the chomping indicator: clip by default, `-` to strip, `+`
// to keep.
func blockScalar(header string, block []string) string {
	min := -1
	for _, l := range block {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if n := len(l) - len(strings.TrimLeft(l, " ")); min < 0 || n < min {
			min = n
		}
	}
	for i, l := range block {
		if len(l) >= min && min > 0 {
			block[i] = l[min:]
		} else {
			block[i] = strings.TrimLeft(l, " ")
		}
	}
	for len(block) > 0 && block[len(block)-1] == "" && !strings.HasSuffix(header, "+") {
		block = block[:len(block)-1]
	}
	sep := "\n"
	if header[0] == '>' {
		sep = " "
	}
	text := strings.Join(block, sep)
	if len(block) > 0 && !strings.HasSuffix(header, "-") {
		text += "\n"
	}
	return text
}

// splitFlow splits a flow mapping's body on commas outside quotes.
func splitFlow(s string) []string {
	var out []string
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == ',':
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// splitKey splits `key: value` at the first colon that is followed by a space
// or ends the entry; the key may be quoted.
func splitKey(e string) (key, rest string, err error) {
	if e[0] == '"' || e[0] == '\'' {
		end := closingQuote(e)
		if end < 0 {
			return "", "", errors.New("unterminated quoted key")
		}
		k, err := scalar(e[:end+1])
		if err != nil {
			return "", "", err
		}
		after := strings.TrimSpace(e[end+1:])
		if !strings.HasPrefix(after, ":") {
			return "", "", errors.New("missing colon after key")
		}
		ks, _ := k.(string)
		return ks, after[1:], nil
	}
	for i := 0; i < len(e); i++ {
		if e[i] == ':' && (i+1 == len(e) || e[i+1] == ' ' || e[i+1] == '\t') {
			if i == 0 {
				return "", "", errors.New("empty key")
			}
			return strings.TrimSpace(e[:i]), e[i+1:], nil
		}
	}
	return "", "", errors.New(errNotPair)
}

func closingQuote(s string) int {
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == '\\' && q == '"':
			i++
		case s[i] == q:
			if q == '\'' && i+1 < len(s) && s[i+1] == '\'' {
				i++
				continue
			}
			return i
		}
	}
	return -1
}

// scalar reads one value under YAML's JSON schema.
func scalar(v string) (any, error) {
	// An anchor (`&name`) labels the value after it and says nothing itself.
	if strings.HasPrefix(v, "&") {
		_, rest, _ := strings.Cut(v, " ")
		v = strings.TrimSpace(rest)
	}
	switch {
	case v == "" || v == "null":
		return nil, nil
	case v == "true":
		return true, nil
	case v == "false":
		return false, nil
	case v[0] == '"':
		end := closingQuote(v)
		if end < 0 || strings.TrimSpace(v[end+1:]) != "" {
			return nil, errors.New("bad quoted scalar")
		}
		u, err := strconv.Unquote(`"` + strings.ReplaceAll(v[1:end], "\n", `\n`) + `"`)
		if err != nil {
			return v[1:end], nil
		}
		return u, nil
	case v[0] == '\'':
		end := closingQuote(v)
		if end < 0 || strings.TrimSpace(v[end+1:]) != "" {
			return nil, errors.New("bad quoted scalar")
		}
		return strings.ReplaceAll(v[1:end], "''", "'"), nil
	case strings.ContainsAny(v[:1], "[{&*!|>%@`"):
		return nil, errors.New("unsupported YAML value " + v)
	}
	if i := strings.Index(v, " #"); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil && !strings.ContainsAny(v, "_xXnNiI") {
		return f, nil
	}
	return v, nil
}
