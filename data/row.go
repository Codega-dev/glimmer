package data

import "github.com/ricochet2200/glimmer/core"

// Row is the per-item payload a paged widget source hands back. It is the
// shared currency between sources (gqlsource, SliceSource) and every
// row-consuming widget: Tree renders one tree row per Row; a bound
// Container stamps one template instance per Row.
//
// The column-shaped fields (Label, Cells, Texts) serve Tree's table
// rendering: Cells is optional per-column display widgets (a nil entry
// falls through to the consumer's default cell), Texts is the raw
// per-column string values an editable consumer commits back. HasKids
// drives hierarchical expansion; Subheader marks non-interactive section
// rows.
//
// Record is the field-keyed raw values of the row ("title" → any), for
// consumers that bind by field name rather than column position — a
// container item template reads Record, not Cells. Sources that serve
// only Trees may leave it nil.
type Row struct {
	Key       Key
	Label     string
	HasKids   bool
	Cells     []core.Widget
	Subheader bool
	Texts     []string
	Record    map[string]any

	// Detail is the row's supporting text — Material 3's two-line list item. The
	// Tree renders it muted beneath the label in column 0 (wrapped, so it
	// grows the row). Mirrors TreeNode.Detail.
	Detail string

	// Icon is an optional leading Material Symbols name rendered before
	// the row's label in the default cell. Resolved through the active
	// icon provider at draw time; empty means no icon. Mirrors
	// TreeNode.Icon.
	Icon string

	// Separator renders the row as a thin horizontal divider instead of a
	// label, and is non-interactive. Mirrors TreeNode.IsSeparator; named
	// for the Row family's Subheader, not the node's Is- prefix.
	Separator bool

	// Disabled marks the row non-interactive: selection and keyboard
	// navigation skip it and it paints dimmed. Mirrors TreeNode.Disabled.
	Disabled bool

	// Dimmed draws the row's text in the theme's muted text colour; unlike
	// Disabled the row stays interactive. Mirrors TreeNode.Dimmed.
	Dimmed bool

	// NoDelete opts the row out of bulk and per-row delete affordances
	// even on a Deletable tree. Mirrors TreeNode.NoDelete.
	NoDelete bool

	// Access is the whole row's access. The zero value (AccessWrite) is
	// writable; AccessRead makes the row read-only; AccessHidden on a
	// whole row behaves as read (a source does not serve a row the
	// person may not see). Mirrors TreeNode.Access.
	Access core.Access

	// FieldAccess holds per-field access, keyed by the field name a
	// column or an item template binds (TreeColumn.Field, the key of
	// Record). A field's access is the most restrictive of Access and
	// its FieldAccess entry; a missing entry is write. Mirrors
	// TreeNode.FieldAccess.
	FieldAccess map[string]core.Access
}
