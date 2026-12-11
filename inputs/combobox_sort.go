package inputs

import (
	"sort"
	"strings"
)

// This file holds the ComboBox's display ORDER: the option indices the dropdown
// lists, in the order it lists them. Sorting never touches c.options, so every
// index-addressed part of the widget (Selected, ComboChangeEvent.Index,
// RenderRow, the bound value) keeps talking about the option list as supplied.
// See the SortOptions field for the contract.

// sortedOrder returns idx reordered by label, case-insensitively, with equal
// labels keeping their supplied order.
//
// When GroupBy is set the sort runs WITHIN each group and the groups keep the
// order they first appear in: buildListNodes emits a header whenever the group
// key changes, so an order that scattered a group's options would repeat its
// header down the list rather than sort it.
func (c *ComboBox) sortedOrder(idx []int) []int {
	out := append([]int(nil), idx...)
	group := func(i int) string {
		if c.GroupBy == nil {
			return ""
		}
		return c.GroupBy(i, c.options[i])
	}
	rank := make(map[string]int)
	for _, i := range out {
		g := group(i)
		if _, seen := rank[g]; !seen {
			rank[g] = len(rank)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		ia, ib := out[a], out[b]
		if ra, rb := rank[group(ia)], rank[group(ib)]; ra != rb {
			return ra < rb
		}
		return strings.ToLower(c.options[ia]) < strings.ToLower(c.options[ib])
	})
	return out
}

// displayPos returns the position of option idx within order, or -1 when the
// option isn't shown (filtered out, or no selection at all).
func displayPos(order []int, idx int) int {
	for pos, i := range order {
		if i == idx {
			return pos
		}
	}
	return -1
}
