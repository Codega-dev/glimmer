package predicate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/timefmt"
)

// compareValues is the one comparison core Evaluate and Program.Match
// both call, so a rule answers the same whether it runs ad hoc or
// pre-compiled (docs/kb/field-conditions.md pins the rule). left is the
// resolved value; right is either the predicate's literal Val (Evaluate)
// or whatever Compile already reduced it to (Program): a float64 for a
// parsed number, a time.Time for a parsed date, a *regexp.Regexp for a
// compiled pattern, else a string. An error means the two sides are not
// comparable (not both numbers, not both dates) — the caller turns that
// into its own denial message.
func compareValues(op string, left, right any, loc *time.Location) (bool, error) {
	switch op {
	case OpEq:
		return normalizeString(stringOf(left)) == normalizeString(stringOf(right)), nil
	case OpNe:
		return normalizeString(stringOf(left)) != normalizeString(stringOf(right)), nil
	case OpContains:
		return strings.Contains(normalizeString(stringOf(left)), normalizeString(stringOf(right))), nil
	case OpStartsWith:
		return strings.HasPrefix(normalizeString(stringOf(left)), normalizeString(stringOf(right))), nil
	case OpGt, OpGte, OpLt, OpLte:
		lf, lok := numberOf(left)
		rf, rok := numberOf(right)
		if !lok || !rok {
			return false, fmt.Errorf("not comparable numbers")
		}
		switch op {
		case OpGt:
			return lf > rf, nil
		case OpGte:
			return lf >= rf, nil
		case OpLt:
			return lf < rf, nil
		default:
			return lf <= rf, nil
		}
	case OpBefore, OpAfter:
		lt, lok := timeOf(left, loc)
		rt, rok := timeOf(right, loc)
		if !lok || !rok {
			return false, fmt.Errorf("not comparable dates")
		}
		if op == OpBefore {
			return lt.Before(rt), nil
		}
		return lt.After(rt), nil
	case OpRegex:
		rx, ok := right.(*regexp.Regexp)
		if !ok || rx == nil {
			return false, fmt.Errorf("invalid pattern")
		}
		return rx.MatchString(stringOf(left)), nil
	}
	return false, fmt.Errorf("unknown op %q", op)
}

// stringOf renders a resolved or literal value as the string the
// comparison core reads. A scalar a resolver hands back unconverted (an
// int link count, a bool flag) reads as its fmt form, so "gte 1" holds
// for an int 2. nil and shapes with no leaf text (a list, an object)
// compare as empty rather than guessing at a textual form.
func stringOf(v any) string {
	switch t := v.(type) {
	case nil, []any, map[string]any:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	default:
		return fmt.Sprint(t)
	}
}

// numberOf reads v as a float64: a Program's pre-parsed literal (stored
// as float64 at Compile) passes straight through; anything else goes
// through parseNumber.
func numberOf(v any) (float64, bool) {
	if f, ok := v.(float64); ok {
		return f, true
	}
	return parseNumber(stringOf(v))
}

// timeOf reads v as a time.Time: a Program's pre-parsed literal (stored
// as time.Time at Compile) passes straight through; anything else goes
// through parseTime.
func timeOf(v any, loc *time.Location) (time.Time, bool) {
	if t, ok := v.(time.Time); ok {
		return t, true
	}
	return parseTimeIn(stringOf(v), loc)
}

// normalizeString folds a string to its comparison form: trimmed and
// lowercased.
func normalizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// parseNumber parses s as a float strictly: a numeric prefix followed by
// trailing junk ("12abc") is not a number — strconv.ParseFloat, not
// fmt.Sscanf's looser "%g" reading.
func parseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

// parseTimeIn parses s against the layouts timefmt.ParseTime knows, in
// loc for zone-less forms.
func parseTimeIn(s string, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = time.UTC
	}
	return timefmt.ParseTimeIn(s, loc)
}

// parseTime parses s in UTC.
func parseTime(s string) (time.Time, bool) {
	return parseTimeIn(s, time.UTC)
}
