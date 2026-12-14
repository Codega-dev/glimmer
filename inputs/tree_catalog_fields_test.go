package inputs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestTreeCatalogFields pins every Tree property a saved page writes as a
// catalog field of Tree under its Go name, with a Default of the Go type the
// page saves and equal to what the catalog's New builds.
func TestTreeCatalogFields(t *testing.T) {
	fields := []struct{ widget, name, goType string }{
		{"Tree", "AcceptedRowTypes", "[]string"},
		{"Tree", "CellPad", "int"},
		{"Tree", "CellTruncate", "inputs.TruncationMode"},
		{"Tree", "GridEdit", "bool"},
		{"Tree", "IndentGuides", "bool"},
		{"Tree", "MinimalChrome", "bool"},
		{"Tree", "ReorderableColumns", "bool"},
		{"Tree", "RowDragAlways", "bool"},
		{"Tree", "RowKinds", "[]string"},
		{"Tree", "ShowColumnAlign", "bool"},
		{"Tree", "ShowColumnType", "bool"},
		{"Tree", "SortColumn", "int"},
		{"Tree", "SortDir", "inputs.SortDir"},
		{"Tree", "SuppressCaret", "bool"},
		{"Tree", "TimelineCol", "int"},
		{"Tree", "TimelineScale", "*inputs.GanttTimescale"},
	}
	// aliases lists plan names left out because an existing catalog field
	// already reads and writes the same state. Tree has none.
	aliases := []struct {
		widget, name, existing string
		read                   func(*Tree) any
		sample                 any
	}{}
	// leftOut lists plan names not declared, with the reason: the
	// catalog-save-access check cannot build a sample GanttOverlayConfig
	// (its Critical field is a map), so declaring it fails TestCatalogSaveAccess.
	leftOut := []struct{ widget, name string }{
		{"Tree", "GanttOverlay"},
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
		tt := NewTable("p")
		spec.Set(tt, a.sample)
		if got := a.read(tt); !reflect.DeepEqual(got, a.sample) {
			t.Errorf("%s.%s reads %#v after %s.Set(%#v)", a.widget, a.name, got, a.existing, a.sample)
		}
	}
	for _, l := range leftOut {
		if _, ok := catalog.FieldSpecFor(l.widget, l.name); ok {
			t.Errorf("%s.%s is now a catalog field: move it to the fields table", l.widget, l.name)
		}
	}
}
