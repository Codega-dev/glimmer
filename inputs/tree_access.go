package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// rowAccess returns node's whole-row access, with AccessHidden
// downgraded to read: a source does not serve a row the person may
// not see, so a hidden whole row behaves as read. Nil nodes are write.
func rowAccess(node *TreeNode) core.Access {
	if node == nil {
		return core.AccessWrite
	}
	if node.Access == core.AccessHidden {
		return core.AccessRead
	}
	return node.Access
}

// fieldAccess returns the effective access of one field of a row:
// the most restrictive of the row's Access and the field's
// FieldAccess entry; a missing entry is write. A field access of
// AccessHidden stays hidden (only a whole-row hidden is downgraded
// to read). Nil nodes and empty field names are write.
func fieldAccess(node *TreeNode, field string) core.Access {
	if node == nil || field == "" {
		return core.AccessWrite
	}
	acc := rowAccess(node)
	if fa, ok := node.FieldAccess[field]; ok && fa > acc {
		acc = fa
	}
	return acc
}

// cellFieldAccess returns the effective access of the cell at
// (node, col): the column's Field binding when it has one, else the
// positional field name "colN" (so a FieldAccess entry keyed by
// position still applies). Draft rows are always writable.
func (tt *Tree) cellFieldAccess(node *TreeNode, col int) core.Access {
	if node == nil || node == tt.draftNode {
		return core.AccessWrite
	}
	if col >= 0 && col < len(tt.columns) && tt.columns[col].Field != "" {
		return fieldAccess(node, tt.columns[col].Field)
	}
	return fieldAccess(node, "col"+strconv.Itoa(col))
}

// cellWritable reports whether the cell at (node, col) may be edited:
// the Tree's effective access, the row's access and the field's
// access are all write. A hidden field is not writable.
func (tt *Tree) cellWritable(node *TreeNode, col int) bool {
	if node == nil || node == tt.draftNode {
		return true
	}
	if core.EffectiveAccess(tt) != core.AccessWrite {
		return false
	}
	if rowAccess(node) != core.AccessWrite {
		return false
	}
	return tt.cellFieldAccess(node, col) == core.AccessWrite
}

// cellHidden reports whether the cell at (node, col) is hidden by a
// field-level AccessHidden (a whole-row hidden downgrades to read
// and stays visible).
func (tt *Tree) cellHidden(node *TreeNode, col int) bool {
	if node == nil || node == tt.draftNode {
		return false
	}
	return tt.cellFieldAccess(node, col) == core.AccessHidden
}

// lockCell builds the cell for a hidden field: the lock icon in the
// muted text colour and nothing else — no value, no editor.
func (tt *Tree) lockCell(node *TreeNode, col int) core.Widget {
	lbl := NewLabel(tt.cellID(node, col), "")
	lbl.IconName = theme.IconLock
	lbl.IconTint = true
	lbl.IconSize = theme.Active().Tokens.Space(theme.IconUnitSm)
	lbl.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
	lbl.SetSelectable(false)
	return lbl
}

// accessRead reports whether the Tree's effective access (its own or any
// ancestor's, most restrictive) is AccessRead. AccessHidden is handled by
// visibility, not here.
func (tt *Tree) accessRead() bool {
	return core.EffectiveAccess(tt) == core.AccessRead
}

// syncAccess compares the Tree's last seen effective access with the current
// one. On any change it invalidates the cell cache so cells are rebuilt
// editable or read-only for the new access, and — when access becomes read —
// cancels any open cell editor, popup or drag without writing. It reports
// whether the access changed. Called from Layout, Draw, Measure and the
// input handlers, so a parent's SetAccess reaches the Tree through its
// normal frame without the host touching Tree internals.
func (tt *Tree) syncAccess() bool {
	eff := core.EffectiveAccess(tt)
	if !tt.accessInit {
		tt.accessInit = true
		tt.lastAccess = eff
		return false
	}
	if eff == tt.lastAccess {
		return false
	}
	tt.lastAccess = eff
	if eff == core.AccessRead {
		// Cancel open editors before invalidating the cache: the
		// editing Label is dropped from tt.cells by the invalidation.
		tt.cancelEditorsForRead()
	}
	tt.invalidateCellCache()
	tt.Repaint()
	return true
}

// syncAccessRead reports whether the Tree is at read access, syncing
// first so a pending change is applied before the answer is used.
func (tt *Tree) syncAccessRead() bool {
	tt.syncAccess()
	return tt.accessRead()
}

// cancelEditorsForRead drops every in-flight edit without writing: open
// cell editors (label and grid), a header rename, open popups and menus,
// an open insert draft, and any column resize or reorder drag. It runs
// before the cell cache is invalidated, so the still-editing Label is
// still in tt.cells and can be cancelled through it.
func (tt *Tree) cancelEditorsForRead() {
	for _, w := range tt.cells {
		switch c := w.(type) {
		case *Label:
			if c.IsEditing() {
				c.CancelEdit()
			}
		case *ComboBox:
			if c.Expanded() {
				c.Collapse()
			}
		}
	}
	if cell := tt.cursorCell(); cell != nil && cell.IsEditing() {
		cell.CancelEdit()
	}
	tt.CancelColumnRename()
	tt.closeFilterPopup()
	tt.closeBulkEdit()
	if tt.colMenu != nil && tt.colMenu.IsOpen() {
		tt.colMenu.Hide()
	}
	if tt.typeMenu != nil && tt.typeMenu.IsOpen() {
		tt.typeMenu.Hide()
	}
	if tt.actionsFold.menu != nil && tt.actionsFold.menu.IsOpen() {
		tt.actionsFold.menu.Hide()
	}
	tt.actionsFold.menuRow = nil
	tt.draftBlurPending = false
	if tt.drafting {
		tt.endDraft()
	}
	tt.resizingCol = -1
	tt.reorderCol = -1
	tt.reorderActive = false
	tt.pressHandleNode = nil
	tt.dropTargetRow = -1
	tt.dropGapRow = -1
}
