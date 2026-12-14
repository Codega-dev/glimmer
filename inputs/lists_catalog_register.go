package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// treeSelectedRowOutput is the bindable output every Tree-family widget
// (Tree, Table, List) shares: the selected row's DataSource key, readable via
// SelectedRowKey() and observable via the nullary SubscribeSelectionChanged.
// It is the operand a master-detail binding reads — the selected master row
// feeds the detail query's filter.
var treeSelectedRowOutput = catalog.BindOutput{
	Field: "selectedRow", Type: "string",
	Accessor: "SelectedRowKey", Subscribe: "SubscribeSelectionChanged", EventArg: "*TreeNode",
}

// treeSelectedCountOutput is the bindable selection-size operand: the
// number of currently-selected rows, readable via SelectionCount() and
// observable via SubscribeSelectionCountChanged. A trailing action bar's
// visibility (and a "Delete (N)" label) reads this, while the rows
// themselves are read via SelectedNodes() at execution time.
var treeSelectedCountOutput = catalog.BindOutput{
	Field: "selectedCount", Type: "int",
	Accessor: "SelectionCount", Subscribe: "SubscribeSelectionCountChanged", EventArg: "int",
}

// treeActivatedRowOutput is the activation counterpart to treeSelectedRowOutput:
// the most-recently-activated row's DataSource key, readable via
// ActivatedRowKey() and observable via SubscribeActivated. It is the operand a
// detail record binding reads so double-clicking a master row re-fetches the
// detail query — the "open the row" master-detail flow, distinct from the
// "follow the selection" flow selectedRow drives.
var treeActivatedRowOutput = catalog.BindOutput{
	Field: "activatedRow", Type: "string",
	Accessor: "ActivatedRowKey", Subscribe: "SubscribeActivated", EventArg: "RowActivated",
}

// treeActionRowOutput is the action-button counterpart to
// treeActivatedRowOutput: the key of the row whose action-column button was
// most recently clicked, readable via ActionRowKey() and observable via
// SubscribeRowAction. A record binding reads it so clicking a row's button
// populates a detail widget or a dialog opened by the same click.
var treeActionRowOutput = catalog.BindOutput{
	Field: "actionRow", Type: "string",
	Accessor: "ActionRowKey", Subscribe: "SubscribeRowAction", EventArg: "RowActionEvent",
}

// treeRowActionSignal fires when an action-column button is clicked, delivering
// the RowActionEvent (clicked column index + row snapshot). Its ParamType is
// the whole event struct so an ungated wire still compiles against
// SubscribeRowAction; the Case below is how a consumer scopes a wire to one
// column's button. The actionRow output carries the data-flow half.
var treeRowActionSignal = catalog.SignalEntry{
	Name: "RowAction", ParamType: "RowActionEvent",
	// One publish point for every action-column button; Col says which column
	// fired. A per-column wire guards on Col and receives Row, sharing the
	// RowActivated handler signature with Activated and RowClicked.
	Case: &catalog.SignalCase{Field: "Col", Param: "Row", ParamType: "RowActivated"},
}

// treeDeleteSelectedMethod is the wireable bulk-delete method a trailing
// action bar's button targets: DeleteSelected() drops the live selection
// through the same per-row path as DeleteRow. Nullary, so a Button's
// Clicked signal wires straight to it with no payload shaping.
var treeDeleteSelectedMethod = catalog.MethodEntry{Name: "DeleteSelected"}

// treeSelectionCountSignal fires with the new selection size on every
// selection transition. Backed by SubscribeSelectionCountChanged.
var treeSelectionCountSignal = catalog.SignalEntry{Name: "SelectionCountChanged", ParamType: "int"}

// treeDeleteRowMethod is the wireable delete method an action column's button
// targets to drop its own row: DeleteRow(RowActivated) removes the payload's
// node through the same path as the built-in ✕ — also wireable from the
// Activated signal (double-click a row to delete it).
var treeDeleteRowMethod = catalog.MethodEntry{Name: "DeleteRow", ParamTypes: []string{"RowActivated"}}

// treeReloadMethod is the wireable data-refresh method every Tree-family
// widget exposes: a nullary Reload() a connector can target from a Button's
// Clicked signal to re-fetch the bound query.
var treeReloadMethod = catalog.MethodEntry{Name: "Reload"}

// treeCreateMethod is the wireable insert method: a nullary Create() a
// connector targets from a Button's Clicked signal to run the table's authored
// create binding (read the create-form widgets, insert, reload).
var treeCreateMethod = catalog.MethodEntry{Name: "Create"}

// treeDeleteErrorSignal is the error event every Tree-family widget publishes
// when a row delete mutation fails. The payload is the error string, so
// connectors can route it to an Alert or Label via SubscribeDeleteError.
var treeDeleteErrorSignal = catalog.SignalEntry{Name: "DeleteError", ParamType: "string"}

// treeSelectionSignal fires when the selected row changes, delivering the new
// current selection (*TreeNode, nil when cleared). Surfacing it as a connection
// Signal (not just the data-binding Output) lets the connection tab wire
// selection to a handler that takes the selected node. Backed by
// SubscribeSelectionChanged.
var treeSelectionSignal = catalog.SignalEntry{Name: "SelectionChanged", ParamType: "*TreeNode"}

// treeRowSignalFields / treeRowSignalRecord declare the projectable surface of
// the RowActivated payload: the scalar fields a wire can thread into a handler
// argument in place of the whole struct, and the path to the row's field-keyed
// record so a wire can thread one bound column's value. Key casts through
// string because RowKey is a defined type over string. Shared by every
// row-level signal that delivers RowActivated.
var treeRowSignalFields = []catalog.SignalField{
	{Name: "Key", Type: "string", Cast: "string"},
	{Name: "Label", Type: "string"},
}

const treeRowSignalRecord = "Node.Record"

// treeActivationSignal fires when a row is activated (double-click, Enter, or
// single-click in menu/dropdown mode), delivering the RowActivated payload.
// Surfacing it as a connection Signal lets the connection tab wire activation
// to a nullary slot (a dialog's Open) for the control-flow half of the
// master-detail-in-a-dialog pattern, while the activatedRow output carries the
// data-flow half. Backed by SubscribeActivated.
var treeActivationSignal = catalog.SignalEntry{
	Name: "Activated", ParamType: "RowActivated",
	Fields: treeRowSignalFields, Record: treeRowSignalRecord,
}

// treeRowClickedSignal fires on every primary-button click that operates on a
// row as a row (guards and payload documented on SubscribeRowClicked). It is
// the single-click half of a click/double-click handler pair: SelectionChanged
// can't serve that role (no re-fire on the selected row, fires from the
// keyboard) and Activated is the double-click half. Backed by
// SubscribeRowClicked.
var treeRowClickedSignal = catalog.SignalEntry{
	Name: "RowClicked", ParamType: "RowActivated",
	Fields: treeRowSignalFields, Record: treeRowSignalRecord,
}

// treeRowsChangedSignal fires after every row mutation the Tree performs or
// applies, delivering the RowsChanged event (what happened, which row, at
// which depth). Surfacing it as a connection Signal lets the connection tab
// wire row changes to a handler. Backed by SubscribeRowsChanged.
var treeRowsChangedSignal = catalog.SignalEntry{Name: "RowsChanged", ParamType: "RowsChanged"}

// treeEmptyCatalog returns the Tree's four empty-state FieldSpecs and the
// EmptyAction signal entry through the shared emptySlotCatalog, so every
// empty-state owner meets the same names, labels, defaults and order. The
// signal fires when the action button of the Tree's empty state is clicked
// (the state shows only while EmptyTitle is set and the Tree lists no rows;
// the button only while EmptyAction is set). Nullary, backed by
// SubscribeEmptyAction: a wire typically opens the create flow.
func treeEmptyCatalog() ([]catalog.FieldSpec, catalog.SignalEntry) {
	return emptySlotCatalog(treeEmptyIconDefault,
		func(w core.Widget) any { return w.(*Tree).EmptyIcon },
		func(w core.Widget, v any) { tt := w.(*Tree); tt.EmptyIcon = v.(string); tt.Repaint() },
		func(w core.Widget) any { return w.(*Tree).EmptyTitle },
		func(w core.Widget, v any) { tt := w.(*Tree); tt.EmptyTitle = v.(string); tt.Repaint() },
		func(w core.Widget) any { return w.(*Tree).EmptyHint },
		func(w core.Widget, v any) { tt := w.(*Tree); tt.EmptyHint = v.(string); tt.Repaint() },
		func(w core.Widget) any { return w.(*Tree).EmptyAction },
		func(w core.Widget, v any) { tt := w.(*Tree); tt.EmptyAction = v.(string); tt.Repaint() },
	)
}

func treeSpec() catalog.Widget {
	_, treeEmptyActionSignal := treeEmptyCatalog()
	return catalog.Widget{
		Name:        "Tree",
		Summary:     "Rows of arbitrary widget cells, in three variants: a hierarchical Tree (expand/collapse carets), a flat multi-column Table, or a flat single-column List. Pick the shape with the Variant field.",
		Category:    "inputs",
		Constructor: "NewTree",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeRows,
		Outputs:     []catalog.BindOutput{treeSelectedRowOutput, treeSelectedCountOutput, treeActivatedRowOutput, treeActionRowOutput},
		Signals:     []catalog.SignalEntry{treeSelectionSignal, treeSelectionCountSignal, treeRowClickedSignal, treeActivationSignal, treeRowActionSignal, treeRowsChangedSignal, treeDeleteErrorSignal, treeEmptyActionSignal},
		Methods:     []catalog.MethodEntry{treeReloadMethod, treeCreateMethod, treeDeleteRowMethod, treeDeleteSelectedMethod},
		New:         func(id string) core.Widget { return NewTable(id) },
		Fields:      treeFields(),
		Features:    treeFeatures(),
		Style:       treeStyle(),
		// ChildKinds declares the virtual cell child: the painted body
		// cells' border treatment, ink, and gap live here — not in Style
		// — so cell chrome is addressable only as descendant style. The
		// specs' closures assert *Tree: the kind is a lens over the
		// owner's fields, sharing them with no copy.
		ChildKinds: []catalog.ChildKind{
			{
				Name:    "TreeCell",
				Summary: "Painted body cells: border treatment, border ink, and inter-chip gap.",
				Specs: []catalog.FieldSpec{
					{
						Name: "CellBorder", Label: "Cell border",
						Type: catalog.FieldEnum, Default: CellBorderNone, Options: cellBorderOptions,
						Doc: "Per-cell border treatment: None (grid rules separate cells), Solid hairline, or Dashed hairline chips.",
						Get: func(w core.Widget) any { return w.(*Tree).CellBorder },
						Set: func(w core.Widget, v any) { w.(*Tree).CellBorder = v.(TreeCellBorder); w.(*Tree).Repaint() },
					},
					{
						Name: "CellBorderColor", Label: "Cell border color",
						Type: catalog.FieldColor, Default: theme.ColorValue{},
						Doc: "Per-cell border ink (unset = the Outline container tone).",
						Get: func(w core.Widget) any { return w.(*Tree).effCellBorderColor() },
						Set: func(w core.Widget, v any) { w.(*Tree).CellBorderColor = v.(theme.ColorValue); w.(*Tree).Repaint() },
					},
					{
						Name: "CellGap", Label: "Cell gap",
						Type: catalog.FieldInt, Default: 0,
						Doc: "Breathing room between adjacent cell chips, as a spacing-grid multiple (0 = flush grid-table look).",
						Get: func(w core.Widget) any { return w.(*Tree).CellGap },
						Set: func(w core.Widget, v any) { w.(*Tree).CellGap = v.(int); w.(*Tree).Repaint() },
					},
				},
			},
		},
		// The Tree tags no StyleRoles (cells are paint, not widgets), but
		// the "cell" role names the virtual child for variant authors and
		// the host's role picker.
		ChildRoles: []catalog.ChildRole{
			{Name: "cell", Summary: "Painted body cells (virtual — the Tree maps this role to itself)."},
		},
	}
}

// treeFields lists the Tree's data properties: per-instance values a binding
// can feed.
func treeFields() []catalog.FieldSpec {
	emptyFields, _ := treeEmptyCatalog()
	out := []catalog.FieldSpec{
		{
			Name: "TotalsLabel", Label: "Totals label",
			Type: catalog.FieldString, Default: "Total",
			Doc: "Caption the totals row shows in its first column without an Aggregate (empty shows none).",
			Get: func(w core.Widget) any { return w.(*Tree).TotalsLabel },
			Set: func(w core.Widget, v any) { tt := w.(*Tree); tt.TotalsLabel = v.(string); tt.Repaint() },
		},
	}
	return append(out, emptyFields...)
}

func treeFeatures() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "Variant", Label: "Variant",
			Type: catalog.FieldEnum, Default: TreeTable,
			Doc: "variant shape: Tree (hierarchical, expand/collapse carets), Table (flat multi-column), or List (flat single-column, no header). Sets hierarchy + chrome to match.",
			Get: func(w core.Widget) any { return w.(*Tree).Variant() },
			Set: func(w core.Widget, v any) { w.(*Tree).SetVariant(v.(TreeVariant)) },
		},
		{
			Name: "SuppressHierarchy", Label: "Suppress hierarchy",
			Type: catalog.FieldBool, Default: false,
			Doc: "Hide caret and indent reservation in column 0.",
			Get: func(w core.Widget) any { return w.(*Tree).SuppressHierarchy },
			Set: func(w core.Widget, v any) { w.(*Tree).SuppressHierarchy = v.(bool) },
		},
		{
			Name: "HideRoot", Label: "Hide root",
			Type: catalog.FieldBool, Default: false,
			Doc: "Hide the Root node itself from the flattened visible list.",
			Get: func(w core.Widget) any { return w.(*Tree).HideRoot },
			Set: func(w core.Widget, v any) { w.(*Tree).HideRoot = v.(bool) },
		},
		{
			Name: "Selection", Label: "Selection mode",
			Type: catalog.FieldEnum, Default: SelectionSingle,
			Doc: "Single or multi selection model.",
			Get: func(w core.Widget) any { return w.(*Tree).Selection },
			Set: func(w core.Widget, v any) { w.(*Tree).Selection = v.(SelectionMode) },
		},
		{
			Name: "Deletable", Label: "Deletable rows",
			Type: catalog.FieldBool, Default: false,
			Doc: "Allow rows to be removed via the trailing remove button or Delete key.",
			Get: func(w core.Widget) any { return w.(*Tree).Deletable },
			Set: func(w core.Widget, v any) { w.(*Tree).Deletable = v.(bool) },
		},
		{
			Name: "Insertable", Label: "Inline add row",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a pinned editable \"+ new row\"; committing it inserts through the active mutator.",
			Get: func(w core.Widget) any { return w.(*Tree).Insertable },
			Set: func(w core.Widget, v any) { w.(*Tree).Insertable = v.(bool) },
		},
		{
			Name: "Editable", Label: "Edit labels in place",
			Type: catalog.FieldBool, Default: false,
			Doc: "A list with no columns: double-click a row's label to edit it. A table's columns edit through each column's Editor; this switch does nothing there.",
			Get: func(w core.Widget) any { return w.(*Tree).Editable },
			Set: func(w core.Widget, v any) { w.(*Tree).Editable = v.(bool) },
		},
		{
			Name: "Pagination", Label: "Pagination",
			Type: catalog.FieldEnum, Default: PaginationOff,
			Options: paginationModeOptions,
			Doc:     "Footer paging chrome over the root window (Source mode only; static trees ignore it): Off keeps auto-window-on-scroll, Footer reserves a sticky Previous / Next band paging by PageLimit.",
			Get:     func(w core.Widget) any { return w.(*Tree).Pagination },
			Set:     func(w core.Widget, v any) { w.(*Tree).SetPagination(v.(PaginationMode)) },
		},
		{
			Name: "PageLimit", Label: "Rows per page",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Page size for Footer pagination (and the Source fetch window); 0 uses the default of 64. Changing it returns to page 1.",
			Get: func(w core.Widget) any { return w.(*Tree).PageLimit },
			Set: func(w core.Widget, v any) { tt := w.(*Tree); tt.PageLimit = v.(int); tt.Repaint() },
		},
		{
			Name: "ShowSort", Label: "Show sort",
			Type: catalog.FieldBool, Default: false,
			Doc: "Surface the in-grid sort affordance — a header click sorts and the column menu gains Sort items.",
			Get: func(w core.Widget) any { return w.(*Tree).ShowSort },
			Set: func(w core.Widget, v any) { w.(*Tree).ShowSort = v.(bool) },
		},
		{
			Name: "ShowFilter", Label: "Show filter",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a per-column funnel that opens a filter popover.",
			Get: func(w core.Widget) any { return w.(*Tree).ShowFilter },
			Set: func(w core.Widget, v any) { w.(*Tree).ShowFilter = v.(bool) },
		},
		{
			Name: "ResizableColumns", Label: "Resizable columns",
			Type: catalog.FieldBool, Default: false,
			Doc: "Let the user drag any column divider to resize it, regardless of each column's own Resizable flag. Per-column Resizable stays the code-level seam for granular widths.",
			Get: func(w core.Widget) any { return w.(*Tree).ResizableColumns },
			Set: func(w core.Widget, v any) { w.(*Tree).ResizableColumns = v.(bool) },
		},
		{
			Name: "RowReorder", Label: "Reorderable rows",
			Type: catalog.FieldEnum, Default: RowReorderOff,
			Doc: "Let the user drag a row handle to reorder rows: Off, Flat (sibling reorder), or Hierarchical (also reparent onto another row). A source-backed tree also needs a MoveSource to persist the move, or the handle stays hidden.",
			Get: func(w core.Widget) any { return w.(*Tree).RowReorder },
			Set: func(w core.Widget, v any) { w.(*Tree).RowReorder = v.(RowReorderMode) },
		},
		{
			Name: "ActionsOverflow", Label: "Row actions overflow",
			Type: catalog.FieldEnum, Default: ActionsOverflowNever,
			Options: actionsOverflowOptions,
			Doc:     "Whether action columns (cell type \"action\", or a Button cell template) stay one button per action or fold into one trailing overflow (more) column whose menu lists them by label: Never keeps them, Narrow folds when the grid cannot fit them beside its data columns and unfolds when it can, Always is the dense preset.",
			Get:     func(w core.Widget) any { return w.(*Tree).ActionsOverflow },
			Set:     func(w core.Widget, v any) { w.(*Tree).SetActionsOverflow(v.(ActionsOverflowMode)) },
		},
		{
			Name: "ActionsReveal", Label: "Row actions",
			Type: catalog.FieldEnum, Default: ActionsRevealAlways,
			Options: actionsRevealOptions,
			Doc:     "Always gives action columns their width and shows them on every row; On hover gives them no width and floats the actions over the trailing cells of the row under the pointer, the keyboard-cursor row, and a row whose action has focus or whose actions menu is open. Choose Always where there is no hover (touch). Shift+F10 opens the cursor row's actions menu in either mode.",
			Get:     func(w core.Widget) any { return w.(*Tree).ActionsReveal },
			Set:     func(w core.Widget, v any) { w.(*Tree).SetActionsReveal(v.(ActionsRevealMode)) },
		},
		{
			Name: "ShowTotals", Label: "Totals row",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a row under the body with each column's Aggregate over every row the table lists",
			Get: func(w core.Widget) any { return w.(*Tree).ShowTotals },
			Set: func(w core.Widget, v any) {
				tt := w.(*Tree)
				tt.ShowTotals = v.(bool)
				// A source-backed tree decides here whether its source
				// reduces the totals or the root loads completely.
				tt.Refresh()
			},
		},
		{
			Name: "OverflowY", Label: "Vertical overflow",
			Type: catalog.FieldEnum, Default: OverflowVisible,
			Options: overflowOptions,
			Doc:     "Auto/Scroll keeps the height the parent granted and scrolls the rows inside the Tree instead of growing the page; needs a bounded height (a fixed height or a stretch weight), or there is nothing to overflow.",
			Get:     func(w core.Widget) any { return w.(*Tree).OverflowY },
			Set:     func(w core.Widget, v any) { w.(*Tree).OverflowY = v.(Overflow) },
		},
		{
			Name: "OverflowX", Label: "Horizontal overflow",
			Type: catalog.FieldEnum, Default: OverflowVisible,
			Options: overflowOptions,
			Doc:     "Auto/Scroll keeps the granted width and scrolls the columns inside the Tree; only has anything to reveal once every column sits on its minimum and they still overflow.",
			Get:     func(w core.Widget) any { return w.(*Tree).OverflowX },
			Set:     func(w core.Widget, v any) { w.(*Tree).OverflowX = v.(Overflow) },
		},
		{
			Name: "FrozenCols", Label: "Frozen columns",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Pin the first N columns to the left edge so horizontal scrolling reveals only the rest (the Gantt timeline pattern).",
			Get: func(w core.Widget) any { return w.(*Tree).FrozenCols },
			Set: func(w core.Widget, v any) { w.(*Tree).SetFrozenCols(v.(int)) },
		},
		{
			Name: "RowVisible", Label: "Row visible",
			Type: catalog.FieldBool, Default: true, PerRow: true,
			Doc: "Show each row. Give it per-row conditions to hide rows that match (closed tickets, archived records) without a query filter.",
			Get: func(w core.Widget) any { return w.(*Tree).RowVisible },
			Set: func(w core.Widget, v any) {
				tt := w.(*Tree)
				tt.RowVisible = v.(bool)
				tt.refresh()
				tt.Repaint()
			},
		},
	}
}

func treeStyle() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "SuppressHeader", Label: "Suppress header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the header strip render.",
			Get: func(w core.Widget) any { return w.(*Tree).SuppressHeader },
			Set: func(w core.Widget, v any) { w.(*Tree).SuppressHeader = v.(bool) },
		},
		{
			Name: "RowPadV", Label: "Cell padding",
			Type: catalog.FieldInt, Default: rowPadDefault,
			Doc: "Cell content padding on all four sides, as a spacing-grid multiple: rows and the header reserve it top/bottom, and cells inset content by it left/right, so text margins stay uniform. Rows fit their content (wrapping cells grow the row); this is the space added on top.",
			Get: func(w core.Widget) any { return w.(*Tree).RowPadV },
			Set: func(w core.Widget, v any) { w.(*Tree).RowPadV = v.(int) },
		},
		{
			Name: "Indent", Label: "Indent",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Per-depth column-0 step as a spacing-grid multiple (0 = the 16dp default).",
			Get: func(w core.Widget) any { return w.(*Tree).Indent },
			Set: func(w core.Widget, v any) { w.(*Tree).Indent = v.(int) },
		},
		{
			Name: "SelectionStyle", Label: "Selection style",
			Type: catalog.FieldEnum, Default: SelectionFill,
			Doc: "How a selected row is visualised: Fill (filled row band), Checkbox (a leading checkbox on every row) or CheckboxOnHover (the same slot, its box shown on hover, keyboard cursor, selected rows, and every row once two or more are selected).",
			Get: func(w core.Widget) any { return w.(*Tree).SelectionStyle },
			Set: func(w core.Widget, v any) { w.(*Tree).SelectionStyle = v.(SelectionStyle) },
		},
		{
			Name: "StickyHeader", Label: "Sticky header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Pin the header at the top of the widget when rows scroll.",
			Get: func(w core.Widget) any { return w.(*Tree).StickyHeader },
			Set: func(w core.Widget, v any) { w.(*Tree).StickyHeader = v.(bool) },
		},
		{
			Name: "RowSeparator", Label: "Row separator",
			Type: catalog.FieldEnum, Default: RowDividers,
			Doc: "Row separation: Dividers (M3 default), Zebra, or None.",
			Get: func(w core.Widget) any { return w.(*Tree).RowSeparator },
			Set: func(w core.Widget, v any) { w.(*Tree).RowSeparator = v.(RowSeparator) },
		},
		{
			Name: "FlatHeader", Label: "Flat header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Drop the header's filled band, leaving titles on the surface with just the bottom rule.",
			Get: func(w core.Widget) any { return w.(*Tree).FlatHeader },
			Set: func(w core.Widget, v any) { w.(*Tree).FlatHeader = v.(bool) },
		},
		{
			Name: "ColumnDividers", Label: "Column dividers",
			Type: catalog.FieldBool, Default: false,
			Doc: "Draw vertical gridlines between columns (off = M3 data table; on with row dividers = full grid).",
			Get: func(w core.Widget) any { return w.(*Tree).ColumnDividers },
			Set: func(w core.Widget, v any) { w.(*Tree).ColumnDividers = v.(bool); w.(*Tree).Repaint() },
		},
		{
			Name: "Shape", Label: "Shape",
			Type: catalog.FieldEnum, Default: render.Sharp, Options: shapeRoleOptions,
			Doc: "Corner family for the container frame and the cell chips (Sharp = square, Soft = rounded, Pill = stadium).",
			Get: func(w core.Widget) any { return w.(*Tree).Shape() },
			Set: func(w core.Widget, v any) { w.(*Tree).SetShape(v.(render.ShapeRole)); w.(*Tree).Repaint() },
		},
		{
			Name: "Frameless", Label: "Frameless",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the outer background fill and border. True forces the frame off; false is automatic (a frame is dropped when a surrounding surface already draws one).",
			Get: func(w core.Widget) any { return w.(*Tree).Frameless },
			Set: func(w core.Widget, v any) { w.(*Tree).Frameless = v.(bool); w.(*Tree).Repaint() },
		},
		{
			Name: "SuppressHeaderRule", Label: "Suppress header rule",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the header's 1dp bottom rule (FlatHeader drops the band but keeps the rule).",
			Get: func(w core.Widget) any { return w.(*Tree).SuppressHeaderRule },
			Set: func(w core.Widget, v any) { w.(*Tree).SuppressHeaderRule = v.(bool); w.(*Tree).Repaint() },
		},
		{
			Name: "RowFill", Label: "Row fill",
			Type: catalog.FieldColor, Default: theme.ColorValue{}, PerRow: true,
			Doc: "Fill behind each row (unset = the body surface). Takes per-row conditions over the row's columns and state.",
			Get: func(w core.Widget) any { return w.(*Tree).effRowFill() },
			Set: func(w core.Widget, v any) { w.(*Tree).RowFill = v.(theme.ColorValue); w.(*Tree).Repaint() },
		},
		{
			Name: "RowTextColor", Label: "Row text color",
			Type: catalog.FieldColor, Default: theme.ColorValue{}, PerRow: true,
			Doc: "Text colour of the table's own cells (unset = OnSurface). Takes per-row conditions; authored cells keep their own colour.",
			Get: func(w core.Widget) any { return w.(*Tree).effRowTextColor() },
			Set: func(w core.Widget, v any) { w.(*Tree).RowTextColor = v.(theme.ColorValue); w.(*Tree).Repaint() },
		},
	}
}

func init() {
	catalog.Register(treeSpec())

	// Tree is now Lookup-able; register its shape variants (Grid/Table/List/
	// Embedded) as named catalog built-ins. See registerTreeVariants for why this
	// can't live in registerBuiltinVariants (init file-ordering).
	registerTreeVariants()
}
