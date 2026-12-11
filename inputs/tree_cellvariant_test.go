package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTree_BaresEmbeddedCellVariant is the regression for the outlined color
// cell in the Variants table (and every tree): a field embedded as a cell must
// wear its compact, outline-less variant so it sits flush in the grid rather
// than fighting the row lines with a standalone-form outline. cellFor bares any
// cell implementing TreeCellVariant, so a host that drops a ColorField / ComboBox
// / TextInput cell in doesn't have to remember to.
func TestTree_BaresEmbeddedCellVariant(t *testing.T) {
	cf := NewColorField("cell_cf")
	if cf.Variant() != theme.TextInputOutlined {
		t.Fatalf("precondition: fresh ColorField = %v, want Outlined", cf.Variant())
	}

	row := Row{Key: "row", Label: "row", Cells: []core.Widget{cf}}
	tt := NewTree("vt")
	tt.SetColumns([]TreeColumn{{Title: "Value"}})
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{row},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})

	// Resolving the cell through the Tree must have bared it.
	node := selNode(t, tt, "row")
	cell := tt.cellFor(node, 0)
	if cell != core.Widget(cf) {
		t.Fatalf("cellFor returned a different widget than the pre-populated cell")
	}
	if cf.Variant() != theme.TextInputBare {
		t.Errorf("embedded ColorField cell = %v, want Bare — the Tree did not apply the cell variant", cf.Variant())
	}
}
