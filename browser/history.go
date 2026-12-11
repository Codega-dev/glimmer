package browser

// History is the app-URL history behind hash routing: the current route
// ("" when none), Push for a new entry, Replace to rewrite the current
// one, and OnChange for Back/Forward and typed-hash arrivals. The wasm
// build installs a location.hash implementation in init (history_js.go);
// the desktop build sets none and navigation falls back to the router's
// own stack. Tests install a fake via SetHistory.
//
// **invariant:** Current returns "" when there is no route (never a
// non-route fragment such as a sign-in token); Push and Replace never
// fire OnChange synchronously — arrivals are reported asynchronously.
type History interface {
	// Current reports the current app URL ("" when none).
	Current() string
	// Push records url as a new history entry.
	Push(url string)
	// Replace rewrites the current entry to url.
	Replace(url string)
	// OnChange registers fn for Back/Forward and typed-hash arrivals.
	// It returns a handle that unsubscribes fn when called.
	OnChange(fn func(url string)) func()
}

var history History

// SetHistory installs the app-URL history. Pass nil to remove it —
// History then reports a no-op implementation and HasHistory is false.
// The wasm build installs its location.hash history from init; call this
// in tests (and only there on wasm) to substitute a fake.
func SetHistory(h History) { history = h }

// HasHistory reports whether an app-URL history is installed — false on
// the desktop build, where Back/Forward run off the router's own stack.
func HasHistory() bool { return history != nil }

// getHistory returns the installed history, or a no-op when none is set,
// so callers never need a nil check.
func getHistory() History {
	if history == nil {
		return noopHistory{}
	}
	return history
}

// Current reports the current app URL ("" when none is installed or there
// is no route). Nil-safe: it never panics without a History.
func Current() string { return getHistory().Current() }

// PushHistory records url as a new history entry. Nil-safe: without a
// History it does nothing, so the desktop build needs no guard.
func PushHistory(url string) { getHistory().Push(url) }

// ReplaceHistory rewrites the current history entry to url. Nil-safe like
// PushHistory.
func ReplaceHistory(url string) { getHistory().Replace(url) }

// SubscribeHistoryChanged registers fn for Back/Forward and typed-hash
// arrivals and returns its unsubscribe handle. Nil-safe: without a History
// it returns a no-op handle that never fires.
func SubscribeHistoryChanged(fn func(url string)) func() { return getHistory().OnChange(fn) }

// noopHistory is the History used when none is installed: it holds no
// route, records nothing, and never fires.
type noopHistory struct{}

func (noopHistory) Current() string              { return "" }
func (noopHistory) Push(string)                  {}
func (noopHistory) Replace(string)               {}
func (noopHistory) OnChange(func(string)) func() { return func() {} }
