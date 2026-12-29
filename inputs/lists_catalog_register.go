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

// treeQueryChangedSignal fires after any change to the Tree's Query (a filter
// applied or cleared, a sort, the filter logic), delivering the new TreeQuery.
// Surfacing it as a connection Signal lets a page follow the filter from its
// designed file, for example to recount what a button covers. Backed by
// SubscribeQueryChanged.
var treeQueryChangedSignal = catalog.SignalEntry{Name: "QueryChanged", ParamType: "TreeQuery"}

// treeOutlineSignals are the events of a Tree whose rows a person arranges: a
// row folded or unfolded, moved (RowReorder), renamed in its cell, dropped on
// from another widget (AcceptedRowTypes), or right-clicked. An outline, a
// playlist or a menu editor wires them in its designed file. Backed by the
// Subscribe methods of the same names.
var treeOutlineSignals = []catalog.SignalEntry{
	{Name: "NodeToggle", ParamType: "NodeToggleEvent"},
	{Name: "RowMoved", ParamType: "RowMovedEvent"},
	{Name: "CellEdited", ParamType: "CellEditedEvent"},
	{Name: "RowDrop", ParamType: "*RowDropEvent"},
	{Name: "RowMenu", ParamType: "RowMenuEvent"},
}

// treeEmptyCatalog returns the Tree's four empty-state FieldSpecs and the
// EmptyAction signal entry through the shared emptySlotCatalog, so every
// empty-state owner meets the same names, labels, defaults and order. The
// signal fires when the action button of the Tree's empty state is clicked
// (the state shows only while EmptyTitle is set and the Tree lists no rows;
// the button only while EmptyAction is set). Nullary, backed by
// SubscribeEmptyAction: a wire typically opens the create flow.
func treeEmptyCatalog() ([]catalog.FieldSpec, catalog.SignalEntry) {
	return treeEmptyCatalogFor(asTree)
}

func treeEmptyCatalogFor(tree func(core.Widget) *Tree) ([]catalog.FieldSpec, catalog.SignalEntry) {
	return emptySlotCatalog(treeEmptyIconDefault,
		func(w core.Widget) any { return tree(w).EmptyIcon },
		func(w core.Widget, v any) { tt := tree(w); tt.EmptyIcon = v.(string); tt.Repaint() },
		func(w core.Widget) any { return tree(w).EmptyTitle },
		func(w core.Widget, v any) { tt := tree(w); tt.EmptyTitle = v.(string); tt.Repaint() },
		func(w core.Widget) any { return tree(w).EmptyHint },
		func(w core.Widget, v any) { tt := tree(w); tt.EmptyHint = v.(string); tt.Repaint() },
		func(w core.Widget) any { return tree(w).EmptyAction },
		func(w core.Widget, v any) { tt := tree(w); tt.EmptyAction = v.(string); tt.Repaint() },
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
		Signals:     append([]catalog.SignalEntry{treeSelectionSignal, treeSelectionCountSignal, treeRowClickedSignal, treeActivationSignal, treeRowActionSignal, treeRowsChangedSignal, treeQueryChangedSignal, treeDeleteErrorSignal, treeEmptyActionSignal}, treeOutlineSignals...),
		Methods:     []catalog.MethodEntry{treeReloadMethod, treeCreateMethod, treeDeleteRowMethod, treeDeleteSelectedMethod},
		New:         func(id string) core.Widget { return NewTable(id) },
		Fields:      treeFieldsFor(asTree),
		Features:    treeFeaturesFor(asTree),
		Style:       treeStyleFor(asTree),
		// ChildKinds declares the virtual cell child: the painted body
		// cells' border treatment, ink, and gap live here — not in Style
		// — so cell chrome is addressable only as descendant style. The
		// specs' closures assert *Tree: the kind is a lens over the
		// owner's fields, sharing them with no copy.
		ChildKinds: []catalog.ChildKind{
			{
				Name:    "TreeCell",
				Summary: "Painted body cells: border treatment, border ink, and inter-chip gap.",
				Specs:   TreeCellSpecs(asTree),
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
// TreeCellSpecs returns the specs of the Tree's virtual TreeCell child:
// CellBorder, CellBorderColor and CellGap. tree recovers the *Tree behind a
// registered widget, so a widget embedding a Tree (files.FileExplorer)
// declares the same three from this one declaration.
func TreeCellSpecs(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "CellBorder", Label: "Cell border",
			Type: catalog.FieldEnum, Default: CellBorderNone, Options: cellBorderOptions,
			Doc: "Per-cell border treatment: None (grid rules separate cells), Solid hairline, or Dashed hairline chips.",
			Get: func(w core.Widget) any { return tree(w).CellBorder },
			Set: func(w core.Widget, v any) { tree(w).CellBorder = v.(TreeCellBorder); tree(w).Repaint() },
		},
		{
			Name: "CellBorderColor", Label: "Cell border color",
			Type: catalog.FieldColor, Default: theme.ColorValue{},
			Doc: "Per-cell border ink (unset = the Outline container tone).",
			Get: func(w core.Widget) any { return tree(w).effCellBorderColor() },
			Set: func(w core.Widget, v any) { tree(w).CellBorderColor = v.(theme.ColorValue); tree(w).Repaint() },
		},
		{
			Name: "CellGap", Label: "Cell gap",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Breathing room between adjacent cell chips, as a spacing-grid multiple (0 = flush grid-table look).",
			Get: func(w core.Widget) any { return tree(w).CellGap },
			Set: func(w core.Widget, v any) { tree(w).CellGap = v.(int); tree(w).Repaint() },
		},
	}
}

func treeFields() []catalog.FieldSpec { return treeFieldsFor(asTree) }

func treeFieldsFor(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	emptyFields, _ := treeEmptyCatalogFor(tree)
	out := []catalog.FieldSpec{
		{
			Name: "TotalsLabel", Label: "Totals label",
			Type: catalog.FieldString, Default: "Total",
			Doc: "Caption the totals row shows in its first column without an Aggregate (empty shows none).",
			Get: func(w core.Widget) any { return tree(w).TotalsLabel },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.TotalsLabel = v.(string); tt.Repaint() },
		},
	}
	return append(out, emptyFields...)
}

func treeFeaturesFor(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	out := []catalog.FieldSpec{
		{
			Name: "Variant", Label: "Variant",
			Type: catalog.FieldEnum, Default: TreeTable,
			Doc: "variant shape: Tree (hierarchical, expand/collapse carets), Table (flat multi-column), or List (flat single-column, no header). Sets hierarchy + chrome to match.",
			Get: func(w core.Widget) any { return tree(w).Variant() },
			Set: func(w core.Widget, v any) { tree(w).SetVariant(v.(TreeVariant)) },
		},
		{
			Name: "SuppressHierarchy", Label: "Suppress hierarchy",
			Type: catalog.FieldBool, Default: false,
			Doc: "Hide caret and indent reservation in column 0.",
			Get: func(w core.Widget) any { return tree(w).SuppressHierarchy },
			Set: func(w core.Widget, v any) { tree(w).SuppressHierarchy = v.(bool) },
		},
		{
			Name: "HideRoot", Label: "Hide root",
			Type: catalog.FieldBool, Default: false,
			Doc: "Hide the Root node itself from the flattened visible list.",
			Get: func(w core.Widget) any { return tree(w).HideRoot },
			Set: func(w core.Widget, v any) { tree(w).HideRoot = v.(bool) },
		},
		{
			Name: "Selection", Label: "Selection mode",
			Type: catalog.FieldEnum, Default: SelectionSingle,
			Doc: "Single or multi selection model.",
			Get: func(w core.Widget) any { return tree(w).Selection },
			Set: func(w core.Widget, v any) { tree(w).Selection = v.(SelectionMode) },
		},
		{
			Name: "Deletable", Label: "Deletable rows",
			Type: catalog.FieldBool, Default: false,
			Doc: "Allow rows to be removed via the trailing remove button or Delete key.",
			Get: func(w core.Widget) any { return tree(w).Deletable },
			Set: func(w core.Widget, v any) { tree(w).Deletable = v.(bool) },
		},
		{
			Name: "Insertable", Label: "Inline add row",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a pinned editable \"+ new row\"; committing it inserts through the active mutator.",
			Get: func(w core.Widget) any { return tree(w).Insertable },
			Set: func(w core.Widget, v any) { tree(w).Insertable = v.(bool) },
		},
		{
			Name: "Editable", Label: "Edit labels in place",
			Type: catalog.FieldBool, Default: false,
			Doc: "A list with no columns: double-click a row's label to edit it. A table's columns edit through each column's Editor; this switch does nothing there.",
			Get: func(w core.Widget) any { return tree(w).Editable },
			Set: func(w core.Widget, v any) { tree(w).Editable = v.(bool) },
		},
		{
			Name: "Pagination", Label: "Pagination",
			Type: catalog.FieldEnum, Default: PaginationOff,
			Options: paginationModeOptions,
			Doc:     "Footer paging chrome over the root window (Source mode only; static trees ignore it): Off keeps auto-window-on-scroll, Footer reserves a sticky Previous / Next band paging by PageLimit.",
			Get:     func(w core.Widget) any { return tree(w).Pagination },
			Set:     func(w core.Widget, v any) { tree(w).SetPagination(v.(PaginationMode)) },
		},
		{
			Name: "PageLimit", Label: "Rows per page",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Page size for Footer pagination (and the Source fetch window); 0 uses the default of 64. Changing it returns to page 1.",
			Get: func(w core.Widget) any { return tree(w).PageLimit },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.PageLimit = v.(int); tt.Repaint() },
		},
		{
			Name: "ShowSort", Label: "Show sort",
			Type: catalog.FieldBool, Default: false,
			Doc: "Surface the in-grid sort affordance — a header click sorts and the column menu gains Sort items.",
			Get: func(w core.Widget) any { return tree(w).ShowSort },
			Set: func(w core.Widget, v any) { tree(w).ShowSort = v.(bool) },
		},
		{
			Name: "ShowFilter", Label: "Show filter",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a per-column funnel that opens a filter popover.",
			Get: func(w core.Widget) any { return tree(w).ShowFilter },
			Set: func(w core.Widget, v any) { tree(w).ShowFilter = v.(bool) },
		},
		{
			Name: "ResizableColumns", Label: "Resizable columns",
			Type: catalog.FieldBool, Default: false,
			Doc: "Let the user drag any column divider to resize it, regardless of each column's own Resizable flag. Per-column Resizable stays the code-level seam for granular widths.",
			Get: func(w core.Widget) any { return tree(w).ResizableColumns },
			Set: func(w core.Widget, v any) { tree(w).ResizableColumns = v.(bool) },
		},
		{
			Name: "RowReorder", Label: "Reorderable rows",
			Type: catalog.FieldEnum, Default: RowReorderOff,
			Doc: "Let the user drag a row handle to reorder rows: Off, Flat (sibling reorder), or Hierarchical (also reparent onto another row). A source-backed tree also needs a MoveSource to persist the move, or the handle stays hidden.",
			Get: func(w core.Widget) any { return tree(w).RowReorder },
			Set: func(w core.Widget, v any) { tree(w).RowReorder = v.(RowReorderMode) },
		},
		{
			Name: "ActionsOverflow", Label: "Row actions overflow",
			Type: catalog.FieldEnum, Default: ActionsOverflowNever,
			Options: actionsOverflowOptions,
			Doc:     "Whether action columns (cell type \"action\", or a Button cell template) stay one button per action or fold into one trailing overflow (more) column whose menu lists them by label: Never keeps them, Narrow folds when the grid cannot fit them beside its data columns and unfolds when it can, Always is the dense preset.",
			Get:     func(w core.Widget) any { return tree(w).ActionsOverflow },
			Set:     func(w core.Widget, v any) { tree(w).SetActionsOverflow(v.(ActionsOverflowMode)) },
		},
		{
			Name: "ActionsReveal", Label: "Row actions",
			Type: catalog.FieldEnum, Default: ActionsRevealAlways,
			Options: actionsRevealOptions,
			Doc:     "Always gives action columns their width and shows them on every row; On hover gives them no width and floats the actions over the trailing cells of the row under the pointer, the keyboard-cursor row, and a row whose action has focus or whose actions menu is open. Choose Always where there is no hover (touch). Shift+F10 opens the cursor row's actions menu in either mode.",
			Get:     func(w core.Widget) any { return tree(w).ActionsReveal },
			Set:     func(w core.Widget, v any) { tree(w).SetActionsReveal(v.(ActionsRevealMode)) },
		},
		{
			Name: "ShowTotals", Label: "Totals row",
			Type: catalog.FieldBool, Default: false,
			Doc: "Show a row under the body with each column's Aggregate over every row the table lists",
			Get: func(w core.Widget) any { return tree(w).ShowTotals },
			Set: func(w core.Widget, v any) {
				tt := tree(w)
				tt.ShowTotals = v.(bool)
				// A source-backed tree decides here whether its source
				// reduces the totals or the root loads completely.
				tt.Refresh()
			},
		},
		{
			Name: "OverflowY", Label: "Vertical overflow",
			Type: catalog.FieldEnum, Default: OverflowDefault,
			Options: treeOverflowYOptions,
			Doc:     "Follow height (the default) resolves to Auto when the Tree's height is bounded — a vertical stretch weight or a max height hint — and to Visible when it sizes to its content. Auto/Scroll keeps the granted height and scrolls the rows inside the Tree instead of growing the page.",
			Get:     func(w core.Widget) any { return tree(w).OverflowY },
			Set:     func(w core.Widget, v any) { tree(w).OverflowY = v.(Overflow) },
		},
		{
			Name: "OverflowX", Label: "Horizontal overflow",
			Type: catalog.FieldEnum, Default: OverflowDefault,
			Options: treeOverflowXOptions,
			Doc:     "By default the columns shrink to their minimums first and the table scrolls sideways only when they still do not fit, with no room reserved for the bar until it shows. Auto and Scroll reserve the room always and scroll the columns inside the Tree; only has anything to reveal once every column sits on its minimum and they still overflow.",
			Get:     func(w core.Widget) any { return tree(w).OverflowX },
			Set:     func(w core.Widget, v any) { tree(w).OverflowX = v.(Overflow) },
		},
		{
			Name: "FrozenCols", Label: "Frozen columns",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Pin the first N columns to the left edge so horizontal scrolling reveals only the rest (the Gantt timeline pattern).",
			Get: func(w core.Widget) any { return tree(w).FrozenCols },
			Set: func(w core.Widget, v any) { tree(w).SetFrozenCols(v.(int)) },
		},
		{
			Name: "RowVisible", Label: "Row visible",
			Type: catalog.FieldBool, Default: true, PerRow: true,
			Doc: "Show each row. Give it per-row conditions to hide rows that match (closed tickets, archived records) without a query filter.",
			Get: func(w core.Widget) any { return tree(w).RowVisible },
			Set: func(w core.Widget, v any) {
				tt := tree(w)
				tt.RowVisible = v.(bool)
				tt.refresh()
				tt.Repaint()
			},
		},
	}
	return append(out, treeNewFeatures(tree)...)
}

func treeStyleFor(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	out := []catalog.FieldSpec{
		{
			Name: "SuppressHeader", Label: "Suppress header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the header strip render.",
			Get: func(w core.Widget) any { return tree(w).SuppressHeader },
			Set: func(w core.Widget, v any) { tree(w).SuppressHeader = v.(bool) },
		},
		{
			Name: "RowPadV", Label: "Cell padding",
			Type: catalog.FieldInt, Default: rowPadDefault,
			Doc: "Cell content padding on all four sides, as a spacing-grid multiple: rows and the header reserve it top/bottom, and cells inset content by it left/right, so text margins stay uniform. Rows fit their content (wrapping cells grow the row); this is the space added on top.",
			Get: func(w core.Widget) any { return tree(w).RowPadV },
			Set: func(w core.Widget, v any) { tree(w).RowPadV = v.(int) },
		},
		{
			Name: "SeparatorPadV", Label: "Separator padding",
			Type: catalog.FieldInt, Default: theme.GapUnitDefault,
			Doc: "Vertical padding above and below a separator row's 1px rule, as a spacing-grid multiple: a separator row is 2*Space(SeparatorPadV)+1 tall, independent of RowPadV and RowHeightFn.",
			Get: func(w core.Widget) any { return tree(w).SeparatorPadV },
			Set: func(w core.Widget, v any) { tree(w).SeparatorPadV = v.(int) },
		},
		{
			Name: "Indent", Label: "Indent",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Per-depth column-0 step as a spacing-grid multiple (0 = the 16dp default).",
			Get: func(w core.Widget) any { return tree(w).Indent },
			Set: func(w core.Widget, v any) { tree(w).Indent = v.(int) },
		},
		{
			Name: "SelectionStyle", Label: "Selection style",
			Type: catalog.FieldEnum, Default: SelectionFill,
			Doc: "How a selected row is visualised: Fill (filled row band), Checkbox (a leading checkbox on every row) or CheckboxOnHover (the same slot, its box shown on hover, keyboard cursor, selected rows, and every row once two or more are selected).",
			Get: func(w core.Widget) any { return tree(w).SelectionStyle },
			Set: func(w core.Widget, v any) { tree(w).SelectionStyle = v.(SelectionStyle) },
		},
		{
			Name: "StickyHeader", Label: "Sticky header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Pin the header at the top of the widget when rows scroll.",
			Get: func(w core.Widget) any { return tree(w).StickyHeader },
			Set: func(w core.Widget, v any) { tree(w).StickyHeader = v.(bool) },
		},
		{
			Name: "RowSeparator", Label: "Row separator",
			Type: catalog.FieldEnum, Default: RowDividers,
			Doc: "Row separation: Dividers (M3 default), Zebra, or None.",
			Get: func(w core.Widget) any { return tree(w).RowSeparator },
			Set: func(w core.Widget, v any) { tree(w).RowSeparator = v.(RowSeparator) },
		},
		{
			Name: "FlatHeader", Label: "Flat header",
			Type: catalog.FieldBool, Default: false,
			Doc: "Drop the header's filled band, leaving titles on the surface with just the bottom rule.",
			Get: func(w core.Widget) any { return tree(w).FlatHeader },
			Set: func(w core.Widget, v any) { tree(w).FlatHeader = v.(bool) },
		},
		{
			Name: "ColumnDividers", Label: "Column dividers",
			Type: catalog.FieldBool, Default: false,
			Doc: "Draw vertical gridlines between columns (off = M3 data table; on with row dividers = full grid).",
			Get: func(w core.Widget) any { return tree(w).ColumnDividers },
			Set: func(w core.Widget, v any) { tree(w).ColumnDividers = v.(bool); tree(w).Repaint() },
		},
		{
			Name: "Shape", Label: "Shape",
			Type: catalog.FieldEnum, Default: render.Sharp, Options: shapeRoleOptions,
			Doc: "Corner family for the container frame and the cell chips (Sharp = square, Soft = rounded, Pill = stadium).",
			Get: func(w core.Widget) any { return tree(w).Shape() },
			Set: func(w core.Widget, v any) { tree(w).SetShape(v.(render.ShapeRole)); tree(w).Repaint() },
		},
		{
			Name: "Frameless", Label: "Frameless",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the outer background fill and border. True forces the frame off; false is automatic (a frame is dropped when a surrounding surface already draws one).",
			Get: func(w core.Widget) any { return tree(w).Frameless },
			Set: func(w core.Widget, v any) { tree(w).Frameless = v.(bool); tree(w).Repaint() },
		},
		{
			Name: "SuppressHeaderRule", Label: "Suppress header rule",
			Type: catalog.FieldBool, Default: false,
			Doc: "Skip the header's 1dp bottom rule (FlatHeader drops the band but keeps the rule).",
			Get: func(w core.Widget) any { return tree(w).SuppressHeaderRule },
			Set: func(w core.Widget, v any) { tree(w).SuppressHeaderRule = v.(bool); tree(w).Repaint() },
		},
		{
			Name: "RowFill", Label: "Row fill",
			Type: catalog.FieldColor, Default: theme.ColorValue{}, PerRow: true,
			Doc: "Fill behind each row (unset = the body surface). Takes per-row conditions over the row's columns and state.",
			Get: func(w core.Widget) any { return tree(w).effRowFill() },
			Set: func(w core.Widget, v any) { tree(w).RowFill = v.(theme.ColorValue); tree(w).Repaint() },
		},
		{
			Name: "RowTextColor", Label: "Row text color",
			Type: catalog.FieldColor, Default: theme.ColorValue{}, PerRow: true,
			Doc: "Text colour of the table's own cells (unset = OnSurface). Takes per-row conditions; authored cells keep their own colour.",
			Get: func(w core.Widget) any { return tree(w).effRowTextColor() },
			Set: func(w core.Widget, v any) { tree(w).RowTextColor = v.(theme.ColorValue); tree(w).Repaint() },
		},
	}
	return append(out, treeNewStyle(tree)...)
}

// asTree is the Tree's own accessor: the registered widget is the *Tree.
func asTree(w core.Widget) *Tree { return w.(*Tree) }

// TreeCatalogFields returns the Tree's Fields, Features and Style lists with
// every closure reading the *Tree through tree, so a widget that embeds a
// Tree (files.FileExplorer) declares the Tree's properties from this one
// declaration instead of a copy. The Defaults are a fresh NewTable's; a
// caller whose constructor configures the Tree differently overrides them.
func TreeCatalogFields(tree func(core.Widget) *Tree) (fields, features, style []catalog.FieldSpec) {
	return treeFieldsFor(tree), treeFeaturesFor(tree), treeStyleFor(tree)
}

func init() {
	catalog.Register(treeSpec())

	// Tree is now Lookup-able; register its shape variants (Grid/Table/List/
	// Embedded) as named catalog built-ins in the same init, so registration
	// never depends on file-name order.
	registerTreeVariants()
}

// registerTreeVariants lifts the Tree family's typed TreeVariant enum into named
// catalog variants so the Tree's shapes (Grid / Table / List / Embedded) appear
// in the unified property panel picker and the Variants tab like every other widget's
// variants — the "one concept: the variant" convergence.
//
// It is called from lists_catalog_register.go's init, right after Tree
// registers, so base and variants share one init and registration never
// depends on file-name order.
//
// catalog.ApplyVariant routes each built-in's "Variant" FieldOverride through
// FieldSpec.Set → Tree.SetVariant, which does the full hierarchy + chrome (+
// column) reshaping. Each variant also carries an InspectorFields allow-list —
// the style slots (row/header/indent geometry + row-separator / header / divider
// chrome) it surfaces in the host's Style section, per the "move the style
// fields into their variants" model. Listing only STYLE fields leaves the
// content fields fully shown (a style-only allow-list does not content-filter).
//
// The hierarchical variant is named "Tree" (its const is still TreeGrid); Table
// and List keep their names. No enum→name converter change is needed: no source
// sets SetVariant(TreeGrid) explicitly (it is the zero-value default).
func registerTreeVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Tree",
		Summary:         "Hierarchical tree: rows nest with expand/collapse carets.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}},
		InspectorFields: []string{"RowPadV", "SeparatorPadV", "Indent", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "Selection", "Deletable", "Insertable", "Editable", "ShowSort", "ShowFilter", "ResizableColumns", "RowReorder", "OverflowY", "OverflowX"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Table",
		Summary:         "Flat multi-column table: no carets, root hidden (MUI Table).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}, {Field: "FlatHeader", Value: false}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base: "Tree", Name: "List",
		Summary:         "Flat single-column list: one stretch column, no header.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeList}},
		InspectorFields: []string{"RowPadV", "SeparatorPadV", "RowSeparator", "StickyHeader", "SelectionStyle"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Embedded",
		Summary:         "Table dressed for embedding in flowing content: flat header, Soft frame.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeEmbedded}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "ColumnDividers", "SuppressHeader", "Selection", "Deletable", "Editable", "Pagination", "PageLimit", "ShowSort", "ShowFilter", "ResizableColumns", "RowReorder", "OverflowY", "OverflowX", "FrozenCols", "RowVisible", "Insertable"},
	})
	// Table Compact Actions is the Table with its action columns folded into one
	// trailing kebab (ActionsOverflowAlways), for dense grids where three buttons per
	// row would crowd the data. The fold itself is a Features pin that names a
	// shape, not a look; the chrome half repeats Table's so the two read alike.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Table Compact Actions",
		Summary:         "Flat multi-column table whose action columns fold into one trailing overflow (more) menu per row.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}, {Field: "FlatHeader", Value: false}, {Field: "ActionsOverflow", Value: ActionsOverflowAlways}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "ActionsOverflow"},
	})
	// Paginated is orthogonal to the shape variants above: it flips the
	// footer paging chrome on (Source-mode root window) without touching
	// hierarchy or chrome, so Table+Paginated compose in the picker.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base: "Tree", Name: "Paginated",
		Summary:         "Footer paging chrome: sticky Previous / Next over the root window (Source mode).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Pagination", Value: PaginationFooter}},
		InspectorFields: []string{"Pagination", "PageLimit", "ResizableColumns", "RowPadV", "RowSeparator", "StickyHeader", "SelectionStyle"},
	})
	// Gantt is the hierarchical Tree dressed for the timeline treatment:
	// carets + sticky header + column dividers, with the grid columns
	// frozen beside the scrolling date area. The timeline column itself,
	// its scale, and the freeze count are applied in code by SetupGantt
	// (they depend on the bound columns), so the variant carries only
	// the chrome half; GanttCompact trades row breathing room for
	// density, and GanttPortfolio flattens the hierarchy for epic-level
	// roll-ups.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Gantt",
		Summary:         "Project timeline: hierarchical grid with a frozen task list beside the scrolling date area (pair with SetupGantt).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "StickyHeader", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "Selection", "FrozenCols", "ShowSort", "ShowFilter", "ResizableColumns", "Editable"},
	})
	// GanttFigure is the Gantt chart as a document figure: read-only, sized to
	// its rows, with OverflowY pinned to Visible — no scrolling of its own.
	// Pair it with a TimelineFit so the chart spans whatever width the page
	// gives it.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttFigure",
		Summary:         "A Gantt chart for display: read-only, no selection, sized to its rows, the timeline fitted to the width it is given.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "ReadOnly", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "ColumnDividers", "FlatHeader"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttCompact",
		Summary:         "Dense project timeline: Gantt chrome with compact rows.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "StickyHeader", Value: true}, {Field: "RowPadV", Value: rowPadDenseV}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "ColumnDividers", "SelectionStyle", "FrozenCols", "ResizableColumns"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttPortfolio",
		Summary:         "Flat epic roll-up: Gantt chrome over a hierarchy-suppressed table for portfolio views.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "ColumnDividers", "SelectionStyle", "FrozenCols", "ResizableColumns"},
	})
}
