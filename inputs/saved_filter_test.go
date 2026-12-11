package inputs

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

// newSavedFilterTree builds a two-column table with three rows for the
// saved-filter tests: a/b/c with Status open/blocked/open.
func newSavedFilterTree() *Tree {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.HideRoot = true
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "a", Texts: []string{"", "open"}},
		{Label: "b", Texts: []string{"", "blocked"}},
		{Label: "c", Texts: []string{"", "open"}},
	}})
	return tt
}

// visibleSavedLabels lists the visible row labels in order.
func visibleSavedLabels(tt *Tree) []string {
	var out []string
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

// statusQuery builds an equals query on the Status column.
func statusQuery(v string) TreeQuery {
	return TreeQuery{Where: predicate.Node{Op: predicate.OpEq, Ref: "Status", Val: v}}
}

func TestSavedFilter_SaveAsNewFlow(t *testing.T) {
	tt := newSavedFilterTree()
	store := NewMemorySavedFilterStore()
	tt.SetSavedFilters(store)

	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Fatalf("no active filter expected after install, got one")
	}
	if tt.SavedFilterEdited() {
		t.Fatalf("edited with no active filter")
	}

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open bugs", "", false); err != nil {
		t.Fatalf("SaveNewFilter: %v", err)
	}
	active, ok := tt.ActiveSavedFilter()
	if !ok {
		t.Fatalf("saving a query does not activate it")
	}
	if active.Name != "Open bugs" || active.ID == "" {
		t.Errorf("active = %+v, want named filter with an assigned ID", active)
	}
	if tt.SavedFilterEdited() {
		t.Errorf("freshly saved filter reads edited")
	}

	// Changing a chip marks the filter edited.
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if !tt.SavedFilterEdited() {
		t.Fatalf("changed chip does not mark the filter edited")
	}

	// Revert restores the saved query and clears edited.
	if err := tt.RevertActiveFilter(); err != nil {
		t.Fatalf("RevertActiveFilter: %v", err)
	}
	if tt.SavedFilterEdited() {
		t.Errorf("revert does not clear edited")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible after revert = %v, want [a c]", got)
	}

	// Save changes updates the stored query.
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if err := tt.SaveActiveFilterChanges(); err != nil {
		t.Fatalf("SaveActiveFilterChanges: %v", err)
	}
	if tt.SavedFilterEdited() {
		t.Errorf("save changes does not clear edited")
	}
	saved := tt.SavedFilters()
	if len(saved) != 1 || !saved[0].Query.Equal(statusQuery("blocked")) {
		t.Errorf("stored query = %+v, want the blocked query", saved)
	}
}

func TestSavedFilter_SwitchAndClear(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save open: %v", err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if err := tt.SaveNewFilter("Blocked", "", false); err != nil {
		t.Fatalf("save blocked: %v", err)
	}
	lists := tt.SavedFilters()
	if len(lists) != 2 {
		t.Fatalf("want 2 saved filters, got %d", len(lists))
	}
	var openID string
	for _, f := range lists {
		if f.Name == "Open" {
			openID = f.ID
		}
	}

	// Applying another filter changes the visible rows.
	if err := tt.ApplySavedFilter(openID); err != nil {
		t.Fatalf("ApplySavedFilter: %v", err)
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible after apply = %v, want [a c]", got)
	}
	if active, _ := tt.ActiveSavedFilter(); active.Name != "Open" {
		t.Errorf("active = %q, want Open", active.Name)
	}
	if tt.SavedFilterEdited() {
		t.Errorf("applied filter reads edited")
	}

	// "All rows" clears the query and the active filter.
	tt.ClearSavedFilter()
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("clear keeps an active filter")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "b", "c"}) {
		t.Errorf("visible after clear = %v, want all rows", got)
	}
	if !tt.Query().Equal(TreeQuery{}) {
		t.Errorf("query after clear = %q, want empty", EncodeTreeQuery(tt.Query()))
	}
}

func TestSavedFilter_DefaultAppliesOnInstall(t *testing.T) {
	store := NewMemorySavedFilterStore()
	store.Save(SavedFilter{Name: "Everything", Query: TreeQuery{}}, func(SavedFilter, error) {})
	store.Seed(SavedFilter{Name: "Open bugs", Query: statusQuery("open"), Default: true})

	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)

	active, ok := tt.ActiveSavedFilter()
	if !ok || active.Name != "Open bugs" {
		t.Fatalf("active = %+v, %v; want the default filter", active, ok)
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible = %v, want the default's rows [a c]", got)
	}
}

func TestSavedFilter_DefaultSkipsEditedQuery(t *testing.T) {
	store := NewMemorySavedFilterStore()
	store.Seed(SavedFilter{Name: "Open bugs", Query: statusQuery("open"), Default: true})

	tt := newSavedFilterTree()
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	tt.SetSavedFilters(store)

	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("default applied over a user-changed query")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"b"}) {
		t.Errorf("visible = %v, want the user's rows [b]", got)
	}
}

func TestSavedFilter_DeleteActiveKeepsQuery(t *testing.T) {
	tt := newSavedFilterTree()
	store := NewMemorySavedFilterStore()
	tt.SetSavedFilters(store)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	active, _ := tt.ActiveSavedFilter()

	// Deleting through the Tree keeps the query and clears the active filter.
	if err := tt.DeleteSavedFilter(active.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("deleted filter stays active")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible after delete = %v, want the kept query's [a c]", got)
	}
	if len(tt.SavedFilters()) != 0 {
		t.Errorf("deleted filter stays listed")
	}
}

func TestSavedFilter_ExternalDeleteClearsActive(t *testing.T) {
	tt := newSavedFilterTree()
	store := NewMemorySavedFilterStore()
	tt.SetSavedFilters(store)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	active, _ := tt.ActiveSavedFilter()

	// Deleted elsewhere (through the store): the Changes broadcast
	// re-lists, the query stays, the active filter clears.
	store.Delete(active.ID, func(error) {})
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("externally deleted filter stays active")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible after external delete = %v, want [a c]", got)
	}
}

func TestSavedFilter_SetQueryErrorKeepsActive(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Rename the Status column away: the saved query no longer places.
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "State"}})
	before := EncodeTreeQuery(tt.Query())
	active, _ := tt.ActiveSavedFilter()
	if err := tt.ApplySavedFilter(active.ID); err == nil {
		t.Fatalf("apply over a renamed column succeeds")
	}
	if kept, _ := tt.ActiveSavedFilter(); kept.ID != active.ID {
		t.Errorf("failed apply changes the active filter")
	}
	if got := EncodeTreeQuery(tt.Query()); got != before {
		t.Errorf("failed apply changes the query: %s vs %s", got, before)
	}
	if tt.SavedFilterError() == "" {
		t.Errorf("failed apply surfaces no error")
	}
}

// errSavedStore fails every call, so nothing is applied half-way.
type errSavedStore struct {
	MemorySavedFilterStore
	err error
}

func (s *errSavedStore) List(done func(SavedFilterListing, error)) {
	done(SavedFilterListing{}, s.err)
}

func (s *errSavedStore) SetDefault(id string, done func(error)) {
	done(s.err)
}

func (s *errSavedStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	done(SavedFilter{}, s.err)
}

func (s *errSavedStore) Delete(id string, done func(error)) {
	done(s.err)
}

func TestSavedFilter_StoreErrorsApplyNothing(t *testing.T) {
	storeErr := &errSavedStore{err: errTestStore()}
	tt := newSavedFilterTree()
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	before := EncodeTreeQuery(tt.Query())

	tt.SetSavedFilters(storeErr)
	if len(tt.SavedFilters()) != 0 {
		t.Errorf("failed List leaves filters listed")
	}
	if tt.SavedFilterError() == "" {
		t.Errorf("failed List surfaces no error")
	}

	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("SaveNewFilter: %v", err)
	}
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("failed Save activates a filter")
	}
	if got := EncodeTreeQuery(tt.Query()); got != before {
		t.Errorf("failed Save changes the query")
	}
	if tt.SavedFilterError() == "" {
		t.Errorf("failed Save surfaces no error")
	}
}

func errTestStore() error {
	return errTestStoreSentinel
}

var errTestStoreSentinel = errorString("test store error")

type errorString string

func (e errorString) Error() string { return string(e) }

// asyncSavedStore delivers every done from a background goroutine through
// a Poller queue — the PagedSource shape: results queue off-UI and the UI
// goroutine drains them with Poll.
type asyncSavedStore struct {
	inner   *MemorySavedFilterStore
	mu      sync.Mutex
	pending []func()
}

func (s *asyncSavedStore) Changes() *core.Publisher[struct{}] {
	return s.inner.Changes()
}

func (s *asyncSavedStore) List(done func(SavedFilterListing, error)) {
	go func() {
		var out SavedFilterListing
		var err error
		doneInner := func(l SavedFilterListing, e error) { out, err = l, e }
		s.inner.List(doneInner)
		s.mu.Lock()
		s.pending = append(s.pending, func() { done(out, err) })
		s.mu.Unlock()
	}()
}

func (s *asyncSavedStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	go func() {
		var out SavedFilter
		var err error
		s.inner.Save(f, func(sv SavedFilter, e error) { out, err = sv, e })
		s.mu.Lock()
		s.pending = append(s.pending, func() { done(out, err) })
		s.mu.Unlock()
	}()
}

func (s *asyncSavedStore) SetDefault(id string, done func(error)) {
	go func() {
		var err error
		s.inner.SetDefault(id, func(e error) { err = e })
		s.mu.Lock()
		s.pending = append(s.pending, func() { done(err) })
		s.mu.Unlock()
	}()
}

func (s *asyncSavedStore) Delete(id string, done func(error)) {
	go func() {
		var err error
		s.inner.Delete(id, func(e error) { err = e })
		s.mu.Lock()
		s.pending = append(s.pending, func() { done(err) })
		s.mu.Unlock()
	}()
}

// Poll drains the queued deliveries on the caller's (UI) goroutine.
func (s *asyncSavedStore) Poll() {
	for {
		s.mu.Lock()
		if len(s.pending) == 0 {
			s.mu.Unlock()
			return
		}
		q := s.pending
		s.pending = nil
		s.mu.Unlock()
		for _, fn := range q {
			fn()
		}
	}
}

// pollUntil pumps the async store and succeeds once cond holds.
func pollUntil(t *testing.T, store *asyncSavedStore, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		store.Poll()
		if time.Now().After(deadline) {
			t.Fatalf("condition never became true")
		}
		time.Sleep(time.Millisecond)
	}
	store.Poll()
}

func TestSavedFilter_AsyncDoneAppliesOnUIPath(t *testing.T) {
	inner := NewMemorySavedFilterStore()
	store := &asyncSavedStore{inner: inner}
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	// The bg delivery has not run yet: nothing applied.
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Fatalf("async save applied before its delivery")
	}
	pollUntil(t, store, func() bool {
		_, ok := tt.ActiveSavedFilter()
		return ok
	})
	active, ok := tt.ActiveSavedFilter()
	if !ok || active.Name != "Open" {
		t.Fatalf("after Poll: active = %+v, %v", active, ok)
	}
	if tt.SavedFilterEdited() {
		t.Errorf("freshly saved filter reads edited")
	}
}

func TestMemorySavedFilterStore_DefaultClearsOthers(t *testing.T) {
	store := NewMemorySavedFilterStore()
	var a, b SavedFilter
	store.Save(SavedFilter{Name: "A"}, func(f SavedFilter, _ error) { a = f })
	store.Save(SavedFilter{Name: "B"}, func(f SavedFilter, _ error) { b = f })
	if a.ID == "" || b.ID == "" || a.ID == b.ID {
		t.Fatalf("IDs not assigned: %q %q", a.ID, b.ID)
	}
	store.SetDefault(a.ID, func(error) {})
	store.SetDefault(b.ID, func(error) {})
	var list []SavedFilter
	store.List(func(l SavedFilterListing, _ error) { list = l.Filters })
	defaults := 0
	for _, f := range list {
		if f.Default {
			defaults++
			if f.ID != b.ID {
				t.Errorf("default = %q, want the last-saved %q", f.ID, b.ID)
			}
		}
	}
	if defaults != 1 {
		t.Errorf("want exactly one default, got %d", defaults)
	}
	// Validation: empty name errors; unknown IDs error.
	store.Save(SavedFilter{Name: "  "}, func(_ SavedFilter, err error) {
		if err == nil {
			t.Errorf("empty name saves")
		}
	})
	store.Save(SavedFilter{ID: "nope", Name: "X"}, func(_ SavedFilter, err error) {
		if err == nil {
			t.Errorf("unknown ID saves")
		}
	})
	store.Delete("nope", func(err error) {
		if err == nil {
			t.Errorf("unknown ID deletes")
		}
	})
}

func TestSavedFilter_SignalFiresOnListActiveEdited(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	var states []SavedFilterState
	tt.SubscribeSavedFilterChanged(func(s SavedFilterState) { states = append(states, s) })

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	tt.RevertActiveFilter()
	if len(states) < 3 {
		t.Fatalf("want fires for save, edit and revert; got %d", len(states))
	}
	last := states[len(states)-1]
	if !last.HasActive || last.Edited {
		t.Errorf("last state = %+v, want active and unedited", last)
	}
	// No store: the snapshot carries HasStore=false and nothing fires.
	plain := newSavedFilterTree()
	if len(plain.SavedFilters()) != 0 {
		t.Errorf("no-store tree lists filters")
	}
	if _, ok := plain.ActiveSavedFilter(); ok {
		t.Errorf("no-store tree has an active filter")
	}
}

func TestSavedFilter_NameValidation(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := tt.SaveNewFilter("  open  ", "", false); err == nil {
		t.Errorf("duplicate name (trimmed, case-insensitive) saves")
	} else if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("duplicate error = %v, want already-exists", err)
	}
	if err := tt.SaveNewFilter("   ", "", false); err == nil {
		t.Errorf("blank name saves")
	}
	if len(tt.SavedFilters()) != 1 {
		t.Errorf("invalid saves change the list")
	}
}
