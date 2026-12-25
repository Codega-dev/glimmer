package predicate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Resolver answers one ref with its current value. Refs are opaque
// strings — ticket/data/actor/history/links on the server, column or
// record keys in UI — so resolution stays with the caller. A nil value
// means absent, exactly like a missing key.
type Resolver func(ref string) any

// Evaluate runs n against resolve. Matching folds case and trims
// surrounding whitespace on both sides — the same comparison a compiled
// Program runs (docs/kb/field-conditions.md), so a rule answers the same
// whether it runs ad hoc or pre-compiled. Regex is the exception: its
// pattern carries its own case semantics ((?i)), and the subject is
// matched exactly. Unknown operators deny: fail-closed, the server
// semantic. Paint callers treat deny as no-match.
//
// The returned message is the node's own wording only; product-level
// fallbacks ("blocked the transition") stay with the caller, which
// owns the user-facing vocabulary.
func Evaluate(n Node, resolve Resolver) (bool, string) {
	return EvaluateIn(n, resolve, time.UTC)
}

// EvaluateIn runs n against resolve, reading zone-less timestamps in loc.
func EvaluateIn(n Node, resolve Resolver, loc *time.Location) (bool, string) {
	if loc == nil {
		loc = time.UTC
	}
	if resolve == nil {
		return false, "no resolver"
	}
	return evalNode(n, resolve, loc)
}

func evalNode(e Node, resolve Resolver, loc *time.Location) (bool, string) {
	switch e.Op {
	case OpAnd:
		for _, a := range e.Args {
			ok, _ := evalNode(a, resolve, loc)
			if !ok {
				return false, firstMsg(a, resolve, loc)
			}
		}
		return true, ""
	case OpOr:
		var msgs []string
		for _, a := range e.Args {
			ok, m := evalNode(a, resolve, loc)
			if ok {
				return true, ""
			}
			if m == "" {
				m = firstMsg(a, resolve, loc)
			}
			if m != "" {
				msgs = append(msgs, m)
			}
		}
		if e.Msg != "" {
			return false, e.Msg
		}
		if len(msgs) > 0 {
			return false, strings.Join(msgs, "; ")
		}
		return false, "none of the alternatives held"
	case OpNot:
		if e.Arg == nil {
			return false, msgOr(e.Msg, "negated condition missing")
		}
		ok, _ := evalNode(*e.Arg, resolve, loc)
		if ok {
			return false, msgOr(e.Msg, "negated condition held")
		}
		return true, ""
	default:
		return evalCompare(e, resolve, loc)
	}
}

func firstMsg(e Node, resolve Resolver, loc *time.Location) string {
	_, msg := evalNode(e, resolve, loc)
	if msg != "" {
		return msg
	}
	if e.Msg != "" {
		return e.Msg
	}
	return "predicate blocked"
}

func msgOr(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

func evalCompare(e Node, resolve Resolver, loc *time.Location) (bool, string) {
	v := resolve(e.Ref)
	msg := e.Msg
	fail := func(defaultMsg string) (bool, string) {
		return false, msgOr(msg, defaultMsg)
	}
	if e.ValRef != "" {
		rv := resolve(e.ValRef)
		if isAbsent(v) || isAbsent(rv) {
			return false, msgOr(msg, fmt.Sprintf("%s and %s are not both set", e.Ref, e.ValRef))
		}
		switch e.Op {
		case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter:
			ok, err := compareValues(e.Op, v, rv, loc)
			if err != nil {
				return fail(fmt.Sprintf("%s and %s are not comparable", e.Ref, e.ValRef))
			}
			if !ok {
				return fail(fmt.Sprintf("%s must %s %s", e.Ref, e.Op, e.ValRef))
			}
			return true, ""
		}
		return false, "unknown op " + e.Op
	}
	if ref, ok := ValueRef(e.Val); ok {
		switch e.Op {
		case OpEq, OpNe, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter, OpContains, OpStartsWith:
			r := resolve(ref)
			if isAbsent(r) {
				return fail(fmt.Sprintf("%s must be %s %v", e.Ref, e.Op, e.Val))
			}
			e.Val = r
		}
	}
	switch e.Op {
	case OpEmpty:
		return isAbsent(v), ""
	case OpNotEmpty:
		if isAbsent(v) {
			return fail(fmt.Sprintf("%s must be set", e.Ref))
		}
		return true, ""
	case OpEq:
		if ok, _ := compareValues(OpEq, v, e.Val, loc); !ok {
			return fail(fmt.Sprintf("%s must equal %v", e.Ref, e.Val))
		}
		return true, ""
	case OpNe:
		if ok, _ := compareValues(OpNe, v, e.Val, loc); !ok {
			return fail(fmt.Sprintf("%s must not equal %v", e.Ref, e.Val))
		}
		return true, ""
	case OpIn:
		for _, c := range toSlice(e.Val) {
			if ok, _ := compareValues(OpEq, v, c, loc); ok {
				return true, ""
			}
		}
		return fail(fmt.Sprintf("%s must be one of %v", e.Ref, e.Val))
	case OpNotIn:
		for _, c := range toSlice(e.Val) {
			if ok, _ := compareValues(OpEq, v, c, loc); ok {
				return fail(fmt.Sprintf("%s must not be %v", e.Ref, c))
			}
		}
		return true, ""
	case OpContains:
		if ok, _ := compareValues(OpContains, v, e.Val, loc); !ok {
			return fail(fmt.Sprintf("%s must contain %v", e.Ref, e.Val))
		}
		return true, ""
	case OpStartsWith:
		if ok, _ := compareValues(OpStartsWith, v, e.Val, loc); !ok {
			return fail(fmt.Sprintf("%s must start with %v", e.Ref, e.Val))
		}
		return true, ""
	case OpRegex:
		// Exact: patterns carry their own case semantics ((?i)).
		// Folding the subject but not the pattern would lie.
		s, _ := e.Val.(string)
		rx, err := regexp.Compile(s)
		if err != nil {
			return fail(fmt.Sprintf("%s has an invalid pattern %s", e.Ref, s))
		}
		if ok, _ := compareValues(OpRegex, v, rx, loc); !ok {
			return fail(fmt.Sprintf("%s must match %s", e.Ref, s))
		}
		return true, ""
	case OpGt, OpGte, OpLt, OpLte:
		ok, err := compareValues(e.Op, v, e.Val, loc)
		if err != nil {
			return fail(fmt.Sprintf("%s and %v are not comparable numbers", e.Ref, e.Val))
		}
		if !ok {
			return fail(fmt.Sprintf("%s must be %s %v", e.Ref, e.Op, e.Val))
		}
		return true, ""
	case OpBefore, OpAfter:
		ok, err := compareValues(e.Op, v, e.Val, loc)
		if err != nil {
			return fail(fmt.Sprintf("%s and %v are not comparable dates", e.Ref, e.Val))
		}
		if !ok {
			return fail(fmt.Sprintf("%s must be %s %v", e.Ref, e.Op, e.Val))
		}
		return true, ""
	}
	return false, "unknown op " + e.Op
}

func isAbsent(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case []string:
		return len(t) == 0
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}

// normStr folds a value to lowercase for display and formatting
// (Describe, Summarize, expression rendering); comparisons go through
// normalizeString in compare.go instead, which also trims.
func normStr(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.ToLower(t)
	case json.Number:
		return strings.ToLower(t.String())
	default:
		return strings.ToLower(fmt.Sprint(v))
	}
}

func toSlice(v any) []any {
	switch t := v.(type) {
	case []any:
		return t
	case []string:
		out := make([]any, len(t))
		for i, s := range t {
			out[i] = s
		}
		return out
	default:
		return []any{v}
	}
}
