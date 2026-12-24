package predicate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Version is the envelope prefix of the canonical wire form ("v2:{...}").
// v2 unifies the guard and filter vocabularies with case-insensitive
// comparison.
const Version = "v2"

// VersionRefs is the envelope prefix used when a predicate contains a
// field comparison (ValRef): "v3:{...}".
const VersionRefs = "v3"

// Canonical operator words. Short forms are canonical; the descriptive
// filter words read as aliases (see aliases).
const (
	OpAnd      = "and"
	OpOr       = "or"
	OpNot      = "not"
	OpEmpty    = "empty"
	OpNotEmpty = "not_empty"
	OpEq       = "eq"
	OpNe       = "ne"
	OpIn       = "in"
	OpNotIn    = "not_in"
	OpContains = "contains"
	OpRegex    = "regex"
	OpGt       = "gt"
	OpGte      = "gte"
	OpLt       = "lt"
	OpLte      = "lte"
	OpBefore   = "before"
	OpAfter    = "after"

	// OpStartsWith is new with unification: guards never had it (contains
	// covered the family), filters always did. No stored row uses it yet.
	OpStartsWith = "starts_with"
)

// aliases reads the descriptive filter vocabulary (and any legacy
// spelling) as its canonical operator. Both corpora keep reading.
var aliases = map[string]string{
	"equals":        OpEq,
	"not_equals":    OpNe,
	"greater_than":  OpGt,
	"less_than":     OpLt,
	"is_one_of":     OpIn,
	"is_not_one_of": OpNotIn,
}

// Node is one predicate: combinators (and/or over Args, not over Arg)
// branch; comparisons read Ref against Val. Msg explains a denial.
// Pure data — all fields exported — so every consumer constructs,
// compares, and marshals it directly.
type Node struct {
	Op     string `json:"op"`
	Args   []Node `json:"args,omitempty"`
	Arg    *Node  `json:"arg,omitempty"`
	Ref    string `json:"ref,omitempty"`
	Val    any    `json:"val,omitempty"`
	ValRef string `json:"val_ref,omitempty"`
	Msg    string `json:"msg,omitempty"`
}

// combinators and comparators partition the operator set for validation.
var combinators = map[string]bool{OpAnd: true, OpOr: true, OpNot: true}

var comparators = map[string]bool{
	OpEmpty: true, OpNotEmpty: true,
	OpEq: true, OpNe: true,
	OpIn: true, OpNotIn: true,
	OpContains: true, OpRegex: true, OpStartsWith: true,
	OpGt: true, OpGte: true, OpLt: true, OpLte: true,
	OpBefore: true, OpAfter: true,
}

// canonical maps any accepted spelling to its canonical word: canonical
// words map to themselves, aliases to their target.
func canonical(op string) (string, bool) {
	if combinators[op] || comparators[op] {
		return op, true
	}
	if c, ok := aliases[op]; ok {
		return c, true
	}
	return "", false
}

// Canonicalize resolves any accepted operator spelling — canonical words
// and descriptive aliases alike — to its canonical word. Consumers that
// keep their own vocabulary (FilterOp persistence words) resolve through
// here instead of duplicating the table, so there is exactly one place
// where operator spellings meet.
func Canonicalize(word string) (string, bool) {
	return canonical(word)
}

// GroupOps lists the combinator words for pickers, most-used first.
func GroupOps() []string { return []string{OpAnd, OpOr, OpNot} }

// CompareOps lists the comparison words for pickers, grouped:
// presence, equality, set membership, text, numeric, temporal.
func CompareOps() []string {
	return []string{
		OpNotEmpty, OpEmpty,
		OpEq, OpNe,
		OpIn, OpNotIn,
		OpContains, OpStartsWith, OpRegex,
		OpGt, OpGte, OpLt, OpLte,
		OpBefore, OpAfter,
	}
}

// maxDepth bounds nesting: evaluation recurses, so unbounded input
// must not reach it.
const maxDepth = 32

// Parse reads the wire form ("v2:{...}") into a Node, normalizing aliases to
// canonical words and validating shape. isRefValid checks comparison refs
// when non-nil (nil skips ref validation — the reader's namespace is the
// caller's knowledge, not this package's). Empty text errors; callers treat
// "no predicate" before parsing.
func Parse(text string, isRefValid func(string) bool) (Node, error) {
	n, err := Decode(text)
	if err != nil {
		return n, err
	}
	if err := checkNode(&n, 0, isRefValid); err != nil {
		return Node{}, err
	}
	return n, nil
}

// Decode reads the wire envelope and JSON without validating shape —
// the Eval path, which must stay total over anything a stored row can
// hold (unknown ops deny at evaluation, never at decode). Validation
// belongs to Parse (the write path), never to evaluation.
func Decode(text string) (Node, error) {
	var zero Node
	t := strings.TrimSpace(text)
	var rest string
	v2 := false
	if r, ok := strings.CutPrefix(t, VersionRefs+":"); ok {
		rest = r
	} else if r, ok := strings.CutPrefix(t, Version+":"); ok {
		rest = r
		v2 = true
	} else {
		return zero, fmt.Errorf("predicate must start with %q or %q", Version+":", VersionRefs+":")
	}
	var e Node
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(rest)))
	dec.UseNumber()
	if err := dec.Decode(&e); err != nil {
		return zero, fmt.Errorf("predicate JSON: %w", err)
	}
	if v2 && hasValRef(e) {
		return zero, fmt.Errorf("predicate with val_ref must use %q prefix", VersionRefs+":")
	}
	return e, nil
}

// Canonical renders the node in wire form, for persistence and compare.
func (n Node) Canonical() string {
	raw, err := json.Marshal(n)
	if err != nil {
		return ""
	}
	prefix := Version
	if hasValRef(n) {
		prefix = VersionRefs
	}
	return prefix + ":" + string(raw)
}

// checkNode validates shape: known ops (aliases normalized in place),
// arity, ref presence and validity, depth, compilable regex.
func checkNode(e *Node, depth int, isRefValid func(string) bool) error {
	if depth > maxDepth {
		return fmt.Errorf("predicate too deep")
	}
	c, ok := canonical(e.Op)
	if !ok {
		return fmt.Errorf("unknown op %q", e.Op)
	}
	e.Op = c
	switch {
	case combinators[e.Op]:
		if e.ValRef != "" {
			return fmt.Errorf("%s does not allow val_ref", e.Op)
		}
		if e.Op == OpNot {
			if e.Arg == nil || len(e.Args) != 0 {
				return fmt.Errorf("not takes exactly one arg")
			}
			return checkNode(e.Arg, depth+1, isRefValid)
		}
		if len(e.Args) == 0 {
			return fmt.Errorf("%s needs at least one arg", e.Op)
		}
		for i := range e.Args {
			if err := checkNode(&e.Args[i], depth+1, isRefValid); err != nil {
				return err
			}
		}
		return nil
	case comparators[e.Op]:
		if strings.TrimSpace(e.Ref) == "" {
			return fmt.Errorf("%s needs a ref", e.Op)
		}
		if isRefValid != nil && !isRefValid(e.Ref) {
			return fmt.Errorf("unknown ref %q", e.Ref)
		}
		if e.ValRef != "" {
			switch e.Op {
			case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter:
			default:
				return fmt.Errorf("%s does not allow val_ref", e.Op)
			}
			if e.Val != nil {
				return fmt.Errorf("val_ref and val are mutually exclusive")
			}
			if isRefValid != nil && !isRefValid(e.ValRef) {
				return fmt.Errorf("unknown ref %q", e.ValRef)
			}
		}
		if ref, ok := ValueRef(e.Val); ok {
			switch e.Op {
			case OpIn, OpNotIn, OpRegex, OpEmpty, OpNotEmpty:
				return fmt.Errorf("ref value %q not allowed for %s", ref, e.Op)
			}
			if isRefValid != nil && !isRefValid(ref) {
				return fmt.Errorf("unknown ref %q", ref)
			}
		}
		if e.Op == OpRegex {
			s, _ := e.Val.(string)
			if _, err := regexp.Compile(s); err != nil {
				return fmt.Errorf("regex: %w", err)
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown op %q", e.Op)
	}
}

// hasValRef reports whether any node in the tree carries a ValRef.
func hasValRef(n Node) bool {
	if n.ValRef != "" {
		return true
	}
	if n.Arg != nil && hasValRef(*n.Arg) {
		return true
	}
	for _, a := range n.Args {
		if hasValRef(a) {
			return true
		}
	}
	return false
}
