package predicate

// Refs returns every ref the tree reads — Ref and ValRef alike — each
// once, in first-seen order.
func Refs(n Node) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(Node)
	walk = func(n Node) {
		if n.Ref != "" && !seen[n.Ref] {
			seen[n.Ref] = true
			out = append(out, n.Ref)
		}
		if n.ValRef != "" && !seen[n.ValRef] {
			seen[n.ValRef] = true
			out = append(out, n.ValRef)
		}
		if n.Arg != nil {
			walk(*n.Arg)
		}
		for _, a := range n.Args {
			walk(a)
		}
	}
	walk(n)
	return out
}

// MapRefs returns a copy of the tree with every Ref and ValRef replaced
// by f of it. The input tree is not modified.
func MapRefs(n Node, f func(string) string) Node {
	out := n
	if n.Ref != "" {
		out.Ref = f(n.Ref)
	}
	if n.ValRef != "" {
		out.ValRef = f(n.ValRef)
	}
	if n.Arg != nil {
		c := MapRefs(*n.Arg, f)
		out.Arg = &c
	}
	if len(n.Args) > 0 {
		out.Args = make([]Node, len(n.Args))
		for i, a := range n.Args {
			out.Args[i] = MapRefs(a, f)
		}
	}
	return out
}
