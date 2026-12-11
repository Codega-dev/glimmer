package data

import "github.com/ricochet2200/glimmer/core"

// Concat is a flat, root-level-only PagedSource[T] that concatenates
// several parts in a fixed order: part 0's items come first, then part
// 1's, and so on. NotificationList uses it to serve authored children,
// posted items, and a bound DataSource as one feed without each caller
// re-deriving the paging-across-a-boundary arithmetic.
//
// Total for one Page call is reported regardless of the requested window
// (Page[T].Total is the parent's whole child count), so Concat learns each
// part's size with a cheap offset-0/limit-1 probe before walking the
// window — no part is ever asked for more than it needs to answer either
// question.
//
// **invariant:** Page only ever serves parent == ""; Concat has no
// hierarchy of its own, and a non-root parent reports an empty page.
// **invariant:** Total is the sum of every part's Total once every part
// reports Total >= 0; if any part is unsized (-1, streaming), Concat's
// Total is -1. An unsized part should be last in Parts — paging a window
// that starts past an unsized part cannot skip ahead without consuming it,
// so Concat only ever advances past one on an explicitly empty page.
type Concat[T any] struct {
	Parts []PagedSource[T]

	changes core.Publisher[Change[T]]
	// totals caches each part's last-known Total; -1 = unknown or unsized.
	totals []int
	// unsubs holds one cancel per non-nil part, in Parts order.
	unsubs []func()
}

// NewConcat builds a Concat over parts in order and subscribes to each
// part's Changes so a mid-life insert/update/remove on any part reaches
// Concat's own Changes() broadcast.
func NewConcat[T any](parts ...PagedSource[T]) *Concat[T] {
	c := &Concat[T]{Parts: parts, totals: make([]int, len(parts))}
	for i, p := range parts {
		if p == nil {
			c.totals[i] = 0
			continue
		}
		c.totals[i] = -1
		c.unsubs = append(c.unsubs, p.Changes().Subscribe(func(ch Change[T]) { c.changes.Publish(ch) }))
	}
	return c
}

// Changes returns the broadcast point every part's changes are
// republished through.
func (c *Concat[T]) Changes() *core.Publisher[Change[T]] { return &c.changes }

// Close unsubscribes from every part, so a discarded Concat stops
// forwarding their changes.
func (c *Concat[T]) Close() {
	for _, unsub := range c.unsubs {
		unsub()
	}
}

// Page serves parent == "" by walking Parts in order; any other parent
// reports an empty page, since Concat has no hierarchy of its own.
func (c *Concat[T]) Page(parent Key, offset, limit int, done func(Page[T], error)) {
	if done == nil {
		return
	}
	if parent != "" {
		done(Page[T]{Total: 0}, nil)
		return
	}
	c.probeTotals(func() {
		c.pageFrom(0, offset, limit, nil, done)
	})
}

// probeTotals fills every unresolved totals[i] with a cheap
// Page(parent, 0, 1, ...) call — Total is reported on every call
// regardless of the window — then invokes next once every part has
// answered (synchronously if every part answers synchronously).
func (c *Concat[T]) probeTotals(next func()) {
	var toProbe []int
	for i, p := range c.Parts {
		if p == nil || c.totals[i] >= 0 {
			continue
		}
		toProbe = append(toProbe, i)
	}
	if len(toProbe) == 0 {
		next()
		return
	}
	// pending is counted before any Page call fires, so a synchronous
	// source resolving immediately can't trigger next() early and leave
	// later parts' totals unprobed.
	pending := len(toProbe)
	for _, i := range toProbe {
		i := i
		c.Parts[i].Page("", 0, 1, func(pg Page[T], err error) {
			if err == nil {
				c.totals[i] = pg.Total
			}
			pending--
			if pending == 0 {
				next()
			}
		})
	}
}

// pageFrom walks Parts starting at idx, having already skipped localOffset
// items into part idx, collecting into items until limit is satisfied
// (limit <= 0 means "take every remaining item") or every part is
// exhausted.
func (c *Concat[T]) pageFrom(idx, localOffset, limit int, items []T, done func(Page[T], error)) {
	if idx >= len(c.Parts) {
		done(Page[T]{Items: items, Total: c.total()}, nil)
		return
	}
	p := c.Parts[idx]
	if p == nil {
		c.pageFrom(idx+1, 0, limit, items, done)
		return
	}
	remaining := limit
	if remaining > 0 {
		remaining -= len(items)
		if remaining <= 0 {
			done(Page[T]{Items: items, Total: c.total()}, nil)
			return
		}
	}
	p.Page("", localOffset, remaining, func(pg Page[T], err error) {
		if err != nil {
			done(Page[T]{}, err)
			return
		}
		c.totals[idx] = pg.Total
		if len(pg.Items) == 0 && pg.Total >= 0 && localOffset >= pg.Total {
			// localOffset lands past this part's end: skip it entirely,
			// carrying the remainder of the offset into the next part.
			c.pageFrom(idx+1, localOffset-pg.Total, limit, items, done)
			return
		}
		items = append(items, pg.Items...)
		if limit > 0 && len(items) >= limit {
			done(Page[T]{Items: items, Total: c.total()}, nil)
			return
		}
		if pg.Total >= 0 && localOffset+len(pg.Items) < pg.Total {
			// A short page from a sized source that didn't fill the
			// request: ask again rather than assume exhaustion.
			c.pageFrom(idx, localOffset+len(pg.Items), limit, items, done)
			return
		}
		if pg.Total < 0 {
			// Unsized/streaming: an empty page proves exhaustion; a
			// non-empty short page means "nothing more right now" — stop
			// rather than guess at jumping ahead of a cursor source.
			if len(pg.Items) == 0 {
				c.pageFrom(idx+1, 0, limit, items, done)
			} else {
				done(Page[T]{Items: items, Total: c.total()}, nil)
			}
			return
		}
		// Sized and fully consumed through this part's end.
		c.pageFrom(idx+1, 0, limit, items, done)
	})
}

// total sums the cached per-part totals; -1 if any part's total is still
// unknown or unsized.
func (c *Concat[T]) total() int {
	sum := 0
	for _, t := range c.totals {
		if t < 0 {
			return -1
		}
		sum += t
	}
	return sum
}
