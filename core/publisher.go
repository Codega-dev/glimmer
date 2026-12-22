package core

// Publisher[T] is a typed broadcast point. Hold it privately on a widget and
// expose subscription via a per-signal method (e.g. SubscribeClicked).
// Only the owning widget should call Publish — the field should be unexported.
//
// **invariant:** subs is kept in subscription order and compacted whenever no
// Publish walk is in progress, so it holds at most the peak number of
// simultaneously live subscriptions rather than every subscription ever made.
// Publish walks only the entries present when it starts: entries removed during
// the walk are skipped, and entries added during it are not called. Each
// subscription owns a distinct entry, so its unsubscribe handle is idempotent
// and cannot silence another subscriber that reuses the storage.
type Publisher[T any] struct {
	subs       []*pubSub[T]
	publishing int
}

type pubSub[T any] struct {
	fn     func(T)
	active bool
}

// Subscribe registers fn and returns a handle that removes fn when called.
func (p *Publisher[T]) Subscribe(fn func(T)) func() {
	if fn == nil {
		return func() {}
	}
	s := &pubSub[T]{fn: fn, active: true}
	p.subs = append(p.subs, s)
	return func() {
		if !s.active {
			return
		}
		s.active = false
		if p.publishing == 0 {
			p.compact()
		}
	}
}

// Publish fires every active subscriber in registration order.
func (p *Publisher[T]) Publish(val T) {
	p.publishing++
	defer func() {
		p.publishing--
		if p.publishing == 0 {
			p.compact()
		}
	}()
	n := len(p.subs)
	for i := 0; i < n; i++ {
		s := p.subs[i]
		if s.active {
			s.fn(val)
		}
	}
}

// HasSubscribers reports whether at least one active subscriber is
// registered. Widgets use it to gate affordances that previously checked a
// nil callback field (e.g. only showing an "add" button when someone listens).
func (p *Publisher[T]) HasSubscribers() bool {
	for _, s := range p.subs {
		if s.active {
			return true
		}
	}
	return false
}

func (p *Publisher[T]) compact() {
	w := 0
	for _, s := range p.subs {
		if s.active {
			p.subs[w] = s
			w++
		}
	}
	for i := w; i < len(p.subs); i++ {
		p.subs[i] = nil
	}
	p.subs = p.subs[:w]
}
