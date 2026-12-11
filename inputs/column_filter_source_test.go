package inputs

// A bound (source-mode) table's filter chip must actually filter, and must
// filter every row the source serves (see the bound-filter contract in
// tree_query.go): a rule the source accepts is the source's; any other rule
// applies in memory over the complete level — reading record-keyed cells by
// their Record value, since a field-bound column has no positional Texts.
// This began as the regression suite for the bugs table's "Id contains …"
// chip, which rendered but filtered nothing.

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// makeRecordTreeSource builds a bound Tree over field-keyed rows: one row per
// record, columns bound by Field.
func makeRecordTreeSource(records []map[string]any, cols []TreeColumn) *Tree {
	src := &SliceSource[map[string]any]{
		Items: records,
		Cols:  cols,
		Key:   func(r map[string]any) RowKey { return RowKey(r["id"].(string)) },
		Row: func(r map[string]any) Row {
			return Row{Key: RowKey(r["id"].(string)), Label: r["title"].(string), Record: r}
		},
	}
	tt := NewTree("tree-recsrc")
	tt.SetSource(src)
	return tt
}

func bugRecords() []map[string]any {
	return []map[string]any{
		{"id": "fa21cd24", "title": "hand-drawing"},
		{"id": "2b69592f", "title": "raw-color"},
		{"id": "f88be96f", "title": "chip-contrast"},
	}
}

var bugCols = []TreeColumn{
	{Title: "Name", Field: "title"},
	{Title: "Id", Field: "id"},
}

// recordRows turns records into Rows for the fake sources in tree_query_test.go.
func recordRows(records []map[string]any) []Row {
	rows := make([]Row, len(records))
	for i, r := range records {
		rows[i] = Row{Key: RowKey(r["id"].(string)), Label: r["title"].(string), Record: r}
	}
	return rows
}

// A source that cannot filter: the rule applies in memory over the loaded
// (here complete) rows, comparing the record value the cell displays.
func TestTreeSource_UnpushedFilterAppliesInMemory(t *testing.T) {
	tt := makeRecordTreeSource(bugRecords(), bugCols)
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("visible before filter: got %d want 3", got)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "2b6959"})
	vis := tt.VisibleNodes()
	if len(vis) != 1 || vis[0].Record["id"] != "2b69592f" {
		t.Fatalf("visible after id-contains filter: %d rows, want just 2b69592f", len(vis))
	}
	tt.ClearColumnFilter(1)
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("visible after clear: got %d want 3", got)
	}
}

// A rule the FilteringSource accepts is the source's job — it must NOT also
// apply in memory (the served rows are already the filtered result; a
// relation column would even compare an FK id against a name).
func TestTreeSource_DelegatedRuleSkipsInMemory(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: recordRows(bugRecords()), cols: bugCols}}
	tt := NewTree("tree-recsrc")
	tt.SetSource(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "no-row-matches-this"})
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("delegated column filtered in memory: got %d rows, want 3", got)
	}
}

// AND across columns may split: the accepted rules go to the source, and a
// rule over client-side row state stays local.
func TestTreeSource_AndSplitsDelegatedAndLocalRules(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: recordRows(bugRecords()), cols: bugCols}}
	tt := NewTree("tree-recsrc")
	tt.SetSource(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "ignored-by-the-fake"})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"})
	if _, ok := src.rules[1]; !ok || len(src.rules) != 1 {
		t.Fatalf("source rules = %v, want only column 1's data rule", src.rules)
	}
	if got := len(tt.VisibleNodes()); got != 0 {
		t.Fatalf("no row is selected, so the local rule hides all: got %d", got)
	}
}

// OR across columns cannot split between the source and memory: with a
// local rule in the OR, the data rule is not delegated and the level is
// evaluated in memory.
func TestTreeSource_OrWithLocalRuleKeepsEverythingInMemory(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: recordRows(bugRecords()), cols: bugCols}}
	tt := NewTree("tree-recsrc")
	tt.SetSource(src)
	tt.SetFilterLogic(FilterLogicOr)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "f88be96f"})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"})
	if len(src.rules) != 0 {
		t.Fatalf("an OR mixing local state was delegated: %v", src.rules)
	}
	vis := tt.VisibleNodes()
	if len(vis) != 1 || vis[0].Record["id"] != "f88be96f" {
		t.Fatalf("OR in memory: %d rows visible, want just f88be96f", len(vis))
	}
}
