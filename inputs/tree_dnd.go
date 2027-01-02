package inputs

import (
	"fmt"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Compile-time proof the Tree is a full drag source and drop target.
var (
	_ dnd.DragSource = (*Tree)(nil)
	_ dnd.DropTarget = (*Tree)(nil)
)

// TreeDnDDelegate is the drag-and-drop surface a Tree forwards to once a host
// registers one via SetDnDDelegate — exactly dnd.DragSource + dnd.DropTarget.
// See the Tree.dndDelegate field for why the indirection exists.
//
// **invariant:** while a non-nil delegate is registered the Tree forwards every
// drag/drop entry point to it and runs no row-reorder fallback, so the delegate
// owns the full lifecycle and must itself honour the dnd.DragSource /
// dnd.DropTarget invariants.
type TreeDnDDelegate interface {
	dnd.DragSource
	dnd.DropTarget
}

// SetDnDDelegate routes every drag-and-drop entry point (StartDrag,
// AcceptedTypes, OnDrag*, OnDrop) through d instead of the Tree's built-in
// row reorder. Pass nil to restore the built-in behaviour. A widget that
// embeds *Tree and owns its own DnD semantics registers itself here so the
// dispatcher — which only ever resolves the embedded Tree — reaches it.
func (tt *Tree) SetDnDDelegate(d TreeDnDDelegate) { tt.dndDelegate = d }

// TreeRowPayloadType is the built-in drag payload MIME for a row drag that
// stays in the glimmer tree world — intra-tree reorder/reparent and Tree↔
// Tree moves. Its Data is a TreeRowDrag. A consumer that wires RowPayload
// overrides this with its own MIME for cross-widget drag-out.
const TreeRowPayloadType = "application/x-glimmer-tree-rows"

// TreeRowDrag is the payload Data behind TreeRowPayloadType. Source is the
// originating Tree — a drop handler compares it against itself to tell an
// intra-tree reorder from a cross-tree move; Nodes is the resolved drag
// set (top-level, in visible order).
type TreeRowDrag struct {
	Source *Tree
	Nodes  []*TreeNode
}

// RowDropEvent is published to SubscribeRowDrop subscribers for a foreign
// (non-tree-rows) payload landing on a row. Target is the row's node under
// the cursor (nil for an append past the last row / empty tree); Zone is
// the resolved band. A subscriber sets Accepted to consume the drop.
type RowDropEvent struct {
	PayloadType string
	Payload     any
	Target      *TreeNode
	Zone        RowDropZone
	Pos         render.Point
	Accepted    bool
}

// MoveSource is the optional DataSource capability a source-backed Tree uses
// to persist a row move (reorder or reparent). Detected by type assertion —
// no reflection. MoveRow is told the moved row's key, the new parent's key
// ("" for the root), and the target child index; it persists the move
// (typically an ordering-column and/or parent write) and reports the outcome
// through done. The Tree is fire-and-reconcile: it does not optimistically
// permute, so the row visibly moves when the source echoes the change back
// through its Changes() stream.
//
// **invariant:** MoveRow calls done exactly once (with ok=false on failure),
// so the Tree can release any in-flight bookkeeping for the row.
type MoveSource interface {
	MoveRow(key, newParent RowKey, index int, done func(ok bool))
}

// StartDrag implements dnd.DragSource. Design note: the Tree — not the
// per-row handle — is the DragSource (the handle is an inert grab region),
// so the drag arms with the Tree as the hit target. StartDrag ignores its
// at argument (which the controller passes in raw screen space) and reads
// the node stashed by OnMouseDown, whose position was correctly localized.
// Returns nil (cancelling the drag) unless a handle press is pending and
// row reordering is enabled.
func (tt *Tree) StartDrag(at render.Point) *dnd.Payload {
	if tt.dndDelegate != nil {
		return tt.dndDelegate.StartDrag(at)
	}
	node := tt.pressHandleNode
	tt.pressHandleNode = nil
	if tt.ReadOnly || tt.accessRead() || node == nil || rowAccess(node) != core.AccessWrite || tt.RowReorder == RowReorderOff {
		if dnd.Trace != nil {
			dnd.Trace(fmt.Sprintf("tree %s StartDrag refused: stashed=%v reorder=%d dragAlways=%v",
				tt.ID(), node != nil, tt.RowReorder, tt.RowDragAlways))
		}
		return nil
	}
	set := tt.rowDragSet(node)
	if len(set) == 0 {
		return nil
	}
	if tt.RowPayload != nil {
		p := tt.RowPayload(set)
		if p == nil && dnd.Trace != nil {
			dnd.Trace(fmt.Sprintf("tree %s StartDrag refused: consumer RowPayload returned nil for %q", tt.ID(), set[0].Label))
		}
		if p != nil && p.Ghost == nil {
			p.Ghost = tt.rowDragGhost(set)
		}
		return p
	}
	return &dnd.Payload{Type: TreeRowPayloadType, Data: TreeRowDrag{Source: tt, Nodes: set}, Ghost: tt.rowDragGhost(set)}
}

// rowDragGhost renders the cursor-following preview for a row drag: a picked-up
// copy of the row itself — the grab handle, and every cell widget (label, type
// chip, control) drawn where it sits in the row — on a lifted surface. What the
// user grabbed and what follows the cursor are then the same object, which a
// label-only pill never conveyed: a row is its cells, not its Label string.
// Built fresh — not from a paint cache — so every row drag has a visible ghost;
// a consumer RowPayload that supplies its own Ghost keeps it. The dnd overlay
// paints it at half alpha between drop targets; over a Tree the insertion
// indicator takes over (PreviewPainted).
//
// Falls back to the label pill when the row has no on-screen geometry to copy
// (dragged before first layout, or scrolled out of the body).
func (tt *Tree) rowDragGhost(set []*TreeNode) canvas.Surface {
	if len(set) == 0 || set[0] == nil {
		return nil
	}
	row := tt.visibleIndexOf(set[0])
	if row < 0 {
		return tt.rowDragLabelGhost(set)
	}
	b := tt.Bounds()
	rect := render.Rect{X: b.X, Y: tt.bodyTop() + tt.rowYOf(row), W: b.W, H: tt.rowHOf(row)}
	if rect.W <= 0 || rect.H <= 0 {
		return tt.rowDragLabelGhost(set)
	}
	tok := theme.Active().Tokens
	surf := core.NewOffscreenSurface(rect.W, rect.H)
	box := render.Rect{X: 0, Y: 0, W: rect.W, H: rect.H}
	radius := theme.ShapeRadius(render.Soft, rect.W, rect.H)
	render.DrawRoundedFilled(surf, box, radius, tok.SurfaceHigh)
	render.DrawRoundedOutline(surf, box, radius, 1, tok.Outline)

	if g := tt.rowHandleRect(row); g.W > 0 {
		size := tok.Space(theme.IconUnitSm)
		if img := theme.Active().ResolveIcon(theme.IconDragIndicator, size); img != nil {
			render.DrawIcon(surf, img, g.X-rect.X+g.W/2, tt.rowHandleGlyphCenterY(row)-rect.Y, tok.OnSurfaceVariant)
		}
	}
	// Cell widgets are laid out in screen space, so each is shifted into the
	// ghost's own space to draw and put straight back. The Tree re-lays them
	// every Layout anyway; restoring keeps the live row correct for the rest
	// of this frame.
	node := tt.visible[row]
	for col := range tt.columns {
		cell := tt.cellFor(node, col)
		if cell == nil {
			continue
		}
		at := cell.Bounds()
		cell.Layout(render.Rect{X: at.X - rect.X, Y: at.Y - rect.Y, W: at.W, H: at.H})
		cell.Draw(surf)
		cell.Layout(at)
	}
	if len(set) > 1 {
		tt.drawGhostCountBadge(surf, box, len(set)-1)
	}
	return surf
}

// RowDragGhost renders the preview a drag of nodes would carry, without
// starting a drag. The cursor-follower's counterpart to the destination-side
// DropGapRow probe: the ghost is painted by the dnd overlay, so nothing in a
// widget's Draw shows it and it is otherwise invisible to a headless shot —
// which is how it drifted from looking like the row in the first place.
func (tt *Tree) RowDragGhost(nodes []*TreeNode) canvas.Surface { return tt.rowDragGhost(nodes) }

// visibleIndexOf returns node's index among the currently visible rows, or -1.
func (tt *Tree) visibleIndexOf(node *TreeNode) int {
	for i, n := range tt.visible {
		if n == node {
			return i
		}
	}
	return -1
}

// drawGhostCountBadge stamps a "+N" pill on the trailing edge of a multi-row
// ghost — the row copy shows the row the user grabbed, the badge says how many
// others come with it.
func (tt *Tree) drawGhostCountBadge(surf canvas.Surface, box render.Rect, extra int) {
	tok := theme.Active().Tokens
	label := fmt.Sprintf("+%d", extra)
	padX := tok.Space(2)
	h := tok.Space(6)
	w := padX*2 + render.MeasureUITextWidth(label)
	pill := render.Rect{X: box.W - w - padX, Y: box.Y + (box.H-h)/2, W: w, H: h}
	if pill.X < 0 {
		return
	}
	render.DrawRoundedFilled(surf, pill, h/2, tok.Primary)
	render.DrawUIText(surf, label, pill.X+padX, pill.Y+h/2+tok.Space(1), tok.OnPrimary)
}

// rowDragLabelGhost is the fallback preview when the row itself can't be
// copied: a pill carrying the dragged row's label, "+N" for a multi-row drag.
func (tt *Tree) rowDragLabelGhost(set []*TreeNode) canvas.Surface {
	label := set[0].Label
	if len(set) > 1 {
		label = fmt.Sprintf("%s  +%d", label, len(set)-1)
	}
	tok := theme.Active().Tokens
	padX := tok.Space(3)
	h := tt.rowH()
	w := padX*2 + render.MeasureUITextWidth(label)
	if max := tok.Space(80); w > max {
		w = max
	}
	surf := core.NewOffscreenSurface(w, h)
	r := render.Rect{X: 0, Y: 0, W: w, H: h}
	render.DrawRoundedFilled(surf, r, h/2, tok.SurfaceHigh)
	render.DrawRoundedOutline(surf, r, h/2, 1, tok.Outline)
	render.DrawUIText(surf, label, padX, h/2+tok.Space(1), tok.OnSurface)
	return surf
}

// rowDragSet resolves the nodes a drag started on node should carry: the
// whole selection when node is selected (so a multi-select drag moves every
// picked row), else just node. Pruned to top-level so a selected parent
// carries its subtree rather than tearing it.
func (tt *Tree) rowDragSet(node *TreeNode) []*TreeNode {
	if tt.selected[node] {
		if set := topLevelNodes(tt.SelectedNodes()); len(set) > 0 {
			return set
		}
	}
	return []*TreeNode{node}
}

// AcceptedTypes implements dnd.DropTarget. Advertises the built-in tree-rows
// type only when row reordering is on, and the consumer's AcceptedRowTypes
// only when an OnRowDrop handler is wired — so the Tree never claims a drop
// it cannot honor (no phantom drop target).
func (tt *Tree) AcceptedTypes() []string {
	if tt.dndDelegate != nil {
		return tt.dndDelegate.AcceptedTypes()
	}
	var types []string
	if tt.accessRead() {
		return types // a read-only tree accepts no row drops
	}
	if tt.RowReorder != RowReorderOff {
		types = append(types, TreeRowPayloadType)
	}
	if tt.rowDropPub.HasSubscribers() {
		types = append(types, tt.AcceptedRowTypes...)
	}
	return types
}

func (tt *Tree) OnDragEnter(ev *core.DragEvent) {
	if tt.dndDelegate != nil {
		tt.dndDelegate.OnDragEnter(ev)
		return
	}
	tt.updateRowDrop(ev)
}

func (tt *Tree) OnDragOver(ev *core.DragEvent) {
	if tt.dndDelegate != nil {
		tt.dndDelegate.OnDragOver(ev)
		return
	}
	tt.updateRowDrop(ev)
}

func (tt *Tree) OnDragLeave(ev *core.DragEvent) {
	if tt.dndDelegate != nil {
		tt.dndDelegate.OnDragLeave(ev)
		return
	}
	tt.clearRowDrop()
}

// updateRowDrop resolves the hovered (row, zone), decides acceptance, and
// arms the destination preview: a flat-insert drop opens an inline gap (the
// rows part to make room, like the design canvas's container drops), an
// Into reparent keeps the wash indicator. PreviewPainted suppresses the
// cursor ghost only when the slot carries the dragged label — an unlabeled
// slot keeps the ghost as the "what" cue.
func (tt *Tree) updateRowDrop(ev *core.DragEvent) {
	row, zone, ok := tt.rowDropTargetAt(ev.Pos, tt.RowReorder)
	if !tt.validRowDrop(ev.PayloadType, ev.Payload, row, zone, ok) {
		tt.clearRowDrop()
		ev.Accept = false
		return
	}
	gap, gapH := -1, 0
	switch {
	case !ok && len(tt.visible) == 0:
		// Empty tree: the whole body is the drop; open the slot at the top.
		gap, gapH = 0, tt.rowH()
	case ok && zone == RowDropBefore:
		gap, gapH = row, tt.rowHOf(row)
	case ok && zone == RowDropAfter:
		gap, gapH = row+1, tt.rowHOf(row)
	}
	label := ""
	if gap >= 0 {
		if drag, isRows := ev.Payload.(TreeRowDrag); isRows && len(drag.Nodes) > 0 {
			label = drag.Nodes[0].Label
			if len(drag.Nodes) > 1 {
				label = fmt.Sprintf("%s  +%d", label, len(drag.Nodes)-1)
			}
		}
	}
	if tt.dropTargetRow != row || tt.dropZone != zone || tt.dropGapRow != gap ||
		tt.dropGapH != gapH || tt.dropPreviewLabel != label {
		tt.dropTargetRow = row
		tt.dropZone = zone
		tt.setDropGap(gap, gapH, label)
		tt.RepaintSelf()
	}
	ev.Accept = true
	ev.PreviewPainted = tt.dropGapRow >= 0 && tt.dropPreviewLabel != ""
}

// setDropGap opens, moves, or closes (gap == -1) the inline drop gap and
// reflows the rows so live cell widgets follow the parted geometry.
func (tt *Tree) setDropGap(gap, gapH int, label string) {
	if tt.dropGapRow == gap && tt.dropGapH == gapH && tt.dropPreviewLabel == label {
		return
	}
	if dnd.Trace != nil {
		dnd.Trace(fmt.Sprintf("tree %s drop gap %d → %d (h=%d label=%q)", tt.ID(), tt.dropGapRow, gap, gapH, label))
	}
	tt.dropGapRow, tt.dropGapH, tt.dropPreviewLabel = gap, gapH, label
	tt.rowYs = nil
	// Relayout from the top of this widget's subtree, not just the Tree
	// itself: Measure now counts the open gap, so the ancestor layouts must
	// re-run for the Tree's allocation to actually grow by a row — the
	// "temporary new row" the destination preview promises. For a Tree in
	// the main tree the root relayouts every frame anyway; the walk matters
	// for detached overlay subtrees (a shown Dialog), which are laid out
	// once at Show and would otherwise keep the Tree hugged to its old rows.
	top := core.RootOf(tt)
	if b := top.Bounds(); b.W > 0 && b.H > 0 {
		top.Layout(b)
	}
}

// DropGapRow reports the visible index where the inline drop-gap preview is
// open, or -1 when closed. A probe for gesture harnesses (RowCenterY's
// drag-affordance sibling): a drag hovering a flat-insert position must
// show the parted slot, and this is the state the slot paints from.
func (tt *Tree) DropGapRow() int { return tt.dropGapRow }

// validRowDrop reports whether a drop of payloadType at (row, zone) is
// acceptable. For the built-in tree-rows payload on a static intra-tree
// drag it rejects a move into a dragged node's own subtree (cycle) and a
// drop onto a dragged node itself; source-backed moves defer deep validation
// to the backend. For a foreign payload it checks OnRowDrop +
// AcceptedRowTypes. ok is false only for an empty tree, where only a
// tree-rows append is valid.
func (tt *Tree) validRowDrop(payloadType string, payload any, row int, zone RowDropZone, ok bool) bool {
	if tt.accessRead() {
		return false
	}
	if payloadType == TreeRowPayloadType {
		if tt.RowReorder == RowReorderOff {
			return false
		}
		if !ok {
			return true // empty tree: append to root
		}
		drag, isTreeRows := payload.(TreeRowDrag)
		if isTreeRows && drag.Source == tt && tt.source == nil {
			target := tt.visible[row]
			newParent, _, ok2 := tt.resolveInsert(row, zone)
			if !ok2 {
				return false
			}
			for _, n := range drag.Nodes {
				if isSelfOrDescendant(newParent, n) {
					return false // cycle
				}
				if target == n {
					return false // onto itself
				}
			}
		}
		return true
	}
	// Foreign drop-in.
	if !tt.rowDropPub.HasSubscribers() {
		return false
	}
	for _, t := range tt.AcceptedRowTypes {
		if t == payloadType {
			return true
		}
	}
	return false
}

// OnDrop implements dnd.DropTarget. Recomputes the target, re-checks the
// guards, and commits: an intra-/cross-tree move for the built-in payload,
// or the consumer's OnRowDrop for a foreign one.
func (tt *Tree) OnDrop(ev *core.DropEvent) bool {
	if tt.dndDelegate != nil {
		return tt.dndDelegate.OnDrop(ev)
	}
	defer tt.clearRowDrop()
	if tt.accessRead() {
		return false
	}
	row, zone, ok := tt.rowDropTargetAt(ev.Pos, tt.RowReorder)

	if ev.PayloadType == TreeRowPayloadType {
		drag, isTreeRows := ev.Payload.(TreeRowDrag)
		if !isTreeRows || tt.RowReorder == RowReorderOff {
			return false
		}
		// Cross-tree moves are supported only between static trees this
		// iteration; a source-backed origin or destination is deferred.
		if drag.Source != tt && (tt.source != nil || drag.Source == nil || drag.Source.source != nil) {
			return false
		}
		if tt.source != nil {
			parentKey, index, valid := tt.sourceInsertTarget(row, zone, ok)
			if !valid {
				return false
			}
			tt.moveRowsSource(drag.Nodes, tt.sourceParentNode(row, zone, ok), parentKey, index)
			return true
		}
		newParent, index, ok2 := tt.resolveInsert(row, zone)
		if !ok2 {
			return false
		}
		for _, n := range drag.Nodes {
			if isSelfOrDescendant(newParent, n) {
				return false
			}
		}
		tt.MoveNodes(drag.Nodes, newParent, index)
		return true
	}

	if !tt.rowDropPub.HasSubscribers() {
		return false
	}
	var target *TreeNode
	if ok && row >= 0 && row < len(tt.visible) {
		target = tt.visible[row]
	}
	drop := &RowDropEvent{
		PayloadType: ev.PayloadType,
		Payload:     ev.Payload,
		Target:      target,
		Zone:        zone,
		Pos:         ev.Pos,
	}
	tt.rowDropPub.Publish(drop)
	return drop.Accepted
}

// sourceInsertTarget resolves a drop (row, zone) into a (parentKey, index)
// for a source-backed move, reading the source-mode side tables
// (srcVisMeta / srcNodeKey) rather than the static parent pointers. A
// no-target drop (empty tree / past the end) appends to the root ("").
func (tt *Tree) sourceInsertTarget(row int, zone RowDropZone, ok bool) (parent RowKey, index int, valid bool) {
	if !ok {
		return "", 0, true
	}
	if row < 0 || row >= len(tt.srcVisMeta) {
		return "", 0, false
	}
	meta := tt.srcVisMeta[row]
	if zone == RowDropInto {
		key := tt.RowKeyOf(tt.visible[row])
		if key == "" {
			return "", 0, false
		}
		idx := 0
		if k, ok := tt.srcKids[key]; ok {
			idx = len(k.order)
		}
		return key, idx, true
	}
	idx := meta.index
	if zone == RowDropAfter {
		idx++
	}
	return meta.kids.key, idx, true
}

// sourceParentNode returns the *TreeNode that the resolved parent key refers
// to, for the OnRowMoved signal — the target row's node for an into-drop,
// else nil (a sibling move's parent node isn't materialised as a first-class
// node in source mode; the host persists via MoveSource by key anyway).
func (tt *Tree) sourceParentNode(row int, zone RowDropZone, ok bool) *TreeNode {
	if ok && zone == RowDropInto && row >= 0 && row < len(tt.visible) {
		return tt.visible[row]
	}
	return nil
}

// moveRowsSource persists a row move through the source's MoveSource
// capability (fire-and-reconcile: the view updates when the source echoes
// the change back). No-op when the source can't persist moves — the handle
// is hidden in that state, so this is a defensive guard. Fires OnRowMoved
// per node for host observability.
func (tt *Tree) moveRowsSource(nodes []*TreeNode, newParentNode *TreeNode, parentKey RowKey, index int) {
	ms, ok := tt.source.(MoveSource)
	if !ok {
		return
	}
	for i, n := range nodes {
		key := tt.RowKeyOf(n)
		if key == "" || key == parentKey {
			continue
		}
		target := index + i
		ms.MoveRow(key, parentKey, target, func(bool) {})
		tt.designerRowMovedPub.Publish(DesignerRowMovedEvent{Node: n, NewParent: newParentNode, Index: target})
	}
}

// clearRowDrop drops any active row-drop indicator state, closing the
// inline gap so the rows flow back together.
func (tt *Tree) clearRowDrop() {
	if tt.dropTargetRow == -1 && tt.dropGapRow < 0 {
		return
	}
	tt.dropTargetRow = -1
	tt.setDropGap(-1, 0, "")
	tt.RepaintSelf()
}
