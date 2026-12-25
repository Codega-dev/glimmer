package predicate

import (
	"encoding/json"
	"strings"
)

// OpLabel returns the terse chip form of an operator word.
func OpLabel(op string) string {
	switch op {
	case OpEq:
		return "is"
	case OpNe:
		return "is not"
	case OpContains:
		return "contains"
	case OpStartsWith:
		return "starts with"
	case OpGt:
		return ">"
	case OpGte:
		return ">="
	case OpLt:
		return "<"
	case OpLte:
		return "<="
	case OpIn:
		return "is any of"
	case OpNotIn:
		return "is none of"
	case OpEmpty:
		return "is not set"
	case OpNotEmpty:
		return "is set"
	case OpBefore:
		return "before"
	case OpAfter:
		return "after"
	case OpRegex:
		return "matches"
	default:
		return op
	}
}

// condWords holds each comparator's wording in both voices: Statement
// ("ref is x") for collapsed rows and chips (Summarize,
// SummarizeWithSchema, DescribeAs(..., VoiceStatement)), Requirement
// ("ref must equal x") for guard rows and validity markers (Describe).
// One map instead of four near-identical literals built fresh per call.
var condWords = map[string]struct {
	Statement   string
	Requirement string
}{
	OpEmpty:      {"is not set", "must be empty"},
	OpNotEmpty:   {"is set", "must be set"},
	OpEq:         {"is", "must equal"},
	OpNe:         {"is not", "must not equal"},
	OpIn:         {"is any of", "must be one of"},
	OpNotIn:      {"is none of", "must be none of"},
	OpContains:   {"contains", "must contain"},
	OpRegex:      {"matches", "must match"},
	OpStartsWith: {"starts with", "must start with"},
	OpGt:         {">", "must be >"},
	OpGte:        {">=", "must be >="},
	OpLt:         {"<", "must be <"},
	OpLte:        {"<=", "must be <="},
	OpBefore:     {"before", "must be before"},
	OpAfter:      {"after", "must be after"},
}

// GroupLabel returns the display word for a combinator.
func GroupLabel(op string) string {
	switch op {
	case OpAnd:
		return "All"
	case OpOr:
		return "Any"
	default:
		return op
	}
}

// Summarize renders a node as a single-line statement sentence for
// collapsed rows and chips: leaves joined by and/or, values unquoted.
func Summarize(n Node) string {
	switch n.Op {
	case OpAnd:
		parts := make([]string, 0, len(n.Args))
		for _, a := range n.Args {
			parts = append(parts, summarizeOne(a))
		}
		return strings.Join(parts, " and ")
	case OpOr:
		parts := make([]string, 0, len(n.Args))
		for _, a := range n.Args {
			parts = append(parts, summarizeOne(a))
		}
		return strings.Join(parts, " or ")
	case OpNot:
		if inner, ok := AsNone(n); ok {
			parts := make([]string, 0, len(inner))
			for _, a := range inner {
				parts = append(parts, summarizeOne(a))
			}
			return "none of " + strings.Join(parts, " or ")
		}
		if n.Arg != nil {
			return "not " + summarizeOne(*n.Arg)
		}
		return "not"
	default:
		return summarizeCompare(n)
	}
}

func summarizeOne(n Node) string {
	if n.Op == OpAnd || n.Op == OpOr || n.Op == OpNot {
		return "(" + Summarize(n) + ")"
	}
	return summarizeCompare(n)
}

func summarizeCompare(e Node) string {
	cond := condWords[e.Op].Statement
	if cond == "" {
		cond = e.Op
	}
	s := e.Ref + " " + cond
	switch e.Op {
	case OpEmpty, OpNotEmpty:
	default:
		if e.ValRef != "" {
			s += " " + e.ValRef
		} else if v := plainVal(e); v != "" {
			s += " " + v
		}
	}
	return s
}

func plainVal(e Node) string {
	switch e.Op {
	case OpIn, OpNotIn:
		parts := make([]string, 0)
		for _, x := range toSlice(e.Val) {
			parts = append(parts, plainStr(x))
		}
		return strings.Join(parts, " or ")
	default:
		return plainStr(e.Val)
	}
}

func plainStr(v any) string {
	if ref, ok := ValueRef(v); ok {
		return ref
	}
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case map[string]any:
		// A driven value (the shape inputs.ValueSource picks write):
		// read as the widget output it names, plus the row column when
		// one is pinned ("Tree1.selectedRow.name").
		widget, _ := t["widget"].(string)
		field, _ := t["field"].(string)
		if strings.TrimSpace(widget) != "" && strings.TrimSpace(field) != "" {
			out := widget + "." + field
			if column, _ := t["column"].(string); strings.TrimSpace(column) != "" {
				out += "." + strings.TrimSpace(column)
			}
			return out
		}
		return normStr(v)
	default:
		return normStr(v)
	}
}

// SummarizeWithSchema renders like Summarize but names fields by their
// schema Label when known, so collapsed rows read as labels, not refs.
func SummarizeWithSchema(n Node, s Schema) string {
	if s == nil {
		return Summarize(n)
	}
	labels := map[string]string{}
	for _, f := range s.Fields() {
		if f.Label != "" {
			labels[f.Ref] = f.Label
		}
	}
	var one func(e Node) string
	var cmp func(e Node) string
	var all func(e Node) string
	cmp = func(e Node) string {
		name := e.Ref
		if l, ok := labels[e.Ref]; ok {
			name = l
		}
		cond := condWords[e.Op].Statement
		if cond == "" {
			cond = e.Op
		}
		out := name + " " + cond
		switch e.Op {
		case OpEmpty, OpNotEmpty:
		default:
			if e.ValRef != "" {
				rv := e.ValRef
				if l, ok := labels[rv]; ok {
					rv = l
				}
				out += " " + rv
			} else if ref, ok := ValueRef(e.Val); ok {
				if l, ok := labels[ref]; ok {
					out += " " + l
				} else {
					out += " " + ref
				}
			} else if v := plainVal(e); v != "" {
				out += " " + v
			}
		}
		return out
	}
	one = func(e Node) string {
		switch e.Op {
		case OpAnd, OpOr, OpNot:
			return "(" + all(e) + ")"
		default:
			return cmp(e)
		}
	}
	all = func(e Node) string {
		switch e.Op {
		case OpAnd, OpOr:
			sep := " and "
			if e.Op == OpOr {
				sep = " or "
			}
			parts := make([]string, 0, len(e.Args))
			for _, a := range e.Args {
				parts = append(parts, one(a))
			}
			return strings.Join(parts, sep)
		case OpNot:
			if inner, ok := AsNone(e); ok {
				parts := make([]string, 0, len(inner))
				for _, a := range inner {
					parts = append(parts, one(a))
				}
				return "none of " + strings.Join(parts, " or ")
			}
			if e.Arg != nil {
				return "not " + one(*e.Arg)
			}
			return "not"
		default:
			return cmp(e)
		}
	}
	return all(n)
}

// Voice selects requirement vs statement wording.
type Voice int

const (
	VoiceRequirement Voice = iota
	VoiceStatement
)

// DescribeAs renders a node like Describe but in the given voice.
func DescribeAs(n Node, v Voice) []string {
	if v == VoiceRequirement {
		return Describe(n)
	}
	var out []string
	describeStatement(n, 0, &out)
	return out
}

func describeStatement(e Node, depth int, out *[]string) {
	pad := strings.Repeat("  ", depth)
	switch e.Op {
	case OpAnd:
		*out = append(*out, pad+"all of:")
		for _, a := range e.Args {
			describeStatement(a, depth+1, out)
		}
	case OpOr:
		*out = append(*out, pad+"any of:")
		for _, a := range e.Args {
			describeStatement(a, depth+1, out)
		}
	case OpNot:
		if inner, ok := AsNone(e); ok {
			*out = append(*out, pad+"none of:")
			for _, a := range inner {
				describeStatement(a, depth+1, out)
			}
			return
		}
		*out = append(*out, pad+"not:")
		if e.Arg != nil {
			describeStatement(*e.Arg, depth+1, out)
		}
	default:
		*out = append(*out, pad+describeStatementCompare(e))
	}
}

func describeStatementCompare(e Node) string {
	cond := condWords[e.Op].Statement
	if cond == "" {
		cond = e.Op
	}
	s := e.Ref + " " + cond
	switch e.Op {
	case OpEmpty, OpNotEmpty:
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
