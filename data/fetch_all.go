package data

import (
	"errors"
	"sync"
)

// FetchAllPageSize is the window FetchAll requests per call. It shapes
// request granularity only: FetchAll keeps paging until the source has
// served every item, whatever the window.
const FetchAllPageSize = 500

// fetchAllMaxPages bounds a walk whose source never reports exhaustion (a
// cursor source that ignores offset and never serves an empty page). The
// walk then fails with ErrSourceNeverExhausted rather than spinning
// forever — and rather than truncating, which would pass a partial set off
// as the whole.
const fetchAllMaxPages = 20000

// ErrSourceNeverExhausted reports a source FetchAll gave up on after
// fetchAllMaxPages pages without reaching its end.
var ErrSourceNeverExhausted = errors.New("data: source never reported its end (it ignores offset, or is unbounded)")

// FetchAll reads every item under parent by paging src sequentially until
// it is exhausted, then calls done once with the whole set. A widget that
// searches, filters or sorts its items locally must hold the complete set,
// and a single Page call never guarantees that: a sized source caps the
// window at limit, a cursor source serves one page at a time, and a server
// source may substitute its own page size for limit <= 0.
//
// The source is exhausted when a sized source (Total >= 0) has served Total
// items, or when any page comes back empty. A short page is not proof of
// exhaustion — a server may clamp its window below the requested limit —
// so a cursor source costs one trailing empty page. An error stops the
// walk and is reported with the items read so far discarded, so a caller
// never mistakes a partial set for the whole.
//
// done runs on whatever goroutine the source delivers its last page on,
// exactly like a single Page callback. A synchronous source is walked in a
// loop, not by recursion, so a large set never grows the stack.
//
// **invariant:** done is called exactly once, with either the complete
// item set and a nil error or a nil slice and the first error.
// **invariant:** pages are requested strictly in sequence (offset = items
// read so far), so a forward-only cursor source is walked correctly.
func FetchAll[T any](src PagedSource[T], parent Key, done func([]T, error)) {
	if done == nil {
		return
	}
	if src == nil {
		done(nil, nil)
		return
	}
	w := &fetchAllWalk[T]{src: src, parent: parent, done: done}
	w.run(0)
}

// fetchAllWalk is one FetchAll in progress.
type fetchAllWalk[T any] struct {
	src    PagedSource[T]
	parent Key
	done   func([]T, error)
	all    []T
	pages  int
}

// run requests pages from offset on. While the source answers inside the
// Page call (synchronously) the loop continues here; an answer that arrives
// later (asynchronously) resumes the walk from the callback.
func (w *fetchAllWalk[T]) run(offset int) {
	for {
		var mu sync.Mutex
		inCall, answered, more := true, false, false
		w.src.Page(w.parent, offset, FetchAllPageSize, func(p Page[T], err error) {
			next, cont := w.take(p, err)
			mu.Lock()
			answered = true
			if inCall {
				// Synchronous: hand the next offset back to the loop.
				more = cont
				offset = next
				mu.Unlock()
				return
			}
			mu.Unlock()
			if cont {
				w.run(next)
			}
		})
		mu.Lock()
		inCall = false
		wasSync, cont := answered, more
		mu.Unlock()
		if !wasSync || !cont {
			return
		}
	}
}

// take folds one page in and reports the next offset and whether to keep
// going; it calls done when the walk ends.
func (w *fetchAllWalk[T]) take(p Page[T], err error) (next int, cont bool) {
	if err != nil {
		w.done(nil, err)
		return 0, false
	}
	w.all = append(w.all, p.Items...)
	w.pages++
	switch {
	case len(p.Items) == 0, p.Total >= 0 && len(w.all) >= p.Total:
		w.done(w.all, nil)
		return 0, false
	case w.pages >= fetchAllMaxPages:
		w.done(nil, ErrSourceNeverExhausted)
		return 0, false
	}
	return len(w.all), true
}
