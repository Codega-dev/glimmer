package core

// Path returns the ancestor chain of w from the outermost widget down to w
// itself (inclusive), following Parent links. It returns nil when w is nil.
// The chain is resolved live from the current parent links, so it reflects
// the tree as it stands at navigation time rather than any baked-in
// ancestry a bookmark may have recorded.
//
// **invariant:** Path(w)[0] has no Parent (it is the outermost ancestor)
// and Path(w)[len-1] is w; consecutive entries satisfy
// Path[i+1].Parent() == Path[i].
func Path(w Widget) []Widget {
	if w == nil {
		return nil
	}
	var rev []Widget
	for cur := w; cur != nil; cur = cur.Parent() {
		rev = append(rev, cur)
	}
	out := make([]Widget, len(rev))
	for i, j := 0, len(rev)-1; j >= 0; i, j = i+1, j-1 {
		out[i] = rev[j]
	}
	return out
}

// RootOf returns the outermost ancestor of w — w itself when it has no
// Parent — or nil when w is nil.
//
// **invariant:** RootOf(w) has no Parent, and is reachable from w by Parent links.
func RootOf(w Widget) Widget {
	if w == nil {
		return nil
	}
	for w.Parent() != nil {
		w = w.Parent()
	}
	return w
}

// PathIDs returns the IDs along Path(w), outermost first. It returns nil
// when w is nil.
func PathIDs(w Widget) []string {
	p := Path(w)
	if p == nil {
		return nil
	}
	ids := make([]string, len(p))
	for i, anc := range p {
		ids[i] = anc.ID()
	}
	return ids
}

// PageOf returns the nearest ancestor of w (or w itself) that isPage
// accepts, walking outward from w. It returns nil when w is nil or no
// ancestor qualifies. Callers pass the predicate that recognises a page
// (for example, the router's host membership test) so core never names a
// consumer's page type.
//
// **invariant:** PageOf returns the ancestor closest to w that satisfies
// isPage — never a farther one while a nearer one qualifies.
func PageOf(w Widget, isPage func(Widget) bool) Widget {
	for cur := w; cur != nil; cur = cur.Parent() {
		if isPage(cur) {
			return cur
		}
	}
	return nil
}

// Revealer is implemented by a container that must change its own state
// for a descendant to be seen: selecting the tab whose page holds the
// child, showing the right stacked page, expanding the section, opening a
// temporary drawer, scrolling the child into the viewport. A container
// that shows every child it holds does not implement it.
//
// Navigation walks Path(w) from the outermost ancestor down and calls
// RevealChild on each ancestor implementing Revealer, passing the next
// widget on the path. Each implementation publishes whatever it already
// publishes for that state change (a tab select fires the tab's own
// signal) — revealing is not a silent path.
//
// **invariant:** RevealChild reports true only when child is (or is inside)
// a descendant this container can show; it never claims a widget from
// another subtree.
type Revealer interface {
	// RevealChild changes this container's state so that child — a widget
	// on the navigation path below this container — becomes visible.
	// It reports whether child belongs to this container's subtree.
	RevealChild(child Widget) bool
}
