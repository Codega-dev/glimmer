package inputs

import "testing"

// TestTree_FieldKeyedColumnsResolveFromRecord covers field-keyed columns: a
// column with Field set reads its cell value from node.Record[Field] (any
// type), independent of column position, while a column without Field keeps the
// positional Texts fallback. CellRawValue preserves the raw type so a
// CellFromType factory can build a typed cell; the default cell stringifies it.
func TestTree_FieldKeyedColumnsResolveFromRecord(t *testing.T) {
	// Columns deliberately ordered differently from any positional layout to
	// prove position independence: col 0 binds "label", col 1 binds "enabled",
	// col 2 has no Field (positional — reads Texts[2]).
	cols := []TreeColumn{
		{Title: "Label", Field: "label"},
		{Title: "Enabled", Field: "enabled"},
		{Title: "Note"},
	}
	src := &SliceSource[string]{
		Items: []string{"row"},
		Cols:  cols,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row: func(s string) Row {
			return Row{
				Key:    RowKey(s),
				Label:  "posLabel", // positional col 0 would be this
				Texts:  []string{"", "", "posNote"},
				Record: map[string]any{"label": "Ada", "enabled": true},
			}
		},
	}
	tt := NewTree("fk")
	tt.SetSource(src)
	node := tt.VisibleNodes()[0]

	// Field-keyed value keeps its raw type (a CellFromType factory needs the
	// bool to build a Checkbox, not the string "true").
	if got := tt.CellRawValue(node, 1); got != true {
		t.Errorf("CellRawValue col1 (enabled) = %v (%T), want bool true", got, got)
	}
	// Col 0 reads Record["label"], NOT node.Label — Field overrides position.
	if got := tt.cellDisplayText(node, 0); got != "Ada" {
		t.Errorf("cellDisplayText col0 = %q, want Ada (from Record, not Label)", got)
	}
	if got := tt.cellDisplayText(node, 1); got != "true" {
		t.Errorf("cellDisplayText col1 = %q, want true", got)
	}
	// A column with no Field still reads its positional Texts slot.
	if got := tt.cellDisplayText(node, 2); got != "posNote" {
		t.Errorf("cellDisplayText col2 = %q, want posNote (positional)", got)
	}

	// A Field naming a key the Record doesn't hold renders empty (not a panic,
	// not the positional fallback).
	tt.SetColumns([]TreeColumn{{Title: "X", Field: "missing"}})
	if got := tt.cellDisplayText(node, 0); got != "" {
		t.Errorf("cellDisplayText missing key = %q, want empty", got)
	}
}

// TestTree_BoolCellDerivesCheckbox: a field-keyed bool value renders as a
// Checkbox (the canonical bool cell) with no authored CellType, while a
// non-bool value stays a Label. Read-only Trees render the checkbox disabled
// (state visible, inert); the mixed-type "value" column proves the derivation
// is per row, not per column.
func TestTree_BoolCellDerivesCheckbox(t *testing.T) {
	cols := []TreeColumn{{Title: "Field", Field: "field"}, {Title: "Value", Field: "value"}}
	// Two rows over one mixed-type "value" column: a bool and a string.
	src := &SliceSource[int]{
		Items: []int{0, 1},
		Cols:  cols,
		Key:   func(i int) RowKey { return RowKey([]string{"a", "b"}[i]) },
		Row: func(i int) Row {
			rec := map[string]any{"field": "flag", "value": true}
			if i == 1 {
				rec = map[string]any{"field": "name", "value": "Ada"}
			}
			return Row{Key: RowKey([]string{"a", "b"}[i]), Record: rec}
		},
	}
	tt := NewTree("bc")
	tt.SetSource(src)
	nodes := tt.VisibleNodes()

	// Row 0's value is a bool → Checkbox, reflecting checked=true.
	cb, ok := tt.defaultCellFor(nodes[0], 1).(*Checkbox)
	if !ok {
		t.Fatalf("bool value cell = %T, want *Checkbox", tt.defaultCellFor(nodes[0], 1))
	}
	if !cb.Selected[0] {
		t.Error("checkbox should reflect the true value as checked")
	}
	if cb.Enabled {
		t.Error("a read-only Tree must render the derived checkbox disabled")
	}
	// Row 1's value is a string → still a Label, not a checkbox.
	if _, isCb := tt.defaultCellFor(nodes[1], 1).(*Checkbox); isCb {
		t.Error("a string value must NOT derive a checkbox")
	}

	// An EditBool column makes the derived checkbox interactive.
	tt.SetColumns([]TreeColumn{
		{Title: "Field", Field: "field"},
		{Title: "Value", Field: "value", Editor: CellEditor{Kind: EditBool}},
	})
	nodes = tt.VisibleNodes()
	cb2, ok := tt.defaultCellFor(nodes[0], 1).(*Checkbox)
	if !ok || !cb2.Enabled {
		t.Fatalf("EditBool column should yield an enabled checkbox, got %T enabled=%v", tt.defaultCellFor(nodes[0], 1), ok && cb2.Enabled)
	}
}

// TestTree_PositionalColumnsUnaffected guards the backward-compatible path: with
// no Field set on any column and no Record on the row, cells resolve exactly as
// before (Label for col 0, Texts[col] otherwise).
func TestTree_PositionalColumnsUnaffected(t *testing.T) {
	src := &SliceSource[string]{
		Items: []string{"row"},
		Cols:  []TreeColumn{{Title: "Name"}, {Title: "Age"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row: func(s string) Row {
			return Row{Key: RowKey(s), Label: "Ada", Texts: []string{"", "30"}}
		},
	}
	tt := NewTree("pos")
	tt.SetSource(src)
	node := tt.VisibleNodes()[0]

	if got := tt.cellDisplayText(node, 0); got != "Ada" {
		t.Errorf("col0 = %q, want Ada", got)
	}
	if got := tt.cellDisplayText(node, 1); got != "30" {
		t.Errorf("col1 = %q, want 30", got)
	}
}
