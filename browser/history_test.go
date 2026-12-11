package browser

import "testing"

// fakeHistory is a History double recording pushes and replaces and
// letting the test fire arrivals on demand.
type fakeHistory struct {
	current  string
	pushed   []string
	replaced []string
	subs     []func(string)
}

func (f *fakeHistory) Current() string { return f.current }

func (f *fakeHistory) Push(url string) {
	f.pushed = append(f.pushed, url)
	f.current = url
}

func (f *fakeHistory) Replace(url string) {
	f.replaced = append(f.replaced, url)
	f.current = url
}

func (f *fakeHistory) OnChange(fn func(string)) func() {
	idx := len(f.subs)
	f.subs = append(f.subs, fn)
	return func() { f.subs[idx] = nil }
}

func (f *fakeHistory) arrive(url string) {
	f.current = url
	for _, fn := range f.subs {
		if fn != nil {
			fn(url)
		}
	}
}

func TestHistorySeam(t *testing.T) {
	t.Cleanup(func() { SetHistory(nil) })

	// No history installed: nil-safe no-op, HasHistory false.
	SetHistory(nil)
	if HasHistory() {
		t.Error("HasHistory true with no history installed")
	}
	if got := Current(); got != "" {
		t.Errorf("noop Current() = %q, want \"\"", got)
	}
	PushHistory("#/a")
	ReplaceHistory("#/b")
	if got := Current(); got != "" {
		t.Errorf("noop Current() after Push/Replace = %q, want \"\"", got)
	}
	unsub := SubscribeHistoryChanged(func(string) {})
	if unsub == nil {
		t.Error("noop subscribe should return a non-nil handle")
	}
	unsub()

	// Installed fake receives pushes, replaces, and arrivals.
	f := &fakeHistory{}
	SetHistory(f)
	if !HasHistory() {
		t.Error("HasHistory false after SetHistory")
	}
	var arrivals []string
	unsub = SubscribeHistoryChanged(func(url string) { arrivals = append(arrivals, url) })

	PushHistory("#/tickets")
	ReplaceHistory("#/tickets/t-1")
	if len(f.pushed) != 1 || f.pushed[0] != "#/tickets" {
		t.Errorf("pushed = %v, want [#/tickets]", f.pushed)
	}
	if len(f.replaced) != 1 || f.replaced[0] != "#/tickets/t-1" {
		t.Errorf("replaced = %v, want [#/tickets/t-1]", f.replaced)
	}
	if got := Current(); got != "#/tickets/t-1" {
		t.Errorf("Current() = %q, want the replaced URL", got)
	}

	f.arrive("#/inbox")
	if len(arrivals) != 1 || arrivals[0] != "#/inbox" {
		t.Errorf("arrivals = %v, want [#/inbox]", arrivals)
	}
	unsub()
	f.arrive("#/elsewhere")
	if len(arrivals) != 1 {
		t.Errorf("arrivals after unsubscribe = %v, want no further calls", arrivals)
	}
}
