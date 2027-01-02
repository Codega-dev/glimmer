package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// TimelineSource feeds events to a Timeline. It is data.PagedSource[TimelineEvent]
// so a feed can observe a shared log — a ticket's comments + transitions from
// a server subscription, or the shipped in-memory TimelineSliceSource — instead
// of owning its own copy. This is the seam a .glimmer.go Data section binds:
// the page's bindData attaches a query-backed source the way a Data section
// attaches a GraphQL source to its Tree, and the Configure Data wizard's
// dataset
// machinery targets SetSource.
//
// The two intended implementations are:
//
//   - TimelineSliceSource (shipped) — wraps an in-memory []TimelineEvent and
//     resolves synchronously, for tests and local feeds.
//   - A subscription-backed source (in the host) — wraps a server
//     subscription the way a GraphQL source wraps a list
//     query: deltas arrive as Changes, paging serves (re)connects.
//
// Page (inherited from data.PagedSource[TimelineEvent]) is asynchronous: it
// returns immediately and invokes done later, possibly from another
// goroutine. A source that delivers from background goroutines implements
// data.Poller so Timeline.Update can drain its queue on the UI goroutine;
// Change broadcasts from a background goroutine must be Poller-queued the
// same way, mirroring Tree and Chat sources.
//
// **invariant:** for a given event the source returns the same ID on
// every Page call, and every Change it publishes refers to IDs consistent
// with what Page has returned (or will return on the next page).
// **invariant:** ChangeRemove is never required — Timeline ignores it, and a
// source that needs removal republishes via ChangeReload instead.
type TimelineSource interface {
	data.PagedSource[TimelineEvent]
}

// SetSource binds a TimelineSource as the feed provider. SetSource pages
// the source in immediately and subscribes to its Changes: inserts splice
// mid-feed, updates rewrite an event in place, reloads re-page the whole
// log. ChangeRemove broadcasts are ignored — Clear (or a ChangeReload) is
// the removal path. While bound, SetEvents/AppendEvent still work but a
// source that echoes them back will double-add — pick one writer.
//
// Pass nil to detach: the subscription is dropped and the feed is left at
// its current contents. To clear the feed, call Clear() after SetSource(nil).
//
// Sources that deliver from background goroutines must implement
// data.Poller; Timeline.Update drains it each frame.
func (t *Timeline) SetSource(src TimelineSource) {
	if t.sourceUnsub != nil {
		t.sourceUnsub()
		t.sourceUnsub = nil
	}
	t.source = src
	if src == nil {
		t.loading = false
		t.Repaint()
		return
	}
	t.sourceUnsub = src.Changes().Subscribe(t.onSourceChange)
	t.refetchFromSource()
}

// Source returns the bound TimelineSource, or nil when unbound.
func (t *Timeline) Source() TimelineSource { return t.source }

// DataState reports the bound source's load state.
func (t *Timeline) DataState() (data.State, error) { return t.fetch.Get() }

// Update pumps a bound source's Poller so async fetches and queued change
// broadcasts drain on the UI goroutine, then runs the base update. A
// server-backed Timeline needs this: without a per-frame pump the SetSource
// callbacks never land and the feed stays empty. Mirrors Chat.Update.
func (t *Timeline) Update() {
	data.PollIfPoller(t.source)
	if t.waitingData() {
		t.dataTick++
	}
	t.BaseWidget.Update()
}

// refetchFromSource reads the source's complete event set (data.FetchAll)
// and replaces the feed with it. Never a first page: a feed cut at a page
// boundary reads as the whole history. The empty state stays hidden while
// the fetch is in flight (see emptyStateShown).
func (t *Timeline) refetchFromSource() {
	if t.source == nil {
		return
	}
	src := t.source
	t.loading = true
	t.fetch.Begin()
	data.FetchAll(src, "", func(items []TimelineEvent, err error) {
		if src != t.source {
			return // detached mid-flight; the newer binding owns the feed
		}
		t.loading = false
		if err != nil {
			t.fetch.Fail(err)
			t.Repaint()
			return
		}
		t.fetch.Succeed()
		t.events = append([]TimelineEvent(nil), items...)
		t.rebuild()
	})
}

// onSourceChange applies one row-level delta from the bound source. Deltas
// splice the rendered model (not just the children) so Events() stays the
// source of truth; rows rebuild wholesale — feeds are modest and rows are
// cheap Containers, so no surgical row surgery like Chat's transcript.
func (t *Timeline) onSourceChange(ch data.Change[TimelineEvent]) {
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Item == nil {
			t.refetchFromSource()
			return
		}
		idx := ch.Index
		if idx < 0 || idx > len(t.events) {
			idx = len(t.events)
		}
		t.events = append(t.events, TimelineEvent{})
		copy(t.events[idx+1:], t.events[idx:])
		t.events[idx] = *ch.Item
		t.rebuild()
	case data.ChangeUpdate:
		id := string(ch.Key)
		if ch.Item != nil && ch.Item.ID != "" {
			id = ch.Item.ID
		}
		for i, ev := range t.events {
			if ev.ID == id {
				if ch.Item != nil {
					t.events[i] = *ch.Item
					t.rebuild()
				} else {
					t.Repaint()
				}
				return
			}
		}
	case data.ChangeRemove:
		// Ignored — Clear (or a ChangeReload) is the removal path.
	default: // data.ChangeReload
		t.refetchFromSource()
	}
}

// TimelineSliceSource is an in-memory, writable TimelineSource: a shareable
// event log any Timeline can subscribe to instead of owning its own copy.
// It is the feed-shaped sibling of ChatSliceSource.
//
// Unlike a server-backed source it resolves synchronously: Page invokes
// done before returning, so a Timeline bound to a TimelineSliceSource
// populates during layout with no Poller pump. Every mutator publishes a
// Change so subscribers stay in step.
//
// **invariant:** Page's done callback runs synchronously (before Page
// returns), so consumers may treat a TimelineSliceSource as an immediate,
// in-memory log. Every mutator that changes the item list publishes
// exactly one Change on the same (calling) goroutine.
// **invariant:** event IDs are stable for the lifetime of the source —
// an entry keeps its ID as neighbours are appended, which is what lets a
// bound Timeline track an event across updates.
type TimelineSliceSource struct {
	items   []TimelineEvent
	seq     int
	changes core.Publisher[data.Change[TimelineEvent]]
}

// NewTimelineSliceSource builds a TimelineSliceSource seeded with items
// (copied, so later edits to the caller's slice don't leak in). Blank IDs
// are minted.
func NewTimelineSliceSource(items ...TimelineEvent) *TimelineSliceSource {
	s := &TimelineSliceSource{items: append([]TimelineEvent(nil), items...)}
	for i := range s.items {
		if s.items[i].ID == "" {
			s.items[i].ID = s.nextID()
		}
	}
	return s
}

// nextID mints a fresh stable ID. IDs are opaque and unique for the
// lifetime of this source.
func (s *TimelineSliceSource) nextID() string {
	s.seq++
	return "e" + strconv.Itoa(s.seq)
}

// Changes is the broadcast point subscribers watch for feed deltas.
func (s *TimelineSliceSource) Changes() *core.Publisher[data.Change[TimelineEvent]] {
	return &s.changes
}

// Page windows [offset, offset+limit) of the flat log and invokes done
// synchronously. parent is ignored — the log is flat (no hierarchy).
// limit == 0 means "all remaining from offset". Total is the full count.
func (s *TimelineSliceSource) Page(_ data.Key, offset, limit int, done func(data.Page[TimelineEvent], error)) {
	if done == nil {
		return
	}
	total := len(s.items)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	window := append([]TimelineEvent(nil), s.items[offset:end]...)
	done(data.Page[TimelineEvent]{Items: window, Total: total}, nil)
}

// Append adds ev at the end and publishes ChangeInsert. A blank ID is
// minted. Returns the index the event landed at.
func (s *TimelineSliceSource) Append(ev TimelineEvent) int {
	return s.Insert(len(s.items), ev)
}

// Insert places ev at index (clamped to [0, len]) and publishes
// ChangeInsert at that index. A blank ID is minted.
func (s *TimelineSliceSource) Insert(index int, ev TimelineEvent) int {
	if index < 0 {
		index = 0
	}
	if index > len(s.items) {
		index = len(s.items)
	}
	if ev.ID == "" {
		ev.ID = s.nextID()
	}
	s.items = append(s.items, TimelineEvent{})
	copy(s.items[index+1:], s.items[index:])
	s.items[index] = ev
	item := ev
	s.changes.Publish(data.Change[TimelineEvent]{
		Kind:  data.ChangeInsert,
		Index: index,
		Key:   data.Key(ev.ID),
		Item:  &item,
	})
	return index
}

// SetAll replaces the whole log and publishes ChangeReload. Blank IDs are
// minted.
func (s *TimelineSliceSource) SetAll(items []TimelineEvent) {
	s.items = append([]TimelineEvent(nil), items...)
	for i := range s.items {
		if s.items[i].ID == "" {
			s.items[i].ID = s.nextID()
		}
	}
	s.changes.Publish(data.Change[TimelineEvent]{Kind: data.ChangeReload})
}

// Clear empties the log and publishes ChangeReload — the removal path a
// bound Timeline honors.
func (s *TimelineSliceSource) Clear() {
	if len(s.items) == 0 {
		return
	}
	s.items = nil
	s.changes.Publish(data.Change[TimelineEvent]{Kind: data.ChangeReload})
}
