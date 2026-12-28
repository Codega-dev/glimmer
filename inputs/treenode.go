package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// Expand/collapse indicator icons — MUI Material Symbols names.
const (
	chevronExpandedIcon  = "expand_more"
	chevronCollapsedIcon = "chevron_right"
)

// chevronIconSize is the size of the indicator and of the slot it stands in.
func chevronIconSize() int { return theme.Active().Tokens.Space(theme.IconUnitSm) }

// addRowHeight is the minimum height of the top band that hosts the "Add row"
// button with an add subscriber. Smaller than a regular row so the
// affordance reads as chrome, not content.
const addRowHeight = 28

// unboundedMeasureW is the width handed to Measure when a widget has no bounds
// yet and we want its natural, un-wrapped size — wide enough that nothing wraps,
// so the answer is content-driven rather than a degenerate stacked column.
const unboundedMeasureW = 4096

// trailingSlotMult is the width of the slot reserved at the grid's right edge
// for a trailing affordance, as a Space multiple (28px at the default unit):
// the header's designer "+ Add column" button and the body rows' per-row trash
// (Deletable under ActionsRevealAlways). Both occupy the same X span, one in
// the header strip and one in the body. See Tree.trailingReserveW.
const trailingSlotMult = 7.0

// deleteIconSize is the rendered size of the trash glyph in the per-row
// "✕" delete affordance. Matches IconUnitSm so the hover-revealed action
// reads at the same visual weight as the chrome-sized "+ Add row" / "+ Add
// column" affordances above it — the IconUnitMd default (20dp) looked
// noticeably heavier than the surrounding host chrome.
func deleteIconSize() int { return theme.Active().Tokens.Space(theme.IconUnitSm) }

// TreeNode is a single node in a Tree. Children may be supplied
// up-front or loaded on demand: a node with HasUnloadedChildren=true
// renders an expand caret and triggers Tree.Loader the first
// time it's expanded.
//
// Children / Cells / Texts stay exported so the `&TreeNode{...}`
// construction pattern keeps working in tests and screenshot
// scaffolding. After a node is attached to a Tree, the SetChildren /
// AppendChild / RemoveChild helpers are the supported way to mutate
// the subtree at runtime — they walk to the owning Tree and refresh
// its flatten / cells cache so the visible list stays in step. Direct
// post-attach mutation of Children leaves Tree.cells stale; nothing
// at the type level enforces this, so the rule is: use the literal
// form for initial construction, the setters for later edits.
//
// **invariant:** owner is nil for detached nodes and non-nil once the
// node has been added to a Tree via SetRoot or AppendChild; parent is
// nil only for the tree root.
type TreeNode struct {
	Label    string
	Children []*TreeNode
	Expanded bool

	// Detail is the row's supporting text — Material 3's two-line list item: the
	// Label is the headline, this is the muted line beneath it. Rendered in
	// column 0 only (the label column) and WRAPPED, so a long supporting
	// line grows its row instead of ellipsizing into unreadability; the Tree
	// already sizes rows from their cells. Empty leaves the row single-line.
	//
	// It is a property of the row, not of a column, which is why it lives
	// here rather than in Texts: a menu item explaining itself, a dropdown
	// option carrying its doc comment, and a file row showing its path are
	// all the same shape.
	Detail string

	// owner is the Tree this node belongs to. Set by Tree.SetRoot (which
	// walks the subtree) and by AppendChild on a child. Nil for nodes
	// not yet attached to a tree. Setters use this to find the Tree
	// whose Refresh / invalidateCellCache they must call on mutation.
	owner  *Tree
	parent *TreeNode

	// Cells holds per-column UI widgets when this node renders inside a
	// Tree with multiple columns. Indexed by column;
	// len(Cells) <= len(Columns). A nil entry means "fall through to
	// CellFor for this cell" (or to the default editable-Label cell
	// driven by Label/Texts when CellFor is unset).
	Cells []core.Widget

	// Texts holds per-column string content for the default cell renderer
	// (the fallback used when both Cells[col] and CellFor are nil). Col 0
	// always reads from Label so existing callers don't need to populate
	// Texts to see a row label; cols > 0 read from Texts[col]. Sparse:
	// callers can leave the slice nil or shorter than len(Columns), and
	// the default renderer treats missing slots as empty. Grown on commit
	// when the in-place cell editor writes to a slot past the current
	// length.
	Texts []string

	// Record holds the row's field-keyed raw values ("label" → any),
	// mirrored from data.Row.Record by a source-mode Tree. It is the seam
	// for *field-keyed* columns: when a TreeColumn sets Field, the default
	// cell (and the CellFromType hook) read Record[column.Field] instead of
	// the position-indexed Texts[col] — so the same rows drive whatever
	// subset / ordering of columns a consumer authors, rather than a fixed
	// positional layout. Nil for positional trees (the default), leaving
	// existing Texts/Cells behaviour untouched. See Tree.CellRawValue.
	Record map[string]any

	// HasUnloadedChildren makes the caret render even when Children is
	// empty. The Loader callback populates Children on first expand and
	// the flag is then cleared. Useful for filesystem trees, large DB
	// trees, etc.
	HasUnloadedChildren bool

	// hasKids records whether the row has (or may have) children,
	// independent of whether they are loaded right now. Set from Row.HasKids
	// by the source adapter; static trees leave it false and rely on
	// Children / HasUnloadedChildren as before. It keeps the caret (and the
	// indent reservation behind it) on an expanded sourced row whose page
	// is loaded — clearing HasUnloadedChildren on expand must not read as
	// "has no children".
	hasKids bool

	// Dimmed draws this row's Tree-built default label and text-parts cells
	// in the theme's muted text colour (OnSurfaceVariant). The row stays
	// selectable and focusable, unlike Disabled, which outranks it. A
	// non-zero row text colour (Tree.RowTextColor) outranks it too. Cells a
	// host supplies keep their own styling.
	Dimmed bool

	// IsSubheader marks this node as a section header (MUI ListSubheader).
	// Tree paints these with ListViewStyles.Subheader and skips
	// selection / hover state for them. Used by List to insert
	// non-interactive grouping rows between content rows.
	IsSubheader bool

	// Icon is an optional leading Material Symbols name rendered before the
	// row's label in the default cell (Material 3 list-item leading icon). Resolved
	// through theme.Active().Icons at draw time; empty means no icon. Menu
	// rows, file rows, and icon-prefixed list items use this instead of a
	// bespoke cell.
	Icon string

	// IsSeparator renders the row as a thin horizontal divider (Material 3 menu /
	// list divider) instead of a label, and is non-interactive. Callers also
	// set Disabled on separator nodes so selection / hover / activation skip
	// them through the existing Disabled guards.
	IsSeparator bool

	// IsPlaceholder marks this node as a synthetic skeleton row for an
	// index whose data has not arrived yet. Tree's Source-mode flatten
	// emits these for not-yet-loaded rows; Draw paints a dim skeleton
	// strip in place of the cells, and Layout / cellFor / selection
	// short-circuit for them. Never set by callers — the Source-mode
	// adapter owns the flag.
	IsPlaceholder bool

	// Disabled marks this node as non-interactive: selection clicks and
	// keyboard navigation skip it, the row paints at reduced opacity, and
	// (when the selection slot is reserved — SelectionCheckbox, or
	// SelectionCheckboxOnHover while the row's box is shown) the row's
	// Checkbox is rendered with Enabled=false. Mirrors MUI TreeView's per-item
	// `disableSelection` semantics.
	Disabled bool

	// NoDelete opts this node out of the per-row trailing "✕" affordance
	// (and the Delete/Backspace key path) even when the owning Tree has
	// Deletable=true. Use for action rows ("Add handler…") and section
	// rows whose deletion would be meaningless. Default false (node is
	// deletable when the Tree is).
	NoDelete bool

	// Access is the whole row's access, mirrored from data.Row.Access
	// by a source-mode Tree. The zero value (AccessWrite) is writable;
	// AccessRead makes the row read-only; AccessHidden on a whole row
	// behaves as read.
	Access core.Access

	// FieldAccess holds per-field access, mirrored from
	// data.Row.FieldAccess, keyed by the field name a column binds
	// (TreeColumn.Field). A field's access is the most restrictive of
	// Access and its FieldAccess entry; a missing entry is write.
	FieldAccess map[string]core.Access

	// permApplied records the column permutation currently applied to this
	// node's cell data (nil = record order). Source-mode column moves
	// permute materialised rows in place; the adapter un-permutes through
	// this before applying fresh row data so partial updates can't double-
	// permute. Managed by the Tree, never set by callers.
	permApplied []int
}

// SetChildren replaces n's child list and refreshes the owning Tree.
// Use this instead of direct Children assignment when the node is
// already attached — direct assignment leaves Tree.cells stale.
func (n *TreeNode) SetChildren(children []*TreeNode) {
	n.Children = children
	for _, c := range children {
		c.adopt(n, n.owner)
	}
	n.refreshOwner()
}

// adopt wires this node's parent / owner pointers and recurses through its whole
// subtree, the way Tree.adoptSubtree does for SetRoot.
//
// Recursing is the point. A caller assembles a subtree as a literal and hands it
// over in one call, so wiring only the node passed in leaves every descendant
// with a nil owner — and a nil owner means refreshOwner does nothing, so a later
// AppendChild through a grandchild mutates the model and never reaches the Tree.
// The node's own invariant ("owner is non-nil once the node has been added to a
// Tree") is what makes that a defect rather than a caveat.
func (n *TreeNode) adopt(parent *TreeNode, owner *Tree) {
	if n == nil {
		return
	}
	n.parent = parent
	n.owner = owner
	for _, c := range n.Children {
		c.adopt(n, owner)
	}
}

// AppendChild appends c to n.Children and refreshes the owning Tree.
// Wires c's parent / owner pointers so future mutations on c also
// route through the right Tree.
func (n *TreeNode) AppendChild(c *TreeNode) {
	if c == nil {
		return
	}
	c.adopt(n, n.owner)
	n.Children = append(n.Children, c)
	n.refreshOwner()
}

// RemoveChild drops c from n.Children (no-op if c isn't present) and
// refreshes the owning Tree. Cleans up c's parent pointer.
func (n *TreeNode) RemoveChild(c *TreeNode) {
	for i, child := range n.Children {
		if child == c {
			n.Children = append(n.Children[:i], n.Children[i+1:]...)
			c.parent = nil
			n.refreshOwner()
			return
		}
	}
}

// refreshOwner triggers a refresh on the owning Tree (when attached).
// Both flatten/visible caches and the per-column cell cache are
// invalidated, since structural mutation can affect either.
func (n *TreeNode) refreshOwner() {
	if n.owner == nil {
		return
	}
	n.owner.invalidateCellCache()
	n.owner.refresh()
}
