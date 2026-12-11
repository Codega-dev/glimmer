package predicate

// AsNone reports whether n is not(or(...)) and returns inner args.
func AsNone(n Node) ([]Node, bool) {
	if n.Op != OpNot || n.Arg == nil {
		return nil, false
	}
	if n.Arg.Op != OpOr {
		return nil, false
	}
	return n.Arg.Args, true
}

// None builds not(or(args...)) for the None combinator.
func None(args []Node) Node {
	inner := Node{Op: OpOr, Args: append([]Node(nil), args...)}
	return Node{Op: OpNot, Arg: &inner}
}

// Flatten returns n leaves when n is a leaf or flat AND of leaves.
func Flatten(n Node) ([]Node, bool) {
	switch n.Op {
	case OpAnd:
		var out []Node
		for _, a := range n.Args {
			if combinators[a.Op] {
				return nil, false
			}
			out = append(out, a)
		}
		return out, true
	default:
		if combinators[n.Op] {
			return nil, false
		}
		return []Node{n}, true
	}
}
