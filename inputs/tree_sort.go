package inputs

import (
	"sort"
	"strconv"
	"strings"
)

// toggleSort cycles SortDir for col through asc → desc → asc.
// Selecting a different column resets to asc. Static trees re-sort in
// memory via refresh. A source-backed Tree hands the sort to a
// SortingSource that accepts the column, and otherwise fetches every row
// of each visible level before sorting it in memory (see the bound-filter
// contract in tree_query.go). SortChanged fires either way for hosts that
// mirror the order. A source-backed sort resets to page 1 / scroll top,
// like a new dataset.
func (tt *Tree) toggleSort(col int) {
	if col != tt.SortColumn {
		tt.SortColumn = col
		tt.SortDir = SortAsc
	} else {
		switch tt.SortDir {
		case SortAsc:
			tt.SortDir = SortDesc
		case SortDesc:
			tt.SortDir = SortAsc
		default:
			tt.SortDir = SortAsc
		}
	}
	tt.sortChangedPub.Publish(SortChangedEvent{Column: tt.SortColumn, Dir: tt.SortDir})
	if tt.source != nil {
		tt.resetPageOffset()
	}
	tt.refresh()
	tt.publishQueryChangedIfNeeded()
}

// sortActive reports whether the header sort state names a real column
// with a directional sort. SortNone and out-of-range columns mean
// "insertion order" — refresh leaves siblings untouched.
func (tt *Tree) sortActive() bool {
	return (tt.SortDir == SortAsc || tt.SortDir == SortDesc) &&
		tt.SortColumn >= 0 && tt.SortColumn < len(tt.columns)
}

// compareSortKeys orders two cell values: numbers numerically (including
// numeric strings like "30" vs "9"), bools false-before-true, everything
// else case-insensitively by display text. Returns -1, 0, or 1.
func compareSortKeys(a, b any) int {
	if fa, oka := sortFloat(a); oka {
		if fb, okb := sortFloat(b); okb {
			switch {
			case fa < fb:
				return -1
			case fa > fb:
				return 1
			default:
				return 0
			}
		}
	}
	if sa, oka := a.(string); oka {
		if sb, okb := b.(string); okb {
			la, lb := strings.ToLower(sa), strings.ToLower(sb)
			switch {
			case la < lb:
				return -1
			case la > lb:
				return 1
			default:
				return 0
			}
		}
	}
	if ba, oka := a.(bool); oka {
		if bb, okb := b.(bool); okb {
			switch {
			case !ba && bb:
				return -1
			case ba && !bb:
				return 1
			default:
				return 0
			}
		}
	}
	la := strings.ToLower(cellValueString(a))
	lb := strings.ToLower(cellValueString(b))
	switch {
	case la < lb:
		return -1
	case la > lb:
		return 1
	default:
		return 0
	}
}

// sortFloat extracts a numeric value from ints, floats, and numeric
// strings for sort comparison. Reports false for non-numeric values so
// the caller falls through to string comparison.
func sortFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true
	case int8:
		return float64(t), true
	case int16:
		return float64(t), true
	case int32:
		return float64(t), true
	case int64:
		return float64(t), true
	case uint:
		return float64(t), true
	case uint8:
		return float64(t), true
	case uint16:
		return float64(t), true
	case uint32:
		return float64(t), true
	case uint64:
		return float64(t), true
	case float32:
		return float64(t), true
	case float64:
		return t, true
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// sortKey is the value a row sorts by in column col: the raw cell value,
// except a dropdown cell (Designer.CellDropdownFor answers non-nil), which
// sorts by the text it shows so the order follows what the user reads.
func (tt *Tree) sortKey(node *TreeNode, col int) any {
	if tt.Designer.CellDropdownFor != nil {
		if dd := tt.Designer.CellDropdownFor(node, col); dd != nil {
			return tt.dropdownShownText(dd)
		}
	}
	return tt.CellRawValue(node, col)
}

// sortLess builds the sibling comparator for one sort pass, honouring
// SortDir. Stable-sort friendly: equal keys return false so the original
// insertion order survives. When CellDropdownFor is set the keys are memoised
// per pass, so the host hook runs once per row; no key outlives the pass.
func (tt *Tree) sortLess() func(a, b *TreeNode) bool {
	col := tt.SortColumn
	key := func(n *TreeNode) any { return tt.CellRawValue(n, col) }
	if tt.Designer.CellDropdownFor != nil {
		memo := map[*TreeNode]any{}
		key = func(n *TreeNode) any {
			if k, ok := memo[n]; ok {
				return k
			}
			k := tt.sortKey(n, col)
			memo[n] = k
			return k
		}
	}
	desc := tt.SortDir == SortDesc
	return func(a, b *TreeNode) bool {
		c := compareSortKeys(key(a), key(b))
		if desc {
			return c > 0
		}
		return c < 0
	}
}

// sortStaticKids stable-sorts children by the active sort column (the raw
// value, or the shown text for a dropdown cell; see sortKey) and
// recurses so every hierarchy level reads sorted. No-op unless
// sortActive.
func (tt *Tree) sortStaticKids(children []*TreeNode) {
	if !tt.sortActive() || len(children) < 2 {
		// Still recurse on a single child: its own subtree may need order.
		for _, c := range children {
			if c != nil && len(c.Children) > 0 {
				tt.sortStaticKids(c.Children)
			}
		}
		return
	}
	less := tt.sortLess()
	sort.SliceStable(children, func(i, j int) bool {
		return less(children[i], children[j])
	})
	for _, c := range children {
		if c != nil && len(c.Children) > 0 {
			tt.sortStaticKids(c.Children)
		}
	}
}
