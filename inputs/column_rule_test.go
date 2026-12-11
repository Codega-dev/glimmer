package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// TestColumnFiltersLowersSingleLeaf pins the emitted-code ABI: a
// single-leaf rule lowers back to the identical ColumnFilter and pushes
// down.
func TestColumnFiltersLowersSingleLeaf(t *testing.T) {
	installCardTheme(t)
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpContains, Ref: "Status", Val: "ap"})
	f, ok := tt.ColumnFilters()[0]
	if !ok || f.Op != FilterContains || f.Value != "ap" {
		t.Fatalf("lowered filter = %+v %v, want {contains ap}", f, ok)
	}
	if !tt.PushdownStatus(0) {
		t.Error("single-leaf rule must push down")
	}
	if cols := tt.RuleColumns(); len(cols) != 1 || cols[0] != 0 {
		t.Errorf("RuleColumns = %v, want [0]", cols)
	}
}

// TestNestedRuleDoesNotPushDown pins the explicit pushdown cliff: a nested
// rule never reaches ColumnFilters (the emitted-code ABI), records// PushdownStatus false, and still filters rows in memory.
func TestNestedRuleDoesNotPushDown(t *testing.T) {
	installCardTheme(t)
	tt := NewTable("t")
	rows := []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}
	cols := []TreeColumn{{Title: "Name"}}
	tt.SetSource(&pagedRows{rows: rows, cols: cols})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpContains, Ref: "Name", Val: "a"},
		{Op: predicate.OpContains, Ref: "Name", Val: "p"},
	}})
	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Error("nested rule must not lower into ColumnFilters")
	}
	if tt.PushdownStatus(0) {
		t.Error("nested rule must report PushdownStatus false")
	}
	if cols := tt.RuleColumns(); len(cols) != 1 {
		t.Errorf("RuleColumns = %v, want [0]", cols)
	}
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("nested in-memory filter: want 1 visible row (apple), got %d", n)
	}
}

// TestPushdownStatus_SliceSourceIsLocal pins that complete local data never
// pays the load cost: a Tree over an in-memory SliceSource reports its rules
// push down (flat or nested), while the same nested rule over a source that
// cannot filter does not.
func TestPushdownStatus_SliceSourceIsLocal(t *testing.T) {
	installCardTheme(t)
	nested := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpContains, Ref: "Name", Val: "a"},
		{Op: predicate.OpContains, Ref: "Name", Val: "p"},
	}}
	flat := predicate.Node{Op: predicate.OpContains, Ref: "Name", Val: "ap"}

	local := NewTable("t")
	local.SetColumns([]TreeColumn{{Title: "Name"}})
	local.SetSource(&SliceSource[Row]{Items: []Row{{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	local.SetColumnRule(0, nested)
	if !local.PushdownStatus(0) {
		t.Error("nested rule over SliceSource: PushdownStatus = false, want true")
	}
	local.SetColumnRule(0, flat)
	if !local.PushdownStatus(0) {
		t.Error("flat rule over SliceSource: PushdownStatus = false, want true")
	}

	remote := NewTable("r")
	remote.SetSource(&pagedRows{rows: []Row{{Key: "apple", Label: "apple"}}, cols: []TreeColumn{{Title: "Name"}}})
	remote.SetColumnRule(0, nested)
	if remote.PushdownStatus(0) {
		t.Error("nested rule over a source that cannot filter: PushdownStatus = true, want false")
	}
}

// TestColumnRuleBlankClears pins that drafts clear instead of filtering.
func TestColumnRuleBlankClears(t *testing.T) {
	installCardTheme(t)
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "x"})
	tt.SetColumnRule(0, predicate.Node{})
	if len(tt.RuleColumns()) != 0 {
		t.Errorf("blank rule must clear, got %v", tt.RuleColumns())
	}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "x"})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpEq, Ref: "", Val: "x"})
	if len(tt.RuleColumns()) != 0 {
		t.Errorf("ref-less leaf must clear, got %v", tt.RuleColumns())
	}
}

// TestColumnRuleRoundTrip pins lowering across the funnel vocabulary.
func TestColumnRuleRoundTrip(t *testing.T) {
	installCardTheme(t)
	cases := []ColumnFilter{
		{Op: FilterContains, Value: "ap"},
		{Op: FilterEquals, Value: "open"},
		{Op: FilterNotEquals, Value: "shut"},
		{Op: FilterStartsWith, Value: "ap"},
		{Op: FilterGreaterThan, Value: "9"},
		{Op: FilterLessThan, Value: "9"},
		{Op: FilterIsOneOf, Values: []string{"a", "b"}},
		{Op: FilterIsNotOneOf, Values: []string{"z"}},
	}
	for _, f := range cases {
		n := columnFilterToNode(0, f, nil)
		back, ok := nodeToColumnFilter(n)
		if !ok {
			t.Errorf("op %d: failed to lower", f.Op)
			continue
		}
		if back.Op != f.Op || back.Value != f.Value || len(back.Values) != len(f.Values) {
			t.Errorf("op %d: round trip = %+v, want %+v", f.Op, back, f)
		}
	}
}

// TestProgramAgreesWithMatches fuzzes Program.Match against the legacy
// ColumnFilter.matches over sane values (spacing, case, numerics).
// Empty operands are excluded: the tree drops them before compiling,
// so no program ever carries one.
func TestProgramAgreesWithMatches(t *testing.T) {
	installCardTheme(t)
	filters := []ColumnFilter{
		{Op: FilterContains, Value: "ap"},
		{Op: FilterContains, Value: " ap "},
		{Op: FilterEquals, Value: "apple"},
		{Op: FilterEquals, Value: " Apple "},
		{Op: FilterNotEquals, Value: "banana"},
		{Op: FilterStartsWith, Value: "app"},
		{Op: FilterStartsWith, Value: " APP"},
		{Op: FilterGreaterThan, Value: "9"},
		{Op: FilterGreaterThan, Value: " 9 "},
		{Op: FilterLessThan, Value: "9"},
		{Op: FilterIsOneOf, Values: []string{"a", "b"}},
		{Op: FilterIsOneOf, Values: []string{" A ", "B"}},
		{Op: FilterIsNotOneOf, Values: []string{"z"}},
	}
	cells := []string{"apple", "Apple", " apple ", "APPLE PIE", "banana", "", " 10 ", "5", "abc", "a", "Z"}
	for _, f := range filters {
		n := columnFilterToNode(0, f, nil)
		n.Ref = "c"
		prog, err := predicate.Compile(n)
		if err != nil {
			t.Fatalf("compile %+v: %v", f, err)
		}
		for _, cell := range cells {
			resolve := predicate.Resolver(func(ref string) any { return cell })
			if got, want := prog.Match(resolve), f.matches(cell); got != want {
				t.Errorf("op %d value %q cell %q: program=%v legacy=%v", f.Op, f.Value, cell, got, want)
			}
		}
	}
}

// TestSetColumnRuleFlattensSameOp: a stored same-operator nesting reads
// back flat — back-to-back combinators for one list are invalid,
// however the rule arrived.
func TestSetColumnRuleFlattensSameOp(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpContains, Ref: "Name", Val: "a"},
		}},
		{Op: predicate.OpContains, Ref: "Name", Val: "b"},
	}})
	got := tt.ColumnRule(0)
	if got.Op != predicate.OpAnd || len(got.Args) != 2 {
		t.Fatalf("stored rule = %+v, want flat and with 2 leaves", got)
	}
}
