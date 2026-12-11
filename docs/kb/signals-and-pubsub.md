# Signals and pub/sub

Input events (clicks, keys) come *in* from the user through the dispatcher. But
widgets also need to tell *each other* things — "my value changed," "my selection
moved" — and they need to know when they're shown, hidden, or removed. glimmer
handles both with a small, typed pub/sub model rather than a tangle of stored
callback fields. This page covers `core.Publisher[T]` and the widget lifecycle
signals.

## `Publisher[T]`: typed broadcast points

A `core.Publisher[T]` is a typed broadcast point. A widget holds one privately for
each thing it wants to announce, and exposes subscription through a per-signal
method:

```go
type Publisher[T any] struct {
	// ...unexported...
}

func (p *Publisher[T]) Subscribe(fn func(T)) func()
func (p *Publisher[T]) Publish(val T)
```

`Subscribe` registers a callback and returns a handle that, when called, removes
it. `Publish` fires every active subscriber in registration order.

In practice a widget keeps the publisher unexported and offers a typed
`SubscribeSomething` method, so only the widget itself can `Publish`:

```go
type Counter struct {
	*core.BaseWidget
	changed core.Publisher[int]
}

func (c *Counter) SubscribeChanged(fn func(int)) func() {
	return c.changed.Subscribe(fn)
}

// inside the widget, when the value changes:
func (c *Counter) set(n int) {
	c.value = n
	c.changed.Publish(n)
}
```

Callers subscribe and get a typed value back; they hold the returned handle and
call it to unsubscribe when they're done.

## Why pub/sub over a stored callback field

You *could* give a widget a single `OnChanged func(int)` field and have callers
assign it. glimmer favors a publisher instead, and the reason is fan-out and
ownership. A field holds exactly one callback — a second listener silently clobbers
the first. A publisher supports any number of subscribers, each with its own
unsubscribe handle, and it makes the direction of the wiring explicit: the widget
*owns* the signal and *broadcasts*; listeners *opt in*. glimmer standardizes
on this for cross-component wiring, and host code follows the same convention.

**The rule:** a widget exposes an event as a `Subscribe*` method; a callback
field is only for a veto/decision hook that returns a value (for example
`Graph.OnEdgeCreated`, which returns whether to accept the edge).

(The input callbacks on `BaseWidget` — `OnClick`, `OnKeyDown`, and friends — are
single fields by design: they're the dispatcher's delivery slots for *input*, with
a different ownership story. The pub/sub guidance is about widget-to-widget
*signals*, not input handlers.)

## Lifecycle signals

A widget also wants to know when it becomes visible, when it's hidden, and when
it's permanently removed — so it can start and stop transient work or release
resources. Three callback fields on `BaseWidget` cover this:

- **`OnAppear`** — the widget became visible.
- **`OnDisappear`** — the widget was hidden but may come back. Use it to *pause*
  transient work: a poll, an animation, a refresh timer.
- **`OnUnmount`** — the widget was permanently removed from the tree. This is
  *terminal*: the widget isn't coming back, so it's the place to release what a
  constructor acquired (stop a goroutine, close a handle).

The distinction between `OnDisappear` and `OnUnmount` matters. Disappear is for
things that should resume on the next show; unmount is for one-way teardown.

## Who fires them

These don't fire themselves — a parent that shows, hides, or removes a child
drives them, through three helpers:

- `core.FireAppear(w)` calls `OnAppear` down the *visible* subtree.
- `core.FireDisappear(w)` calls `OnDisappear` down the visible subtree.
- `core.FireUnmount(w)` calls `OnUnmount` down the *entire* subtree (including
  inactive parts, like the hidden pages of a stacked container).

`RemoveChild` calls `FireUnmount` automatically before it cuts the parent link, so
removing a widget always tears down its subtree. The canonical driver of appear
and disappear is the stacked container (`StackedWidget`): when it switches pages,
it fires `FireDisappear` on the page it's leaving and `FireAppear` on the page it's
entering. Because the stacked container's `Children()` returns only its active
page, the appear/disappear propagation naturally reaches just the visible subtree
— exactly what you want for pausing and resuming.

`FireUnmount` also tears down the framework's own bookkeeping — any live
`theme.SubscribeThemeChange` subscription the widget registered (directly via
`BaseWidget.AddUnmountCancel`, or indirectly through `BindColor` / a token-bound
`Style`) — so a detached widget stops reacting to theme changes. That happens
for free; you don't manage it. This is the one cancellable form the theme
package exposes: there is no permanent "register and forget" alternative, so a
widget that needs to track live theme changes always has a cancel to hand
`AddUnmountCancel`.

## See also

- [The core widget model](core-widget-model.md) — where these callback fields live.
- [Events and dispatch](events-and-dispatch.md) — input callbacks, the other kind of signal.
- [Architecture](architecture.md) — how signals fit the whole picture.
