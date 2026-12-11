package data

import "testing"

func pageSync(t *testing.T, src PagedSource[int], offset, limit int) Page[int] {
	t.Helper()
	var got Page[int]
	var gotErr error
	calls := 0
	src.Page("", offset, limit, func(p Page[int], err error) {
		calls++
		got, gotErr = p, err
	})
	if calls != 1 {
		t.Fatalf("Page invoked done %d times, want 1", calls)
	}
	if gotErr != nil {
		t.Fatalf("Page error: %v", gotErr)
	}
	return got
}

func TestConcat_PagesAcrossABoundary(t *testing.T) {
	a := &windowSource{n: 3}
	b := &windowSource{n: 3}
	c := NewConcat[int](a, b)

	// A window starting inside a and ending inside b.
	got := pageSync(t, c, 2, 3)
	want := []int{2, 0, 1} // a[2], then b[0], b[1]
	if len(got.Items) != len(want) {
		t.Fatalf("items = %v, want %v", got.Items, want)
	}
	for i, v := range want {
		if got.Items[i] != v {
			t.Errorf("items[%d] = %d, want %d (full: %v)", i, got.Items[i], v, got.Items)
		}
	}
	if got.Total != 6 {
		t.Errorf("Total = %d, want 6", got.Total)
	}
}

func TestConcat_PagesEntirelyWithinOnePart(t *testing.T) {
	a := &windowSource{n: 5}
	b := &windowSource{n: 5}
	c := NewConcat[int](a, b)

	got := pageSync(t, c, 1, 2)
	if len(got.Items) != 2 || got.Items[0] != 1 || got.Items[1] != 2 {
		t.Errorf("items = %v, want [1 2]", got.Items)
	}
	if got.Total != 10 {
		t.Errorf("Total = %d, want 10", got.Total)
	}
}

func TestConcat_OffsetPastFirstPartSkipsIt(t *testing.T) {
	a := &windowSource{n: 2}
	b := &windowSource{n: 4}
	c := NewConcat[int](a, b)

	got := pageSync(t, c, 2, 2) // first two items of b
	if len(got.Items) != 2 || got.Items[0] != 0 || got.Items[1] != 1 {
		t.Errorf("items = %v, want [0 1] (b's first two)", got.Items)
	}
}

func TestConcat_TotalSumWhenEverySized(t *testing.T) {
	a := &windowSource{n: 3}
	b := &windowSource{n: 4}
	cc := &windowSource{n: 5}
	c := NewConcat[int](a, b, cc)

	got := pageSync(t, c, 0, 1)
	if got.Total != 12 {
		t.Errorf("Total = %d, want 12 (3+4+5)", got.Total)
	}
}

func TestConcat_TotalIsMinusOneWhenAnyPartUnsized(t *testing.T) {
	a := &windowSource{n: 3}
	streaming := &windowSource{n: 100, cursor: true}
	c := NewConcat[int](a, streaming)

	got := pageSync(t, c, 0, 1)
	if got.Total != -1 {
		t.Errorf("Total = %d, want -1 (a streaming part)", got.Total)
	}
}

func TestConcat_EmptyParts(t *testing.T) {
	c := NewConcat[int]()
	got := pageSync(t, c, 0, 10)
	if len(got.Items) != 0 || got.Total != 0 {
		t.Errorf("empty Concat = %+v, want zero items and Total 0", got)
	}
}

func TestConcat_NonRootParentIsEmpty(t *testing.T) {
	a := &windowSource{n: 3}
	c := NewConcat[int](a)
	got := pageSync(t, c, 0, 10)
	if len(got.Items) != 3 {
		t.Fatalf("root page = %v, want 3 items", got.Items)
	}
	var gotNR Page[int]
	c.Page("some-parent", 0, 10, func(p Page[int], err error) { gotNR = p })
	if len(gotNR.Items) != 0 {
		t.Errorf("non-root parent returned %v, want empty", gotNR.Items)
	}
}

func TestConcat_RepublishesPartChanges(t *testing.T) {
	a := &windowSource{n: 2}
	b := &windowSource{n: 2}
	c := NewConcat[int](a, b)

	var got []Change[int]
	c.Changes().Subscribe(func(ch Change[int]) { got = append(got, ch) })

	a.changes.Publish(Change[int]{Kind: ChangeInsert, Key: "a1"})
	b.changes.Publish(Change[int]{Kind: ChangeRemove, Key: "b1"})

	if len(got) != 2 {
		t.Fatalf("republished %d changes, want 2", len(got))
	}
	if got[0].Key != "a1" || got[0].Kind != ChangeInsert {
		t.Errorf("first change = %+v, want a1 insert", got[0])
	}
	if got[1].Key != "b1" || got[1].Kind != ChangeRemove {
		t.Errorf("second change = %+v, want b1 remove", got[1])
	}
}

func TestConcat_CloseStopsForwarding(t *testing.T) {
	a := &windowSource{n: 2}
	b := &windowSource{n: 2}
	c := NewConcat[int](a, b)

	var got []Change[int]
	c.Changes().Subscribe(func(ch Change[int]) { got = append(got, ch) })

	c.Close()
	a.changes.Publish(Change[int]{Kind: ChangeInsert, Key: "a1"})
	b.changes.Publish(Change[int]{Kind: ChangeRemove, Key: "b1"})
	if len(got) != 0 {
		t.Fatalf("publish after Close reached the adapter: %+v, want none", got)
	}
}
