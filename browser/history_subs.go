package browser

// sub is one subscriber slot: the callback and the generation that owns
// it, so a stale cancel handle can never free a slot reused since.
type sub[T any] struct {
	fn  func(T)
	gen uint64
}

// subs is a bounded subscriber list: a cancelled slot is reused by the
// next subscription instead of the slice growing for the life of the
// session, and the slice shrinks when its tail is freed.
//
// **invariant:** unsub is idempotent and only ever frees the slot of the
// subscription it was made for, so a double cancel is a no-op and never
// removes a different subscriber.
type subs[T any] struct {
	slots []sub[T]
	seq   uint64
}

// add registers fn and returns its cancel handle.
func (s *subs[T]) add(fn func(T)) func() {
	s.seq++
	gen := s.seq
	for i := range s.slots {
		if s.slots[i].fn != nil {
			continue
		}
		s.slots[i] = sub[T]{fn: fn, gen: gen}
		return func() { s.clear(i, gen) }
	}
	s.slots = append(s.slots, sub[T]{fn: fn, gen: gen})
	idx := len(s.slots) - 1
	return func() { s.clear(idx, gen) }
}

// clear frees slot i when gen still owns it, shrinking the slice when the
// freed slot is its tail.
func (s *subs[T]) clear(i int, gen uint64) {
	if i >= len(s.slots) || s.slots[i].gen != gen {
		return
	}
	s.slots[i] = sub[T]{}
	for len(s.slots) > 0 && s.slots[len(s.slots)-1].fn == nil {
		s.slots = s.slots[:len(s.slots)-1]
	}
}

// fire calls every active subscriber in registration order.
func (s *subs[T]) fire(val T) {
	for _, sl := range s.slots {
		if sl.fn != nil {
			sl.fn(val)
		}
	}
}
