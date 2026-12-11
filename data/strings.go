package data

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
)

// Strings is an in-memory, writable PagedSource[string]: a shareable list of
// labels that any string-consuming widget (ComboBox options, a RadioButton /
// Checkbox option list, a segmented ButtonGroup, a bound tab strip) can subscribe to
// instead of owning its own copy. It is the string-shaped sibling of
// [inputs.SliceSource] — the primitive behind "two widgets that display the same
// list don't each own it, they observe it."
//
// Unlike a server-backed source it resolves synchronously: Page invokes done
// before returning, so a widget bound to a Strings can populate during layout
// with no Poller pump. Every mutator publishes a Change so subscribers re-page.
//
// **invariant:** Page's done callback runs synchronously (before Page returns),
// so consumers may treat a Strings as an immediate, in-memory list. Every
// mutator that changes the item list publishes exactly one Change on the same
// (calling) goroutine.
type Strings struct {
	items   []string
	keys    []Key // stable per-item identity, parallel to items (see KeyAt)
	seq     int
	changes core.Publisher[Change[string]]
}

// NewStrings builds a Strings seeded with items (copied, so later edits to the
// caller's slice don't leak in).
func NewStrings(items ...string) *Strings {
	s := &Strings{items: append([]string(nil), items...)}
	s.keys = make([]Key, len(s.items))
	for i := range s.keys {
		s.keys[i] = s.nextKey()
	}
	return s
}

// nextKey mints a fresh stable key. Keys are opaque and unique for the
// lifetime of this Strings; they survive index shifts (an item keeps its key
// as neighbours are inserted/removed), which is what lets a keyed consumer (a
// bound Container) track an item across mutations while Strings' own Change
// stream stays index-addressed.
func (s *Strings) nextKey() Key {
	s.seq++
	return Key("s" + strconv.Itoa(s.seq))
}

// KeyAt returns the stable key of the item at i ("" when out of range).
func (s *Strings) KeyAt(i int) Key {
	if i < 0 || i >= len(s.keys) {
		return ""
	}
	return s.keys[i]
}

// IndexOfKey returns the current index of the item with key k, or -1. The
// inverse of KeyAt — a keyed consumer's mutations (delete this chip) come home
// through it.
func (s *Strings) IndexOfKey(k Key) int {
	for i, kk := range s.keys {
		if kk == k {
			return i
		}
	}
	return -1
}

// Changes is the broadcast point subscribers watch for item-list deltas.
func (s *Strings) Changes() *core.Publisher[Change[string]] { return &s.changes }

// Page windows [offset, offset+limit) of the flat list and invokes done
// synchronously. parent is ignored — Strings is flat (no hierarchy). limit == 0
// means "all remaining from offset". Total is the full item count.
func (s *Strings) Page(_ Key, offset, limit int, done func(Page[string], error)) {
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
	window := append([]string(nil), s.items[offset:end]...)
	done(Page[string]{Items: window, Total: total}, nil)
}

// Len / At / All are the synchronous accessors a static consumer uses without
// paging. All returns a copy so callers can't mutate the backing slice.
func (s *Strings) Len() int { return len(s.items) }
func (s *Strings) At(i int) string {
	if i < 0 || i >= len(s.items) {
		return ""
	}
	return s.items[i]
}
func (s *Strings) All() []string { return append([]string(nil), s.items...) }

// Append adds label at the end and publishes ChangeInsert.
func (s *Strings) Append(label string) { s.Insert(len(s.items), label) }

// Insert places label at index (clamped to [0, len]) and publishes
// ChangeInsert at that index.
func (s *Strings) Insert(index int, label string) {
	if index < 0 {
		index = 0
	}
	if index > len(s.items) {
		index = len(s.items)
	}
	s.items = append(s.items, "")
	copy(s.items[index+1:], s.items[index:])
	s.items[index] = label
	s.keys = append(s.keys, "")
	copy(s.keys[index+1:], s.keys[index:])
	s.keys[index] = s.nextKey()
	item := label
	s.changes.Publish(Change[string]{Kind: ChangeInsert, Index: index, Key: s.keys[index], Item: &item})
}

// SetAt renames the item at index in place and publishes ChangeUpdate. No-op
// when index is out of range.
func (s *Strings) SetAt(index int, label string) {
	if index < 0 || index >= len(s.items) {
		return
	}
	s.items[index] = label
	item := label
	s.changes.Publish(Change[string]{Kind: ChangeUpdate, Index: index, Key: s.keys[index], Item: &item})
}

// Remove deletes the item at index and publishes ChangeRemove. No-op when index
// is out of range.
func (s *Strings) Remove(index int) {
	if index < 0 || index >= len(s.items) {
		return
	}
	key := s.keys[index]
	s.items = append(s.items[:index], s.items[index+1:]...)
	s.keys = append(s.keys[:index], s.keys[index+1:]...)
	s.changes.Publish(Change[string]{Kind: ChangeRemove, Index: index, Key: key})
}

// Move relocates the item at from to final-space index to (remove-then-insert,
// matching the option-list Move semantics) and publishes a ChangeReload, since a
// reorder has no single-index delta. No-op when either index is out of range or
// from == to.
func (s *Strings) Move(from, to int) {
	n := len(s.items)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return
	}
	v, k := s.items[from], s.keys[from]
	s.items = append(s.items[:from], s.items[from+1:]...)
	s.items = append(s.items[:to], append([]string{v}, s.items[to:]...)...)
	s.keys = append(s.keys[:from], s.keys[from+1:]...)
	s.keys = append(s.keys[:to], append([]Key{k}, s.keys[to:]...)...)
	s.changes.Publish(Change[string]{Kind: ChangeReload})
}

// SetAll replaces the whole list and publishes ChangeReload.
func (s *Strings) SetAll(items []string) {
	s.items = append([]string(nil), items...)
	s.keys = make([]Key, len(s.items))
	for i := range s.keys {
		s.keys[i] = s.nextKey()
	}
	s.changes.Publish(Change[string]{Kind: ChangeReload})
}
