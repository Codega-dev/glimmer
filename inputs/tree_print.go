package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// ExpandForPrint implements core.PrintExpander: the tree drops into its
// full-content print form — every absorbed (scrolling/clipping) axis goes
// OverflowVisible, fixed viewport pins on those axes are lifted so Measure
// reports the whole row extent, and the tree's own scroll offsets reset to
// the top. Layout then positions every row and Draw paints them unclipped
// with no scrollbars (updateScrollMetrics hides the bars when nothing
// overflows).
//
// Only axes the tree itself absorbs are touched: an OverflowVisible axis
// keeps its caller-driven ScrollY/ScrollX. The returned restore reinstates
// overflow modes, size hints, and all scroll offsets, and is idempotent.
// Children and row state are never mutated.
func (tt *Tree) ExpandForPrint() (restore func()) {
	ox, oy := tt.OverflowX, tt.OverflowY
	hints := tt.Base().Hints
	offX, offY := tt.scroll.OffsetX, tt.scroll.OffsetY
	sy, sx := tt.ScrollY, tt.ScrollX

	if tt.EffectiveOverflowX().absorbs() {
		tt.OverflowX = OverflowVisible
		tt.Base().Hints.Min.W, tt.Base().Hints.Max.W = 0, 0
		tt.scroll.OffsetX = 0
		tt.ScrollX = 0
	}
	if tt.EffectiveOverflowY().absorbs() {
		tt.OverflowY = OverflowVisible
		tt.Base().Hints.Min.H, tt.Base().Hints.Max.H = 0, 0
		tt.scroll.OffsetY = 0
		tt.ScrollY = 0
	}
	tt.Repaint()

	restored := false
	return func() {
		if restored {
			return
		}
		restored = true
		tt.OverflowX, tt.OverflowY = ox, oy
		tt.Base().Hints = hints
		tt.scroll.OffsetX, tt.scroll.OffsetY = offX, offY
		tt.ScrollY, tt.ScrollX = sy, sx
		tt.Repaint()
	}
}

// compile-time assertion that Tree satisfies the print expander contract
// (the interface lives in core, so no new import is needed here).
var _ core.PrintExpander = (*Tree)(nil)

// SplitPrint implements the print Splitter contract for row lists: a long
// table divides at a row boundary so the head fits availW x availH, with
// the header strip repeated on the tail. The split point is estimated from
// the row-Y prefix sums and then verified with the head's own Measure at
// availW, shrinking until it fits — correct by construction at whatever
// width the paginator grants.
//
// Hierarchical trees split only between top-level subtrees: a cut never
// separates an expanded parent from its children — the whole subtree moves
// as one, so the paper never shows a parent whose kids start pages later.
// Rows carrying pre-populated cell widgets (node.Cells) decline: those
// widgets can't be cloned for the second tree, and sharing them would let
// the tail's layout overwrite the head's bounds. Text/Record-driven rows
// (CellFor, field-keyed, or default cells) split freely, since each half
// builds its own cells.
//
// Head and tail are throwaway print trees over deep-copied nodes: SetRoot
// rewires owner/parent pointers, so sharing nodes would corrupt the screen
// tree — violating the Splitter invariant. The shell root carries the
// original root's data (a visible root row repeats on both halves, like
// the header). Selection, scroll, and draft state do not cross the split;
// geometry-affecting modes (variant, columns, selection style,
// editability, host hooks) do, so both halves measure like the
// original.
func (tt *Tree) SplitPrint(availW, availH int) (head, tail core.Widget, ok bool) {
	if availW <= 0 || availH <= 0 {
		return nil, nil, false
	}
	if tt.root == nil && tt.source == nil {
		return nil, nil, false
	}
	if tt.draftNode != nil {
		return nil, nil, false
	}
	// Splittable rows exclude a visible structural root: it rides on the
	// shell root of both halves instead. Source mode has no root row, so
	// only a static shown root is skipped.
	rows := tt.visible
	base := 0
	if !tt.HideRoot && tt.root != nil {
		if len(rows) < 2 {
			return nil, nil, false
		}
		base = 1
		rows = rows[1:]
	}
	if len(rows) < 2 {
		return nil, nil, false
	}
	for _, n := range tt.visible {
		for _, cw := range n.Cells {
			if cw != nil {
				return nil, nil, false // un-cloneable cell widgets
			}
		}
	}
	// Estimate the largest fitting prefix from the prefix sums,
	// discounting the header the head carries.
	header := tt.headerH()
	top := tt.rowYOf(base)
	k := 0
	for k < len(rows) && header+tt.rowYOf(base+k+1)-top <= availH {
		k++
	}
	// Verify against the head's own Measure at availW (prefix sums may be
	// priced at a different width); shrink until it fits with room for at
	// least one tail row, landing only on top-level boundaries. Candidates
	// are laid out at availW first: column widths resolve from the granted
	// width, and an unlaid-out shell would resolve content-narrow and price
	// its rows taller than they print. Both halves are throwaway print
	// trees, so layout here mutates nothing on screen.
	for k >= 1 {
		if k < len(rows) {
			if !tt.isTopLevelRow(rows[k]) {
				k-- // would cut inside a subtree: keep it whole
				continue
			}
			candidate := tt.splitShell(tt.ID()+"-split-head", rows[:k])
			candidate.Layout(render.Rect{X: 0, Y: 0, W: availW, H: availH})
			if candidate.Measure(render.Constraints{MaxW: availW}).H <= availH {
				tail := tt.splitShell(tt.ID()+"-split-tail", rows[k:])
				tail.Layout(render.Rect{X: 0, Y: 0, W: availW, H: availH})
				return candidate, tail, true
			}
		}
		k--
	}
	return nil, nil, false
}

// splitShell builds one half of a print split over deep-copied rows.
// Geometry-affecting modes mirror the receiver; data, selection, scroll,
// and draft state do not cross. Shells are throwaway sourced trees over
// copied Row payloads (never shared nodes): SetRoot would rewire
// owner/parent pointers, corrupting the screen tree and violating the
// Splitter invariant. A visible structural root repeats on both halves
// like the header strip.
//
// Rows arrive flattened: take the top-level ones with their full
// subtrees — deeper rows ride inside their own subtree copy, never
// twice. Flat tables degrade to copying every row.
func (tt *Tree) splitShell(id string, rows []*TreeNode) *Tree {
	out := NewTree(id)
	out.OverflowX = OverflowVisible // print halves are laid out at full content width; they must not self-scroll
	out.OverflowY = OverflowVisible // print halves are laid out at full content height; they must not self-scroll
	out.SetColumns(tt.columns)
	out.CellFor = tt.CellFor
	out.Designer = tt.Designer
	out.HideRoot = tt.HideRoot
	out.SuppressHierarchy = tt.SuppressHierarchy
	out.Selection = tt.Selection
	out.SelectionStyle = tt.SelectionStyle
	out.Editable = tt.Editable
	out.GridEdit = tt.GridEdit
	out.variant = tt.variant
	out.WrapHeader = tt.WrapHeader
	out.FitColumns = tt.FitColumns
	var items []Row
	kids := map[RowKey][]Row{}
	var expanded []RowKey
	var copySubtree func(n *TreeNode, parent RowKey)
	used := map[RowKey]int{}
	copySubtree = func(n *TreeNode, parent RowKey) {
		key := tt.RowKeyOf(n)
		if key == "" {
			// Unkeyed (static literal without a source key): derive a
			// shell-local key from the label. Shells are throwaway, so
			// stability across pages doesn't matter — only uniqueness
			// within this shell, hence the dedup suffix.
			key = RowKey(n.Label)
			// Dedup on the base label: the second "row" becomes "row#1",
			// the third "row#2", and so on — unique within this shell.
			if i := used[key]; i > 0 {
				key = RowKey(string(key) + "#" + strconv.Itoa(i))
			}
			used[RowKey(n.Label)]++
		}
		r := copyPrintRow(n)
		r.Key = key
		if parent == "" {
			items = append(items, r)
		} else {
			kids[parent] = append(kids[parent], r)
		}
		if n.Expanded {
			expanded = append(expanded, key)
		}
		for _, c := range tt.childNodes(n) {
			copySubtree(c, key)
		}
	}
	for _, n := range rows {
		if tt.isTopLevelRow(n) {
			copySubtree(n, "")
		}
	}
	if tt.root != nil && !tt.HideRoot {
		// A visible structural root repeats on both halves: it becomes
		// the shell's own root row with the copied rows beneath it.
		rootRow := copyPrintRow(tt.root)
		rootRow.Key = "print-root"
		rootRow.HasKids = true
		kids["print-root"] = nil
		for _, r := range items {
			kids["print-root"] = append(kids["print-root"], r)
		}
		items = []Row{rootRow}
		expanded = append([]RowKey{"print-root"}, expanded...)
	}
	out.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids: func(r Row) []Row {
			return kids[r.Key]
		},
	})
	for _, key := range expanded {
		for _, n := range out.VisibleNodes() {
			if out.RowKeyOf(n) == key && !n.Expanded {
				out.ToggleExpand(n)
				break
			}
		}
	}
	return out
}

// isTopLevelRow reports whether n sits directly under the (possibly hidden)
// structural root: parent-linked in static mode, depth-checked in source
// mode where nodes carry no parent pointers.
func (tt *Tree) isTopLevelRow(n *TreeNode) bool {
	if n == nil {
		return false
	}
	if tt.source != nil {
		return tt.depthOf(n) == sourceRootDepth
	}
	return n.parent == tt.root
}

// childNodes returns n's children in order from either mode: linked
// Children statically, the keyed window sourced.
func (tt *Tree) childNodes(n *TreeNode) []*TreeNode {
	if n == nil {
		return nil
	}
	if len(n.Children) > 0 {
		return n.Children
	}
	if tt.source == nil {
		return nil
	}
	ref, ok := tt.srcNodeKey[n]
	if !ok {
		return nil
	}
	kids, ok := tt.srcKids[ref.key]
	if !ok {
		return nil
	}
	var out []*TreeNode
	for _, k := range kids.order {
		if c, ok := kids.byKey[k]; ok {
			out = append(out, c)
		}
	}
	return out
}

// copyPrintRow deep-copies a row's data for a print-split half: labels,
// texts, records, flags. Cells are never copied (SplitPrint declines those
// trees).
func copyPrintRow(n *TreeNode) Row {
	r := Row{
		Label:       n.Label,
		Detail:      n.Detail,
		HasKids:     n.HasUnloadedChildren || n.hasKids || len(n.Children) > 0,
		Subheader:   n.IsSubheader,
		Icon:        n.Icon,
		Separator:   n.IsSeparator,
		Disabled:    n.Disabled,
		Dimmed:      n.Dimmed,
		NoDelete:    n.NoDelete,
		Access:      n.Access,
		FieldAccess: n.FieldAccess,
	}
	r.Texts = append([]string(nil), n.Texts...)
	if n.Record != nil {
		r.Record = make(map[string]any, len(n.Record))
		for k, v := range n.Record {
			r.Record[k] = v
		}
	}
	return r
}

// Note: the *print.Splitter* interface this satisfies lives in
// print and is asserted in tree_print_test.go (a test-only
// import), so inputs never depends on print — the engine stays importable
// from headless consumers without pulling widget packages.
