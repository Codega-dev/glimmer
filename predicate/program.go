package predicate

import "regexp"

// Program is a compiled node for repeated matching without allocation.
//
// **invariant:** needles are normalized and numbers/dates parsed at
// Compile, and the result boxed into need/listNeed there — once, off
// the hot path — so Match only ever copies an existing interface value
// into compareValues rather than boxing a fresh one. Match performs no
// allocation, no regex compilation, no date parsing, and no map access
// on the hot path; unknown ops fail closed like Evaluate.
type Program struct {
	op       string
	ref      string
	need     any // string (eq/ne/contains/starts_with), float64 (numeric), time.Time (before/after), *regexp.Regexp (regex) — boxed at Compile
	needOK   bool
	listNeed []any // boxed, normalized needles for in/not_in
	args     []*Program
	arg      *Program
}

// Compile prepares n for repeated matching.
func Compile(n Node) (*Program, error) {
	return compileNode(n)
}

func compileNode(n Node) (*Program, error) {
	switch n.Op {
	case OpAnd, OpOr:
		p := &Program{op: n.Op}
		for _, a := range n.Args {
			c, err := compileNode(a)
			if err != nil {
				return nil, err
			}
			p.args = append(p.args, c)
		}
		return p, nil
	case OpNot:
		if n.Arg == nil {
			return &Program{op: n.Op}, nil
		}
		c, err := compileNode(*n.Arg)
		if err != nil {
			return nil, err
		}
		return &Program{op: n.Op, arg: c}, nil
	}
	p := &Program{op: n.Op, ref: n.Ref, needOK: true}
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
		t, ok := parseTime(stringOf(n.Val))
		p.need, p.needOK = t, ok
	case OpEmpty, OpNotEmpty:
	default:
		return &Program{op: n.Op, ref: n.Ref}, nil
	}
	return p, nil
}

// Match reports whether the program holds with no message and no allocation.
func (p *Program) Match(resolve Resolver) bool {
	if p == nil || resolve == nil {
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
			if ok, _ := compareValues(OpEq, resolve(p.ref), c); ok {
				return true
			}
		}
		return false
	case OpNotIn:
		for _, c := range p.listNeed {
			if ok, _ := compareValues(OpEq, resolve(p.ref), c); ok {
				return false
			}
		}
		return true
	case OpEq, OpNe, OpContains, OpStartsWith, OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter, OpRegex:
		if !p.needOK {
			return false
		}
		ok, _ := compareValues(p.op, resolve(p.ref), p.need)
		return ok
	}
	return false
}
