package files

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// TestFilesCatalogFields pins every FileExplorer and OpenFileDialog property a
// saved page writes as a catalog field of that widget under its Go name, with
// a Default of the Go type the page saves and equal to what the catalog's New
// builds.
func TestFilesCatalogFields(t *testing.T) {
	fields := []struct{ widget, name, goType string }{
		{"FileExplorer", "AcceptedRowTypes", "[]string"},
		{"FileExplorer", "ActionsOverflow", "inputs.ActionsOverflowMode"},
		{"FileExplorer", "ActionsReveal", "inputs.ActionsRevealMode"},
		{"FileExplorer", "CellBorder", "inputs.TreeCellBorder"},
		{"FileExplorer", "CellBorderColor", "theme.ColorValue"},
		{"FileExplorer", "CellGap", "int"},
		{"FileExplorer", "CellPad", "int"},
		{"FileExplorer", "CellTruncate", "inputs.TruncationMode"},
		{"FileExplorer", "ColumnDividers", "bool"},
		{"FileExplorer", "Deletable", "bool"},
		{"FileExplorer", "Editable", "bool"},
		{"FileExplorer", "EmptyAction", "string"},
		{"FileExplorer", "EmptyHint", "string"},
		{"FileExplorer", "EmptyIcon", "string"},
		{"FileExplorer", "EmptyTitle", "string"},
		{"FileExplorer", "FlatHeader", "bool"},
		{"FileExplorer", "Frameless", "bool"},
		{"FileExplorer", "FrozenCols", "int"},
		{"FileExplorer", "GridEdit", "bool"},
		{"FileExplorer", "HideRoot", "bool"},
		{"FileExplorer", "Indent", "int"},
		{"FileExplorer", "Insertable", "bool"},
		{"FileExplorer", "NewFileBase", "string"},
		{"FileExplorer", "OverflowX", "inputs.Overflow"},
		{"FileExplorer", "OverflowY", "inputs.Overflow"},
		{"FileExplorer", "PageLimit", "int"},
		{"FileExplorer", "Pagination", "inputs.PaginationMode"},
		{"FileExplorer", "ReorderableColumns", "bool"},
		{"FileExplorer", "ResizableColumns", "bool"},
		{"FileExplorer", "RowDragAlways", "bool"},
		{"FileExplorer", "RowFill", "theme.ColorValue"},
		{"FileExplorer", "RowKinds", "[]string"},
		{"FileExplorer", "RowPadV", "int"},
		{"FileExplorer", "RowReorder", "inputs.RowReorderMode"},
		{"FileExplorer", "RowSeparator", "inputs.RowSeparator"},
		{"FileExplorer", "RowTextColor", "theme.ColorValue"},
		{"FileExplorer", "RowVisible", "bool"},
		{"FileExplorer", "Selection", "selection.Mode"},
		{"FileExplorer", "SelectionStyle", "selection.Style"},
		{"FileExplorer", "ShowColumnAlign", "bool"},
		{"FileExplorer", "ShowColumnType", "bool"},
		{"FileExplorer", "ShowFilter", "bool"},
		{"FileExplorer", "ShowSort", "bool"},
		{"FileExplorer", "ShowTotals", "bool"},
		{"FileExplorer", "SortColumn", "int"},
		{"FileExplorer", "SortDir", "inputs.SortDir"},
		{"FileExplorer", "SpringOpenDelay", "int"},
		{"FileExplorer", "StickyHeader", "bool"},
		{"FileExplorer", "SuppressCaret", "bool"},
		{"FileExplorer", "SuppressHeader", "bool"},
		{"FileExplorer", "SuppressHeaderRule", "bool"},
		{"FileExplorer", "SuppressHierarchy", "bool"},
		{"FileExplorer", "TimelineCol", "int"},
		{"FileExplorer", "TimelineScale", "*inputs.GanttTimescale"},
		{"FileExplorer", "TotalsLabel", "string"},
		{"OpenFileDialog", "BackdropBlur", "bool"},
		{"OpenFileDialog", "BackdropColor", "theme.ColorValue"},
		{"OpenFileDialog", "DefaultName", "string"},
		{"OpenFileDialog", "DismissOnBackdropClick", "bool"},
		{"OpenFileDialog", "Fill", "theme.ColorValue"},
		{"OpenFileDialog", "FullWidth", "bool"},
		{"OpenFileDialog", "HideBackdrop", "bool"},
		{"OpenFileDialog", "MaxWidthPx", "int"},
		{"OpenFileDialog", "MaxWidthVariant", "dialogs.DialogMaxWidth"},
		{"OpenFileDialog", "Padding", "int"},
		{"OpenFileDialog", "Scrollable", "bool"},
		{"OpenFileDialog", "Selection", "selection.Mode"},
		{"OpenFileDialog", "Variant", "dialogs.DialogVariant"},
	}
	// resolved names fields whose Get reads the resolved theme colour, so a
	// fresh widget reads the theme's tone where Default is the unset value.
	resolved := map[string]bool{
		"FileExplorer.CellBorderColor": true,
		"FileExplorer.RowTextColor":    true,
		"OpenFileDialog.Fill":          true,
		"OpenFileDialog.BackdropColor": true,
	}
	// aliases lists plan names left out because an existing catalog field
	// already reads and writes the same state. FileExplorer and
	// OpenFileDialog have none.
	aliases := []struct {
		widget, name, existing string
		read                   func(core.Widget) any
		sample                 any
	}{}
	// leftOut lists plan names not declared, with the reason: the
	// catalog-save-access check cannot build a sample GanttOverlayConfig
	// (its Critical field is a map), so declaring it fails TestCatalogSaveAccess.
	leftOut := []struct{ widget, name string }{
		{"FileExplorer", "GanttOverlay"},
	}

	for _, f := range fields {
		spec, ok := catalog.FieldSpecFor(f.widget, f.name)
		if !ok {
			t.Errorf("%s.%s: not a catalog field", f.widget, f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("%s.%s: Default type %s, want %s", f.widget, f.name, got, f.goType)
		}
		if spec.Label == "" || spec.Get == nil || spec.Set == nil {
			t.Errorf("%s.%s: missing Label, Get or Set", f.widget, f.name)
			continue
		}
		if resolved[f.widget+"."+f.name] {
			continue
		}
		w, _ := catalog.Get(f.widget)
		if got := spec.Get(w.New("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s.%s: fresh widget reads %#v, Default is %#v", f.widget, f.name, got, spec.Default)
		}
	}
	for _, a := range aliases {
		spec, ok := catalog.FieldSpecFor(a.widget, a.existing)
		if !ok {
			t.Errorf("%s.%s: alias target %s is not a catalog field", a.widget, a.name, a.existing)
			continue
		}
		w, _ := catalog.Get(a.widget)
		inst := w.New("p")
		spec.Set(inst, a.sample)
		if got := a.read(inst); !reflect.DeepEqual(got, a.sample) {
			t.Errorf("%s.%s reads %#v after %s.Set(%#v)", a.widget, a.name, got, a.existing, a.sample)
		}
	}
	for _, l := range leftOut {
		if _, ok := catalog.FieldSpecFor(l.widget, l.name); ok {
			t.Errorf("%s.%s is now a catalog field: move it to the fields table", l.widget, l.name)
		}
	}
}
