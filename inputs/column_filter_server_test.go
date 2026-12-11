package inputs

import (
	"testing"
)

func TestTree_ColumnFilterClientSide(t *testing.T) {
	tw := NewTable("t")
	twSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}, Row{Key: "avocado", Label: "avocado"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tw.SetSource(twSrc)

	tw.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	if got := len(tw.VisibleNodes()); got != 2 {
		t.Fatalf("client filter 'a*': visible = %d; want 2 (apple, avocado)", got)
	}
}

// A rule the bound FilteringSource accepts is the source's job: the Tree
// must not also apply it to the rows the source served.
func TestTree_FilteringSourceRuleSkipsInMemory(t *testing.T) {
	tw := NewTable("t")
	src := &filteringRows{pagedRows: pagedRows{rows: []Row{{Key: "apple", Label: "apple"}, {Key: "banana", Label: "banana"}, {Key: "avocado", Label: "avocado"}}}}
	tw.SetSource(src)
	tw.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	if got := len(tw.VisibleNodes()); got != 3 {
		t.Errorf("delegated rule: all 3 served rows should stay visible, got %d", got)
	}
	if len(src.rules) != 1 {
		t.Errorf("the source should hold the rule, got %v", src.rules)
	}
}

func TestTree_SubscribeFilterChanged(t *testing.T) {
	tw := NewTable("t")
	twSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tw.SetSource(twSrc)

	var last map[int]ColumnFilter
	calls := 0
	unsub := tw.SubscribeFilterChanged(func(f map[int]ColumnFilter) { calls++; last = f })

	tw.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "x"})
	if calls != 1 {
		t.Fatalf("expected 1 notify, got %d", calls)
	}
	if cf, ok := last[1]; !ok || cf.Value != "x" {
		t.Errorf("notify payload lost column-1 filter: %v", last)
	}

	delete(last, 1)
	if len(tw.ColumnFilters()) != 1 {
		t.Errorf("delivered map should be a copy; Tree filters mutated: %v", tw.ColumnFilters())
	}

	unsub()
	tw.ClearColumnFilter(1)
	if calls != 1 {
		t.Errorf("after unsub, no further notifies; got %d", calls)
	}
}

func TestTree_FilterLogicOr(t *testing.T) {
	tw := NewTable("t")
	tw.AddColumn(TreeColumn{Title: "Color"})
	twSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}, Row{Key: "banana", Label: "banana", Texts: []string{"", "yellow"}}, Row{Key: "cherry", Label: "cherry", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tw.SetSource(twSrc)

	tw.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	tw.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "red"})

	if got := len(tw.VisibleNodes()); got != 1 {
		t.Fatalf("AND visible = %d; want 1 (apple)", got)
	}

	tw.SetFilterLogic(FilterLogicOr)
	if got := len(tw.VisibleNodes()); got != 2 {
		t.Fatalf("OR visible = %d; want 2 (apple, cherry)", got)
	}

	tw.SetFilterLogic(FilterLogicAnd)
	if got := len(tw.VisibleNodes()); got != 1 {
		t.Fatalf("back to AND visible = %d; want 1", got)
	}
}

func TestTree_SetFilterLogicNotifiesSubscribers(t *testing.T) {
	tw := NewTable("t")
	twSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tw.SetSource(twSrc)
	tw.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "a"})

	calls := 0
	tw.SubscribeFilterChanged(func(map[int]ColumnFilter) { calls++ })

	tw.SetFilterLogic(FilterLogicOr)
	if calls != 1 {
		t.Errorf("SetFilterLogic(Or): notify count = %d; want 1", calls)
	}
	tw.SetFilterLogic(FilterLogicOr)
	if calls != 1 {
		t.Errorf("duplicate SetFilterLogic: notify count = %d; want still 1", calls)
	}
}
