package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
)

// TreeDesignerHooks is the optional bundle a host installs on a Tree to
// turn on its structure-editing affordances — "add a row", "add a column",
// row and column menus — without bleeding editing chrome into plain
// renders. All zero-value: the widget renders normally.
//
// One bundle covers the whole Tree family (lists, tables, grids) rather than
// each shape declaring its own, so a host writes one set of handlers and
// installs it wherever structure editing applies.
//
// Conventions:
//   - An add-row subscriber (SubscribeAddRow) makes the list render a "+" affordance
//     below the last row and publish on click.
//   - A row-menu subscriber receives right-clicks of rows with
//     the row index and the cursor position so the host can anchor a
//     context menu there.
//   - An add-column subscriber (SubscribeAddColumn) reserves a small "+" slot at the
//     right edge of the header strip and publishes on click. No-op
//     when SuppressHeader is set (a list without a header has no place
//     to anchor the affordance).
//   - A host column-menu subscriber receives right-clicks of column
//     headers with the column index and the cursor position.
//   - InDesigner is a coarse "we're being rendered inside the canvas"
//     flag for any chrome the list might want to suppress in design
//     mode.
type TreeDesignerHooks struct {
	// InDesigner marks the tree as being edited rather than used, so it can
	// suppress chrome that only makes sense in normal use.
	InDesigner bool

	// Affordance events (add row / add column / row menu / filter) are
	// published by the Tree — see SubscribeAddRow, SubscribeAddColumn and
	// the SubscribeDesigner* methods. A host subscribes instead of
	// assigning a field, so several listeners don't clobber each other.

	// CellFromType, when non-nil, lets a host construct cell
	// widgets by typeName — the column's CellType (or a per-cell
	// override) is passed in so the host can map "Button" /
	// "Checkbox" / "ColorField" to its widget factory. Returning nil
	// falls back to the editable-Label default; returning a real
	// widget lets the Data tab's per-column Display pick render every
	// row as the chosen widget without the host writing its own
	// CellFor. Only consulted when a non-empty cell type is in play
	// (column.CellType is set), so existing trees with no CellType
	// stay on the editable-Label path.
	CellFromType func(node *TreeNode, col int, typeName string) core.Widget

	// CellDropdownFor, when non-nil and returning a non-nil descriptor, makes
	// the default cell for (node, col) a compact in-cell ComboBox over the
	// descriptor's option pairs; a committed pick routes through the active
	// mutator's UpdateCell with the option's machine Value (not its label) —
	// the same commit path boolCell's checkbox uses. Returning nil falls
	// through to the CellFromType / editable-Label default. Consulted after
	// CellFromType and the column's own Editor, and before the bool
	// derivation, so an explicit CellType and a declared Choice Editor still
	// win. A static option list belongs in TreeColumn.Editor (EditChoice);
	// keep this hook for options that come from a host at run time (a
	// related table's rows, a state's legal transitions) — and Tree treats
	// them opaquely; when the options are "legal next choices" rather than
	// every value, CellDropdown.Display carries the current value's label
	// so the trigger still shows it. The column sorts by the text the cell
	// shows; the hook is called once per row per in-memory sort pass, so it
	// must be cheap and free of side effects on the row.
	CellDropdownFor func(node *TreeNode, col int) *CellDropdown

	// ExtraColumnMenuItems, when non-nil, lets a host append its own
	// items to the built-in column menu (the one the hover-revealed "⋮"
	// header button and a header right-click open). Returns the items
	// for the given column; Tree appends them after a separator below
	// its own sort / align / cell-type / filter items. Use this for
	// structural actions the grid itself can't own — e.g. the host's
	// "Delete column" / "Add child column".
	ExtraColumnMenuItems func(col int) []menus.MenuItem

	// ColumnTypeOptionsFor, when non-nil, lets the host supply the cell-type
	// option list for a specific column instead of the single global list set
	// via SetColumnTypeOptions. Returning a non-nil slice replaces the global
	// list for that column's picker; returning nil falls back to the global
	// list. Tree treats the values opaquely — a host uses this
	// to offer only the cell types compatible with the column's bound field,
	// without Tree needing to know what "compatible" means.
	ColumnTypeOptionsFor func(col int) []string

	// ColumnFilterOptionsFor, when non-nil and returning a non-empty slice,
	// makes col's filter popup offer those values as an autocomplete dropdown
	// (type-to-filter) instead of a free-text field; the committed
	// ColumnFilter.Value is the chosen option's machine Value. Returning nil/
	// empty falls back to the free-text input. The host fetches the
	// options — a column's enum values, a related table's rows (value=FK id,
	// label=name), or a plain column's distinct values — and Tree treats them
	// opaquely. A relationship column's Value (an id) won't match its cell's
	// displayed label, so its source must apply such a rule itself (a
	// FilteringSource mapping the column to its foreign key).
	ColumnFilterOptionsFor func(col int) []ComboOption
}
