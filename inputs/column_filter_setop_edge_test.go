package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

func TestColumnFilter_IsOneOf_SingleMemberEqualsEquals(t *testing.T) {
	one := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}}
	eq := ColumnFilter{Op: FilterEquals, Value: "Paid"}
	for _, cell := range []string{"Paid", "paid", " Paid ", "Pending", "", "Paid extra"} {
		if one.matches(cell) != eq.matches(cell) {
			t.Errorf("cell %q: is-one-of{Paid}=%v but equals(Paid)=%v",
				cell, one.matches(cell), eq.matches(cell))
		}
	}
}

func TestColumnFilter_IsOneOf_NotSubstring(t *testing.T) {
	f := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}}
	for _, cell := range []string{"Paid in full", "Unpaid", "aid"} {
		if f.matches(cell) {
			t.Errorf("cell %q must not match is-one-of{Paid} (that would be 'contains')", cell)
		}
	}
}

func TestColumnFilter_IsOneOf_BlankMemberMatchesBlankCell(t *testing.T) {
	f := ColumnFilter{Op: FilterIsOneOf, Values: []string{""}}
	if !f.matches("") || !f.matches("   ") {
		t.Error("a blank member should match a blank (or whitespace-only) cell")
	}
	if f.matches("Paid") {
		t.Error("a blank member should not match a non-blank cell")
	}
}

func TestColumnFilter_IsOneOf_DuplicateMembers(t *testing.T) {
	dup := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid", "Paid", "PAID"}}
	one := ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}}
	for _, cell := range []string{"Paid", "Pending", ""} {
		if dup.matches(cell) != one.matches(cell) {
			t.Errorf("cell %q: duplicated members changed the verdict", cell)
		}
	}
}

func TestColumnFilter_SetOps_MonotonicInMembers(t *testing.T) {
	cells := []string{"Paid", "Pending", "Refunded", "", "other"}
	small := []string{"Paid"}
	big := []string{"Paid", "Pending"}
	for _, cell := range cells {
		inSmall := ColumnFilter{Op: FilterIsOneOf, Values: small}.matches(cell)
		inBig := ColumnFilter{Op: FilterIsOneOf, Values: big}.matches(cell)
		if inSmall && !inBig {
			t.Errorf("cell %q: adding a member narrowed is-one-of", cell)
		}
		outSmall := ColumnFilter{Op: FilterIsNotOneOf, Values: small}.matches(cell)
		outBig := ColumnFilter{Op: FilterIsNotOneOf, Values: big}.matches(cell)
		if outBig && !outSmall {
			t.Errorf("cell %q: adding a member widened is-not-one-of", cell)
		}
	}
}

func TestColumnFilter_IsOneOf_TrimsMembers(t *testing.T) {
	f := ColumnFilter{Op: FilterIsOneOf, Values: []string{"  Paid  "}}
	if !f.matches("Paid") {
		t.Error("a padded member should match the trimmed cell")
	}
}

func TestColumnFilter_Clone_PreservesNilVsEmpty(t *testing.T) {
	if got := (ColumnFilter{Op: FilterIsOneOf}).clone().Values; got != nil {
		t.Errorf("nil Values cloned to %#v, want nil", got)
	}
	if got := (ColumnFilter{Op: FilterIsOneOf, Values: []string{}}).clone().Values; got == nil {
		t.Error("empty non-nil Values cloned to nil")
	}
}

func TestColumnFilter_Clone_KeepsScalarFields(t *testing.T) {
	f := ColumnFilter{Op: FilterStartsWith, Value: "ap"}
	if got := f.clone(); got.Op != f.Op || got.Value != f.Value || got.Values != nil {
		t.Errorf("clone = %+v, want %+v", got, f)
	}
}

func TestColumnFilter_Empty_FollowsOperator(t *testing.T) {
	cases := []struct {
		name string
		f    ColumnFilter
		want bool
	}{
		{"set with members", ColumnFilter{Op: FilterIsOneOf, Values: []string{"a"}}, false},
		{"set with no members", ColumnFilter{Op: FilterIsOneOf, Value: "a"}, true},
		{"set with a blank member", ColumnFilter{Op: FilterIsNotOneOf, Values: []string{""}}, false},
		{"scalar with value", ColumnFilter{Op: FilterEquals, Value: "a"}, false},
		{"scalar with blank value", ColumnFilter{Op: FilterEquals, Values: []string{"a"}}, true},
		{"scalar with whitespace value", ColumnFilter{Op: FilterContains, Value: "   "}, true},
	}
	for _, c := range cases {
		if got := c.f.empty(); got != c.want {
			t.Errorf("%s: empty() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFilterOps_EveryOfferedOpIsLabelled(t *testing.T) {
	kinds := []FilterKind{FilterKindAuto, FilterKindText, FilterKindNumber, FilterKindEnum}
	for _, kind := range kinds {
		for _, op := range FilterOpsFor(kind) {
			if int(op) >= len(filterOpLabels) || strings.TrimSpace(filterOpLabels[op]) == "" {
				t.Errorf("kind %d offers op %d with no operator label", kind, op)
			}
			if int(op) >= len(filterOpChipPhrase) || strings.TrimSpace(filterOpChipPhrase[op]) == "" {
				t.Errorf("kind %d offers op %d with no chip phrase", kind, op)
			}
		}
	}
}

func TestFilterOps_NoDuplicatesPerKind(t *testing.T) {
	for _, kind := range []FilterKind{FilterKindAuto, FilterKindText, FilterKindNumber, FilterKindEnum} {
		seen := map[FilterOp]bool{}
		for _, op := range FilterOpsFor(kind) {
			if seen[op] {
				t.Errorf("kind %d offers op %d twice", kind, op)
			}
			seen[op] = true
		}
	}
}

func TestFilterOp_OrdinalsAreStable(t *testing.T) {
	want := map[FilterOp]int{
		FilterContains: 0, FilterEquals: 1, FilterStartsWith: 2,
		FilterGreaterThan: 3, FilterLessThan: 4,
		FilterIsOneOf: 5, FilterIsNotOneOf: 6,
	}
	for op, ord := range want {
		if int(op) != ord {
			t.Errorf("an operator moved off ordinal %d (now %d) — a saved filter would change meaning", ord, int(op))
		}
	}
}

func TestFilterOp_IsSet(t *testing.T) {
	for _, op := range []FilterOp{FilterContains, FilterEquals, FilterStartsWith, FilterGreaterThan, FilterLessThan} {
		if op.IsSet() {
			t.Errorf("op %q should not be a set operator", filterOpLabels[op])
		}
	}
	for _, op := range []FilterOp{FilterIsOneOf, FilterIsNotOneOf} {
		if !op.IsSet() {
			t.Errorf("op %q should be a set operator", filterOpLabels[op])
		}
	}
}

func TestFilter_SetOp_CombinesWithOtherColumn(t *testing.T) {
	newTable := func() *Tree {
		tt := NewTable("t")
		tt.AddColumn(TreeColumn{Title: "Status"})
		ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "Paid"}}, Row{Key: "banana", Label: "banana", Texts: []string{"", "Paid"}}, Row{Key: "apricot", Label: "apricot", Texts: []string{"", "Pending"}}}, Key: func(r Row) RowKey {
			return r.Key
		}, Row: func(r Row) Row {
			return r
		}}
		tt.SetSource(ttSrc)
		return tt
	}

	and := newTable()
	and.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "ap"})
	and.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	if got := labelsOf(and.VisibleNodes()); got != "apple" {
		t.Errorf("AND: got %q, want apple", got)
	}

	or := newTable()
	or.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "ap"})
	or.SetColumnFilter(1, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"Paid"}})
	or.SetFilterLogic(FilterLogicOr)
	if got := labelsOf(or.VisibleNodes()); got != "apple,apricot" {
		t.Errorf("OR: got %q, want apple,apricot", got)
	}
}

func TestFilter_SetOp_ReapplyNarrowsAndWidens(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Status"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}, Row{Key: "b", Label: "b", Texts: []string{"", "Pending"}}, Row{Key: "c", Label: "c", Texts: []string{"", "Refunded"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	if got := labelsOf(tt.VisibleNodes()); got != "a" {
		t.Fatalf("after first apply: %q, want a", got)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid", "Pending"}})
	if got := labelsOf(tt.VisibleNodes()); got != "a,b" {
		t.Errorf("after widening: %q, want a,b", got)
	}
	tt.ClearColumnFilter(1)
	if got := labelsOf(tt.VisibleNodes()); got != "a,b,c" {
		t.Errorf("after clear: %q, want every row", got)
	}
}

func TestFilter_SetOp_FieldKeyedRows(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name", Field: "name"}, {Title: "Status", Field: "status"}})
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Record: map[string]any{"name": "a", "status": "Paid"}},
		{Key: "b", Record: map[string]any{"name": "b", "status": "Pending"}},
		{Key: "c", Record: map[string]any{"name": "c", "status": "Refunded"}},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Pending", "Refunded"}})
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("field-keyed is-one-of: %d rows visible, want 2", n)
	}
}

func TestFilter_SetOp_StringifiesRecordValues(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name", Field: "name"}, {Title: "Active", Field: "active"}})
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Record: map[string]any{"name": "a", "active": true}},
		{Key: "b", Record: map[string]any{"name": "b", "active": false}},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"true"}})
	rows := tt.VisibleNodes()
	if len(rows) != 1 {
		t.Fatalf("is-one-of over a bool field: %d rows visible, want 1", len(rows))
	}
	if rows[0].Record["name"] != "a" {
		t.Errorf("visible row = %v, want the active one", rows[0].Record["name"])
	}
}

func TestFilter_SetOp_HidesSubtreeWithParent(t *testing.T) {
	tt := NewTree("t")
	tt.AddColumn(TreeColumn{Title: "Status"})
	tt.HideRoot = true
	ttKids := map[RowKey][]Row{"keep": []Row{Row{Key: "keep-child", Label: "keep-child", Texts: []string{"", "Paid"}}}, "drop": []Row{Row{Key: "drop-child", Label: "drop-child", Texts: []string{"", "Paid"}}}}
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "keep", HasKids: true, Label: "keep", Texts: []string{"", "Paid"}}, Row{Key: "drop", HasKids: true, Label: "drop", Texts: []string{"", "Pending"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	for _, key := range []RowKey{"keep", "drop"} {
		for _, n := range tt.VisibleNodes() {
			if tt.RowKeyOf(n) == key && !n.Expanded {
				tt.ToggleExpand(n)
				break
			}
		}
	}

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	for _, n := range tt.VisibleNodes() {
		if n.Label == "drop-child" {
			t.Error("a child of a filtered-out parent is still visible")
		}
	}
}

func TestFilter_SetOp_DelegatedSetRuleSkipsMemory(t *testing.T) {
	statusRows := []Row{{Key: "a", Label: "a", Texts: []string{"", "Paid"}}, {Key: "b", Label: "b", Texts: []string{"", "Pending"}}}
	cols := []TreeColumn{{Title: "Name"}, {Title: "Status"}}

	accepting := &filteringRows{pagedRows: pagedRows{rows: statusRows, cols: cols}}
	tt := NewTable("t")
	tt.SetSource(accepting)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("delegated set rule: %d rows visible, want both (the query owns the predicate)", n)
	}

	refusing := &filteringRows{pagedRows: pagedRows{rows: statusRows, cols: cols}, accept: func(int, predicate.Node) bool { return false }}
	tt2 := NewTable("t2")
	tt2.SetSource(refusing)
	tt2.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	if n := len(tt2.VisibleNodes()); n != 1 {
		t.Errorf("refused set rule: %d rows visible, want 1 (in memory over the complete level)", n)
	}
}

func TestFilter_SetOp_PublishesDeepCopy(t *testing.T) {
	tt := NewTable("t")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	var got map[int]ColumnFilter
	calls := 0
	unsub := tt.SubscribeFilterChanged(func(m map[int]ColumnFilter) { got = m; calls++ })
	defer unsub()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"apple", "pear"}})
	if calls != 1 {
		t.Fatalf("subscriber called %d times, want 1", calls)
	}
	f, ok := got[0]
	if !ok || f.Op != FilterIsOneOf || len(f.Values) != 2 {
		t.Fatalf("published filter = %+v, want IsOneOf over 2 values", f)
	}
	f.Values[0] = "mutated"
	if tt.ColumnFilters()[0].Values[0] != "apple" {
		t.Error("mutating the published Values reached the tree's filter")
	}
}

func TestFilter_SetOp_LoadedValueOptionsFilterInMemory(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "Paid", Label: "Paid"}, Row{Key: "Pending", Label: "Pending"}, Row{Key: "Refunded", Label: "Refunded"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	opts := tt.ColumnFilterOptions(0)
	if len(opts) != 3 {
		t.Fatalf("loaded options = %v, want the 3 distinct values", opts)
	}
	if tt.ColumnFilterKind(0) != FilterKindEnum {
		t.Error("a column with a known value set should filter as an enum")
	}
	tt.SetColumnFilter(0, ColumnFilter{
		Op:     FilterIsOneOf,
		Values: []string{opts[0].Value, opts[2].Value},
	})
	if got := labelsOf(tt.VisibleNodes()); got != "Paid,Refunded" {
		t.Errorf("visible = %q, want Paid,Refunded", got)
	}
}

func TestFilter_SetOp_MachineValuesBelongToTheQuery(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "admin", Label: "admin"}, Row{Key: "viewer", Label: "viewer"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	}

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"r1"}})
	if n := len(tt.VisibleNodes()); n != 0 {
		t.Errorf("%d rows visible: machine values don't match the displayed cells in memory", n)
	}

	// A source that maps the column to its machine value applies the rule
	// itself; the Tree leaves the served rows alone.
	src := &filteringRows{pagedRows: pagedRows{rows: []Row{{Key: "admin", Label: "admin"}, {Key: "viewer", Label: "viewer"}}, cols: []TreeColumn{{Title: "Role"}}}}
	tt.SetSource(src)
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("%d rows visible after the source took the rule, want 2", n)
	}
}
