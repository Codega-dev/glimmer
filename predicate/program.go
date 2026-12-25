package predicate

import (
	"regexp"
	"time"
)

// Program is a compiled node for repeated matching without allocation.
//
// **invariant:** needles are normalized and numbers/dates parsed at
// Compile, and the result boxed into need/listNeed there — once, off
// the hot path — so Match only ever copies an existing interface value
// into compareValues rather than boxing a fresh one. Match performs no
// allocation, no regex compilation, no date parsing, and no map access
// on the hot path; unknown ops fail closed like Evaluate. A tree with
// no ValRef keeps that zero-allocation guarantee. A field comparison
// (ValRef) resolves its right side at match time and may allocate there
// (for example when parsing a date), so it is not covered by the
// zero-allocation guarantee. A ref-valued leaf (Val = {"ref": ...})
// keeps the same guarantee: Compile stores only the ref string, and
// Match resolves it through the Resolver per call.
type Program struct {
	op       string
	ref      string
	valRef   string
	deny     bool
	loc      *time.Location
	need     any // string (eq/ne/contains/starts_with), float64 (numeric), time.Time (before/after), *regexp.Regexp (regex) — boxed at Compile
	needOK   bool
	listNeed []any  // boxed, normalized needles for in/not_in
	refVal   string // non-empty when Val is a ref value; resolved per Match
	args     []*Program
	arg      *Program
}

// Compile prepares n for repeated matching in UTC.
func Compile(n Node) (*Program, error) {
	return CompileIn(n, time.UTC)
}

// CompileIn prepares n for repeated matching, reading zone-less
// timestamps in loc.
func CompileIn(n Node, loc *time.Location) (*Program, error) {
	if loc == nil {
		loc = time.UTC
	}
	return compileNode(n, loc)
}

func compileNode(n Node, loc *time.Location) (*Program, error) {
	switch n.Op {
	case OpAnd, OpOr:
		p := &Program{op: n.Op, loc: loc}
		for _, a := range n.Args {
			c, err := compileNode(a, loc)
			if err != nil {
				return nil, err
			}
			p.args = append(p.args, c)
		}
		return p, nil
	case OpNot:
		if n.Arg == nil {
			return &Program{op: n.Op, loc: loc}, nil
		}
		c, err := compileNode(*n.Arg, loc)
		if err != nil {
			return nil, err
		}
		return &Program{op: n.Op, arg: c, loc: loc}, nil
	}
	p := &Program{op: n.Op, ref: n.Ref, valRef: n.ValRef, loc: loc, needOK: true}
	if n.ValRef != "" {
		switch n.Op {
		case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter:
			return p, nil
		default:
			// Parse refuses ValRef on any other operator; a hand-built
			// node denies at match, agreeing with Evaluate.
			return &Program{op: n.Op, ref: n.Ref, loc: loc, deny: true}, nil
		}
	}
	if ref, ok := ValueRef(n.Val); ok {
		switch n.Op {
		case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter:
			p.refVal = ref
			return p, nil
		}
	}
	switch n.Op {
	case OpEq, OpNe, OpContains, OpStartsWith:
		p.need = normalizeString(stringOf(n.Val))
	case OpGt, OpGte, OpLt, OpLte:
		f, ok := parseNumber(stringOf(n.Val))
		p.need, p.needOK = f, ok
	case OpIn, OpNotIn:
		for _, c := range toSlice(n.Val) {
			p.listNeed = append(p.listNeed, normalizeString(stringOf(c)))
		}
	case OpRegex:
		s, _ := n.Val.(string)
		rx, err := regexp.Compile(s)
		if err != nil {
			return nil, err
		}
		p.need = rx
	case OpBefore, OpAfter:
		t, ok := parseTimeIn(stringOf(n.Val), loc)
		p.need, p.needOK = t, ok
	case OpEmpty, OpNotEmpty:
	default:
		return &Program{op: n.Op, ref: n.Ref}, nil
	}
	return p, nil
}

// Match reports whether the program holds with no message and no allocation.
func (p *Program) Match(resolve Resolver) bool {
	if p == nil || resolve == nil || p.deny {
		return false
	}
	switch p.op {
	case OpAnd:
		for _, a := range p.args {
			if !a.Match(resolve) {
				return false
			}
		}
		return true
	case OpOr:
		for _, a := range p.args {
			if a.Match(resolve) {
				return true
			}
		}
		return false
	case OpNot:
		if p.arg == nil {
			return false
		}
		return !p.arg.Match(resolve)
	case OpEmpty:
		return isAbsent(resolve(p.ref))
	case OpNotEmpty:
		return !isAbsent(resolve(p.ref))
	case OpIn:
		for _, c := range p.listNeed {
			if ok, _ := compareValues(OpEq, resolve(p.ref), c, p.loc); ok {
				return true
			}
		}
		return false
	case OpNotIn:
		for _, c := range p.listNeed {
			if ok, _ := compareValues(OpEq, resolve(p.ref), c, p.loc); ok {
				return false
			}
		}
		return true
	case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter, OpRegex:
		if p.valRef != "" {
			left := resolve(p.ref)
			right := resolve(p.valRef)
			if isAbsent(left) || isAbsent(right) {
				return false
			}
			ok, _ := compareValues(p.op, left, right, p.loc)
			return ok
		}
		if p.refVal != "" {
			r := resolve(p.refVal)
			if isAbsent(r) {
				return false
			}
			ok, _ := compareValues(p.op, resolve(p.ref), r, p.loc)
			return ok
		}
		if !p.needOK {
			return false
		}
		ok, _ := compareValues(p.op, resolve(p.ref), p.need, p.loc)
		return ok
	}
	return false
}
