package data

import "testing"

// TestStringsRows_KeyedDeltas proves the adapter's contract: rows carry the
// underlying items' stable keys, and index-addressed Strings mutations arrive
// as keyed Change[Row] deltas that still address the right logical item after
// neighbours shifted its index.
func TestStringsRows_KeyedDeltas(t *testing.T) {
	s := NewStrings("required", "min=5", "email")
	sr := NewStringsRows(s)

	var got []Change[Row]
	sr.Changes().Subscribe(func(ch Change[Row]) { got = append(got, ch) })

	var page Page[Row]
	sr.Page("", 0, 0, func(p Page[Row], err error) { page = p })
	if len(page.Items) != 3 || page.Total != 3 {
		t.Fatalf("page = %+v", page)
	}
	for i, r := range page.Items {
		if r.Key != s.KeyAt(i) || r.Label != s.At(i) {
			t.Errorf("row %d = %+v, want key %q label %q", i, r, s.KeyAt(i), s.At(i))
		}
	}

	minKey := s.KeyAt(1)
	s.Remove(0) // shift min=5 to index 0 — its key must not change
	if s.IndexOfKey(minKey) != 0 {
		t.Fatalf("IndexOfKey after shift = %d, want 0", s.IndexOfKey(minKey))
	}
	s.SetAt(0, "min=10")
	if len(got) != 2 {
		t.Fatalf("want 2 deltas, got %d: %+v", len(got), got)
	}
	if got[0].Kind != ChangeRemove || got[0].Key == "" {
		t.Errorf("remove delta not keyed: %+v", got[0])
	}
	if got[1].Kind != ChangeUpdate || got[1].Key != minKey || got[1].Item == nil || got[1].Item.Label != "min=10" {
		t.Errorf("update delta wrong: %+v", got[1])
	}
}

// After Close, a mutation on the underlying Strings must not reach the
// adapter — the escape hatch for a StringsRows built for one render and
// discarded before the Strings it wrapped.
func TestStringsRows_CloseStopsForwarding(t *testing.T) {
	s := NewStrings("a", "b")
	sr := NewStringsRows(s)
	var got []Change[Row]
	sr.Changes().Subscribe(func(ch Change[Row]) { got = append(got, ch) })

	sr.Close()
	s.Append("c")
	if len(got) != 0 {
		t.Fatalf("mutation after Close reached the adapter: %+v, want none", got)
	}
}
