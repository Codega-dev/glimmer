package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TreeVariant selects the Tree family's variant shape. The Tree, Table, and List
// widgets were formerly three distinct types that differed only in this preset
// config plus a few convenience methods; they are now one Tree with a Variant
// and the conveniences folded on (AppendRow, AppendSubheader, SetDense,
// SetCellFor). SetVariant applies the hierarchy + chrome config for the chosen
// mode; the columns a caller authors are otherwise left untouched.
//
// Variants supported (mirrors MUI's table family). The host-facing names
// are Tree / Table / List / Embedded (see registerTreeVariants):
//   - TreeGrid ("Tree"): hierarchical tree — rows nest with expand/collapse
//     carets. The zero value / default.
//   - TreeTable ("Table"): flat multi-column grid — no carets, root hidden (MUI Table).
//   - TreeList ("List"): flat single-column list — one stretch column, no header.
//   - TreeEmbedded: TreeTable dressed for embedding in flowing content (the
//     editor's block-level table): a flat header (no heavy band), a Soft shape
//     so the container corners round, and the default hairline row dividers +
//     hover. A long column title wraps (WrapHeader). The rounded outer frame comes from the Soft shape via
//     theme.ShapeRadius at draw time (see Tree.Draw), not a literal radius.
type TreeVariant int

const (
	TreeGrid TreeVariant = iota
	TreeTable
	TreeList
	TreeEmbedded
)

// SetVariant records v and applies its variant shape (hierarchy, hidden root,
// header, and the single-column layout for the List variant). It re-flattens
// the visible rows so the change takes effect immediately.
func (tt *Tree) SetVariant(v TreeVariant) {
	tt.variant = v
	switch v {
	case TreeEmbedded:
		// Same flat multi-column structure as TreeTable, plus a flat header
		// and a Soft shape so the container corners round (Tree.Draw resolves
		// the outer radius from the shape). Tuned for a table sitting inside
		// editor prose rather than filling a data pane.
		tt.SuppressHierarchy = true
		tt.HideRoot = true
		tt.FlatHeader = true
		tt.WrapHeader = true
		tt.SetShape(render.Soft)
	case TreeTable:
		tt.SuppressHierarchy = true
		tt.HideRoot = true
	case TreeList:
		tt.SuppressHierarchy = true
		tt.HideRoot = true
		tt.SuppressHeader = true
		tt.SetColumns([]TreeColumn{{Width: 0}})
		tt.colCount = 1
	default: // TreeGrid
		tt.SuppressHierarchy = false
		tt.HideRoot = false
	}
	if tt.root == nil {
		tt.SetRoot(&TreeNode{Expanded: true})
	}
	tt.Refresh()
}

// Variant reports the Tree family's current variant shape. Paired with
// SetVariant so the property panel schema treats it as a round-tripped field.
func (tt *Tree) Variant() TreeVariant { return tt.variant }

// ── Conveniences folded from the former List / Table types ────────────────

// AppendRow adds node directly under the root and refreshes the flattened
// visible list. The common "add a flat row" helper (formerly duplicated on
// both List and Table).
func (tt *Tree) AppendRow(node *TreeNode) {
	if tt.root == nil {
		tt.SetRoot(&TreeNode{Expanded: true})
	}
	tt.root.Children = append(tt.root.Children, node)
	tt.Refresh()
}

// AppendSubheader appends a non-interactive section-header row (MUI
// ListSubheader). Subheader rows skip selection / hover.
func (tt *Tree) AppendSubheader(label string) *TreeNode {
	n := &TreeNode{Label: label, IsSubheader: true}
	tt.AppendRow(n)
	return n
}

// SetDense toggles MUI's dense mode by shrinking the per-row vertical padding
// (RowPadV): rowPadDenseV when on, rowPadDefault when off. Rows still fit their
// content — dense trims the breathing room, it does not clip.
func (tt *Tree) SetDense(dense bool) {
	tt.dense = dense
	if dense {
		tt.RowPadV = rowPadDenseV
	} else {
		tt.RowPadV = rowPadDefault
	}
	tt.Repaint()
}

// IsDense reports whether dense mode is active.
func (tt *Tree) IsDense() bool { return tt.dense }

// SetCellFor installs a single-arg cell builder, dropping the column index
// (always 0 for a single-column List). Convenience over the CellFor field.
func (tt *Tree) SetCellFor(fn func(*TreeNode) core.Widget) {
	tt.CellFor = func(n *TreeNode, _ int) core.Widget { return fn(n) }
}
