package data

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func rec(kv ...any) Row {
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return Row{Record: m}
}

func TestMatchRow_Ops(t *testing.T) {
	r := rec("state", "open", "count", 3, "done", true, "note", nil)
	cases := []struct {
		name string
		c    RowClause
		want bool
	}{
		{"eq hit", RowClause{Field: "state", Op: RowEq, Value: "open"}, true},
		{"eq miss", RowClause{Field: "state", Op: RowEq, Value: "closed"}, false},
		{"eq bool printed", RowClause{Field: "done", Op: RowEq, Value: "true"}, true},
		{"eq int printed", RowClause{Field: "count", Op: RowEq, Value: "3"}, true},
		{"eq nil is empty", RowClause{Field: "note", Op: RowEq, Value: ""}, true},
		{"neq hit", RowClause{Field: "state", Op: RowNeq, Value: "closed"}, true},
		{"neq miss", RowClause{Field: "state", Op: RowNeq, Value: "open"}, false},
		{"contains case-insensitive", RowClause{Field: "state", Op: RowContains, Value: "OP"}, true},
		{"contains miss", RowClause{Field: "state", Op: RowContains, Value: "zz"}, false},
		// A field the row doesn't describe fails every op — including neq
		// (SQL NULL != x), so filters never resurrect undescribed rows.
		{"missing field eq", RowClause{Field: "ghost", Op: RowEq, Value: ""}, false},
		{"missing field neq", RowClause{Field: "ghost", Op: RowNeq, Value: "x"}, false},
	}
	for _, tc := range cases {
		if got := MatchRow(r, []RowClause{tc.c}); got != tc.want {
			t.Errorf("%s: MatchRow = %v, want %v", tc.name, got, tc.want)
		}
	}
	if !MatchRow(r, nil) {
		t.Error("empty clause list must match everything")
	}
	and := []RowClause{{Field: "state", Op: RowEq, Value: "open"}, {Field: "count", Op: RowEq, Value: "4"}}
	if MatchRow(r, and) {
		t.Error("AND semantics: one failing clause must fail the row")
	}
}

// fakeRows is a minimal in-memory PagedSource[Row] honoring the
// limit<=0 = "all remaining" convention FilterRows depends on.
type fakeRows struct {
	rows    []Row
	changes core.Publisher[Change[Row]]
}

func (s *fakeRows) Changes() *core.Publisher[Change[Row]] { return &s.changes }

func (s *fakeRows) Page(_ Key, offset, limit int, done func(Page[Row], error)) {
	total := len(s.rows)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(Page[Row]{Items: s.rows[offset:end], Total: total}, nil)
}

func TestFilterRows_PagesFilteredWindow(t *testing.T) {
	src := &fakeRows{rows: []Row{
		rec("state", "open", "n", 1),
		rec("state", "closed", "n", 2),
		rec("state", "open", "n", 3),
		rec("state", "open", "n", 4),
	}}
	f := FilterRows(src, RowClause{Field: "state", Op: RowEq, Value: "open"})

	var got Page[Row]
	f.Page("", 0, 0, func(p Page[Row], err error) { got = p })
	if got.Total != 3 || len(got.Items) != 3 {
		t.Fatalf("full window: total=%d items=%d, want 3/3", got.Total, len(got.Items))
	}

	// Windowing applies AFTER filtering: offset 1 limit 1 of the filtered
	// view is the row n=3, and Total stays the filtered count.
	f.Page("", 1, 1, func(p Page[Row], err error) { got = p })
	if got.Total != 3 || len(got.Items) != 1 || got.Items[0].Record["n"] != 3 {
		t.Fatalf("window [1,2): got total=%d items=%v", got.Total, got.Items)
	}
}

func TestFilterRows_ForwardsChangesAsReload(t *testing.T) {
	src := &fakeRows{rows: []Row{rec("state", "open")}}
	f := FilterRows(src)
	var seen []Change[Row]
	f.Changes().Subscribe(func(c Change[Row]) { seen = append(seen, c) })

	src.changes.Publish(Change[Row]{Kind: ChangeInsert, Index: 5, Key: "k"})
	if len(seen) != 1 || seen[0].Kind != ChangeReload {
		t.Fatalf("inner delta must surface as ChangeReload; got %+v", seen)
	}
}

func TestFilterRows_CloseStopsForwarding(t *testing.T) {
	src := &fakeRows{rows: []Row{rec("state", "open")}}
	f := FilterRows(src)
	var seen []Change[Row]
	f.Changes().Subscribe(func(c Change[Row]) { seen = append(seen, c) })

	f.(*filteredRows).Close()
	src.changes.Publish(Change[Row]{Kind: ChangeInsert, Index: 5, Key: "k"})
	if len(seen) != 0 {
		t.Fatalf("publish after Close reached the adapter: %+v, want none", seen)
	}
}
