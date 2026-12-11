package selection

// Mode controls how clicks affect the Selected set on a widget that
// renders a list of options.
type Mode int

const (
	// Single keeps at most one entry selected. The most recent click
	// replaces the prior selection (Radio-style; MUI exclusive
	// ToggleButton).
	Single Mode = iota

	// Multi treats each entry as an independent toggle. Adds Ctrl-
	// toggle / Shift-range semantics where the host widget supports
	// them (Tree); plain Checkbox just toggles each row.
	Multi

	// None disables click-driven selection entirely. Useful for read-
	// only lists or context menus where the rows act as buttons rather
	// than selectable items.
	None
)

// Style controls how a selected row is visualised. Independent of Mode
// (which decides who CAN be selected).
type Style int

const (
	// Fill paints a tonal SecondaryContainer fill across the selected
	// row. Material 3 List default.
	Fill Style = iota

	// Checkbox renders a leading checkbox in column 0 (left of the
	// caret / cell content) that mirrors the row's Selected state. The
	// row fill is still applied when selected. MUI Table's
	// `checkboxSelection` prop.
	Checkbox

	// CheckboxOnHover reserves the same leading column-0 slot as Checkbox,
	// so nothing moves when a box appears, but shows a row's box only when
	// it is useful: the row is hovered, holds the visible keyboard cursor,
	// is selected, or would be indeterminate (some but not all of its
	// descendants selected). Once two or more rows are selected every
	// selectable row shows its box. The header select-all box shows while
	// the pointer is over the header strip, or once two or more rows are
	// selected. A box that is not shown is neither drawn nor hit-tested.
	// Suited to data tables where selecting is occasional; Checkbox stays
	// the choice for short option lists that need every box visible.
	CheckboxOnHover
)
