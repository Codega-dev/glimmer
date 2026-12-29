package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// fakeStringSource is a data.PagedSource[string] / data.QuerySource[string]
// double for combobox + autocomplete binding tests. Page and Query both
// invoke done synchronously with Items copied from items.
type fakeStringSource struct {
	items    []string
	changes  core.Publisher[data.Change[string]]
	lastFilt string
	pageN    int
	queryN   int
}

func (f *fakeStringSource) Changes() *core.Publisher[data.Change[string]] {
	return &f.changes
}
func (f *fakeStringSource) Page(_ data.Key, offset, limit int, done func(data.Page[string], error)) {
	f.pageN++
	items := append([]string(nil), f.items...)
	done(data.Page[string]{Items: items, Total: len(items)}, nil)
}
func (f *fakeStringSource) Query(filter string, offset, limit int, done func(data.Page[string], error)) {
	f.queryN++
	f.lastFilt = filter
	items := append([]string(nil), f.items...)
	done(data.Page[string]{Items: items, Total: len(items)}, nil)
}

func TestComboBoxSetSourcePopulatesOptions(t *testing.T) {
	cb := NewComboBox("cb", nil)
	src := &fakeStringSource{items: []string{"alpha", "beta", "gamma"}}
	cb.SetSource(src)
	got := cb.Options()
	if len(got) != 3 || got[0] != "alpha" || got[2] != "gamma" {
		t.Fatalf("options after SetSource: %v", got)
	}
	if src.pageN != 1 {
		t.Fatalf("expected 1 Page call, got %d", src.pageN)
	}
}

func TestComboBoxSetSourceReactsToChanges(t *testing.T) {
	cb := NewComboBox("cb", nil)
	src := &fakeStringSource{items: []string{"a"}}
	cb.SetSource(src)
	if got := cb.Options(); len(got) != 1 {
		t.Fatalf("initial options: %v", got)
	}
	// Mutate the underlying items and publish a Reload change — combo
	// should refetch and pick up the new contents.
	src.items = []string{"a", "b", "c"}
	src.changes.Publish(data.Change[string]{Kind: data.ChangeReload})
	if got := cb.Options(); len(got) != 3 {
		t.Fatalf("options after change: %v", got)
	}
	if src.pageN != 2 {
		t.Fatalf("expected 2 Page calls after change, got %d", src.pageN)
	}
}

func TestComboBoxSetSourceNilDetaches(t *testing.T) {
	cb := NewComboBox("cb", nil)
	src := &fakeStringSource{items: []string{"a", "b"}}
	cb.SetSource(src)
	cb.SetSource(nil)
	src.items = []string{"x"}
	src.changes.Publish(data.Change[string]{Kind: data.ChangeReload})
	// Options stay at the last source-populated set; no further refetch.
	if got := cb.Options(); len(got) != 2 {
		t.Fatalf("options after detach: %v", got)
	}
	if src.pageN != 1 {
		t.Fatalf("expected 1 Page call (no refetch after detach), got %d", src.pageN)
	}
}

// pollingStringSource delivers Page results only when Poll is called,
// modelling gqlsource's enqueue-then-drain: the fetch callback fires on the
// UI goroutine's pump, not inside Page. Satisfies data.Poller so ComboBox.Update
// can drain it.
type pollingStringSource struct {
	items   []string
	changes core.Publisher[data.Change[string]]
	pending []func()
}

func (p *pollingStringSource) Changes() *core.Publisher[data.Change[string]] { return &p.changes }
func (p *pollingStringSource) Page(_ data.Key, offset, limit int, done func(data.Page[string], error)) {
	items := append([]string(nil), p.items...)
	p.pending = append(p.pending, func() {
		done(data.Page[string]{Items: items, Total: len(items)}, nil)
	})
}
func (p *pollingStringSource) Poll() {
	pend := p.pending
	p.pending = nil
	for _, fn := range pend {
		fn()
	}
}

// TestComboBoxUpdatePumpsSource proves the Update pump is what drains a
// deferred (server-style) source: without it the options never arrive.
func TestComboBoxUpdatePumpsSource(t *testing.T) {
	cb := NewComboBox("cb", nil)
	src := &pollingStringSource{items: []string{"one", "two"}}
	cb.SetSource(src)
	// The source enqueues rather than delivering inline, so nothing has
	// populated yet — exactly gqlsource's behaviour before a Poll.
	if got := cb.Options(); len(got) != 0 {
		t.Fatalf("options before pump: %v (want empty)", got)
	}
	cb.Update()
	if got := cb.Options(); len(got) != 2 || got[0] != "one" {
		t.Fatalf("options after Update pump: %v", got)
	}
}

func TestComboAutocompleteQueriesOnTextChange(t *testing.T) {
	ac := NewComboBox("ac", nil)
	ac.SetComboVariant(ComboAutocomplete)
	src := &fakeStringSource{items: []string{"hello", "world"}}
	ac.SetQuerySource(src)
	// Initial query with empty text.
	if src.queryN != 1 || src.lastFilt != "" {
		t.Fatalf("initial query: n=%d filter=%q", src.queryN, src.lastFilt)
	}
	// Simulate typing — TextInput.SetText publishes the changed signal,
	// which our source-bound subscriber listens for.
	ac.input.SetText("hel")
	if src.queryN != 2 || src.lastFilt != "hel" {
		t.Fatalf("after type: n=%d filter=%q", src.queryN, src.lastFilt)
	}
	if len(ac.Options()) != 2 {
		t.Fatalf("options after query: %v", ac.Options())
	}
}

// Regression: options that arrived for a field nobody was in, at the bind or on
// a change, opened the list, and an open list draws the trigger focused while
// what is typed goes elsewhere.
func TestComboQuerySourceOpensOnlyUnderFocus(t *testing.T) {
	ac := NewComboBox("ac", nil)
	ac.SetComboVariant(ComboFreeSolo)
	src := &fakeStringSource{items: []string{"hello", "world"}}
	ac.SetQuerySource(src)
	src.changes.Publish(data.Change[string]{Kind: data.ChangeReload})
	if ac.Expanded() || ac.input.IsFocused() {
		t.Fatalf("without focus: expanded %v, drawn focused %v", ac.Expanded(), ac.input.IsFocused())
	}
	if len(ac.Options()) != 2 {
		t.Fatalf("options = %v, want both", ac.Options())
	}

	ac.input.OnFocus(&core.FocusEvent{Gained: true})
	src.items = nil
	ac.input.SetText("w")
	src.items = []string{"world"}
	src.changes.Publish(data.Change[string]{Kind: data.ChangeReload})
	if !ac.Expanded() {
		t.Fatal("options that arrive for the text being typed open no list")
	}
}

// windowedStrings serves its items strictly by window as a cursor source
// (Total -1), the shape a server-backed option source takes.
type windowedStrings struct {
	items   []string
	changes core.Publisher[data.Change[string]]
}

func (w *windowedStrings) Changes() *core.Publisher[data.Change[string]] { return &w.changes }
func (w *windowedStrings) Page(_ data.Key, offset, limit int, done func(data.Page[string], error)) {
	end := offset + limit
	if end > len(w.items) {
		end = len(w.items)
	}
	if offset > len(w.items) {
		offset = len(w.items)
	}
	done(data.Page[string]{Items: append([]string(nil), w.items[offset:end]...), Total: -1}, nil)
}

// Regression: SetSource used to keep only the first 1000 options, so the
// combobox's type-to-filter could never find an option served later.
func TestComboBoxSetSourceReadsEveryOption(t *testing.T) {
	src := &windowedStrings{}
	for i := 0; i < 2500; i++ {
		src.items = append(src.items, fmt.Sprintf("option-%c-%d", rune('a'+i%26), i))
	}
	cb := NewComboBox("cb", nil)
	cb.SetSource(src)
	got := cb.Options()
	if len(got) != 2500 {
		t.Fatalf("options = %d, want all 2500", len(got))
	}
	if got[2499] != src.items[2499] {
		t.Fatalf("last option = %q, want %q", got[2499], src.items[2499])
	}
}
