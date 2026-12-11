package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// The designer makes all columns resizable one way or the other through the
// Tree-level master switch; per-column Resizable stays the code-level seam
// for granular widths.
func TestTree_ResizableColumnsMasterSwitch(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}, {Title: "C"}})
	for _, c := range []int{0, 1} {
		if tt.columnResizable(c) {
			t.Errorf("column %d without Resizable should not resize while the master switch is off", c)
		}
	}
	tt.ResizableColumns = true
	for _, c := range []int{0, 1} {
		if !tt.columnResizable(c) {
			t.Errorf("column %d should resize while the master switch is on", c)
		}
	}
	if tt.columnResizable(-1) || tt.columnResizable(len(tt.Columns())) {
		t.Error("out-of-range column must never report resizable")
	}
}

// A per-column opt-in keeps working while the master switch is off, so
// granular code-level control survives the designer-level bool.
func TestTree_ResizableColumnsPerColumnStillApplies(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Resizable: true}, {Title: "B"}, {Title: "C"}})
	if !tt.columnResizable(0) {
		t.Error("per-column Resizable should resize column 0 while the master switch is off")
	}
	if tt.columnResizable(1) {
		t.Error("column 1 without Resizable should not resize while the master switch is off")
	}
}

// The switch is a catalog field so the inspector can set it the way the
// designer does.
func TestTree_ResizableColumnsIsACatalogField(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree is not registered")
	}
	spec, ok := w.LookupField("ResizableColumns")
	if !ok {
		t.Fatal("Tree has no ResizableColumns field; the designer cannot make columns resizable")
	}
	if g := w.Group("ResizableColumns"); g != "Features" {
		t.Errorf("ResizableColumns governs behaviour, not paint — want group Features, got %q", g)
	}
	tt := NewTree("tt")
	spec.Set(tt, true)
	if !tt.ResizableColumns {
		t.Error("Set(true) did not flip the master switch")
	}
	if spec.Get(tt) != true {
		t.Errorf("Get should read back the value Set wrote, got %v", spec.Get(tt))
	}
}

// The content-filtered variants must list the switch, or the inspector hides
// it. Table / Embedded / List carry style-only lists so content fields show
// unfiltered — they need no entry.
func TestTreeVariant_InspectorFieldsCoverResizableColumns(t *testing.T) {
	for _, name := range []string{"Tree", "Paginated", "Gantt", "GanttCompact", "GanttPortfolio"} {
		fields, ok := catalog.InspectorFields("Tree", name)
		if !ok {
			t.Fatalf("Tree/%s variant not registered", name)
		}
		found := false
		for _, f := range fields {
			if f == "ResizableColumns" {
				found = true
			}
		}
		if !found {
			t.Errorf("Tree/%s should surface ResizableColumns: %v", name, fields)
		}
	}
}
