package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// Date and flag kinds complete the Rule Editor's five-kind vocabulary:
// the funnel's typed editors and the schema's operator lists must agree
// on them, and derivation must not disturb the existing text/number/enum
// behaviour.

func TestFilterOpsFor_DateFlag(t *testing.T) {
	if want := []FilterOp{FilterEquals, FilterNotEquals, FilterGreaterThan, FilterLessThan}; !sameOps(FilterOpsFor(FilterKindDate), want) {
		t.Errorf("date ops = %v, want %v", FilterOpsFor(FilterKindDate), want)
	}
	if want := []FilterOp{FilterEquals, FilterNotEquals}; !sameOps(FilterOpsFor(FilterKindFlag), want) {
		t.Errorf("flag ops = %v, want %v", FilterOpsFor(FilterKindFlag), want)
	}
	for _, kind := range []FilterKind{FilterKindDate, FilterKindFlag} {
		seen := map[FilterOp]bool{}
		for _, op := range FilterOpsFor(kind) {
			if seen[op] {
				t.Errorf("kind %d offers op %d twice", kind, op)
			}
			seen[op] = true
			if int(op) >= len(filterOpLabels) || filterOpLabels[op] == "" {
				t.Errorf("kind %d offers op %d with no operator label", kind, op)
			}
		}
	}
}

func TestColumnFilterKind_DateFlagDerivation(t *testing.T) {
	// NewTable ships a default column at index 0; each AddColumn appends,
	// so the column under test is the last filterable one.
	cases := []struct {
		name string
		col  TreeColumn
		want FilterKind
	}{
		{"date celltype", TreeColumn{Title: "Due", CellType: "DateInput"}, FilterKindDate},
		{"date valuekind", TreeColumn{Title: "Due", ValueKind: "date"}, FilterKindDate},
		{"flag celltype", TreeColumn{Title: "Done", CellType: "Checkbox"}, FilterKindFlag},
		{"flag valuekind", TreeColumn{Title: "Done", ValueKind: "bool"}, FilterKindFlag},
		{"explicit flag wins over options", TreeColumn{Title: "S", FilterKind: FilterKindFlag}, FilterKindFlag},
		{"number still number", TreeColumn{Title: "N", CellType: "NumberInput"}, FilterKindNumber},
		{"plain still text", TreeColumn{Title: "T"}, FilterKindText},
	}
	for _, c := range cases {
		tt := NewTable("t")
		tt.AddColumn(c.col)
		cols := tt.FilterableColumns()
		col := cols[len(cols)-1].Index
		if got := tt.ColumnFilterKind(col); got != c.want {
			t.Errorf("%s: kind = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestColumnSchema_MapsDateFlag(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Due", Field: "due", CellType: "DateInput"})
	tt.AddColumn(TreeColumn{Title: "Done", Field: "done", CellType: "Checkbox"})
	cols := tt.FilterableColumns()
	dueCol, doneCol := cols[len(cols)-2].Index, cols[len(cols)-1].Index
	if f, ok := tt.ColumnSchema(dueCol).Field("due"); !ok || f.Kind != predicate.KindDate {
		t.Errorf("due schema kind = %v,%v; want KindDate,true", f.Kind, ok)
	}
	if f, ok := tt.ColumnSchema(doneCol).Field("done"); !ok || f.Kind != predicate.KindFlag {
		t.Errorf("done schema kind = %v,%v; want KindFlag,true", f.Kind, ok)
	}
}

func TestBlankLeafFor_FlagDefaultsIsSet(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Done", Field: "done", CellType: "Checkbox"})
	cols := tt.FilterableColumns()
	doneCol := cols[len(cols)-1].Index
	leaf := blankLeafFor(tt.ColumnSchema(doneCol))
	if leaf.Ref != "done" || leaf.Op != predicate.OpNotEmpty {
		t.Errorf("flag blank leaf = %+v; want {Ref:done Op:not_empty}", leaf)
	}
}

func TestColumnRule_FlatDateLowers(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Due", Field: "due", CellType: "DateInput"})
	cols := tt.FilterableColumns()
	dueCol := cols[len(cols)-1].Index
	tt.SetColumnRule(dueCol, predicate.Node{Op: predicate.OpGt, Ref: "due", Val: "2026-01-01"})
	filters := tt.ColumnFilters()
	f, ok := filters[dueCol]
	if !ok {
		t.Fatal("single-leaf date rule should lower to a ColumnFilter for push-down")
	}
	if f.Op != FilterGreaterThan || f.Value != "2026-01-01" {
		t.Errorf("lowered date filter = %+v; want GreaterThan 2026-01-01", f)
	}
}
