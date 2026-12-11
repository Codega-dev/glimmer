package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// dragOverAt fires OnDragOver on tt with a foreign payload at p.
func dragOverAt(tt *Tree, p render.Point, payloadType string, payload interface{}) *core.DragEvent {
	ev := &core.DragEvent{PayloadType: payloadType, Payload: payload, Pos: p}
	tt.OnDragOver(ev)
	return ev
}

// TestRowDropGap_OpensPartsAndCloses: hovering a flat-insert drop opens an
// inline gap — the rows below physically shift down by a row height (the
// design-canvas destination-preview pattern) — and leaving closes it.
func TestRowDropGap_OpensPartsAndCloses(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { ev.Accepted = true })

	y2Before := tt.rowYOf(2)

	// Hover the TOP half of row 1 → insert before row 1 → gap at 1.
	p := render.Point{X: tt.Bounds().X + 40, Y: tt.bodyTop() + tt.rowYOf(1) + 2}
	ev := dragOverAt(tt, p, "application/x-foo", "payload")
	if !ev.Accept {
		t.Fatal("foreign drop not accepted")
	}
	if tt.dropGapRow != 1 || tt.dropGapH != tt.rowHOf(1) {
		t.Fatalf("gap = (%d,%d), want (1,%d)", tt.dropGapRow, tt.dropGapH, tt.rowHOf(1))
	}
	if got := tt.rowYOf(2); got != y2Before+tt.dropGapH {
		t.Fatalf("row 2 did not part: y=%d, want %d", got, y2Before+tt.dropGapH)
	}
	// Foreign payload: the slot has no label, so the cursor ghost stays.
	if ev.PreviewPainted {
		t.Error("unlabeled slot must keep the cursor ghost (PreviewPainted=false)")
	}

	// Same point again: the gap must hold steady (no flicker), even though
	// the geometry under the cursor now includes the gap.
	dragOverAt(tt, p, "application/x-foo", "payload")
	if tt.dropGapRow != 1 {
		t.Fatalf("gap flickered to %d on a stationary hover", tt.dropGapRow)
	}

	ev2 := &core.DragEvent{PayloadType: "application/x-foo", Payload: "payload", Pos: p}
	tt.OnDragLeave(ev2)
	if tt.dropGapRow != -1 {
		t.Fatal("leave did not close the gap")
	}
	if got := tt.rowYOf(2); got != y2Before {
		t.Fatalf("rows did not flow back: y=%d, want %d", got, y2Before)
	}
}

// TestRowDropGap_BuiltinPayloadLabelsSlotAndSuppressesGhost: a tree-rows drag
// labels the slot with the dragged row, and the labeled slot is the single
// affordance — the cursor ghost is suppressed.
func TestRowDropGap_BuiltinPayloadLabelsSlotAndSuppressesGhost(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	a := tt.Root().Children[0]
	p := render.Point{X: tt.Bounds().X + 40, Y: tt.bodyTop() + tt.rowYOf(2) + tt.rowHOf(2) - 2}
	ev := dragOverAt(tt, p, TreeRowPayloadType, TreeRowDrag{Source: tt, Nodes: []*TreeNode{a}})
	if !ev.Accept {
		t.Fatal("tree-rows drop not accepted")
	}
	if tt.dropGapRow != 3 {
		t.Fatalf("after-last-row hover: gap = %d, want 3 (append)", tt.dropGapRow)
	}
	if tt.dropPreviewLabel != "A" {
		t.Fatalf("slot label = %q, want the dragged row's label", tt.dropPreviewLabel)
	}
	if !ev.PreviewPainted {
		t.Error("labeled slot should suppress the cursor ghost (PreviewPainted=true)")
	}
}

// hugParent lays its single child out at the child's measured height — the
// dialog-body pattern: the child's allocation tracks its Measure, so it
// stays hugged until a relayout re-reads the measure.
type hugParent struct {
	*core.BaseWidget
	child *Tree
}

func newHugParent(child *Tree) *hugParent {
	h := &hugParent{BaseWidget: core.NewBaseWidget("hug"), child: child}
	h.SetSelf(h)
	child.SetParent(h)
	return h
}

func (h *hugParent) Children() []core.Widget { return []core.Widget{h.child} }

func (h *hugParent) Layout(r render.Rect) {
	h.SetBounds(r)
	sz := h.child.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	h.child.Layout(render.Rect{X: r.X, Y: r.Y, W: r.W, H: sz.H})
}

// TestRowDropGap_GrowsHuggedTreeInParent is the regression for "it highlights
// an existing row instead of creating a temporary one": a tree hugged to its
// rows inside a measuring parent (the dialog-body shape) must GROW by a row
// when the gap opens — setDropGap relayouts the subtree root and Measure
// counts the gap — so the slot is a genuinely new band below the existing
// row, not an overlay clamped on top of it. Leaving shrinks it back.
func TestRowDropGap_GrowsHuggedTreeInParent(t *testing.T) {
	tt := rrFlatTree("Only")
	tt.RowReorder = RowReorderFlat
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { ev.Accepted = true })
	parent := newHugParent(tt)
	parent.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	hugH := tt.Bounds().H

	// Hover the row's lower half → insert after it → the tree must gain a
	// row of height and the slot band must sit BELOW the existing row.
	p := render.Point{X: 40, Y: tt.bodyTop() + tt.rowHOf(0) - 2}
	ev := dragOverAt(tt, p, "application/x-foo", "payload")
	if !ev.Accept || tt.dropGapRow != 1 {
		t.Fatalf("expected accepted end-gap, accept=%v gap=%d", ev.Accept, tt.dropGapRow)
	}
	if got := tt.Bounds().H; got != hugH+tt.rowH() {
		t.Fatalf("tree did not grow for the gap: H=%d, want %d", got, hugH+tt.rowH())
	}
	rect, ok := tt.dropGapSlotRect()
	if !ok {
		t.Fatal("no visible slot rect")
	}
	if rowBot := tt.bodyTop() + tt.rowYOf(0) + tt.rowHOf(0); rect.Y < rowBot {
		t.Fatalf("slot (Y=%d) overlaps the existing row (bottom %d) — must be a new band below it", rect.Y, rowBot)
	}
	if rect.Y+rect.H > tt.Bounds().Y+tt.Bounds().H {
		t.Fatalf("slot %+v extends past the grown bounds %+v", rect, tt.Bounds())
	}

	tt.OnDragLeave(&core.DragEvent{PayloadType: "application/x-foo", Pos: p})
	if got := tt.Bounds().H; got != hugH {
		t.Fatalf("tree did not shrink back after leave: H=%d, want %d", got, hugH)
	}
}

// TestRowDropGap_SlotClampedIntoHuggedBounds: the last-resort path for a
// PARENTLESS hugged tree (nothing above it to grant the gap's extra row) —
// the slot must clamp back into view so the affordance is never invisible.
func TestRowDropGap_SlotClampedIntoHuggedBounds(t *testing.T) {
	tt := rrFlatTree("Only")
	tt.RowReorder = RowReorderFlat
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { ev.Accepted = true })
	// Bounds hug the single row exactly — no slack below.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: tt.rowH()})

	// Hover the row's lower half → insert after it → the gap band lies
	// entirely below the hugged bounds.
	p := render.Point{X: 40, Y: tt.bodyTop() + tt.rowHOf(0) - 2}
	ev := dragOverAt(tt, p, "application/x-foo", "payload")
	if !ev.Accept || tt.dropGapRow != 1 {
		t.Fatalf("expected accepted end-gap, accept=%v gap=%d", ev.Accept, tt.dropGapRow)
	}
	rect, ok := tt.dropGapSlotRect()
	if !ok {
		t.Fatal("no visible slot rect for the end-of-list gap")
	}
	b := tt.Bounds()
	if rect.Y < b.Y || rect.Y+rect.H > b.Y+b.H {
		t.Fatalf("slot %+v not clamped into hugged bounds %+v", rect, b)
	}
}

// TestRowDropGap_EmptyTreeOpensTopSlot: the wizard's starting state — an
// empty columns tree — shows the slot at the top of the body instead of
// giving no feedback at all.
func TestRowDropGap_EmptyTreeOpensTopSlot(t *testing.T) {
	tt := rrFlatTree()
	tt.RowReorder = RowReorderFlat
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { ev.Accepted = true })
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	ev := dragOverAt(tt, render.Point{X: 40, Y: tt.bodyTop() + 30}, "application/x-foo", "p")
	if !ev.Accept {
		t.Fatal("empty-tree foreign drop not accepted")
	}
	if tt.dropGapRow != 0 || tt.dropGapH != tt.rowH() {
		t.Fatalf("empty tree slot = (%d,%d), want (0,%d)", tt.dropGapRow, tt.dropGapH, tt.rowH())
	}
}
