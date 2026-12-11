package data

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// windowSource serves ints by window. cursor reports Total -1; clamp caps
// every page below the requested limit (a server enforcing its own page
// size); failAt errors the fetch at that offset.
type windowSource struct {
	n       int
	cursor  bool
	clamp   int
	failAt  int
	calls   int
	changes core.Publisher[Change[int]]
}

func (w *windowSource) Changes() *core.Publisher[Change[int]] { return &w.changes }

func (w *windowSource) Page(_ Key, offset, limit int, done func(Page[int], error)) {
	w.calls++
	if w.failAt > 0 && offset == w.failAt {
		done(Page[int]{}, errors.New("boom"))
		return
	}
	if w.clamp > 0 && limit > w.clamp {
		limit = w.clamp
	}
	end := offset + limit
	if end > w.n {
		end = w.n
	}
	if offset > w.n {
		offset = w.n
	}
	items := make([]int, 0, end-offset)
	for i := offset; i < end; i++ {
		items = append(items, i)
	}
	total := w.n
	if w.cursor {
		total = -1
	}
	done(Page[int]{Items: items, Total: total}, nil)
}

func fetchAllSync(t *testing.T, src PagedSource[int]) ([]int, error) {
	t.Helper()
	var got []int
	var gotErr error
	calls := 0
	FetchAll(src, "", func(items []int, err error) {
		calls++
		got, gotErr = items, err
	})
	if calls != 1 {
		t.Fatalf("done called %d times, want exactly 1", calls)
	}
	return got, gotErr
}

func TestFetchAll_ReadsEveryItem(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  *windowSource
	}{
		{"sized", &windowSource{n: 1234}},
		{"cursor", &windowSource{n: 1234, cursor: true}},
		{"server clamps its page", &windowSource{n: 1234, cursor: true, clamp: 50}},
		{"sized and clamped", &windowSource{n: 1234, clamp: 50}},
		{"empty", &windowSource{n: 0, cursor: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fetchAllSync(t, tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.src.n {
				t.Fatalf("read %d items, want all %d", len(got), tc.src.n)
			}
			for i, v := range got {
				if v != i {
					t.Fatalf("item %d = %d: pages out of order", i, v)
				}
			}
		})
	}
}

// A sized source stops at Total without a trailing empty request.
func TestFetchAll_SizedStopsAtTotal(t *testing.T) {
	src := &windowSource{n: FetchAllPageSize * 2}
	if _, err := fetchAllSync(t, src); err != nil {
		t.Fatal(err)
	}
	if src.calls != 2 {
		t.Fatalf("sized source fetched %d pages, want 2", src.calls)
	}
}

// An error discards the partial set: a caller must never mistake it for
// the whole.
func TestFetchAll_ErrorDiscardsPartialSet(t *testing.T) {
	src := &windowSource{n: 2000, cursor: true, failAt: FetchAllPageSize}
	got, err := fetchAllSync(t, src)
	if err == nil {
		t.Fatal("want the page error")
	}
	if got != nil {
		t.Fatalf("got %d items alongside the error, want none", len(got))
	}
}

// stuckSource ignores offset and never serves an empty page: the walk must
// end in an error, never spin forever or truncate silently.
type stuckSource struct {
	changes core.Publisher[Change[int]]
}

func (s *stuckSource) Changes() *core.Publisher[Change[int]] { return &s.changes }
func (s *stuckSource) Page(_ Key, _, _ int, done func(Page[int], error)) {
	done(Page[int]{Items: []int{1, 2, 3}, Total: -1}, nil)
}

func TestFetchAll_NeverExhaustedSourceErrors(t *testing.T) {
	got, err := fetchAllSync(t, &stuckSource{})
	if !errors.Is(err, ErrSourceNeverExhausted) {
		t.Fatalf("err = %v, want ErrSourceNeverExhausted", err)
	}
	if got != nil {
		t.Fatalf("got %d items alongside the error, want none", len(got))
	}
}

// asyncSource delivers each page later, from a queue the test drains, the
// way a server source delivers through Poll.
type asyncSource struct {
	n       int
	queue   []func()
	changes core.Publisher[Change[int]]
}

func (a *asyncSource) Changes() *core.Publisher[Change[int]] { return &a.changes }
func (a *asyncSource) Page(_ Key, offset, limit int, done func(Page[int], error)) {
	a.queue = append(a.queue, func() {
		end := offset + limit
		if end > a.n {
			end = a.n
		}
		var items []int
		for i := offset; i < end; i++ {
			items = append(items, i)
		}
		done(Page[int]{Items: items, Total: -1}, nil)
	})
}

func TestFetchAll_AsyncSourceReadsEveryItem(t *testing.T) {
	src := &asyncSource{n: 1234}
	var got []int
	finished := false
	FetchAll[int](src, "", func(items []int, err error) {
		if err != nil {
			t.Error(err)
		}
		got, finished = items, true
	})
	for i := 0; i < 100 && len(src.queue) > 0; i++ {
		next := src.queue[0]
		src.queue = src.queue[1:]
		next()
	}
	if !finished || len(got) != 1234 {
		t.Fatalf("finished=%v items=%d, want all 1234", finished, len(got))
	}
}
