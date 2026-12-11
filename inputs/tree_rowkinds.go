package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Row-kind chips and level-aware draft placeholders.
//
// When RowKinds names each nesting depth ("Class", "Domain", "Strata"),
// rows paint a small kind chip leading the label and the insert draft
// offers "Add {kind}…" for the level being added to — so the tree names
// its own levels instead of requiring the user to know them. Both are
// off when RowKinds is empty, and neither touches the column model,
// sorting, selection, or editing: chips are paint plus lead reservation,
// placeholders are draft-cell text.

// levelNamer is the optional source side of the RowKinds default: a source whose
// depths are named (ChainedSource levels) lets the chip and the "Add {kind}…"
// draft name themselves.
type levelNamer interface{ LevelNames() []string }

// rowKinds is the effective kind list: the consumer's RowKinds when set,
// else the bound source's level names, else none.
func (tt *Tree) rowKinds() []string {
	if len(tt.RowKinds) > 0 {
		return tt.RowKinds
	}
	if n, ok := tt.source.(levelNamer); ok {
		return n.LevelNames()
	}
	return nil
}

// kindIndexOf maps a node to its RowKinds index: rendered depth with the
// root row itself excluded. -1 means no kind (the root, an unnamed depth,
// or kinds disabled).
func (tt *Tree) kindIndexOf(node *TreeNode) int {
	kinds := tt.rowKinds()
	if len(kinds) == 0 || node == nil {
		return -1
	}
	d := tt.visualDepth(node)
	if !tt.HideRoot {
		d--
	}
	if d < 0 || d >= len(kinds) {
		return -1
	}
	return d
}

// rowKind returns the kind name for node, or "" when it takes none.
func (tt *Tree) rowKind(node *TreeNode) string {
	kinds := tt.rowKinds()
	if i := tt.kindIndexOf(node); i >= 0 {
		return kinds[i]
	}
	return ""
}

// kindBadgeW reserves the chip width: small-face text plus horizontal
// pads in Space multiples, like every other metric here. 0 without a kind.
func (tt *Tree) kindBadgeW(node *TreeNode) int {
	kind := tt.rowKind(node)
	if kind == "" {
		return 0
	}
	tok := theme.Active().Tokens
	return render.MeasureUITextWidthSmall(kind) + 2*tok.Space(1)
}

// kindBadgeFull is the lead the chip costs: its width plus the separator
// pad before the label. Added to the column-0 lead by measure and layout
// (never by caret or guide math, which address pre-chip positions).
func (tt *Tree) kindBadgeFull(node *TreeNode) int {
	if tt.rowKind(node) == "" {
		return 0
	}
	return tt.kindBadgeW(node) + tt.cellPad()
}

// paintRowKind draws the depth chip for node: a muted pill leading the
// label, positioned from the same base lead the layout uses so chip and
// label can never drift. Call after the caret, before the cells —
// alongside the other row chrome, never touching widget structure, so
// editing, selection, and focus keep working exactly as before.
func (tt *Tree) paintRowKind(rowsTarget canvas.Surface, node *TreeNode, rowY, rowH int) {
	kind := tt.rowKind(node)
	if kind == "" {
		return
	}
	tok := theme.Active().Tokens
	pad := tt.cellPad()
	// Same flags the layout used, or chip and label drift: checkbox and
	// indent presence, never the badge itself.
	indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
	cbLead := tt.selectionSlot()
	bx := tt.Bounds().X + tt.col0LeadOffset(node, cbLead, indentCol0) + pad
	bw := tt.kindBadgeW(node)
	bh := render.UITextHeightSmall + 2*tok.Space(1)
	if bh > rowH {
		bh = rowH
	}
	by := rowY + (rowH-bh)/2
	render.DrawRoundedFilled(rowsTarget, render.Rect{X: bx, Y: by, W: bw, H: bh}, bh/2, tok.SurfaceVariant)
	render.DrawUITextSmall(rowsTarget, kind, bx+pad,
		by+(bh-render.UITextHeightSmall)/2+render.UITextBaselineSmall, tok.OnSurfaceVariant)
}

// draftParent resolves where a committed draft lands: the selected row on
// nesting trees, else the root. Shared by commitDraft and the draft
// placeholder, so the hint always names the real destination. A flat
// (hierarchy-suppressed) tree always adds at root level even with a
// selection — nesting an invisible child under a caretless row would
// strand it.
func (tt *Tree) draftParent() *TreeNode {
	if tt.SuppressHierarchy {
		return nil
	}
	return tt.SelectedNode()
}

// draftTargetKind names the level a draft would add to ("Class"): the
// selected row's children's kind, or the top level with no selection.
// "" when the target level is unnamed (kinds off, or deeper than named).
func (tt *Tree) draftTargetKind() string {
	kinds := tt.rowKinds()
	if len(kinds) == 0 {
		return ""
	}
	idx := 0
	if p := tt.draftParent(); p != nil {
		idx = tt.kindIndexOf(p) + 1
	}
	if idx < 0 || idx >= len(kinds) {
		return ""
	}
	return kinds[idx]
}

// refreshDraftPlaceholders re-labels the draft cells for the current
// target: the name cell offers "Add {kind}…", other columns keep their
// titles. Called when a draft opens and from Update while one is open,
// so keyboard or programmatic selection moves under an open draft
// retarget the hint. Skips work when the target hasn't moved.
func (tt *Tree) refreshDraftPlaceholders() {
	if tt.draftNode == nil || len(tt.columns) == 0 {
		return
	}
	kind := tt.draftTargetKind()
	if kind == tt.lastDraftKind {
		return
	}
	tt.lastDraftKind = kind
	for col := range tt.columns {
		if col >= len(tt.draftNode.Cells) {
			break
		}
		ti, ok := tt.draftNode.Cells[col].(*TextInput)
		if !ok {
			continue
		}
		ph := tt.columns[col].Title
		if col == 0 && kind != "" {
			ph = "Add " + kind + "…"
		}
		ti.SetPlaceholder(ph)
	}
}
