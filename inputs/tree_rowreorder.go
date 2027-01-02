package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// RowReorderMode controls whether — and how — a Tree's rows can be
// reordered by dragging a row handle. It is the single authoritative gate
// for row drag-and-drop; the drag handle and drop target are inert unless
// it is non-zero.
//
//   - RowReorderOff (default): rows cannot be dragged. No handle, no drops.
//   - RowReorderFlat: sibling-only reorder. A drop lands before or after a
//     row (the reparent "into" band folds into the nearer sibling band), so
//     rows never change depth. This is the todo-list / spreadsheet case.
//   - RowReorderHierarchical: adds the centre "into" band, so a drop onto a
//     row reparents the dragged row(s) as its children.
type RowReorderMode int

const (
	RowReorderOff RowReorderMode = iota
	RowReorderFlat
	RowReorderHierarchical
)

// RowDropZone is the band a row drop resolves to, relative to a target row.
//
//   - RowDropBefore: insert as the target's previous sibling.
//   - RowDropInto: reparent — become a child of the target (or, when the
//     target node is nil, a child of the root: an empty-tree / end append).
//   - RowDropAfter: insert as the target's next sibling.
type RowDropZone int

const (
	RowDropBefore RowDropZone = iota
	RowDropInto
	RowDropAfter
)

// rowReparentBandLo/Hi split a row's height into before / into / after
// bands for RowReorderHierarchical. They are unitless fractions of the
// row height (not pixel geometry), so they are plain consts, not tokens:
// the top quarter inserts before, the bottom quarter inserts after, and
// the middle half reparents into.
const (
	rowReparentBandLo = 0.25
	rowReparentBandHi = 0.75
)

// rowDropTargetAt maps a screen-space point to the visible row and band a
// row drop would land in, honoring the header strip, RowOffset, and
// ScrollY through the shared geometry stack (bodyTop / rowAtBodyY /
// rowYOf / rowHOf), so it is correct under scrolling and variable row
// heights alike.
//
// ok is false when the point is above the first row or the tree has no
// visible rows; the caller treats "no target" as an append to the root.
// A point past the last row resolves to (lastRow, RowDropAfter, true).
// mode collapses the reparent band into the nearer sibling band unless it
// is RowReorderHierarchical.
func (tt *Tree) rowDropTargetAt(pos render.Point, mode RowReorderMode) (row int, zone RowDropZone, ok bool) {
	n := len(tt.visible)
	if n == 0 {
		return -1, RowDropInto, false
	}
	localY := pos.Y - tt.bodyTop()
	if localY < 0 {
		return -1, RowDropBefore, false
	}
	row = tt.rowAtBodyY(localY)
	if row < 0 {
		// Below the last row: append after it.
		return n - 1, RowDropAfter, true
	}
	h := tt.rowHOf(row)
	if h <= 0 {
		return row, RowDropAfter, true
	}
	f := float64(localY-tt.rowYOf(row)) / float64(h)
	if mode == RowReorderHierarchical {
		switch {
		case f < rowReparentBandLo:
			return row, RowDropBefore, true
		case f >= rowReparentBandHi:
			return row, RowDropAfter, true
		default:
			return row, RowDropInto, true
		}
	}
	// Flat mode: split at the midpoint, no reparent band.
	if f < 0.5 {
		return row, RowDropBefore, true
	}
	return row, RowDropAfter, true
}

// resolveInsert converts a resolved drop (target row + zone) into the
// concrete (newParent, childIndex) an in-memory move needs. The index is
// computed against newParent's *current* Children (pre-detach); MoveNodes
// rebases it for any moved siblings removed ahead of the insertion point.
//
// A row index outside the visible range (the "no target" / append case)
// resolves to an append at the end of the root's children. ok is false
// only when there is no root or the target can't be located.
func (tt *Tree) resolveInsert(row int, zone RowDropZone) (newParent *TreeNode, index int, ok bool) {
	if row < 0 || row >= len(tt.visible) {
		if tt.root == nil {
			return nil, 0, false
		}
		return tt.root, len(tt.root.Children), true
	}
	target := tt.visible[row]
	if zone == RowDropInto {
		return target, len(target.Children), true
	}
	parent := target.parent
	if parent == nil {
		parent = tt.findParent(tt.root, target)
	}
	if parent == nil {
		return nil, 0, false
	}
	ci := childIndexOf(parent, target)
	if ci < 0 {
		return nil, 0, false
	}
	if zone == RowDropAfter {
		ci++
	}
	return parent, ci, true
}

// MoveNode moves a single node under newParent so it lands at childIndex,
// in memory. Convenience wrapper over MoveNodes. A nil newParent means the
// tree root.
func (tt *Tree) MoveNode(node, newParent *TreeNode, index int) {
	if node == nil {
		return
	}
	tt.MoveNodes([]*TreeNode{node}, newParent, index)
}

// MoveNodes moves nodes under newParent so they occupy consecutive slots
// starting at index, preserving their order. It is the in-memory (static-
// root) commit path; source-backed trees drive a MoveSource instead (added
// in the source-persistence phase).
//
// The set is pruned to top-level — a node whose ancestor is also in the
// set is dropped, so moving a parent carries its subtree rather than
// tearing it. A move into a node's own subtree (a cycle) and a same-slot
// no-op are both rejected. index is stated against newParent's current
// Children; MoveNodes rebases it down by the count of moved nodes removed
// from newParent ahead of the insertion point, so a same-parent downward
// move lands where the caller meant (the classic off-by-one). Cross-tree
// moves re-point the moved subtree's owner to this Tree. Fires OnRowMoved
// once per moved node with its final (newParent, index).
func (tt *Tree) MoveNodes(nodes []*TreeNode, newParent *TreeNode, index int) {
	if newParent == nil {
		newParent = tt.root
	}
	if newParent == nil {
		return
	}
	moved := topLevelNodes(nodes)
	if len(moved) == 0 {
		return
	}
	// Cycle guard: the destination can't be a moved node or live inside
	// one — that would splice a subtree into itself. Evaluated before any
	// detach so parent pointers are still intact.
	for _, n := range moved {
		if isSelfOrDescendant(newParent, n) {
			return
		}
	}
	// Rebase the insertion index for moved nodes that are currently
	// children of newParent positioned ahead of index: each will vacate a
	// slot before we insert.
	adj := index
	for _, n := range moved {
		if n.parent == newParent {
			if ci := childIndexOf(newParent, n); ci >= 0 && ci < index {
				adj--
			}
		}
	}
	if adj < 0 {
		adj = 0
	}
	// No-op: a single node already sitting at the resolved slot in the
	// same parent. Skip the churn and the spurious signal.
	if len(moved) == 1 && moved[0].parent == newParent && childIndexOf(newParent, moved[0]) == adj {
		return
	}
	// Remember any origin Trees a cross-tree move pulls from, so they get
	// re-flattened too (their cell caches now reference departed nodes).
	var origins map[*Tree]bool
	for _, n := range moved {
		if n.owner != nil && n.owner != tt {
			if origins == nil {
				origins = map[*Tree]bool{}
			}
			origins[n.owner] = true
		}
	}
	// Detach every moved node from its current parent.
	for _, n := range moved {
		parent := n.parent
		if parent == nil {
			parent = tt.findParent(tt.root, n)
		}
		if parent != nil {
			detachChild(parent, n)
		}
	}
	if adj > len(newParent.Children) {
		adj = len(newParent.Children)
	}
	// Splice the moved nodes in contiguously at adj.
	tail := append([]*TreeNode(nil), newParent.Children[adj:]...)
	newParent.Children = append(newParent.Children[:adj:adj], moved...)
	newParent.Children = append(newParent.Children, tail...)
	for _, n := range moved {
		n.parent = newParent
		// Re-point owner across the whole moved subtree so a cross-tree
		// move doesn't leave descendants pointing at the origin Tree
		// (AppendChild/SetChildren only rewire the immediate child).
		reownSubtree(n, tt)
	}
	tt.invalidateCellCache()
	tt.refresh()
	for origin := range origins {
		origin.invalidateCellCache()
		origin.refresh()
	}
	for i, n := range moved {
		tt.designerRowMovedPub.Publish(DesignerRowMovedEvent{Node: n, NewParent: newParent, Index: adj + i})
	}
	tt.Repaint()
}

// rowsReorderable reports whether the row-drag handle and drop target are
// live. Off unless RowReorder is enabled and — for a source-backed tree —
// the Source can persist a move (implements MoveSource). This is the
// no-dead-controls gate: the handle is hidden when a drag couldn't be
// honored, and every non-reorderable Tree keeps its exact prior layout.
func (tt *Tree) rowsReorderable() bool {
	if tt.ReadOnly || tt.accessRead() || tt.RowReorder == RowReorderOff {
		return false
	}
	if tt.source == nil {
		return true
	}
	_, ok := tt.source.(MoveSource)
	return ok
}

// rowHandleSlotW is the width of the leading drag-handle gutter — a
// 6×-spacing grab column (24dp on the default grid), sized off the spacing
// unit rather than a bespoke token.
func (tt *Tree) rowHandleSlotW() int {
	return theme.Active().Tokens.Space(6)
}

// rowHandleGutter is the leading gutter reserved for the drag handle, or 0
// when rows aren't reorderable — so a non-reorderable Tree reserves nothing
// and lays out exactly as before.
func (tt *Tree) rowHandleGutter() int {
	if !tt.rowsReorderable() {
		return 0
	}
	return tt.rowHandleSlotW()
}

// rowHandleAt returns the visible row whose drag-handle gutter contains p,
// and true, or (-1, false). Structural rows (separators, subheaders,
// skeleton placeholders) expose no handle.
func (tt *Tree) rowHandleAt(p render.Point) (int, bool) {
	g := tt.rowHandleGutter()
	if g == 0 {
		return -1, false
	}
	b := tt.Bounds()
	if p.X < b.X || p.X >= b.X+g {
		return -1, false
	}
	row := tt.rowAtBodyY(p.Y - tt.bodyTop())
	if row < 0 || row >= len(tt.visible) {
		return -1, false
	}
	n := tt.visible[row]
	if n == nil || n.IsSeparator || n.IsSubheader || rowAccess(n) != core.AccessWrite || tt.isSourceSentinel(n) {
		return -1, false
	}
	return row, true
}

// rowHandleRect returns the drag-handle gutter rect for a visible row (for
// painting the glyph). Empty when rows aren't reorderable.
func (tt *Tree) rowHandleRect(row int) render.Rect {
	g := tt.rowHandleGutter()
	if g == 0 || row < 0 || row >= len(tt.visible) {
		return render.Rect{}
	}
	return render.Rect{X: tt.Bounds().X, Y: tt.bodyTop() + tt.rowYOf(row), W: g, H: tt.rowHOf(row)}
}

// rowAlignBox returns the alignment box a row's cell reports: the cell's
// bounds less the room it keeps above and below its box. It reports false
// when no cell in the row has insets, in which case the row's full height is
// the box.
func (tt *Tree) rowAlignBox(row int) (render.Rect, bool) {
	if row < 0 || row >= len(tt.visible) {
		return render.Rect{}, false
	}
	node := tt.visible[row]
	if node == nil {
		return render.Rect{}, false
	}
	for col := range tt.columns {
		cell := tt.cellFor(node, col)
		if cell == nil {
			continue
		}
		b := cell.Bounds()
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		ab, ok := cell.(core.AlignBoxer)
		if !ok {
			continue
		}
		top, bottom := ab.AlignInsets(b.W)
		if top < 0 {
			top = 0
		}
		if bottom < 0 {
			bottom = 0
		}
		if top == 0 && bottom == 0 {
			continue
		}
		h := b.H - top - bottom
		if h <= 0 {
			continue
		}
		return render.Rect{X: b.X, Y: b.Y + top, W: b.W, H: h}, true
	}
	return render.Rect{}, false
}

// rowHandleGlyphCenterY is the Y the drag-handle glyph centres on: the centre
// of the alignment box its row's cell reports, or the middle of the full-row
// handle rect when none reports insets. The handle's hit area stays the full
// row (see rowHandleRect).
func (tt *Tree) rowHandleGlyphCenterY(row int) int {
	rect := tt.rowHandleRect(row)
	if rect.H <= 0 {
		return rect.Y
	}
	if box, ok := tt.rowAlignBox(row); ok {
		return box.Y + box.H/2
	}
	return rect.Y + rect.H/2
}

// moveSelectedSibling moves the row at visible index idx one slot up
// (dir < 0) or down (dir > 0) among its siblings — the keyboard equivalent
// of a drag reorder. No-op at a sibling boundary; keeps the row selected.
func (tt *Tree) moveSelectedSibling(idx, dir int) {
	if idx < 0 || idx >= len(tt.visible) {
		return
	}
	node := tt.visible[idx]
	if rowAccess(node) != core.AccessWrite {
		return
	}
	parent := node.parent
	if parent == nil {
		parent = tt.findParent(tt.root, node)
	}
	if parent == nil {
		return
	}
	ci := childIndexOf(parent, node)
	if ci < 0 {
		return
	}
	target := ci + dir
	if target < 0 || target >= len(parent.Children) {
		return
	}
	// Insert before the sibling at target when moving up; after it when
	// moving down. MoveNodes rebases for the vacated slot.
	insert := target
	if dir > 0 {
		insert = target + 1
	}
	tt.MoveNodes([]*TreeNode{node}, parent, insert)
	if r := tt.indexOf(node); r >= 0 {
		tt.selectIndex(r)
	}
}

// isSelfOrDescendant reports whether candidate is target, or lives anywhere
// in target's subtree, by walking parent pointers up from candidate. Used
// to reject a reparent that would move a node into its own subtree.
func isSelfOrDescendant(candidate, target *TreeNode) bool {
	for n := candidate; n != nil; n = n.parent {
		if n == target {
			return true
		}
	}
	return false
}

// topLevelNodes returns nodes with duplicates and in-set descendants
// removed, preserving the first-seen order. Moving a node already carries
// its subtree, so a selected descendant of another selected node must not
// be moved independently.
func topLevelNodes(nodes []*TreeNode) []*TreeNode {
	var out []*TreeNode
	seen := make(map[*TreeNode]bool, len(nodes))
	for _, n := range nodes {
		if n == nil || seen[n] {
			continue
		}
		under := false
		for _, m := range nodes {
			if m != nil && m != n && isSelfOrDescendant(n, m) {
				under = true
				break
			}
		}
		if under {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

// childIndexOf returns c's index in parent.Children, or -1.
func childIndexOf(parent, c *TreeNode) int {
	if parent == nil {
		return -1
	}
	for i, ch := range parent.Children {
		if ch == c {
			return i
		}
	}
	return -1
}

// detachChild splices c out of parent.Children and clears c.parent. Unlike
// TreeNode.RemoveChild it does not refresh the owning Tree — MoveNodes
// refreshes once after the whole batch.
func detachChild(parent, c *TreeNode) {
	i := childIndexOf(parent, c)
	if i < 0 {
		return
	}
	parent.Children = append(parent.Children[:i], parent.Children[i+1:]...)
	c.parent = nil
}

// reownSubtree points n and every descendant at owner, so a moved subtree's
// nodes all route future mutations through the destination Tree.
func reownSubtree(n *TreeNode, owner *Tree) {
	if n == nil {
		return
	}
	n.owner = owner
	for _, c := range n.Children {
		reownSubtree(c, owner)
	}
}
