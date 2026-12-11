package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

// TestFilterSource_FiltersAndKeepsColumns: the wizard's function-source
// filter path — a SliceSource-backed DataSource wrapped by FilterSource
// serves only matching rows while advertising the inner column layout, so
// a bound Tree renders identically minus the filtered rows.
func TestFilterSource_FiltersAndKeepsColumns(t *testing.T) {
	type item struct{ name, state string }
	src := &SliceSource[item]{
		Items: []item{{"a", "open"}, {"b", "closed"}, {"c", "open"}},
		Cols:  []TreeColumn{{Title: "Name"}, {Title: "State"}},
		Key:   func(it item) RowKey { return RowKey(it.name) },
		Row: func(it item) Row {
			return Row{Key: RowKey(it.name), Label: it.name,
				Record: map[string]any{"name": it.name, "state": it.state}}
		},
	}
	f := FilterSource(src, data.RowClause{Field: "state", Op: data.RowEq, Value: "open"})

	if got := len(f.Columns()); got != 2 {
		t.Fatalf("Columns not forwarded: got %d, want 2", got)
	}
	var page Page
	f.Page("", 0, 0, func(p Page, err error) { page = p })
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("filtered page: total=%d items=%d, want 2/2", page.Total, len(page.Items))
	}
	for _, r := range page.Items {
		if r.Record["state"] != "open" {
			t.Fatalf("closed row leaked through the filter: %+v", r)
		}
	}
}
