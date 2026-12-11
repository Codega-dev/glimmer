package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// TestFilterBarOrChipsArePrefixed: with FilterLogicOr every chip after the
// first reads "or " + its normal label; the first chip is unchanged.
func TestFilterBarOrChipsArePrefixed(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}, {Title: "Role"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "b"})
	tt.SetColumnFilter(2, ColumnFilter{Op: FilterEquals, Value: "c"})
	tt.SetFilterLogic(FilterLogicOr)

	b := NewFilterBar("bar", tt)
	defer b.Close()
	chips := childChips(b)
	if len(chips) != 3 {
		t.Fatalf("want 3 chips, got %d", len(chips))
	}
	want := []string{"Name is a", "or Status is b", "or Role is c"}
	for i, w := range want {
		if got := chips[i].Label.Text; got != w {
			t.Errorf("chip %d = %q, want %q", i, got, w)
		}
	}
}

// TestFilterBarAndChipsUnprefixed: with FilterLogicAnd no chip starts with "or ".
func TestFilterBarAndChipsUnprefixed(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}, {Title: "Role"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "b"})
	tt.SetColumnFilter(2, ColumnFilter{Op: FilterEquals, Value: "c"})
	tt.SetFilterLogic(FilterLogicAnd)

	b := NewFilterBar("bar", tt)
	defer b.Close()
	chips := childChips(b)
	if len(chips) != 3 {
		t.Fatalf("want 3 chips, got %d", len(chips))
	}
	want := []string{"Name is a", "Status is b", "Role is c"}
	for i, w := range want {
		if got := chips[i].Label.Text; got != w {
			t.Errorf("chip %d = %q, want %q", i, got, w)
		}
		if strings.HasPrefix(chips[i].Label.Text, filterChipOrPrefix) {
			t.Errorf("chip %d = %q has OR prefix under AND", i, chips[i].Label.Text)
		}
	}
}

// TestFilterBarPrefixFollowsLogicSwitch: switching AND→OR→AND rebuilds the
// chips with and then without the prefix through the filter-changed
// subscription (no manual rebuild call).
func TestFilterBarPrefixFollowsLogicSwitch(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "b"})

	b := NewFilterBar("bar", tt)
	defer b.Close()

	texts := func() []string {
		out := make([]string, 0, 2)
		for _, ch := range childChips(b) {
			out = append(out, ch.Label.Text)
		}
		return out
	}
	assert := func(want []string) {
		t.Helper()
		got := texts()
		if len(got) != len(want) {
			t.Fatalf("chips = %q, want %q", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("chips = %q, want %q", got, want)
			}
		}
	}

	assert([]string{"Name is a", "Status is b"})
	tt.SetFilterLogic(FilterLogicOr)
	assert([]string{"Name is a", "or Status is b"})
	tt.SetFilterLogic(FilterLogicAnd)
	assert([]string{"Name is a", "Status is b"})
}

// TestFilterBarOrPrefixOnNestedRuleChip: a nested rule's summary chip also
// gets the "or " prefix when it is not the first chip.
func TestFilterBarOrPrefixOnNestedRuleChip(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "a"})
	nested := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpContains, Ref: "Status", Val: "x"},
		{Op: predicate.OpContains, Ref: "Status", Val: "y"},
	}}
	tt.SetColumnRule(1, nested)
	tt.SetFilterLogic(FilterLogicOr)

	b := NewFilterBar("bar", tt)
	defer b.Close()
	chips := childChips(b)
	if len(chips) != 2 {
		t.Fatalf("want 2 chips, got %d", len(chips))
	}
	if got, want := chips[0].Label.Text, "Name is a"; got != want {
		t.Errorf("first chip = %q, want %q", got, want)
	}
	summary := predicate.SummarizeWithSchema(tt.ColumnRule(1), tt.FilterSchema())
	if want := filterChipOrPrefix + summary; chips[1].Label.Text != want {
		t.Errorf("nested chip = %q, want %q", chips[1].Label.Text, want)
	}
}

// TestFilterBarSingleOrChipUnprefixed: one active filter under OR has no prefix.
func TestFilterBarSingleOrChipUnprefixed(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "a"})
	tt.SetFilterLogic(FilterLogicOr)

	b := NewFilterBar("bar", tt)
	defer b.Close()
	chips := childChips(b)
	if len(chips) != 1 {
		t.Fatalf("want 1 chip, got %d", len(chips))
	}
	if got, want := chips[0].Label.Text, "Name is a"; got != want {
		t.Errorf("single OR chip = %q, want %q", got, want)
	}
}
