package inputs

import (
	"fmt"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/core"
)

// savedQueryHost is what a saved-filter session needs from the widget that owns it.
type savedQueryHost interface {
	Query() TreeQuery
	SetQuery(TreeQuery) error
	Repaint()
}

// Compile-time guard: a Tree is a valid session host.
var _ savedQueryHost = (*Tree)(nil)

// savedFilterSession owns everything the "Saved filters" contract keeps:
// the store, its unsubscribe, the list, the active filter id, the error,
// the install generation, the first-list flag, the pending-active id, the
// publisher, the last published key, the pending queue with its mutex, and
// the draining flag. It reaches its owner only through savedQueryHost: the
// live query, a way to set a query, and a repaint. None of it reads rows
// or columns.
//
// Store done callbacks may fire on any goroutine, so they only enqueue
// into pending — drain applies the queue on the UI goroutine: every frame
// from Tree.Update, so a background store's result lands on the next
// frame, and also at the top of every public saved-filter method. gen
// guards against stale callbacks after the store is replaced.
//
// **invariant:** list, audiences, activeID and err change only on the UI
// goroutine (inside drain or a direct UI call), never in a done callback
// itself.
// **invariant:** a ReadOnly filter is never written:
// saveActiveChanges, rename and remove on one return an error and call no
// store. Only setDefault and apply act on it.
// **invariant:** "Default" is the viewer's default; the session moves it
// only through the store's SetDefault, never through Save.
// **invariant:** a published SavedFilterState never repeats: repeats of
// the same snapshot stay silent via lastKey.
type savedFilterSession struct {
	// host is the owning widget: the live query, a way to set a query,
	// and a repaint. Set once by bind.
	host savedQueryHost
	// store is the host's storage for this widget's named filters (nil
	// when none is installed). Store results arrive through done
	// callbacks that may fire on any goroutine, so they only ever enqueue
	// work into pending; drain applies the queue on the UI goroutine.
	store SavedFilterStore
	unsub func()
	list  []SavedFilter
	// audiences is the last successful listing's audiences: who the
	// viewer may share a filter with, in offer order.
	audiences []SavedFilterAudience
	// activeID is the applied saved filter; "" means none ("All rows").
	activeID string
	// err carries the last store or apply error for the picker; ""
	// means none. A later success clears it.
	err string
	gen int
	// firstListDone marks the first successful List after install;
	// only that List may auto-apply the store's Default.
	firstListDone bool
	// pendingActive is set while a save is in flight: the returned
	// filter becomes active when the follow-up List lands.
	pendingActive string
	// busy counts writes (Save, SetDefault, Delete) handed to the
	// store whose result — and, after a success, any SetDefault a save
	// leads to and the settling re-list — has not been
	// applied yet; SavedFilterState.Busy is busy > 0. hold
	// silences the snapshot publication while a write call runs, so a
	// synchronous store publishes once, settled, when the call returns.
	busy int
	hold int
	// pub publishes the saved-filter snapshot; lastKey is the
	// key of the last published one, so repeats stay silent.
	pub     core.Publisher[SavedFilterState]
	lastKey string
	// mu guards pending; draining makes drain
	// reentrant-safe (a drain that applies the Default calls SetQuery,
	// whose query publication re-enters the saved sync).
	mu       sync.Mutex
	pending  []func()
	draining bool
}

// bind sets the owning widget once; later calls keep the first host.
func (s *savedFilterSession) bind(h savedQueryHost) {
	if s.host == nil {
		s.host = h
	}
}

// install installs the host's storage for this widget's named
// filters, listing them at once; nil removes the store and clears the
// list, the audiences, the active filter, the error and Busy; replacing it
// clears Busy too. On the first successful List the viewer's Default
// applies — whoever authored it — but only while the live query is still
// the empty (pristine) query, so an edited query is never replaced.
//
// **invariant:** replacing the store drops every stale callback: each
// enqueued result carries its install generation and older ones are
// ignored once a newer store is in.
// **invariant:** the store's Changes subscriber only enqueues; the List a
// broadcast leads to is issued from the UI goroutine during a drain.
func (s *savedFilterSession) install(store SavedFilterStore) {
	if s.unsub != nil {
		s.unsub()
		s.unsub = nil
	}
	s.gen++
	s.mu.Lock()
	s.pending = nil
	s.mu.Unlock()
	s.store = store
	s.list = nil
	s.audiences = nil
	s.activeID = ""
	s.err = ""
	s.firstListDone = false
	s.pendingActive = ""
	s.busy = 0
	if store != nil {
		gen := s.gen
		st := store
		// A background store broadcasts Changes from its own goroutine,
		// so the subscriber only queues: the store check and the List it
		// leads to run on the UI goroutine during the next drain.
		s.unsub = store.Changes().Subscribe(func(struct{}) {
			s.enqueue(func() {
				if gen != s.gen || s.store != st {
					return
				}
				s.refreshFromStore(gen)
			})
		})
		s.refreshFromStore(gen)
	}
	s.drain()
	s.publishIfNeeded()
}

// hasStore reports whether a SavedFilterStore is installed.
// The picker exists only while this is true (and the bar is visible).
func (s *savedFilterSession) hasStore() bool {
	return s != nil && s.store != nil
}

// cached returns the cached saved filters in store order. The copy
// is safe to retain; mutating it does not affect the session.
func (s *savedFilterSession) cached() []SavedFilter {
	if s == nil {
		return nil
	}
	s.drain()
	out := make([]SavedFilter, len(s.list))
	for i, f := range s.list {
		out[i] = copySavedFilter(f)
	}
	return out
}

// audienceList returns the audiences from the last successful
// listing — who the viewer may share a filter with — in offer order. Empty
// means the host offers no sharing. The copy is safe to retain.
func (s *savedFilterSession) audienceList() []SavedFilterAudience {
	if s == nil {
		return nil
	}
	s.drain()
	return append([]SavedFilterAudience(nil), s.audiences...)
}

// active returns the applied saved filter. False means none
// is active ("All rows").
func (s *savedFilterSession) active() (SavedFilter, bool) {
	if s == nil {
		return SavedFilter{}, false
	}
	s.drain()
	for _, f := range s.list {
		if f.ID == s.activeID && f.ID != "" {
			return copySavedFilter(f), true
		}
	}
	return SavedFilter{}, false
}

// edited is true when an active filter exists and the live
// query no longer equals it.
func (s *savedFilterSession) edited() bool {
	if s == nil {
		return false
	}
	s.drain()
	a, ok := s.activeLocked()
	if !ok || s.host == nil {
		return false
	}
	return !s.host.Query().Equal(a.Query)
}

// loadError carries the last store or apply error for the picker
// ("…" as a supporting line); "" means none. A later success clears it.
func (s *savedFilterSession) loadError() string {
	if s == nil {
		return ""
	}
	s.drain()
	return s.err
}

// isBusy reports whether a Save, SetDefault or Delete is in
// flight: true from the call that hands it to the store until its result
// (and, after a success, the SetDefault a save leads to and the re-list)
// has been applied. Never true after a call to a
// synchronous store returns.
func (s *savedFilterSession) isBusy() bool {
	if s == nil {
		return false
	}
	s.drain()
	return s.busy > 0
}

// subscribe registers fn to fire after any change to
// the list, the audiences, the active filter, the edited flag or the busy
// flag. It uses the owner's
// existing pub/sub, never a callback field.
func (s *savedFilterSession) subscribe(fn func(SavedFilterState)) func() {
	if s == nil {
		return func() {}
	}
	return s.pub.Subscribe(fn)
}

// apply replaces the query with the saved filter's, like a
// host restoring a named view. If SetQuery errors (a column was renamed)
// the active filter does not change and the error is kept for the
// picker; nothing is applied half-way.
func (s *savedFilterSession) apply(id string) error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	var want *SavedFilter
	for i := range s.list {
		if s.list[i].ID == id {
			want = &s.list[i]
			break
		}
	}
	if want == nil {
		return fmt.Errorf("saved filter: unknown id %q", id)
	}
	if err := s.host.SetQuery(want.Query); err != nil {
		s.err = err.Error()
		s.publishIfNeeded()
		return err
	}
	s.activeID = id
	s.err = ""
	s.publishIfNeeded()
	return nil
}

// clear clears the query and the active filter ("All rows").
// Never fails: clearing is the empty query over the current logic.
func (s *savedFilterSession) clear() {
	if s == nil || s.host == nil {
		return
	}
	s.drain()
	s.activeID = ""
	s.err = ""
	if !s.host.Query().Equal(TreeQuery{}) {
		_ = s.host.SetQuery(TreeQuery{})
	}
	s.publishIfNeeded()
}

// saveNew stores the live query under name, shared with audience
// ("" keeps it private to the viewer), and makes it active. makeDefault
// then makes it the viewer's default through the store's SetDefault, once
// the save succeeded; Busy covers both writes. The name is required,
// trimmed and unique among the viewer's own filters, and audience must be
// "" or one the listing offered; violations return an error and call no
// store. Store errors arrive through loadError and the change
// subscription instead — nothing is applied half-way.
func (s *savedFilterSession) saveNew(name, audience string, makeDefault bool) error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	if s.store == nil {
		return fmt.Errorf("saved filter: no store installed")
	}
	if err := s.checkName(name, ""); err != nil {
		return err
	}
	if err := s.checkAudience(audience, ""); err != nil {
		return err
	}
	after := savedDefaultKeep
	if makeDefault {
		after = savedDefaultSet
	}
	s.beginWrite()
	s.store.Save(SavedFilter{
		Name:     strings.TrimSpace(name),
		Query:    s.host.Query(),
		Audience: audience,
	}, s.saveDone(s.gen, true, after))
	s.endWrite()
	return nil
}

// rename renames the stored filter, re-shares it with audience
// ("" makes it private), or both, keeping its stored query; the filter
// becomes active on success. Keeping its own name and audience is allowed.
// makeDefault true makes it the viewer's default after the save; false
// clears the default when it was this filter. Busy covers the sequence. A
// read-only filter, an unknown id, a blank or taken name, or an audience
// the listing does not offer (other than the filter's current one) returns
// an error and calls no store.
func (s *savedFilterSession) rename(id, name, audience string, makeDefault bool) error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	if s.store == nil {
		return fmt.Errorf("saved filter: no store installed")
	}
	cur := s.byID(id)
	if cur == nil {
		return fmt.Errorf("saved filter: unknown id %q", id)
	}
	if cur.ReadOnly {
		return fmt.Errorf("saved filter: %q is read-only", cur.Name)
	}
	if err := s.checkName(name, id); err != nil {
		return err
	}
	if err := s.checkAudience(audience, cur.Audience); err != nil {
		return err
	}
	after := savedDefaultKeep
	switch {
	case makeDefault && !cur.Default:
		after = savedDefaultSet
	case !makeDefault && cur.Default:
		after = savedDefaultClear
	}
	next := *cur
	next.Name = strings.TrimSpace(name)
	next.Audience = audience
	s.beginWrite()
	s.store.Save(next, s.saveDone(s.gen, true, after))
	s.endWrite()
	return nil
}

// setDefault makes the listed filter with id the viewer's
// default for this widget through the store's SetDefault; "" clears it. It
// works on a read-only filter — the default belongs to the viewer, not to
// the filter. An unknown id returns an error and calls no store; store
// errors arrive through loadError.
func (s *savedFilterSession) setDefault(id string) error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	if s.store == nil {
		return fmt.Errorf("saved filter: no store installed")
	}
	if id != "" && s.byID(id) == nil {
		return fmt.Errorf("saved filter: unknown id %q", id)
	}
	s.beginWrite()
	s.issueDefault(s.gen, id)
	s.endWrite()
	return nil
}

// remove removes the stored filter. Deleting the active one
// keeps the live query and clears the active filter. A read-only or
// unknown filter returns an error and calls no store.
func (s *savedFilterSession) remove(id string) error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	if s.store == nil {
		return fmt.Errorf("saved filter: no store installed")
	}
	cur := s.byID(id)
	if cur == nil {
		return fmt.Errorf("saved filter: unknown id %q", id)
	}
	if cur.ReadOnly {
		return fmt.Errorf("saved filter: %q is read-only", cur.Name)
	}
	gen := s.gen
	s.beginWrite()
	s.store.Delete(id, func(err error) {
		s.enqueue(func() {
			s.onDelete(gen, id, err)
		})
	})
	s.endWrite()
	return nil
}

// saveActiveChanges overwrites the active filter with the live
// query ("Save changes"), keeping its name and audience. Without an active
// filter, or with a read-only one, it errors and calls no store.
func (s *savedFilterSession) saveActiveChanges() error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	if s.store == nil {
		return fmt.Errorf("saved filter: no store installed")
	}
	a, ok := s.activeLocked()
	if !ok {
		return fmt.Errorf("saved filter: no active filter")
	}
	if a.ReadOnly {
		return fmt.Errorf("saved filter: %q is read-only", a.Name)
	}
	next := a
	next.Query = s.host.Query()
	s.beginWrite()
	s.store.Save(next, s.saveDone(s.gen, true, savedDefaultKeep))
	s.endWrite()
	return nil
}

// revertActive restores the active filter's query, clearing the
// edited flag. It is apply for the active id.
func (s *savedFilterSession) revertActive() error {
	if s == nil || s.host == nil {
		return fmt.Errorf("saved filter: nil session")
	}
	s.drain()
	a, ok := s.activeLocked()
	if !ok {
		return fmt.Errorf("saved filter: no active filter")
	}
	return s.apply(a.ID)
}

// checkName validates a new name: required, trimmed, unique among
// the viewer's own listed filters (Author == "") ignoring the filter being
// edited (ignoreID). Another author's filter may share the name.
func (s *savedFilterSession) checkName(name, ignoreID string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("saved filter: name is required")
	}
	for _, f := range s.list {
		if f.Author != "" {
			continue
		}
		if f.ID != ignoreID && strings.EqualFold(f.Name, trimmed) {
			return fmt.Errorf("saved filter: %q already exists", trimmed)
		}
	}
	return nil
}

// checkAudience accepts "" (private), an audience the last listing
// offered, or keep — the audience the edited filter already has.
func (s *savedFilterSession) checkAudience(audience, keep string) error {
	if audience == "" || audience == keep {
		return nil
	}
	for _, a := range s.audiences {
		if a.ID == audience {
			return nil
		}
	}
	return fmt.Errorf("saved filter: unknown audience %q", audience)
}

// byID returns the listed filter with id, or nil.
func (s *savedFilterSession) byID(id string) *SavedFilter {
	for i := range s.list {
		if s.list[i].ID == id {
			return &s.list[i]
		}
	}
	return nil
}

// savedDefaultAfter is what a successful save does to the viewer's default
// before the settling re-list.
type savedDefaultAfter int

const (
	// savedDefaultKeep leaves the default alone.
	savedDefaultKeep savedDefaultAfter = iota
	// savedDefaultSet makes the saved filter the default.
	savedDefaultSet
	// savedDefaultClear clears the default.
	savedDefaultClear
)

// beginWrite marks a write in flight (Busy) and holds the snapshot
// publication until endWrite, so a synchronous store's intermediate
// states — Busy among them — are never published.
func (s *savedFilterSession) beginWrite() {
	s.busy++
	s.hold++
}

// endWrite applies whatever the store already answered, releases the
// hold and publishes the snapshot once: settled for a synchronous store,
// Busy for a background one.
func (s *savedFilterSession) endWrite() {
	s.drain()
	s.hold--
	s.publishIfNeeded()
}

// settleWrite ends one write's Busy span.
func (s *savedFilterSession) settleWrite() {
	if s.busy > 0 {
		s.busy--
	}
}

// saveDone wraps a Save result so it lands on the UI path: the done
// callback only enqueues, drain applies. makeActive marks the
// returned filter to become active when the follow-up List lands; after
// says whether a SetDefault follows the save before that List.
func (s *savedFilterSession) saveDone(gen int, makeActive bool, after savedDefaultAfter) func(SavedFilter, error) {
	return func(f SavedFilter, err error) {
		s.enqueue(func() {
			s.onSave(gen, f, err, makeActive, after)
		})
	}
}

// issueDefault hands SetDefault(id) to the store; its result lands
// through the queue like every other store answer. The caller already
// counted the write in busy.
func (s *savedFilterSession) issueDefault(gen int, id string) {
	st := s.store
	if st == nil || gen != s.gen {
		return
	}
	st.SetDefault(id, func(err error) {
		s.enqueue(func() {
			s.onSetDefault(gen, id, err)
		})
	})
}

// onSetDefault applies a SetDefault result: an error ends the write
// and surfaces for the picker; success re-lists, and that List ends it.
func (s *savedFilterSession) onSetDefault(gen int, id string, err error) {
	if gen != s.gen {
		return
	}
	if err != nil {
		s.settleWrite()
		s.err = fmt.Sprintf("saved filter: set default %q: %v", id, err)
		s.publishIfNeeded()
		return
	}
	s.fetchList(gen, true)
	s.drain()
}

// enqueue queues a store result for the UI goroutine. Safe from any
// goroutine; the queue drains in drain.
func (s *savedFilterSession) enqueue(fn func()) {
	s.mu.Lock()
	s.pending = append(s.pending, fn)
	s.mu.Unlock()
}

// drain applies every queued store result, in order, until the
// queue is empty. Results may enqueue follow-ups (a save re-lists), so
// it loops. Reentrant-safe: a nested call during a drain is a no-op and
// the outer loop picks the new work up.
func (s *savedFilterSession) drain() {
	if s == nil || s.draining {
		return
	}
	s.draining = true
	defer func() { s.draining = false }()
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

// refreshFromStore issues one List; its result lands through the
// queue so the store may answer on any goroutine.
func (s *savedFilterSession) refreshFromStore(gen int) {
	s.fetchList(gen, false)
}

// fetchList issues one List from the UI goroutine. settle marks the
// re-list that follows a successful write: applying its result ends that
// write's Busy span, in the same snapshot as the new list.
func (s *savedFilterSession) fetchList(gen int, settle bool) {
	st := s.store
	if st == nil || gen != s.gen {
		return
	}
	st.List(func(list SavedFilterListing, err error) {
		s.enqueue(func() {
			if settle && gen == s.gen {
				s.settleWrite()
			}
			s.onList(gen, list, err)
		})
	})
}

// onList applies a List result on the UI path: it replaces the
// filter and audience cache, auto-applies the viewer's Default on the
// very first List (unless the viewer already changed the query), honours a
// save in flight, and clears an active filter that left the listing —
// deleted or unshared elsewhere — keeping the query.
func (s *savedFilterSession) onList(gen int, listing SavedFilterListing, err error) {
	if gen != s.gen {
		return
	}
	if err != nil {
		s.err = err.Error()
		s.publishIfNeeded()
		return
	}
	cp := make([]SavedFilter, len(listing.Filters))
	for i, f := range listing.Filters {
		cp[i] = copySavedFilter(f)
	}
	s.list = cp
	s.audiences = append([]SavedFilterAudience(nil), listing.Audiences...)
	s.err = ""
	if !s.firstListDone {
		s.firstListDone = true
		if s.pendingActive != "" {
			s.adoptPending()
		} else if def := defaultSavedFilter(cp); def != nil && s.hostQuery().Equal(TreeQuery{}) {
			// Pristine table only: the Default never replaces a query
			// the user already set.
			_ = s.apply(def.ID)
			s.publishIfNeeded()
			return
		}
	} else if s.pendingActive != "" {
		s.adoptPending()
	} else if s.activeID != "" && !savedFilterPresent(cp, s.activeID) {
		// Deleted or unshared elsewhere: keep the query, clear the
		// active filter.
		s.activeID = ""
	}
	s.publishIfNeeded()
}

// onSave applies a Save result: errors surface for the picker, and
// success re-lists (the store is authoritative) with the returned filter
// marked to go active — first handing the store the SetDefault that after
// asks for, whose own success then re-lists. Busy spans the sequence.
func (s *savedFilterSession) onSave(gen int, f SavedFilter, err error, makeActive bool, after savedDefaultAfter) {
	if gen != s.gen {
		return
	}
	if err != nil {
		s.settleWrite()
		s.err = err.Error()
		s.publishIfNeeded()
		return
	}
	if makeActive {
		s.pendingActive = f.ID
	}
	switch after {
	case savedDefaultSet:
		s.issueDefault(gen, f.ID)
		s.drain()
		return
	case savedDefaultClear:
		s.issueDefault(gen, "")
		s.drain()
		return
	}
	s.fetchList(gen, true)
	// Synchronous stores settle inside the List above; drain so a sync
	// Save reads settled on return. Async stores land on a later frame.
	s.drain()
}

// onDelete applies a Delete result, then re-lists; the List handler
// clears the active filter when the deleted one was active.
func (s *savedFilterSession) onDelete(gen int, id string, err error) {
	if gen != s.gen {
		return
	}
	if err != nil {
		s.settleWrite()
		s.err = fmt.Sprintf("saved filter: delete %q: %v", id, err)
		s.publishIfNeeded()
		return
	}
	s.fetchList(gen, true)
	s.drain()
}

// adoptPending makes a save in flight active when its List
// lands. When the store has not got it yet (a list taken before the save
// committed), the pending mark stays for a later List; it clears only on
// adoption, so a slow commit never loses its activation.
func (s *savedFilterSession) adoptPending() {
	id := s.pendingActive
	if savedFilterPresent(s.list, id) {
		s.pendingActive = ""
		s.activeID = id
		s.err = ""
	}
}

// activeLocked returns the active filter from the cache
// without draining (callers already drained).
func (s *savedFilterSession) activeLocked() (SavedFilter, bool) {
	for _, f := range s.list {
		if f.ID == s.activeID && f.ID != "" {
			return copySavedFilter(f), true
		}
	}
	return SavedFilter{}, false
}

// hostQuery reads the owner's live query, or the empty query when no
// host is bound.
func (s *savedFilterSession) hostQuery() TreeQuery {
	if s.host == nil {
		return TreeQuery{}
	}
	return s.host.Query()
}

// savedFilterPresent reports whether id is in list.
func savedFilterPresent(list []SavedFilter, id string) bool {
	for _, f := range list {
		if f.ID == id {
			return true
		}
	}
	return false
}

// defaultSavedFilter returns the viewer's Default from a listing, if any.
func defaultSavedFilter(list []SavedFilter) *SavedFilter {
	for i := range list {
		if list[i].Default {
			cp := list[i]
			return &cp
		}
	}
	return nil
}

// snapshot snapshots the list, the active filter and the live
// edited flag. Callers drain first.
func (s *savedFilterSession) snapshot() SavedFilterState {
	st := SavedFilterState{HasStore: s.store != nil}
	if !st.HasStore {
		return st
	}
	st.Filters = make([]SavedFilter, len(s.list))
	for i, f := range s.list {
		st.Filters[i] = copySavedFilter(f)
	}
	st.Audiences = append([]SavedFilterAudience(nil), s.audiences...)
	if a, ok := s.activeLocked(); ok {
		st.Active, st.HasActive = a, true
		st.Edited = !s.hostQuery().Equal(a.Query)
	}
	st.Busy = s.busy > 0
	return st
}

// publishIfNeeded publishes the snapshot when it differs
// from the last one, so repeats (every keystroke's query publication
// while unedited, say) stay silent. Silent while a write call holds it
// (hold); endWrite publishes the settled snapshot.
func (s *savedFilterSession) publishIfNeeded() {
	if s == nil || s.hold > 0 {
		return
	}
	st := s.snapshot()
	key := savedStateKey(st)
	if key == s.lastKey {
		return
	}
	s.lastKey = key
	s.pub.Publish(st)
	if s.host != nil {
		s.host.Repaint()
	}
}

// syncAfterQuery re-syncs the snapshot after any query publication
// (every filter and sort path publishes queryPub). Draining first folds
// any racing store result in before the edited flag is derived.
func (s *savedFilterSession) syncAfterQuery() {
	if s == nil || s.store == nil {
		return
	}
	s.drain()
	s.publishIfNeeded()
}
