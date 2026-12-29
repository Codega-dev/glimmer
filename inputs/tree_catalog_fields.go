package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// truncationModeOptions lists the TruncationMode choices of a Tree's
// built-in label cell.
var truncationModeOptions = []catalog.FieldOption{
	{Value: TruncateNone, Label: "Clip"},
	{Value: TruncateEllipsis, Label: "Ellipsis"},
	{Value: TruncateWrap, Label: "Wrap"},
}

// sortDirOptions lists the SortDir choices of a Tree's sorted column.
var sortDirOptions = []catalog.FieldOption{
	{Value: SortNone, Label: "None"},
	{Value: SortAsc, Label: "Ascending"},
	{Value: SortDesc, Label: "Descending"},
}

// treeNewFeatures lists the Tree's capability and state properties a saved
// page writes that were not catalog fields before. RowKinds names the kind
// chip per depth; it is a Feature, as the Tree's Fields are its totals and
// empty-state captions alone.
func treeNewFeatures(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "RowKinds", Label: "Row kinds",
			Type: catalog.FieldString, Default: []string(nil),
			Doc: "Kind name per depth, shown as a chip on each row of that depth (empty falls back to the source's level names).",
			Get: func(w core.Widget) any { return tree(w).RowKinds },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.RowKinds = v.([]string); tt.Repaint() },
		},
		{
			Name: "AcceptedRowTypes", Label: "Accepted row types",
			Type: catalog.FieldString, Default: []string(nil),
			Doc: "Foreign drag payload MIME types the Tree accepts as a row drop, delivered to row-drop subscribers.",
			Get: func(w core.Widget) any { return tree(w).AcceptedRowTypes },
			Set: func(w core.Widget, v any) { tree(w).AcceptedRowTypes = v.([]string) },
		},
		{
			Name: "ClickTogglesRow", Label: "Click toggles the row",
			Type: catalog.FieldBool, Default: false,
			Doc: "A click on a row adds it to the selection or takes it out, as in a list of choices, and does not touch the other rows.",
			Get: func(w core.Widget) any { return tree(w).ClickTogglesRow },
			Set: func(w core.Widget, v any) { tree(w).ClickTogglesRow = v.(bool) },
		},
		{
			Name: "GridEdit", Label: "Grid edit",
			Type: catalog.FieldBool, Default: false,
			Doc: "Spreadsheet-style cell editing: an arrow-key cell cursor, Tab/Enter navigation and type-to-edit.",
			Get: func(w core.Widget) any { return tree(w).GridEdit },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.GridEdit = v.(bool); tt.Repaint() },
		},
		{
			Name: "ReorderableColumns", Label: "Reorderable columns",
			Type: catalog.FieldBool, Default: false,
			Doc: "Let the user drag a column header to another position.",
			Get: func(w core.Widget) any { return tree(w).ReorderableColumns },
			Set: func(w core.Widget, v any) { tree(w).ReorderableColumns = v.(bool) },
		},
		{
			Name: "RowDragAlways", Label: "Drag rows from anywhere",
			Type: catalog.FieldBool, Default: false,
			Doc: "A press anywhere on a row starts a row drag, not only on the drag handle.",
			Get: func(w core.Widget) any { return tree(w).RowDragAlways },
			Set: func(w core.Widget, v any) { tree(w).RowDragAlways = v.(bool) },
		},
		{
			Name: "ShowColumnAlign", Label: "Show column align",
			Type: catalog.FieldBool, Default: false,
			Doc: "Add alignment items to the header's column menu.",
			Get: func(w core.Widget) any { return tree(w).ShowColumnAlign },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.ShowColumnAlign = v.(bool); tt.Repaint() },
		},
		{
			Name: "ShowColumnType", Label: "Show column type",
			Type: catalog.FieldBool, Default: false,
			Doc: "Add cell-type items to the header's column menu.",
			Get: func(w core.Widget) any { return tree(w).ShowColumnType },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.ShowColumnType = v.(bool); tt.Repaint() },
		},
		{
			Name: "SortColumn", Label: "Sort column",
			Type: catalog.FieldInt, Default: -1,
			Doc: "Index of the column the rows are sorted by (-1 keeps the natural order).",
			Get: func(w core.Widget) any { return tree(w).SortColumn },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.SortColumn = v.(int); tt.Repaint() },
		},
		{
			Name: "SortDir", Label: "Sort direction",
			Type: catalog.FieldEnum, Default: SortNone, Options: sortDirOptions,
			Get: func(w core.Widget) any { return tree(w).SortDir },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.SortDir = v.(SortDir); tt.Repaint() },
		},
		{
			Name: "SuppressCaret", Label: "Suppress caret",
			Type: catalog.FieldBool, Default: false,
			Doc: "Hide the expand/collapse carets and release their slot, keeping the per-depth indent.",
			Get: func(w core.Widget) any { return tree(w).SuppressCaret },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.SuppressCaret = v.(bool); tt.Repaint() },
		},
		{
			Name: "TimelineCol", Label: "Timeline column",
			Type: catalog.FieldInt, Default: -1,
			Doc: "Column that paints the Gantt date header and bars against TimelineScale (-1 disables the timeline).",
			Get: func(w core.Widget) any { return tree(w).TimelineCol },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.TimelineCol = v.(int); tt.Repaint() },
		},
		{
			Name: "TimelineScale", Label: "Timeline scale",
			Type: catalog.FieldString, Default: (*GanttTimescale)(nil),
			Doc: "The date-to-x mapping the timeline column's header and bars share (nil means no timeline).",
			Get: func(w core.Widget) any { return tree(w).TimelineScale },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.TimelineScale = v.(*GanttTimescale); tt.Repaint() },
		},
		{
			Name: "GanttOverlay", Label: "Gantt overlay",
			Type: catalog.FieldString, Default: (*GanttOverlayConfig)(nil),
			Doc: "Dependency arrows, critical path, today and boundary lines drawn over the timeline column (nil draws none).",
			Get: func(w core.Widget) any { return tree(w).GanttOverlay },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.GanttOverlay = v.(*GanttOverlayConfig); tt.Repaint() },
		},
		{
			Name: "TimelineFit", Label: "Timeline fit",
			Type: catalog.FieldString, Default: (*GanttFit)(nil),
			Doc: "The date range the timeline spans across its column at whatever width the Tree is granted, so the chart never scrolls sideways (nil leaves the scale as built).",
			Get: func(w core.Widget) any { return tree(w).TimelineFit },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.TimelineFit = v.(*GanttFit); tt.Repaint() },
		},
		{
			Name: "ReadOnly", Label: "Read only",
			Type: catalog.FieldBool, Default: false,
			Doc: "Make the Tree a figure: no editing, sorting, filtering, selection, resizing, reordering or keyboard cursor, and no control for them. Rows still report a click.",
			Get: func(w core.Widget) any { return tree(w).ReadOnly },
			Set: func(w core.Widget, v any) { tree(w).SetReadOnly(v.(bool)) },
		},
	}
}

// treeNewStyle lists the Tree's look properties a saved page writes that were
// not catalog fields before.
func treeNewStyle(tree func(core.Widget) *Tree) []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "CellPad", Label: "Cell inset",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Horizontal cell content inset per side, in pixels (0 uses the row's vertical padding).",
			Get: func(w core.Widget) any { return tree(w).CellPad },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.CellPad = v.(int); tt.Repaint() },
		},
		{
			Name: "CellTruncate", Label: "Cell truncation",
			Type: catalog.FieldEnum, Default: TruncateWrap, Options: truncationModeOptions,
			Doc: "How the built-in label cell handles text wider than its column: clip, ellipsis or wrap.",
			Get: func(w core.Widget) any { return tree(w).CellTruncate },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.CellTruncate = v.(TruncationMode); tt.Repaint() },
		},
		{
			Name: "IndentGuides", Label: "Indent guides",
			Type: catalog.FieldBool, Default: false,
			Doc: "A hairline rule per ancestor level, so deep nesting stays scannable.",
			Get: func(w core.Widget) any { return tree(w).IndentGuides },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.IndentGuides = v.(bool); tt.Repaint() },
		},
		{
			Name: "MinimalChrome", Label: "Minimal chrome",
			Type: catalog.FieldBool, Default: false,
			Doc: "Drops the row dividers and stripes so rows read as a flat list; overrides RowSeparator.",
			Get: func(w core.Widget) any { return tree(w).MinimalChrome },
			Set: func(w core.Widget, v any) { tt := tree(w); tt.MinimalChrome = v.(bool); tt.Repaint() },
		},
	}
}
