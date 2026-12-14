package files

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// explorerTreeFields names the embedded Tree's catalog fields a FileExplorer
// lists. Variant and Shape stay off (the explorer's look is its own), and
// MinimalChrome / IndentGuides are FileExplorer's own Style specs.
// GanttOverlay is not a Tree catalog field: the save-access check cannot
// build a sample of GanttOverlayConfig (its Critical field is a map).
var explorerTreeFields = map[string]bool{
	"AcceptedRowTypes": true, "ActionsOverflow": true, "ActionsReveal": true,
	"CellPad": true, "CellTruncate": true, "ColumnDividers": true,
	"Deletable": true, "Editable": true, "EmptyAction": true, "EmptyHint": true,
	"EmptyIcon": true, "EmptyTitle": true, "FlatHeader": true, "Frameless": true,
	"FrozenCols": true, "GridEdit": true, "HideRoot": true,
	"Indent": true, "Insertable": true, "OverflowX": true, "OverflowY": true,
	"PageLimit": true, "Pagination": true, "ReorderableColumns": true,
	"ResizableColumns": true, "RowDragAlways": true, "RowFill": true,
	"RowKinds": true, "RowPadV": true, "RowReorder": true, "RowSeparator": true,
	"RowTextColor": true, "RowVisible": true, "Selection": true,
	"SelectionStyle": true, "ShowColumnAlign": true, "ShowColumnType": true,
	"ShowFilter": true, "ShowSort": true, "ShowTotals": true, "SortColumn": true,
	"SortDir": true, "StickyHeader": true, "SuppressCaret": true,
	"SuppressHeader": true, "SuppressHeaderRule": true, "SuppressHierarchy": true,
	"TimelineCol": true, "TimelineScale": true, "TotalsLabel": true,
}

// explorerTreeDefaults are the Tree properties NewFileExplorer sets away
// from a fresh table's, so each reused spec's Default is what the explorer's
// constructor produces.
var explorerTreeDefaults = map[string]any{
	"SuppressHeader": true,
	"HideRoot":       true,
	"CellTruncate":   inputs.TruncateEllipsis,
	"RowPadV":        1,
	"OverflowY":      inputs.OverflowAuto,
	"Selection":      inputs.SelectionMulti,
	"Indent":         theme.IndentUnitDefault,
}

// explorerTree recovers the Tree a FileExplorer embeds.
func explorerTree(w core.Widget) *inputs.Tree { return w.(*FileExplorer).Tree }

// pickSpecs keeps the specs named in keep, in order, with Defaults replaced
// from defaults where it names them. The specs are copies: the owner's own
// registration is untouched.
func pickSpecs(specs []catalog.FieldSpec, keep func(string) bool, defaults map[string]any) []catalog.FieldSpec {
	var out []catalog.FieldSpec
	for _, s := range specs {
		if !keep(s.Name) {
			continue
		}
		if d, ok := defaults[s.Name]; ok {
			s.Default = d
		}
		out = append(out, s)
	}
	return out
}

// explorerCatalogFields returns the FileExplorer's catalog lists beyond its
// own RootPath, DragToMove, Fill, MinimalChrome and IndentGuides: the
// embedded Tree's properties, declared once in inputs, and the explorer's
// own NewFileBase and SpringOpenDelay.
func explorerCatalogFields() (fields, features, style []catalog.FieldSpec) {
	tf, tfe, ts := inputs.TreeCatalogFields(explorerTree)
	keep := func(n string) bool { return explorerTreeFields[n] }
	fields = pickSpecs(tf, keep, explorerTreeDefaults)
	features = pickSpecs(tfe, keep, explorerTreeDefaults)
	style = pickSpecs(ts, keep, explorerTreeDefaults)
	// The TreeCell child kind has one owner (Tree), so the explorer lists
	// the cell chrome on its own Style, from the same declaration.
	style = append(style, inputs.TreeCellSpecs(explorerTree)...)
	fields = append(fields, catalog.FieldSpec{
		Name: "NewFileBase", Label: "New file name", Type: catalog.FieldString, Default: "untitled",
		Doc: "Base name a new file or folder starts with before the user renames it.",
		Get: func(w core.Widget) any { return w.(*FileExplorer).NewFileBase },
		Set: func(w core.Widget, v any) { w.(*FileExplorer).NewFileBase = v.(string) },
	})
	features = append(features, catalog.FieldSpec{
		Name: "SpringOpenDelay", Label: "Spring-open delay", Type: catalog.FieldInt, Default: 30,
		Doc: "Frames a drag hovers over a closed folder before the folder opens.",
		Get: func(w core.Widget) any { return w.(*FileExplorer).SpringOpenDelay },
		Set: func(w core.Widget, v any) { w.(*FileExplorer).SpringOpenDelay = v.(int) },
	})
	return fields, features, style
}

// openDialogDefaults are the Dialog properties a fresh OpenFileDialog has
// away from the Dialog specs' Defaults.
var openDialogDefaults = map[string]any{
	"Scrollable":             true,
	"DismissOnBackdropClick": true,
	"MaxWidthVariant":        dialogs.DialogMaxWidthSM,
}

// openDialogDialog recovers the Dialog an OpenFileDialog embeds.
func openDialogDialog(w core.Widget) *dialogs.Dialog { return w.(*OpenFileDialog).Dialog }

// openDialogCatalogFields returns the OpenFileDialog's catalog lists beyond
// its own Title, InitialDir, Mode and ShowHidden: the embedded Dialog's
// properties, declared once in dialogs (its Title is shadowed by the
// picker's own), and the picker's DefaultName and Selection.
func openDialogCatalogFields() (fields, features []catalog.FieldSpec) {
	_, dfe, ds := dialogs.DialogCatalogFields(openDialogDialog)
	all := func(string) bool { return true }
	features = pickSpecs(dfe, all, openDialogDefaults)
	// The Dialog's Style specs (Fill, BackdropColor) go on the picker's
	// Features: every OpenFileDialog variant lists its InspectorFields, and
	// a Style spec must be in one of them, which this change does not touch.
	features = append(features, pickSpecs(ds, all, openDialogDefaults)...)
	fields = []catalog.FieldSpec{{
		Name: "DefaultName", Label: "Default name", Type: catalog.FieldString, Default: "",
		Doc: "File name the picker's name box starts with.",
		Get: func(w core.Widget) any { return w.(*OpenFileDialog).DefaultName },
		Set: func(w core.Widget, v any) { w.(*OpenFileDialog).DefaultName = v.(string) },
	}}
	features = append(features, catalog.FieldSpec{
		Name: "Selection", Label: "Selection mode", Type: catalog.FieldEnum, Default: inputs.SelectionSingle,
		Options: []catalog.FieldOption{
			{Value: inputs.SelectionSingle, Label: "Single"},
			{Value: inputs.SelectionMulti, Label: "Multi"},
		},
		Doc: "Single or multi selection in the picker's file list.",
		Get: func(w core.Widget) any { return w.(*OpenFileDialog).Selection },
		Set: func(w core.Widget, v any) { w.(*OpenFileDialog).Selection = v.(inputs.SelectionMode) },
	})
	return fields, features
}
