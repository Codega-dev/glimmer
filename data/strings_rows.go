package data

import "github.com/ricochet2200/glimmer/core"

// StringsRows adapts a *Strings to the PagedSource[Row] shape a bound
// Container consumes: one Row per string, Label carrying the value and Key the
// item's stable identity (Strings.KeyAt), with the index-addressed
// Change[string] stream re-published as a keyed Change[Row] stream. It exists
// so "a widget whose children mirror a []string" (chips, pills, badges) can
// ride Container.SetSource instead of hand-rolling a rebuild loop — the list
// then lives in a shareable, wizard-editable source instead of widget code.
//
// Mutations go through the underlying Strings (s.Append / s.SetAt / s.Remove),
// addressed back from a Row via s.IndexOfKey(row.Key).
//
// **invariant:** every Row's Key equals the underlying item's Strings.KeyAt at
// the time of delivery, so IndexOfKey(row.Key) addresses the same logical item
// even after unrelated inserts/removals shifted its index.
type StringsRows struct {
	s       *Strings
	changes core.Publisher[Change[Row]]
	unsub   func()
}

// NewStringsRows wraps s. The adapter subscribes to s.Changes for its own
// lifetime; Strings and its adapters usually share one owner (the widget)
// and one lifetime, so most callers never call Close. It exists for the
// caller that discards the adapter before the underlying Strings — a
// transient view built for one render, say — and must stop it forwarding.
func NewStringsRows(s *Strings) *StringsRows {
	sr := &StringsRows{s: s}
	sr.unsub = s.Changes().Subscribe(func(ch Change[string]) {
		out := Change[Row]{Kind: ch.Kind, Parent: ch.Parent, Index: ch.Index, Key: ch.Key}
		if ch.Item != nil {
			r := rowOf(ch.Key, *ch.Item)
			out.Item = &r
		}
		sr.changes.Publish(out)
	})
	return sr
}

// Strings returns the underlying source for mutations.
func (sr *StringsRows) Strings() *Strings { return sr.s }

// Close unsubscribes from the underlying Strings, so a discarded
// StringsRows stops forwarding its changes.
func (sr *StringsRows) Close() {
	if sr.unsub != nil {
		sr.unsub()
	}
}

func rowOf(k Key, v string) Row {
	return Row{Key: k, Label: v, Record: map[string]any{"value": v}}
}

// Changes implements Source[Row].
func (sr *StringsRows) Changes() *core.Publisher[Change[Row]] { return &sr.changes }

// Page implements PagedSource[Row]: a synchronous window over the flat list.
func (sr *StringsRows) Page(_ Key, offset, limit int, done func(Page[Row], error)) {
	if done == nil {
		return
	}
	total := sr.s.Len()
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
	items := make([]Row, 0, end-offset)
	for i := offset; i < end; i++ {
		items = append(items, rowOf(sr.s.KeyAt(i), sr.s.At(i)))
	}
	done(Page[Row]{Items: items, Total: total}, nil)
}
