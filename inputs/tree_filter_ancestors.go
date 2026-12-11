package inputs

import (
	"github.com/ricochet2200/glimmer/predicate"
)

// Ancestor-keeping for hierarchical trees the widget holds in memory.
//
// A filter on a hierarchy keeps every row that matches plus every ancestor
// of a match. Rows kept only as the path to a match are context rows: they
// render exactly like matches (no distinct treatment), and selection, the
// keyboard cursor, row activation and the footer match count treat them as
// any other listed row — except the count itself, which counts matches
// only. The children of a matching row are still filtered: a matching
// folder does not bring in its contents. A flat tree (no row has children)
// behaves exactly as before — no context rows can exist.
//
// The verdicts are computed in one post-order pass per refresh
// (recomputeFilterVerdicts), evaluating the match predicate once per held
// node; flatten then reads the cache and never re-evaluates per row. Row
// state rules (state.selected, state.hovered) need no special case: they
// flow through the same predicate verdicts.
//
// A level the Tree does not hold completely (a source-backed level with
// unfetched pages) cannot know whether an unfetched descendant matches, so
// source-backed trees keep per-level filtering — see the bound-filter
// contract in tree_query.go. This file serves the static engine only.

// filterVerdict is one node's cached filter verdict for a refresh: whether
// the node matches the active rules itself, and whether its held subtree
// (including itself) contains a match.
type filterVerdict struct {
	self bool
	sub  bool
}

// syncStaticFilterState prepares the static engine's filter state for a
// refresh: it drops the reveal override whenever the rule set changed
// (including when the last rule cleared), clears the verdict cache with no
// rules active, and otherwise rebuilds it in one pass. Called from the
// static branch of refresh, so every rule mutation path (funnel, chip bar,
// rule editor, SetQuery, SetFilterLogic) funnels through it.
func (tt *Tree) syncStaticFilterState() {
	key := ""
	if cols := tt.RuleColumns(); len(cols) > 0 {
		rules := make(map[int]predicate.Node, len(cols))
		for _, col := range cols {
			rules[col] = tt.ColumnRule(col)
		}
		key = rulesKey(rules, tt.filterLogic)
	}
	if key != tt.filterRulesKey {
		tt.filterRulesKey = key
		tt.filterCollapsed = nil
	}
	if key == "" {
		tt.filterMatch = nil
		tt.filterMatchCount = 0
		return
	}
	tt.recomputeFilterVerdicts()
}

// recomputeFilterVerdicts evaluates the match predicate once per held node
// in post-order and caches self/sub verdicts for flatten. Iterative, so a
// deep chain costs stack proportional to depth only in the order slice,
// never in call frames. Stale reveal-override entries (nodes no longer
// held) are pruned.
func (tt *Tree) recomputeFilterVerdicts() {
	var order []*TreeNode
	if tt.root != nil {
		stack := []*TreeNode{tt.root}
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if n == nil {
				continue
			}
			order = append(order, n)
			for i := len(n.Children) - 1; i >= 0; i-- {
				if c := n.Children[i]; c != nil {
					stack = append(stack, c)
				}
			}
		}
	}
	verdicts := make(map[*TreeNode]filterVerdict, len(order))
	for i := len(order) - 1; i >= 0; i-- {
		n := order[i]
		self := tt.passesFilters(n)
		sub := self
		if !sub {
			for _, c := range n.Children {
				if c != nil && verdicts[c].sub {
					sub = true
					break
				}
			}
		}
		verdicts[n] = filterVerdict{self: self, sub: sub}
	}
	tt.filterMatch = verdicts
	tt.filterMatchCount = 0
	for n := range tt.filterCollapsed {
		if _, ok := verdicts[n]; !ok {
			delete(tt.filterCollapsed, n)
		}
	}
}

// hasMatchingDescendant reports whether n holds a matching row strictly
// below itself. The verdict cache answers in O(children); flatten visits
// each listed row once, so the walk as a whole stays linear.
func (tt *Tree) hasMatchingDescendant(n *TreeNode) bool {
	if n == nil || tt.filterMatch == nil {
		return false
	}
	for _, c := range n.Children {
		if c != nil && tt.filterMatch[c].sub {
			return true
		}
	}
	return false
}

// filterRevealed reports whether n draws expanded by the filter reveal:
// rules are active, n is collapsed in its own state, the user did not
// collapse it during this filter session, and a match hides below it —
// collapsed or not, its matches would otherwise need one caret click per
// folder. Never writes Expanded; clearing the rules restores the user's
// own state untouched.
func (tt *Tree) filterRevealed(n *TreeNode) bool {
	if n == nil || tt.source != nil || n.Expanded {
		return false
	}
	if tt.filterMatch == nil {
		return false
	}
	if tt.filterCollapsed[n] {
		return false
	}
	return tt.hasMatchingDescendant(n)
}

// isContextRow reports whether n is listed only as the path to a match:
// rules are active and its held subtree matches below without n matching
// itself. Context rows render like matches; only the match count excludes
// them.
func (tt *Tree) isContextRow(n *TreeNode) bool {
	if n == nil || tt.filterMatch == nil {
		return false
	}
	v := tt.filterMatch[n]
	return v.sub && !v.self
}

// FilteredCount reports how many listed rows satisfy the active rules —
// the footer match count. Context rows are listed but excluded. With no
// active rules every listed row satisfies vacuously and it reports the
// visible rows. A source-backed tree reports -1: its match count pages on
// the server (see PageLabel/rootTotal), never in memory.
func (tt *Tree) FilteredCount() int {
	if tt.source != nil {
		return -1
	}
	if tt.filterMatch == nil {
		return len(tt.visible)
	}
	return tt.filterMatchCount
}
