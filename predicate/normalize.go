package predicate

// Normalize flattens redundant same-operator nesting: an And directly
// inside an And (or an Or inside an Or) means what the flat list means,
// so the inner group splices into its parent instead of rendering a
// second, meaningless combinator row. Mixed nesting (Any inside All) and
// the None wrapper keep their structure — flattening those would change
// what the rule matches. Leaves pass through untouched, and empty groups
// are left for the replant paths (delete/drop) that own them.
//
// Fresh child slices throughout: the input may alias a live model.
func Normalize(n Node) Node {
	switch n.Op {
	case OpAnd, OpOr:
		out := make([]Node, 0, len(n.Args))
		for _, a := range n.Args {
			a = Normalize(a)
			if (a.Op == OpAnd || a.Op == OpOr) && a.Op == n.Op {
				out = append(out, a.Args...)
			} else {
				out = append(out, a)
			}
		}
		n.Args = out
		return n
	case OpNot:
		if inner, ok := AsNone(n); ok {
			flat := Normalize(Node{Op: OpOr, Args: inner})
			return None(flat.Args)
		}
		if n.Arg != nil {
			arg := Normalize(*n.Arg)
			n.Arg = &arg
		}
		return n
	default:
		return n
	}
}
