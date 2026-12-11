package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

func queryTestCols() []TreeColumn {
	return []TreeColumn{{Title: "Title", Field: "title"}, {Title: "Kind", Field: "kind"}}
}

func queryTestRoot() *TreeNode {
	return &TreeNode{Expanded: true, Children: []*TreeNode{
		{Label: "a", Record: map[string]any{"title": "apple", "kind": "Paid"}},
		{Label: "b", Record: map[string]any{"title": "apricot", "kind": "Pending"}},
		{Label: "c", Record: map[string]any{"title": "banana", "kind": "Paid"}},
	}}
}

func queryVisibleLabels(tt *Tree) string {
	out := make([]string, 0, len(tt.VisibleNodes()))
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return strings.Join(out, ",")
}

func TestTreeQuery_RoundTripAcrossReorder(t *testing.T) {
	tt := NewTable("q1")
	tt.SetColumns(queryTestCols())
	tt.SetRoot(queryTestRoot())
	// Funnel API on title, rule API on kind.
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	tt.SetColumnRule(1, predicate.Node{Op: predicate.OpEq, Ref: "kind", Val: "Paid"})
	tt.toggleSort(0)
	q := tt.Query()
	if q.Sort.Field != "title" || q.Sort.Dir != SortAsc {
		t.Fatalf("Query sort = %+v, want title/asc", q.Sort)
	}
	enc := EncodeTreeQuery(q)
	dec, err := DecodeTreeQuery(enc)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !q.Equal(dec) {
		t.Fatalf("decode mismatch:\n%s\nvs\n%s", enc, EncodeTreeQuery(dec))
	}
	// Fresh tree, columns reversed.
	tt2 := NewTable("q2")
	tt2.SetColumns([]TreeColumn{{Title: "Kind", Field: "kind"}, {Title: "Title", Field: "title"}})
	tt2.SetRoot(queryTestRoot())
	if err := tt2.SetQuery(dec); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if got, want := queryVisibleLabels(tt2), queryVisibleLabels(tt); got != want {
		t.Fatalf("visible after reorder = %q, want %q", got, want)
	}
	if !tt2.Query().Equal(q) {
		t.Fatalf("query after reorder mismatch:\n%s\nvs\n%s", EncodeTreeQuery(tt2.Query()), enc)
	}
}

func TestTreeQuery_OrLogicRoundTrips(t *testing.T) {
	tt := NewTable("qor")
	tt.SetColumns(queryTestCols())
	tt.SetRoot(queryTestRoot())
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "ap"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "Paid"})
	tt.SetFilterLogic(FilterLogicOr)
	q := tt.Query()
	enc := EncodeTreeQuery(q)
	dec, err := DecodeTreeQuery(enc)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	tt2 := NewTable("qor2")
	tt2.SetColumns(queryTestCols())
	tt2.SetRoot(queryTestRoot())
	if err := tt2.SetQuery(dec); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if got, want := queryVisibleLabels(tt2), queryVisibleLabels(tt); got != want {
		t.Fatalf("OR visible = %q, want %q", got, want)
	}
	if tt2.FilterLogicOf() != FilterLogicOr {
		t.Fatalf("logic = %v, want OR", tt2.FilterLogicOf())
	}
	if !tt2.Query().Equal(q) {
		t.Fatalf("OR query mismatch:\n%s\nvs\n%s", EncodeTreeQuery(tt2.Query()), enc)
	}
}

func TestTreeQuery_EncodingByteStable(t *testing.T) {
	a := TreeQuery{Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "x"},
		{Op: predicate.OpEq, Ref: "kind", Val: "y"},
	}}, Sort: QuerySort{Field: "title", Dir: SortAsc}}
	b := TreeQuery{Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "kind", Val: "y"},
		{Op: predicate.OpEq, Ref: "title", Val: "x"},
	}}, Sort: QuerySort{Field: "title", Dir: SortAsc}}
	if EncodeTreeQuery(a) != EncodeTreeQuery(b) {
		t.Fatalf("and order changed encoding:\n%s\nvs\n%s", EncodeTreeQuery(a), EncodeTreeQuery(b))
	}
	c := TreeQuery{Where: predicate.Node{Op: predicate.OpIn, Ref: "kind", Val: []any{"b", "a"}}}
	d := TreeQuery{Where: predicate.Node{Op: predicate.OpIn, Ref: "kind", Val: []any{"a", "b"}}}
	if EncodeTreeQuery(c) != EncodeTreeQuery(d) {
		t.Fatalf("set order changed encoding:\n%s\nvs\n%s", EncodeTreeQuery(c), EncodeTreeQuery(d))
	}
	if !a.Equal(b) || !c.Equal(d) {
		t.Fatal("Equal must hold for order-permuted queries")
	}
}

func TestTreeQuery_UnknownRefErrorsAndChangesNothing(t *testing.T) {
	tt := NewTable("qunk")
	tt.SetColumns(queryTestCols())
	tt.SetRoot(queryTestRoot())
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	before := tt.Query()
	beforeRules := tt.RuleColumns()
	if err := tt.SetQuery(TreeQuery{Where: predicate.Node{Op: predicate.OpEq, Ref: "nope", Val: "x"}}); err == nil {
		t.Fatal("unknown field must error")
	} else if !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("error must list the ref, got %v", err)
	}
	if got := tt.RuleColumns(); len(got) != len(beforeRules) {
		t.Fatalf("rules changed on error: %v", got)
	}
	if !tt.Query().Equal(before) {
		t.Fatal("Query changed on unknown-field error")
	}
	if err := tt.SetQuery(TreeQuery{Sort: QuerySort{Field: "nope", Dir: SortAsc}}); err == nil {
		t.Fatal("unknown sort field must error")
	}
	if !tt.Query().Equal(before) {
		t.Fatal("Query changed on unknown-sort error")
	}
}

func TestTreeQuery_TwoColumnChildErrors(t *testing.T) {
	tt := NewTable("q2col")
	tt.SetColumns(queryTestCols())
	tt.SetRoot(queryTestRoot())
	before := tt.Query()
	inner := predicate.Node{Op: predicate.OpOr, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "apple"},
		{Op: predicate.OpEq, Ref: "kind", Val: "Paid"},
	}}
	q := TreeQuery{Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{inner}}}
	if err := tt.SetQuery(q); err == nil {
		t.Fatal("two-column child must error")
	} else if !strings.Contains(err.Error(), "two columns") {
		t.Fatalf("error must name the multi-column problem, got %v", err)
	}
	if !tt.Query().Equal(before) {
		t.Fatal("Query changed on two-column error")
	}
	if len(tt.RuleColumns()) != 0 {
		t.Fatalf("rules = %v, want none after failed SetQuery", tt.RuleColumns())
	}
}

func TestTreeQuery_BoundSourceSinglePush(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: ticketRows(30, 1, 2), cols: queryCols}}
	tt := boundTree(src)
	baseCalls, baseRules := src.calls, src.setRules
	q := TreeQuery{Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "t001"},
		{Op: predicate.OpEq, Ref: "kind", Val: "tasks"},
	}}}
	if err := tt.SetQuery(q); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if src.setRules-baseRules != 1 {
		t.Fatalf("SetRules calls = %d, want exactly 1", src.setRules-baseRules)
	}
	if src.calls-baseCalls != 1 {
		t.Fatalf("page fetches = %d, want exactly 1 refresh", src.calls-baseCalls)
	}
}

func TestTreeQuery_SubscribeFiresOnce(t *testing.T) {
	tt := NewTable("qsub")
	tt.SetColumns(queryTestCols())
	tt.SetRoot(queryTestRoot())
	var got []TreeQuery
	unsub := tt.SubscribeQueryChanged(func(q TreeQuery) { got = append(got, q) })
	defer unsub()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	if len(got) != 1 {
		t.Fatalf("funnel apply fired %d times, want 1", len(got))
	}
	tt.toggleSort(0)
	if len(got) != 2 {
		t.Fatalf("header sort fired %d times, want 2 total", len(got))
	}
	q := tt.Query()
	// No-op SetQuery must not fire.
	if err := tt.SetQuery(q); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("no-op SetQuery fired, total %d want 2", len(got))
	}
	// Real SetQuery fires once.
	q2 := q
	q2.Where = predicate.Node{Op: predicate.OpEq, Ref: "kind", Val: "Paid"}
	if err := tt.SetQuery(q2); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("SetQuery fired %d times total, want 3", len(got))
	}
	if !got[2].Equal(q2) {
		t.Fatalf("published query mismatch:\n%s\nvs\n%s", EncodeTreeQuery(got[2]), EncodeTreeQuery(q2))
	}
}
