package inputs

import (
	"reflect"
	"testing"
)

// catKey/catRow build a SliceSource[string] used as a fixture in the
// windowing tests. Each row's Key is the string itself; Label echoes the
// content.
func newStringSource(items []string) *SliceSource[string] {
	return &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
}

// TestSliceSource_ChildrenWindowSlice covers the (offset, limit)
// windowing contract: a request straddling the slice's tail clamps to
// available rows and reports the full Total.
func TestSliceSource_ChildrenWindowSlice(t *testing.T) {
	src := newStringSource([]string{"a", "b", "c", "d", "e"})
	got := capturePage(t, src, "", 1, 3)
	if got.Total != 5 {
		t.Fatalf("total: got %d want 5", got.Total)
	}
	want := []RowKey{"b", "c", "d"}
	if !sameKeys(got.Items, want) {
		t.Fatalf("rows: got %v want %v", rowsKeys(got.Items), want)
	}
}

// TestSliceSource_ChildrenLimitZeroReturnsAll documents the "limit==0
// means all from offset" shortcut consumers can rely on.
func TestSliceSource_ChildrenLimitZeroReturnsAll(t *testing.T) {
	src := newStringSource([]string{"a", "b", "c"})
	got := capturePage(t, src, "", 0, 0)
	if len(got.Items) != 3 || got.Total != 3 {
		t.Fatalf("got %d rows / total=%d, want 3/3", len(got.Items), got.Total)
	}
}

// TestSliceSource_ChildrenOffsetClamp confirms an offset past the end
// returns an empty Page with the right Total (not a panic).
func TestSliceSource_ChildrenOffsetClamp(t *testing.T) {
	src := newStringSource([]string{"a", "b"})
	got := capturePage(t, src, "", 99, 10)
	if len(got.Items) != 0 || got.Total != 2 {
		t.Fatalf("got %d rows / total=%d, want 0/2", len(got.Items), got.Total)
	}
}

// TestSliceSource_ChildrenNestedViaKids exercises the nested-children
// path: a parent's RowKey resolves via the Kids callback.
func TestSliceSource_ChildrenNestedViaKids(t *testing.T) {
	type node struct {
		id   string
		kids []node
	}
	src := &SliceSource[node]{
		Items: []node{
			{id: "a"},
			{id: "b", kids: []node{{id: "b1"}, {id: "b2"}}},
		},
		Key:  func(n node) RowKey { return RowKey(n.id) },
		Row:  func(n node) Row { return Row{Key: RowKey(n.id), Label: n.id, HasKids: len(n.kids) > 0} },
		Kids: func(n node) []node { return n.kids },
	}
	got := capturePage(t, src, "b", 0, 0)
	if len(got.Items) != 2 || got.Items[0].Key != "b1" || got.Items[1].Key != "b2" {
		t.Fatalf("kids of b: got %+v", got.Items)
	}
}

// TestSliceSource_AppendPublishesInsert verifies the mutator broadcast
// — the Change carries Kind/Parent/Index/Key consistent with the post-
// mutation slice.
func TestSliceSource_AppendPublishesInsert(t *testing.T) {
	src := newStringSource([]string{"a"})
	got := collectChanges(t, src, func() { src.Append("b") })
	if len(got) != 1 {
		t.Fatalf("expected 1 change, got %d", len(got))
	}
	c := got[0]
	if c.Kind != ChangeInsert || c.Parent != "" || c.Index != 1 || c.Key != "b" || c.Item == nil || c.Item.Label != "b" {
		t.Fatalf("Append change: %+v (row=%+v)", c, c.Item)
	}
	if !reflect.DeepEqual(src.Items, []string{"a", "b"}) {
		t.Fatalf("items after Append: %v", src.Items)
	}
}

// TestSliceSource_InsertAtIndex verifies Insert at a mid-slice index
// shifts later rows and fires Insert with the correct Index.
func TestSliceSource_InsertAtIndex(t *testing.T) {
	src := newStringSource([]string{"a", "c"})
	got := collectChanges(t, src, func() { src.Insert(1, "b") })
	if len(got) != 1 || got[0].Index != 1 || got[0].Key != "b" {
		t.Fatalf("Insert change: %+v", got)
	}
	if !reflect.DeepEqual(src.Items, []string{"a", "b", "c"}) {
		t.Fatalf("items after Insert: %v", src.Items)
	}
}

// TestSliceSource_UpdateReplacesAndPublishes covers the Update mutator
// — the Change carries the new Row payload and the slice entry is
// replaced.
func TestSliceSource_UpdateReplacesAndPublishes(t *testing.T) {
	src := &SliceSource[string]{
		Items: []string{"alpha", "beta"},
		Key:   func(s string) RowKey { return RowKey(s[:1]) },
		Row:   func(s string) Row { return Row{Key: RowKey(s[:1]), Label: s} },
	}
	got := collectChanges(t, src, func() { src.Update("b", "BIG") })
	if len(got) != 1 || got[0].Kind != ChangeUpdate || got[0].Key != "b" {
		t.Fatalf("Update change: %+v", got)
	}
	if got[0].Item == nil || got[0].Item.Label != "BIG" {
		t.Fatalf("Update row payload: %+v", got[0].Item)
	}
	if src.Items[1] != "BIG" {
		t.Fatalf("Items[1] after Update: %q", src.Items[1])
	}
}

// TestSliceSource_RemoveDeletesAndPublishes covers the Remove mutator.
func TestSliceSource_RemoveDeletesAndPublishes(t *testing.T) {
	src := newStringSource([]string{"a", "b", "c"})
	got := collectChanges(t, src, func() { src.Remove("b") })
	if len(got) != 1 || got[0].Kind != ChangeRemove || got[0].Key != "b" {
		t.Fatalf("Remove change: %+v", got)
	}
	if !reflect.DeepEqual(src.Items, []string{"a", "c"}) {
		t.Fatalf("items after Remove: %v", src.Items)
	}
}

// TestSliceSource_ReloadPublishesReload confirms Reload broadcasts a
// coarse Change so Tree re-pages from scratch.
func TestSliceSource_ReloadPublishesReload(t *testing.T) {
	src := newStringSource([]string{"a", "b"})
	got := collectChanges(t, src, func() {
		src.Items = []string{"x", "y", "z"} // direct mutation
		src.Reload()
	})
	if len(got) != 1 || got[0].Kind != ChangeReload || got[0].Parent != "" {
		t.Fatalf("Reload change: %+v", got)
	}
}

// TestSliceSource_UpdateMissingKeyIsNoop guards against a stray
// publish when the key isn't in the slice.
func TestSliceSource_UpdateMissingKeyIsNoop(t *testing.T) {
	src := newStringSource([]string{"a"})
	got := collectChanges(t, src, func() { src.Update("nope", "x") })
	if len(got) != 0 {
		t.Fatalf("Update missing: expected 0 changes, got %d (%+v)", len(got), got)
	}
}

// capturePage runs src.Children synchronously and returns the Page (or
// fails the test on error / missing done).
func capturePage(t *testing.T, src DataSource, parent RowKey, offset, limit int) Page {
	t.Helper()
	var (
		got    Page
		gotErr error
		fired  bool
	)
	src.Page(parent, offset, limit, func(p Page, err error) {
		got = p
		gotErr = err
		fired = true
	})
	if !fired {
		t.Fatalf("Page done callback never fired")
	}
	if gotErr != nil {
		t.Fatalf("Page error: %v", gotErr)
	}
	return got
}

// collectChanges subscribes to src.Changes() for the duration of fn and
// returns the captured deltas in publish order.
func collectChanges(t *testing.T, src DataSource, fn func()) []Change {
	t.Helper()
	var got []Change
	unsub := src.Changes().Subscribe(func(c Change) { got = append(got, c) })
	defer unsub()
	fn()
	return got
}

// sameKeys is true when rows' Keys, in order, match want.
func sameKeys(rows []Row, want []RowKey) bool {
	if len(rows) != len(want) {
		return false
	}
	for i, r := range rows {
		if r.Key != want[i] {
			return false
		}
	}
	return true
}

// rowsKeys extracts a []RowKey for diagnostic output.
func rowsKeys(rows []Row) []RowKey {
	out := make([]RowKey, len(rows))
	for i, r := range rows {
		out[i] = r.Key
	}
	return out
}
