package predicate

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Describe renders a node as plain-words lines for display: one line per
// predicate, nesting shown by indentation. Shared by guard rows, filter
// chips, and validity markers so every surface explains the same rule in
// the same words.
func Describe(n Node) []string {
	var out []string
	describeNode(n, 0, &out)
	return out
}

// DescribeText renders wire text for display: parsed sentences, or the
// raw text when it does not parse. Display contexts must never hide a
// rule they cannot read.
func DescribeText(text string) []string {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil
	}
	n, err := Parse(t, nil)
	if err != nil {
		return []string{t}
	}
	return Describe(n)
}

func describeNode(e Node, depth int, out *[]string) {
	pad := strings.Repeat("  ", depth)
	switch e.Op {
	case OpAnd:
		*out = append(*out, pad+"all of:")
		for _, a := range e.Args {
			describeNode(a, depth+1, out)
		}
	case OpOr:
		*out = append(*out, pad+"any of:")
		for _, a := range e.Args {
			describeNode(a, depth+1, out)
		}
	case OpNot:
		*out = append(*out, pad+"not:")
		if e.Arg != nil {
			describeNode(*e.Arg, depth+1, out)
		}
	default:
		*out = append(*out, pad+describeCompare(e))
	}
}

// describeCompare words one predicate: the ref, the condition, the value
// when the op takes one, and the author's message when present.
func describeCompare(e Node) string {
	cond := condWords[e.Op].Requirement
	if cond == "" {
		cond = "must satisfy " + e.Op
	}
	s := e.Ref + " " + cond
	switch e.Op {
	case OpEmpty, OpNotEmpty:
		// No value to show.
	default:
		if e.ValRef != "" {
			s += " " + e.ValRef
		} else {
			s += " " + valueString(e.Val)
		}
	}
	if e.Msg != "" {
		s += " (" + e.Msg + ")"
	}
	return s
}

// valueString renders a predicate value: quoted strings, bracketed
// lists, plain otherwise. A ref value renders as the referenced ref.
func valueString(v any) string {
	if ref, ok := ValueRef(v); ok {
		return ref
	}
	switch t := v.(type) {
	case nil:
		return "—"
	case string:
		return strconv.Quote(t)
	case json.Number:
		return t.String()
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = valueString(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		// Folded like evaluation, so described values read exactly as
		// they compare.
		return normStr(v)
	}
}
