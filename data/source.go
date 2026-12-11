package data

import "github.com/ricochet2200/glimmer/core"

// Key is the stable identity of an item across fetches and across
// mutations. Two items with the same Key are the same logical item even
// if their contents have changed. The empty Key ("") means "the root
// level" in hierarchical sources.
type Key string

// Page is one window of items, plus the parent's total child count so a
// consumer can size a scrollbar without fetching everything.
//
// Total >= 0 → sized source: any window can be requested directly.
// Total == -1 → streaming/cursor source: only the next sequential page
// is meaningful; the source keeps its own cursor.
type Page[T any] struct {
	Items []T
	Total int
}

// ChangeKind classifies a row-level delta a Source broadcasts.
type ChangeKind int

const (
	// ChangeInsert: an item was added under Parent at Index. Item is
	// set so the consumer doesn't need to refetch.
	ChangeInsert ChangeKind = iota
	// ChangeUpdate: the item identified by Key changed in place. Item
	// may be set with refreshed contents; if nil, a repaint suffices.
	ChangeUpdate
	// ChangeRemove: the item identified by Key was removed.
	ChangeRemove
	// ChangeReload: coarse fallback — re-fetch all children of Parent
	// ("" = whole source). Sources that can't compute a precise delta
	// use this; consumers preserve selection across the reload.
	ChangeReload
)

// Change is one row-level delta. Populated-field set depends on Kind:
//
//   - Insert: Parent, Index, Key, Item.
//   - Update: Key, optionally Item.
//   - Remove: Key.
//   - Reload: Parent ("" = whole source).
type Change[T any] struct {
	Kind   ChangeKind
	Parent Key
	Index  int
	Key    Key
	Item   *T
}

// Source[T] is the base interface every data source implements: a
// broadcast point where mid-life changes are published.
//
// **invariant:** Changes returns the same Publisher for the life of the source,
// so a subscriber attached once keeps receiving every later change.
type Source[T any] interface {
	Changes() *core.Publisher[Change[T]]
}

// PagedSource[T] is the interface Trees and paged lists consume. The
// Page call is asynchronous — done is invoked once the result is ready,
// possibly from a background goroutine. Consumers that need UI-goroutine
// marshalling install a Poller; see Poller.
//
// parent == "" requests root-level items. Hierarchical sources support
// non-empty parent; flat sources may either return an empty Page or
// ignore parent — document the choice on the implementation.
//
// **invariant:** done fires exactly once per Page call, and a Page never holds
// more than limit items.
type PagedSource[T any] interface {
	Source[T]
	Page(parent Key, offset, limit int, done func(Page[T], error))
}

// ItemSource[T] resolves one item by key. Used by dropdowns / pickers
// that hold a selected ID and need its display label.
//
// **invariant:** done fires exactly once per Get call, carrying either the item
// or an error, never both.
type ItemSource[T any] interface {
	Source[T]
	Get(key Key, done func(T, error))
}

// QuerySource[T] is the autocomplete shape: filter by text plus paging.
// filter is opaque to data; each implementation defines its own dialect
// (a single search column, a tsvector, an ILIKE on name, …) and
// documents it on the type.
//
// **invariant:** done fires exactly once per Query call, and a Page never holds
// more than limit items.
type QuerySource[T any] interface {
	Source[T]
	Query(filter string, offset, limit int, done func(Page[T], error))
}

// Poller is the optional escape hatch for Sources that deliver Page /
// Get / Query results from background goroutines. Consumers that own a
// per-frame Update tick call Poll() on the UI goroutine so the source
// can drain its pending queue without racing the consumer's draw path.
//
// **invariant:** Poll is called only from the UI goroutine, never
// concurrently.
type Poller interface {
	Poll()
}

// PollIfPoller drains src through Poller when it implements it and does
// nothing otherwise (including for a nil src). Collection widgets call it
// from their per-frame Update so the optional-Poller check lives in one
// place.
func PollIfPoller(src any) {
	if p, ok := src.(Poller); ok {
		p.Poll()
	}
}
