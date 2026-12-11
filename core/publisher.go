package core

// Publisher[T] is a typed broadcast point. Hold it privately on a widget and
// expose subscription via a per-signal method (e.g. SubscribeClicked).
// Only the owning widget should call Publish — the field should be unexported.
//
// **invariant:** subs[i] may be nil (unsubscribed); Publish skips nil
// entries without compacting the slice, so subscriber indices remain stable
// for the lifetime of the subscription.
type Publisher[T any] struct {
	subs []func(T)
}

// Subscribe registers fn and returns a handle that removes fn when called.
func (p *Publisher[T]) Subscribe(fn func(T)) func() {
	idx := len(p.subs)
	p.subs = append(p.subs, fn)
	return func() { p.subs[idx] = nil }
}

// Publish fires every active subscriber in registration order.
func (p *Publisher[T]) Publish(val T) {
	for _, fn := range p.subs {
		if fn != nil {
			fn(val)
		}
	}
}

// HasSubscribers reports whether at least one active subscriber is
// registered. Widgets use it to gate affordances that previously checked a
// nil callback field (e.g. only showing an "add" button when someone listens).
func (p *Publisher[T]) HasSubscribers() bool {
	for _, fn := range p.subs {
		if fn != nil {
			return true
		}
	}
	return false
}
