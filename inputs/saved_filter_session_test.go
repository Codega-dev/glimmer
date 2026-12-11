package inputs

import (
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

// fakeSavedQueryHost is a savedQueryHost holding one TreeQuery: SetQuery
// stores it without validating, so the session's query round-trips show.
type fakeSavedQueryHost struct {
	q        TreeQuery
	repaints int
}

var _ savedQueryHost = (*fakeSavedQueryHost)(nil)

func (f *fakeSavedQueryHost) Query() TreeQuery { return f.q }

func (f *fakeSavedQueryHost) SetQuery(q TreeQuery) error {
	f.q = q
	return nil
}

func (f *fakeSavedQueryHost) Repaint() { f.repaints++ }

func eqLeaf(ref, val string) predicate.Node {
	return predicate.Node{Op: predicate.OpEq, Ref: ref, Val: val}
}

func sessionTestQuery() TreeQuery {
	return TreeQuery{Where: eqLeaf("Name", "a")}
}

// gatedSavedFilterStore answers List only when the test fires a captured
// callback, so a store answering from another goroutine can be staged.
type gatedSavedFilterStore struct {
	mu      sync.Mutex
	pending []func(SavedFilterListing, error)
	changes core.Publisher[struct{}]
}

func (g *gatedSavedFilterStore) Changes() *core.Publisher[struct{}] { return &g.changes }

func (g *gatedSavedFilterStore) List(done func(SavedFilterListing, error)) {
	g.mu.Lock()
	g.pending = append(g.pending, done)
	g.mu.Unlock()
}

func (g *gatedSavedFilterStore) take() func(SavedFilterListing, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	done := g.pending[0]
	g.pending = g.pending[1:]
	return done
}

func (g *gatedSavedFilterStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	done(SavedFilter{}, errGatedUnimplemented)
}

func (g *gatedSavedFilterStore) SetDefault(id string, done func(error)) {
	done(errGatedUnimplemented)
}

func (g *gatedSavedFilterStore) Delete(id string, done func(error)) {
	done(errGatedUnimplemented)
}

var errGatedUnimplemented = errGated("gated store: not implemented")

type errGated string

func (e errGated) Error() string { return string(e) }

func fireFromGoroutine(t *testing.T, fn func()) {
	t.Helper()
	fired := make(chan struct{})
	go func() {
		fn()
		close(fired)
	}()
	<-fired
}

func TestSavedFilterSession_InstallAppliesDefaultWhenPristine(t *testing.T) {
	host := &fakeSavedQueryHost{}
	var s savedFilterSession
	s.bind(host)
	store := NewMemorySavedFilterStore()
	def := store.Seed(SavedFilter{Name: "open", Query: sessionTestQuery(), Default: true})
	s.install(store)
	if !host.q.Equal(sessionTestQuery()) {
		t.Fatalf("pristine install must apply the default, got %s", EncodeTreeQuery(host.q))
	}
	active, ok := s.active()
	if !ok || active.ID != def.ID {
		t.Fatalf("active = %+v, want the default %q", active, def.ID)
	}
}

func TestSavedFilterSession_InstallKeepsEditedQuery(t *testing.T) {
	host := &fakeSavedQueryHost{q: TreeQuery{Where: eqLeaf("Name", "b")}}
	var s savedFilterSession
	s.bind(host)
	store := NewMemorySavedFilterStore()
	store.Seed(SavedFilter{Name: "open", Query: sessionTestQuery(), Default: true})
	s.install(store)
	if _, ok := s.active(); ok {
		t.Fatal("edited query must not gain an active filter on install")
	}
	if !host.q.Equal(TreeQuery{Where: eqLeaf("Name", "b")}) {
		t.Fatalf("install replaced the edited query: %s", EncodeTreeQuery(host.q))
	}
}

func TestSavedFilterSession_SaveNewBecomesActive(t *testing.T) {
	host := &fakeSavedQueryHost{q: sessionTestQuery()}
	var s savedFilterSession
	s.bind(host)
	s.install(NewMemorySavedFilterStore())
	if err := s.saveNew("mine", "", false); err != nil {
		t.Fatalf("saveNew: %v", err)
	}
	active, ok := s.active()
	if !ok || active.Name != "mine" {
		t.Fatalf("active = %+v, want the saved filter", active)
	}
	if !active.Query.Equal(sessionTestQuery()) {
		t.Fatalf("active query = %s, want the live query", EncodeTreeQuery(active.Query))
	}
	if s.edited() {
		t.Fatal("freshly saved filter must not be edited")
	}
}

func TestSavedFilterSession_EditAndRevert(t *testing.T) {
	host := &fakeSavedQueryHost{q: sessionTestQuery()}
	var s savedFilterSession
	s.bind(host)
	s.install(NewMemorySavedFilterStore())
	if err := s.saveNew("mine", "", false); err != nil {
		t.Fatalf("saveNew: %v", err)
	}
	host.q = TreeQuery{Where: eqLeaf("Name", "changed")}
	if !s.edited() {
		t.Fatal("changed host query must flip Edited")
	}
	if err := s.revertActive(); err != nil {
		t.Fatalf("revertActive: %v", err)
	}
	if s.edited() {
		t.Fatal("revert must clear Edited")
	}
	if !host.q.Equal(sessionTestQuery()) {
		t.Fatalf("revert left query %s, want the saved one", EncodeTreeQuery(host.q))
	}
}

func TestSavedFilterSession_DeleteActiveKeepsQuery(t *testing.T) {
	host := &fakeSavedQueryHost{q: sessionTestQuery()}
	var s savedFilterSession
	s.bind(host)
	s.install(NewMemorySavedFilterStore())
	if err := s.saveNew("mine", "", false); err != nil {
		t.Fatalf("saveNew: %v", err)
	}
	active, ok := s.active()
	if !ok {
		t.Fatal("no active filter after save")
	}
	if err := s.remove(active.ID); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, ok := s.active(); ok {
		t.Fatal("delete of the active filter must clear it")
	}
	if !host.q.Equal(sessionTestQuery()) {
		t.Fatalf("delete changed the live query: %s", EncodeTreeQuery(host.q))
	}
}

func TestSavedFilterSession_AsyncAnswerAppliesOnDrain(t *testing.T) {
	host := &fakeSavedQueryHost{}
	var s savedFilterSession
	s.bind(host)
	g := &gatedSavedFilterStore{}
	s.install(g)
	done := g.take()
	if got := s.snapshot(); len(got.Filters) != 0 {
		t.Fatalf("unanswered List must list nothing, got %d", len(got.Filters))
	}
	want := SavedFilterListing{Filters: []SavedFilter{{ID: "1", Name: "late", Query: sessionTestQuery()}}}
	fireFromGoroutine(t, func() { done(want, nil) })
	// The answer arrived on another goroutine: nothing is applied until
	// the next drain.
	if got := s.snapshot(); len(got.Filters) != 0 {
		t.Fatalf("answer applied before drain: %d filters", len(got.Filters))
	}
	s.drain()
	got := s.cached()
	if len(got) != 1 || got[0].Name != "late" {
		t.Fatalf("after drain, filters = %+v, want the late one", got)
	}
}

func TestSavedFilterSession_ReplacedStoreLateAnswerIgnored(t *testing.T) {
	host := &fakeSavedQueryHost{}
	var s savedFilterSession
	s.bind(host)
	g := &gatedSavedFilterStore{}
	s.install(g)
	done := g.take()
	mem := NewMemorySavedFilterStore()
	mem.Seed(SavedFilter{Name: "current", Query: sessionTestQuery()})
	s.install(mem)
	junk := SavedFilterListing{Filters: []SavedFilter{{ID: "9", Name: "stale", Query: sessionTestQuery()}}}
	fireFromGoroutine(t, func() { done(junk, nil) })
	s.drain()
	got := s.cached()
	if len(got) != 1 || got[0].Name != "current" {
		t.Fatalf("late answer leaked in: %+v", got)
	}
}

func TestSavedFilterSession_PublisherNeverRepeats(t *testing.T) {
	host := &fakeSavedQueryHost{q: sessionTestQuery()}
	var s savedFilterSession
	s.bind(host)
	var count int
	unsub := s.subscribe(func(SavedFilterState) { count++ })
	defer unsub()
	s.install(NewMemorySavedFilterStore())
	settled := count
	if settled == 0 {
		t.Fatal("install must publish at least once")
	}
	s.drain()
	s.publishIfNeeded()
	s.syncAfterQuery()
	host.q = sessionTestQuery()
	s.syncAfterQuery()
	if count != settled {
		t.Fatalf("silent states republished: %d publishes, want %d", count, settled)
	}
	if got := s.snapshot(); !strings.Contains(savedStateKey(got), "store;") {
		t.Fatalf("snapshot key %q must mark the store", savedStateKey(got))
	}
}
