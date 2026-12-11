package inputs

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/core"
)

// SavedFilter is one named Tree query: a filter plus a sort, without any
// of the view state around it. It holds no expansion, column layout or
// widths — applying it restores what the rows show and in what order,
// never how the table is dressed. Scope, sharing and permissions belong
// to the host: glimmer owns the model and the UI, the store owns storage.
// A filter is private to whoever saved it (Audience == "") or shared with
// an audience the host names by an opaque id; glimmer never interprets
// that id, it only shows AudienceLabel and Author and honours ReadOnly.
//
// **invariant:** Query names columns by rule ref (TreeQuery), so a saved
// filter survives a column reorder but fails to apply — without changing
// anything — when a column it names is gone.
// **invariant:** a store keeps at most one Default per Tree per viewer;
// a listing carries Default on at most one filter, and only SetDefault
// moves it — Save ignores the field.
// **invariant:** AudienceLabel, Author, ReadOnly and Default are reported
// by the store's listing and never written through Save.
type SavedFilter struct {
	// ID is assigned by the store; "" before the first save.
	ID string
	// Name is the host-visible label, trimmed. It is unique among the
	// viewer's own filters (Author == ""); another author's shared filter
	// may carry the same name.
	Name string
	// Query is the saved filter and sort.
	Query TreeQuery
	// Audience is the host's opaque id for who the filter is shared with;
	// "" means private to whoever saved it.
	Audience string
	// AudienceLabel is the host's display name for Audience ("Sales");
	// "" when private.
	AudienceLabel string
	// Author is the display name of whoever saved the filter; "" when
	// that is the viewer.
	Author string
	// ReadOnly reports that the viewer may apply and copy the filter but
	// may not change, rename, re-share or delete it.
	ReadOnly bool
	// Default reports that this filter is the viewer's default for this
	// Tree: the one applied when the Tree first lists its filters, unless
	// the viewer already changed the query. Reported by List, ignored by
	// Save; SetDefault moves it.
	Default bool
}

// SavedFilterAudience is one audience the viewer may share a filter with:
// the host's opaque ID (stored in SavedFilter.Audience) and its display
// Label. "Only me" is never one of them — it is the picker's own first
// choice and means Audience == "".
//
// **invariant:** ID is non-empty; an empty ID would be "Only me".
type SavedFilterAudience struct {
	ID    string
	Label string
}

// SavedFilterListing is one SavedFilterStore.List answer: the filters the
// viewer can see for the Tree, and the audiences the viewer may share a
// filter with.
//
// **invariant:** at most one of Filters carries Default.
// **invariant:** Audiences is in the order the picker offers them; an
// empty list means the host offers no sharing and the save popover shows
// no "Visible to" choice.
type SavedFilterListing struct {
	// Filters lists every saved filter the viewer can see, in store order.
	Filters []SavedFilter
	// Audiences lists who the viewer may share a filter with, in offer
	// order.
	Audiences []SavedFilterAudience
}

// SavedFilterStore is the host's storage for one Tree's saved filters, as
// seen by one viewer. The host decides who may see and change each filter;
// the store reports that decision through Audience, Author and ReadOnly.
// done fires exactly once per call, carrying either the result or an
// error, never both — and it may fire on any goroutine, as may a Changes
// broadcast. The Tree only queues what arrives and applies it on the UI
// goroutine on the next frame (its per-frame Update drains the queue), so
// a background store needs no extra marshalling. A synchronous store
// settles inside the Tree call that issued the request.
//
// **invariant:** Changes returns the same Publisher for the life of the
// store, so a subscriber attached once keeps receiving every later save,
// default change and delete.
type SavedFilterStore interface {
	// Changes broadcasts every committed save, default change and delete.
	Changes() *core.Publisher[struct{}]
	// List reads every saved filter the viewer can see for the Tree, in
	// store order, plus the audiences the viewer may share with.
	List(done func(SavedFilterListing, error))
	// Save creates (ID == "") or replaces its filter's name, query and
	// audience, assigning an ID on create, and returns the stored filter.
	// It ignores Default, AudienceLabel, Author and ReadOnly on f.
	Save(f SavedFilter, done func(SavedFilter, error))
	// SetDefault makes the filter with id the viewer's default for the
	// Tree, clearing any other; "" clears it. It publishes Changes like a
	// save.
	SetDefault(id string, done func(error))
	// Delete removes the filter with id. Deleting an unknown id errors.
	Delete(id string, done func(error))
}

// SavedFilterState is the Tree's saved-filter snapshot, published after
// any change to the list, the audiences, the active filter, the edited
// flag or Busy. The picker rebuilds from it; the Tree never takes a
// callback field for it.
//
// **invariant:** Filters and Audiences are copies in store order —
// mutating them does not affect the Tree.
type SavedFilterState struct {
	// HasStore reports whether a store is installed. Without one the
	// picker does not exist and no other field is meaningful.
	HasStore bool
	// Filters lists every saved filter in store order.
	Filters []SavedFilter
	// Audiences lists who the viewer may share a filter with, from the
	// last successful listing, in offer order.
	Audiences []SavedFilterAudience
	// Active is the applied saved filter; HasActive reports one exists.
	Active    SavedFilter
	HasActive bool
	// Edited is true when an active filter exists and the live query no
	// longer equals it.
	Edited bool
	// Busy is true while a write is in flight: from the moment a Save,
	// SetDefault or Delete is handed to the store until its result — and,
	// after a success, any SetDefault that follows a save and the re-list
	// that ends the sequence — has been applied. A synchronous store
	// settles inside the call, so it is never observed true after the call
	// returns; replacing or removing the store clears it.
	Busy bool
}

// NewMemorySavedFilterStore returns an in-memory SavedFilterStore for one
// viewer, for tests, the showcase and widget-shots. It is synchronous —
// done fires inline on the caller's goroutine — and assigns IDs from a
// counter ("1", "2", …). It offers no audiences until SetAudiences, and
// Seed stores another author's filter as given. Safe for concurrent use.
//
// **invariant:** at most one stored filter is the default; SetDefault
// moves it, and Save never does.
func NewMemorySavedFilterStore() *MemorySavedFilterStore {
	return &MemorySavedFilterStore{}
}

// MemorySavedFilterStore is the synchronous in-memory SavedFilterStore for
// one viewer. See NewMemorySavedFilterStore.
//
// **invariant:** at most one stored filter is the default; SetDefault
// moves it, and Save never does.
// **invariant:** Save refuses an audience id SetAudiences did not offer,
// and refuses to replace (Delete to remove) a filter stored ReadOnly.
type MemorySavedFilterStore struct {
	mu        sync.Mutex
	items     []SavedFilter
	audiences []SavedFilterAudience
	defaultID string
	next      int
	changes   core.Publisher[struct{}]
}

// Changes implements SavedFilterStore.
func (s *MemorySavedFilterStore) Changes() *core.Publisher[struct{}] {
	return &s.changes
}

// SetAudiences sets the audiences List offers and Save accepts, in offer
// order, and publishes Changes. Filters already shared with an audience
// no longer offered keep their Audience.
func (s *MemorySavedFilterStore) SetAudiences(auds []SavedFilterAudience) {
	s.mu.Lock()
	s.audiences = append([]SavedFilterAudience(nil), auds...)
	s.mu.Unlock()
	s.changes.Publish(struct{}{})
}

// Seed stores f exactly as given — Author, ReadOnly, AudienceLabel and
// Default included — so a test, the showcase or a shot can show another
// author's shared filter. An empty ID gets the next counter id; an ID
// already stored is replaced. It returns the stored filter and publishes
// Changes. Seed checks nothing: it is the host's side of the store.
func (s *MemorySavedFilterStore) Seed(f SavedFilter) SavedFilter {
	s.mu.Lock()
	if f.ID == "" {
		s.next++
		f.ID = strconv.Itoa(s.next)
	}
	if idx := s.indexLocked(f.ID); idx >= 0 {
		s.items[idx] = copySavedFilter(f)
	} else {
		s.items = append(s.items, copySavedFilter(f))
	}
	if f.Default {
		s.defaultID = f.ID
	} else if s.defaultID == f.ID {
		s.defaultID = ""
	}
	out := s.listedLocked(s.items[s.indexLocked(f.ID)])
	s.mu.Unlock()
	s.changes.Publish(struct{}{})
	return out
}

// List implements SavedFilterStore. Each filter's AudienceLabel comes from
// the offered audiences when its Audience is among them; Default marks
// the one default.
func (s *MemorySavedFilterStore) List(done func(SavedFilterListing, error)) {
	s.mu.Lock()
	out := SavedFilterListing{
		Filters:   make([]SavedFilter, len(s.items)),
		Audiences: append([]SavedFilterAudience(nil), s.audiences...),
	}
	for i, f := range s.items {
		out.Filters[i] = s.listedLocked(f)
	}
	s.mu.Unlock()
	done(out, nil)
}

// Save implements SavedFilterStore: it writes name, query and audience,
// keeps a replaced filter's Author, and ignores the reported fields.
func (s *MemorySavedFilterStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	s.mu.Lock()
	f.Name = strings.TrimSpace(f.Name)
	if f.Name == "" {
		s.mu.Unlock()
		done(SavedFilter{}, fmt.Errorf("saved filter: name is required"))
		return
	}
	if f.Audience != "" && !s.offeredLocked(f.Audience) {
		s.mu.Unlock()
		done(SavedFilter{}, fmt.Errorf("saved filter: unknown audience %q", f.Audience))
		return
	}
	var idx int
	if f.ID == "" {
		s.next++
		s.items = append(s.items, SavedFilter{ID: strconv.Itoa(s.next)})
		idx = len(s.items) - 1
	} else {
		idx = s.indexLocked(f.ID)
		if idx < 0 {
			s.mu.Unlock()
			done(SavedFilter{}, fmt.Errorf("saved filter: unknown id %q", f.ID))
			return
		}
		if s.items[idx].ReadOnly {
			name := s.items[idx].Name
			s.mu.Unlock()
			done(SavedFilter{}, fmt.Errorf("saved filter: %q is read-only", name))
			return
		}
	}
	stored := copySavedFilter(f)
	stored.ID = s.items[idx].ID
	stored.Author = s.items[idx].Author
	stored.ReadOnly = false
	stored.AudienceLabel = ""
	stored.Default = false
	s.items[idx] = stored
	saved := s.listedLocked(stored)
	s.mu.Unlock()
	s.changes.Publish(struct{}{})
	done(saved, nil)
}

// SetDefault implements SavedFilterStore: id becomes the one default; ""
// clears it; an unknown id errors and changes nothing.
func (s *MemorySavedFilterStore) SetDefault(id string, done func(error)) {
	s.mu.Lock()
	if id != "" && s.indexLocked(id) < 0 {
		s.mu.Unlock()
		done(fmt.Errorf("saved filter: unknown id %q", id))
		return
	}
	s.defaultID = id
	s.mu.Unlock()
	s.changes.Publish(struct{}{})
	done(nil)
}

// Delete implements SavedFilterStore. Deleting the default clears it; a
// filter stored ReadOnly is refused.
func (s *MemorySavedFilterStore) Delete(id string, done func(error)) {
	s.mu.Lock()
	idx := s.indexLocked(id)
	if idx < 0 {
		s.mu.Unlock()
		done(fmt.Errorf("saved filter: unknown id %q", id))
		return
	}
	if s.items[idx].ReadOnly {
		name := s.items[idx].Name
		s.mu.Unlock()
		done(fmt.Errorf("saved filter: %q is read-only", name))
		return
	}
	s.items = append(s.items[:idx], s.items[idx+1:]...)
	if s.defaultID == id {
		s.defaultID = ""
	}
	s.mu.Unlock()
	s.changes.Publish(struct{}{})
	done(nil)
}

// indexLocked returns the position of id in items, or -1. Caller holds mu.
func (s *MemorySavedFilterStore) indexLocked(id string) int {
	for i, it := range s.items {
		if it.ID == id {
			return i
		}
	}
	return -1
}

// offeredLocked reports whether id is an offered audience. Caller holds mu.
func (s *MemorySavedFilterStore) offeredLocked(id string) bool {
	for _, a := range s.audiences {
		if a.ID == id {
			return true
		}
	}
	return false
}

// listedLocked is f as List reports it: a deep copy with its offered
// audience's label and the default mark. Caller holds mu.
func (s *MemorySavedFilterStore) listedLocked(f SavedFilter) SavedFilter {
	out := copySavedFilter(f)
	for _, a := range s.audiences {
		if a.ID == f.Audience && f.Audience != "" {
			out.AudienceLabel = a.Label
			break
		}
	}
	out.Default = f.ID != "" && f.ID == s.defaultID
	return out
}

// copySavedFilter deep-copies f so the store and its callers never share
// a Query value. The copy round-trips through the canonical encoding,
// which is also the form TreeQuery.Equal compares.
func copySavedFilter(f SavedFilter) SavedFilter {
	out := f
	if q, err := DecodeTreeQuery(EncodeTreeQuery(f.Query)); err == nil {
		out.Query = q
	}
	return out
}

// savedStateKey canonically encodes a snapshot for change comparison:
// every filter field, the audiences, the active filter, Edited and Busy.
func savedStateKey(s SavedFilterState) string {
	var b strings.Builder
	if s.HasStore {
		b.WriteString("store;")
	}
	for _, f := range s.Filters {
		writeSavedFilterKey(&b, f)
	}
	b.WriteString("|")
	for _, a := range s.Audiences {
		fmt.Fprintf(&b, "%s\x00%s;", a.ID, a.Label)
	}
	b.WriteString("|")
	if s.HasActive {
		writeSavedFilterKey(&b, s.Active)
	}
	if s.Edited {
		b.WriteString("edited;")
	}
	if s.Busy {
		b.WriteString("busy;")
	}
	return b.String()
}

// writeSavedFilterKey appends every field of f to a snapshot key.
func writeSavedFilterKey(b *strings.Builder, f SavedFilter) {
	fmt.Fprintf(b, "%s\x00%s\x00%s\x00%s\x00%s\x00%v\x00%v\x00%s;",
		f.ID, f.Name, f.Audience, f.AudienceLabel, f.Author, f.ReadOnly, f.Default, EncodeTreeQuery(f.Query))
}

// sortedSavedFilters returns a copy of in sorted by name, for stable
// menu order. The Tree keeps store order in its own list; the picker
// sorts for display.
func sortedSavedFilters(in []SavedFilter) []SavedFilter {
	out := append([]SavedFilter(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}
