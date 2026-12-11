package inputs

import (
	"strings"
	"testing"
)

func sameOps(a, b []FilterOp) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestColumnFilter_Matches_IsOneOf(t *testing.T) {
	f := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid", "Refunded"}}
	cases := []struct {
		cell string
		want bool
	}{
		{"Paid", true},
		{"paid", true},
		{" Paid ", true},
		{"Refunded", true},
		{"Pending", false},
		{"Pai", false},
		{"", false},
	}
	for _, c := range cases {
		if got := f.matches(c.cell); got != c.want {
			t.Errorf("IsOneOf{Paid,Refunded}.matches(%q) = %v, want %v", c.cell, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_IsNotOneOf(t *testing.T) {
	in := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid", "Refunded"}}
	out := ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"Paid", "Refunded"}}
	for _, cell := range []string{"Paid", "paid", " Refunded ", "Pending", "", "x"} {
		if in.matches(cell) == out.matches(cell) {
			t.Errorf("cell %q: IsOneOf and IsNotOneOf agree (%v); they must complement",
				cell, in.matches(cell))
		}
	}
}

func TestColumnFilter_Matches_EmptySetMatchesAll(t *testing.T) {
	for _, op := range []FilterOp{FilterIsOneOf, FilterIsNotOneOf} {
		f := ColumnFilter{Op: op}
		if !f.matches("anything") {
			t.Errorf("op %d with no Values should match everything", op)
		}
	}
}

func TestColumnFilter_OperandFollowsOperator(t *testing.T) {
	set := ColumnFilter{Op: FilterIsOneOf, Value: "Pending", Values: []string{"Paid"}}
	if !set.matches("Paid") || set.matches("Pending") {
		t.Error("set operator should filter on Values and ignore Value")
	}
	scalar := ColumnFilter{Op: FilterEquals, Value: "Pending", Values: []string{"Paid"}}
	if !scalar.matches("Pending") || scalar.matches("Paid") {
		t.Error("scalar operator should filter on Value and ignore Values")
	}
}

func TestFilterOpsFor_SetOperators(t *testing.T) {
	if want := []FilterOp{FilterEquals, FilterNotEquals, FilterIsOneOf, FilterIsNotOneOf}; !sameOps(FilterOpsFor(FilterKindEnum), want) {
		t.Errorf("enum ops = %v, want %v", FilterOpsFor(FilterKindEnum), want)
	}
	wantText := []FilterOp{FilterContains, FilterEquals, FilterNotEquals, FilterStartsWith, FilterIsOneOf, FilterIsNotOneOf}
	if !sameOps(FilterOpsFor(FilterKindText), wantText) {
		t.Errorf("text ops = %v, want %v", FilterOpsFor(FilterKindText), wantText)
	}
	for _, op := range FilterOpsFor(FilterKindNumber) {
		if op.IsSet() {
			t.Errorf("number column should not offer set operator %d", op)
		}
	}
}

func TestSetColumnFilter_SetOperandDecidesEmptiness(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"a"}})
	if _, ok := tt.ColumnFilters()[0]; !ok {
		t.Fatal("a set filter with values must be stored even though Value is empty")
	}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Value: "a"})
	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Error("a set filter with no values is not a filter and must be dropped")
	}
}

func TestColumnFilters_CopiesValues(t *testing.T) {
	tt := NewTable("t")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"apple"}})

	got := tt.ColumnFilters()[0]
	got.Values[0] = "banana"
	if v := tt.ColumnFilters()[0].Values[0]; v != "apple" {
		t.Errorf("mutating the returned Values changed the tree's filter: %q", v)
	}
	if n := len(tt.VisibleNodes()); n != 1 || tt.VisibleNodes()[0].Label != "apple" {
		t.Errorf("predicate changed under the handed-out copy: %d rows visible", n)
	}
}

func TestSetColumnFilter_CopiesValues(t *testing.T) {
	tt := NewTable("t")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	vals := []string{"apple"}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: vals})
	vals[0] = "banana"
	if n := len(tt.VisibleNodes()); n != 1 || tt.VisibleNodes()[0].Label != "apple" {
		t.Errorf("mutating the caller's slice changed the stored filter: %d rows visible", n)
	}
}

func TestFilter_IsOneOf_HidesNonMembers(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Status"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}, Row{Key: "b", Label: "b", Texts: []string{"", "Pending"}}, Row{Key: "c", Label: "c", Texts: []string{"", "Refunded"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid", "Refunded"}})
	got := labelsOf(tt.VisibleNodes())
	if got != "a,c" {
		t.Errorf("is one of {Paid,Refunded} → %q, want \"a,c\"", got)
	}
}

func TestFilter_IsNotOneOf_HidesMembers(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Status"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}, Row{Key: "b", Label: "b", Texts: []string{"", "Pending"}}, Row{Key: "c", Label: "c", Texts: []string{"", "Refunded"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"Paid", "Refunded"}})
	got := labelsOf(tt.VisibleNodes())
	if got != "b" {
		t.Errorf("is not one of {Paid,Refunded} → %q, want \"b\"", got)
	}
}

func labelsOf(nodes []*TreeNode) string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.Label
	}
	return strings.Join(out, ",")
}
