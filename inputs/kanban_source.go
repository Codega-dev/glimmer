package inputs

import (
	"strconv"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/predicate"
)

// KanbanSource feeds cards to a Kanban. It is data.PagedSource[KanbanCard]
// so a board can observe a shared card log — a remote feed, or the
// shipped in-memory KanbanSliceSource — instead of owning its own copy.
// Columns still come from SetColumns or the layout (they are lanes, not rows); the
// source carries cards only. This is the seam a .glimmer.go Data section
// binds: bindData attaches a source projecting records onto KanbanCard.
//
// The two intended implementations are:
//
//   - KanbanSliceSource (shipped) — wraps an in-memory []KanbanCard and
//     resolves synchronously, for tests and local boards.
//   - A remote source (in the caller) — wraps a live feed: deltas
//     arrive as Changes, paging serves (re)connects.
//
// Page (inherited from data.PagedSource[KanbanCard]) is asynchronous: it
// returns immediately and invokes done later, possibly from another
// goroutine. A source that delivers from background goroutines implements
// data.Poller so Kanban.Update can drain its queue on the UI goroutine;
// Change broadcasts from a background goroutine must be Poller-queued the
// same way, mirroring Tree and Chat sources.
//
// **invariant:** for a given card the source returns the same Key on
// every Page call, and every Change it publishes refers to keys
// consistent with what Page has returned (or will return on the next
// page).
// **invariant:** ChangeRemove is honored (unlike Chat/Timeline): a
// removed card leaves the board. Sources that cannot name removals
// republish via ChangeReload instead.
type KanbanSource interface {
	data.PagedSource[KanbanCard]
}

// KanbanValueScopedSource is a KanbanSource that can leave out cards no lane shows.
//
// **invariant:** after SetLaneValues(values) with values non-nil, once the
// source has published its ChangeReload, Page serves only cards whose Column
// is one of values.
type KanbanValueScopedSource interface {
	KanbanSource
	// SetLaneValues tells the source which card values some lane collects. The source serves
	// only cards holding one of them and publishes ChangeReload once the served set reflects
	// the new list. nil means no restriction.
	SetLaneValues(values []data.Key)
}

// KanbanAgeScopedSource is a KanbanSource that can leave out cards that
// have not changed for too long. What "changed" means is the source's.
//
// **invariant:** after SetValueMaxAge(maxAge), once the source has published
// its ChangeReload, Page serves only cards whose Column value has no cap or
// whose last change is within the cap.
type KanbanAgeScopedSource interface {
	KanbanSource
	// SetValueMaxAge gives, for each card value that has a cap, how long a
	// card holding it is served after it last changed. A value absent from
	// the map has no cap; nil or empty means no caps.
	SetValueMaxAge(maxAge map[data.Key]time.Duration)
}

// KanbanFilteringSource is a KanbanSource that applies the board's filter
// itself, over every card it serves.
//
// The filter arrives as one predicate.Node, the board's Query().Where: the
// per-field rules joined under the board's FilterLogic. Its leaves name
// filter fields by their KanbanFilterField.Ref, exactly as the board's
// FilterFields declare them.
//
// **invariant:** SetWhere applies to every card the source serves, never a
// window of them, and the source publishes ChangeReload once the served
// set reflects it.
type KanbanFilteringSource interface {
	KanbanSource
	// SetWhere replaces the filter (a zero Node clears it). The source
	// applies it to every card it serves, never to a window of them, and
	// publishes ChangeReload once the served set reflects it. Leaves name
	// filter-field refs.
	SetWhere(where predicate.Node)
}

// SetSource binds a KanbanSource as the card provider. SetSource pages
// the source in immediately and subscribes to its Changes: inserts land
// in their column, updates rewrite a card in place (including column
// moves), removes detach it, reloads re-page the whole board. While
// bound, SetCards still works but a source that echoes it back will
// double-add — pick one writer per board.
//
// A source that implements KanbanValueScopedSource is told the collected
// values (SetLaneValues) at bind and whenever the lanes change which values
// they collect; one that does not serves every card, and a card whose value
// no lane collects is simply in no lane.
//
// Pass nil to detach: the subscription is dropped and the board is left
// at its current cards. To clear the board, call SetCards(nil) after
// SetSource(nil).
//
// Sources that deliver from background goroutines must implement
// data.Poller; Kanban.Update drains it each frame.
func (kb *Kanban) SetSource(src KanbanSource) {
	if kb.sourceUnsub != nil {
		kb.sourceUnsub()
		kb.sourceUnsub = nil
	}
	kb.source = src
	if src == nil {
		kb.fetchDone = true
		if kb.awaitingFirst {
			// Detaching ends the wait: reconcile so the loading placeholders
			// leave, as they do on an answer.
			kb.awaitingFirst = false
			kb.reconcile()
		}
		return
	}
	kb.awaitingFirst = true
	kb.sourceUnsub = src.Changes().Subscribe(kb.onSourceChange)
	kb.syncLaneValues(true)
	kb.syncLaneAge(true)
	// A (re)bound source can flip LaneAgeAvailable while Board settings is
	// open; re-sync it so the days fields and lane captions follow at once.
	if kb.settings != nil {
		kb.settings.sync()
	}
	kb.refetchFromSource()
}

// Source returns the bound KanbanSource, or nil when unbound.
func (kb *Kanban) Source() KanbanSource { return kb.source }

// DataState reports the bound source's load state.
func (kb *Kanban) DataState() (data.State, error) { return kb.fetch.Get() }

// Update pumps a bound source's Poller so async fetches and queued change
// broadcasts drain on the UI goroutine, applies queued layout-store answers,
// syncs the drop target rows with the live drag, then runs the base update. A
// Kanban bound to an asynchronous source needs this: without a per-frame pump the SetCards
// callbacks never land and the board stays empty. Mirrors Chat.Update.
func (kb *Kanban) Update() {
	data.PollIfPoller(kb.source)
	kb.drainLayout()
	kb.savedSession().drain()
	kb.syncFilterWhere()
	kb.syncDragTargets()
	kb.syncLookTheme()
	kb.BaseWidget.Update()
}

// refetchFromSource reads the source's complete card set (data.FetchAll)
// and replaces the cards with it. Never a first page: lane counts and the
// board's search would otherwise describe a fraction of the cards.
func (kb *Kanban) refetchFromSource() {
	if kb.source == nil {
		return
	}
	src := kb.source
	kb.fetchDone = false
	kb.fetch.Begin()
	data.FetchAll(src, "", func(items []KanbanCard, err error) {
		kb.fetchDone = true
		if src == kb.source {
			kb.awaitingFirst = false
		}
		if err != nil {
			kb.fetch.Fail(err)
			// An error answer still ends the wait for the first answer:
			// reconcile so loading placeholders leave and lanes follow
			// their usual empty rules.
			if src == kb.source {
				kb.reconcile()
			}
			return
		}
		if src != kb.source {
			return // detached mid-flight; the newer binding owns the board
		}
		kb.fetch.Succeed()
		kb.cards = append([]KanbanCard(nil), items...)
		clear(kb.expanded)
		kb.reconcile()
	})
}

// onSourceChange applies one card-level delta from the bound source and
// reconciles. Columns are untouched — a card naming an unknown column
// renders in no lane per the board invariant until a lane collects it.
func (kb *Kanban) onSourceChange(ch data.Change[KanbanCard]) {
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Item == nil {
			kb.refetchFromSource()
			return
		}
		kb.cards = append(kb.cards, *ch.Item)
		kb.reconcile()
	case data.ChangeUpdate:
		id := data.Key(ch.Key)
		if ch.Item != nil && ch.Item.Key != "" {
			id = ch.Item.Key
		}
		for i, c := range kb.cards {
			if c.Key == id {
				if ch.Item != nil {
					kb.cards[i] = *ch.Item
					kb.reconcile()
				} else {
					kb.Repaint()
				}
				return
			}
		}
	case data.ChangeRemove:
		for i, c := range kb.cards {
			if c.Key == data.Key(ch.Key) {
				kb.cards = append(kb.cards[:i], kb.cards[i+1:]...)
				if kb.selected == c.Key {
					kb.selected = ""
				}
				kb.reconcile()
				return
			}
		}
	default: // data.ChangeReload
		kb.refetchFromSource()
	}
}

// KanbanSliceSource is an in-memory, writable KanbanSource: a shareable
// card log any Kanban can subscribe to instead of owning its own copy.
// It is the board-shaped sibling of ChatSliceSource.
//
// Unlike a remote source it resolves synchronously: Page invokes
// done before returning, so a Kanban bound to a KanbanSliceSource
// populates during layout with no Poller pump. Every mutator publishes a
// Change so subscribers stay in step.
//
// **invariant:** Page's done callback runs synchronously (before Page
// returns), so consumers may treat a KanbanSliceSource as an immediate,
// in-memory log. Every mutator that changes the item list publishes
// exactly one Change on the same (calling) goroutine.
// **invariant:** card keys are stable for the lifetime of the source —
// an entry keeps its Key as neighbours move, which is what lets a bound
// board track a card across column moves.
type KanbanSliceSource struct {
	items   []KanbanCard
	seq     int
	changes core.Publisher[data.Change[KanbanCard]]
}

// NewKanbanSliceSource builds a KanbanSliceSource seeded with items
// (copied, so later edits to the caller's slice don't leak in). Blank
// keys are minted.
func NewKanbanSliceSource(items ...KanbanCard) *KanbanSliceSource {
	s := &KanbanSliceSource{items: append([]KanbanCard(nil), items...)}
	for i := range s.items {
		if s.items[i].Key == "" {
			s.items[i].Key = s.nextKey()
		}
	}
	return s
}

// nextKey mints a fresh stable key. Keys are opaque and unique for the
// lifetime of this source.
func (s *KanbanSliceSource) nextKey() data.Key {
	s.seq++
	return data.Key("k" + strconv.Itoa(s.seq))
}

// Changes is the broadcast point subscribers watch for board deltas.
func (s *KanbanSliceSource) Changes() *core.Publisher[data.Change[KanbanCard]] {
	return &s.changes
}

// Page windows [offset, offset+limit) of the flat log and invokes done
// synchronously. parent is ignored — the log is flat (lanes are a board
// grouping, not a hierarchy). limit == 0 means "all remaining from
// offset". Total is the full count.
func (s *KanbanSliceSource) Page(_ data.Key, offset, limit int, done func(data.Page[KanbanCard], error)) {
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
	window := append([]KanbanCard(nil), s.items[offset:end]...)
	done(data.Page[KanbanCard]{Items: window, Total: total}, nil)
}

// Append adds card at the end and publishes ChangeInsert. A blank Key is
// minted. Returns the index the card landed at.
func (s *KanbanSliceSource) Append(card KanbanCard) int {
	if card.Key == "" {
		card.Key = s.nextKey()
	}
	s.items = append(s.items, card)
	item := card
	s.changes.Publish(data.Change[KanbanCard]{
		Kind:  data.ChangeInsert,
		Index: len(s.items) - 1,
		Key:   data.Key(card.Key),
		Item:  &item,
	})
	return len(s.items) - 1
}

// SetAll replaces the whole log and publishes ChangeReload. Blank keys
// are minted.
func (s *KanbanSliceSource) SetAll(items []KanbanCard) {
	s.items = append([]KanbanCard(nil), items...)
	for i := range s.items {
		if s.items[i].Key == "" {
			s.items[i].Key = s.nextKey()
		}
	}
	s.changes.Publish(data.Change[KanbanCard]{Kind: data.ChangeReload})
}

// Remove detaches the card with key and publishes ChangeRemove. No-op
// when the key is unknown.
func (s *KanbanSliceSource) Remove(key data.Key) {
	for i, c := range s.items {
		if c.Key == key {
			s.items = append(s.items[:i], s.items[i+1:]...)
			s.changes.Publish(data.Change[KanbanCard]{Kind: data.ChangeRemove, Key: data.Key(key)})
			return
		}
	}
}

// Clear empties the log and publishes ChangeReload.
func (s *KanbanSliceSource) Clear() {
	if len(s.items) == 0 {
		return
	}
	s.items = nil
	s.changes.Publish(data.Change[KanbanCard]{Kind: data.ChangeReload})
}
